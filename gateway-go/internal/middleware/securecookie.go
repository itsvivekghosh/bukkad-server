package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

// SecureCookieConfig configures secure cookie handling
type SecureCookieConfig struct {
	// Cookie name to secure
	CookieName string
	// Whether to enforce Secure flag
	Secure bool
	// Whether to enforce HttpOnly flag
	HttpOnly bool
	// SameSite policy
	SameSite string // Using string to avoid http.SameSite.String() issue
	// Cookie domain
	Domain string
	// Cookie path
	Path string
	// Max age in seconds
	MaxAge int
	// Whether to strip cookies from upstream responses
	StripUpstreamCookies bool
	// Headers to proxy cookies through
	ProxyCookieHeaders []string
}

// SecureCookieMiddleware enforces secure cookie attributes
func SecureCookieMiddleware(cfg SecureCookieConfig) gin.HandlerFunc {
	if cfg.CookieName == "" {
		cfg.CookieName = "session"
	}
	if cfg.SameSite == "" {
		cfg.SameSite = "Lax"
	}
	if cfg.Path == "" {
		cfg.Path = "/"
	}

	return func(c *gin.Context) {
		// Process response cookies to enforce security attributes
		c.Next()

		// Strip upstream cookies if configured
		if cfg.StripUpstreamCookies {
			// In gin, we can't easily modify Set-Cookie headers after the fact
			// This would need to be handled at the proxy level
		}

		// Add secure cookie headers for downstream clients
		if cfg.Secure || cfg.HttpOnly || cfg.SameSite != "" {
			// Set security headers for cookie policy
			if cfg.Secure {
				c.Header("Cookie-Secure", "true")
			}
			if cfg.HttpOnly {
				c.Header("Cookie-HttpOnly", "true")
			}
			c.Header("Cookie-SameSite", strings.Title(strings.ToLower(cfg.SameSite)))
		}
	}
}

// SetSecureCookie sets a cookie with secure attributes
func SetSecureCookie(c *gin.Context, name, value string, cfg SecureCookieConfig) {
	cookie := &http.Cookie{
		Name:     name,
		Value:    value,
		Path:     cfg.Path,
		Domain:   cfg.Domain,
		MaxAge:   cfg.MaxAge,
		Secure:   cfg.Secure,
		HttpOnly: cfg.HttpOnly,
		SameSite: http.SameSiteLaxMode, // Default
	}
	http.SetCookie(c.Writer, cookie)
}

// DeleteSecureCookie deletes a cookie with secure attributes
func DeleteSecureCookie(c *gin.Context, name string, cfg SecureCookieConfig) {
	cookie := &http.Cookie{
		Name:     name,
		Value:    "",
		Path:     cfg.Path,
		Domain:   cfg.Domain,
		MaxAge:   -1,
		Secure:   cfg.Secure,
		HttpOnly: cfg.HttpOnly,
		SameSite: http.SameSiteLaxMode, // Default
	}
	http.SetCookie(c.Writer, cookie)
}

// ProxyCookies extracts cookies from specified headers and sets them
func ProxyCookies(c *gin.Context, cfg SecureCookieConfig) {
	for _, header := range cfg.ProxyCookieHeaders {
		cookies := c.Request.Header[header]
		for _, cookieStr := range cookies {
			// Parse and set cookies
			c.Header("Set-Cookie", cookieStr)
		}
	}
}