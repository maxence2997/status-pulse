package port

import (
	"context"

	"github.com/maxence-charriere/status-pulse/internal/domain/entity"
)

// HealthCheckResult holds the result of a two-stage health check.
type HealthCheckResult struct {
	BasicStatusCode int                        // HTTP status code from GET /health
	DeepResponse    *entity.DeepHealthResponse // nil if basic check failed
	Error           error
}

// HealthChecker performs two-stage health checks on services.
type HealthChecker interface {
	Check(ctx context.Context, domain string) HealthCheckResult
}
