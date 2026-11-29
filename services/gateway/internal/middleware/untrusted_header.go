package middleware

import (
	"github.com/gofiber/fiber/v2"
)

// UntrustedHeaderSanitizer strips untrusted identity headers before proxying.
type UntrustedHeaderSanitizer struct{}

// NewUntrustedHeaderSanitizer creates a new UntrustedHeaderSanitizer.
func NewUntrustedHeaderSanitizer() *UntrustedHeaderSanitizer {
	return &UntrustedHeaderSanitizer{}
}

// Middleware returns the Fiber header for untrusted header sanitization.
func (f *UntrustedHeaderSanitizer) Middleware() fiber.Handler {
	untrustedHeaders := []string{
		"X-Service-Token",
		"X-Customer-Id",
		"X-Forwarded-Host",
		"X-Forwarded-Proto",
		"X-Forwarded-Port",
		"X-Forwarded-Prefix",
		"X-Original-URL",
		"X-Rewrite-URL",
	}

	return func(c *fiber.Ctx) error {
		for _, h := range untrustedHeaders {
			c.Request().Header.Del(h)
		}
		return c.Next()
	}
}
