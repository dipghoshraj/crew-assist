package pkg

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
)

// CreateSessionPayload holds the data required to create a new session.
type CreateSessionPayload struct {
	UserID    string `json:"user_id"`
	SessionID string `json:"session_id"`
	Token     string `json:"token"`
}

// HandleCreateSession processes a CREATE_SESSION event.
func HandleCreateSession(ctx context.Context, raw json.RawMessage) error {
	var p CreateSessionPayload
	if err := json.Unmarshal(raw, &p); err != nil {
		return fmt.Errorf("HandleCreateSession: invalid payload: %w", err)
	}

	if p.UserID == "" || p.SessionID == "" {
		return fmt.Errorf("HandleCreateSession: user_id and session_id are required")
	}

	log.Printf("Creating session: session_id=%s user_id=%s", p.SessionID, p.UserID)

	// TODO: persist session to storage (e.g. MongoDB / Redis)

	return nil
}
