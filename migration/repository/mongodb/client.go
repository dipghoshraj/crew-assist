package mongodb

import (
	"context"
	"errors"
	"log"
	"os"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

const ( // DatabaseName is the name of the MongoDB database
	DatabaseName         = "crew_assist"
	ErrorMissingMongoURI = "MongoDB URI is missing in environment variables"
)

type MongoDBClient struct {
	Client *mongo.Client
}

func Connect(ctx context.Context) (*MongoDBClient, error) {
	// MongoDB connection logic here

	mongoUri := os.Getenv("MongoURI")
	if mongoUri == "" {
		return nil, errors.New(ErrorMissingMongoURI)

	}

	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	client, err := mongo.Connect(ctx, options.Client().ApplyURI(mongoUri))
	if err != nil {
		log.Fatal(err)
	}

	return &MongoDBClient{Client: client}, nil
}

func (m *MongoDBClient) Disconnect(ctx context.Context) error {
	return m.Client.Disconnect(ctx)
}
