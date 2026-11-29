package security

import (
	"net/http"
	"strings"

	"github.com/gofiber/fiber/v2"

	apperror "com.bhukkad/platform-lib/error"
)

// JWTMiddleware is an HTTP middleware that validates JWTs from the Authorization header.
type JWTMiddleware struct {
	validator *Validator
}

// NewJWTMiddleware creates a JWT middleware with the given validator.
func NewJWTMiddleware(validator *Validator) *JWTMiddleware {
	return &JWTMiddleware{validator: validator}
}

// FiberHandler returns a fiber.Handler that wraps the next handler with JWT validation.
func (m *JWTMiddleware) FiberHandler(c *fiber.Ctx) error {
	token := extractTokenFromFiber(c)
	if token == "" {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"code":    "UNAUTHORIZED",
			"message": "missing authorization header",
		})
	}

	principal, err := m.validator.ExtractPrincipal(token)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"code":    "UNAUTHORIZED",
			"message": "invalid token",
		})
	}

	c.Locals("principal", principal)
	return c.Next()
}

// extractTokenFromFiber extracts the Bearer token from the Authorization header.
func extractTokenFromFiber(c *fiber.Ctx) string {
	auth := c.Get("Authorization")
	if auth == "" {
		return ""
	}
	parts := strings.SplitN(auth, " ", 2)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
		return ""
	}
	return parts[1]
}

// PrincipalFromFiber retrieves the TokenPrincipal from a Fiber context.
func PrincipalFromFiber(c *fiber.Ctx) (*TokenPrincipal, bool) {
	p, ok := c.Locals("principal").(*TokenPrincipal)
	return p, ok
}

// RequireSelfOrAdmin checks that the principal matches the given user ID or is an admin.
func RequireSelfOrAdmin(principal *TokenPrincipal, userID int64) error {
	if principal == nil {
		return apperror.NewUnauthorizedException("missing principal")
	}
	if principal.UserID == userID || principal.Scope == "ADMIN" {
		return nil
	}
	return apperror.NewUnauthorizedException("insufficient permissions")
}

// Handler returns an http.Handler for backward compatibility with net/http.
func (m *JWTMiddleware) Handler(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token := extractToken(r)
		if token == "" {
			http.Error(w, `{"code":"UNAUTHORIZED","message":"missing authorization header"}`, http.StatusUnauthorized)
			return
		}

		_, err := m.validator.ExtractPrincipal(token)
		if err != nil {
			http.Error(w, `{"code":"UNAUTHORIZED","message":"invalid token"}`, http.StatusUnauthorized)
			return
		}

		next.ServeHTTP(w, r)
	})
}

// extractToken extracts the Bearer token from the Authorization header.
func extractToken(r *http.Request) string {
	auth := r.Header.Get("Authorization")
	if auth == "" {
		return ""
	}
	parts := strings.SplitN(auth, " ", 2)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
		return ""
	}
	return parts[1]
}
