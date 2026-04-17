package application

import (
	"context"
	"os"
	"testing"

	"go.uber.org/zap"

	"github.com/maxence-charriere/status-pulse/internal/domain/entity"
	"github.com/maxence-charriere/status-pulse/internal/infrastructure/postgres"
)

const defaultTestDBURL = "postgres://statuspulse:statuspulse@localhost:5432/statuspulse?sslmode=disable"

func testDBURL() string {
	if u := os.Getenv("DATABASE_URL"); u != "" {
		return u
	}
	return defaultTestDBURL
}

func TestServiceUseCase_Create_AutoCreatesDomain(t *testing.T) {
	tp := postgres.NewTestPool(t, testDBURL())
	logger := zap.NewNop()

	domainRepo := postgres.NewDomainRepository(tp.Pool)
	serviceRepo := postgres.NewServiceRepository(tp.Pool)
	hcRepo := postgres.NewHealthCheckRepository(tp.Pool)
	auditRepo := postgres.NewAuditLogRepository(tp.Pool)

	uc := NewServiceUseCase(serviceRepo, domainRepo, hcRepo, auditRepo, logger)
	ctx := context.Background()

	// A1: Create service — domain doesn't exist yet → auto-create
	svc := &entity.Service{
		Name:                "order-service",
		Category:            "backend",
		Domain:              "order.example.com",
		PollIntervalMinutes: 5,
		NotifyEmails:        []string{"team@example.com"},
	}
	if err := uc.Create(ctx, svc, "admin@example.com"); err != nil {
		t.Fatalf("Create: %v", err)
	}

	// Verify domain was auto-created.
	domain, err := domainRepo.GetByDomain(ctx, "order.example.com")
	if err != nil {
		t.Fatalf("GetByDomain: %v", err)
	}
	if domain == nil {
		t.Fatal("expected auto-created domain, got nil")
	}
	if len(domain.NotifyEmails) != 1 || domain.NotifyEmails[0] != "team@example.com" {
		t.Errorf("domain notify emails = %v, want [team@example.com]", domain.NotifyEmails)
	}
}

func TestServiceUseCase_Create_AppendsDomainEmails(t *testing.T) {
	tp := postgres.NewTestPool(t, testDBURL())
	logger := zap.NewNop()

	domainRepo := postgres.NewDomainRepository(tp.Pool)
	serviceRepo := postgres.NewServiceRepository(tp.Pool)
	hcRepo := postgres.NewHealthCheckRepository(tp.Pool)
	auditRepo := postgres.NewAuditLogRepository(tp.Pool)
	ctx := context.Background()

	// Pre-create domain with one email.
	existingDomain := &entity.Domain{
		Domain:       "shared.example.com",
		NotifyEmails: []string{"existing@example.com"},
	}
	domainRepo.Create(ctx, existingDomain)

	uc := NewServiceUseCase(serviceRepo, domainRepo, hcRepo, auditRepo, logger)

	// B1: Create service with new email → appended to domain.
	svc := &entity.Service{
		Name:                "payment-service",
		Category:            "backend",
		Domain:              "shared.example.com",
		PollIntervalMinutes: 3,
		NotifyEmails:        []string{"existing@example.com", "new@example.com"},
	}
	if err := uc.Create(ctx, svc, "admin@example.com"); err != nil {
		t.Fatalf("Create: %v", err)
	}

	// Verify email was appended.
	domain, _ := domainRepo.GetByDomain(ctx, "shared.example.com")
	if len(domain.NotifyEmails) != 2 {
		t.Errorf("domain notify emails = %v, want 2 entries", domain.NotifyEmails)
	}
}
