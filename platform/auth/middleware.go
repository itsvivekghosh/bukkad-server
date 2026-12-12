package auth

import (
	"context"
	"fmt"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/bhukkad/platform/auth/jwt"
	"github.com/gofiber/fiber/v2"
)

// ensureJWKSManager lazily (re)initializes the JWKS manager from the
// JWKS_URL/JWT_ISSUER/JWT_AUDIENCE env vars. The identity service cannot
// fetch its own JWKS before it starts listening, so a manager that failed
// to initialize at startup must be retried on first authenticated request
// instead of failing every protected route with 500 forever.
var jwksInitMu sync.Mutex

func ensureJWKSManager() *jwt.JWKSManager {
	if JWKSManagerInstance != nil {
		return JWKSManagerInstance
	}
	// Identity service registers its local-keys manager in the jwt
	// package global; adopt it so in-process validation uses local keys.
	if mgr := jwt.GetJWKSManager(); mgr != nil {
		JWKSManagerInstance = mgr
		return mgr
	}
	jwksInitMu.Lock()
	defer jwksInitMu.Unlock()
	if JWKSManagerInstance != nil {
		return JWKSManagerInstance
	}

	jwksURL := os.Getenv("JWKS_URL")
	if jwksURL == "" {
		jwksURL = os.Getenv("JWT_JWKS_URL")
	}
	if jwksURL == "" {
		return nil
	}
	issuer := os.Getenv("JWT_ISSUER")
	if issuer == "" {
		issuer = "bhukkad-auth"
	}
	audience := os.Getenv("JWT_AUDIENCE")
	if audience == "" {
		audience = "bhukkad-api"
	}
	_ = InitJWKSManager(jwksURL, issuer, audience)
	return JWKSManagerInstance
}

// validateBearerToken validates a bearer token via the JWKS manager
// (lazily initialized) when available, falling back to the local
// TokenService (identity service's own signing keys).
func validateBearerToken(ctx context.Context, tokenString string) (*jwt.Claims, error) {
	if mgr := ensureJWKSManager(); mgr != nil {
		return mgr.ValidateToken(tokenString)
	}
	if ts := jwt.GetTokenService(); ts != nil {
		return ts.ValidateAccessToken(ctx, tokenString)
	}
	return nil, fmt.Errorf("token validation not configured")
}

// AuthMiddleware creates a Fiber middleware that validates JWT tokens using TokenService.
func AuthMiddleware() fiber.Handler {
	return func(c *fiber.Ctx) error {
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
		if ensureJWKSManager() == nil && jwt.GetTokenService() == nil {
			return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{
				"error":   "SERVICE_UNAVAILABLE",
				"message": "token service not initialized",
			})
		}

		claims, err := validateBearerToken(c.Context(), tokenString)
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
	roleSet := make(map[string]bool)
	for _, r := range roles {
		roleSet[r] = true
	}
	return func(c *fiber.Ctx) error {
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
		if ensureJWKSManager() == nil && jwt.GetTokenService() == nil {
			return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{
				"error":   "SERVICE_UNAVAILABLE",
				"message": "token service not initialized",
			})
		}

		claims, err := validateBearerToken(c.Context(), tokenString)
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

// OptionalAuthMiddleware creates a middleware that optionally validates JWT tokens.
// If a token is present and valid, it stores the claims in context.
// If no token is present or token is invalid, it continues without setting claims.
func OptionalAuthMiddleware() fiber.Handler {
	return func(c *fiber.Ctx) error {
		authHeader := c.Get("Authorization")
		if authHeader == "" {
			return c.Next()
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
			return c.Next()
		}

		tokenString := parts[1]
		if ensureJWKSManager() == nil && jwt.GetTokenService() == nil {
			return c.Next()
		}

		claims, err := validateBearerToken(c.Context(), tokenString)
		if err != nil {
			return c.Next()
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

// InitJWKSManager initializes the global JWKS manager instance.
// This is typically called at application startup.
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

// JWKSManagerInstance is a package-level JWKS manager instance for middleware.
// In production, this should be initialized once at startup.
var JWKSManagerInstance *jwt.JWKSManager
