package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/maxence2997/status-pulse/internal/adapter/http/middleware"
	"github.com/maxence2997/status-pulse/internal/application"
	"github.com/maxence2997/status-pulse/internal/domain/entity"
	"github.com/maxence2997/status-pulse/internal/domain/port"
)

type DomainHandler struct {
	domainUC    *application.DomainUseCase
	certChecker port.CertChecker
	logger      *zap.Logger
}

func NewDomainHandler(domainUC *application.DomainUseCase, certChecker port.CertChecker, logger *zap.Logger) *DomainHandler {
	return &DomainHandler{domainUC: domainUC, certChecker: certChecker, logger: logger}
}

func (h *DomainHandler) List(c *gin.Context) {
	limit, offset := parsePagination(c)
	domains, total, err := h.domainUC.List(c.Request.Context(), limit, offset)
	if err != nil {
		h.logger.Error("list domains", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list domains"})
		return
	}
	c.JSON(http.StatusOK, paginatedResponse{Data: domains, Total: total, Limit: limit, Offset: offset})
}

func (h *DomainHandler) GetByID(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid domain ID"})
		return
	}
	domain, err := h.domainUC.GetByID(c.Request.Context(), id)
	if err != nil {
		h.logger.Error("get domain", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get domain"})
		return
	}
	if domain == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "domain not found"})
		return
	}
	c.JSON(http.StatusOK, domain)
}

func (h *DomainHandler) Create(c *gin.Context) {
	var req struct {
		Domain string `json:"domain"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}
	if req.Domain == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "domain is required"})
		return
	}

	d := &entity.Domain{
		Domain: req.Domain,
	}

	email := middleware.UserEmailFromContext(c)
	if err := h.domainUC.Create(c.Request.Context(), d, email); err != nil {
		h.logger.Error("create domain", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create domain"})
		return
	}
	c.JSON(http.StatusCreated, d)
}

func (h *DomainHandler) Update(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid domain ID"})
		return
	}

	var req struct {
		Domain string `json:"domain"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	d := &entity.Domain{
		ID:     id,
		Domain: req.Domain,
	}

	email := middleware.UserEmailFromContext(c)
	if err := h.domainUC.Update(c.Request.Context(), d, email); err != nil {
		h.logger.Error("update domain", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update domain"})
		return
	}
	c.JSON(http.StatusOK, d)
}

func (h *DomainHandler) Delete(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid domain ID"})
		return
	}

	email := middleware.UserEmailFromContext(c)
	if err := h.domainUC.Delete(c.Request.Context(), id, email); err != nil {
		h.logger.Error("delete domain", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete domain"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "deleted"})
}

func (h *DomainHandler) GetCertChecks(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid domain ID"})
		return
	}

	checks, err := h.domainUC.GetCertChecks(c.Request.Context(), id, 90)
	if err != nil {
		h.logger.Error("get cert checks", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get cert checks"})
		return
	}
	c.JSON(http.StatusOK, checks)
}

// Check performs a pre-check TLS handshake against the given domain.
func (h *DomainHandler) Check(c *gin.Context) {
	var req struct {
		Domain string `json:"domain"`
	}
	if err := c.ShouldBindJSON(&req); err != nil || req.Domain == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "domain is required"})
		return
	}

	result := h.certChecker.Check(c.Request.Context(), req.Domain)
	if result.Error != nil {
		c.JSON(http.StatusOK, gin.H{"ok": false, "error": result.Error.Error()})
		return
	}

	// Get detailed info for subject.
	detail, err := h.certChecker.CheckDetail(c.Request.Context(), req.Domain)
	subject := ""
	if err == nil && len(detail.Chain) > 0 {
		subject = detail.Chain[0].Subject
	}

	c.JSON(http.StatusOK, gin.H{
		"ok":         true,
		"expires_at": result.ExpiresAt,
		"subject":    subject,
	})
}

// GetCertDetail performs a live TLS check and returns full certificate chain details.
func (h *DomainHandler) GetCertDetail(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid domain ID"})
		return
	}

	domain, err := h.domainUC.GetByID(c.Request.Context(), id)
	if err != nil {
		h.logger.Error("get domain for cert detail", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get domain"})
		return
	}
	if domain == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "domain not found"})
		return
	}

	detail, err := h.certChecker.CheckDetail(c.Request.Context(), domain.Domain)
	if err != nil {
		h.logger.Error("cert detail check", zap.String("domain", domain.Domain), zap.Error(err))
		c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, detail)
}
