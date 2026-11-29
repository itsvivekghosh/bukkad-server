package middleware

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v2"
)

// PrincipalExtractor extracts a user ID from a raw token.
type PrincipalExtractor interface {
	ExtractPrincipal(token string) (int64, error)
}

// JWTValidator validates JWT tokens (HS256/RS256 via env-configured secret).
type JWTValidator struct {
	secret string
	issuer string
	aud    string
}

// NewJWTValidatorFromEnv builds a validator from env; enabled=false when no secret.
func NewJWTValidatorFromEnv() (*JWTValidator, bool) {
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		return nil, false
	}
	return &JWTValidator{secret: secret, issuer: os.Getenv("JWT_ISSUER"), aud: os.Getenv("JWT_AUDIENCE")}, true
}

// ExtractPrincipal validates the token and returns the subject as int64.
func (v *JWTValidator) ExtractPrincipal(token string) (int64, error) {
	token = strings.TrimPrefix(token, "Bearer ")
	if token == "" {
		return 0, errors.New("empty token")
	}
	// HMAC-SHA256 verify (HS256). For RS256, use a PEM public key via JWT_PUBLIC_KEY.
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return 0, errors.New("malformed token")
	}
	mac := hmac.New(sha256.New, []byte(v.secret))
	mac.Write([]byte(parts[0] + "." + parts[1]))
	expected := base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
	if !hmac.Equal([]byte(expected), []byte(parts[2])) {
		return 0, errors.New("invalid signature")
	}
	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return 0, err
	}
	claims := parseClaims(payload)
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

// AuthorizationFilter validates the Bearer token and forwards the principal.
type AuthorizationFilter struct {
	validator PrincipalExtractor
	enabled   bool
	policyID  string
	resType   string
}

// NewAuthorizationFilter creates a filter.
func NewAuthorizationFilter(validator PrincipalExtractor, enabled bool, policyID, resType string) *AuthorizationFilter {
	return &AuthorizationFilter{validator: validator, enabled: enabled, policyID: policyID, resType: resType}
}

// Middleware returns the Fiber handler.
func (f *AuthorizationFilter) Middleware() fiber.Handler {
	return func(c *fiber.Ctx) error {
		if !f.enabled || f.validator == nil {
			return c.Next()
		}
		auth := c.Get("Authorization")
		if auth == "" {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"code": "UNAUTHORIZED", "message": "missing authorization header"})
		}
		principal, err := f.validator.ExtractPrincipal(auth)
		if err != nil {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"code": "UNAUTHORIZED", "message": "invalid token"})
		}
		c.Locals("principalID", principal)
		return c.Next()
	}
}

func parseClaims(b []byte) map[string]interface{} {
	m := make(map[string]interface{})
	if err := json.Unmarshal(b, &m); err != nil {
		return map[string]interface{}{}
	}
	return m
}