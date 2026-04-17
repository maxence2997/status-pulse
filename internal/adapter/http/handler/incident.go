package handler

import (
	"encoding/json"
	"net/http"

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

func (h *IncidentHandler) ListActive(w http.ResponseWriter, r *http.Request) {
	incidents, err := h.incidentUC.ListActive(r.Context())
	if err != nil {
		h.logger.Error("list active incidents", zap.Error(err))
		writeError(w, http.StatusInternalServerError, "failed to list incidents")
		return
	}
	writeJSON(w, http.StatusOK, incidents)
}

func (h *IncidentHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := parseUUID(r, "id")
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid incident ID")
		return
	}

	incident, updates, err := h.incidentUC.GetByID(r.Context(), id)
	if err != nil {
		h.logger.Error("get incident", zap.Error(err))
		writeError(w, http.StatusInternalServerError, "failed to get incident")
		return
	}
	if incident == nil {
		writeError(w, http.StatusNotFound, "incident not found")
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"incident": incident,
		"updates":  updates,
	})
}

func (h *IncidentHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Title       string      `json:"title"`
		Description string      `json:"description"`
		ServiceIDs  []uuid.UUID `json:"service_ids"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.Title == "" {
		writeError(w, http.StatusBadRequest, "title is required")
		return
	}

	email := middleware.UserEmailFromContext(r.Context())
	incident := &entity.Incident{
		Title:       req.Title,
		Description: req.Description,
		ServiceIDs:  req.ServiceIDs,
		CreatedBy:   email,
	}

	if err := h.incidentUC.Create(r.Context(), incident); err != nil {
		h.logger.Error("create incident", zap.Error(err))
		writeError(w, http.StatusInternalServerError, "failed to create incident")
		return
	}
	writeJSON(w, http.StatusCreated, incident)
}

func (h *IncidentHandler) AddUpdate(w http.ResponseWriter, r *http.Request) {
	id, err := parseUUID(r, "id")
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid incident ID")
		return
	}

	var req struct {
		Status  entity.IncidentStatus `json:"status"`
		Message string                `json:"message"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	email := middleware.UserEmailFromContext(r.Context())
	update := &entity.IncidentUpdate{
		IncidentID: id,
		Status:     req.Status,
		Message:    req.Message,
		CreatedBy:  email,
	}

	if err := h.incidentUC.AddUpdate(r.Context(), update); err != nil {
		h.logger.Error("add incident update", zap.Error(err))
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, update)
}
