package handler

import (
	"crypto/subtle"
	"os"

	piauth "github.com/bhukkad/platform/auth"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

// internalServiceToken returns the configured mesh service token, if any.
// Admin-service -> identity mesh calls present it as X-Service-Token
// (see admin IdentityMeshClient, configured via IDENTITY_SERVICE_TOKEN).
func internalServiceToken() string {
	if t := os.Getenv("IDENTITY_SERVICE_TOKEN"); t != "" {
		return t
	}
	return os.Getenv("INTERNAL_SERVICE_TOKEN")
}

func hasValidServiceToken(c *fiber.Ctx) bool {
	want := internalServiceToken()
	got := c.Get("X-Service-Token")
	return want != "" && got != "" && subtle.ConstantTimeCompare([]byte(got), []byte(want)) == 1
}

// requireAdminOrServiceToken allows a request when it carries either a
// valid admin JWT or a valid mesh service token. Used for internal/admin
// surfaces that must never be reachable anonymously or by customer tokens.
func requireAdminOrServiceToken() fiber.Handler {
	adminJWT := piauth.RequireAnyRoleMiddleware("admin", "super_admin")
	return func(c *fiber.Ctx) error {
		if hasValidServiceToken(c) {
			return c.Next()
		}
		return adminJWT(c)
	}
}

func callerIsAdmin(c *fiber.Ctx) bool {
	roles, _ := c.Locals("roles").([]string)
	for _, r := range roles {
		if r == "admin" || r == "super_admin" {
			return true
		}
	}
	return false
}

// isSelfOrAdmin reports whether the authenticated caller (locals set by
// AuthMiddleware) is the target user or an admin. Used for in-handler
// checks: Fiber group middleware leaks across groups sharing a prefix,
// so group-level guards broke sibling self-service routes.
func isSelfOrAdmin(c *fiber.Ctx, target uuid.UUID) bool {
	if callerIsAdmin(c) {
		return true
	}
	uidStr, _ := c.Locals("user_id").(string)
	uid, err := uuid.Parse(uidStr)
	return err == nil && uid == target
}

// forbidUnlessSelfOrAdmin writes a 403 response and returns true when the
// caller is neither the target user nor an admin. It must return a bool,
// NOT the error from c.JSON(): that error is nil when the write succeeds,
// which previously let handlers fall through and perform the forbidden
// operation anyway (403 status with the success body/effect).
func forbidUnlessSelfOrAdmin(c *fiber.Ctx, target uuid.UUID) bool {
	if isSelfOrAdmin(c, target) {
		return false
	}
	_ = c.Status(fiber.StatusForbidden).JSON(fiber.Map{"error": "FORBIDDEN", "message": "insufficient permissions"})
	return true
}

// authorizedConsentUserID resolves the effective user_id for consent
// endpoints after AuthMiddleware: the ?user_id query wins only when it
// matches the caller (or the caller is an admin); otherwise the caller's
// own id is used. Returns ok=false when the caller may not act for the
// requested user.
func authorizedConsentUserID(c *fiber.Ctx) (string, bool) {
	uid, _ := c.Locals("user_id").(string)
	q := c.Query("user_id")
	if q == "" {
		return uid, uid != ""
	}
	if q == uid || callerIsAdmin(c) {
		return q, true
	}
	return "", false
}
