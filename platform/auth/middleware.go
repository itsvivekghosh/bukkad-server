package auth

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/bhukkad/platform/auth/jwt"
	"github.com/gofiber/fiber/v2"
	"github.com/redis/go-redis/v9"
)

// ensureJWKSManager lazily (re)initializes the JWKS manager from the
// JWKS_URL/JWT_ISSUER/JWT_AUDIENCE env vars. The identity service cannot
// fetch its own JWKS before it starts listening, so a manager that failed
// to initialize at startup must be retried on first authenticated request
// instead of failing every protected route with 500 forever.
var jwksInitMu sync.Mutex

// denylistInstance holds the token denylist instance
var denylistInstance *TokenDenylist
var denylistOnce sync.Once

// SetTokenDenylist installs the denylist used by the middlewares (services
// typically call this once at startup with their shared Redis client).
func SetTokenDenylist(d *TokenDenylist) { denylistInstance = d }

// GetTokenDenylist returns the installed denylist, or nil if not configured.
func GetTokenDenylist() *TokenDenylist { return denylistInstance }

func initDenylistFromEnv() {
	denylistOnce.Do(func() {
		if os.Getenv("JWT_BINDING_REQUIRED") == "true" {
			slog.Warn("JWT_BINDING_REQUIRED is enabled: tokens must carry a binding issued at login (identity service issues binding when X-Device-Fingerprint is present); tokens without a fingerprint header at login will lack a binding and be rejected")
		}
		if denylistInstance != nil {
			return
		}
		raw := os.Getenv("REDIS_URL")
		if raw == "" {
			raw = "redis://localhost:6379"
		}
		var client *redis.Client
		if strings.HasPrefix(raw, "redis://") || strings.HasPrefix(raw, "rediss://") {
			opts, err := redis.ParseURL(raw)
			if err != nil {
				return
			}
			client = redis.NewClient(opts)
		} else {
			client = redis.NewClient(&redis.Options{Addr: raw})
		}
		denylistInstance = NewTokenDenylist(client)
	})
}

// checkDenylistAndBinding returns (denied, bindingFailed, err).
// bindingFailed=true means the token's device binding did not match (or a
// binding was required but absent) — callers must answer 401, not 500.
// Denylist errors are infra errors (err) and fail open unless
// DENYLIST_FAIL_CLOSED=true (availability over revocation latency).
func checkDenylistAndBinding(c *fiber.Ctx, claims *jwt.Claims) (bool, bool, error) {
	initDenylistFromEnv()
	if denylistInstance != nil && claims.ID != "" {
		denied, err := denylistInstance.IsDenied(c.Context(), claims.ID)
		if err != nil {
			if os.Getenv("DENYLIST_FAIL_CLOSED") == "true" {
				return false, false, err
			}
		} else if denied {
			return true, false, nil
		}
	}
	// Token binding is on by default (opt out with JWT_BINDING_ENABLED=false);
	// JWT_BINDING_REQUIRED=true additionally rejects tokens issued without a binding.
	if os.Getenv("JWT_BINDING_ENABLED") != "false" && claims.Metadata != nil {
		if stored := claims.Metadata["binding"]; stored != "" {
			fp := c.Get("X-Device-Fingerprint")
			binding := CreateBinding(fp, c.IP(), c.Get("User-Agent"))
			fpOnly := CreateBinding(fp, "", "")
			if !ValidateBindingAny(stored, binding, fpOnly) {
				slog.Warn("token binding mismatch", slog.String("user_id", claims.UserID), slog.String("ip", c.IP()))
				return false, true, nil
			}
		} else if os.Getenv("JWT_BINDING_REQUIRED") == "true" {
			return false, true, nil
		}
	}
	return false, false, nil
}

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
	initDenylistFromEnv()

	return func(c *fiber.Ctx) error {
		// Webhooks are authenticated by provider signature, not bearer JWT.
		if strings.Contains(c.Path(), "/webhook") {
			return c.Next()
		}
		authHeader := c.Get("Authorization")
		if authHeader == "" {
			// No token provided — reject with 401; protected endpoints require auth.
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error":   "UNAUTHORIZED",
				"message": "missing authorization header",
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

		// Check token denylist + binding
		if denied, bindingFailed, derr := checkDenylistAndBinding(c, claims); derr != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error":   "INTERNAL_ERROR",
				"message": "failed to check token denylist",
			})
		} else if bindingFailed {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error":   "TOKEN_BINDING_MISMATCH",
				"message": "token device binding mismatch",
			})
		} else if denied {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error":   "TOKEN_REVOKED",
				"message": "token has been revoked",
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
		if denied, bindingFailed, derr := checkDenylistAndBinding(c, claims); derr != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "INTERNAL_ERROR", "message": "failed to check token denylist"})
		} else if bindingFailed {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "TOKEN_BINDING_MISMATCH", "message": "token device binding mismatch"})
		} else if denied {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "TOKEN_REVOKED", "message": "token has been revoked"})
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
		if denied, bindingFailed, _ := checkDenylistAndBinding(c, claims); denied || bindingFailed {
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

// RevokeTokenFromContext denylists the access token carried in
// c.Locals("claims") (set by AuthMiddleware), e.g. on logout. No-op when
// no denylist is installed or the claims carry no ID/expiry.
func RevokeTokenFromContext(c *fiber.Ctx) error {
	initDenylistFromEnv()
	if denylistInstance == nil {
		return nil
	}
	cl, ok := c.Locals("claims").(*jwt.Claims)
	if !ok || cl == nil || cl.ID == "" || cl.ExpiresAt == nil {
		return nil
	}
	return denylistInstance.Add(c.Context(), cl.ID, cl.ExpiresAt.Time)
}

// GetJWKSManager returns the global JWKS manager instance.
func GetJWKSManager() *jwt.JWKSManager {
	return JWKSManagerInstance
}

// JWKSManagerInstance is a package-level JWKS manager instance for middleware.
// In production, this should be initialized once at startup.
var JWKSManagerInstance *jwt.JWKSManager
