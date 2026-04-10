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

type MongoDbClientInterface interface {
	GetCollection(collectionName string) *mongo.Collection
	InsertOne(ctx context.Context, collectionName string, document interface{}) (*mongo.InsertOneResult, error)
	FindOne(ctx context.Context, collectionName string, filter interface{}) *mongo.SingleResult
	UpdateOne(ctx context.Context, collectionName string, filter interface{}, update interface{}) (*mongo.UpdateResult, error)
	DeleteOne(ctx context.Context, collectionName string, filter interface{}) (*mongo.DeleteResult, error)
}

func (m *MongoDBClient) GetCollection(collectionName string) *mongo.Collection {
	return m.Client.Database(DatabaseName).Collection(collectionName)
}

func (m *MongoDBClient) InsertOne(ctx context.Context, collectionName string, document interface{}) (*mongo.InsertOneResult, error) {
	collection := m.GetCollection(collectionName)
	return collection.InsertOne(ctx, document)
}

func (m *MongoDBClient) FindOne(ctx context.Context, collectionName string, filter interface{}) *mongo.SingleResult {
	collection := m.GetCollection(collectionName)
	return collection.FindOne(ctx, filter)
}

func (m *MongoDBClient) UpdateOne(ctx context.Context, collectionName string, filter interface{}, update interface{}) (*mongo.UpdateResult, error) {
	collection := m.GetCollection(collectionName)
	return collection.UpdateOne(ctx, filter, update)
}

func (m *MongoDBClient) DeleteOne(ctx context.Context, collectionName string, filter interface{}) (*mongo.DeleteResult, error) {
	collection := m.GetCollection(collectionName)
	return collection.DeleteOne(ctx, filter)
}
