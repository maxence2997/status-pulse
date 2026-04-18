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

// CertDetail holds detailed TLS certificate information for display,
// similar to SSL Shopper's output.
type CertDetail struct {
	ServerHostname string          `json:"server_hostname"`
	IP             string          `json:"ip"`
	Port           string          `json:"port"`
	Protocol       string          `json:"protocol"`       // e.g. "TLS 1.3"
	CipherSuite    string          `json:"cipher_suite"`   // e.g. "TLS_AES_128_GCM_SHA256"
	Chain          []CertChainItem `json:"chain"`           // leaf → intermediate → root
	ChainValid     bool            `json:"chain_valid"`
	ChainError     string          `json:"chain_error,omitempty"`
	CheckedAt      time.Time       `json:"checked_at"`
}

// CertChainItem represents one certificate in the chain.
type CertChainItem struct {
	Subject            string    `json:"subject"`
	Issuer             string    `json:"issuer"`
	SerialNumber       string    `json:"serial_number"`
	SignatureAlgorithm string    `json:"signature_algorithm"`
	PublicKeyAlgorithm string    `json:"public_key_algorithm"`
	PublicKeyBits      int       `json:"public_key_bits"`
	NotBefore          time.Time `json:"not_before"`
	NotAfter           time.Time `json:"not_after"`
	DNSNames           []string  `json:"dns_names,omitempty"`
	IsCA               bool      `json:"is_ca"`
	IsSelfSigned       bool      `json:"is_self_signed"`
}

// CertChecker checks TLS certificate expiry for a domain.
type CertChecker interface {
	Check(ctx context.Context, domain string) CertCheckResult
	// CheckDetail performs a full TLS check and returns detailed chain info.
	CheckDetail(ctx context.Context, domain string) (*CertDetail, error)
}
