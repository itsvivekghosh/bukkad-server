package handler

import (
	"github.com/bhukkad/platform/auth/jwt"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

// adminIDFromContext extracts the authenticated admin's UUID from JWT
// claims stored in request locals by the auth middleware.
func adminIDFromContext(c *fiber.Ctx) uuid.UUID {
	v := c.Locals("claims")
	if v == nil {
		return uuid.Nil
	}
	claims, ok := v.(*jwt.Claims)
	if !ok {
		return uuid.Nil
	}
	id, err := uuid.Parse(claims.UserID)
	if err != nil {
		return uuid.Nil
	}
	return id
}
