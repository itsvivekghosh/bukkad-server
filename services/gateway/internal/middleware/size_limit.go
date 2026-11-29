package middleware

import (
	"strconv"

	"github.com/gofiber/fiber/v2"
)

// EdgeSizeLimitFilter guards request/response size at the edge.
type EdgeSizeLimitFilter struct {
	maxRequestBytes  int64
	maxResponseBytes int64
}

// NewEdgeSizeLimitFilter creates a new EdgeSizeLimitFilter.
func NewEdgeSizeLimitFilter(maxRequestBytes, maxResponseBytes int64) *EdgeSizeLimitFilter {
	return &EdgeSizeLimitFilter{
		maxRequestBytes:  maxRequestBytes,
		maxResponseBytes: maxResponseBytes,
	}
}

// Middleware returns the Fiber handler for size limiting.
func (f *EdgeSizeLimitFilter) Middleware() fiber.Handler {
	return func(c *fiber.Ctx) error {
		// Check request Content-Length
		if contentLength := c.Get(fiber.HeaderContentLength); contentLength != "" {
			if length, err := strconv.ParseInt(contentLength, 10, 64); err == nil && length > f.maxRequestBytes {
				return EdgeApiErrors.Write(c, 413, "PAYLOAD_TOO_LARGE",
					"Request body exceeds "+strconv.FormatInt(f.maxRequestBytes/1024/1024, 10)+" MB limit")
			}
		}

		err := c.Next()
		if err != nil {
			return err
		}

		// Response-side size guard: if the response body exceeds the limit, replace with 413.
		if f.maxResponseBytes > 0 {
			if bodyLen := len(c.Response().Body()); int64(bodyLen) > f.maxResponseBytes {
				c.Response().ResetBody()
				return EdgeApiErrors.Write(c, 413, "RESPONSE_TOO_LARGE",
					"Response body exceeds "+strconv.FormatInt(f.maxResponseBytes/1024/1024, 10)+" MB limit")
			}
		}
		return nil
	}
}
