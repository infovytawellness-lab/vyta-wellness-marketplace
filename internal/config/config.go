// Package config loads service configuration from environment variables.
package config

import (
	"encoding/base64"
	"errors"
	"fmt"
	"net/url"
	"os"
	"regexp"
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
	StoreCurrency      string
	Storage            StorageConfig
}

// StorageConfig points at the S3-compatible bucket (Cloudflare R2) that holds product images.
type StorageConfig struct {
	Endpoint        string
	Region          string
	Bucket          string
	AccessKeyID     string
	SecretAccessKey string
	// PublicBaseURL is the public address of the bucket (R2 custom domain or r2.dev URL),
	// used to build image URLs. Without it images cannot be attached to products.
	PublicBaseURL string
}

// Enabled reports whether enough settings are present to talk to the bucket.
func (s StorageConfig) Enabled() bool {
	return s.Endpoint != "" && s.Bucket != "" && s.AccessKeyID != "" && s.SecretAccessKey != ""
}

var currencyPattern = regexp.MustCompile(`^[A-Z]{3}$`)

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
		StoreCurrency:      strings.ToUpper(strings.TrimSpace(getEnv("STORE_CURRENCY", "AED"))),
		Storage: StorageConfig{
			Endpoint:        strings.TrimRight(strings.TrimSpace(os.Getenv("STORAGE_ENDPOINT")), "/"),
			Region:          strings.TrimSpace(getEnv("STORAGE_REGION", "auto")),
			Bucket:          strings.TrimSpace(os.Getenv("STORAGE_BUCKET")),
			AccessKeyID:     strings.TrimSpace(os.Getenv("STORAGE_ACCESS_KEY_ID")),
			SecretAccessKey: strings.TrimSpace(os.Getenv("STORAGE_SECRET_ACCESS_KEY")),
			PublicBaseURL:   strings.TrimRight(strings.TrimSpace(os.Getenv("STORAGE_PUBLIC_BASE_URL")), "/"),
		},
	}

	if cfg.DatabaseURL == "" {
		return Config{}, errors.New("DATABASE_URL is required")
	}
	if !currencyPattern.MatchString(cfg.StoreCurrency) {
		return Config{}, errors.New("STORE_CURRENCY must be a 3-letter ISO 4217 code, e.g. AED")
	}
	for name, raw := range map[string]string{"STORAGE_ENDPOINT": cfg.Storage.Endpoint, "STORAGE_PUBLIC_BASE_URL": cfg.Storage.PublicBaseURL} {
		if raw == "" {
			continue
		}
		if u, err := url.Parse(raw); err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" {
			return Config{}, fmt.Errorf("%s must be an http(s) URL", name)
		}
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
