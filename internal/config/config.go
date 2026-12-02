// Package config loads service configuration from environment variables.
package config

import (
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

// Config holds all runtime configuration for the API service.
type Config struct {
	Env                string
	HTTPAddr           string
	LogLevel           string
	DatabaseURL        string
	AutoMigrate        bool
	CORSAllowedOrigins []string
	ShutdownTimeout    time.Duration
	GoogleClientID     string
	AppleClientID      string
	EmiratesIDKey      []byte
}

// IsProduction reports whether the service runs in production mode.
func (c Config) IsProduction() bool { return c.Env == "production" }

// Load reads configuration from the environment, applying defaults.
func Load() (Config, error) {
	shutdown, err := time.ParseDuration(getEnv("SHUTDOWN_TIMEOUT", "15s"))
	if err != nil {
		return Config{}, fmt.Errorf("invalid SHUTDOWN_TIMEOUT: %w", err)
	}

	autoMigrate, err := strconv.ParseBool(getEnv("AUTO_MIGRATE", "true"))
	if err != nil {
		return Config{}, fmt.Errorf("invalid AUTO_MIGRATE: %w", err)
	}

	var emiratesIDKey []byte
	if raw := strings.TrimSpace(os.Getenv("AUTH_EMIRATES_ID_KEY")); raw != "" {
		emiratesIDKey, err = base64.StdEncoding.DecodeString(raw)
		if err != nil || len(emiratesIDKey) != 32 {
			return Config{}, errors.New("AUTH_EMIRATES_ID_KEY must contain 32 bytes encoded in standard base64")
		}
	}

	cfg := Config{
		Env:                getEnv("APP_ENV", "development"),
		HTTPAddr:           getEnv("HTTP_ADDR", ":8080"),
		LogLevel:           getEnv("LOG_LEVEL", "info"),
		DatabaseURL:        os.Getenv("DATABASE_URL"),
		AutoMigrate:        autoMigrate,
		CORSAllowedOrigins: splitCSV(getEnv("CORS_ALLOWED_ORIGINS", "http://localhost:3000")),
		ShutdownTimeout:    shutdown,
		GoogleClientID:     strings.TrimSpace(os.Getenv("AUTH_GOOGLE_CLIENT_ID")),
		AppleClientID:      strings.TrimSpace(os.Getenv("AUTH_APPLE_CLIENT_ID")),
		EmiratesIDKey:      emiratesIDKey,
	}

	if cfg.DatabaseURL == "" {
		return Config{}, errors.New("DATABASE_URL is required")
	}
	return cfg, nil
}

func getEnv(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return fallback
}

func splitCSV(s string) []string {
	var out []string
	for _, part := range strings.Split(s, ",") {
		if p := strings.TrimSpace(part); p != "" {
			out = append(out, p)
		}
	}
	return out
}
