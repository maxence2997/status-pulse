package postgres

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/maxence-charriere/status-pulse/internal/domain/entity"
)

func TestServiceRepository_CRUD(t *testing.T) {
	pool := testDB(t)
	repo := NewServiceRepository(pool)
	ctx := context.Background()

	// A1: Create
	s := &entity.Service{
		Name:                "order-service",
		Category:            "backend",
		Domain:              "order.example.com",
		PollIntervalMinutes: 5,
		NotifyEmails:        []string{"team@example.com"},
	}
	if err := repo.Create(ctx, s); err != nil {
		t.Fatalf("Create: %v", err)
	}

	// A2: GetByID
	got, err := repo.GetByID(ctx, s.ID)
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	if got.Name != "order-service" {
		t.Errorf("Name = %q, want %q", got.Name, "order-service")
	}

	// B1: Update
	s.PollIntervalMinutes = 10
	if err := repo.Update(ctx, s); err != nil {
		t.Fatalf("Update: %v", err)
	}
	got, _ = repo.GetByID(ctx, s.ID)
	if got.PollIntervalMinutes != 10 {
		t.Errorf("PollIntervalMinutes = %d, want 10", got.PollIntervalMinutes)
	}

	// C1: List with category filter
	s2 := &entity.Service{
		Name: "payment-service", Category: "backend",
		Domain: "payment.example.com", PollIntervalMinutes: 3, NotifyEmails: []string{},
	}
	s3 := &entity.Service{
		Name: "web-app", Category: "frontend",
		Domain: "web.example.com", PollIntervalMinutes: 5, NotifyEmails: []string{},
	}
	repo.Create(ctx, s2)
	repo.Create(ctx, s3)

	services, total, err := repo.List(ctx, "backend", 10, 0)
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if total != 2 {
		t.Errorf("total = %d, want 2", total)
	}
	if len(services) != 2 {
		t.Errorf("services length = %d, want 2", len(services))
	}

	// C2: List all categories
	services, total, _ = repo.List(ctx, "", 10, 0)
	if total != 3 {
		t.Errorf("total all = %d, want 3", total)
	}

	// C3: ListAll
	all, err := repo.ListAll(ctx)
	if err != nil {
		t.Fatalf("ListAll: %v", err)
	}
	if len(all) != 3 {
		t.Errorf("ListAll length = %d, want 3", len(all))
	}

	// D1: Delete
	if err := repo.Delete(ctx, s.ID); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	got, _ = repo.GetByID(ctx, s.ID)
	if got != nil {
		t.Fatal("expected nil after delete")
	}
}

func TestHealthCheckRepository(t *testing.T) {
	pool := testDB(t)
	serviceRepo := NewServiceRepository(pool)
	hcRepo := NewHealthCheckRepository(pool)
	ctx := context.Background()

	s := &entity.Service{
		Name: "test-svc", Category: "test", Domain: "test.com",
		PollIntervalMinutes: 5, NotifyEmails: []string{},
	}
	serviceRepo.Create(ctx, s)

	// A1: Create health check
	hc := &entity.HealthCheck{
		ServiceID:       s.ID,
		BasicStatus:     200,
		DeepStatus:      "healthy",
		ReportedStatus:  "healthy",
		EffectiveStatus: entity.StatusHealthy,
		NeedVerify:      false,
		RawResponse:     json.RawMessage(`{"status":"healthy"}`),
	}
	if err := hcRepo.Create(ctx, hc); err != nil {
		t.Fatalf("Create health check: %v", err)
	}

	// A2: GetLatest
	latest, err := hcRepo.GetLatestByServiceID(ctx, s.ID)
	if err != nil {
		t.Fatalf("GetLatest: %v", err)
	}
	if latest == nil {
		t.Fatal("expected health check, got nil")
	}
	if latest.EffectiveStatus != entity.StatusHealthy {
		t.Errorf("EffectiveStatus = %q, want %q", latest.EffectiveStatus, entity.StatusHealthy)
	}

	// B1: ListRecent respects limit
	for i := 0; i < 5; i++ {
		hc2 := &entity.HealthCheck{
			ServiceID: s.ID, BasicStatus: 200, DeepStatus: "healthy",
			ReportedStatus: "healthy", EffectiveStatus: entity.StatusHealthy,
		}
		hcRepo.Create(ctx, hc2)
	}

	checks, err := hcRepo.ListRecentByServiceID(ctx, s.ID, 3)
	if err != nil {
		t.Fatalf("ListRecent: %v", err)
	}
	if len(checks) != 3 {
		t.Errorf("checks length = %d, want 3", len(checks))
	}

	// C1: ListRecent with 90 limit
	checks, _ = hcRepo.ListRecentByServiceID(ctx, s.ID, 90)
	if len(checks) != 6 {
		t.Errorf("checks length = %d, want 6", len(checks))
	}
}
