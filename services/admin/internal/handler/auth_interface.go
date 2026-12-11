package handler

import (
	"github.com/bhukkad/platform/auth"
	"github.com/gofiber/fiber/v2"
)

// AuthServiceInterface defines the auth methods needed by admin handlers.
type AuthServiceInterface interface {
	AuthMiddleware() fiber.Handler
	RequireAnyRoleMiddleware(roles ...string) fiber.Handler
}

// realAuthService wraps platform/auth JWT middleware for admin service
type realAuthService struct{}

func (s *realAuthService) AuthMiddleware() fiber.Handler {
	return auth.AuthMiddleware()
}

func (s *realAuthService) RequireAnyRoleMiddleware(roles ...string) fiber.Handler {
	return auth.RequireAnyRoleMiddleware(roles...)
}