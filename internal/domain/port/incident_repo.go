package port

import (
	"context"

	"github.com/google/uuid"
	"github.com/maxence-charriere/status-pulse/internal/domain/entity"
)

type IncidentRepository interface {
	Create(ctx context.Context, i *entity.Incident) error
	Update(ctx context.Context, i *entity.Incident) error
	GetByID(ctx context.Context, id uuid.UUID) (*entity.Incident, error)
	ListActive(ctx context.Context) ([]entity.Incident, error)
	ListByServiceID(ctx context.Context, serviceID uuid.UUID) ([]entity.Incident, error)
}

type IncidentUpdateRepository interface {
	Create(ctx context.Context, u *entity.IncidentUpdate) error
	ListByIncidentID(ctx context.Context, incidentID uuid.UUID) ([]entity.IncidentUpdate, error)
}
