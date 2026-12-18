package handler

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Regression: AddFavorite ignored the :restaurantId path param and required
// it in the JSON body, so POST /customers/favorites/:restaurantId with an
// empty body always failed with "invalid restaurant ID".
func TestAddFavorite_PathParamValidation(t *testing.T) {
	app := fiber.New()
	app.Use(func(c *fiber.Ctx) error {
		c.Locals("user_id", "11111111-2222-3333-4444-555555555555")
		return c.Next()
	})
	h := &CustomerSelfHandler{}
	app.Post("/customers/favorites/:restaurantId", h.AddFavorite)

	// Invalid restaurant UUID in path -> 400 before any service call.
	req := httptest.NewRequest(http.MethodPost, "/customers/favorites/not-a-uuid", nil)
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)

	// Missing restaurant id entirely -> 404 (route does not match) or 400.
	req = httptest.NewRequest(http.MethodPost, "/customers/favorites/", nil)
	resp, err = app.Test(req, -1)
	require.NoError(t, err)
	assert.Contains(t, []int{http.StatusBadRequest, http.StatusNotFound}, resp.StatusCode)
}
