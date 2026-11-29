package middleware

import (
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"os"

	"github.com/gin-gonic/gin"
)

// MTLSConfig configures mutual TLS
type MTLSConfig struct {
	// CA certificate file for verifying client certificates
	CACertFile string
	// Server certificate file
	ServerCertFile string
	// Server key file
	ServerKeyFile string
	// Whether to require client certificates
	RequireClientCert bool
	// Verify client certificate callback
	VerifyClientCert func(*x509.Certificate) error
	// Header to pass client certificate info to upstream
	ClientCertHeader string
}

// LoadMTLSConfig loads the mTLS configuration
func LoadMTLSConfig(cfg MTLSConfig) (*tls.Config, error) {
	tlsConfig := &tls.Config{
		MinVersion: tls.VersionTLS12,
	}

	// Load server certificate
	if cfg.ServerCertFile != "" && cfg.ServerKeyFile != "" {
		cert, err := tls.LoadX509KeyPair(cfg.ServerCertFile, cfg.ServerKeyFile)
		if err != nil {
			return nil, fmt.Errorf("failed to load server certificate: %w", err)
		}
		tlsConfig.Certificates = []tls.Certificate{cert}
	}

	// Load CA certificate for client verification
	if cfg.CACertFile != "" {
		caCert, err := os.ReadFile(cfg.CACertFile)
		if err != nil {
			return nil, fmt.Errorf("failed to read CA certificate: %w", err)
		}

		caPool := x509.NewCertPool()
		if !caPool.AppendCertsFromPEM(caCert) {
			return nil, fmt.Errorf("failed to parse CA certificate")
		}

		if cfg.RequireClientCert {
			tlsConfig.ClientAuth = tls.RequireAndVerifyClientCert
		} else {
			tlsConfig.ClientAuth = tls.RequestClientCert
		}
		tlsConfig.ClientCAs = caPool
		tlsConfig.VerifyPeerCertificate = func(rawCerts [][]byte, verifiedChains [][]*x509.Certificate) error {
			if len(rawCerts) == 0 {
				if cfg.RequireClientCert {
					return fmt.Errorf("client certificate required")
				}
				return nil
			}

			cert, err := x509.ParseCertificate(rawCerts[0])
			if err != nil {
				return fmt.Errorf("failed to parse client certificate: %w", err)
			}

			if cfg.VerifyClientCert != nil {
				return cfg.VerifyClientCert(cert)
			}

			return nil
		}
	}

	return tlsConfig, nil
}

// MTLSMiddleware extracts client certificate info and passes to upstream
func MTLSMiddleware(cfg MTLSConfig) gin.HandlerFunc {
	if cfg.ClientCertHeader == "" {
		cfg.ClientCertHeader = "X-Client-Cert"
	}

	return func(c *gin.Context) {
		// Extract client certificate from TLS connection
		if c.Request.TLS != nil && len(c.Request.TLS.PeerCertificates) > 0 {
			cert := c.Request.TLS.PeerCertificates[0]

			// Pass certificate info to upstream
			c.Header(cfg.ClientCertHeader, cert.Subject.CommonName)
			c.Header(cfg.ClientCertHeader+"-Serial", cert.SerialNumber.String())
			c.Header(cfg.ClientCertHeader+"-Issuer", cert.Issuer.CommonName)
			c.Header(cfg.ClientCertHeader+"-NotBefore", cert.NotBefore.Format("2006-01-02T15:04:05Z"))
			c.Header(cfg.ClientCertHeader+"-NotAfter", cert.NotAfter.Format("2006-01-02T15:04:05Z"))

			// Store in context for downstream handlers
			c.Set("client_cert", cert)
			c.Set("client_cert_subject", cert.Subject.CommonName)
			c.Set("client_cert_serial", cert.SerialNumber.String())
		}

		c.Next()
	}
}