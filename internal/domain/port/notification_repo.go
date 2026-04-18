package port

import (
	"context"

	"github.com/google/uuid"
	"github.com/maxence2997/status-pulse/internal/domain/entity"
)

type NotificationSubscriptionRepository interface {
	Create(ctx context.Context, s *entity.NotificationSubscription) error
	Delete(ctx context.Context, id uuid.UUID) error
	ListByUserEmail(ctx context.Context, email string) ([]entity.NotificationSubscription, error)
	ListByEntity(ctx context.Context, entityType string, entityID uuid.UUID) ([]entity.NotificationSubscription, error)
}

type AuditLogRepository interface {
	Create(ctx context.Context, log *entity.AuditLog) error
	ListByEntity(ctx context.Context, entityType string, entityID uuid.UUID, limit, offset int) ([]entity.AuditLog, int, error)
}
