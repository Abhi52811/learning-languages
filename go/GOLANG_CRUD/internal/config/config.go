package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	MongoURI   string
	MongoDB    string
	ServerPort string
}

func LoadConfig() (*Config, error) {
	// Load environment variables from .env file and set them in the Config struct and process environment variables
	// os.Getenv will be used to read environment variables after loading the .env file
	err := godotenv.Load()
	if err != nil {
		return nil, fmt.Errorf("error loading .env file: %w", err)
	}

	cfg := &Config{
		MongoURI:   os.Getenv("MONGO_URI"),
		MongoDB:    os.Getenv("MONGO_DB"),
		ServerPort: os.Getenv("PORT"),
	}

	if cfg.MongoURI == "" {
		return nil, fmt.Errorf("MONGO_URI is not set")
	}
	if cfg.MongoDB == "" {
		return nil, fmt.Errorf("MONGO_DB is not set")
	}
	if cfg.ServerPort == "" {
		return nil, fmt.Errorf("PORT is not set")
	}

	return cfg, nil
}
