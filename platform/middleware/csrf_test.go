package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/assert"
)

func csrfTestApp() *fiber.App {
	app := fiber.New()
	app.Use(CSRFMiddleware())
	handler := func(c *fiber.Ctx) error { return c.JSON(fiber.Map{"ok": true}) }
	app.Get("/thing", handler)
	app.Post("/thing", handler)
	return app
}

func TestCSRF_SafeMethodPasses(t *testing.T) {
	resp, err := csrfTestApp().Test(httptest.NewRequest(http.MethodGet, "/thing", nil))
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
}

func TestCSRF_BearerExempt(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/thing", nil)
	req.Header.Set("Authorization", "Bearer token123")
	resp, err := csrfTestApp().Test(req)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
}

func TestCSRF_CookieWithoutTokenRejected(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/thing", nil)
	req.AddCookie(&http.Cookie{Name: "csrf_token", Value: "abc"})
	resp, err := csrfTestApp().Test(req)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusForbidden, resp.StatusCode)
}

func TestCSRF_MatchingTokenPasses(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/thing", nil)
	req.Header.Set("X-CSRF-Token", "abc123")
	req.AddCookie(&http.Cookie{Name: "csrf_token", Value: "abc123"})
	resp, err := csrfTestApp().Test(req)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
}

func TestCSRF_MismatchedTokenRejected(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/thing", nil)
	req.Header.Set("X-CSRF-Token", "abc123")
	req.AddCookie(&http.Cookie{Name: "csrf_token", Value: "different"})
	resp, err := csrfTestApp().Test(req)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusForbidden, resp.StatusCode)
}
