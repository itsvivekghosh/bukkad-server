package router

import (
	"bytes"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/gofiber/fiber/v2"

	"com.bhukkad/gateway/internal/config"
	"com.bhukkad/gateway/internal/handler"
)

// UpstreamProxy handles reverse proxying to downstream services.
type UpstreamProxy struct {
	client    *http.Client
	targetURL map[string]string
	mu        sync.RWMutex
}

// NewUpstreamProxy creates a new upstream proxy.
func NewUpstreamProxy(cfg *config.GatewayConfig) *UpstreamProxy {
	if cfg == nil {
		cfg = config.NewGatewayConfig()
	}
	return &UpstreamProxy{
		client: &http.Client{
			Timeout: 30 * time.Second,
		},
		targetURL: map[string]string{
			"identity":   "http://localhost:8080",
			"catalog":    "http://localhost:8081",
			"commerce":   "http://localhost:8082",
			"engagement": "http://localhost:8083",
			"admin":      "http://localhost:8084",
		},
	}
}

// ProxyHandler returns a Fiber handler that proxies requests to downstream services.
func (p *UpstreamProxy) ProxyHandler(serviceName string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		targetURL, ok := p.targetURL[serviceName]
		if !ok {
			return handler.NewEdgeApiErrors().Write(c, 502, "UPSTREAM_UNAVAILABLE", "unknown service")
		}

		// Build the target URL
		target, err := url.Parse(targetURL + c.OriginalURL())
		if err != nil {
			return handler.NewEdgeApiErrors().Write(c, 502, "UPSTREAM_UNAVAILABLE", "invalid target URL")
		}

		// Create the upstream request
		req, err := http.NewRequestWithContext(c.Context(), c.Method(), target.String(), bytes.NewReader(c.Body()))
		if err != nil {
			return handler.NewEdgeApiErrors().Write(c, 502, "UPSTREAM_UNAVAILABLE", "failed to create upstream request")
		}

		// Copy headers
		c.Request().Header.VisitAll(func(key, value []byte) {
			keyStr := string(key)
			// Skip hop-by-hop headers
			if isHopByHopHeader(keyStr) {
				return
			}
			req.Header.Add(keyStr, string(value))
		})

		// Set Host header
		req.Host = target.Host

		// Execute the request
		resp, err := p.client.Do(req)
		if err != nil {
			return handler.NewEdgeApiErrors().Write(c, 503, "UPSTREAM_UNAVAILABLE", "upstream service unavailable")
		}
		defer resp.Body.Close()

		// Read response body
		body, err := io.ReadAll(resp.Body)
		if err != nil {
			return handler.NewEdgeApiErrors().Write(c, 502, "UPSTREAM_UNAVAILABLE", "failed to read upstream response")
		}

		// Copy response headers
		c.Response().Header.SetContentType(resp.Header.Get("Content-Type"))
		for key, values := range resp.Header {
			if isHopByHopHeader(key) {
				continue
			}
			for _, v := range values {
				c.Response().Header.Add(key, v)
			}
		}

		// Set status code
		c.Status(resp.StatusCode)

		// Write response body
		return c.SendString(string(body))
	}
}

func isHopByHopHeader(header string) bool {
	switch strings.ToLower(header) {
	case "connection", "keep-alive", "proxy-authenticate", "proxy-authorization",
		"te", "trailers", "transfer-encoding", "upgrade":
		return true
	default:
		return false
	}
}

// CircuitBreaker provides circuit breaker functionality for upstream services.
type CircuitBreaker struct {
	name   string
	mu     sync.Mutex
	fails  int
	maxFails int
	open   bool
	openUntil time.Time
	resetTimeout time.Duration
}

// NewCircuitBreaker creates a new circuit breaker.
func NewCircuitBreaker(name string, maxFails int, resetTimeout time.Duration) *CircuitBreaker {
	return &CircuitBreaker{
		name:         name,
		maxFails:     maxFails,
		resetTimeout: resetTimeout,
	}
}

func (cb *CircuitBreaker) recordFailure() {
	cb.mu.Lock()
	defer cb.mu.Unlock()
	cb.fails++
	if cb.fails >= cb.maxFails {
		cb.open = true
		cb.openUntil = time.Now().Add(cb.resetTimeout)
	}
}

func (cb *CircuitBreaker) recordSuccess() {
	cb.mu.Lock()
	defer cb.mu.Unlock()
	cb.fails = 0
	cb.open = false
}

func (cb *CircuitBreaker) isOpen() bool {
	cb.mu.Lock()
	defer cb.mu.Unlock()
	if cb.open && time.Now().After(cb.openUntil) {
		cb.open = false
		cb.fails = 0
		return false
	}
	return cb.open
}

// CircuitBreakerRegistry manages circuit breakers for services.
type CircuitBreakerRegistry struct {
	mu          sync.RWMutex
	breakers    map[string]*CircuitBreaker
	maxFails    int
	resetTimeout time.Duration
}

// NewCircuitBreakerRegistry creates a new circuit breaker registry.
func NewCircuitBreakerRegistry(maxFails int, resetTimeout time.Duration) *CircuitBreakerRegistry {
	return &CircuitBreakerRegistry{
		breakers:      make(map[string]*CircuitBreaker),
		maxFails:      maxFails,
		resetTimeout:  resetTimeout,
	}
}

func (r *CircuitBreakerRegistry) GetOrCreate(serviceName string) *CircuitBreaker {
	r.mu.RLock()
	cb, ok := r.breakers[serviceName]
	r.mu.RUnlock()
	if ok {
		return cb
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if cb, ok := r.breakers[serviceName]; ok {
		return cb
	}
	cb = NewCircuitBreaker(serviceName, r.maxFails, r.resetTimeout)
	r.breakers[serviceName] = cb
	return cb
}
