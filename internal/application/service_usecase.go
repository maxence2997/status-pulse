package application

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/maxence-charriere/status-pulse/internal/domain/entity"
	"github.com/maxence-charriere/status-pulse/internal/domain/port"
)

type ServiceUseCase struct {
	serviceRepo    port.ServiceRepository
	domainRepo     port.DomainRepository
	healthCheckRepo port.HealthCheckRepository
	auditRepo      port.AuditLogRepository
	logger         *zap.Logger
}

func NewServiceUseCase(
	serviceRepo port.ServiceRepository,
	domainRepo port.DomainRepository,
	healthCheckRepo port.HealthCheckRepository,
	auditRepo port.AuditLogRepository,
	logger *zap.Logger,
) *ServiceUseCase {
	return &ServiceUseCase{
		serviceRepo:     serviceRepo,
		domainRepo:      domainRepo,
		healthCheckRepo: healthCheckRepo,
		auditRepo:       auditRepo,
		logger:          logger,
	}
}

func (uc *ServiceUseCase) Create(ctx context.Context, s *entity.Service, actorEmail string) error {
	if err := uc.serviceRepo.Create(ctx, s); err != nil {
		return fmt.Errorf("create service: %w", err)
	}

	// Domain linkage: auto-create or append notify emails.
	if err := uc.linkDomain(ctx, s, actorEmail); err != nil {
		uc.logger.Error("domain linkage failed", zap.Error(err), zap.String("domain", s.Domain))
	}

	afterData, _ := json.Marshal(s)
	if err := uc.auditRepo.Create(ctx, &entity.AuditLog{
		EntityType: "service",
		EntityID:   s.ID,
		Action:     entity.AuditCreate,
		ActorEmail: actorEmail,
		AfterData:  afterData,
	}); err != nil {
		uc.logger.Error("failed to create audit log", zap.Error(err))
	}

	return nil
}

func (uc *ServiceUseCase) linkDomain(ctx context.Context, s *entity.Service, actorEmail string) error {
	existing, err := uc.domainRepo.GetByDomain(ctx, s.Domain)
	if err != nil {
		return fmt.Errorf("check domain existence: %w", err)
	}

	if existing == nil {
		// Create new domain monitoring entry.
		d := &entity.Domain{
			Domain:       s.Domain,
			NotifyEmails: s.NotifyEmails,
		}
		if err := uc.domainRepo.Create(ctx, d); err != nil {
			return fmt.Errorf("auto-create domain: %w", err)
		}
		uc.logger.Info("auto-created domain monitoring",
			zap.String("domain", s.Domain),
			zap.String("triggered_by", s.Name),
			zap.String("actor", actorEmail),
		)
		return nil
	}

	// Append missing notify emails.
	emailSet := make(map[string]bool)
	for _, e := range existing.NotifyEmails {
		emailSet[e] = true
	}
	var added bool
	for _, e := range s.NotifyEmails {
		if !emailSet[e] {
			existing.NotifyEmails = append(existing.NotifyEmails, e)
			emailSet[e] = true
			added = true
		}
	}
	if added {
		if err := uc.domainRepo.Update(ctx, existing); err != nil {
			return fmt.Errorf("append domain notify emails: %w", err)
		}
		uc.logger.Info("appended notify emails to domain",
			zap.String("domain", s.Domain),
			zap.String("triggered_by", s.Name),
			zap.String("actor", actorEmail),
		)
	}

	return nil
}

func (uc *ServiceUseCase) Update(ctx context.Context, s *entity.Service, actorEmail string) error {
	existing, err := uc.serviceRepo.GetByID(ctx, s.ID)
	if err != nil {
		return fmt.Errorf("get service for update: %w", err)
	}
	if existing == nil {
		return fmt.Errorf("service not found: %s", s.ID)
	}

	beforeData, _ := json.Marshal(existing)
	if err := uc.serviceRepo.Update(ctx, s); err != nil {
		return fmt.Errorf("update service: %w", err)
	}

	afterData, _ := json.Marshal(s)
	if err := uc.auditRepo.Create(ctx, &entity.AuditLog{
		EntityType: "service",
		EntityID:   s.ID,
		Action:     entity.AuditUpdate,
		ActorEmail: actorEmail,
		BeforeData: beforeData,
		AfterData:  afterData,
	}); err != nil {
		uc.logger.Error("failed to create audit log", zap.Error(err))
	}

	return nil
}

func (uc *ServiceUseCase) Delete(ctx context.Context, id uuid.UUID, actorEmail string) error {
	existing, err := uc.serviceRepo.GetByID(ctx, id)
	if err != nil {
		return fmt.Errorf("get service for delete: %w", err)
	}
	if existing == nil {
		return fmt.Errorf("service not found: %s", id)
	}

	beforeData, _ := json.Marshal(existing)
	if err := uc.serviceRepo.Delete(ctx, id); err != nil {
		return fmt.Errorf("delete service: %w", err)
	}

	if err := uc.auditRepo.Create(ctx, &entity.AuditLog{
		EntityType: "service",
		EntityID:   id,
		Action:     entity.AuditDelete,
		ActorEmail: actorEmail,
		BeforeData: beforeData,
	}); err != nil {
		uc.logger.Error("failed to create audit log", zap.Error(err))
	}

	return nil
}

func (uc *ServiceUseCase) GetByID(ctx context.Context, id uuid.UUID) (*entity.Service, error) {
	return uc.serviceRepo.GetByID(ctx, id)
}

func (uc *ServiceUseCase) List(ctx context.Context, category string, limit, offset int) ([]entity.Service, int, error) {
	return uc.serviceRepo.List(ctx, category, limit, offset)
}

func (uc *ServiceUseCase) GetLatestHealthCheck(ctx context.Context, serviceID uuid.UUID) (*entity.HealthCheck, error) {
	return uc.healthCheckRepo.GetLatestByServiceID(ctx, serviceID)
}

func (uc *ServiceUseCase) GetRecentHealthChecks(ctx context.Context, serviceID uuid.UUID, limit int) ([]entity.HealthCheck, error) {
	return uc.healthCheckRepo.ListRecentByServiceID(ctx, serviceID, limit)
}
