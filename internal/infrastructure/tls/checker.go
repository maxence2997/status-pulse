package tls

import (
	"context"
	"crypto/tls"
	"fmt"
	"net"
	"time"

	"github.com/maxence-charriere/status-pulse/internal/domain/port"
)

const defaultTimeout = 10 * time.Second

type Checker struct {
	timeout   time.Duration
	tlsConfig *tls.Config
}

type Option func(*Checker)

// WithTLSConfig overrides the TLS config (useful for testing with self-signed certs).
func WithTLSConfig(cfg *tls.Config) Option {
	return func(c *Checker) {
		c.tlsConfig = cfg
	}
}

func NewChecker(timeout time.Duration, opts ...Option) *Checker {
	if timeout == 0 {
		timeout = defaultTimeout
	}
	c := &Checker{timeout: timeout}
	for _, opt := range opts {
		opt(c)
	}
	return c
}

func (c *Checker) Check(ctx context.Context, domain string) port.CertCheckResult {
	host, portStr := splitHostPort(domain)
	addr := net.JoinHostPort(host, portStr)

	tlsCfg := c.tlsConfig
	if tlsCfg == nil {
		tlsCfg = &tls.Config{ServerName: host}
	} else {
		tlsCfg = tlsCfg.Clone()
		if tlsCfg.ServerName == "" {
			tlsCfg.ServerName = host
		}
	}

	dialer := &net.Dialer{Timeout: c.timeout}
	conn, err := tls.DialWithDialer(dialer, "tcp", addr, tlsCfg)
	if err != nil {
		return port.CertCheckResult{Error: fmt.Errorf("TLS dial %s: %w", domain, err)}
	}
	defer conn.Close()

	certs := conn.ConnectionState().PeerCertificates
	if len(certs) == 0 {
		return port.CertCheckResult{Error: fmt.Errorf("no certificates from %s", domain)}
	}

	expiry := certs[0].NotAfter
	return port.CertCheckResult{ExpiresAt: &expiry}
}

func splitHostPort(domain string) (host, port string) {
	host, port, err := net.SplitHostPort(domain)
	if err != nil {
		// No port specified, default to 443.
		return domain, "443"
	}
	return host, port
}
