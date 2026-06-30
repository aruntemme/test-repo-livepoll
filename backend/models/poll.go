// Package models defines the data structures stored in MongoDB.
package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// Option is a single choice in a poll.
type Option struct {
	ID    string `bson:"_id"      json:"id"`
	Text  string `bson:"text"     json:"text"`
	Votes int64  `bson:"votes"    json:"votes"`
}

// Poll is the main aggregate root.
type Poll struct {
	ID          primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	Question    string             `bson:"question"      json:"question"`
	Options     []Option           `bson:"options"       json:"options"`
	OwnerToken  string             `bson:"owner_token"   json:"-"` // secret token that lets the creator close the poll
	IsActive    bool               `bson:"is_active"     json:"is_active"`
	CreatedAt   time.Time          `bson:"created_at"    json:"created_at"`
	UpdatedAt   time.Time          `bson:"updated_at"    json:"updated_at"`
}
