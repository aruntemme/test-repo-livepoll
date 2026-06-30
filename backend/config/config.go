// Package config loads runtime configuration from the environment.
package config

import (
	"fmt"
	"os"
	"strconv"
)

// Config holds every external dependency address the app needs.
type Config struct {
	Port             string
	MongoURI         string
	MongoDatabase    string
	RedisAddr        string
	AllowedOrigin    string
	SSEKeepAliveSecs int
}

// Load reads configuration from environment variables, falling back to
// sensible defaults for local development.
func Load() (*Config, error) {
	port := envOr("PORT", "8080")

	sse, err := strconv.Atoi(envOr("SSE_KEEPALIVE_SECS", "15"))
	if err != nil || sse <= 0 {
		return nil, fmt.Errorf("invalid SSE_KEEPALIVE_SECS: %w", err)
	}

	return &Config{
		Port:             port,
		MongoURI:         envOr("MONGO_URI", "mongodb://localhost:27017"),
		MongoDatabase:    envOr("MONGO_DATABASE", "polldb"),
		RedisAddr:        envOr("REDIS_ADDR", "localhost:6379"),
		AllowedOrigin:    envOr("ALLOWED_ORIGIN", "*"),
		SSEKeepAliveSecs: sse,
	}, nil
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
