package main

import (
	"context"
	"encoding/json"
	"fmt"
	"math/rand"
	"os"
	"time"

	"github.com/google/uuid"
	"github.com/maxence-charriere/status-pulse/internal/domain/entity"
	"github.com/maxence-charriere/status-pulse/internal/infrastructure/postgres"
)

func main() {
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://statuspulse:statuspulse@localhost:5432/statuspulse?sslmode=disable"
	}

	ctx := context.Background()
	pool, err := postgres.NewPool(ctx, dbURL)
	if err != nil {
		fmt.Fprintf(os.Stderr, "pool: %v\n", err)
		os.Exit(1)
	}
	defer pool.Close()

	serviceRepo := postgres.NewServiceRepository(pool)
	hcRepo := postgres.NewHealthCheckRepository(pool)
	domainRepo := postgres.NewDomainRepository(pool)
	certRepo := postgres.NewDomainCertCheckRepository(pool)

	// Seed health checks for each service.
	services, err := serviceRepo.ListAll(ctx)
	if err != nil {
		fmt.Fprintf(os.Stderr, "list services: %v\n", err)
		os.Exit(1)
	}

	statuses := []entity.ServiceStatus{
		entity.StatusHealthy, entity.StatusHealthy, entity.StatusHealthy,
		entity.StatusHealthy, entity.StatusHealthy, entity.StatusHealthy,
		entity.StatusHealthy, entity.StatusHealthy,
		entity.StatusDegraded, entity.StatusNeedVerify,
	}

	for _, svc := range services {
		fmt.Printf("Seeding %d health checks for %s...\n", 90, svc.Name)
		for i := 0; i < 90; i++ {
			status := statuses[rand.Intn(len(statuses))]
			needVerify := status == entity.StatusNeedVerify
			reason := ""
			if needVerify {
				reason = "5XX ratio 12% on POST /api/orders exceeds 10% threshold"
			}

			deepResp := entity.DeepHealthResponse{
				Service: svc.Name,
				Version: "1.0.0",
				Status:  string(status),
				Dependencies: []entity.DependencyStatus{
					{Name: "postgresql", Type: "database", Status: "healthy"},
					{Name: "redis", Type: "cache", Status: "healthy"},
				},
			}
			if status == entity.StatusDegraded {
				deepResp.Dependencies[1].Status = "degraded"
				deepResp.Dependencies[1].Message = "high latency"
			}
			raw, _ := json.Marshal(deepResp)

			hc := &entity.HealthCheck{
				ServiceID:        svc.ID,
				BasicStatus:      200,
				DeepStatus:       string(status),
				ReportedStatus:   string(status),
				EffectiveStatus:  status,
				NeedVerify:       needVerify,
				NeedVerifyReason: reason,
				RawResponse:      raw,
				CheckedAt:        time.Now().Add(-time.Duration(90-i) * time.Duration(svc.PollIntervalMinutes) * time.Minute),
			}
			if err := hcRepo.Create(ctx, hc); err != nil {
				fmt.Fprintf(os.Stderr, "create hc: %v\n", err)
			}
		}
	}

	// Seed cert checks for each domain.
	domains, _, err := domainRepo.List(ctx, 1000, 0)
	if err != nil {
		fmt.Fprintf(os.Stderr, "list domains: %v\n", err)
		os.Exit(1)
	}

	for _, d := range domains {
		expiryDays := []int{90, 45, 20, 10, 5}
		days := expiryDays[rand.Intn(len(expiryDays))]
		expiresAt := time.Now().Add(time.Duration(days) * 24 * time.Hour)

		var status entity.CertStatus
		switch {
		case days <= 30:
			status = entity.CertStatusExpiringSoon
		default:
			status = entity.CertStatusNormal
		}

		cc := &entity.DomainCertCheck{
			DomainID:  d.ID,
			ExpiresAt: &expiresAt,
			Status:    status,
		}
		if err := certRepo.Create(ctx, cc); err != nil {
			fmt.Fprintf(os.Stderr, "create cert check: %v\n", err)
		}
		fmt.Printf("Seeded cert check for %s: expires in %d days (%s)\n", d.Domain, days, status)
	}

	// Seed an incident.
	if len(services) >= 2 {
		incidentRepo := postgres.NewIncidentRepository(pool)
		updateRepo := postgres.NewIncidentUpdateRepository(pool)

		incident := &entity.Incident{
			Title:       "Elevated 5XX errors on Payment Service",
			Description: "Payment service returning intermittent 503 errors since 14:30 UTC",
			CreatedBy:   "admin@example.com",
			ServiceIDs:  []uuid.UUID{services[1].ID},
		}
		if err := incidentRepo.Create(ctx, incident); err != nil {
			fmt.Fprintf(os.Stderr, "create incident: %v\n", err)
		} else {
			fmt.Printf("Seeded incident: %s\n", incident.Title)
			update := &entity.IncidentUpdate{
				IncidentID: incident.ID,
				Status:     entity.IncidentIdentified,
				Message:    "Root cause identified: downstream payment gateway timeout",
				CreatedBy:  "admin@example.com",
			}
			updateRepo.Create(ctx, update)
		}
	}

	fmt.Println("Seed complete!")
}
