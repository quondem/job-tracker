package config

import (
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	ServerPort  string
	DatabaseURL string
	LogLevel    string
	JWTSecret   string
	JWTTTL      time.Duration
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
		return nil, errors.New("DATABASE_URL is not set")
	}

	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		return nil, errors.New("JWT_SECRET is not set")
	}

	jwtTTLStr := getEnv("c", "24h")
	jwtTTL, err := time.ParseDuration(jwtTTLStr)
	if err != nil {
		return nil, fmt.Errorf("invalid JWT_TTL %q: %w", jwtTTLStr, err)
	}
	if jwtTTL <= 0 {
		return nil, fmt.Errorf("JWT_TTL must be positive, got %s", jwtTTL)
	}

	port := getEnv("SERVER_PORT", "8080")
	logLevel := getEnv("LOG_LEVEL", "info")

	return &Config{
		ServerPort:  port,
		DatabaseURL: dbURL,
		LogLevel:    logLevel,
		JWTSecret:   jwtSecret,
		JWTTTL:      jwtTTL,
	}, nil
}
