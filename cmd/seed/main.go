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

type seedService struct {
	Name     string
	Category string
	Domain   string
	Interval int
	Emails   []string
}

var seedServices = []seedService{
	{"Order Service", "backend", "order.example.com", 5, []string{"team@example.com"}},
	{"Payment Service", "backend", "payment.example.com", 3, []string{"payment@example.com"}},
	{"User Service", "backend", "user.example.com", 5, []string{"team@example.com"}},
	{"Notification Service", "backend", "notify.example.com", 10, []string{"team@example.com"}},
	{"Web App", "frontend", "app.example.com", 5, []string{"frontend@example.com"}},
	{"Admin Dashboard", "frontend", "admin.example.com", 10, []string{"admin@example.com"}},
}

var extraDomains = []struct {
	Domain string
	Emails []string
}{
	{"api.example.com", []string{"ops@example.com"}},
	{"cdn.example.com", []string{"ops@example.com"}},
}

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
	domainRepo := postgres.NewDomainRepository(pool)
	hcRepo := postgres.NewHealthCheckRepository(pool)
	certRepo := postgres.NewDomainCertCheckRepository(pool)
	incidentRepo := postgres.NewIncidentRepository(pool)
	updateRepo := postgres.NewIncidentUpdateRepository(pool)

	// ── 1. Create services (skip if exists) ──
	fmt.Println("=== Creating services ===")
	var createdServices []entity.Service
	for _, s := range seedServices {
		existing, _ := serviceRepo.ListAll(ctx)
		found := false
		for _, e := range existing {
			if e.Name == s.Name {
				found = true
				createdServices = append(createdServices, e)
				fmt.Printf("  [skip] %s already exists\n", s.Name)
				break
			}
		}
		if found {
			continue
		}

		svc := &entity.Service{
			Name:                s.Name,
			Category:            s.Category,
			Domain:              s.Domain,
			PollIntervalMinutes: s.Interval,
			NotifyEmails:        s.Emails,
		}
		if err := serviceRepo.Create(ctx, svc); err != nil {
			fmt.Fprintf(os.Stderr, "  [error] %s: %v\n", s.Name, err)
			continue
		}
		createdServices = append(createdServices, *svc)
		fmt.Printf("  [created] %s\n", s.Name)

		// Auto-create domain.
		d, _ := domainRepo.GetByDomain(ctx, s.Domain)
		if d == nil {
			domainRepo.Create(ctx, &entity.Domain{
				Domain:       s.Domain,
				NotifyEmails: s.Emails,
			})
		}
	}

	// ── 2. Create extra domains ──
	fmt.Println("\n=== Creating extra domains ===")
	for _, ed := range extraDomains {
		d, _ := domainRepo.GetByDomain(ctx, ed.Domain)
		if d != nil {
			fmt.Printf("  [skip] %s already exists\n", ed.Domain)
			continue
		}
		domainRepo.Create(ctx, &entity.Domain{
			Domain:       ed.Domain,
			NotifyEmails: ed.Emails,
		})
		fmt.Printf("  [created] %s\n", ed.Domain)
	}

	// ── 3. Seed health checks (90 per service) ──
	fmt.Println("\n=== Seeding health checks ===")
	statuses := []entity.ServiceStatus{
		entity.StatusHealthy, entity.StatusHealthy, entity.StatusHealthy,
		entity.StatusHealthy, entity.StatusHealthy, entity.StatusHealthy,
		entity.StatusHealthy, entity.StatusHealthy,
		entity.StatusDegraded, entity.StatusNeedVerify,
	}

	for _, svc := range createdServices {
		// Check if already seeded.
		existing, _ := hcRepo.ListRecentByServiceID(ctx, svc.ID, 1)
		if len(existing) > 0 {
			fmt.Printf("  [skip] %s already has health checks\n", svc.Name)
			continue
		}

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

			hcRepo.Create(ctx, &entity.HealthCheck{
				ServiceID:        svc.ID,
				BasicStatus:      200,
				DeepStatus:       string(status),
				ReportedStatus:   string(status),
				EffectiveStatus:  status,
				NeedVerify:       needVerify,
				NeedVerifyReason: reason,
				RawResponse:      raw,
				CheckedAt:        time.Now().Add(-time.Duration(90-i) * time.Duration(svc.PollIntervalMinutes) * time.Minute),
			})
		}
		fmt.Printf("  [seeded] %s — 90 health checks\n", svc.Name)
	}

	// ── 4. Seed cert checks ──
	fmt.Println("\n=== Seeding cert checks ===")
	domains, _, _ := domainRepo.List(ctx, 1000, 0)
	for _, d := range domains {
		existing, _ := certRepo.GetLatestByDomainID(ctx, d.ID)
		if existing != nil {
			fmt.Printf("  [skip] %s already has cert check\n", d.Domain)
			continue
		}

		expiryDays := []int{90, 45, 20, 10, 5}
		days := expiryDays[rand.Intn(len(expiryDays))]
		expiresAt := time.Now().Add(time.Duration(days) * 24 * time.Hour)
		status := entity.CertStatusNormal
		if days <= 30 {
			status = entity.CertStatusExpiringSoon
		}

		certRepo.Create(ctx, &entity.DomainCertCheck{
			DomainID:  d.ID,
			ExpiresAt: &expiresAt,
			Status:    status,
		})
		fmt.Printf("  [seeded] %s — expires in %d days (%s)\n", d.Domain, days, status)
	}

	// ── 5. Seed incident ──
	fmt.Println("\n=== Seeding incident ===")
	if len(createdServices) >= 2 {
		activeIncidents, _ := incidentRepo.ListActive(ctx)
		if len(activeIncidents) > 0 {
			fmt.Println("  [skip] active incident already exists")
		} else {
			incident := &entity.Incident{
				Title:       "Elevated 5XX errors on Payment Service",
				Description: "Payment service returning intermittent 503 errors since 14:30 UTC",
				CreatedBy:   "admin@example.com",
				ServiceIDs:  []uuid.UUID{createdServices[1].ID},
			}
			if err := incidentRepo.Create(ctx, incident); err != nil {
				fmt.Fprintf(os.Stderr, "  [error] incident: %v\n", err)
			} else {
				updateRepo.Create(ctx, &entity.IncidentUpdate{
					IncidentID: incident.ID,
					Status:     entity.IncidentIdentified,
					Message:    "Root cause identified: downstream payment gateway timeout",
					CreatedBy:  "admin@example.com",
				})
				fmt.Printf("  [seeded] %s\n", incident.Title)
			}
		}
	}

	fmt.Println("\nSeed complete!")
}
