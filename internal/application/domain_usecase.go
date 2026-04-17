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

type DomainUseCase struct {
	domainRepo   port.DomainRepository
	certCheckRepo port.DomainCertCheckRepository
	auditRepo    port.AuditLogRepository
	logger       *zap.Logger
}

func NewDomainUseCase(
	domainRepo port.DomainRepository,
	certCheckRepo port.DomainCertCheckRepository,
	auditRepo port.AuditLogRepository,
	logger *zap.Logger,
) *DomainUseCase {
	return &DomainUseCase{
		domainRepo:    domainRepo,
		certCheckRepo: certCheckRepo,
		auditRepo:     auditRepo,
		logger:        logger,
	}
}

func (uc *DomainUseCase) Create(ctx context.Context, d *entity.Domain, actorEmail string) error {
	if err := uc.domainRepo.Create(ctx, d); err != nil {
		return fmt.Errorf("create domain: %w", err)
	}

	afterData, _ := json.Marshal(d)
	if err := uc.auditRepo.Create(ctx, &entity.AuditLog{
		EntityType: "domain",
		EntityID:   d.ID,
		Action:     entity.AuditCreate,
		ActorEmail: actorEmail,
		AfterData:  afterData,
	}); err != nil {
		uc.logger.Error("failed to create audit log", zap.Error(err))
	}

	return nil
}

func (uc *DomainUseCase) Update(ctx context.Context, d *entity.Domain, actorEmail string) error {
	existing, err := uc.domainRepo.GetByID(ctx, d.ID)
	if err != nil {
		return fmt.Errorf("get domain for update: %w", err)
	}
	if existing == nil {
		return fmt.Errorf("domain not found: %s", d.ID)
	}

	beforeData, _ := json.Marshal(existing)
	if err := uc.domainRepo.Update(ctx, d); err != nil {
		return fmt.Errorf("update domain: %w", err)
	}

	afterData, _ := json.Marshal(d)
	if err := uc.auditRepo.Create(ctx, &entity.AuditLog{
		EntityType: "domain",
		EntityID:   d.ID,
		Action:     entity.AuditUpdate,
		ActorEmail: actorEmail,
		BeforeData: beforeData,
		AfterData:  afterData,
	}); err != nil {
		uc.logger.Error("failed to create audit log", zap.Error(err))
	}

	return nil
}

func (uc *DomainUseCase) Delete(ctx context.Context, id uuid.UUID, actorEmail string) error {
	existing, err := uc.domainRepo.GetByID(ctx, id)
	if err != nil {
		return fmt.Errorf("get domain for delete: %w", err)
	}
	if existing == nil {
		return fmt.Errorf("domain not found: %s", id)
	}

	beforeData, _ := json.Marshal(existing)
	if err := uc.domainRepo.Delete(ctx, id); err != nil {
		return fmt.Errorf("delete domain: %w", err)
	}

	if err := uc.auditRepo.Create(ctx, &entity.AuditLog{
		EntityType: "domain",
		EntityID:   id,
		Action:     entity.AuditDelete,
		ActorEmail: actorEmail,
		BeforeData: beforeData,
	}); err != nil {
		uc.logger.Error("failed to create audit log", zap.Error(err))
	}

	return nil
}

func (uc *DomainUseCase) GetByID(ctx context.Context, id uuid.UUID) (*entity.Domain, error) {
	return uc.domainRepo.GetByID(ctx, id)
}

func (uc *DomainUseCase) List(ctx context.Context, limit, offset int) ([]entity.Domain, int, error) {
	return uc.domainRepo.List(ctx, limit, offset)
}

func (uc *DomainUseCase) GetCertChecks(ctx context.Context, domainID uuid.UUID, limit int) ([]entity.DomainCertCheck, error) {
	return uc.certCheckRepo.ListByDomainID(ctx, domainID, limit)
}
