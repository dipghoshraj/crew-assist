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

// DeleteSessionPayload holds the data required to delete an existing session.
type DeleteSessionPayload struct {
	SessionID string `json:"session_id"`
}

// RefreshSessionPayload holds the data required to refresh an existing session.
type RefreshSessionPayload struct {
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

// HandleDeleteSession processes a DELETE_SESSION event.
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

// HandleRefreshSession processes a REFRESH_SESSION event.
func HandleRefreshSession(ctx context.Context, raw json.RawMessage) error {
	var p RefreshSessionPayload
	if err := json.Unmarshal(raw, &p); err != nil {
		return fmt.Errorf("HandleRefreshSession: invalid payload: %w", err)
	}

	if p.SessionID == "" {
		return fmt.Errorf("HandleRefreshSession: session_id is required")
	}

	log.Printf("Refreshing session: session_id=%s", p.SessionID)

	// TODO: update session TTL / token in storage

	return nil
}
