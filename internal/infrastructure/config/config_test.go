package config

import (
	"os"
	"testing"
)

func TestLoad_ValidConfig(t *testing.T) {
	setEnvs(t, map[string]string{
		"DATABASE_URL":       "postgres://localhost/test",
		"PORT":               "9090",
		"DATA_RETENTION_DAYS": "60",
		"ALLOWED_EMAILS":     "alice@example.com, *@company.com",
		"ADMIN_EMAILS":       "admin@example.com",
		"JWT_SECRET":         "secret",
	})

	cfg, err := Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if cfg.Port != "9090" {
		t.Errorf("Port = %q, want %q", cfg.Port, "9090")
	}
	if cfg.DatabaseURL != "postgres://localhost/test" {
		t.Errorf("DatabaseURL = %q, want %q", cfg.DatabaseURL, "postgres://localhost/test")
	}
	if cfg.DataRetentionDays != 60 {
		t.Errorf("DataRetentionDays = %d, want 60", cfg.DataRetentionDays)
	}
	if len(cfg.AllowedEmails) != 2 {
		t.Errorf("AllowedEmails length = %d, want 2", len(cfg.AllowedEmails))
	}
	if cfg.AllowedEmails[0] != "alice@example.com" {
		t.Errorf("AllowedEmails[0] = %q, want %q", cfg.AllowedEmails[0], "alice@example.com")
	}
	if cfg.AllowedEmails[1] != "*@company.com" {
		t.Errorf("AllowedEmails[1] = %q, want %q", cfg.AllowedEmails[1], "*@company.com")
	}
}

func TestLoad_Defaults(t *testing.T) {
	setEnvs(t, map[string]string{
		"DATABASE_URL": "postgres://localhost/test",
	})

	cfg, err := Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if cfg.Port != "8080" {
		t.Errorf("Port = %q, want default %q", cfg.Port, "8080")
	}
	if cfg.DataRetentionDays != 30 {
		t.Errorf("DataRetentionDays = %d, want default 30", cfg.DataRetentionDays)
	}
	if cfg.AllowedEmails != nil {
		t.Errorf("AllowedEmails = %v, want nil", cfg.AllowedEmails)
	}
}

func TestLoad_MissingDatabaseURL(t *testing.T) {
	setEnvs(t, map[string]string{})

	_, err := Load()
	if err == nil {
		t.Fatal("expected error for missing DATABASE_URL")
	}
}

func TestLoad_InvalidRetentionDays(t *testing.T) {
	setEnvs(t, map[string]string{
		"DATABASE_URL":       "postgres://localhost/test",
		"DATA_RETENTION_DAYS": "abc",
	})

	_, err := Load()
	if err == nil {
		t.Fatal("expected error for invalid DATA_RETENTION_DAYS")
	}
}

func TestLoad_ZeroRetentionDays(t *testing.T) {
	setEnvs(t, map[string]string{
		"DATABASE_URL":       "postgres://localhost/test",
		"DATA_RETENTION_DAYS": "0",
	})

	_, err := Load()
	if err == nil {
		t.Fatal("expected error for zero DATA_RETENTION_DAYS")
	}
}

func setEnvs(t *testing.T, envs map[string]string) {
	t.Helper()

	// Clear all config-related env vars first.
	keys := []string{
		"PORT", "DATABASE_URL", "GOOGLE_CLIENT_ID", "GOOGLE_CLIENT_SECRET",
		"ALLOWED_EMAILS", "ADMIN_EMAILS", "DATA_RETENTION_DAYS", "JWT_SECRET",
	}
	for _, k := range keys {
		os.Unsetenv(k)
	}

	for k, v := range envs {
		t.Setenv(k, v)
	}
}
