package postgres

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/maxence-charriere/status-pulse/internal/domain/entity"
)

type ServiceRepository struct {
	db DBTX
}

func NewServiceRepository(db DBTX) *ServiceRepository {
	return &ServiceRepository{db: db}
}

func (r *ServiceRepository) Create(ctx context.Context, s *entity.Service) error {
	s.ID = uuid.New()
	now := time.Now()
	s.CreatedAt = now
	s.UpdatedAt = now

	_, err := r.db.Exec(ctx,
		`INSERT INTO services (id, name, category, domain, poll_interval_minutes, notify_emails, created_at, updated_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
		s.ID, s.Name, s.Category, s.Domain, s.PollIntervalMinutes, s.NotifyEmails, s.CreatedAt, s.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("insert service: %w", err)
	}
	return nil
}

func (r *ServiceRepository) Update(ctx context.Context, s *entity.Service) error {
	s.UpdatedAt = time.Now()
	tag, err := r.db.Exec(ctx,
		`UPDATE services SET name = $1, category = $2, domain = $3,
		 poll_interval_minutes = $4, notify_emails = $5, updated_at = $6
		 WHERE id = $7`,
		s.Name, s.Category, s.Domain, s.PollIntervalMinutes, s.NotifyEmails, s.UpdatedAt, s.ID,
	)
	if err != nil {
		return fmt.Errorf("update service: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("service not found: %s", s.ID)
	}
	return nil
}

func (r *ServiceRepository) Delete(ctx context.Context, id uuid.UUID) error {
	tag, err := r.db.Exec(ctx, `DELETE FROM services WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("delete service: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("service not found: %s", id)
	}
	return nil
}

func (r *ServiceRepository) GetByID(ctx context.Context, id uuid.UUID) (*entity.Service, error) {
	s := &entity.Service{}
	err := r.db.QueryRow(ctx,
		`SELECT id, name, category, domain, poll_interval_minutes, notify_emails, created_at, updated_at
		 FROM services WHERE id = $1`, id,
	).Scan(&s.ID, &s.Name, &s.Category, &s.Domain, &s.PollIntervalMinutes, &s.NotifyEmails, &s.CreatedAt, &s.UpdatedAt)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get service by id: %w", err)
	}
	return s, nil
}

func (r *ServiceRepository) List(ctx context.Context, category string, limit, offset int) ([]entity.Service, int, error) {
	var total int
	var countQuery string
	var countArgs []any

	if category != "" {
		countQuery = `SELECT count(*) FROM services WHERE category = $1`
		countArgs = []any{category}
	} else {
		countQuery = `SELECT count(*) FROM services`
	}

	if err := r.db.QueryRow(ctx, countQuery, countArgs...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count services: %w", err)
	}

	var query string
	var args []any
	if category != "" {
		query = `SELECT id, name, category, domain, poll_interval_minutes, notify_emails, created_at, updated_at
			 FROM services WHERE category = $1 ORDER BY name ASC LIMIT $2 OFFSET $3`
		args = []any{category, limit, offset}
	} else {
		query = `SELECT id, name, category, domain, poll_interval_minutes, notify_emails, created_at, updated_at
			 FROM services ORDER BY name ASC LIMIT $1 OFFSET $2`
		args = []any{limit, offset}
	}

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("list services: %w", err)
	}
	defer rows.Close()

	var services []entity.Service
	for rows.Next() {
		var s entity.Service
		if err := rows.Scan(&s.ID, &s.Name, &s.Category, &s.Domain, &s.PollIntervalMinutes, &s.NotifyEmails, &s.CreatedAt, &s.UpdatedAt); err != nil {
			return nil, 0, fmt.Errorf("scan service: %w", err)
		}
		services = append(services, s)
	}
	return services, total, nil
}

func (r *ServiceRepository) ListAll(ctx context.Context) ([]entity.Service, error) {
	rows, err := r.db.Query(ctx,
		`SELECT id, name, category, domain, poll_interval_minutes, notify_emails, created_at, updated_at
		 FROM services ORDER BY name ASC`,
	)
	if err != nil {
		return nil, fmt.Errorf("list all services: %w", err)
	}
	defer rows.Close()

	var services []entity.Service
	for rows.Next() {
		var s entity.Service
		if err := rows.Scan(&s.ID, &s.Name, &s.Category, &s.Domain, &s.PollIntervalMinutes, &s.NotifyEmails, &s.CreatedAt, &s.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan service: %w", err)
		}
		services = append(services, s)
	}
	return services, nil
}

// HealthCheckRepository

type HealthCheckRepository struct {
	db DBTX
}

func NewHealthCheckRepository(db DBTX) *HealthCheckRepository {
	return &HealthCheckRepository{db: db}
}

func (r *HealthCheckRepository) Create(ctx context.Context, hc *entity.HealthCheck) error {
	hc.ID = uuid.New()
	if hc.CheckedAt.IsZero() {
		hc.CheckedAt = time.Now()
	}

	_, err := r.db.Exec(ctx,
		`INSERT INTO health_checks
		 (id, service_id, basic_status, deep_status, reported_status, effective_status,
		  need_verify, need_verify_reason, raw_response, checked_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`,
		hc.ID, hc.ServiceID, hc.BasicStatus, hc.DeepStatus, hc.ReportedStatus,
		hc.EffectiveStatus, hc.NeedVerify, hc.NeedVerifyReason, hc.RawResponse, hc.CheckedAt,
	)
	if err != nil {
		return fmt.Errorf("insert health check: %w", err)
	}
	return nil
}

func (r *HealthCheckRepository) GetLatestByServiceID(ctx context.Context, serviceID uuid.UUID) (*entity.HealthCheck, error) {
	hc := &entity.HealthCheck{}
	err := r.db.QueryRow(ctx,
		`SELECT id, service_id, basic_status, deep_status, reported_status, effective_status,
		        need_verify, need_verify_reason, raw_response, checked_at
		 FROM health_checks WHERE service_id = $1
		 ORDER BY checked_at DESC LIMIT 1`, serviceID,
	).Scan(&hc.ID, &hc.ServiceID, &hc.BasicStatus, &hc.DeepStatus, &hc.ReportedStatus,
		&hc.EffectiveStatus, &hc.NeedVerify, &hc.NeedVerifyReason, &hc.RawResponse, &hc.CheckedAt)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get latest health check: %w", err)
	}
	return hc, nil
}

func (r *HealthCheckRepository) ListRecentByServiceID(ctx context.Context, serviceID uuid.UUID, limit int) ([]entity.HealthCheck, error) {
	rows, err := r.db.Query(ctx,
		`SELECT id, service_id, basic_status, deep_status, reported_status, effective_status,
		        need_verify, need_verify_reason, raw_response, checked_at
		 FROM health_checks WHERE service_id = $1
		 ORDER BY checked_at DESC LIMIT $2`, serviceID, limit,
	)
	if err != nil {
		return nil, fmt.Errorf("list health checks: %w", err)
	}
	defer rows.Close()

	var checks []entity.HealthCheck
	for rows.Next() {
		var hc entity.HealthCheck
		if err := rows.Scan(&hc.ID, &hc.ServiceID, &hc.BasicStatus, &hc.DeepStatus, &hc.ReportedStatus,
			&hc.EffectiveStatus, &hc.NeedVerify, &hc.NeedVerifyReason, &hc.RawResponse, &hc.CheckedAt); err != nil {
			return nil, fmt.Errorf("scan health check: %w", err)
		}
		checks = append(checks, hc)
	}
	return checks, nil
}

func (r *HealthCheckRepository) DeleteOlderThan(ctx context.Context, days int) (int64, error) {
	tag, err := r.db.Exec(ctx,
		`DELETE FROM health_checks WHERE checked_at < now() - make_interval(days => $1)`, days,
	)
	if err != nil {
		return 0, fmt.Errorf("delete old health checks: %w", err)
	}
	return tag.RowsAffected(), nil
}
