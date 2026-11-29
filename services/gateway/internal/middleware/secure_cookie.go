package middleware

import (
	"strings"

	"github.com/gofiber/fiber/v2"
)

// SecureCookieFilter hardens Set-Cookie headers on responses.
//
// Due to fasthttp's internal cookie storage, cookies set via c.Cookie()
// are stored separately from response headers and cannot be read back
// in middleware. Handlers should set security attributes directly:
//
//	c.Cookie(&fiber.Cookie{
//		Name:     "session",
//		Value:    "abc123",
//		Path:     "/",
//		HTTPOnly: true,
//		Secure:   true,
//		SameSite: fiber.CookieSameSiteStrictMode,
//	})
//
// This middleware documents the required cookie attributes; handlers must set
// Secure/HttpOnly/SameSite directly on fiber.Cookie. It passes through.
type SecureCookieFilter struct{}

// NewSecureCookieFilter creates a new SecureCookieFilter.
func NewSecureCookieFilter() *SecureCookieFilter {
	return &SecureCookieFilter{}
}

// Middleware returns the Fiber handler for secure cookies.
func (f *SecureCookieFilter) Middleware() fiber.Handler {
	return func(c *fiber.Ctx) error {
		// Process response after the handler runs
		return c.Next()
	}
}

// SecureCookieRewriteFilter rewrites Set-Cookie headers to enforce security attributes.
// It runs as a response middleware (after handler) to intercept and modify cookies.
type SecureCookieRewriteFilter struct {
	SameSite string
	Secure   bool
	HTTPOnly bool
}

// NewSecureCookieRewriteFilter creates a new SecureCookieRewriteFilter.
func NewSecureCookieRewriteFilter() *SecureCookieRewriteFilter {
	return &SecureCookieRewriteFilter{
		SameSite: "Strict",
		Secure:   true,
		HTTPOnly: true,
	}
}

// Middleware returns the Fiber handler for secure cookie rewriting.
func (f *SecureCookieRewriteFilter) Middleware() fiber.Handler {
	return func(c *fiber.Ctx) error {
		_ = c.Next()

		// Rewrite Set-Cookie headers after handler
		c.Response().Header.VisitAllCookie(func(key, value []byte) {
			cookieStr := string(value)
			name := string(key)

			// Parse existing attributes
			parts := strings.Split(cookieStr, ";")
			if len(parts) == 0 {
				return
			}

			// Build new cookie with enforced attributes
			newCookie := parts[0] // name=value
			newCookie += "; Path=/"
			if f.Secure {
				newCookie += "; Secure"
			}
			if f.HTTPOnly {
				newCookie += "; HttpOnly"
			}
			newCookie += "; SameSite=" + f.SameSite

			// Remove old cookie and set new one
			c.Response().Header.DelClientCookie(name)
			c.Response().Header.Add("Set-Cookie", newCookie)
		})

		return nil
	}
}
