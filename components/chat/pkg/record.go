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

const ChatCollection = "chats"

// ChatRecord is the document stored in the chats collection.
// Fields are kept minimal for the initial stage; feedback, tool_calls,
// model_used etc. can be added later without breaking existing documents.
type ChatRecord struct {
	ChatID       string    `bson:"chat_id"`
	SessionID    string    `bson:"session_id"`
	SystemPrompt string    `bson:"system_prompt"`
	UserPrompt   string    `bson:"user_prompt"`
	LLMResponse  string    `bson:"llm_response"`
	CreatedAt    time.Time `bson:"created_at"`
}

// RecordChatPayload is the JSON payload expected for a RECORD_CHAT event.
type RecordChatPayload struct {
	ChatID       string `json:"chat_id"`
	SessionID    string `json:"session_id"`
	SystemPrompt string `json:"system_prompt"`
	UserPrompt   string `json:"user_prompt"`
	LLMResponse  string `json:"llm_response"`
}

// HandleRecordChat processes a RECORD_CHAT event and persists the interaction in MongoDB.
func HandleRecordChat(ctx context.Context, raw json.RawMessage, db *mongodb.MongoDBClient) error {
	var p RecordChatPayload
	if err := json.Unmarshal(raw, &p); err != nil {
		return fmt.Errorf("HandleRecordChat: invalid payload: %w", err)
	}

	if p.ChatID == "" || p.SessionID == "" {
		return fmt.Errorf("HandleRecordChat: chat_id and session_id are required")
	}

	// idempotency check — skip if already recorded
	existing := db.FindOne(ctx, ChatCollection, bson.M{"chat_id": p.ChatID})
	if existing.Err() == nil {
		log.Printf("HandleRecordChat: chat_id=%s already exists, skipping", p.ChatID)
		return nil
	}

	record := ChatRecord{
		ChatID:       p.ChatID,
		SessionID:    p.SessionID,
		SystemPrompt: p.SystemPrompt,
		UserPrompt:   p.UserPrompt,
		LLMResponse:  p.LLMResponse,
		CreatedAt:    time.Now().UTC(),
	}

	_, err := db.InsertOne(ctx, ChatCollection, record)
	if err != nil {
		return fmt.Errorf("HandleRecordChat: failed to insert chat record: %w", err)
	}

	log.Printf("Chat recorded: chat_id=%s session_id=%s", p.ChatID, p.SessionID)
	return nil
}
