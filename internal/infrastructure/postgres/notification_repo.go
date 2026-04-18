package postgres

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/maxence2997/status-pulse/internal/domain/entity"
)

type NotificationSubscriptionRepository struct {
	db DBTX
}

func NewNotificationSubscriptionRepository(db DBTX) *NotificationSubscriptionRepository {
	return &NotificationSubscriptionRepository{db: db}
}

func (r *NotificationSubscriptionRepository) Create(ctx context.Context, s *entity.NotificationSubscription) error {
	s.ID = uuid.New()
	if s.CreatedAt.IsZero() {
		s.CreatedAt = time.Now()
	}

	_, err := r.db.Exec(ctx,
		`INSERT INTO notification_subscriptions (id, user_email, entity_type, entity_id, channel, config, created_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $7)`,
		s.ID, s.UserEmail, s.EntityType, s.EntityID, s.Channel, s.Config, s.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("insert notification subscription: %w", err)
	}
	return nil
}

func (r *NotificationSubscriptionRepository) Delete(ctx context.Context, id uuid.UUID) error {
	tag, err := r.db.Exec(ctx, `DELETE FROM notification_subscriptions WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("delete notification subscription: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("notification subscription not found: %s", id)
	}
	return nil
}

func (r *NotificationSubscriptionRepository) ListByUserEmail(ctx context.Context, email string) ([]entity.NotificationSubscription, error) {
	rows, err := r.db.Query(ctx,
		`SELECT id, user_email, entity_type, entity_id, channel, config, created_at
		 FROM notification_subscriptions WHERE user_email = $1
		 ORDER BY created_at DESC`, email,
	)
	if err != nil {
		return nil, fmt.Errorf("list subscriptions by user: %w", err)
	}
	defer rows.Close()

	var subs []entity.NotificationSubscription
	for rows.Next() {
		var s entity.NotificationSubscription
		if err := rows.Scan(&s.ID, &s.UserEmail, &s.EntityType, &s.EntityID, &s.Channel, &s.Config, &s.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan subscription: %w", err)
		}
		subs = append(subs, s)
	}
	return subs, nil
}

func (r *NotificationSubscriptionRepository) ListByEntity(ctx context.Context, entityType string, entityID uuid.UUID) ([]entity.NotificationSubscription, error) {
	rows, err := r.db.Query(ctx,
		`SELECT id, user_email, entity_type, entity_id, channel, config, created_at
		 FROM notification_subscriptions WHERE entity_type = $1 AND entity_id = $2
		 ORDER BY created_at DESC`, entityType, entityID,
	)
	if err != nil {
		return nil, fmt.Errorf("list subscriptions by entity: %w", err)
	}
	defer rows.Close()

	var subs []entity.NotificationSubscription
	for rows.Next() {
		var s entity.NotificationSubscription
		if err := rows.Scan(&s.ID, &s.UserEmail, &s.EntityType, &s.EntityID, &s.Channel, &s.Config, &s.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan subscription: %w", err)
		}
		subs = append(subs, s)
	}
	return subs, nil
}

// AuditLogRepository

type AuditLogRepository struct {
	db DBTX
}

func NewAuditLogRepository(db DBTX) *AuditLogRepository {
	return &AuditLogRepository{db: db}
}

func (r *AuditLogRepository) Create(ctx context.Context, log *entity.AuditLog) error {
	log.ID = uuid.New()
	if log.CreatedAt.IsZero() {
		log.CreatedAt = time.Now()
	}

	_, err := r.db.Exec(ctx,
		`INSERT INTO audit_logs (id, entity_type, entity_id, action, actor_email, before_data, after_data, created_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
		log.ID, log.EntityType, log.EntityID, log.Action, log.ActorEmail, log.BeforeData, log.AfterData, log.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("insert audit log: %w", err)
	}
	return nil
}

func (r *AuditLogRepository) ListByEntity(ctx context.Context, entityType string, entityID uuid.UUID, limit, offset int) ([]entity.AuditLog, int, error) {
	var total int
	err := r.db.QueryRow(ctx,
		`SELECT count(*) FROM audit_logs WHERE entity_type = $1 AND entity_id = $2`,
		entityType, entityID,
	).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("count audit logs: %w", err)
	}

	rows, err := r.db.Query(ctx,
		`SELECT id, entity_type, entity_id, action, actor_email, before_data, after_data, created_at
		 FROM audit_logs WHERE entity_type = $1 AND entity_id = $2
		 ORDER BY created_at DESC LIMIT $3 OFFSET $4`,
		entityType, entityID, limit, offset,
	)
	if err != nil {
		return nil, 0, fmt.Errorf("list audit logs: %w", err)
	}
	defer rows.Close()

	var logs []entity.AuditLog
	for rows.Next() {
		var l entity.AuditLog
		if err := rows.Scan(&l.ID, &l.EntityType, &l.EntityID, &l.Action, &l.ActorEmail, &l.BeforeData, &l.AfterData, &l.CreatedAt); err != nil {
			return nil, 0, fmt.Errorf("scan audit log: %w", err)
		}
		logs = append(logs, l)
	}
	return logs, total, nil
}
