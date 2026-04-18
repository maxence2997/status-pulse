package handler

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/maxence2997/status-pulse/internal/adapter/http/middleware"
	"github.com/maxence2997/status-pulse/internal/application"
	"github.com/maxence2997/status-pulse/internal/domain/entity"
	"github.com/maxence2997/status-pulse/internal/domain/port"
)

type ServiceHandler struct {
	serviceUC     *application.ServiceUseCase
	healthChecker port.HealthChecker
	logger        *zap.Logger
}

func NewServiceHandler(serviceUC *application.ServiceUseCase, healthChecker port.HealthChecker, logger *zap.Logger) *ServiceHandler {
	return &ServiceHandler{serviceUC: serviceUC, healthChecker: healthChecker, logger: logger}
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
		Name                string `json:"name"`
		Category            string `json:"category"`
		Domain              string `json:"domain"`
		PollIntervalMinutes int    `json:"poll_interval_minutes"`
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
		Name                string `json:"name"`
		Category            string `json:"category"`
		Domain              string `json:"domain"`
		PollIntervalMinutes int    `json:"poll_interval_minutes"`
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

// Check performs a pre-check health probe against the given hostname.
func (h *ServiceHandler) Check(c *gin.Context) {
	var req struct {
		Hostname string `json:"hostname"`
	}
	if err := c.ShouldBindJSON(&req); err != nil || req.Hostname == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "hostname is required"})
		return
	}

	result := h.healthChecker.Check(c.Request.Context(), req.Hostname, time.Time{})

	// Stage 1 failure.
	if result.Error != nil && result.DeepResponse == nil {
		c.JSON(http.StatusOK, gin.H{"ok": false, "error": "health check failed: " + result.Error.Error()})
		return
	}

	if result.BasicStatusCode != http.StatusOK {
		c.JSON(http.StatusOK, gin.H{"ok": false, "error": "health check failed: unexpected status " + http.StatusText(result.BasicStatusCode)})
		return
	}

	// Stage 2: deep response validation.
	deep := result.DeepResponse
	if deep == nil {
		msg := "health/pulse returned no response"
		if result.Error != nil {
			msg = result.Error.Error()
		}
		c.JSON(http.StatusOK, gin.H{"ok": false, "error": msg})
		return
	}

	// Validate required fields.
	if deep.Service == "" {
		c.JSON(http.StatusOK, gin.H{"ok": false, "error": "health/pulse missing required field: service"})
		return
	}
	if deep.Version == "" {
		c.JSON(http.StatusOK, gin.H{"ok": false, "error": "health/pulse missing required field: version"})
		return
	}
	if deep.Status == "" {
		c.JSON(http.StatusOK, gin.H{"ok": false, "error": "health/pulse missing required field: status"})
		return
	}
	if len(deep.Dependencies) == 0 {
		c.JSON(http.StatusOK, gin.H{"ok": false, "error": "health/pulse missing required field: dependencies"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"ok": true, "health_response": deep})
}
