package postgres

import (
	"os"
	"testing"
)

func TestRunMigrations(t *testing.T) {
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://statuspulse:statuspulse@localhost:5432/statuspulse?sslmode=disable"
	}

	if err := RunMigrations(dbURL); err != nil {
		t.Fatalf("migration up failed: %v", err)
	}

	// Run again — should be idempotent (ErrNoChange).
	if err := RunMigrations(dbURL); err != nil {
		t.Fatalf("idempotent migration failed: %v", err)
	}
}
