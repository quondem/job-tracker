package config

import (
	"errors"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	ServerPort  string
	DatabaseURL string
	LogLevel    string
}

func getEnv(key, defaultValue string) string {
	val := os.Getenv(key)
	if val != "" {
		return val
	}

	return defaultValue
}

func Load() (*Config, error) {
	_ = godotenv.Load()

	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		return nil, errors.New("DATABASE_URL url is not set")
	}

	port := getEnv("SERVER_PORT", "8080")
	logLevel := getEnv("LOG_LEVEL", "info")

	return &Config{
		ServerPort:  port,
		DatabaseURL: dbURL,
		LogLevel:    logLevel,
	}, nil
}
