// Package handlers contains HTTP handlers for the polling API.
package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/temme/guvi-poll/models"
	"github.com/temme/guvi-poll/rediswrap"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

// VoteEvent is the payload broadcast via Redis pub/sub when a vote arrives.
type VoteEvent struct {
	PollID   string `json:"poll_id"`
	OptionID string `json:"option_id"`
	Votes    int64  `json:"votes"`
}

// Handler groups all dependencies needed by HTTP handlers.
type Handler struct {
	polls   *mongo.Collection
	redis   *rediswrap.Client
	timeout time.Duration
}

// New creates a Handler with the given MongoDB collection and Redis client.
func New(polls *mongo.Collection, redis *rediswrap.Client) *Handler {
	return &Handler{
		polls:   polls,
		redis:   redis,
		timeout: 10 * time.Second,
	}
}

// CreatePollRequest holds the input for creating a new poll.
type CreatePollRequest struct {
	Question string   `json:"question" binding:"required,min=3,max=500"`
	Options  []string `json:"options"  binding:"required,min=2,max=10,dive,required,min=1,max=200"`
}

// CreatePoll creates a poll and returns its ID and owner token.
func (h *Handler) CreatePoll(c *gin.Context) {
	var req CreatePollRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ownerToken := uuid.NewString()
	options := make([]models.Option, len(req.Options))
	for i, text := range req.Options {
		options[i] = models.Option{
			ID:    uuid.NewString(),
			Text:  text,
			Votes: 0,
		}
	}

	poll := models.Poll{
		ID:         primitive.NewObjectID(),
		Question:   req.Question,
		Options:    options,
		OwnerToken: ownerToken,
		IsActive:   true,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}

	ctx, cancel := contextWithTimeout(c)
	defer cancel()

	if _, err := h.polls.InsertOne(ctx, poll); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create poll"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"id":           poll.ID.Hex(),
		"owner_token":  ownerToken,
		"poll": sanitizePoll(&poll),
	})
}

// GetPoll returns a single poll (without owner token).
func (h *Handler) GetPoll(c *gin.Context) {
	pollID := c.Param("id")
	objID, err := primitive.ObjectIDFromHex(pollID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid poll id"})
		return
	}

	ctx, cancel := contextWithTimeout(c)
	defer cancel()

	var poll models.Poll
	if err := h.polls.FindOne(ctx, bson.M{"_id": objID}).Decode(&poll); err != nil {
		if err == mongo.ErrNoDocuments {
			c.JSON(http.StatusNotFound, gin.H{"error": "poll not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch poll"})
		return
	}

	// Sync vote counts from Redis
	for i, opt := range poll.Options {
		count, _ := h.redis.GetOptionCount(ctx, pollID, opt.ID)
		poll.Options[i].Votes = count
	}

	c.JSON(http.StatusOK, sanitizePoll(&poll))
}

// VoteRequest holds the input for casting a vote.
type VoteRequest struct {
	OptionID string `json:"option_id" binding:"required"`
}

// Vote increments the vote count for an option and broadcasts the update.
func (h *Handler) Vote(c *gin.Context) {
	pollID := c.Param("id")
	objID, err := primitive.ObjectIDFromHex(pollID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid poll id"})
		return
	}

	var req VoteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx, cancel := contextWithTimeout(c)
	defer cancel()

	// Verify poll exists and is active
	var poll models.Poll
	if err := h.polls.FindOne(ctx, bson.M{"_id": objID}).Decode(&poll); err != nil {
		if err == mongo.ErrNoDocuments {
			c.JSON(http.StatusNotFound, gin.H{"error": "poll not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch poll"})
		return
	}

	if !poll.IsActive {
		c.JSON(http.StatusBadRequest, gin.H{"error": "poll is closed"})
		return
	}

	// Validate option exists
	var optionFound bool
	for _, opt := range poll.Options {
		if opt.ID == req.OptionID {
			optionFound = true
			break
		}
	}
	if !optionFound {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid option"})
		return
	}

	// Increment in Redis
	newCount, err := h.redis.IncrOption(ctx, pollID, req.OptionID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to record vote"})
		return
	}

	// Broadcast vote event
	event := VoteEvent{
		PollID:   pollID,
		OptionID: req.OptionID,
		Votes:    newCount,
	}
	payload, _ := json.Marshal(event)
	_ = h.redis.PublishVote(ctx, pollID, payload)

	c.JSON(http.StatusOK, gin.H{
		"option_id": req.OptionID,
		"votes":     newCount,
	})
}

// StreamResults sends Server-Sent Events (SSE) for real-time vote updates.
func (h *Handler) StreamResults(c *gin.Context) {
	pollID := c.Param("id")

	// Verify poll exists
	objID, err := primitive.ObjectIDFromHex(pollID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid poll id"})
		return
	}

	ctx := c.Request.Context()

	var poll models.Poll
	if err := h.polls.FindOne(ctx, bson.M{"_id": objID}).Decode(&poll); err != nil {
		if err == mongo.ErrNoDocuments {
			c.JSON(http.StatusNotFound, gin.H{"error": "poll not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch poll"})
		return
	}

	// Set SSE headers
	c.Header("Content-Type", "text/event-stream")
	c.Header("Cache-Control", "no-cache")
	c.Header("Connection", "keep-alive")
	c.Header("Access-Control-Allow-Origin", "*")

	// Subscribe to Redis channel
	sub := h.redis.Subscribe(ctx, pollID)
	defer sub.Close()

	// Send initial state
	for _, opt := range poll.Options {
		count, _ := h.redis.GetOptionCount(ctx, pollID, opt.ID)
		event := VoteEvent{PollID: pollID, OptionID: opt.ID, Votes: count}
		data, _ := json.Marshal(event)
		fmt.Fprintf(c.Writer, "data: %s\n\n", data)
	}
	c.Writer.Flush()

	// Stream updates
	ch := sub.Channel()
	for {
		select {
		case <-ctx.Done():
			return
		case msg, ok := <-ch:
			if !ok {
				return
			}
			fmt.Fprintf(c.Writer, "data: %s\n\n", msg.Payload)
			c.Writer.Flush()
		}
	}
}

// ClosePollRequest authenticates the owner and closes the poll.
type ClosePollRequest struct {
	OwnerToken string `json:"owner_token" binding:"required"`
}

// ClosePoll deactivates a poll so it no longer accepts votes.
func (h *Handler) ClosePoll(c *gin.Context) {
	pollID := c.Param("id")
	objID, err := primitive.ObjectIDFromHex(pollID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid poll id"})
		return
	}

	var req ClosePollRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx, cancel := contextWithTimeout(c)
	defer cancel()

	result, err := h.polls.UpdateOne(
		ctx,
		bson.M{"_id": objID, "owner_token": req.OwnerToken},
		bson.M{"$set": bson.M{"is_active": false, "updated_at": time.Now()}},
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to close poll"})
		return
	}

	if result.MatchedCount == 0 {
		c.JSON(http.StatusForbidden, gin.H{"error": "invalid owner token or poll not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "poll closed"})
}

// sanitizePoll removes sensitive fields before sending to clients.
func sanitizePoll(poll *models.Poll) gin.H {
	return gin.H{
		"id":         poll.ID.Hex(),
		"question":   poll.Question,
		"options":    poll.Options,
		"is_active":  poll.IsActive,
		"created_at": poll.CreatedAt,
	}
}

func contextWithTimeout(c *gin.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(c.Request.Context(), 10*time.Second)
}