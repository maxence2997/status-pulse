package postgres

import (
	"context"
	"os"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

func testDB(t *testing.T) *pgxpool.Pool {
	t.Helper()
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://statuspulse:statuspulse@localhost:5432/statuspulse?sslmode=disable"
	}
	pool, err := NewPool(context.Background(), dbURL)
	if err != nil {
		t.Fatalf("failed to create pool: %v", err)
	}
	t.Cleanup(func() {
		cleanDB(t, pool)
		pool.Close()
	})
	cleanDB(t, pool)
	return pool
}

func cleanDB(t *testing.T, pool *pgxpool.Pool) {
	t.Helper()
	ctx := context.Background()
	tables := []string{
		"audit_logs",
		"notification_subscriptions",
		"incident_updates",
		"incident_services",
		"incidents",
		"health_checks",
		"domain_cert_notifications",
		"domain_cert_checks",
		"services",
		"domains",
	}
	for _, table := range tables {
		if _, err := pool.Exec(ctx, "DELETE FROM "+table); err != nil {
			t.Fatalf("failed to clean table %s: %v", table, err)
		}
	}
}
