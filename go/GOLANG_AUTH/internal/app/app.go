package app

import (
	"context"
	"fmt"
	"time"

	"github.com/Abhi52811/learning-go/GOLANG_AUTH/internal/config"
	"github.com/Abhi52811/learning-go/GOLANG_AUTH/internal/db"
	"go.mongodb.org/mongo-driver/mongo"
)

type App struct {
	Config      *config.Config
	MongoClient *mongo.Client
	DB          *db.Mongo
}

func New(ctx context.Context) (*App, error) {
	cfg, err := config.LoadConfig()
	if err != nil {
		return nil, err
	}
	mongoClient, err := db.Connect(ctx, *cfg)
	if err != nil {
		return nil, err
	}
	return &App{
		Config:      cfg,
		MongoClient: mongoClient.Client,
		DB:          mongoClient,
	}, nil
}

func (a *App) Close(ctx context.Context) error {
	if a.MongoClient == nil {
		return nil
	}
	closeCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := a.MongoClient.Disconnect(closeCtx); err != nil {
		return fmt.Errorf("failed to disconnect MongoDB client: %w", err)
	}
	return nil
}
