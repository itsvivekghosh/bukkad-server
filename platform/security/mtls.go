package security

import (
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
)

// MTLSConfig configures client-certificate (mTLS) transport for
// service-to-service calls.
type MTLSConfig struct {
	CAFile     string
	CertFile   string
	KeyFile    string
	ServerName string
}

// NewMTLSTransport builds an *http.Transport presenting our client cert and
// verifying the server against CAFile (TLS >= 1.2); certificate
// verification is never disabled.
func NewMTLSTransport(cfg MTLSConfig) (*http.Transport, error) {
	caPEM, err := os.ReadFile(cfg.CAFile)
	if err != nil {
		return nil, fmt.Errorf("read CA: %w", err)
	}
	pool := x509.NewCertPool()
	if !pool.AppendCertsFromPEM(caPEM) {
		return nil, fmt.Errorf("parse CA PEM")
	}
	cert, err := tls.LoadX509KeyPair(cfg.CertFile, cfg.KeyFile)
	if err != nil {
		return nil, fmt.Errorf("load client cert: %w", err)
	}
	return &http.Transport{
		TLSClientConfig: &tls.Config{
			RootCAs:      pool,
			Certificates: []tls.Certificate{cert},
			ServerName:   cfg.ServerName,
			MinVersion:   tls.VersionTLS12,
		},
		MaxIdleConns:        100,
		MaxIdleConnsPerHost: 20,
		IdleConnTimeout:     90 * time.Second,
		ForceAttemptHTTP2:   true,
	}, nil
}

// ClientCertMiddleware authenticates callers by the X-Client-CN header set by
// a TLS-terminating proxy/mesh sidecar after verifying the client cert.
// Direct (non-terminated) deployments should use NewMTLSTransport and
// server-side TLS instead. Empty allowlist = header presence only.
func ClientCertMiddleware(allowedCNs ...string) fiber.Handler {
	allowed := make(map[string]bool, len(allowedCNs))
	for _, cn := range allowedCNs {
		allowed[strings.TrimSpace(cn)] = true
	}
	return func(c *fiber.Ctx) error {
		cn := strings.TrimSpace(c.Get("X-Client-CN"))
		if cn == "" {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "CLIENT_CERT_REQUIRED"})
		}
		if len(allowed) > 0 && !allowed[cn] {
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{"error": "CLIENT_CERT_NOT_ALLOWED"})
		}
		c.Locals("client_cn", cn)
		return c.Next()
	}
}
