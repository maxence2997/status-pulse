package entity

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

type NotificationChannel string

const (
	ChannelEmail      NotificationChannel = "email"
	ChannelGoogleChat NotificationChannel = "google_chat"
	ChannelTelegram   NotificationChannel = "telegram"
)

type NotificationSubscription struct {
	ID         uuid.UUID
	UserEmail  string
	EntityType string
	EntityID   uuid.UUID
	Channel    NotificationChannel
	Config     json.RawMessage
	CreatedAt  time.Time
}
