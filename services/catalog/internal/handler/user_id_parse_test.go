package handler

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Regression: catalog handlers asserted Locals("user_id") as uuid.UUID while
// platform middleware sets a string — parseLocalsUserID must accept both.
func TestParseLocalsUserID(t *testing.T) {
	app := fiber.New()
	app.Get("/string", func(c *fiber.Ctx) error {
		c.Locals("user_id", "11111111-2222-3333-4444-555555555555")
		id, err := parseLocalsUserID(c)
		if err != nil {
			return c.Status(400).JSON(fiber.Map{"error": err.Error()})
		}
		return c.JSON(fiber.Map{"id": id.String()})
	})
	app.Get("/uuid", func(c *fiber.Ctx) error {
		c.Locals("user_id", uuid.MustParse("11111111-2222-3333-4444-555555555555"))
		id, err := parseLocalsUserID(c)
		if err != nil {
			return c.Status(400).JSON(fiber.Map{"error": err.Error()})
		}
		return c.JSON(fiber.Map{"id": id.String()})
	})
	app.Get("/missing", func(c *fiber.Ctx) error {
		_, err := parseLocalsUserID(c)
		if err != nil {
			return c.Status(400).JSON(fiber.Map{"error": err.Error()})
		}
		return c.SendStatus(200)
	})

	for _, path := range []string{"/string", "/uuid"} {
		resp, err := app.Test(httptest.NewRequest(http.MethodGet, path, nil), -1)
		require.NoError(t, err)
		assert.Equal(t, http.StatusOK, resp.StatusCode, path)
	}
	resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/missing", nil), -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}
