package pkg

import (
	"context"
	"encoding/json"
	"fmt"
	"log"

	"github.com/dipghoshraj/crew-assist/migration/repository/mongodb"
	"go.mongodb.org/mongo-driver/bson"
)

// DeleteSessionPayload holds the data required to delete an existing session.
type DeleteSessionPayload struct {
	SessionID string `json:"session_id"`
}

// HandleDeleteSession processes a DELETE_SESSION event and removes the session from MongoDB.
func HandleDeleteSession(ctx context.Context, raw json.RawMessage, db *mongodb.MongoDBClient) error {
	var p DeleteSessionPayload
	if err := json.Unmarshal(raw, &p); err != nil {
		return fmt.Errorf("HandleDeleteSession: invalid payload: %w", err)
	}

	if p.SessionID == "" {
		return fmt.Errorf("HandleDeleteSession: session_id is required")
	}

	result, err := db.DeleteOne(ctx, SessionCollection, bson.M{"session_id": p.SessionID})
	if err != nil {
		return fmt.Errorf("HandleDeleteSession: failed to delete session: %w", err)
	}

	if result.DeletedCount == 0 {
		log.Printf("DeleteSession: no session found for session_id=%s", p.SessionID)
		return nil
	}

	log.Printf("Session deleted: session_id=%s", p.SessionID)
	return nil
}
