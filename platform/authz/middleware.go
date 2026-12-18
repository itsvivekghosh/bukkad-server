package authz

import (
	"github.com/gofiber/fiber/v2"
)

// RequirePermission returns middleware enforcing an ABAC policy decision for
// (resource, action). It fails open only when engine is nil (RBAC disabled);
// when an engine is configured, evaluation errors deny the request.
func RequirePermission(engine *PolicyEngine, resource, action string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		if engine == nil {
			return c.Next()
		}
		subject, _ := c.Locals("user_id").(string)
		tenant, _ := c.Locals("tenant_id").(string)
		if subject == "" {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "UNAUTHORIZED"})
		}
		decision, err := engine.Evaluate(c.Context(), &AuthzRequest{
			Subject:  subject,
			Tenant:   tenant,
			Resource: resource,
			Action:   action,
			Context: map[string]interface{}{
				"path":   c.Path(),
				"method": c.Method(),
				"ip":     c.IP(),
			},
		})
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "AUTHZ_ERROR"})
		}
		if decision == nil || !decision.Allowed {
			reason := "forbidden"
			if decision != nil && decision.Reason != "" {
				reason = decision.Reason
			}
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{"error": "FORBIDDEN", "message": reason})
		}
		return c.Next()
	}
}
