package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/maxence2997/status-pulse/internal/adapter/http/middleware"
	"github.com/maxence2997/status-pulse/internal/application"
	"github.com/maxence2997/status-pulse/internal/domain/entity"
)

type ServiceHandler struct {
	serviceUC *application.ServiceUseCase
	logger    *zap.Logger
}

func NewServiceHandler(serviceUC *application.ServiceUseCase, logger *zap.Logger) *ServiceHandler {
	return &ServiceHandler{serviceUC: serviceUC, logger: logger}
}

func (h *ServiceHandler) ListCategories(c *gin.Context) {
	c.JSON(http.StatusOK, entity.PredefinedCategories)
}

func (h *ServiceHandler) List(c *gin.Context) {
	category := c.Query("category")
	limit, offset := parsePagination(c)

	services, total, err := h.serviceUC.List(c.Request.Context(), category, limit, offset)
	if err != nil {
		h.logger.Error("list services", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list services"})
		return
	}
	c.JSON(http.StatusOK, paginatedResponse{Data: services, Total: total, Limit: limit, Offset: offset})
}

func (h *ServiceHandler) GetByID(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid service ID"})
		return
	}

	svc, err := h.serviceUC.GetByID(c.Request.Context(), id)
	if err != nil {
		h.logger.Error("get service", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get service"})
		return
	}
	if svc == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "service not found"})
		return
	}

	latest, _ := h.serviceUC.GetLatestHealthCheck(c.Request.Context(), id)

	c.JSON(http.StatusOK, gin.H{
		"service":             svc,
		"latest_health_check": latest,
	})
}

func (h *ServiceHandler) GetHealthChecks(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid service ID"})
		return
	}

	checks, err := h.serviceUC.GetRecentHealthChecks(c.Request.Context(), id, 90)
	if err != nil {
		h.logger.Error("get health checks", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get health checks"})
		return
	}
	c.JSON(http.StatusOK, checks)
}

func (h *ServiceHandler) Create(c *gin.Context) {
	var req struct {
		Name                string   `json:"name"`
		Category            string   `json:"category"`
		Domain              string   `json:"domain"`
		PollIntervalMinutes int      `json:"poll_interval_minutes"`
		NotifyEmails        []string `json:"notify_emails"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}
	if req.Name == "" || req.Domain == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "name and domain are required"})
		return
	}
	if req.Category == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "category is required"})
		return
	}
	if req.PollIntervalMinutes < 1 || req.PollIntervalMinutes > 15 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "poll_interval_minutes must be 1-15"})
		return
	}

	svc := &entity.Service{
		Name:                req.Name,
		Category:            req.Category,
		Domain:              req.Domain,
		PollIntervalMinutes: req.PollIntervalMinutes,
		NotifyEmails:        req.NotifyEmails,
	}
	if svc.NotifyEmails == nil {
		svc.NotifyEmails = []string{}
	}

	email := middleware.UserEmailFromContext(c)
	if err := h.serviceUC.Create(c.Request.Context(), svc, email); err != nil {
		h.logger.Error("create service", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create service"})
		return
	}
	c.JSON(http.StatusCreated, svc)
}

func (h *ServiceHandler) Update(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid service ID"})
		return
	}

	var req struct {
		Name                string   `json:"name"`
		Category            string   `json:"category"`
		Domain              string   `json:"domain"`
		PollIntervalMinutes int      `json:"poll_interval_minutes"`
		NotifyEmails        []string `json:"notify_emails"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	svc := &entity.Service{
		ID:                  id,
		Name:                req.Name,
		Category:            req.Category,
		Domain:              req.Domain,
		PollIntervalMinutes: req.PollIntervalMinutes,
		NotifyEmails:        req.NotifyEmails,
	}
	if svc.NotifyEmails == nil {
		svc.NotifyEmails = []string{}
	}

	email := middleware.UserEmailFromContext(c)
	if err := h.serviceUC.Update(c.Request.Context(), svc, email); err != nil {
		h.logger.Error("update service", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update service"})
		return
	}
	c.JSON(http.StatusOK, svc)
}

func (h *ServiceHandler) Delete(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid service ID"})
		return
	}

	email := middleware.UserEmailFromContext(c)
	if err := h.serviceUC.Delete(c.Request.Context(), id, email); err != nil {
		h.logger.Error("delete service", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete service"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "deleted"})
}
