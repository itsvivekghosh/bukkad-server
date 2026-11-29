package middleware

import (
	"fmt"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
)

// EdgeKillSwitchFilter provides per-route kill switch based on feature flags.
type EdgeKillSwitchFilter struct {
	flags             *EdgeFeatureFlags
	retryAfterSeconds int
}

// NewEdgeKillSwitchFilter creates a new EdgeKillSwitchFilter.
func NewEdgeKillSwitchFilter(flags *EdgeFeatureFlags, retryAfterSeconds int) *EdgeKillSwitchFilter {
	return &EdgeKillSwitchFilter{
		flags:             flags,
		retryAfterSeconds: retryAfterSeconds,
	}
}

// Middleware returns the Fiber handler for kill switch.
func (f *EdgeKillSwitchFilter) Middleware() fiber.Handler {
	return func(c *fiber.Ctx) error {
		// Get flag key from route metadata (set by router)
		flagKey := c.Locals("edge-flag")
		if flagKey == nil {
			return c.Next()
		}

		key, ok := flagKey.(string)
		if !ok {
			return c.Next()
		}

		// Extract subject ID from JWT if available
		var subjectID int64
		auth := c.Get("Authorization")
		if auth != "" && strings.HasPrefix(auth, "Bearer ") {
			// Subject ID extraction would go here
			_ = auth
		}

		if !f.flags.IsRouteEnabled(key, subjectID) {
			c.Status(503)
			c.Set(fiber.HeaderContentType, "application/json")
			c.Set("Retry-After", fmt.Sprintf("%d", f.retryAfterSeconds))
			path := c.Path()
			body := fmt.Sprintf(`{"status":503,"code":"SERVICE_DISABLED","message":"route disabled by feature flag %s","path":"%s","timestamp":"%s"}`,
				key, path, time.Now().UTC().Format(time.RFC3339))
			return c.SendString(body)
		}

		return c.Next()
	}
}
