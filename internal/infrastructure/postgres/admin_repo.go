package postgres

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"
)

// AdminRepository manages the admins table.
type AdminRepository struct {
	db          DBTX
	configEmails []string // bootstrap admin emails from config
}

// NewAdminRepository creates a new AdminRepository.
func NewAdminRepository(db DBTX, configEmails []string) *AdminRepository {
	return &AdminRepository{db: db, configEmails: configEmails}
}

// IsAdmin checks if the given email is an admin (in DB or config).
func (r *AdminRepository) IsAdmin(ctx context.Context, email string) (bool, error) {
	// Check config emails first (fast path).
	for _, e := range r.configEmails {
		if strings.EqualFold(e, email) {
			return true, nil
		}
	}

	var exists bool
	err := r.db.QueryRow(ctx,
		`SELECT EXISTS(SELECT 1 FROM admins WHERE LOWER(email) = LOWER($1))`,
		email,
	).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("check admin: %w", err)
	}
	return exists, nil
}

// List returns all admin emails from the DB.
func (r *AdminRepository) List(ctx context.Context) ([]string, error) {
	rows, err := r.db.Query(ctx, `SELECT email FROM admins ORDER BY created_at`)
	if err != nil {
		return nil, fmt.Errorf("list admins: %w", err)
	}
	defer rows.Close()

	var emails []string
	for rows.Next() {
		var email string
		if err := rows.Scan(&email); err != nil {
			return nil, fmt.Errorf("scan admin email: %w", err)
		}
		emails = append(emails, email)
	}
	return emails, rows.Err()
}

// Add inserts an admin email (no-op if already exists).
func (r *AdminRepository) Add(ctx context.Context, email string) error {
	_, err := r.db.Exec(ctx,
		`INSERT INTO admins (id, email) VALUES ($1, $2) ON CONFLICT (email) DO NOTHING`,
		uuid.New(), email,
	)
	if err != nil {
		return fmt.Errorf("add admin: %w", err)
	}
	return nil
}

// Remove deletes an admin email.
func (r *AdminRepository) Remove(ctx context.Context, email string) error {
	_, err := r.db.Exec(ctx, `DELETE FROM admins WHERE LOWER(email) = LOWER($1)`, email)
	if err != nil {
		return fmt.Errorf("remove admin: %w", err)
	}
	return nil
}

// Bootstrap ensures all config admin emails exist in the admins table.
func (r *AdminRepository) Bootstrap(ctx context.Context) error {
	for _, email := range r.configEmails {
		if err := r.Add(ctx, email); err != nil {
			return fmt.Errorf("bootstrap admin %q: %w", email, err)
		}
	}
	return nil
}
