package security

import (
	"crypto/hmac"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"hash"
	"strings"

	"github.com/gofiber/fiber/v2"
)

const (
	// HMACHeaderName is the header containing the HMAC signature
	HMACHeaderName = "X-Signature"
	// HMACAlgorithmPrefix is the prefix for SHA256 HMAC signatures
	HMACAlgorithmPrefix = "sha256="
)

// VerifyHMAC verifies an HMAC-SHA256 signature
func VerifyHMAC(payload []byte, signature, secret string) bool {
	// Validate signature format
	if !strings.HasPrefix(signature, HMACAlgorithmPrefix) {
		return false
	}

	// Extract the hex-encoded signature
	sig := signature[len(HMACAlgorithmPrefix):]
	if sig == "" {
		return false
	}

	// Compute expected HMAC
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(payload)
	expected := hex.EncodeToString(mac.Sum(nil))

	// Constant-time comparison to prevent timing attacks
	return hmac.Equal([]byte(sig), []byte(expected))
}

// VerifyHMACSHA1 verifies an HMAC-SHA1 signature (for legacy webhooks)
func VerifyHMACSHA1(payload []byte, signature, secret string) bool {
	const prefix = "sha1="
	if !strings.HasPrefix(signature, prefix) {
		return false
	}

	sig := signature[len(prefix):]
	if sig == "" {
		return false
	}

	mac := hmac.New(func() hash.Hash { return sha1.New() }, []byte(secret))
	mac.Write(payload)
	expected := hex.EncodeToString(mac.Sum(nil))

	return hmac.Equal([]byte(sig), []byte(expected))
}

// WebhookConfig holds webhook verification configuration
type WebhookConfig struct {
	Secret          string
	HeaderName      string
	Algorithm       string // "sha256" or "sha1"
	StrictMode      bool   // Reject requests without signature
	AllowedEvents   []string
	SkipPaths       []string
}

// DefaultWebhookConfig returns default webhook configuration
func DefaultWebhookConfig(secret string) WebhookConfig {
	return WebhookConfig{
		Secret:      secret,
		HeaderName:  "X-Signature",
		Algorithm:   "sha256",
		StrictMode:  true,
		AllowedEvents: []string{},
		SkipPaths:   []string{"/health", "/health/live", "/health/ready", "/metrics"},
	}
}

// VerifyWebhookMiddleware returns a Fiber middleware that verifies webhook signatures
func VerifyWebhookMiddleware(config WebhookConfig) fiber.Handler {
	if config.Secret == "" {
		panic("webhook secret is required")
	}

	if config.HeaderName == "" {
		config.HeaderName = HMACHeaderName
	}

	if config.Algorithm == "" {
		config.Algorithm = "sha256"
	}

	// Pre-compute skip paths for faster lookup
	skipPaths := make(map[string]bool)
	for _, path := range config.SkipPaths {
		skipPaths[path] = true
	}

	// Pre-compute allowed events
	allowedEvents := make(map[string]bool)
	for _, event := range config.AllowedEvents {
		allowedEvents[event] = true
	}

	return func(c *fiber.Ctx) error {
		// Skip health check paths
		if skipPaths[c.Path()] {
			return c.Next()
		}

		// Get signature from header
		signature := c.Get(config.HeaderName)
		if signature == "" {
			if config.StrictMode {
				return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
					"error":   "missing_signature",
					"message": fmt.Sprintf("Missing required header: %s", config.HeaderName),
				})
			}
			return c.Next()
		}

		// Get request body
		body := c.Body()
		if len(body) == 0 {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error":   "empty_body",
				"message": "Request body is empty",
			})
		}

		// Verify signature based on algorithm
		var valid bool
		switch config.Algorithm {
		case "sha256":
			valid = VerifyHMAC(c.Body(), c.Get(config.HeaderName), config.Secret)
		case "sha1":
			valid = VerifyHMACSHA1(c.Body(), c.Get(config.HeaderName), config.Secret)
		default:
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error":   "invalid_algorithm",
				"message": fmt.Sprintf("Unsupported HMAC algorithm: %s", config.Algorithm),
			})
		}

		if !valid {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error":   "invalid_signature",
				"message": "Invalid webhook signature",
			})
		}

		// Optionally validate event type if configured
		if len(config.AllowedEvents) > 0 {
			eventType := c.Get("X-Event-Type")
			if eventType == "" {
				// Try to extract from body if it's JSON
				var payload map[string]interface{}
				if err := json.Unmarshal(c.Body(), &payload); err == nil {
					if et, ok := payload["event_type"].(string); ok {
						eventType = et
					}
				}
			}

			if eventType != "" && !allowedEvents[eventType] {
				return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
					"error":       "event_not_allowed",
					"message":     fmt.Sprintf("Event type %s is not allowed", eventType),
					"allowed":     config.AllowedEvents,
				})
			}
		}

		return c.Next()
	}
}

// WebhookHandler is a helper for handling verified webhook payloads
type WebhookHandler struct {
	Config    WebhookConfig
	Handler   func(c *fiber.Ctx, payload []byte) error
	ParseJSON bool
}

// NewWebhookHandler creates a new webhook handler with verification
func NewWebhookHandler(config WebhookConfig, handler func(c *fiber.Ctx, payload []byte) error, parseJSON bool) *WebhookHandler {
	return &WebhookHandler{
		Config:    config,
		Handler:   handler,
		ParseJSON: parseJSON,
	}
}

// Middleware returns the Fiber middleware chain
func (wh *WebhookHandler) Middleware() fiber.Handler {
	return func(c *fiber.Ctx) error {
		// Skip health check paths
		skipPaths := make(map[string]bool)
		for _, path := range wh.Config.SkipPaths {
			skipPaths[path] = true
		}
		if skipPaths[c.Path()] {
			return wh.Handler(c, c.Body())
		}

		// Get signature from header
		signature := c.Get(wh.Config.HeaderName)
		if signature == "" {
			if wh.Config.StrictMode {
				return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
					"error":   "missing_signature",
					"message": fmt.Sprintf("Missing required header: %s", wh.Config.HeaderName),
				})
			}
			return wh.Handler(c, c.Body())
		}

		// Get request body
		body := c.Body()
		if len(body) == 0 {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error":   "empty_body",
				"message": "Request body is empty",
			})
		}

		// Verify signature based on algorithm
		var valid bool
		switch wh.Config.Algorithm {
		case "sha256":
			valid = VerifyHMAC(body, signature, wh.Config.Secret)
		case "sha1":
			valid = VerifyHMACSHA1(body, signature, wh.Config.Secret)
		default:
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error":   "invalid_algorithm",
				"message": fmt.Sprintf("Unsupported HMAC algorithm: %s", wh.Config.Algorithm),
			})
		}

		if !valid {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error":   "invalid_signature",
				"message": "Invalid webhook signature",
			})
		}

		// Optionally validate event type if configured
		if len(wh.Config.AllowedEvents) > 0 {
			eventType := c.Get("X-Event-Type")
			if eventType == "" {
				// Try to extract from body if it's JSON
				var payload map[string]interface{}
				if err := json.Unmarshal(body, &payload); err == nil {
					if et, ok := payload["event_type"].(string); ok {
						eventType = et
					}
				}
			}

			if eventType != "" && !containsEvent(wh.Config.AllowedEvents, eventType) {
				return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
					"error":       "event_not_allowed",
					"message":     fmt.Sprintf("Event type %s is not allowed", eventType),
					"allowed":     wh.Config.AllowedEvents,
				})
			}
		}

		// Parse JSON body if requested
		if wh.ParseJSON {
			var payload map[string]interface{}
			if err := json.Unmarshal(body, &payload); err != nil {
				return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
					"error":   "invalid_json",
					"message": "Failed to parse JSON payload",
				})
			}
			c.Locals("webhook_payload", payload)
		}

		// Call the handler
		return wh.Handler(c, body)
	}
}

// containsEvent checks if an event is in the allowed events list
func containsEvent(allowedEvents []string, event string) bool {
	for _, e := range allowedEvents {
		if e == event {
			return true
		}
	}
	return false
}