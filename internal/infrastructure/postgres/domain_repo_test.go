package postgres

import (
	"context"
	"testing"
	"time"

	"github.com/maxence-charriere/status-pulse/internal/domain/entity"
)

func TestDomainRepository_CRUD(t *testing.T) {
	pool := testDB(t)
	repo := NewDomainRepository(pool)
	ctx := context.Background()

	// A1: Create
	d := &entity.Domain{
		Domain:       "example.com",
		NotifyEmails: []string{"alice@example.com"},
	}
	if err := repo.Create(ctx, d); err != nil {
		t.Fatalf("Create: %v", err)
	}
	if d.ID.String() == "00000000-0000-0000-0000-000000000000" {
		t.Fatal("expected ID to be set")
	}

	// A2: GetByID
	got, err := repo.GetByID(ctx, d.ID)
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	if got.Domain != "example.com" {
		t.Errorf("Domain = %q, want %q", got.Domain, "example.com")
	}

	// A3: GetByDomain
	got, err = repo.GetByDomain(ctx, "example.com")
	if err != nil {
		t.Fatalf("GetByDomain: %v", err)
	}
	if got == nil {
		t.Fatal("expected domain, got nil")
	}

	// A4: GetByDomain not found
	got, err = repo.GetByDomain(ctx, "notfound.com")
	if err != nil {
		t.Fatalf("GetByDomain: %v", err)
	}
	if got != nil {
		t.Fatalf("expected nil, got %v", got)
	}

	// B1: Update
	d.NotifyEmails = []string{"alice@example.com", "bob@example.com"}
	if err := repo.Update(ctx, d); err != nil {
		t.Fatalf("Update: %v", err)
	}
	got, _ = repo.GetByID(ctx, d.ID)
	if len(got.NotifyEmails) != 2 {
		t.Errorf("NotifyEmails length = %d, want 2", len(got.NotifyEmails))
	}

	// C1: List
	d2 := &entity.Domain{Domain: "another.com", NotifyEmails: []string{}}
	repo.Create(ctx, d2)
	domains, total, err := repo.List(ctx, 10, 0)
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if total != 2 {
		t.Errorf("total = %d, want 2", total)
	}
	if len(domains) != 2 {
		t.Errorf("domains length = %d, want 2", len(domains))
	}

	// D1: Delete
	if err := repo.Delete(ctx, d.ID); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	got, _ = repo.GetByID(ctx, d.ID)
	if got != nil {
		t.Fatal("expected nil after delete")
	}
}

func TestDomainCertCheckRepository(t *testing.T) {
	pool := testDB(t)
	domainRepo := NewDomainRepository(pool)
	checkRepo := NewDomainCertCheckRepository(pool)
	ctx := context.Background()

	d := &entity.Domain{Domain: "cert-test.com", NotifyEmails: []string{}}
	domainRepo.Create(ctx, d)

	// A1: Create cert check
	expiresAt := time.Now().Add(30 * 24 * time.Hour)
	c := &entity.DomainCertCheck{
		DomainID:  d.ID,
		ExpiresAt: &expiresAt,
		Status:    entity.CertStatusNormal,
	}
	if err := checkRepo.Create(ctx, c); err != nil {
		t.Fatalf("Create cert check: %v", err)
	}

	// A2: GetLatest
	latest, err := checkRepo.GetLatestByDomainID(ctx, d.ID)
	if err != nil {
		t.Fatalf("GetLatest: %v", err)
	}
	if latest == nil {
		t.Fatal("expected cert check, got nil")
	}
	if latest.Status != entity.CertStatusNormal {
		t.Errorf("Status = %q, want %q", latest.Status, entity.CertStatusNormal)
	}

	// B1: List
	checks, err := checkRepo.ListByDomainID(ctx, d.ID, 10)
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(checks) != 1 {
		t.Errorf("checks length = %d, want 1", len(checks))
	}
}

func TestDomainCertNotificationRepository(t *testing.T) {
	pool := testDB(t)
	domainRepo := NewDomainRepository(pool)
	notifRepo := NewDomainCertNotificationRepository(pool)
	ctx := context.Background()

	d := &entity.Domain{Domain: "notif-test.com", NotifyEmails: []string{}}
	domainRepo.Create(ctx, d)

	// A1: ExistsByDomainAndDays — false initially
	exists, err := notifRepo.ExistsByDomainAndDays(ctx, d.ID, 30)
	if err != nil {
		t.Fatalf("Exists: %v", err)
	}
	if exists {
		t.Fatal("expected false, got true")
	}

	// A2: Create then check exists
	n := &entity.DomainCertNotification{DomainID: d.ID, DaysBefore: 30}
	if err := notifRepo.Create(ctx, n); err != nil {
		t.Fatalf("Create: %v", err)
	}
	exists, _ = notifRepo.ExistsByDomainAndDays(ctx, d.ID, 30)
	if !exists {
		t.Fatal("expected true after create")
	}

	// A3: Different threshold still false
	exists, _ = notifRepo.ExistsByDomainAndDays(ctx, d.ID, 14)
	if exists {
		t.Fatal("expected false for different threshold")
	}
}
