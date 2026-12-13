package db

import (
	"context"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"github.com/Abhi52811/learning-go/GOLANG_AUTH/internal/config"
)

type Mongo struct {
	Client   *mongo.Client
	Database *mongo.Database
	DB       *mongo.Database
}

func Connect(ctx context.Context, cfg config.Config) (*Mongo, error) {
	connectCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	clientOpts := options.Client().ApplyURI(cfg.MongoURL)
	client, err := mongo.Connect(connectCtx, clientOpts)

	if err != nil {
		return nil, fmt.Errorf("failed to connect to MongoDB: %w", err)
	}
	db := client.Database(cfg.MongoDBName)
	return &Mongo{
		Client:   client,
		Database: db,
		DB:       db,
	}, nil
}
