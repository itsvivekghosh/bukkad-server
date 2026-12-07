package auth

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/bhukkad/platform/auth/jwt"
	"github.com/gofiber/fiber/v2"
)

// AuthMiddleware creates a Fiber middleware that validates JWT tokens using JWKS.
func AuthMiddleware() fiber.Handler {
	return func(c *fiber.Ctx) error {
		if JWKSManagerInstance == nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error":   "INTERNAL_ERROR",
				"message": "JWKS manager not initialized",
			})
		}

		authHeader := c.Get("Authorization")
		if authHeader == "" {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error":   "UNAUTHORIZED",
				"message": "authorization header required",
			})
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error":   "UNAUTHORIZED",
				"message": "invalid authorization header format",
			})
		}

		tokenString := parts[1]
		claims, err := JWKSManagerInstance.ValidateToken(tokenString)
		if err != nil {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error":   "UNAUTHORIZED",
				"message": "invalid token: " + err.Error(),
			})
		}

		// Store claims in context for downstream handlers
		c.Locals("user_id", claims.UserID)
		c.Locals("email", claims.Email)
		c.Locals("tenant_id", claims.TenantID)
		c.Locals("roles", claims.Roles)
		c.Locals("permissions", claims.Permissions)
		c.Locals("claims", claims)

		return c.Next()
	}
}

// RequireAnyRoleMiddleware creates a middleware that checks if the user has any of the required roles.
func RequireAnyRoleMiddleware(roles ...string) fiber.Handler {
	roleSet := make(map[string]struct{}, len(roles))
	for _, r := range roles {
		roleSet[r] = struct{}{}
	}

	return func(c *fiber.Ctx) error {
		if JWKSManagerInstance == nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error":   "INTERNAL_ERROR",
				"message": "JWKS manager not initialized",
			})
		}

		authHeader := c.Get("Authorization")
		if authHeader == "" {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error":   "UNAUTHORIZED",
				"message": "authorization header required",
			})
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error":   "UNAUTHORIZED",
				"message": "invalid authorization header format",
			})
		}

		tokenString := parts[1]
		claims, err := JWKSManagerInstance.ValidateToken(tokenString)
		if err != nil {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error":   "UNAUTHORIZED",
				"message": "invalid token: " + err.Error(),
			})
		}

		// Check if user has any of the required roles
		userRoles := claims.Roles
		hasRole := false
		for _, role := range userRoles {
			if _, ok := roleSet[role]; ok {
				hasRole = true
				break
			}
		}

		if !hasRole {
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
				"error":   "FORBIDDEN",
				"message": "insufficient permissions",
			})
		}

		return c.Next()
	}
}

// OptionalAuthMiddleware validates token if present but doesn't require it.
func OptionalAuthMiddleware() fiber.Handler {
	return func(c *fiber.Ctx) error {
		authHeader := c.Get("Authorization")
		if authHeader == "" {
			return c.Next()
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
			return c.Next() // Invalid format, treat as no auth
		}

		tokenString := parts[1]
		claims, err := JWKSManagerInstance.ValidateToken(tokenString)
		if err != nil {
			return c.Next() // Invalid token, treat as no auth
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

// JWKSManagerInstance is a package-level JWKS manager instance for middleware.
// In production, this should be initialized once at startup.
var JWKSManagerInstance *jwt.JWKSManager

func InitJWKSManager(jwksURL, issuer, audience string) error {
	mgr := jwt.NewJWKSManager(jwksURL, issuer, audience)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := mgr.Start(ctx); err != nil {
		return fmt.Errorf("failed to initialize JWKS manager: %w", err)
	}
	JWKSManagerInstance = mgr
	return nil
}

// GetJWKSManager returns the global JWKS manager instance.
func GetJWKSManager() *jwt.JWKSManager {
	return JWKSManagerInstance
}