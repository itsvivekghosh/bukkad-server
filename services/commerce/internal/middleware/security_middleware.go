package middleware

import (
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
