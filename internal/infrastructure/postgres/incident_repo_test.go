package postgres

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/maxence-charriere/status-pulse/internal/domain/entity"
)

func TestIncidentRepository(t *testing.T) {
	pool := testDB(t)
	serviceRepo := NewServiceRepository(pool)
	incidentRepo := NewIncidentRepository(pool)
	updateRepo := NewIncidentUpdateRepository(pool)
	ctx := context.Background()

	// Setup: create services
	s1 := &entity.Service{
		Name: "svc-1", Category: "test", Domain: "svc1.com",
		PollIntervalMinutes: 5, NotifyEmails: []string{},
	}
	s2 := &entity.Service{
		Name: "svc-2", Category: "test", Domain: "svc2.com",
		PollIntervalMinutes: 5, NotifyEmails: []string{},
	}
	serviceRepo.Create(ctx, s1)
	serviceRepo.Create(ctx, s2)

	// A1: Create incident with services
	i := &entity.Incident{
		Title:       "Database outage",
		Description: "Primary DB is not responding",
		CreatedBy:   "admin@example.com",
		ServiceIDs:  []uuid.UUID{s1.ID, s2.ID},
	}
	if err := incidentRepo.Create(ctx, i); err != nil {
		t.Fatalf("Create: %v", err)
	}
	if i.Status != entity.IncidentInvestigating {
		t.Errorf("Status = %q, want %q", i.Status, entity.IncidentInvestigating)
	}

	// A2: GetByID with service IDs
	got, err := incidentRepo.GetByID(ctx, i.ID)
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	if got.Title != "Database outage" {
		t.Errorf("Title = %q, want %q", got.Title, "Database outage")
	}
	if len(got.ServiceIDs) != 2 {
		t.Errorf("ServiceIDs length = %d, want 2", len(got.ServiceIDs))
	}

	// B1: Update status
	i.Status = entity.IncidentIdentified
	if err := incidentRepo.Update(ctx, i); err != nil {
		t.Fatalf("Update: %v", err)
	}

	// B2: Add incident update
	u := &entity.IncidentUpdate{
		IncidentID: i.ID,
		Status:     entity.IncidentIdentified,
		Message:    "Root cause identified: disk full",
		CreatedBy:  "admin@example.com",
	}
	if err := updateRepo.Create(ctx, u); err != nil {
		t.Fatalf("Create update: %v", err)
	}

	// B3: List updates
	updates, err := updateRepo.ListByIncidentID(ctx, i.ID)
	if err != nil {
		t.Fatalf("ListUpdates: %v", err)
	}
	if len(updates) != 1 {
		t.Errorf("updates length = %d, want 1", len(updates))
	}

	// C1: ListActive
	active, err := incidentRepo.ListActive(ctx)
	if err != nil {
		t.Fatalf("ListActive: %v", err)
	}
	if len(active) != 1 {
		t.Errorf("active length = %d, want 1", len(active))
	}

	// C2: Resolve and verify not in active list
	i.Status = entity.IncidentResolved
	incidentRepo.Update(ctx, i)
	active, _ = incidentRepo.ListActive(ctx)
	if len(active) != 0 {
		t.Errorf("active after resolve = %d, want 0", len(active))
	}

	// D1: ListByServiceID
	byService, err := incidentRepo.ListByServiceID(ctx, s1.ID)
	if err != nil {
		t.Fatalf("ListByServiceID: %v", err)
	}
	if len(byService) != 1 {
		t.Errorf("byService length = %d, want 1", len(byService))
	}
}
