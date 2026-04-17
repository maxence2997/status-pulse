package port

import (
	"context"

	"github.com/google/uuid"
	"github.com/maxence-charriere/status-pulse/internal/domain/entity"
)

type ServiceRepository interface {
	Create(ctx context.Context, s *entity.Service) error
	Update(ctx context.Context, s *entity.Service) error
	Delete(ctx context.Context, id uuid.UUID) error
	GetByID(ctx context.Context, id uuid.UUID) (*entity.Service, error)
	List(ctx context.Context, category string, limit, offset int) ([]entity.Service, int, error)
	ListAll(ctx context.Context) ([]entity.Service, error)
}

type HealthCheckRepository interface {
	Create(ctx context.Context, hc *entity.HealthCheck) error
	GetLatestByServiceID(ctx context.Context, serviceID uuid.UUID) (*entity.HealthCheck, error)
	ListRecentByServiceID(ctx context.Context, serviceID uuid.UUID, limit int) ([]entity.HealthCheck, error)
	DeleteOlderThan(ctx context.Context, days int) (int64, error)
}
