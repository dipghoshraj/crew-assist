package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"log"

	"github.com/dipghoshraj/crew-assist/migration/repository/mongodb"
	"github.com/dipghoshraj/crew-assist/session/pkg"
)

// EventType represents the type of session event.
type EventType string

const (
	EventCreateSession EventType = "CREATE_SESSION"
	EventDeleteSession EventType = "DELETE_SESSION"
)

type Event struct {
	Type    EventType       `json:"type"`
	Payload json.RawMessage `json:"payload"`
}

// HandleEvent routes an incoming Kafka message to the correct pkg handler.
func HandleEvent(ctx context.Context, key, value []byte, db *mongodb.MongoDBClient) error {
	var event Event
	if err := json.Unmarshal(value, &event); err != nil {
		return fmt.Errorf("failed to unmarshal event: %w", err)
	}

	log.Printf("Handling event type=%q key=%s", event.Type, string(key))

	switch event.Type {
	case EventCreateSession:
		return pkg.HandleCreateSession(ctx, event.Payload, db)

	case EventDeleteSession:
		return pkg.HandleDeleteSession(ctx, event.Payload, db)

	default:
		log.Printf("Unknown event type %q — skipping", event.Type)
		return nil
	}
}
