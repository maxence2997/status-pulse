package handler

import (
	"encoding/json"
	"net/http"

	"go.uber.org/zap"

	"github.com/maxence-charriere/status-pulse/internal/adapter/http/middleware"
	"github.com/maxence-charriere/status-pulse/internal/application"
	"github.com/maxence-charriere/status-pulse/internal/domain/entity"
)

type ServiceHandler struct {
	serviceUC *application.ServiceUseCase
	logger    *zap.Logger
}

func NewServiceHandler(serviceUC *application.ServiceUseCase, logger *zap.Logger) *ServiceHandler {
	return &ServiceHandler{serviceUC: serviceUC, logger: logger}
}

func (h *ServiceHandler) List(w http.ResponseWriter, r *http.Request) {
	category := r.URL.Query().Get("category")
	limit, offset := parsePagination(r)

	services, total, err := h.serviceUC.List(r.Context(), category, limit, offset)
	if err != nil {
		h.logger.Error("list services", zap.Error(err))
		writeError(w, http.StatusInternalServerError, "failed to list services")
		return
	}
	writeJSON(w, http.StatusOK, paginatedResponse{Data: services, Total: total, Limit: limit, Offset: offset})
}

func (h *ServiceHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := parseUUID(r, "id")
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid service ID")
		return
	}

	svc, err := h.serviceUC.GetByID(r.Context(), id)
	if err != nil {
		h.logger.Error("get service", zap.Error(err))
		writeError(w, http.StatusInternalServerError, "failed to get service")
		return
	}
	if svc == nil {
		writeError(w, http.StatusNotFound, "service not found")
		return
	}

	latest, _ := h.serviceUC.GetLatestHealthCheck(r.Context(), id)

	writeJSON(w, http.StatusOK, map[string]any{
		"service":             svc,
		"latest_health_check": latest,
	})
}

func (h *ServiceHandler) GetHealthChecks(w http.ResponseWriter, r *http.Request) {
	id, err := parseUUID(r, "id")
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid service ID")
		return
	}

	checks, err := h.serviceUC.GetRecentHealthChecks(r.Context(), id, 90)
	if err != nil {
		h.logger.Error("get health checks", zap.Error(err))
		writeError(w, http.StatusInternalServerError, "failed to get health checks")
		return
	}
	writeJSON(w, http.StatusOK, checks)
}

func (h *ServiceHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name                string   `json:"name"`
		Category            string   `json:"category"`
		Domain              string   `json:"domain"`
		PollIntervalMinutes int      `json:"poll_interval_minutes"`
		NotifyEmails        []string `json:"notify_emails"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.Name == "" || req.Domain == "" {
		writeError(w, http.StatusBadRequest, "name and domain are required")
		return
	}
	if req.PollIntervalMinutes < 1 || req.PollIntervalMinutes > 15 {
		writeError(w, http.StatusBadRequest, "poll_interval_minutes must be 1-15")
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

	email := middleware.UserEmailFromContext(r.Context())
	if err := h.serviceUC.Create(r.Context(), svc, email); err != nil {
		h.logger.Error("create service", zap.Error(err))
		writeError(w, http.StatusInternalServerError, "failed to create service")
		return
	}
	writeJSON(w, http.StatusCreated, svc)
}

func (h *ServiceHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := parseUUID(r, "id")
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid service ID")
		return
	}

	var req struct {
		Name                string   `json:"name"`
		Category            string   `json:"category"`
		Domain              string   `json:"domain"`
		PollIntervalMinutes int      `json:"poll_interval_minutes"`
		NotifyEmails        []string `json:"notify_emails"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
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

	email := middleware.UserEmailFromContext(r.Context())
	if err := h.serviceUC.Update(r.Context(), svc, email); err != nil {
		h.logger.Error("update service", zap.Error(err))
		writeError(w, http.StatusInternalServerError, "failed to update service")
		return
	}
	writeJSON(w, http.StatusOK, svc)
}

func (h *ServiceHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := parseUUID(r, "id")
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid service ID")
		return
	}

	email := middleware.UserEmailFromContext(r.Context())
	if err := h.serviceUC.Delete(r.Context(), id, email); err != nil {
		h.logger.Error("delete service", zap.Error(err))
		writeError(w, http.StatusInternalServerError, "failed to delete service")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "deleted"})
}
