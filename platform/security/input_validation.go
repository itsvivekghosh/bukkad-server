package security

import (
	"regexp"

	"github.com/gofiber/fiber/v2"
)

// sqlInjectionPatterns detects common SQL injection payloads.
var sqlInjectionPatterns = []*regexp.Regexp{
	regexp.MustCompile(`(?i)(\bUNION\s+(ALL\s+)?SELECT\b)`),
	regexp.MustCompile(`(?i)(\bOR\b\s+['"]?\d+['"]?\s*=\s*['"]?\d+['"]?)`),
	regexp.MustCompile(`(?i)(\bAND\b\s+['"]?\d+['"]?\s*=\s*['"]?\d+['"]?)`),
	regexp.MustCompile(`(--|;|/\*|\*/|xp_|@@version|@@servername)`),
	regexp.MustCompile(`(?i)(\b(EXEC|EXECUTE)\s+\w+\s*\()`),
}

// xssPatterns detects common cross-site scripting payloads.
var xssPatterns = []*regexp.Regexp{
	regexp.MustCompile(`(?i)<\s*script[^>]*>`),
	regexp.MustCompile(`(?i)javascript\s*:`),
	regexp.MustCompile(`(?i)\b(on(click|error|load|mouseover|mouseout|focus|blur|submit|change|input|keydown|keyup|animationstart))\s*=\s*["'][^"']*["']`),
	regexp.MustCompile(`(?i)<\s*(iframe|img|svg|body)[^>]*(\son\w+\s*=|javascript:)`),
}

// InputValidation inspects incoming requests for SQL injection and XSS
// payloads. Primary defence remains parameterized queries (already used by
// all data access code); this middleware acts as a WAF-like second layer.
func InputValidation() fiber.Handler {
	return func(c *fiber.Ctx) error {
		if malicious(c.Request().URI().QueryString()) {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": "invalid request: malicious query content detected",
			})
		}
		if c.Method() == "POST" || c.Method() == "PUT" || c.Method() == "PATCH" || c.Method() == "DELETE" {
			body := c.Request().Body()
			if len(body) > 0 && malicious(body) {
				return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
					"error": "invalid request: malicious body content detected",
				})
			}
		}
		return c.Next()
	}
}

func malicious(data []byte) bool {
	s := string(data)
	for _, p := range sqlInjectionPatterns {
		if p.MatchString(s) {
			return true
		}
	}
	for _, p := range xssPatterns {
		if p.MatchString(s) {
			return true
		}
	}
	return false
}

// RequestSizeLimit enforces body size limits for mutating methods and query
// size limits for GET requests. Returns 413 Payload Too Large on violation.
func RequestSizeLimit(maxBody int64, maxQuery int64) fiber.Handler {
	return func(c *fiber.Ctx) error {
		switch c.Method() {
		case "POST", "PUT", "PATCH", "DELETE":
			if int64(c.Request().Header.ContentLength()) > maxBody {
				return c.Status(fiber.StatusRequestEntityTooLarge).JSON(fiber.Map{
					"error": "request body too large",
					"limit": maxBody,
				})
			}
		case "GET":
			if len(c.Request().URI().QueryString()) > int(maxQuery) {
				return c.Status(fiber.StatusRequestEntityTooLarge).JSON(fiber.Map{
					"error": "query string too large",
					"limit": maxQuery,
				})
			}
		}
		return c.Next()
	}
}
