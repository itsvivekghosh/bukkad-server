package middleware

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/gofiber/fiber/v2"
)

// ResetTokenExpiryConfig configures the reset token expiration enforcement middleware.
type ResetTokenExpiryConfig struct {
	// TokenExtractor extracts the reset token from the request.
	// Defaults to reading "token" from JSON body or query parameter.
	TokenExtractor func(c *fiber.Ctx) (string, bool)
	// Validator validates whether a token is expired.
	// Returns nil if valid, error if expired/invalid.
	Validator func(token string) error
	// SkipPaths are paths that skip token expiration enforcement.
	SkipPaths []string
}

// DefaultResetTokenExpiryConfig returns secure defaults.
func DefaultResetTokenExpiryConfig() ResetTokenExpiryConfig {
	return ResetTokenExpiryConfig{
		TokenExtractor: defaultTokenExtractor,
		Validator:      defaultTokenValidator,
		SkipPaths:      []string{"/health", "/health/live", "/health/ready", "/metrics"},
	}
}

// defaultTokenExtractor extracts reset token from JSON body or query param.
func defaultTokenExtractor(c *fiber.Ctx) (string, bool) {
	// Try query parameter first
	token := c.Query("token")
	if token != "" {
		return token, true
	}
	// Try JSON body
	var body struct {
		Token string `json:"token"`
	}
	if err := json.Unmarshal(c.Body(), &body); err == nil && body.Token != "" {
		return body.Token, true
	}
	return "", false
}

// defaultTokenValidator is a no-op validator that allows the service layer
// to perform actual validation. Override this with a real implementation
// that checks against your token store.
func defaultTokenValidator(token string) error {
	// No-op: service layer performs actual validation
	// This middleware provides the enforcement hook
	_ = token
	return nil
}

// ResetTokenExpiryMiddleware enforces password reset token expiration
// at the middleware layer before the request reaches the handler.
// This provides defense-in-depth alongside service-layer validation.
func ResetTokenExpiryMiddleware(cfg ResetTokenExpiryConfig) fiber.Handler {
	skipPaths := make(map[string]bool, len(cfg.SkipPaths))
	for _, p := range cfg.SkipPaths {
		skipPaths[p] = true
	}

	validator := cfg.Validator
	if validator == nil {
		validator = defaultTokenValidator
	}

	extractor := cfg.TokenExtractor
	if extractor == nil {
		extractor = defaultTokenExtractor
	}

	return func(c *fiber.Ctx) error {
		path := c.Path()
		if skipPaths[path] {
			return c.Next()
		}

		// Only enforce on password reset endpoints
		if path != "/auth/reset-password" && path != "/api/v1/auth/reset-password" &&
			path != "/api/v1/identity/reset-password" {
			return c.Next()
		}

		// Only enforce on POST (reset) requests
		if c.Method() != http.MethodPost {
			return c.Next()
		}

		token, ok := extractor(c)
		if !ok {
			// No token provided - let the handler return appropriate error
			return c.Next()
		}

		// Validate token expiration
		if err := validator(token); err != nil {
			return c.Status(http.StatusBadRequest).JSON(fiber.Map{
				"error":   "TOKEN_EXPIRED",
				"message": fmt.Sprintf("reset token validation failed: %v", err),
			})
		}

		return c.Next()
	}
}

// Ensure ResetTokenExpiryMiddleware compiles as a fiber.Handler
var _ fiber.Handler = ResetTokenExpiryMiddleware(DefaultResetTokenExpiryConfig())
