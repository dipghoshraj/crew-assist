package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"log"

	"github.com/dipghoshraj/crew-assist/session/pkg"
)

// EventType represents the type of session event.
type EventType string

const (
	EventCreateSession EventType = "CREATE_SESSION"
	EventDeleteSession EventType = "DELETE_SESSION"
	EventRefreshSession EventType = "REFRESH_SESSION"
)

// Event is the envelope for all messages arriving on the session topic.
type Event struct {
	Type    EventType       `json:"type"`
	Payload json.RawMessage `json:"payload"`
}

// HandleEvent unmarshals the raw Kafka message and routes it to the
// appropriate pkg function based on the event type. The key may optionally
// carry the session / user ID for logging.
func HandleEvent(ctx context.Context, key, value []byte) error {
	var event Event
	if err := json.Unmarshal(value, &event); err != nil {
		return fmt.Errorf("failed to unmarshal event: %w", err)
	}

	log.Printf("Handling event type=%q key=%s", event.Type, string(key))

	switch event.Type {
	case EventCreateSession:
		return pkg.HandleCreateSession(ctx, event.Payload)

	case EventDeleteSession:
		return pkg.HandleDeleteSession(ctx, event.Payload)

	case EventRefreshSession:
		return pkg.HandleRefreshSession(ctx, event.Payload)

	default:
		log.Printf("Unknown event type %q — skipping", event.Type)
		return nil
	}
}
