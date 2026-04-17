package handler

import (
	"net/http"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/maxence-charriere/status-pulse/internal/application"
)

type AuditHandler struct {
	auditUC *application.AuditUseCase
	logger  *zap.Logger
}

func NewAuditHandler(auditUC *application.AuditUseCase, logger *zap.Logger) *AuditHandler {
	return &AuditHandler{auditUC: auditUC, logger: logger}
}

func (h *AuditHandler) List(w http.ResponseWriter, r *http.Request) {
	entityType := r.URL.Query().Get("entity_type")
	entityIDStr := r.URL.Query().Get("entity_id")

	if entityType == "" || entityIDStr == "" {
		writeError(w, http.StatusBadRequest, "entity_type and entity_id are required")
		return
	}

	entityID, err := uuid.Parse(entityIDStr)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid entity_id")
		return
	}

	limit, offset := parsePagination(r)
	logs, total, err := h.auditUC.ListByEntity(r.Context(), entityType, entityID, limit, offset)
	if err != nil {
		h.logger.Error("list audit logs", zap.Error(err))
		writeError(w, http.StatusInternalServerError, "failed to list audit logs")
		return
	}

	writeJSON(w, http.StatusOK, paginatedResponse{Data: logs, Total: total, Limit: limit, Offset: offset})
}
