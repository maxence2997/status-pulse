package handler

import (
	"encoding/json"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/maxence2997/status-pulse/internal/adapter/http/middleware"
	"github.com/maxence2997/status-pulse/internal/application"
	"github.com/maxence2997/status-pulse/internal/domain/entity"
)

type SubscriptionHandler struct {
	subUC  *application.SubscriptionUseCase
	logger *zap.Logger
}

func NewSubscriptionHandler(subUC *application.SubscriptionUseCase, logger *zap.Logger) *SubscriptionHandler {
	return &SubscriptionHandler{subUC: subUC, logger: logger}
}

func (h *SubscriptionHandler) List(c *gin.Context) {
	email := middleware.UserEmailFromContext(c)
	subs, err := h.subUC.ListByUser(c.Request.Context(), email)
	if err != nil {
		h.logger.Error("list subscriptions", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list subscriptions"})
		return
	}
	c.JSON(http.StatusOK, subs)
}

func (h *SubscriptionHandler) Create(c *gin.Context) {
	var req struct {
		EntityType string                     `json:"entity_type"`
		EntityID   uuid.UUID                  `json:"entity_id"`
		Channel    entity.NotificationChannel `json:"channel"`
		Config     json.RawMessage            `json:"config"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}
	if req.EntityType == "" || req.EntityID == uuid.Nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "entity_type and entity_id are required"})
		return
	}

	email := middleware.UserEmailFromContext(c)
	sub := &entity.NotificationSubscription{
		UserEmail:  email,
		EntityType: req.EntityType,
		EntityID:   req.EntityID,
		Channel:    req.Channel,
		Config:     req.Config,
	}
	if sub.Config == nil {
		sub.Config = json.RawMessage(`{}`)
	}

	if err := h.subUC.Subscribe(c.Request.Context(), sub); err != nil {
		h.logger.Error("create subscription", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create subscription"})
		return
	}
	c.JSON(http.StatusCreated, sub)
}

func (h *SubscriptionHandler) Delete(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid subscription ID"})
		return
	}

	if err := h.subUC.Unsubscribe(c.Request.Context(), id); err != nil {
		h.logger.Error("delete subscription", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete subscription"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "deleted"})
}
