package port

import (
	"context"
	"time"

	"github.com/maxence2997/status-pulse/internal/domain/entity"
)

// HealthCheckResult holds the result of a two-stage health check.
type HealthCheckResult struct {
	BasicStatusCode int                        // HTTP status code from GET /health
	DeepResponse    *entity.DeepHealthResponse // nil if basic check failed
	Error           error
}

// HealthChecker performs two-stage health checks on services.
type HealthChecker interface {
	// Check performs a two-stage health check.
	// since is passed as ?since= query parameter to /health/pulse so the service
	// can scope api_metrics to the window since the last check. Zero value means
	// no parameter is sent (service falls back to its default window).
	Check(ctx context.Context, domain string, since time.Time) HealthCheckResult
}
