package middleware

import (
	"encoding/json"
	"time"

	"github.com/gofiber/fiber/v2"
)

// EdgeApiErrors writes the platform ApiError envelope.
var EdgeApiErrors = &edgeApiErrors{}

type edgeApiErrors struct{}

func (e *edgeApiErrors) Write(c *fiber.Ctx, status int, code, message string) error {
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
