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

type SubscriptionHandler struct {
	subUC  *application.SubscriptionUseCase
	logger *zap.Logger
}

func NewSubscriptionHandler(subUC *application.SubscriptionUseCase, logger *zap.Logger) *SubscriptionHandler {
	return &SubscriptionHandler{subUC: subUC, logger: logger}
}

func (h *SubscriptionHandler) List(w http.ResponseWriter, r *http.Request) {
	email := middleware.UserEmailFromContext(r.Context())
	subs, err := h.subUC.ListByUser(r.Context(), email)
	if err != nil {
		h.logger.Error("list subscriptions", zap.Error(err))
		writeError(w, http.StatusInternalServerError, "failed to list subscriptions")
		return
	}
	writeJSON(w, http.StatusOK, subs)
}

func (h *SubscriptionHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ServiceID uuid.UUID                  `json:"service_id"`
		Channel   entity.NotificationChannel `json:"channel"`
		Config    json.RawMessage            `json:"config"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	email := middleware.UserEmailFromContext(r.Context())
	sub := &entity.NotificationSubscription{
		UserEmail: email,
		ServiceID: req.ServiceID,
		Channel:   req.Channel,
		Config:    req.Config,
	}
	if sub.Config == nil {
		sub.Config = json.RawMessage(`{}`)
	}

	if err := h.subUC.Subscribe(r.Context(), sub); err != nil {
		h.logger.Error("create subscription", zap.Error(err))
		writeError(w, http.StatusInternalServerError, "failed to create subscription")
		return
	}
	writeJSON(w, http.StatusCreated, sub)
}

func (h *SubscriptionHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := parseUUID(r, "id")
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid subscription ID")
		return
	}

	if err := h.subUC.Unsubscribe(r.Context(), id); err != nil {
		h.logger.Error("delete subscription", zap.Error(err))
		writeError(w, http.StatusInternalServerError, "failed to delete subscription")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "deleted"})
}
