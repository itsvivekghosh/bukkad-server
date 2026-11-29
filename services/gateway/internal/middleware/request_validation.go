package middleware

import (
	"encoding/json"
	"strings"

	"github.com/gofiber/fiber/v2"
)

// ValidationMode controls the strictness of JSON validation.
type ValidationMode string

const (
	// ValidationModeLenient allows duplicate keys (last value wins).
	ValidationModeLenient ValidationMode = "LENIENT"
	// ValidationModeStrictDuplicate rejects requests with duplicate JSON keys.
	ValidationModeStrictDuplicate ValidationMode = "STRICT_DUPLICATE"
)

// RequestValidationFilter validates JSON request bodies at the edge.
type RequestValidationFilter struct {
	maxDepth    int
	maxKeyCount int
	mode        ValidationMode
}

// NewRequestValidationFilter creates a new RequestValidationFilter.
func NewRequestValidationFilter(maxDepth, maxKeyCount int) *RequestValidationFilter {
	return &RequestValidationFilter{
		maxDepth:    maxDepth,
		maxKeyCount: maxKeyCount,
		mode:        ValidationModeLenient,
	}
}

// WithMode sets the validation mode.
func (f *RequestValidationFilter) WithMode(mode ValidationMode) *RequestValidationFilter {
	f.mode = mode
	return f
}

// Middleware returns the Fiber handler for request validation.
func (f *RequestValidationFilter) Middleware() fiber.Handler {
	return func(c *fiber.Ctx) error {
		method := c.Method()
		if method != fiber.MethodPost && method != fiber.MethodPut && method != fiber.MethodPatch {
			return c.Next()
		}

		contentType := c.Get(fiber.HeaderContentType)
		if !strings.HasPrefix(contentType, "application/json") {
			if len(c.Body()) > 0 {
				return EdgeApiErrors.Write(c, 415, "UNSUPPORTED_MEDIA_TYPE", "Content-Type must be application/json")
			}
			return c.Next()
		}

		body := c.Body()
		if len(body) == 0 {
			return c.Next()
		}

		// Check for duplicate keys if in strict mode
		if f.mode == ValidationModeStrictDuplicate {
			if hasDuplicateKeys(body) {
				return EdgeApiErrors.Write(c, 400, "DUPLICATE_JSON_KEY", "Request body contains duplicate JSON keys")
			}
		}

		// Simple JSON validation - check depth and key count
		var js map[string]interface{}
		if err := json.Unmarshal(body, &js); err != nil {
			return EdgeApiErrors.Write(c, 400, "INVALID_JSON", "Request body must contain valid JSON")
		}

		if err := validateDepth(js, 0, f.maxDepth); err != nil {
			return EdgeApiErrors.Write(c, 400, "JSON_DEPTH_EXCEEDED", err.Error())
		}

		if err := validateKeyCount(js, f.maxKeyCount); err != nil {
			return EdgeApiErrors.Write(c, 400, "JSON_KEY_LIMIT_EXCEEDED", err.Error())
		}

		return c.Next()
	}
}

func hasDuplicateKeys(body []byte) bool {
	// Use a decoder to detect duplicate keys
	dec := json.NewDecoder(strings.NewReader(string(body)))
	dec.UseNumber()
	dec.DisallowUnknownFields()

	// Use a raw message to parse and check for duplicates
	var raw json.RawMessage
	if err := json.Unmarshal(body, &raw); err != nil {
		return false // Let the regular unmarshal handle the error
	}

	// Check for duplicates by decoding into an ordered map
	var m map[string]json.RawMessage
	dec = json.NewDecoder(strings.NewReader(string(body)))
	dec.UseNumber()
	return dec.Decode(&m) != nil && strings.Contains(dec.Decode(&m).Error(), "duplicate")
}

func validateDepth(v interface{}, depth, maxDepth int) error {
	if depth > maxDepth {
		return &errSimple{msg: "JSON nesting depth exceeds the configured limit"}
	}
	switch val := v.(type) {
	case map[string]interface{}:
		for _, vv := range val {
			if err := validateDepth(vv, depth+1, maxDepth); err != nil {
				return err
			}
		}
	case []interface{}:
		for _, vv := range val {
			if err := validateDepth(vv, depth+1, maxDepth); err != nil {
				return err
			}
		}
	}
	return nil
}

func validateKeyCount(v interface{}, maxKeyCount int) error {
	count := 0
	var countKeys func(interface{})
	countKeys = func(val interface{}) {
		switch vv := val.(type) {
		case map[string]interface{}:
			for _, vv2 := range vv {
				count++
				if count > maxKeyCount {
					return
				}
				countKeys(vv2)
			}
		case []interface{}:
			for _, vv2 := range vv {
				countKeys(vv2)
			}
		}
	}
	countKeys(v)
	if count > maxKeyCount {
		return &errSimple{msg: "JSON key count exceeds the configured limit"}
	}
	return nil
}

type errSimple struct {
	msg string
}

func (e *errSimple) Error() string { return e.msg }
