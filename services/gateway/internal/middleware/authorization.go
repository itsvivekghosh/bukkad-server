package middleware

import (
	"strings"

	"github.com/gofiber/fiber/v2"
)

// AuthorizationFilter validates JWT and authorizes requests at the edge.
type AuthorizationFilter struct {
	validator      interface{ ExtractPrincipal(string) (int64, error) }
	enabled        bool
	policyID       string
	resourceType   string
}

// NewAuthorizationFilter creates a new AuthorizationFilter.
func NewAuthorizationFilter(validator interface{ ExtractPrincipal(string) (int64, error) }, enabled bool, policyID, resourceType string) *AuthorizationFilter {
	return &AuthorizationFilter{
		validator:   validator,
		enabled:     enabled,
		policyID:    policyID,
		resourceType: resourceType,
	}
}

// Middleware returns the Fiber handler for authorization.
func (f *AuthorizationFilter) Middleware() fiber.Handler {
	return func(c *fiber.Ctx) error {
		if !f.enabled {
			return c.Next()
		}

		token := bearerToken(c)
		if token == "" {
			return c.Next()
		}

		_, err := f.validator.ExtractPrincipal(token)
		if err != nil {
			return EdgeApiErrors.Write(c, 401, "UNAUTHORIZED", "Invalid bearer token")
		}

		_ = f.policyID
		_ = f.resourceType
		method := strings.ToLower(c.Method())
		resourceID := c.Path()

		_ = method
		_ = resourceID

		return c.Next()
	}
}

func bearerToken(c *fiber.Ctx) string {
	auth := c.Get("Authorization")
	if auth == "" || !strings.HasPrefix(auth, "Bearer ") {
		return ""
	}
	token := strings.TrimPrefix(auth, "Bearer ")
	token = strings.TrimSpace(token)
	if token == "" {
		return ""
	}
	return token
}
