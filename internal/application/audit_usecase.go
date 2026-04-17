package application

import (
	"context"

	"github.com/google/uuid"

	"github.com/maxence-charriere/status-pulse/internal/domain/entity"
	"github.com/maxence-charriere/status-pulse/internal/domain/port"
)

type AuditUseCase struct {
	auditRepo port.AuditLogRepository
}

func NewAuditUseCase(auditRepo port.AuditLogRepository) *AuditUseCase {
	return &AuditUseCase{auditRepo: auditRepo}
}

func (uc *AuditUseCase) ListByEntity(ctx context.Context, entityType string, entityID uuid.UUID, limit, offset int) ([]entity.AuditLog, int, error) {
	return uc.auditRepo.ListByEntity(ctx, entityType, entityID, limit, offset)
}
