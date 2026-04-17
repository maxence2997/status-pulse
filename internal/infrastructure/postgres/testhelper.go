package postgres

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

// TestPool wraps a pgxpool.Pool for use in integration tests across packages.
type TestPool struct {
	Pool *pgxpool.Pool
}

// NewTestPool creates a test database pool and cleans all tables.
func NewTestPool(t *testing.T, databaseURL string) *TestPool {
	t.Helper()
	pool, err := NewPool(context.Background(), databaseURL)
	if err != nil {
		t.Fatalf("failed to create pool: %v", err)
	}

	tp := &TestPool{Pool: pool}
	tp.Clean(t)
	t.Cleanup(func() {
		tp.Clean(t)
		pool.Close()
	})
	return tp
}

// Clean deletes all data from all application tables.
func (tp *TestPool) Clean(t *testing.T) {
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
		if _, err := tp.Pool.Exec(ctx, "DELETE FROM "+table); err != nil {
			t.Fatalf("failed to clean table %s: %v", table, err)
		}
	}
}
