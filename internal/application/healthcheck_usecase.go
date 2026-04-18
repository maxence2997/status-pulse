package application

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"go.uber.org/zap"

	"github.com/maxence2997/status-pulse/internal/domain/entity"
	"github.com/maxence2997/status-pulse/internal/domain/port"
	domainsvc "github.com/maxence2997/status-pulse/internal/domain/service"
)

type HealthCheckUseCase struct {
	healthChecker   port.HealthChecker
	healthCheckRepo port.HealthCheckRepository
	subRepo         port.NotificationSubscriptionRepository
	notifier        port.Notifier
	logger          *zap.Logger
}

func NewHealthCheckUseCase(
	healthChecker port.HealthChecker,
	healthCheckRepo port.HealthCheckRepository,
	subRepo port.NotificationSubscriptionRepository,
	notifier port.Notifier,
	logger *zap.Logger,
) *HealthCheckUseCase {
	return &HealthCheckUseCase{
		healthChecker:   healthChecker,
		healthCheckRepo: healthCheckRepo,
		subRepo:         subRepo,
		notifier:        notifier,
		logger:          logger,
	}
}

// Execute performs a two-stage health check for the given service,
// applies contradiction detection, persists the result, and sends
// notifications based on the trigger rules:
//   - unhealthy: notify immediately
//   - degraded: notify only after 2 consecutive degraded checks
//   - need_verify / healthy: no notification
func (uc *HealthCheckUseCase) Execute(ctx context.Context, svc *entity.Service) (*entity.HealthCheck, error) {
	// Look up when we last checked this service.
	var since time.Time
	lastCheck, err := uc.healthCheckRepo.GetLatestByServiceID(ctx, svc.ID)
	if err != nil {
		uc.logger.Warn("failed to get last check time, proceeding without since",
			zap.String("service", svc.Name),
			zap.Error(err),
		)
	}
	if lastCheck != nil {
		since = lastCheck.CheckedAt
	}

	result := uc.healthChecker.Check(ctx, svc.Domain, since)

	// Apply contradiction detection.
	contradiction := domainsvc.DetectContradiction(result.BasicStatusCode, result.DeepResponse)

	hc := &entity.HealthCheck{
		ServiceID:        svc.ID,
		BasicStatus:      result.BasicStatusCode,
		EffectiveStatus:  contradiction.EffectiveStatus,
		NeedVerify:       contradiction.NeedVerify,
		NeedVerifyReason: contradiction.NeedVerifyReason,
	}

	if result.DeepResponse != nil {
		hc.DeepStatus = result.DeepResponse.Status
		hc.ReportedStatus = result.DeepResponse.Status
		raw, _ := json.Marshal(result.DeepResponse)
		hc.RawResponse = raw
	}

	if result.Error != nil {
		uc.logger.Warn("health check error",
			zap.String("service", svc.Name),
			zap.String("domain", svc.Domain),
			zap.Error(result.Error),
		)
	}

	if err := uc.healthCheckRepo.Create(ctx, hc); err != nil {
		return nil, fmt.Errorf("persist health check: %w", err)
	}

	// Notification logic.
	uc.maybeNotify(ctx, svc, hc, lastCheck)

	return hc, nil
}

// maybeNotify sends notifications based on status:
//   - unhealthy → immediate
//   - degraded → only if previous check was also degraded (consecutive 2)
//   - need_verify, healthy → no notification
func (uc *HealthCheckUseCase) maybeNotify(ctx context.Context, svc *entity.Service, current *entity.HealthCheck, previous *entity.HealthCheck) {
	shouldNotify := false

	switch current.EffectiveStatus {
	case entity.StatusUnhealthy:
		shouldNotify = true
	case entity.StatusDegraded:
		// Only notify if previous check was also degraded.
		if previous != nil && previous.EffectiveStatus == entity.StatusDegraded {
			shouldNotify = true
		}
	}

	if !shouldNotify {
		return
	}

	subs, err := uc.subRepo.ListByEntity(ctx, "service", svc.ID)
	if err != nil {
		uc.logger.Error("list service subscribers for notification",
			zap.String("service", svc.Name),
			zap.Error(err),
		)
		return
	}

	for _, sub := range subs {
		notif := domainsvc.BuildHealthChangeNotification(*svc, *current, sub)
		if err := uc.notifier.Send(ctx, notif); err != nil {
			uc.logger.Error("send health notification",
				zap.String("service", svc.Name),
				zap.String("email", sub.UserEmail),
				zap.Error(err),
			)
		}
	}
}
