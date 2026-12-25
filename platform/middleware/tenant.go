package middleware

import (
	"context"
	"os"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

// tenantContextKey is used to store tenant ID in request context
type tenantContextKey string

const TenantContextKey tenantContextKey = "app.current_tenant"

// TenantMiddleware extracts the tenant ID from JWT claims (set by auth middleware
// in c.Locals("tenant_id")) and makes it available in the request context for
// repository queries. It also validates that a tenant ID is present for
// protected routes, returning 400 if missing.
//
// In production, this should be enforced strictly. In development, a missing
// tenant ID is logged as a warning but allowed for local development.
func TenantMiddleware() fiber.Handler {
	return func(c *fiber.Ctx) error {
		// Get tenant ID from locals (set by auth middleware from JWT claims)
		tenantIDVal := c.Locals("tenant_id")
		var tenantID uuid.UUID

		if tenantIDVal != nil {
			switch v := tenantIDVal.(type) {
			case string:
				if parsed, err := uuid.Parse(v); err == nil {
					tenantID = parsed
				}
			case uuid.UUID:
				tenantID = v
			}
		}

		// Store in request context for repository access
		if tenantID != uuid.Nil {
			c.SetUserContext(context.WithValue(c.UserContext(), TenantContextKey, tenantID))
		}

		// In production, require tenant ID on all requests
		if tenantID == uuid.Nil {
			if isProduction() {
				return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
					"error":   "tenant_required",
					"message": "tenant context is required",
				})
			}
			// Development: allow without tenant but log warning
			c.Locals("tenant_missing", true)
		}

		return c.Next()
	}
}

// GetTenantID retrieves the tenant ID from the request context
func GetTenantID(ctx context.Context) uuid.UUID {
	if ctx == nil {
		return uuid.Nil
	}
	if val := ctx.Value(TenantContextKey); val != nil {
		if tid, ok := val.(uuid.UUID); ok {
			return tid
		}
	}
	return uuid.Nil
}

// WithTenantID stores a tenant ID in the context
func WithTenantID(ctx context.Context, tenantID uuid.UUID) context.Context {
	return context.WithValue(ctx, TenantContextKey, tenantID)
}

// IsProduction returns true if the ENV environment variable is set to "production"
func isProduction() bool {
	return os.Getenv("ENV") == "production"
}
