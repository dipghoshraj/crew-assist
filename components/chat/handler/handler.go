package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"log"

	"github.com/dipghoshraj/crew-assist/chat/pkg"
	"github.com/dipghoshraj/crew-assist/migration/repository/mongodb"
)

// EventType represents the type of chat event.
type EventType string

const (
	EventRecordChat EventType = "RECORD_CHAT"
)

// Event is the envelope for all messages arriving on the chat topic.
type Event struct {
	Type    EventType       `json:"type"`
	Payload json.RawMessage `json:"payload"`
}

// HandleEvent unmarshals a Kafka message and routes it to the correct pkg handler.
func HandleEvent(ctx context.Context, key, value []byte, db *mongodb.MongoDBClient) error {
	var event Event
	if err := json.Unmarshal(value, &event); err != nil {
		return fmt.Errorf("failed to unmarshal event: %w", err)
	}

	log.Printf("Handling event type=%q key=%s", event.Type, string(key))

	switch event.Type {
	case EventRecordChat:
		return pkg.HandleRecordChat(ctx, event.Payload, db)

	default:
		log.Printf("Unknown event type %q — skipping", event.Type)
		return nil
	}
}
