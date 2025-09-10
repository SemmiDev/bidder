package config

import (
	"errors"
	"os"

	"github.com/joho/godotenv"
)

// Config struct holds all the configuration for the application.
// The values are read from environment variables.
type Config struct {
	MongoURI  string
	JWTSecret string
	Port      string
}

// LoadConfig reads configuration from .env file and environment variables.
func LoadConfig() (*Config, error) {
	// godotenv.Load() will load the .env file if it exists.
	// It's useful for local development. In a container or production,
	// these variables are usually set directly as environment variables.
	// We can ignore the error if the .env file is not found.
	_ = godotenv.Load()

	mongoURI := os.Getenv("MONGO_URI")
	if mongoURI == "" {
		return nil, errors.New("MONGO_URI environment variable is required")
	}

	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		return nil, errors.New("JWT_SECRET environment variable is required")
	}

	port := os.Getenv("PORT")
	if port == "" {
		// Provide a default port if not set
		port = "3000"
	}

	return &Config{
		MongoURI:  mongoURI,
		JWTSecret: jwtSecret,
		Port:      port,
	}, nil
}
