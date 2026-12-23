package http

import (
	"crypto/tls"
	"net/http"
	"os"
	"strconv"
	"sync"
	"time"

	"github.com/bhukkad/platform/security"
)

// sharedTransport is built once. When MTLS_CA_FILE/MTLS_CERT_FILE/MTLS_KEY_FILE
// are set it presents our client certificate (service-to-service mTLS);
// otherwise it is a tuned plain transport. http.Transport is safe for
// concurrent use, so all pooled clients share it.
var sharedTransport *http.Transport

func init() {
	sharedTransport = baseTransport()

	// mTLS is now mandatory by default for service-to-service communication.
	// Set MTLS_DISABLED=true to disable (for development/testing only).
	if os.Getenv("MTLS_DISABLED") == "true" {
		// mTLS disabled - use plain transport with TLS 1.2 minimum
		return
	}

	ca := os.Getenv("MTLS_CA_FILE")
	cert := os.Getenv("MTLS_CERT_FILE")
	key := os.Getenv("MTLS_KEY_FILE")

	if ca == "" || cert == "" || key == "" {
		// In production, mTLS is mandatory. Fail fast if not configured.
		if os.Getenv("APP_ENV") == "production" || os.Getenv("APP_ENV") == "staging" {
			panic("mTLS is required in production/staging. Set MTLS_CA_FILE, MTLS_CERT_FILE, MTLS_KEY_FILE or set MTLS_DISABLED=true for development")
		}
		// Development: fall back to plain transport with warning
		return
	}

	mtls, err := security.NewMTLSTransport(security.MTLSConfig{
		CAFile:     os.Getenv("MTLS_CA_FILE"),
		CertFile:   os.Getenv("MTLS_CERT_FILE"),
		KeyFile:    os.Getenv("MTLS_KEY_FILE"),
		ServerName: os.Getenv("MTLS_SERVER_NAME"),
	})
	if err != nil {
		if os.Getenv("APP_ENV") == "production" || os.Getenv("APP_ENV") == "staging" {
			panic("failed to create mTLS transport: " + err.Error())
		}
		// Development: fall back to plain transport with warning
		return
	}
	// Preserve pool tuning on the mTLS transport.
	mtls.MaxIdleConns = sharedTransport.MaxIdleConns
	mtls.MaxIdleConnsPerHost = sharedTransport.MaxIdleConnsPerHost
	mtls.IdleConnTimeout = sharedTransport.IdleConnTimeout
	mtls.TLSHandshakeTimeout = sharedTransport.TLSHandshakeTimeout
	mtls.ExpectContinueTimeout = sharedTransport.ExpectContinueTimeout
	mtls.MaxConnsPerHost = sharedTransport.MaxConnsPerHost
	mtls.ResponseHeaderTimeout = sharedTransport.ResponseHeaderTimeout
	mtls.MaxConnsPerHost = sharedTransport.MaxConnsPerHost
	sharedTransport = mtls
}

func baseTransport() *http.Transport {
	return &http.Transport{
		MaxIdleConns:          500,
		MaxIdleConnsPerHost:   100,
		IdleConnTimeout:       90 * time.Second,
		TLSHandshakeTimeout:   10 * time.Second,
		ExpectContinueTimeout: 1 * time.Second,
		MaxConnsPerHost:       200,
		ResponseHeaderTimeout: 30 * time.Second,
		ForceAttemptHTTP2:     true,
		TLSClientConfig:       &tls.Config{MinVersion: tls.VersionTLS12},
	}
}

var clientPool = sync.Pool{
	New: func() interface{} {
		return &http.Client{Transport: sharedTransport, Timeout: 30 * time.Second}
	},
}

func GetHTTPClient() *http.Client {
	return clientPool.Get().(*http.Client)
}

func PutHTTPClient(client *http.Client) {
	clientPool.Put(client)
}

func GetSharedTransport() *http.Transport {
	return sharedTransport
}

// GetSSETransport returns a transport optimized for Server-Sent Events streaming.
// It has no timeout (for long-lived connections) and tuned connection pooling.
func GetSSETransport() *http.Transport {
	return &http.Transport{
		MaxIdleConns:          envIntOr("SSE_MAX_IDLE_CONNS", 500),
		MaxIdleConnsPerHost:   envIntOr("SSE_MAX_IDLE_PER_HOST", 100),
		IdleConnTimeout:       90 * time.Second,
		TLSHandshakeTimeout:   10 * time.Second,
		ExpectContinueTimeout: 1 * time.Second,
		MaxConnsPerHost:       200,
		ResponseHeaderTimeout: 30 * time.Second,
		ForceAttemptHTTP2:     true,
		TLSClientConfig:       &tls.Config{MinVersion: tls.VersionTLS12},
	}
}

func envIntOr(key string, defaultVal int) int {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return defaultVal
}
