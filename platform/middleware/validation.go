package middleware

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/microcosm-cc/bluemonday"
)

// SanitizationPolicy defines how string fields should be sanitized.
type SanitizationPolicy string

const (
	// StrictPolicy strips all HTML from string fields.
	StrictPolicy SanitizationPolicy = "strict"
	// UGCPolicy allows safe formatting HTML for user-generated content.
	UGCPolicy SanitizationPolicy = "ugc"
	// CommentPolicy allows links with safe hrefs only.
	CommentPolicy SanitizationPolicy = "comment"
)

// validationConfig holds configuration for the validation middleware.
type validationConfig struct {
	policy       SanitizationPolicy
	skipPaths    map[string]bool
	sanitizeKeys map[string]bool // if set, only these keys are sanitized
}

// ValidationOption configures the validation middleware.
type ValidationOption func(*validationConfig)

// WithPolicy sets the Bluemonday sanitization policy.
func WithPolicy(p SanitizationPolicy) ValidationOption {
	return func(c *validationConfig) {
		c.policy = p
	}
}

// SkipPath excludes a path from sanitization.
func SkipPath(path string) ValidationOption {
	return func(c *validationConfig) {
		if c.skipPaths == nil {
			c.skipPaths = make(map[string]bool)
		}
		c.skipPaths[path] = true
	}
}

// SanitizeKeys restricts sanitization to specific JSON keys.
func SanitizeKeys(keys ...string) ValidationOption {
	return func(c *validationConfig) {
		if c.sanitizeKeys == nil {
			c.sanitizeKeys = make(map[string]bool)
		}
		for _, k := range keys {
			c.sanitizeKeys[k] = true
		}
	}
}

// bluemondayPolicy returns the appropriate Bluemonday policy.
func bluemondayPolicy(p SanitizationPolicy) *bluemonday.Policy {
	switch p {
	case UGCPolicy:
		return bluemonday.UGCPolicy()
	case CommentPolicy:
		cp := bluemonday.NewPolicy()
		cp.AllowAttrs("href").OnElements("a")
		cp.AllowStandardURLs()
		return cp
	default:
		return bluemonday.StrictPolicy()
	}
}

// sanitizeValue recursively sanitizes string values in a JSON-like structure.
func sanitizeValue(v interface{}, policy *bluemonday.Policy, keys map[string]bool, parentKey string) interface{} {
	switch val := v.(type) {
	case string:
		// Only sanitize if no key restriction or key matches
		if len(keys) == 0 || keys[parentKey] {
			return policy.Sanitize(val)
		}
		return val
	case []interface{}:
		result := make([]interface{}, len(val))
		for i, item := range val {
			result[i] = sanitizeValue(item, policy, keys, parentKey)
		}
		return result
	case map[string]interface{}:
		result := make(map[string]interface{}, len(val))
		for k, item := range val {
			result[k] = sanitizeValue(item, policy, keys, k)
		}
		return result
	default:
		return v
	}
}

// SanitizeRequestBody returns a Fiber middleware that sanitizes string fields
// in JSON request bodies using Bluemonday to prevent XSS and HTML injection.
// The sanitized body is re-marshaled and set back on the request so handlers
// receive clean input via c.BodyParser().
func SanitizeRequestBody(opts ...ValidationOption) fiber.Handler {
	cfg := &validationConfig{
		policy: StrictPolicy,
	}
	for _, opt := range opts {
		opt(cfg)
	}
	policy := bluemondayPolicy(cfg.policy)

	return func(c *fiber.Ctx) error {
		// Skip excluded paths
		if cfg.skipPaths != nil && cfg.skipPaths[c.Path()] {
			return c.Next()
		}

		// Only process request bodies with content
		if c.Request().Header.ContentLength() == 0 {
			return c.Next()
		}

		// Only process JSON content types
		contentType := c.Get("Content-Type")
		if !strings.Contains(contentType, "application/json") {
			return c.Next()
		}

		body := c.Request().Body()
		if len(body) == 0 {
			return c.Next()
		}

		var parsed interface{}
		if err := json.Unmarshal(body, &parsed); err != nil {
			// If body isn't valid JSON, pass through unchanged
			return c.Next()
		}

		sanitized := sanitizeValue(parsed, policy, cfg.sanitizeKeys, "")

		out, err := json.Marshal(sanitized)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error":   "SANITIZATION_FAILED",
				"message": fmt.Sprintf("failed to marshal sanitized body: %v", err),
			})
		}

		// Replace request body with sanitized version
		c.Request().SetBody(out)
		c.Request().Header.SetContentLength(len(out))

		return c.Next()
	}
}