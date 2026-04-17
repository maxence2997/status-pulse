package port

import (
	"context"

	"github.com/google/uuid"
	"github.com/maxence-charriere/status-pulse/internal/domain/entity"
)

type DomainRepository interface {
	Create(ctx context.Context, d *entity.Domain) error
	Update(ctx context.Context, d *entity.Domain) error
	Delete(ctx context.Context, id uuid.UUID) error
	GetByID(ctx context.Context, id uuid.UUID) (*entity.Domain, error)
	GetByDomain(ctx context.Context, domain string) (*entity.Domain, error)
	List(ctx context.Context, limit, offset int) ([]entity.Domain, int, error)
}

type DomainCertCheckRepository interface {
	Create(ctx context.Context, c *entity.DomainCertCheck) error
	GetLatestByDomainID(ctx context.Context, domainID uuid.UUID) (*entity.DomainCertCheck, error)
	ListByDomainID(ctx context.Context, domainID uuid.UUID, limit int) ([]entity.DomainCertCheck, error)
}

type DomainCertNotificationRepository interface {
	Create(ctx context.Context, n *entity.DomainCertNotification) error
	ExistsByDomainAndDays(ctx context.Context, domainID uuid.UUID, daysBefore int) (bool, error)
}
