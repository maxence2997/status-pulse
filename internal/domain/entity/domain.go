package entity

import (
	"time"

	"github.com/google/uuid"
)

type Domain struct {
	ID           uuid.UUID
	Domain       string
	NotifyEmails []string
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

type CertStatus string

const (
	CertStatusNormal      CertStatus = "normal"        // >30 days
	CertStatusExpiringSoon CertStatus = "expiring_soon" // 8-30 days
	CertStatusCritical    CertStatus = "critical"       // ≤7 days
	CertStatusExpired     CertStatus = "expired"        // past expiry
	CertStatusError       CertStatus = "error"          // check failed
)

type DomainCertCheck struct {
	ID        uuid.UUID
	DomainID  uuid.UUID
	ExpiresAt *time.Time
	Status    CertStatus
	ErrorMsg  string
	CheckedAt time.Time
}

type DomainCertNotification struct {
	ID         uuid.UUID
	DomainID   uuid.UUID
	DaysBefore int
	NotifiedAt time.Time
}
