package application

import (
	"context"
	"os"
	"testing"

	"go.uber.org/zap"

	"github.com/maxence2997/status-pulse/internal/domain/entity"
	"github.com/maxence2997/status-pulse/internal/infrastructure/postgres"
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
}

func TestServiceUseCase_Create_ExistingDomainNoAutoCreate(t *testing.T) {
	tp := postgres.NewTestPool(t, testDBURL())
	logger := zap.NewNop()

	domainRepo := postgres.NewDomainRepository(tp.Pool)
	serviceRepo := postgres.NewServiceRepository(tp.Pool)
	hcRepo := postgres.NewHealthCheckRepository(tp.Pool)
	auditRepo := postgres.NewAuditLogRepository(tp.Pool)
	ctx := context.Background()

	// Pre-create domain.
	existingDomain := &entity.Domain{
		Domain: "shared.example.com",
	}
	domainRepo.Create(ctx, existingDomain)

	uc := NewServiceUseCase(serviceRepo, domainRepo, hcRepo, auditRepo, logger)

	// B1: Create service — domain already exists, should not fail.
	svc := &entity.Service{
		Name:                "payment-service",
		Category:            "backend",
		Domain:              "shared.example.com",
		PollIntervalMinutes: 3,
	}
	if err := uc.Create(ctx, svc, "admin@example.com"); err != nil {
		t.Fatalf("Create: %v", err)
	}

	// Verify domain still exists.
	domain, _ := domainRepo.GetByDomain(ctx, "shared.example.com")
	if domain == nil {
		t.Fatal("expected domain, got nil")
	}
}
