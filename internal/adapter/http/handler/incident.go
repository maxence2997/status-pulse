package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/maxence-charriere/status-pulse/internal/adapter/http/middleware"
	"github.com/maxence-charriere/status-pulse/internal/application"
	"github.com/maxence-charriere/status-pulse/internal/domain/entity"
)

type IncidentHandler struct {
	incidentUC *application.IncidentUseCase
	logger     *zap.Logger
}

func NewIncidentHandler(incidentUC *application.IncidentUseCase, logger *zap.Logger) *IncidentHandler {
	return &IncidentHandler{incidentUC: incidentUC, logger: logger}
}

func (h *IncidentHandler) ListActive(c *gin.Context) {
	incidents, err := h.incidentUC.ListActive(c.Request.Context())
	if err != nil {
		h.logger.Error("list active incidents", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list incidents"})
		return
	}
	c.JSON(http.StatusOK, incidents)
}

func (h *IncidentHandler) GetByID(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid incident ID"})
		return
	}

	incident, updates, err := h.incidentUC.GetByID(c.Request.Context(), id)
	if err != nil {
		h.logger.Error("get incident", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get incident"})
		return
	}
	if incident == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "incident not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"incident": incident,
		"updates":  updates,
	})
}

func (h *IncidentHandler) Create(c *gin.Context) {
	var req struct {
		Title       string      `json:"title"`
		Description string      `json:"description"`
		ServiceIDs  []uuid.UUID `json:"service_ids"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}
	if req.Title == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "title is required"})
		return
	}

	email := middleware.UserEmailFromContext(c)
	incident := &entity.Incident{
		Title:       req.Title,
		Description: req.Description,
		ServiceIDs:  req.ServiceIDs,
		CreatedBy:   email,
	}

	if err := h.incidentUC.Create(c.Request.Context(), incident); err != nil {
		h.logger.Error("create incident", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create incident"})
		return
	}
	c.JSON(http.StatusCreated, incident)
}

func (h *IncidentHandler) AddUpdate(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid incident ID"})
		return
	}

	var req struct {
		Status  entity.IncidentStatus `json:"status"`
		Message string                `json:"message"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	email := middleware.UserEmailFromContext(c)
	update := &entity.IncidentUpdate{
		IncidentID: id,
		Status:     req.Status,
		Message:    req.Message,
		CreatedBy:  email,
	}

	if err := h.incidentUC.AddUpdate(c.Request.Context(), update); err != nil {
		h.logger.Error("add incident update", zap.Error(err))
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, update)
}
