package validation

import (
	"regexp"
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/microcosm-cc/bluemonday"
)

// ValidationRule defines validation constraints for a field
type ValidationRule struct {
	Field     string
	Required  bool
	Type      string // "string", "int", "email", "uuid", "phone", "custom"
	MinLength int
	MaxLength int
	Pattern   *regexp.Regexp
	Custom    func(value interface{}) error
	Sanitize  func(value string) string
}

var (
	// strictPolicy strips all HTML (names, plain text fields).
	strictPolicy = bluemonday.StrictPolicy()
	// ugcPolicy allows safe formatting for user-generated content.
	ugcPolicy = bluemonday.UGCPolicy()
	// commentPolicy allows links with safe hrefs only.
	commentPolicy = func() *bluemonday.Policy {
		p := bluemonday.NewPolicy()
		p.AllowAttrs("href").OnElements("a")
		p.AllowStandardURLs()
		return p
	}()
)

// SanitizeInput sanitizes input based on policy type using bluemonday:
// "strict" (no HTML), "ugc" (safe formatting HTML), "comment" (links only).
func SanitizeInput(input string, policyType string) string {
	switch policyType {
	case "ugc":
		return ugcPolicy.Sanitize(input)
	case "comment":
		return commentPolicy.Sanitize(input)
	default:
		return strictPolicy.Sanitize(input)
	}
}

// ValidateBody parses the JSON body into T, stores it under the
// "validated_body" local, and continues. Handlers retrieve it with
// c.Locals("validated_body").(*T). Pair with struct validation tags
// enforced by the handler/service layer.
func ValidateBody[T any]() fiber.Handler {
	return func(c *fiber.Ctx) error {
		req := new(T)
		if err := c.BodyParser(req); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error":   "INVALID_REQUEST",
				"message": "invalid request body: " + err.Error(),
			})
		}
		c.Locals("validated_body", req)
		return c.Next()
	}
}

// RequestSizeLimitMiddleware enforces per-endpoint size limits
func RequestSizeLimitMiddleware() fiber.Handler {
	sizeLimits := map[string]int64{
		"/api/v1/auth/register":       10 * 1024,        // 10KB
		"/api/v1/catalog/restaurants": 100 * 1024,       // 100KB
		"/api/v1/commerce/orders":     50 * 1024,        // 50KB
		"/api/v1/upload":              10 * 1024 * 1024, // 10MB
		"default":                     100 * 1024,       // 100KB
	}

	return func(c *fiber.Ctx) error {
		limit := sizeLimits["default"]
		if l, ok := sizeLimits[c.Path()]; ok {
			limit = l
		}

		if int64(c.Request().Header.ContentLength()) > limit {
			return c.Status(fiber.StatusRequestEntityTooLarge).JSON(fiber.Map{
				"error":       "REQUEST_TOO_LARGE",
				"max_size":    limit,
				"actual_size": c.Request().Header.ContentLength(),
			})
		}
		return c.Next()
	}
}

// ValidateSQLIdentifier validates SQL identifiers to prevent injection
func ValidateSQLIdentifier(identifier string) error {
	matched, _ := regexp.MatchString(`^[a-zA-Z_][a-zA-Z0-9_]*$`, identifier)
	if !matched {
		return &ValidationError{Field: identifier, Message: "invalid SQL identifier"}
	}
	return nil
}

type ValidationError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

func (e *ValidationError) Error() string {
	return e.Field + ": " + e.Message
}

// ValidateEmail validates email format
func ValidateEmail(email string) bool {
	pattern := `^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`
	matched, _ := regexp.MatchString(pattern, email)
	return matched
}

// ValidateUUID validates UUID format
func ValidateUUID(uuid string) bool {
	pattern := `^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`
	matched, _ := regexp.MatchString(pattern, uuid)
	return matched
}

// ValidatePhone validates phone number format
func ValidatePhone(phone string) bool {
	// Remove common formatting characters
	cleaned := strings.ReplaceAll(phone, " ", "")
	cleaned = strings.ReplaceAll(cleaned, "-", "")
	cleaned = strings.ReplaceAll(cleaned, "(", "")
	cleaned = strings.ReplaceAll(cleaned, ")", "")
	cleaned = strings.ReplaceAll(cleaned, "+", "")

	// Check length (8-15 digits)
	if len(cleaned) < 8 || len(cleaned) > 15 {
		return false
	}

	// Check all digits
	for _, c := range cleaned {
		if c < '0' || c > '9' {
			return false
		}
	}

	return true
}
