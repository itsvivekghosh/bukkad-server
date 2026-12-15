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
	if ca, cert, key := os.Getenv("MTLS_CA_FILE"), os.Getenv("MTLS_CERT_FILE"), os.Getenv("MTLS_KEY_FILE"); ca != "" && cert != "" && key != "" {
		if mtls, err := security.NewMTLSTransport(security.MTLSConfig{
			CAFile:     ca,
			CertFile:   cert,
			KeyFile:    key,
			ServerName: os.Getenv("MTLS_SERVER_NAME"),
		}); err == nil {
			// Preserve pool tuning on the mTLS transport.
			mtls.MaxIdleConns = sharedTransport.MaxIdleConns
			mtls.MaxIdleConnsPerHost = sharedTransport.MaxIdleConnsPerHost
			mtls.IdleConnTimeout = sharedTransport.IdleConnTimeout
			mtls.TLSHandshakeTimeout = sharedTransport.TLSHandshakeTimeout
			mtls.ExpectContinueTimeout = sharedTransport.ExpectContinueTimeout
			mtls.MaxConnsPerHost = sharedTransport.MaxConnsPerHost
			mtls.ResponseHeaderTimeout = sharedTransport.ResponseHeaderTimeout
			sharedTransport = mtls
		}
	}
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
