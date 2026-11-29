package middleware

import (
	"strings"

	"github.com/gofiber/fiber/v2"
)

// APIVersioningFilter adds Deprecation/Sunset headers to v1 API requests.
type APIVersioningFilter struct{}

// NewAPIVersioningFilter creates a new APIVersioningFilter.
func NewAPIVersioningFilter() *APIVersioningFilter {
	return &APIVersioningFilter{}
}

// Middleware returns the Fiber handler for API versioning.
func (f *APIVersioningFilter) Middleware() fiber.Handler {
	return func(c *fiber.Ctx) error {
		requestedVersion := resolveVersion(c)
		response := c.Response()

		if requestedVersion == "1" || requestedVersion == "" {
			response.Header.Add("Deprecation", "true")
			response.Header.Add("Sunset", "Sun, 31 Dec 2026 23:59:59 GMT")
			response.Header.Add("Link", "</api/docs/versioning>; rel=\"version-history\"")
		}

		return c.Next()
	}
}

func resolveVersion(c *fiber.Ctx) string {
	path := c.Path()
	if strings.HasPrefix(path, "/api/v2/") || path == "/api/v2" {
		return "2"
	}
	if strings.HasPrefix(path, "/api/v1/") || path == "/api/v1" {
		return "1"
	}
	header := c.Get("X-API-Version")
	if header != "" {
		return header
	}
	return ""
}
