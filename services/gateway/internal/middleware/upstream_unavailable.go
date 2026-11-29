package middleware

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v2"
)

// UpstreamUnavailableFilter maps upstream connection errors to appropriate HTTP status codes.
type UpstreamUnavailableFilter struct{}

// NewUpstreamUnavailableFilter creates a new UpstreamUnavailableFilter.
func NewUpstreamUnavailableFilter() *UpstreamUnavailableFilter {
	return &UpstreamUnavailableFilter{}
}

// Middleware returns the Fiber handler for upstream unavailable errors.
func (f *UpstreamUnavailableFilter) Middleware() fiber.Handler {
	return func(c *fiber.Ctx) error {
		err := c.Next()

		// Check if the error is an upstream connection error
		if err != nil {
			// Map common upstream errors to appropriate status codes
			errStr := err.Error()
			status := http.StatusBadGateway // 502

			switch {
			case strings.Contains(errStr, "connection refused"),
				strings.Contains(errStr, "no route to host"),
				strings.Contains(errStr, "i/o timeout"),
				strings.Contains(errStr, "context deadline exceeded"):
				status = http.StatusServiceUnavailable // 503
			case strings.Contains(errStr, "connection reset"),
				strings.Contains(errStr, "broken pipe"),
				strings.Contains(errStr, "EOF"):
				status = http.StatusBadGateway // 502
			}

			return EdgeApiErrors.Write(c, status, "UPSTREAM_UNAVAILABLE",
				"upstream service is temporarily unavailable")
		}

		return nil
	}
}

// CORSFilter provides deduplicated CORS handling.
type CORSFilter struct {
	AllowedOrigins   []string
	AllowedMethods   []string
	AllowedHeaders   []string
	ExposedHeaders   []string
	AllowCredentials bool
	MaxAge           int
}

// NewCORSFilter creates a new CORSFilter with defaults.
func NewCORSFilter() *CORSFilter {
	return &CORSFilter{
		AllowedMethods:   []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Authorization", "Content-Type", "Accept", "Origin", "X-Requested-With", "Idempotency-Key", "X-Request-Id"},
		ExposedHeaders:   []string{"Trace-Id", "ETag", "Retry-After"},
		AllowCredentials: true,
		MaxAge:           3600,
	}
}

// Middleware returns the Fiber handler for CORS.
func (f *CORSFilter) Middleware() fiber.Handler {
	return func(c *fiber.Ctx) error {
		origin := c.Get("Origin")

		// Check if origin is allowed
		allowed := false
		if len(f.AllowedOrigins) == 0 {
			allowed = true
		} else {
			for _, ao := range f.AllowedOrigins {
				if ao == origin || ao == "*" {
					allowed = true
					break
				}
			}
		}

		if allowed {
			c.Set("Access-Control-Allow-Origin", origin)
			c.Set("Access-Control-Allow-Credentials", "true")
			c.Set("Access-Control-Allow-Methods", strings.Join(f.AllowedMethods, ", "))
			c.Set("Access-Control-Allow-Headers", strings.Join(f.AllowedHeaders, ", "))
			c.Set("Access-Control-Expose-Headers", strings.Join(f.ExposedHeaders, ", "))
			c.Set("Access-Control-Max-Age", strconv.Itoa(f.MaxAge))
		}

		// Handle preflight
		if c.Method() == fiber.MethodOptions {
			return c.SendStatus(fiber.StatusNoContent)
		}

		return c.Next()
	}
}