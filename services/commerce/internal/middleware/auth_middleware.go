package middleware

import (
	"strings"
	"time"

	"github.com/bhukkad/commerce/pkg/logger"
	"github.com/bhukkad/platform/auth"
	"github.com/gofiber/fiber/v2"
)

// AuthMiddleware wraps platform/auth middleware for commerce service.
type AuthMiddleware struct {
	optional   bool
	skipPaths  map[string]bool
	log        *logger.Logger
}

// AuthConfig holds authentication middleware configuration.
type AuthConfig struct {
	SkipPaths    []string
	OptionalAuth bool
}

// NewAuthMiddleware creates a new auth middleware using platform/auth.
func NewAuthMiddleware(cfg AuthConfig, log *logger.Logger) *AuthMiddleware {
	skipPaths := make(map[string]bool)
	for _, p := range cfg.SkipPaths {
		skipPaths[p] = true
	}
	return &AuthMiddleware{
		skipPaths: skipPaths,
		optional:  cfg.OptionalAuth,
		log:       log,
	}
}

// Handler returns the Fiber handler for JWT authentication using platform/auth.
func (m *AuthMiddleware) Handler() fiber.Handler {
	return func(c *fiber.Ctx) error {
		if m.skipPaths[c.Path()] {
			return c.Next()
		}
		if strings.HasPrefix(c.Path(), "/health") || strings.HasPrefix(c.Path(), "/metrics") {
			return c.Next()
		}

		authHeader := c.Get("Authorization")
		if authHeader == "" {
			if m.optional {
				return c.Next()
			}
			return c.Status(401).JSON(fiber.Map{"error": true, "message": "missing authorization header", "code": 401})
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
			if m.optional {
				return c.Next()
			}
			return c.Status(401).JSON(fiber.Map{"error": true, "message": "invalid authorization format", "code": 401})
		}

		token := parts[1]
		claims, err := auth.JWKSManagerInstance.ValidateToken(token)
		if err != nil {
			if m.optional {
				return c.Next()
			}
			return c.Status(401).JSON(fiber.Map{"error": true, "message": "invalid or expired token", "code": 401})
		}

		c.Locals("user_id", claims.UserID)
		c.Locals("email", claims.Email)
		c.Locals("tenant_id", claims.TenantID)
		c.Locals("roles", claims.Roles)
		c.Locals("permissions", claims.Permissions)
		c.Locals("claims", claims)

		return c.Next()
	}
}

// GetUserID retrieves user ID from context.
func GetUserID(c *fiber.Ctx) string {
	if v := c.Locals("user_id"); v != nil {
		if s, ok := v.(string); ok {
			return s
		}
	}
	return ""
}

// GetEmail retrieves email from context.
func GetEmail(c *fiber.Ctx) string {
	if v := c.Locals("email"); v != nil {
		if s, ok := v.(string); ok {
			return s
		}
	}
	return ""
}

// GetTenantID retrieves tenant ID from context.
func GetTenantID(c *fiber.Ctx) string {
	if v := c.Locals("tenant_id"); v != nil {
		if s, ok := v.(string); ok {
			return s
		}
	}
	return ""
}

// GetRoles retrieves roles from context.
func GetRoles(c *fiber.Ctx) []string {
	if v := c.Locals("roles"); v != nil {
		if s, ok := v.([]string); ok {
			return s
		}
	}
	return nil
}

// GetClaims retrieves JWT claims from context.
func GetClaims(c *fiber.Ctx) interface{} {
	return c.Locals("claims")
}

var _ = time.Second