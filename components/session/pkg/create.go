package pkg

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/dipghoshraj/crew-assist/migration/repository/mongodb"
	"go.mongodb.org/mongo-driver/bson"
)

// CreateSessionPayload holds the data required to create a new session.
type CreateSessionPayload struct {
	UserID    string `json:"user_id"`
	SessionID string `json:"session_id"`
	Token     string `json:"token"`
}

// HandleCreateSession processes a CREATE_SESSION event and persists the session in MongoDB.
const SessionCollection = "sessions"

// Session is the document stored in the sessions collection.
type Session struct {
	SessionID string    `bson:"session_id"`
	UserID    string    `bson:"user_id"`
	Token     string    `bson:"token"`
	CreatedAt time.Time `bson:"created_at"`
}

func HandleCreateSession(ctx context.Context, raw json.RawMessage, db *mongodb.MongoDBClient) error {
	var p CreateSessionPayload
	if err := json.Unmarshal(raw, &p); err != nil {
		return fmt.Errorf("HandleCreateSession: invalid payload: %w", err)
	}

	if p.UserID == "" || p.SessionID == "" {
		return fmt.Errorf("HandleCreateSession: user_id and session_id are required")
	}

	// check if session already exists
	existing := db.FindOne(ctx, SessionCollection, bson.M{"session_id": p.SessionID})
	if existing.Err() == nil {
		return fmt.Errorf("HandleCreateSession: session already exists: %s", p.SessionID)
	}

	session := Session{
		SessionID: p.SessionID,
		UserID:    p.UserID,
		Token:     p.Token,
		CreatedAt: time.Now().UTC(),
	}

	_, err := db.InsertOne(ctx, SessionCollection, session)
	if err != nil {
		return fmt.Errorf("HandleCreateSession: failed to insert session: %w", err)
	}

	log.Printf("Session created: session_id=%s user_id=%s", p.SessionID, p.UserID)
	return nil
}
