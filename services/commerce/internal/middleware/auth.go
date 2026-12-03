package middleware

import (
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
)

func Auth() fiber.Handler {
	return func(c *fiber.Ctx) error {
		authHeader := c.Get("Authorization")
		if authHeader == "" {
			return c.Next() // Allow anonymous access, handlers can check
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
			return c.Next()
		}

		tokenString := parts[1]
		// In production, validate JWT with proper secret
		// For now, we'll just parse and set claims
		token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
			return []byte("your-secret-key"), nil
		})

		if err == nil && token.Valid {
			if claims, ok := token.Claims.(jwt.MapClaims); ok {
				c.Locals("user_id", claims["user_id"])
				c.Locals("roles", claims["roles"])
				c.Locals("customer_id", claims["customer_id"])
			}
		}

		return c.Next()
	}
}

func RequireAuth() fiber.Handler {
	return func(c *fiber.Ctx) error {
		userID := c.Locals("user_id")
		if userID == nil {
			return c.Status(401).JSON(fiber.Map{
				"error":   true,
				"message": "Authentication required",
			})
		}
		return c.Next()
	}
}

func RequireRole(roles ...string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		userRoles := c.Locals("roles")
		if userRoles == nil {
			return c.Status(403).JSON(fiber.Map{
				"error":   true,
				"message": "Insufficient permissions",
			})
		}

		roleSlice, ok := userRoles.([]interface{})
		if !ok {
			return c.Status(403).JSON(fiber.Map{
				"error":   true,
				"message": "Invalid roles format",
			})
		}

		roleMap := make(map[string]bool)
		for _, r := range roleSlice {
			if str, ok := r.(string); ok {
				roleMap[str] = true
			}
		}

		for _, required := range roles {
			if roleMap[required] {
				return c.Next()
			}
		}

		return c.Status(403).JSON(fiber.Map{
			"error":   true,
			"message": "Insufficient permissions",
		})
	}
}