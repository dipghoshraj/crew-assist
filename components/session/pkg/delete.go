package pkg

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
)

// DeleteSessionPayload holds the data required to delete an existing session.
type DeleteSessionPayload struct {
	SessionID string `json:"session_id"`
}

func HandleDeleteSession(ctx context.Context, raw json.RawMessage) error {
	var p DeleteSessionPayload
	if err := json.Unmarshal(raw, &p); err != nil {
		return fmt.Errorf("HandleDeleteSession: invalid payload: %w", err)
	}

	if p.SessionID == "" {
		return fmt.Errorf("HandleDeleteSession: session_id is required")
	}

	log.Printf("Deleting session: session_id=%s", p.SessionID)

	// TODO: remove session from storage

	return nil
}
