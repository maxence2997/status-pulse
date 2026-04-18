package main

import (
	"context"
	"encoding/json"
	"fmt"
	"math/rand"
	"os"
	"time"

	"github.com/google/uuid"
	"github.com/maxence2997/status-pulse/internal/domain/entity"
	"github.com/maxence2997/status-pulse/internal/infrastructure/postgres"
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
	domainRepo := postgres.NewDomainRepository(pool)
	hcRepo := postgres.NewHealthCheckRepository(pool)
	certRepo := postgres.NewDomainCertCheckRepository(pool)
	incidentRepo := postgres.NewIncidentRepository(pool)
	updateRepo := postgres.NewIncidentUpdateRepository(pool)
	subRepo := postgres.NewNotificationSubscriptionRepository(pool)

	// ── 1. Services ──
	fmt.Println("=== Creating services ===")
	created := make([]entity.Service, len(Services))
	for idx, fix := range Services {
		all, _ := serviceRepo.ListAll(ctx)
		found := false
		for _, e := range all {
			if e.Name == fix.Name {
				found = true
				created[idx] = e
				break
			}
		}
		if found {
			fmt.Printf("  [skip] %s\n", fix.Name)
			continue
		}

		svc := &entity.Service{
			Name: fix.Name, Category: fix.Category, Domain: fix.Domain,
			PollIntervalMinutes: fix.Interval,
		}
		if err := serviceRepo.Create(ctx, svc); err != nil {
			fmt.Fprintf(os.Stderr, "  [error] %s: %v\n", fix.Name, err)
			continue
		}
		created[idx] = *svc
		fmt.Printf("  [created] %s\n", fix.Name)

		// Auto-create domain.
		if d, _ := domainRepo.GetByDomain(ctx, fix.Domain); d == nil {
			domainRepo.Create(ctx, &entity.Domain{Domain: fix.Domain})
		}
	}

	// ── 2. Extra domains ──
	fmt.Println("\n=== Creating extra domains ===")
	for _, fix := range ExtraDomains {
		if d, _ := domainRepo.GetByDomain(ctx, fix.Domain); d != nil {
			fmt.Printf("  [skip] %s\n", fix.Domain)
			continue
		}
		domainRepo.Create(ctx, &entity.Domain{Domain: fix.Domain})
		fmt.Printf("  [created] %s\n", fix.Domain)
	}

	// ── 3. Health checks ──
	fmt.Println("\n=== Seeding health checks ===")
	for idx, svc := range created {
		if svc.ID == uuid.Nil {
			continue
		}
		existing, _ := hcRepo.ListRecentByServiceID(ctx, svc.ID, 1)
		if len(existing) > 0 {
			fmt.Printf("  [skip] %s\n", svc.Name)
			continue
		}

		fix := Services[idx]
		profile := fix.HealthProfile
		if profile == nil {
			profile = DefaultHealthProfile
		}

		for i := 0; i < HealthChecksPerService; i++ {
			status := profile[rand.Intn(len(profile))]
			needVerify := status == entity.StatusNeedVerify
			reason := ""
			if needVerify {
				reason = "5XX ratio 12% on POST /api/orders exceeds 10% threshold"
			}

			deps := fix.Dependencies
			if deps == nil {
				deps = []entity.DependencyStatus{{Name: "postgresql", Type: "database", Status: "healthy"}}
			}
			// Clone deps so we can mutate for degraded scenarios.
			depsClone := make([]entity.DependencyStatus, len(deps))
			copy(depsClone, deps)
			if status == entity.StatusDegraded && len(depsClone) > 0 {
				last := &depsClone[len(depsClone)-1]
				last.Status = "degraded"
				if last.Message == "" {
					last.Message = "high latency"
				}
			}

			// Set api_metrics time window based on check position.
			checkedAt := time.Now().Add(-time.Duration(HealthChecksPerService-i) * time.Duration(svc.PollIntervalMinutes) * time.Minute)
			var metrics *entity.APIMetrics
			if fix.APIMetrics != nil {
				m := *fix.APIMetrics
				m.Since = checkedAt.Add(-time.Duration(svc.PollIntervalMinutes) * time.Minute).Format(time.RFC3339)
				m.Until = checkedAt.Format(time.RFC3339)
				metrics = &m
			}

			deepResp := entity.DeepHealthResponse{
				Service:      svc.Name,
				Version:      "1.0.0",
				Status:       string(status),
				Dependencies: depsClone,
				APIMetrics:   metrics,
			}
			raw, _ := json.Marshal(deepResp)

			basicStatus := 200
			if status == entity.StatusUnhealthy {
				basicStatus = 503
			}

			hcRepo.Create(ctx, &entity.HealthCheck{
				ServiceID:        svc.ID,
				BasicStatus:      basicStatus,
				DeepStatus:       string(status),
				ReportedStatus:   string(status),
				EffectiveStatus:  status,
				NeedVerify:       needVerify,
				NeedVerifyReason: reason,
				RawResponse:      raw,
				CheckedAt:        checkedAt,
			})
		}
		fmt.Printf("  [seeded] %s — %d checks\n", svc.Name, HealthChecksPerService)
	}

	// ── 4. Cert checks ──
	fmt.Println("\n=== Seeding cert checks ===")
	domains, _, _ := domainRepo.List(ctx, 1000, 0)
	for _, d := range domains {
		if existing, _ := certRepo.GetLatestByDomainID(ctx, d.ID); existing != nil {
			fmt.Printf("  [skip] %s\n", d.Domain)
			continue
		}

		days := pickCertDays(d.Domain)
		expiresAt := time.Now().Add(time.Duration(days) * 24 * time.Hour)
		status := entity.CertStatusNormal
		if days <= 30 {
			status = entity.CertStatusExpiringSoon
		}
		if days <= 7 {
			status = entity.CertStatusCritical
		}
		if days <= 0 {
			status = entity.CertStatusExpired
		}

		certRepo.Create(ctx, &entity.DomainCertCheck{
			DomainID: d.ID, ExpiresAt: &expiresAt, Status: status,
		})
		fmt.Printf("  [seeded] %s — %dd (%s)\n", d.Domain, days, status)
	}

	// ── 5. Incidents ──
	fmt.Println("\n=== Seeding incidents ===")
	activeIncidents, _ := incidentRepo.ListActive(ctx)
	if len(activeIncidents) > 0 {
		fmt.Println("  [skip] active incidents already exist")
	} else {
		for _, fix := range Incidents {
			var svcIDs []uuid.UUID
			for _, idx := range fix.ServiceIndices {
				if idx >= 0 && idx < len(created) && created[idx].ID != uuid.Nil {
					svcIDs = append(svcIDs, created[idx].ID)
				}
			}
			incident := &entity.Incident{
				Title: fix.Title, Description: fix.Description,
				CreatedBy: fix.CreatedBy, ServiceIDs: svcIDs,
			}
			if err := incidentRepo.Create(ctx, incident); err != nil {
				fmt.Fprintf(os.Stderr, "  [error] %s: %v\n", fix.Title, err)
				continue
			}
			for _, u := range fix.Updates {
				updateRepo.Create(ctx, &entity.IncidentUpdate{
					IncidentID: incident.ID, Status: u.Status,
					Message: u.Message, CreatedBy: u.CreatedBy,
				})
				// Also update incident status.
				incident.Status = u.Status
				incidentRepo.Update(ctx, incident)
			}
			fmt.Printf("  [seeded] %s (%s)\n", fix.Title, incident.Status)
		}
	}

	// ── 6. Subscriptions ──
	fmt.Println("\n=== Seeding subscriptions ===")

	// Service subscriptions.
	for idx, svc := range created {
		if svc.ID == uuid.Nil {
			continue
		}
		fix := Services[idx]
		for _, email := range fix.SubscribeEmails {
			sub := &entity.NotificationSubscription{
				UserEmail:  email,
				EntityType: "service",
				EntityID:   svc.ID,
				Channel:    entity.ChannelEmail,
				Config:     []byte(`{}`),
			}
			if err := subRepo.Create(ctx, sub); err != nil {
				// Likely duplicate — skip silently.
				continue
			}
			fmt.Printf("  [subscribed] %s -> service:%s\n", email, svc.Name)
		}
	}

	// Domain subscriptions.
	domains, _, _ = domainRepo.List(ctx, 1000, 0)
	domainEmailMap := make(map[string][]string)
	for _, fix := range Services {
		domainEmailMap[fix.Domain] = append(domainEmailMap[fix.Domain], fix.SubscribeEmails...)
	}
	for _, fix := range ExtraDomains {
		domainEmailMap[fix.Domain] = append(domainEmailMap[fix.Domain], fix.SubscribeEmails...)
	}
	for _, d := range domains {
		emails := domainEmailMap[d.Domain]
		seen := make(map[string]bool)
		for _, email := range emails {
			if seen[email] {
				continue
			}
			seen[email] = true
			sub := &entity.NotificationSubscription{
				UserEmail:  email,
				EntityType: "domain",
				EntityID:   d.ID,
				Channel:    entity.ChannelEmail,
				Config:     []byte(`{}`),
			}
			if err := subRepo.Create(ctx, sub); err != nil {
				continue
			}
			fmt.Printf("  [subscribed] %s -> domain:%s\n", email, d.Domain)
		}
	}

	fmt.Println("\nSeed complete!")
}

func pickCertDays(domain string) int {
	// Check if there's a specific fixture for this domain.
	for _, fix := range ExtraDomains {
		if fix.Domain == domain && fix.CertExpiryDays > 0 {
			return fix.CertExpiryDays
		}
	}
	return DefaultCertExpiryDays[rand.Intn(len(DefaultCertExpiryDays))]
}
