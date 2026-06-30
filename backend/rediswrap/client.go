// Package rediswrap is a thin wrapper around go-redis exposing only the
// operations this application needs: publish votes, subscribe to a poll,
// and fetch current vote counts.
package rediswrap

import (
	"context"
	"fmt"

	"github.com/redis/go-redis/v9"
)

// Client wraps the concrete Redis client so callers do not import go-redis.
type Client struct {
	rdb *redis.Client
}

// New creates a Client connected to addr. Callers should defer Close().
func New(addr string) (*Client, error) {
	rdb := redis.NewClient(&redis.Options{Addr: addr})
	if err := rdb.Ping(context.Background()).Err(); err != nil {
		return nil, fmt.Errorf("redis ping: %w", err)
	}
	return &Client{rdb: rdb}, nil
}

// Close shuts down the underlying connection.
func (c *Client) Close() error { return c.rdb.Close() }

// Subscribe returns a PubSub that receives messages on the poll's channel.
// Each message payload is JSON that can be unmarshaled into handler.VoteEvent.
func (c *Client) Subscribe(ctx context.Context, pollID string) *redis.PubSub {
	return c.rdb.Subscribe(ctx, "poll:"+pollID)
}

// PublishVote broadcasts a vote update to all subscribers for pollID.
func (c *Client) PublishVote(ctx context.Context, pollID string, payload []byte) error {
	return c.rdb.Publish(ctx, "poll:"+pollID, payload).Err()
}

// IncrOption atomically increments a poll option's vote count and returns the new total.
func (c *Client) IncrOption(ctx context.Context, pollID, optionID string) (int64, error) {
	key := fmt.Sprintf("poll:%s:option:%s", pollID, optionID)
	return c.rdb.Incr(ctx, key).Result()
}

// GetOptionCount returns the current vote count for an option (0 if missing).
func (c *Client) GetOptionCount(ctx context.Context, pollID, optionID string) (int64, error) {
	key := fmt.Sprintf("poll:%s:option:%s", pollID, optionID)
	val, err := c.rdb.Get(ctx, key).Int64()
	if err == redis.Nil {
		return 0, nil // key does not exist → zero votes
	}
	return val, err
}