package tls

import (
	"context"
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/rsa"
	"crypto/tls"
	"crypto/x509"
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

// CheckDetail performs a full TLS check and returns detailed chain information.
func (c *Checker) CheckDetail(ctx context.Context, domain string) (*port.CertDetail, error) {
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
		return nil, fmt.Errorf("TLS dial %s: %w", domain, err)
	}
	defer conn.Close()

	state := conn.ConnectionState()

	// Resolve IP.
	ip := ""
	if tcpAddr, ok := conn.RemoteAddr().(*net.TCPAddr); ok {
		ip = tcpAddr.IP.String()
	}

	detail := &port.CertDetail{
		ServerHostname: host,
		IP:             ip,
		Port:           portStr,
		Protocol:       tlsVersionString(state.Version),
		CipherSuite:    tls.CipherSuiteName(state.CipherSuite),
		CheckedAt:      time.Now(),
	}

	// Build chain items.
	for _, cert := range state.PeerCertificates {
		item := certToChainItem(cert)
		detail.Chain = append(detail.Chain, item)
	}

	// Verify the chain.
	if len(state.PeerCertificates) > 0 {
		opts := x509.VerifyOptions{
			DNSName:       host,
			Intermediates: x509.NewCertPool(),
		}
		for _, cert := range state.PeerCertificates[1:] {
			opts.Intermediates.AddCert(cert)
		}
		_, verifyErr := state.PeerCertificates[0].Verify(opts)
		detail.ChainValid = verifyErr == nil
		if verifyErr != nil {
			detail.ChainError = verifyErr.Error()
		}
	}

	return detail, nil
}

func certToChainItem(cert *x509.Certificate) port.CertChainItem {
	return port.CertChainItem{
		Subject:            cert.Subject.String(),
		Issuer:             cert.Issuer.String(),
		SerialNumber:       cert.SerialNumber.Text(16),
		SignatureAlgorithm: cert.SignatureAlgorithm.String(),
		PublicKeyAlgorithm: cert.PublicKeyAlgorithm.String(),
		PublicKeyBits:      publicKeyBits(cert),
		NotBefore:          cert.NotBefore,
		NotAfter:           cert.NotAfter,
		DNSNames:           cert.DNSNames,
		IsCA:               cert.IsCA,
		IsSelfSigned:       cert.Subject.String() == cert.Issuer.String(),
	}
}

func publicKeyBits(cert *x509.Certificate) int {
	switch pub := cert.PublicKey.(type) {
	case *rsa.PublicKey:
		return pub.N.BitLen()
	case *ecdsa.PublicKey:
		return pub.Curve.Params().BitSize
	case ed25519.PublicKey:
		return 256
	default:
		return 0
	}
}

func tlsVersionString(v uint16) string {
	return tls.VersionName(v)
}

func splitHostPort(domain string) (host, port string) {
	host, port, err := net.SplitHostPort(domain)
	if err != nil {
		// No port specified, default to 443.
		return domain, "443"
	}
	return host, port
}
