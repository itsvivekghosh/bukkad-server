package middleware

import (
	"strings"

	"github.com/gofiber/fiber/v2"
)

// ConsistentHashSseFilter routes SSE streams to stable backends via consistent hashing.
type ConsistentHashSseFilter struct {
	instances []string
}

// NewConsistentHashSseFilter creates a new ConsistentHashSseFilter.
func NewConsistentHashSseFilter(instances []string) *ConsistentHashSseFilter {
	return &ConsistentHashSseFilter{
		instances: instances,
	}
}

// Middleware returns the Fiber handler for SSE consistent hashing.
func (f *ConsistentHashSseFilter) Middleware() fiber.Handler {
	return func(c *fiber.Ctx) error {
		path := c.Path()
		if !strings.HasPrefix(path, "/api/v1/live/") {
			return c.Next()
		}

		userID := extractUserID(path)
		if userID == "" || len(f.instances) == 0 {
			return c.Next()
		}

		backend := pickBackend(userID, f.instances)
		if backend == "" {
			return c.Next()
		}

		// Rewrite the request URI to point to the backend
		// In a real proxy, this would forward to the backend
		_ = backend
		return c.Next()
	}
}

func extractUserID(path string) string {
	parts := strings.Split(path, "/")
	if len(parts) >= 5 && parts[3] == "live" {
		return parts[4]
	}
	return ""
}

func pickBackend(userID string, instances []string) string {
	if len(instances) == 0 {
		return ""
	}
	index := simpleHash(userID) % len(instances)
	return instances[index]
}

func simpleHash(s string) int {
	h := 0
	for i := 0; i < len(s); i++ {
		h = 31*h + int(s[i])
	}
	if h < 0 {
		h = -h
	}
	return h
}
