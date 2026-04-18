package application

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"go.uber.org/zap"

	"github.com/maxence2997/status-pulse/internal/domain/entity"
	"github.com/maxence2997/status-pulse/internal/domain/port"
	"github.com/maxence2997/status-pulse/internal/domain/service"
)

type HealthCheckUseCase struct {
	healthChecker   port.HealthChecker
	healthCheckRepo port.HealthCheckRepository
	logger          *zap.Logger
}

func NewHealthCheckUseCase(
	healthChecker port.HealthChecker,
	healthCheckRepo port.HealthCheckRepository,
	logger *zap.Logger,
) *HealthCheckUseCase {
	return &HealthCheckUseCase{
		healthChecker:   healthChecker,
		healthCheckRepo: healthCheckRepo,
		logger:          logger,
	}
}

// Execute performs a two-stage health check for the given service,
// applies contradiction detection, and persists the result.
// It looks up the last check time and passes it as the "since" parameter
// so the service can scope api_metrics to the window since the last check.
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
	contradiction := service.DetectContradiction(result.BasicStatusCode, result.DeepResponse)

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

	return hc, nil
}
