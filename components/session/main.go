package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/joho/godotenv"
	"github.com/segmentio/kafka-go"

	"github.com/dipghoshraj/crew-assist/migration/repository/mongodb"
	"github.com/dipghoshraj/crew-assist/session/handler"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, reading from environment")
	}

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	// Connect to MongoDB using the migration module's client
	db, err := mongodb.Connect(ctx)
	if err != nil {
		log.Fatalf("Failed to connect to MongoDB: %v", err)
	}
	defer db.Disconnect(context.Background())
	log.Println("Connected to MongoDB")

	brokerAddr := os.Getenv("KAFKA_BROKER")
	if brokerAddr == "" {
		brokerAddr = "localhost:9092"
	}

	topic := os.Getenv("SESSION_TOPIC")
	if topic == "" {
		log.Fatal("SESSION_TOPIC environment variable is required")
	}

	groupID := os.Getenv("KAFKA_GROUP_ID")
	if groupID == "" {
		groupID = "session-consumer-group"
	}

	r := kafka.NewReader(kafka.ReaderConfig{
		Brokers:  []string{brokerAddr},
		Topic:    topic,
		GroupID:  groupID,
		MinBytes: 1,
		MaxBytes: 10e6,
		Logger:   kafka.LoggerFunc(log.Printf),
	})
	defer r.Close()

	log.Printf("Starting session consumer on topic %q (broker: %s)", topic, brokerAddr)

	for {
		msg, err := r.FetchMessage(ctx)
		if err != nil {
			if ctx.Err() != nil {
				log.Println("Consumer shutting down")
				break
			}
			log.Printf("Error fetching message: %v", err)
			continue
		}

		log.Printf("Received message: topic=%s partition=%d offset=%d key=%s",
			msg.Topic, msg.Partition, msg.Offset, string(msg.Key))

		if err := handler.HandleEvent(ctx, msg.Key, msg.Value, db); err != nil {
			log.Printf("Error handling event (message will not be committed): %v", err)
			continue
		}

		if err := r.CommitMessages(ctx, msg); err != nil {
			log.Printf("Error committing message offset=%d: %v", msg.Offset, err)
		}
	}
}
