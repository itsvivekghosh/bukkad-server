package middleware

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/gofiber/fiber/v2"
)

// DegradedResponse is returned when a downstream service is unavailable
// and the circuit breaker fallback is triggered.
type DegradedResponse struct {
	Error       string    `json:"error"`
	Message     string    `json:"message"`
	RetryAfter  int       `json:"retry_after_seconds"`
	Timestamp   string    `json:"timestamp"`
	Service     string    `json:"service"`
}

// GracefulDegradation provides fallback responses when downstream services
// are unavailable (circuit breaker open).
type GracefulDegradation struct {
	serviceName string
}

// NewGracefulDegradation creates a degradation handler for a downstream service.
func NewGracefulDegradation(serviceName string) *GracefulDegradation {
	return &GracefulDegradation{serviceName: serviceName}
}

// FallbackHTTP returns an HTTP response indicating the downstream service is
// temporarily unavailable. Intended for use with CircuitBreakerHTTPClient.SetFallback.
func (gd *GracefulDegradation) FallbackHTTP(req *http.Request) (*http.Response, error) {
	body, _ := json.Marshal(DegradedResponse{
		Error:      "SERVICE_DEGRADED",
		Message:    gd.serviceName + " is temporarily unavailable, please try again later",
		RetryAfter: 30,
		Timestamp:  time.Now().UTC().Format(time.RFC3339),
		Service:    gd.serviceName,
	})

	return &http.Response{
		StatusCode: http.StatusServiceUnavailable,
		Status:     http.StatusText(http.StatusServiceUnavailable),
		Header: http.Header{
			"Content-Type":  {"application/json"},
			"Retry-After":   {"30"},
			"X-Degraded":    {"true"},
			"X-Service":     {gd.serviceName},
		},
		Body:          http.NoBody,
		ContentLength: int64(len(body)),
		Request:       req,
	}, nil
}

// FallbackFiber returns a Fiber response indicating the downstream service is
// temporarily unavailable. Intended for use directly in Fiber handlers.
func (gd *GracefulDegradation) FallbackFiber(c *fiber.Ctx) error {
	c.Set("Content-Type", "application/json")
	c.Set("Retry-After", "30")
	c.Set("X-Degraded", "true")
	c.Set("X-Service", gd.serviceName)
	return c.Status(http.StatusServiceUnavailable).JSON(DegradedResponse{
		Error:      "SERVICE_DEGRADED",
		Message:    gd.serviceName + " is temporarily unavailable, please try again later",
		RetryAfter: 30,
		Timestamp:  time.Now().UTC().Format(time.RFC3339),
		Service:    gd.serviceName,
	})
}

// CircuitBreakerFallbackMiddleware wraps a fiber.Handler and provides graceful
// degradation when a named circuit breaker is open. It checks the circuit
// breaker state before executing the handler.
type CircuitBreakerFallbackMiddleware struct {
	serviceName string
	degradation *GracefulDegradation
	// circuitStateChecker returns true if the circuit is open (degraded)
	circuitStateChecker func() bool
}

// NewCircuitBreakerFallbackMiddleware creates middleware that returns a
// degraded response when the circuit breaker for the given service is open.
func NewCircuitBreakerFallbackMiddleware(serviceName string, circuitStateChecker func() bool) *CircuitBreakerFallbackMiddleware {
	return &CircuitBreakerFallbackMiddleware{
		serviceName:         serviceName,
		degradation:         NewGracefulDegradation(serviceName),
		circuitStateChecker: circuitStateChecker,
	}
}

// Middleware returns the fiber.Handler.
func (cbm *CircuitBreakerFallbackMiddleware) Middleware() fiber.Handler {
	return func(c *fiber.Ctx) error {
		if cbm.circuitStateChecker != nil && cbm.circuitStateChecker() {
			return cbm.degradation.FallbackFiber(c)
		}
		return c.Next()
	}
}
