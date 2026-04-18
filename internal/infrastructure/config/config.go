package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Config struct {
	Port              string
	BaseURL           string // e.g. https://status.example.com — used for OAuth redirect
	DatabaseURL       string
	GoogleClientID    string
	GoogleClientSecret string
	AllowedEmails     []string
	AdminEmails       []string
	DataRetentionDays int
	JWTSecret         string
}

func Load() (*Config, error) {
	cfg := &Config{
		Port:              getEnvDefault("PORT", "8080"),
		BaseURL:           os.Getenv("BASE_URL"),
		DatabaseURL:       os.Getenv("DATABASE_URL"),
		GoogleClientID:    os.Getenv("GOOGLE_CLIENT_ID"),
		GoogleClientSecret: os.Getenv("GOOGLE_CLIENT_SECRET"),
		AllowedEmails:     splitCSV(os.Getenv("ALLOWED_EMAILS")),
		AdminEmails:       splitCSV(os.Getenv("ADMIN_EMAILS")),
		JWTSecret:         os.Getenv("JWT_SECRET"),
	}

	retentionStr := getEnvDefault("DATA_RETENTION_DAYS", "30")
	days, err := strconv.Atoi(retentionStr)
	if err != nil {
		return nil, fmt.Errorf("invalid DATA_RETENTION_DAYS %q: %w", retentionStr, err)
	}
	if days < 1 {
		return nil, fmt.Errorf("DATA_RETENTION_DAYS must be >= 1, got %d", days)
	}
	cfg.DataRetentionDays = days

	if cfg.DatabaseURL == "" {
		return nil, fmt.Errorf("DATABASE_URL is required")
	}

	return cfg, nil
}

func getEnvDefault(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func splitCSV(s string) []string {
	if s == "" {
		return nil
	}
	parts := strings.Split(s, ",")
	result := make([]string, 0, len(parts))
	for _, p := range parts {
		trimmed := strings.TrimSpace(p)
		if trimmed != "" {
			result = append(result, trimmed)
		}
	}
	return result
}
