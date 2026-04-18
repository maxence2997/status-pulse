package postgres

import (
	"context"
	"fmt"
	"os"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func testPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://statuspulse:statuspulse@localhost:5432/statuspulse?sslmode=disable"
	}
	pool, err := NewPool(context.Background(), dbURL)
	if err != nil {
		t.Fatalf("failed to create pool: %v", err)
	}
	t.Cleanup(pool.Close)
	return pool
}

func TestNewPool_Connect(t *testing.T) {
	pool := testPool(t)

	var result int
	err := pool.QueryRow(context.Background(), "SELECT 1").Scan(&result)
	if err != nil {
		t.Fatalf("query failed: %v", err)
	}
	if result != 1 {
		t.Errorf("got %d, want 1", result)
	}
}

func TestWithTx_Commit(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()

	tableName := "test_tx_commit"
	pool.Exec(ctx, fmt.Sprintf("DROP TABLE IF EXISTS %s", tableName))
	pool.Exec(ctx, fmt.Sprintf("CREATE TABLE %s (val INT)", tableName))
	t.Cleanup(func() {
		pool.Exec(ctx, fmt.Sprintf("DROP TABLE IF EXISTS %s", tableName))
	})

	err := WithTx(ctx, pool, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, fmt.Sprintf("INSERT INTO %s (val) VALUES ($1)", tableName), 42)
		return err
	})
	if err != nil {
		t.Fatalf("WithTx commit failed: %v", err)
	}

	var val int
	err = pool.QueryRow(ctx, fmt.Sprintf("SELECT val FROM %s", tableName)).Scan(&val)
	if err != nil {
		t.Fatalf("read after commit failed: %v", err)
	}
	if val != 42 {
		t.Errorf("got %d, want 42", val)
	}
}

func TestWithTx_Rollback(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()

	tableName := "test_tx_rollback"
	pool.Exec(ctx, fmt.Sprintf("DROP TABLE IF EXISTS %s", tableName))
	pool.Exec(ctx, fmt.Sprintf("CREATE TABLE %s (val INT)", tableName))
	t.Cleanup(func() {
		pool.Exec(ctx, fmt.Sprintf("DROP TABLE IF EXISTS %s", tableName))
	})

	err := WithTx(ctx, pool, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, fmt.Sprintf("INSERT INTO %s (val) VALUES ($1)", tableName), 99)
		if err != nil {
			return err
		}
		return fmt.Errorf("intentional rollback")
	})
	if err == nil {
		t.Fatal("expected error from WithTx")
	}

	var count int
	err = pool.QueryRow(ctx, fmt.Sprintf("SELECT count(*) FROM %s", tableName)).Scan(&count)
	if err != nil {
		t.Fatalf("count query failed: %v", err)
	}
	if count != 0 {
		t.Errorf("got count %d, want 0 after rollback", count)
	}
}
