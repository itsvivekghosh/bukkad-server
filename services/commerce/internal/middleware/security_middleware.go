package middleware

import (
	"strconv"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/bhukkad/commerce/pkg/logger"
)

// SlowRequestDetector logs warnings for slow requests.
func SlowRequestDetector(log *logger.Logger, thresholdMs int64) fiber.Handler {
	return func(c *fiber.Ctx) error {
		start := time.Now()
		err := c.Next()
		latencyMs := time.Since(start).Milliseconds()

		if latencyMs > thresholdMs {
			ctx := logger.EnrichContext(c.UserContext(), GetTraceID(c), GetRequestID(c), GetCorrelationID(c), "")
			log.Warn(ctx, "slow_request_detected", map[string]interface{}{
				"event":            "slow_request_detected",
				"method":           c.Method(),
				"path":             c.Path(),
				"route":            c.Route().Path,
				"latency_ms":       latencyMs,
				"threshold_ms":     thresholdMs,
				"status_code":      c.Response().StatusCode(),
			})
		}
		return err
	}
}

// RequestSizeLimiter limits request body size.
func RequestSizeLimiter(maxBytes int64) fiber.Handler {
	return func(c *fiber.Ctx) error {
		contentLength := c.Request().Header.ContentLength()
		if int64(contentLength) > maxBytes {
			return c.Status(fiber.StatusRequestEntityTooLarge).JSON(fiber.Map{
				"error": "request body too large",
				"limit": maxBytes,
			})
		}
		return c.Next()
	}
}

// SecurityHeaders adds security headers to responses.
func SecurityHeaders() fiber.Handler {
	return func(c *fiber.Ctx) error {
		c.Set("X-Content-Type-Options", "nosniff")
		c.Set("X-Frame-Options", "DENY")
		c.Set("X-XSS-Protection", "1; mode=block")
		c.Set("Referrer-Policy", "strict-origin-when-cross-origin")
		c.Set("Content-Security-Policy", "default-src 'self'")
		return c.Next()
	}
}

// CORSMiddleware handles CORS with configurable options.
func CORSMiddleware(allowOrigins, allowMethods, allowHeaders string, allowCredentials bool, maxAge int) fiber.Handler {
	return func(c *fiber.Ctx) error {
		c.Set("Access-Control-Allow-Origin", allowOrigins)
		c.Set("Access-Control-Allow-Methods", allowMethods)
		c.Set("Access-Control-Allow-Headers", allowHeaders)
		if allowCredentials {
			c.Set("Access-Control-Allow-Credentials", "true")
		}
		if maxAge > 0 {
			c.Set("Access-Control-Max-Age", strconv.Itoa(maxAge))
		}

		if c.Method() == "OPTIONS" {
			return c.SendStatus(fiber.StatusNoContent)
		}
		return c.Next()
	}
}
