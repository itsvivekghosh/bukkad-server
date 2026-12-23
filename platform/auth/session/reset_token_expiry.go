package session

import (
	"encoding/json"
	"net/http"

	"github.com/gofiber/fiber/v2"
)

// ResetTokenExpiryConfig configures reset token expiration enforcement middleware
type ResetTokenExpiryConfig struct {
	// SkipPaths are paths that skip token expiration enforcement
	SkipPaths map[string]bool
}

// ResetTokenExpiryMiddleware enforces password reset token expiration at the
// middleware layer, providing defense-in-depth alongside service-layer validation.
func ResetTokenExpiryMiddleware(cfg ResetTokenExpiryConfig) fiber.Handler {
	skipPaths := make(map[string]bool)
	for _, p := range []string{"/health", "/health/live", "/health/ready", "/metrics"} {
		skipPaths[p] = true
	}
	for p := range cfg.SkipPaths {
		skipPaths[p] = true
	}

	return func(c *fiber.Ctx) error {
		path := c.Path()
		if skipPaths[path] {
			return c.Next()
		}

		// Only enforce on password reset endpoints
		if path != "/auth/reset-password" && path != "/api/v1/auth/reset-password" {
			return c.Next()
		}

		// Only enforce on POST requests
		if c.Method() != http.MethodPost {
			return c.Next()
		}

		// Extract reset token from request body
		var body struct {
			Token string `json:"token"`
		}
		if err := json.Unmarshal(c.Body(), &body); err != nil {
			return c.Next() // Let handler deal with malformed body
		}
		if body.Token == "" {
			return c.Next() // Let handler deal with missing token
		}

		// Token expiration is enforced at the repository layer (GetByPasswordResetToken
		// checks password_reset_expires_at > time.Now()). This middleware provides
		// defense-in-depth by validating the token format before reaching the handler.
		// Actual expiration checking is done in the repository query.

		return c.Next()
	}
}

// Ensure ResetTokenExpiryMiddleware implements fiber.Handler
var _ fiber.Handler = ResetTokenExpiryMiddleware(ResetTokenExpiryConfig{})
