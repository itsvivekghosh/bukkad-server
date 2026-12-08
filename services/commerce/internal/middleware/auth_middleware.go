package middleware

import (
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"

	"github.com/bhukkad/commerce/pkg/logger"
)

// AuthMiddleware validates JWT tokens and extracts user context.
type AuthMiddleware struct {
	secret     string
	issuer     string
	audience   string
	skipPaths  map[string]bool
	optional   bool
	log        *logger.Logger
}

// AuthConfig holds authentication middleware configuration.
type AuthConfig struct {
	Secret       string
	Issuer       string
	Audience     string
	SkipPaths    []string
	OptionalAuth bool
}

// NewAuthMiddleware creates a new auth middleware.
func NewAuthMiddleware(cfg AuthConfig, log *logger.Logger) *AuthMiddleware {
	skipPaths := make(map[string]bool)
	for _, p := range cfg.SkipPaths {
		skipPaths[p] = true
	}
	return &AuthMiddleware{
		secret:    cfg.Secret,
		issuer:    cfg.Issuer,
		audience:  cfg.Audience,
		skipPaths: skipPaths,
		optional:  cfg.OptionalAuth,
		log:       log,
	}
}

// Handler returns the Fiber handler for JWT authentication.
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
		claims := &jwt.RegisteredClaims{}
		tokenObj, err := jwt.ParseWithClaims(token, claims, func(token *jwt.Token) (interface{}, error) {
			return []byte(m.secret), nil
		})

		if err != nil || !tokenObj.Valid {
			if m.optional {
				return c.Next()
			}
			return c.Status(401).JSON(fiber.Map{"error": true, "message": "invalid or expired token", "code": 401})
		}

		c.Locals("user_id", claims.Subject)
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

// GetClaims retrieves JWT claims from context.
func GetClaims(c *fiber.Ctx) *jwt.RegisteredClaims {
	if v := c.Locals("claims"); v != nil {
		if claims, ok := v.(*jwt.RegisteredClaims); ok {
			return claims
		}
	}
	return nil
}

var _ = time.Second
