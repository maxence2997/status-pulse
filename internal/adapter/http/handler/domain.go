package handler

import (
	"encoding/json"
	"net/http"

	"go.uber.org/zap"

	"github.com/maxence-charriere/status-pulse/internal/adapter/http/middleware"
	"github.com/maxence-charriere/status-pulse/internal/application"
	"github.com/maxence-charriere/status-pulse/internal/domain/entity"
	"github.com/maxence-charriere/status-pulse/internal/domain/port"
)

type DomainHandler struct {
	domainUC    *application.DomainUseCase
	certChecker port.CertChecker
	logger      *zap.Logger
}

func NewDomainHandler(domainUC *application.DomainUseCase, certChecker port.CertChecker, logger *zap.Logger) *DomainHandler {
	return &DomainHandler{domainUC: domainUC, certChecker: certChecker, logger: logger}
}

func (h *DomainHandler) List(w http.ResponseWriter, r *http.Request) {
	limit, offset := parsePagination(r)
	domains, total, err := h.domainUC.List(r.Context(), limit, offset)
	if err != nil {
		h.logger.Error("list domains", zap.Error(err))
		writeError(w, http.StatusInternalServerError, "failed to list domains")
		return
	}
	writeJSON(w, http.StatusOK, paginatedResponse{Data: domains, Total: total, Limit: limit, Offset: offset})
}

func (h *DomainHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := parseUUID(r, "id")
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid domain ID")
		return
	}
	domain, err := h.domainUC.GetByID(r.Context(), id)
	if err != nil {
		h.logger.Error("get domain", zap.Error(err))
		writeError(w, http.StatusInternalServerError, "failed to get domain")
		return
	}
	if domain == nil {
		writeError(w, http.StatusNotFound, "domain not found")
		return
	}
	writeJSON(w, http.StatusOK, domain)
}

func (h *DomainHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Domain       string   `json:"domain"`
		NotifyEmails []string `json:"notify_emails"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.Domain == "" {
		writeError(w, http.StatusBadRequest, "domain is required")
		return
	}

	d := &entity.Domain{
		Domain:       req.Domain,
		NotifyEmails: req.NotifyEmails,
	}
	if d.NotifyEmails == nil {
		d.NotifyEmails = []string{}
	}

	email := middleware.UserEmailFromContext(r.Context())
	if err := h.domainUC.Create(r.Context(), d, email); err != nil {
		h.logger.Error("create domain", zap.Error(err))
		writeError(w, http.StatusInternalServerError, "failed to create domain")
		return
	}
	writeJSON(w, http.StatusCreated, d)
}

func (h *DomainHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := parseUUID(r, "id")
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid domain ID")
		return
	}

	var req struct {
		Domain       string   `json:"domain"`
		NotifyEmails []string `json:"notify_emails"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	d := &entity.Domain{
		ID:           id,
		Domain:       req.Domain,
		NotifyEmails: req.NotifyEmails,
	}
	if d.NotifyEmails == nil {
		d.NotifyEmails = []string{}
	}

	email := middleware.UserEmailFromContext(r.Context())
	if err := h.domainUC.Update(r.Context(), d, email); err != nil {
		h.logger.Error("update domain", zap.Error(err))
		writeError(w, http.StatusInternalServerError, "failed to update domain")
		return
	}
	writeJSON(w, http.StatusOK, d)
}

func (h *DomainHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := parseUUID(r, "id")
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid domain ID")
		return
	}

	email := middleware.UserEmailFromContext(r.Context())
	if err := h.domainUC.Delete(r.Context(), id, email); err != nil {
		h.logger.Error("delete domain", zap.Error(err))
		writeError(w, http.StatusInternalServerError, "failed to delete domain")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "deleted"})
}

func (h *DomainHandler) GetCertChecks(w http.ResponseWriter, r *http.Request) {
	id, err := parseUUID(r, "id")
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid domain ID")
		return
	}

	checks, err := h.domainUC.GetCertChecks(r.Context(), id, 90)
	if err != nil {
		h.logger.Error("get cert checks", zap.Error(err))
		writeError(w, http.StatusInternalServerError, "failed to get cert checks")
		return
	}
	writeJSON(w, http.StatusOK, checks)
}

// GetCertDetail performs a live TLS check and returns full certificate chain details.
func (h *DomainHandler) GetCertDetail(w http.ResponseWriter, r *http.Request) {
	id, err := parseUUID(r, "id")
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid domain ID")
		return
	}

	domain, err := h.domainUC.GetByID(r.Context(), id)
	if err != nil {
		h.logger.Error("get domain for cert detail", zap.Error(err))
		writeError(w, http.StatusInternalServerError, "failed to get domain")
		return
	}
	if domain == nil {
		writeError(w, http.StatusNotFound, "domain not found")
		return
	}

	detail, err := h.certChecker.CheckDetail(r.Context(), domain.Domain)
	if err != nil {
		h.logger.Error("cert detail check", zap.String("domain", domain.Domain), zap.Error(err))
		writeError(w, http.StatusBadGateway, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, detail)
}
