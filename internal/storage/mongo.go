package storage

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/gonotified/service/internal/models"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// MongoRepository implements Repository using MongoDB
type MongoRepository struct {
	client     *mongo.Client
	collection *mongo.Collection
	logger     *slog.Logger
}

// NewMongoRepository creates a new MongoDB repository
func NewMongoRepository(ctx context.Context, uri, database, collection string, logger *slog.Logger) (*MongoRepository, error) {
	// Set client options with timeout
	clientOptions := options.Client().ApplyURI(uri)

	// Connect to MongoDB
	client, err := mongo.Connect(ctx, clientOptions)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to MongoDB: %w", err)
	}

	// Ping to verify connection
	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	if err := client.Ping(pingCtx, nil); err != nil {
		return nil, fmt.Errorf("failed to ping MongoDB: %w", err)
	}

	logger.Info("successfully connected to MongoDB",
		"database", database,
		"collection", collection,
	)

	return &MongoRepository{
		client:     client,
		collection: client.Database(database).Collection(collection),
		logger:     logger,
	}, nil
}

// Save inserts a new notification message
func (r *MongoRepository) Save(ctx context.Context, msg *models.NotificationMessage) error {
	saveCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	_, err := r.collection.InsertOne(saveCtx, msg)
	if err != nil {
		r.logger.Error("failed to save message to MongoDB",
			"error", err,
			"message_id", msg.ID,
		)
		return fmt.Errorf("failed to save message: %w", err)
	}

	r.logger.Debug("saved message to MongoDB",
		"message_id", msg.ID,
		"status", msg.Status,
	)

	return nil
}

// Update updates an existing notification message
func (r *MongoRepository) Update(ctx context.Context, msg *models.NotificationMessage) error {
	updateCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	filter := bson.M{"_id": msg.ID}
	update := bson.M{
		"$set": bson.M{
			"status":    msg.Status,
			"sent_at":   msg.SentAt,
			"error_msg": msg.ErrorMsg,
		},
	}

	result, err := r.collection.UpdateOne(updateCtx, filter, update)
	if err != nil {
		r.logger.Error("failed to update message in MongoDB",
			"error", err,
			"message_id", msg.ID,
		)
		return fmt.Errorf("failed to update message: %w", err)
	}

	if result.MatchedCount == 0 {
		return fmt.Errorf("message not found: %s", msg.ID)
	}

	r.logger.Debug("updated message in MongoDB",
		"message_id", msg.ID,
		"status", msg.Status,
	)

	return nil
}

// Close closes the MongoDB connection
func (r *MongoRepository) Close(ctx context.Context) error {
	closeCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	if err := r.client.Disconnect(closeCtx); err != nil {
		return fmt.Errorf("failed to disconnect from MongoDB: %w", err)
	}

	r.logger.Info("disconnected from MongoDB")
	return nil
}
