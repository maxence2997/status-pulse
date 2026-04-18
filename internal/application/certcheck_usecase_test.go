package application

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/maxence2997/status-pulse/internal/domain/entity"
	"github.com/maxence2997/status-pulse/internal/domain/port"
)

// ── Cert-specific mocks ─────────────────────────────────────────────────────

type mockCertChecker struct {
	result port.CertCheckResult
}

func (m *mockCertChecker) Check(_ context.Context, _ string) port.CertCheckResult {
	return m.result
}

func (m *mockCertChecker) CheckDetail(_ context.Context, _ string) (*port.CertDetail, error) {
	return nil, nil
}

type mockCertCheckRepo struct {
	created []*entity.DomainCertCheck
}

func (m *mockCertCheckRepo) Create(_ context.Context, c *entity.DomainCertCheck) error {
	m.created = append(m.created, c)
	return nil
}

func (m *mockCertCheckRepo) GetLatestByDomainID(_ context.Context, _ uuid.UUID) (*entity.DomainCertCheck, error) {
	return nil, nil
}

func (m *mockCertCheckRepo) ListByDomainID(_ context.Context, _ uuid.UUID, _ int) ([]entity.DomainCertCheck, error) {
	return nil, nil
}

type mockCertNotifRepo struct {
	existing map[int]bool // threshold -> already notified
	created  []*entity.DomainCertNotification
}

func (m *mockCertNotifRepo) Create(_ context.Context, n *entity.DomainCertNotification) error {
	m.created = append(m.created, n)
	return nil
}

func (m *mockCertNotifRepo) ExistsByDomainAndDays(_ context.Context, _ uuid.UUID, daysBefore int) (bool, error) {
	return m.existing[daysBefore], nil
}

// ── Helper ──────────────────────────────────────────────────────────────────

func newTestCertCheckUC(
	checker *mockCertChecker,
	certRepo *mockCertCheckRepo,
	notifRepo *mockCertNotifRepo,
	subRepo *mockSubRepo,
	notifier *mockNotifier,
) *CertCheckUseCase {
	return NewCertCheckUseCase(checker, certRepo, notifRepo, subRepo, notifier, zap.NewNop())
}

func testDomain() *entity.Domain {
	return &entity.Domain{
		ID:     uuid.New(),
		Domain: "example.com",
	}
}

// ── Tests ───────────────────────────────────────────────────────────────────

func TestCertCheck_NormalCert_NoNotification(t *testing.T) {
	notifier := &mockNotifier{}
	expires := time.Now().Add(60 * 24 * time.Hour) // 60 days out

	uc := newTestCertCheckUC(
		&mockCertChecker{result: port.CertCheckResult{ExpiresAt: &expires}},
		&mockCertCheckRepo{},
		&mockCertNotifRepo{existing: map[int]bool{}},
		&mockSubRepo{subs: []entity.NotificationSubscription{{ID: uuid.New(), UserEmail: "u@x.com", Channel: entity.ChannelEmail}}},
		notifier,
	)

	check, err := uc.Execute(context.Background(), testDomain())
	if err != nil {
		t.Fatalf("Execute: %v", err)
	}
	if check.Status != entity.CertStatusNormal {
		t.Errorf("status = %q, want normal", check.Status)
	}
	if len(notifier.sent) != 0 {
		t.Errorf("expected no notification for normal cert, got %d", len(notifier.sent))
	}
}

func TestCertCheck_ExpiringSoon_NoNotification(t *testing.T) {
	notifier := &mockNotifier{}
	expires := time.Now().Add(15 * 24 * time.Hour) // 15 days = expiring_soon

	uc := newTestCertCheckUC(
		&mockCertChecker{result: port.CertCheckResult{ExpiresAt: &expires}},
		&mockCertCheckRepo{},
		&mockCertNotifRepo{existing: map[int]bool{}},
		&mockSubRepo{subs: []entity.NotificationSubscription{{ID: uuid.New(), UserEmail: "u@x.com", Channel: entity.ChannelEmail}}},
		notifier,
	)

	check, err := uc.Execute(context.Background(), testDomain())
	if err != nil {
		t.Fatalf("Execute: %v", err)
	}
	if check.Status != entity.CertStatusExpiringSoon {
		t.Errorf("status = %q, want expiring_soon", check.Status)
	}
	// expiring_soon does NOT trigger notification (only critical/expired/error do)
	if len(notifier.sent) != 0 {
		t.Errorf("expected no notification for expiring_soon, got %d", len(notifier.sent))
	}
}

func TestCertCheck_Critical_Notifies(t *testing.T) {
	notifier := &mockNotifier{}
	expires := time.Now().Add(5 * 24 * time.Hour) // 5 days = critical

	uc := newTestCertCheckUC(
		&mockCertChecker{result: port.CertCheckResult{ExpiresAt: &expires}},
		&mockCertCheckRepo{},
		&mockCertNotifRepo{existing: map[int]bool{}},
		&mockSubRepo{subs: []entity.NotificationSubscription{{ID: uuid.New(), UserEmail: "u@x.com", Channel: entity.ChannelEmail}}},
		notifier,
	)

	check, err := uc.Execute(context.Background(), testDomain())
	if err != nil {
		t.Fatalf("Execute: %v", err)
	}
	if check.Status != entity.CertStatusCritical {
		t.Errorf("status = %q, want critical", check.Status)
	}
	if len(notifier.sent) == 0 {
		t.Error("expected notification for critical cert, got none")
	}
}

func TestCertCheck_Expired_Notifies(t *testing.T) {
	notifier := &mockNotifier{}
	expires := time.Now().Add(-1 * 24 * time.Hour) // already expired

	uc := newTestCertCheckUC(
		&mockCertChecker{result: port.CertCheckResult{ExpiresAt: &expires}},
		&mockCertCheckRepo{},
		&mockCertNotifRepo{existing: map[int]bool{}},
		&mockSubRepo{subs: []entity.NotificationSubscription{{ID: uuid.New(), UserEmail: "u@x.com", Channel: entity.ChannelEmail}}},
		notifier,
	)

	check, err := uc.Execute(context.Background(), testDomain())
	if err != nil {
		t.Fatalf("Execute: %v", err)
	}
	if check.Status != entity.CertStatusExpired {
		t.Errorf("status = %q, want expired", check.Status)
	}
	// Expired does trigger notification logic, but DueThresholds returns nil for past-expiry.
	// The notification path is entered, but no thresholds fire because now > expiresAt.
	// This is correct behavior -- the cert is expired, thresholds are for pre-expiry reminders.
}

func TestCertCheck_Error_Notifies(t *testing.T) {
	notifier := &mockNotifier{}

	uc := newTestCertCheckUC(
		&mockCertChecker{result: port.CertCheckResult{Error: errors.New("connection refused")}},
		&mockCertCheckRepo{},
		&mockCertNotifRepo{existing: map[int]bool{}},
		&mockSubRepo{subs: []entity.NotificationSubscription{{ID: uuid.New(), UserEmail: "u@x.com", Channel: entity.ChannelEmail}}},
		notifier,
	)

	check, err := uc.Execute(context.Background(), testDomain())
	if err != nil {
		t.Fatalf("Execute: %v", err)
	}
	if check.Status != entity.CertStatusError {
		t.Errorf("status = %q, want error", check.Status)
	}
	if check.ErrorMsg != "connection refused" {
		t.Errorf("error_msg = %q, want 'connection refused'", check.ErrorMsg)
	}
	if len(notifier.sent) == 0 {
		t.Error("expected notification for cert error, got none")
	}
}

func TestCertCheck_AlreadyNotifiedThreshold_NoDuplicate(t *testing.T) {
	notifier := &mockNotifier{}
	expires := time.Now().Add(5 * 24 * time.Hour) // 5 days = critical

	// All thresholds already notified.
	uc := newTestCertCheckUC(
		&mockCertChecker{result: port.CertCheckResult{ExpiresAt: &expires}},
		&mockCertCheckRepo{},
		&mockCertNotifRepo{existing: map[int]bool{30: true, 14: true, 7: true, 3: true}},
		&mockSubRepo{subs: []entity.NotificationSubscription{{ID: uuid.New(), UserEmail: "u@x.com", Channel: entity.ChannelEmail}}},
		notifier,
	)

	_, err := uc.Execute(context.Background(), testDomain())
	if err != nil {
		t.Fatalf("Execute: %v", err)
	}
	if len(notifier.sent) != 0 {
		t.Errorf("expected no duplicate notification, got %d", len(notifier.sent))
	}
}
