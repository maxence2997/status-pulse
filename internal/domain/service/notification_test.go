package service

import (
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/maxence2997/status-pulse/internal/domain/entity"
)

func newSub() entity.NotificationSubscription {
	return entity.NotificationSubscription{
		ID:         uuid.New(),
		UserEmail:  "user@example.com",
		EntityType: "domain",
		EntityID:   uuid.New(),
		Channel:    entity.ChannelEmail,
	}
}

func TestBuildCertExpiryNotification_SubjectFormat(t *testing.T) {
	sub := newSub()
	expires := time.Now().Add(10 * 24 * time.Hour)

	n := BuildCertExpiryNotification("example.com", 10, expires, sub)

	if !strings.Contains(n.Subject, "[StatusPulse]") {
		t.Errorf("subject missing [StatusPulse] prefix: %s", n.Subject)
	}
	if !strings.Contains(n.Subject, "example.com") {
		t.Errorf("subject missing domain: %s", n.Subject)
	}
	if !strings.Contains(n.Subject, "10 days") {
		t.Errorf("subject missing days remaining: %s", n.Subject)
	}
}

func TestBuildCertExpiryNotification_UrgencyLevels(t *testing.T) {
	sub := newSub()
	expires := time.Now().Add(30 * 24 * time.Hour)

	tests := []struct {
		days    int
		urgency string
	}{
		{30, "Reminder"},
		{20, "Reminder"},
		{8, "Reminder"},
		{7, "Warning"},
		{5, "Warning"},
		{4, "Warning"},
		{3, "URGENT"},
		{1, "URGENT"},
	}

	for _, tt := range tests {
		t.Run(tt.urgency+"_"+string(rune('0'+tt.days)), func(t *testing.T) {
			n := BuildCertExpiryNotification("example.com", tt.days, expires, sub)
			if !strings.Contains(n.Subject, tt.urgency) {
				t.Errorf("days=%d: expected urgency %q in subject %q", tt.days, tt.urgency, n.Subject)
			}
		})
	}
}

func TestBuildCertExpiryNotification_BodyContainsKeyFields(t *testing.T) {
	sub := newSub()
	expires := time.Date(2026, 5, 1, 12, 0, 0, 0, time.UTC)

	n := BuildCertExpiryNotification("example.com", 14, expires, sub)

	for _, want := range []string{"example.com", "2026/05/01 12:00 UTC", "14"} {
		if !strings.Contains(n.Body, want) {
			t.Errorf("body missing %q", want)
		}
	}
	if n.Channel != "email" {
		t.Errorf("channel = %q, want email", n.Channel)
	}
	if n.To != "user@example.com" {
		t.Errorf("to = %q, want user@example.com", n.To)
	}
}

func TestBuildCertErrorNotification(t *testing.T) {
	sub := newSub()
	n := BuildCertErrorNotification("broken.com", "connection refused", sub)

	if !strings.Contains(n.Subject, "[StatusPulse]") {
		t.Errorf("subject missing [StatusPulse]: %s", n.Subject)
	}
	if !strings.Contains(n.Subject, "ERROR") {
		t.Errorf("subject missing ERROR: %s", n.Subject)
	}
	if !strings.Contains(n.Subject, "broken.com") {
		t.Errorf("subject missing domain: %s", n.Subject)
	}
	if !strings.Contains(n.Body, "connection refused") {
		t.Errorf("body missing error message")
	}
	if !strings.Contains(n.Body, "broken.com") {
		t.Errorf("body missing domain")
	}
}

func TestBuildHealthChangeNotification(t *testing.T) {
	sub := newSub()
	sub.EntityType = "service"
	svc := entity.Service{
		ID:     uuid.New(),
		Name:   "api-gateway",
		Domain: "api.example.com",
	}
	hc := entity.HealthCheck{
		EffectiveStatus: entity.StatusUnhealthy,
		CheckedAt:       time.Date(2026, 4, 17, 10, 30, 0, 0, time.UTC),
	}

	n := BuildHealthChangeNotification(svc, hc, sub)

	if !strings.Contains(n.Subject, "[StatusPulse]") {
		t.Errorf("subject missing [StatusPulse]: %s", n.Subject)
	}
	if !strings.Contains(n.Subject, "api-gateway") {
		t.Errorf("subject missing service name: %s", n.Subject)
	}
	if !strings.Contains(n.Subject, "UNHEALTHY") {
		t.Errorf("subject missing uppercase status: %s", n.Subject)
	}
	for _, want := range []string{"api-gateway", "api.example.com", "UNHEALTHY", "2026/04/17 10:30 UTC"} {
		if !strings.Contains(n.Body, want) {
			t.Errorf("body missing %q", want)
		}
	}
}

func TestBuildHealthChangeNotification_NeedVerify(t *testing.T) {
	sub := newSub()
	hc := entity.HealthCheck{
		EffectiveStatus:  entity.StatusNeedVerify,
		NeedVerify:       true,
		NeedVerifyReason: "status mismatch between basic and deep",
		CheckedAt:        time.Now(),
	}
	svc := entity.Service{Name: "svc", Domain: "svc.example.com"}

	n := BuildHealthChangeNotification(svc, hc, sub)

	if !strings.Contains(n.Body, "Contradiction Detected") {
		t.Errorf("body missing contradiction detail")
	}
	if !strings.Contains(n.Body, "status mismatch between basic and deep") {
		t.Errorf("body missing need_verify reason")
	}
}

func TestBuildIncidentCreatedNotification(t *testing.T) {
	sub := newSub()
	incident := entity.Incident{
		ID:          uuid.New(),
		Title:       "Database outage",
		Description: "Primary DB unreachable",
		Status:      entity.IncidentInvestigating,
		CreatedBy:   "admin@example.com",
		CreatedAt:   time.Date(2026, 4, 17, 9, 0, 0, 0, time.UTC),
	}

	n := BuildIncidentCreatedNotification(incident, sub)

	if !strings.Contains(n.Subject, "[StatusPulse]") {
		t.Errorf("subject missing [StatusPulse]: %s", n.Subject)
	}
	if !strings.Contains(n.Subject, "Database outage") {
		t.Errorf("subject missing incident title: %s", n.Subject)
	}
	for _, want := range []string{"Database outage", "INVESTIGATING", "admin@example.com", "2026/04/17 09:00 UTC", "Primary DB unreachable"} {
		if !strings.Contains(n.Body, want) {
			t.Errorf("body missing %q", want)
		}
	}
}

func TestBuildIncidentUpdateNotification(t *testing.T) {
	sub := newSub()
	incident := entity.Incident{
		Title: "Database outage",
	}
	update := entity.IncidentUpdate{
		Status:    entity.IncidentResolved,
		Message:   "Issue resolved after failover",
		CreatedBy: "oncall@example.com",
		CreatedAt: time.Date(2026, 4, 17, 11, 0, 0, 0, time.UTC),
	}

	n := BuildIncidentUpdateNotification(incident, update, sub)

	if !strings.Contains(n.Subject, "[StatusPulse]") {
		t.Errorf("subject missing [StatusPulse]: %s", n.Subject)
	}
	if !strings.Contains(n.Subject, "RESOLVED") {
		t.Errorf("subject missing status: %s", n.Subject)
	}
	if !strings.Contains(n.Subject, "Database outage") {
		t.Errorf("subject missing title: %s", n.Subject)
	}
	for _, want := range []string{"Database outage", "RESOLVED", "oncall@example.com", "2026/04/17 11:00 UTC", "Issue resolved after failover"} {
		if !strings.Contains(n.Body, want) {
			t.Errorf("body missing %q", want)
		}
	}
}
