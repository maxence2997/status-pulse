package port

import (
	"context"
	"time"
)

// CertCheckResult holds the result of a TLS certificate check.
type CertCheckResult struct {
	ExpiresAt *time.Time
	Error     error
}

// CertChecker checks TLS certificate expiry for a domain.
type CertChecker interface {
	Check(ctx context.Context, domain string) CertCheckResult
}
