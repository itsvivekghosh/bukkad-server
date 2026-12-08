package middleware

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v2"

	"github.com/bhukkad/platform/security"
)

// PrincipalExtractor extracts a user ID from a raw token.
type PrincipalExtractor interface {
	ExtractPrincipal(token string) (int64, error)
}

// AuthorizationFilter validates the Bearer token and forwards the request.
// When disabled (no public key configured), it is a pass-through.
type AuthorizationFilter struct {
	validator    PrincipalExtractor
	enabled      bool
	policyID     string
	resourceType string
}

// NewAuthorizationFilter creates a new AuthorizationFilter.
func NewAuthorizationFilter(validator PrincipalExtractor, enabled bool, policyID, resourceType string) *AuthorizationFilter {
	return &AuthorizationFilter{validator: validator, enabled: enabled, policyID: policyID, resourceType: resourceType}
}

// Middleware returns the Fiber middleware handler.
func (f *AuthorizationFilter) Middleware() fiber.Handler {
	return func(c *fiber.Ctx) error {
		if !f.enabled || f.validator == nil {
			return c.Next()
		}
		auth := c.Get("Authorization")
		if auth == "" {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"code": "UNAUTHORIZED", "message": "missing authorization header"})
		}
		token := strings.TrimPrefix(auth, "Bearer ")
		principal, err := f.validator.ExtractPrincipal(token)
		if err != nil {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"code": "UNAUTHORIZED", "message": "invalid token"})
		}
		c.Locals("principalID", principal)
		c.Locals("policyID", f.policyID)
		c.Locals("resourceType", f.resourceType)
		return c.Next()
	}
}

// JWTValidator adapts platform security.Validator to PrincipalExtractor.
type JWTValidator struct {
	inner *security.Validator
}

func (j *JWTValidator) ExtractPrincipal(token string) (int64, error) {
	claims, err := j.inner.ValidateAndExtract(token)
	if err != nil {
		return 0, err
	}
	sub, ok := claims["sub"]
	if !ok {
		return 0, fmt.Errorf("missing sub claim")
	}
	switch v := sub.(type) {
	case float64:
		return int64(v), nil
	case string:
		return strconv.ParseInt(v, 10, 64)
	default:
		return 0, fmt.Errorf("invalid sub claim")
	}
}

// NewJWTValidatorFromEnv builds a JWT validator from env vars.
// Returns (nil, false) when no public key is configured (auth disabled).
func NewJWTValidatorFromEnv() (PrincipalExtractor, bool) {
	key := os.Getenv("JWT_PUBLIC_KEY")
	if key == "" {
		if path := os.Getenv("JWT_PUBLIC_KEY_PATH"); path != "" {
			if data, err := os.ReadFile(path); err == nil {
				key = string(data)
			}
		}
	}
	
	issuer := os.Getenv("JWT_ISSUER")
	audience := os.Getenv("JWT_AUDIENCE")
	
	v, err := security.NewValidator(key, issuer, audience)
	if err != nil {
		return nil, false
	}
	return &JWTValidator{inner: v}, true
}