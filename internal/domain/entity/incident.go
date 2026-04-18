package entity

import (
	"slices"
	"time"

	"github.com/google/uuid"
)

type IncidentStatus string

const (
	IncidentInvestigating IncidentStatus = "investigating"
	IncidentIdentified    IncidentStatus = "identified"
	IncidentMonitoring    IncidentStatus = "monitoring"
	IncidentResolved      IncidentStatus = "resolved"
)

// ValidTransitions defines allowed incident status transitions.
var ValidTransitions = map[IncidentStatus][]IncidentStatus{
	IncidentInvestigating: {IncidentIdentified, IncidentMonitoring, IncidentResolved},
	IncidentIdentified:    {IncidentMonitoring, IncidentResolved},
	IncidentMonitoring:    {IncidentResolved},
	IncidentResolved:      {},
}

func (s IncidentStatus) CanTransitionTo(target IncidentStatus) bool {
	return slices.Contains(ValidTransitions[s], target)
}

type Incident struct {
	ID          uuid.UUID
	Title       string
	Description string
	Status      IncidentStatus
	ServiceIDs  []uuid.UUID
	CreatedBy   string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type IncidentUpdate struct {
	ID         uuid.UUID
	IncidentID uuid.UUID
	Status     IncidentStatus
	Message    string
	CreatedBy  string
	CreatedAt  time.Time
}
