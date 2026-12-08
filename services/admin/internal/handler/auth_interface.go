package handler

import "github.com/gofiber/fiber/v2"

// AuthServiceInterface defines the auth methods needed by admin handlers.
// The actual auth business logic uses platform/auth.AuthService.
// Middleware functions are package-level in platform/auth/middleware.
type AuthServiceInterface interface {
	AuthMiddleware() fiber.Handler
	RequireAnyRoleMiddleware(roles ...string) fiber.Handler
}

// stubAuthService is a no-op implementation for compilation.
type stubAuthService struct{}

func (s *stubAuthService) AuthMiddleware() fiber.Handler {
	return func(c *fiber.Ctx) error { return c.Next() }
}

func (s *stubAuthService) RequireAnyRoleMiddleware(roles ...string) fiber.Handler {
	return func(c *fiber.Ctx) error { return c.Next() }
}