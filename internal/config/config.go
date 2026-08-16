package config

import (
	"os"
	"time"
)

const (
	defaultDatabaseURL = "postgres://postgres:postgres@127.0.0.1:55432/class_homework?sslmode=disable"
	defaultHTTPPort    = "18109"
	defaultJWTSecret   = "class-homework-demo-secret-change-me"
)

type Config struct {
	DatabaseURL     string
	HTTPPort        string
	JWTSecret       string
	TokenTTL        time.Duration
	ShutdownTimeout time.Duration
}

func Load() Config {
	return Config{
		DatabaseURL:     envOrDefault("DATABASE_URL", defaultDatabaseURL),
		HTTPPort:        envOrDefault("HTTP_PORT", defaultHTTPPort),
		JWTSecret:       envOrDefault("JWT_SECRET", defaultJWTSecret),
		TokenTTL:        durationOrDefault("TOKEN_TTL", 24*time.Hour),
		ShutdownTimeout: durationOrDefault("SHUTDOWN_TIMEOUT", 10*time.Second),
	}
}

func envOrDefault(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func durationOrDefault(key string, fallback time.Duration) time.Duration {
	if value := os.Getenv(key); value != "" {
		if parsed, err := time.ParseDuration(value); err == nil {
			return parsed
		}
	}
	return fallback
}
