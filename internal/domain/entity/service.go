package entity

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

type ServiceStatus string

const (
	StatusHealthy    ServiceStatus = "healthy"
	StatusDegraded   ServiceStatus = "degraded"
	StatusUnhealthy  ServiceStatus = "unhealthy"
	StatusNeedVerify ServiceStatus = "need_verify"
)

type ServiceCategory string

const (
	CategoryBackend        ServiceCategory = "backend"
	CategoryFrontend       ServiceCategory = "frontend"
	CategoryGateway        ServiceCategory = "gateway"
	CategoryInfrastructure ServiceCategory = "infrastructure"
	CategoryThirdParty     ServiceCategory = "third-party"
)

// PredefinedCategories lists the built-in category options.
// Any value not in this list is treated as a custom category.
var PredefinedCategories = []ServiceCategory{
	CategoryBackend,
	CategoryFrontend,
	CategoryGateway,
	CategoryInfrastructure,
	CategoryThirdParty,
}

type Service struct {
	ID                  uuid.UUID
	Name                string
	Category            string
	Domain              string
	PollIntervalMinutes int
	NotifyEmails        []string
	CreatedAt           time.Time
	UpdatedAt           time.Time
}

type HealthCheck struct {
	ID               uuid.UUID
	ServiceID        uuid.UUID
	BasicStatus      int    // HTTP status code from /health
	DeepStatus       string // healthy, degraded, unhealthy (from /health/pulse)
	ReportedStatus   string // status as reported by service
	EffectiveStatus  ServiceStatus
	NeedVerify       bool
	NeedVerifyReason string
	RawResponse      json.RawMessage
	CheckedAt        time.Time
}

// DeepHealthResponse is the expected JSON structure from /health/pulse.
type DeepHealthResponse struct {
	Service      string            `json:"service"`
	Version      string            `json:"version"`
	Status       string            `json:"status"`
	Dependencies []DependencyStatus `json:"dependencies"`
	APIMetrics   *APIMetrics       `json:"api_metrics,omitempty"`
}

type DependencyStatus struct {
	Name    string `json:"name"`
	Type    string `json:"type"`
	Status  string `json:"status"`
	Message string `json:"message,omitempty"`
}

type APIMetrics struct {
	Since     string           `json:"since"`              // ISO8601 start of measurement window
	Until     string           `json:"until"`              // ISO8601 end of measurement window
	Endpoints []EndpointMetric `json:"endpoints"`
}

type EndpointMetric struct {
	Path      string `json:"path"`
	Total     int    `json:"total"`
	Status2xx int    `json:"status_2xx"`
	Status4xx int    `json:"status_4xx"`
	Status5xx int    `json:"status_5xx"`
}
