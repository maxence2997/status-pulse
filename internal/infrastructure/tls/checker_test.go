package tls

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"math/big"
	"net"
	"testing"
	"time"
)

func TestChecker_Check_Success(t *testing.T) {
	// Start a TLS server with a self-signed cert.
	cert, pool := generateSelfSignedCert(t, time.Now().Add(90*24*time.Hour))

	listener, err := tls.Listen("tcp", "127.0.0.1:0", &tls.Config{
		Certificates: []tls.Certificate{cert},
	})
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	defer listener.Close()

	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			// Complete the TLS handshake before closing.
			tlsConn := conn.(*tls.Conn)
			tlsConn.Handshake()
			tlsConn.Close()
		}
	}()

	checker := NewChecker(5*time.Second, WithTLSConfig(&tls.Config{
		RootCAs: pool,
	}))
	result := checker.Check(context.Background(), listener.Addr().String())

	if result.Error != nil {
		t.Fatalf("unexpected error: %v", result.Error)
	}
	if result.ExpiresAt == nil {
		t.Fatal("ExpiresAt is nil")
	}
	if time.Until(*result.ExpiresAt) < 89*24*time.Hour {
		t.Errorf("ExpiresAt too soon: %v", result.ExpiresAt)
	}
}

func TestChecker_Check_ConnectionRefused(t *testing.T) {
	checker := NewChecker(2 * time.Second)
	result := checker.Check(context.Background(), "127.0.0.1:19999")

	if result.Error == nil {
		t.Fatal("expected error for connection refused")
	}
}

func generateSelfSignedCert(t *testing.T, notAfter time.Time) (tls.Certificate, *x509.CertPool) {
	t.Helper()

	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatalf("generate key: %v", err)
	}

	template := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      pkix.Name{CommonName: "test"},
		NotBefore:    time.Now(),
		NotAfter:     notAfter,
		IPAddresses:  []net.IP{net.ParseIP("127.0.0.1")},
		KeyUsage:     x509.KeyUsageDigitalSignature,
	}

	certDER, err := x509.CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)
	if err != nil {
		t.Fatalf("create cert: %v", err)
	}

	parsedCert, err := x509.ParseCertificate(certDER)
	if err != nil {
		t.Fatalf("parse cert: %v", err)
	}

	pool := x509.NewCertPool()
	pool.AddCert(parsedCert)

	return tls.Certificate{
		Certificate: [][]byte{certDER},
		PrivateKey:  key,
	}, pool
}
