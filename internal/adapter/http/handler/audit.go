package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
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

func (h *AuditHandler) List(c *gin.Context) {
	entityType := c.Query("entity_type")
	entityIDStr := c.Query("entity_id")

	if entityType == "" || entityIDStr == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "entity_type and entity_id are required"})
		return
	}

	entityID, err := uuid.Parse(entityIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid entity_id"})
		return
	}

	limit, offset := parsePagination(c)
	logs, total, err := h.auditUC.ListByEntity(c.Request.Context(), entityType, entityID, limit, offset)
	if err != nil {
		h.logger.Error("list audit logs", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list audit logs"})
		return
	}

	c.JSON(http.StatusOK, paginatedResponse{Data: logs, Total: total, Limit: limit, Offset: offset})
}
