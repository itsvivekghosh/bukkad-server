package handler

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/gofiber/fiber/v2"
)

// EdgeApiErrors writes the platform ApiError envelope
// (status/code/message/path/timestamp) for route-level rejections.
type EdgeApiErrors struct{}

// NewEdgeApiErrors creates a new EdgeApiErrors writer.
func NewEdgeApiErrors() *EdgeApiErrors {
	return &EdgeApiErrors{}
}

// Write writes an API error response to the Fiber context.
func (e *EdgeApiErrors) Write(c *fiber.Ctx, status int, code, message string) error {
	body := map[string]interface{}{
		"status":   status,
		"code":     code,
		"message":  message,
		"path":     c.Path(),
		"timestamp": time.Now().UTC().Format(time.RFC3339),
	}
	c.Status(status)
	c.Set(fiber.HeaderContentType, fiber.MIMEApplicationJSON)
	b, _ := json.Marshal(body)
	return c.SendString(string(b))
}

// FallbackResponse is the response body for the fallback endpoint.
type FallbackResponse struct {
	Message string `json:"message"`
}

// FallbackHandler handles circuit-breaker fallback endpoints.
type FallbackHandler struct{}

// NewFallbackHandler creates a new FallbackHandler.
func NewFallbackHandler() *FallbackHandler {
	return &FallbackHandler{}
}

// Handle responds with 503 Service Unavailable for downstream service outages.
func (h *FallbackHandler) Handle(c *fiber.Ctx) error {
	service := c.Params("service")
	message := service + " service is temporarily unavailable. Please retry."
	return NewEdgeApiErrors().Write(c, http.StatusServiceUnavailable, "SERVICE_DISABLED", message)
}
