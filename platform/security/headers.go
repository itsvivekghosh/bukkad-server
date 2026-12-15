package security

import (
	"strings"

	"github.com/gofiber/fiber/v2"
)

// SecurityHeadersMiddleware adds security headers to responses
func SecurityHeadersMiddleware() fiber.Handler {
	return func(c *fiber.Ctx) error {
		// Prevent MIME sniffing
		c.Set("X-Content-Type-Options", "nosniff")
		
		// Prevent clickjacking
		c.Set("X-Frame-Options", "DENY")
		
		// XSS protection (legacy but still useful)
		c.Set("X-XSS-Protection", "1; mode=block")
		
		// Content Security Policy
		c.Set("Content-Security-Policy", 
			"default-src 'self'; "+
			"script-src 'self' 'unsafe-inline' 'unsafe-eval'; "+
			"style-src 'self' 'unsafe-inline'; "+
			"img-src 'self' data: https:; "+
			"font-src 'self' data:; "+
			"connect-src 'self' wss: https:; "+
			"frame-ancestors 'none'; "+
			"base-uri 'self'; "+
			"form-action 'self'")
		
		// HSTS
		c.Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains; preload")
		
		// Referrer policy
		c.Set("Referrer-Policy", "strict-origin-when-cross-origin")
		
		// Permissions policy
		c.Set("Permissions-Policy", 
			"accelerometer=(), camera=(), geolocation=(), gyroscope=(), "+
			"magnetometer=(), microphone=(), payment=(), usb=()")
		
		// Cross-Origin policies
		c.Set("Cross-Origin-Embedder-Policy", "require-corp")
		c.Set("Cross-Origin-Opener-Policy", "same-origin")
		c.Set("Cross-Origin-Resource-Policy", "same-origin")
		
		return c.Next()
	}
}

// CORSDedupeMiddleware prevents duplicate CORS headers
func CORSDedupeMiddleware() fiber.Handler {
	return func(c *fiber.Ctx) error {
		err := c.Next()
		
		// Deduplicate Access-Control headers
		for _, header := range []string{
			"Access-Control-Allow-Origin",
			"Access-Control-Allow-Methods",
			"Access-Control-Allow-Headers",
			"Access-Control-Allow-Credentials",
			"Access-Control-Max-Age",
		} {
			values := c.GetRespHeader(header)
			if values != "" {
				// Split by comma and deduplicate
				parts := strings.Split(values, ",")
				seen := make(map[string]bool)
				var uniqueParts []string
				
				for _, part := range parts {
					part = strings.TrimSpace(part)
					if !seen[part] {
						seen[part] = true
						uniqueParts = append(uniqueParts, part)
					}
				}
				
				c.Set(header, strings.Join(uniqueParts, ", "))
			}
		}
		
		return err
	}
}
