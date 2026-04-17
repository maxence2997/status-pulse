package postgres

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/maxence-charriere/status-pulse/internal/domain/entity"
)

type DomainRepository struct {
	db DBTX
}

func NewDomainRepository(db DBTX) *DomainRepository {
	return &DomainRepository{db: db}
}

func (r *DomainRepository) Create(ctx context.Context, d *entity.Domain) error {
	d.ID = uuid.New()
	now := time.Now()
	d.CreatedAt = now
	d.UpdatedAt = now

	_, err := r.db.Exec(ctx,
		`INSERT INTO domains (id, domain, notify_emails, created_at, updated_at)
		 VALUES ($1, $2, $3, $4, $5)`,
		d.ID, d.Domain, d.NotifyEmails, d.CreatedAt, d.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("insert domain: %w", err)
	}
	return nil
}

func (r *DomainRepository) Update(ctx context.Context, d *entity.Domain) error {
	d.UpdatedAt = time.Now()
	tag, err := r.db.Exec(ctx,
		`UPDATE domains SET domain = $1, notify_emails = $2, updated_at = $3
		 WHERE id = $4`,
		d.Domain, d.NotifyEmails, d.UpdatedAt, d.ID,
	)
	if err != nil {
		return fmt.Errorf("update domain: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("domain not found: %s", d.ID)
	}
	return nil
}

func (r *DomainRepository) Delete(ctx context.Context, id uuid.UUID) error {
	tag, err := r.db.Exec(ctx, `DELETE FROM domains WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("delete domain: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("domain not found: %s", id)
	}
	return nil
}

func (r *DomainRepository) GetByID(ctx context.Context, id uuid.UUID) (*entity.Domain, error) {
	d := &entity.Domain{}
	err := r.db.QueryRow(ctx,
		`SELECT id, domain, notify_emails, created_at, updated_at
		 FROM domains WHERE id = $1`, id,
	).Scan(&d.ID, &d.Domain, &d.NotifyEmails, &d.CreatedAt, &d.UpdatedAt)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get domain by id: %w", err)
	}
	return d, nil
}

func (r *DomainRepository) GetByDomain(ctx context.Context, domain string) (*entity.Domain, error) {
	d := &entity.Domain{}
	err := r.db.QueryRow(ctx,
		`SELECT id, domain, notify_emails, created_at, updated_at
		 FROM domains WHERE domain = $1`, domain,
	).Scan(&d.ID, &d.Domain, &d.NotifyEmails, &d.CreatedAt, &d.UpdatedAt)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get domain by name: %w", err)
	}
	return d, nil
}

func (r *DomainRepository) List(ctx context.Context, limit, offset int) ([]entity.Domain, int, error) {
	var total int
	err := r.db.QueryRow(ctx, `SELECT count(*) FROM domains`).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("count domains: %w", err)
	}

	rows, err := r.db.Query(ctx,
		`SELECT id, domain, notify_emails, created_at, updated_at
		 FROM domains ORDER BY domain ASC LIMIT $1 OFFSET $2`,
		limit, offset,
	)
	if err != nil {
		return nil, 0, fmt.Errorf("list domains: %w", err)
	}
	defer rows.Close()

	var domains []entity.Domain
	for rows.Next() {
		var d entity.Domain
		if err := rows.Scan(&d.ID, &d.Domain, &d.NotifyEmails, &d.CreatedAt, &d.UpdatedAt); err != nil {
			return nil, 0, fmt.Errorf("scan domain: %w", err)
		}
		domains = append(domains, d)
	}
	return domains, total, nil
}

// DomainCertCheckRepository

type DomainCertCheckRepository struct {
	db DBTX
}

func NewDomainCertCheckRepository(db DBTX) *DomainCertCheckRepository {
	return &DomainCertCheckRepository{db: db}
}

func (r *DomainCertCheckRepository) Create(ctx context.Context, c *entity.DomainCertCheck) error {
	c.ID = uuid.New()
	if c.CheckedAt.IsZero() {
		c.CheckedAt = time.Now()
	}

	_, err := r.db.Exec(ctx,
		`INSERT INTO domain_cert_checks (id, domain_id, expires_at, status, error_msg, checked_at)
		 VALUES ($1, $2, $3, $4, $5, $6)`,
		c.ID, c.DomainID, c.ExpiresAt, c.Status, c.ErrorMsg, c.CheckedAt,
	)
	if err != nil {
		return fmt.Errorf("insert cert check: %w", err)
	}
	return nil
}

func (r *DomainCertCheckRepository) GetLatestByDomainID(ctx context.Context, domainID uuid.UUID) (*entity.DomainCertCheck, error) {
	c := &entity.DomainCertCheck{}
	err := r.db.QueryRow(ctx,
		`SELECT id, domain_id, expires_at, status, error_msg, checked_at
		 FROM domain_cert_checks WHERE domain_id = $1
		 ORDER BY checked_at DESC LIMIT 1`, domainID,
	).Scan(&c.ID, &c.DomainID, &c.ExpiresAt, &c.Status, &c.ErrorMsg, &c.CheckedAt)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get latest cert check: %w", err)
	}
	return c, nil
}

func (r *DomainCertCheckRepository) ListByDomainID(ctx context.Context, domainID uuid.UUID, limit int) ([]entity.DomainCertCheck, error) {
	rows, err := r.db.Query(ctx,
		`SELECT id, domain_id, expires_at, status, error_msg, checked_at
		 FROM domain_cert_checks WHERE domain_id = $1
		 ORDER BY checked_at DESC LIMIT $2`, domainID, limit,
	)
	if err != nil {
		return nil, fmt.Errorf("list cert checks: %w", err)
	}
	defer rows.Close()

	var checks []entity.DomainCertCheck
	for rows.Next() {
		var c entity.DomainCertCheck
		if err := rows.Scan(&c.ID, &c.DomainID, &c.ExpiresAt, &c.Status, &c.ErrorMsg, &c.CheckedAt); err != nil {
			return nil, fmt.Errorf("scan cert check: %w", err)
		}
		checks = append(checks, c)
	}
	return checks, nil
}

// DomainCertNotificationRepository

type DomainCertNotificationRepository struct {
	db DBTX
}

func NewDomainCertNotificationRepository(db DBTX) *DomainCertNotificationRepository {
	return &DomainCertNotificationRepository{db: db}
}

func (r *DomainCertNotificationRepository) Create(ctx context.Context, n *entity.DomainCertNotification) error {
	n.ID = uuid.New()
	if n.NotifiedAt.IsZero() {
		n.NotifiedAt = time.Now()
	}

	_, err := r.db.Exec(ctx,
		`INSERT INTO domain_cert_notifications (id, domain_id, days_before, notified_at)
		 VALUES ($1, $2, $3, $4)`,
		n.ID, n.DomainID, n.DaysBefore, n.NotifiedAt,
	)
	if err != nil {
		return fmt.Errorf("insert cert notification: %w", err)
	}
	return nil
}

func (r *DomainCertNotificationRepository) ExistsByDomainAndDays(ctx context.Context, domainID uuid.UUID, daysBefore int) (bool, error) {
	var exists bool
	err := r.db.QueryRow(ctx,
		`SELECT EXISTS(SELECT 1 FROM domain_cert_notifications
		 WHERE domain_id = $1 AND days_before = $2)`,
		domainID, daysBefore,
	).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("check cert notification existence: %w", err)
	}
	return exists, nil
}
