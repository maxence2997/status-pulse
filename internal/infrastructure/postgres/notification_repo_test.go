package postgres

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/google/uuid"
	"github.com/maxence2997/status-pulse/internal/domain/entity"
)

func TestNotificationSubscriptionRepository(t *testing.T) {
	pool := testDB(t)
	serviceRepo := NewServiceRepository(pool)
	subRepo := NewNotificationSubscriptionRepository(pool)
	ctx := context.Background()

	s := &entity.Service{
		Name: "sub-test-svc", Category: "test", Domain: "sub.com",
		PollIntervalMinutes: 5,
	}
	serviceRepo.Create(ctx, s)

	// A1: Create subscription
	sub := &entity.NotificationSubscription{
		UserEmail:  "alice@example.com",
		EntityType: "service",
		EntityID:   s.ID,
		Channel:    entity.ChannelEmail,
		Config:     json.RawMessage(`{}`),
	}
	if err := subRepo.Create(ctx, sub); err != nil {
		t.Fatalf("Create: %v", err)
	}

	// A2: ListByUserEmail
	subs, err := subRepo.ListByUserEmail(ctx, "alice@example.com")
	if err != nil {
		t.Fatalf("ListByUser: %v", err)
	}
	if len(subs) != 1 {
		t.Errorf("subs length = %d, want 1", len(subs))
	}
	if subs[0].EntityType != "service" {
		t.Errorf("EntityType = %q, want %q", subs[0].EntityType, "service")
	}

	// A3: ListByEntity
	subs, err = subRepo.ListByEntity(ctx, "service", s.ID)
	if err != nil {
		t.Fatalf("ListByEntity: %v", err)
	}
	if len(subs) != 1 {
		t.Errorf("subs length = %d, want 1", len(subs))
	}

	// A4: ListByEntity with different type returns empty
	subs, err = subRepo.ListByEntity(ctx, "domain", s.ID)
	if err != nil {
		t.Fatalf("ListByEntity domain: %v", err)
	}
	if len(subs) != 0 {
		t.Errorf("subs length = %d, want 0", len(subs))
	}

	// B1: Delete
	if err := subRepo.Delete(ctx, sub.ID); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	subs, _ = subRepo.ListByUserEmail(ctx, "alice@example.com")
	if len(subs) != 0 {
		t.Errorf("subs after delete = %d, want 0", len(subs))
	}
}

func TestAuditLogRepository(t *testing.T) {
	pool := testDB(t)
	repo := NewAuditLogRepository(pool)
	ctx := context.Background()

	entityID := uuid.New()

	// A1: Create audit log
	log := &entity.AuditLog{
		EntityType: "domain",
		EntityID:   entityID,
		Action:     entity.AuditCreate,
		ActorEmail: "admin@example.com",
		AfterData:  json.RawMessage(`{"domain":"example.com"}`),
	}
	if err := repo.Create(ctx, log); err != nil {
		t.Fatalf("Create: %v", err)
	}

	// A2: Create another
	log2 := &entity.AuditLog{
		EntityType: "domain",
		EntityID:   entityID,
		Action:     entity.AuditUpdate,
		ActorEmail: "admin@example.com",
		BeforeData: json.RawMessage(`{"domain":"example.com"}`),
		AfterData:  json.RawMessage(`{"domain":"new.example.com"}`),
	}
	repo.Create(ctx, log2)

	// B1: ListByEntity
	logs, total, err := repo.ListByEntity(ctx, "domain", entityID, 10, 0)
	if err != nil {
		t.Fatalf("ListByEntity: %v", err)
	}
	if total != 2 {
		t.Errorf("total = %d, want 2", total)
	}
	if len(logs) != 2 {
		t.Errorf("logs length = %d, want 2", len(logs))
	}
	// Most recent first
	if logs[0].Action != entity.AuditUpdate {
		t.Errorf("first log action = %q, want %q", logs[0].Action, entity.AuditUpdate)
	}
}
