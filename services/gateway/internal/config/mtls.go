package config

import (
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"os"
)

// MtlsConfig holds mTLS settings loaded from env.
type MtlsConfig struct {
	Enabled bool
	Cert    string
	Key     string
	CA      string
}

// LoadMtlsConfig loads mTLS config from env.
func LoadMtlsConfig() MtlsConfig {
	return MtlsConfig{
		Enabled: os.Getenv("GATEWAY_MTLS_ENABLED") == "true",
		Cert:    os.Getenv("GATEWAY_MTLS_CERT"),
		Key:     os.Getenv("GATEWAY_MTLS_KEY"),
		CA:      os.Getenv("GATEWAY_MTLS_CA"),
	}
}

// BuildTLSConfig builds a *tls.Config requiring client certs signed by the CA.
// Returns (nil, nil) when mTLS is disabled or files are not configured.
func (m MtlsConfig) BuildTLSConfig() (*tls.Config, error) {
	if !m.Enabled || m.Cert == "" || m.Key == "" {
		return nil, nil
	}
	cert, err := tls.LoadX509KeyPair(m.Cert, m.Key)
	if err != nil {
		return nil, fmt.Errorf("mtls: load key pair: %w", err)
	}
	pool := x509.NewCertPool()
	if m.CA != "" {
		caPEM, err := os.ReadFile(m.CA)
		if err != nil {
			return nil, fmt.Errorf("mtls: read CA: %w", err)
		}
		if !pool.AppendCertsFromPEM(caPEM) {
			return nil, fmt.Errorf("mtls: invalid CA PEM")
		}
	}
	return &tls.Config{
		Certificates: []tls.Certificate{cert},
		ClientCAs:    pool,
		ClientAuth:   tls.RequireAndVerifyClientCert,
		MinVersion:   tls.VersionTLS12,
	}, nil
}