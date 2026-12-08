package middleware

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bhukkad/catalog/pkg/exception"
	"github.com/bhukkad/catalog/pkg/logger"
)

func readBody(t *testing.T, resp *http.Response) string {
	body, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	return string(body)
}

func TestErrorHandlerMiddleware_BadRequest(t *testing.T) {
	log := logger.New(logger.Config{Level: "info", Format: "json", Output: "stdout"})
	mw := NewErrorHandlerMiddleware(log)

	app := fiber.New(fiber.Config{
		ErrorHandler: mw.Handler(),
	})
	app.Get("/test", func(c *fiber.Ctx) error {
		return exception.BadRequest("invalid input", nil)
	})

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	body := readBody(t, resp)
	assert.Contains(t, body, "BAD_REQUEST")
	assert.Contains(t, body, "invalid input")
}

func TestErrorHandlerMiddleware_NotFound(t *testing.T) {
	log := logger.New(logger.Config{Level: "info", Format: "json", Output: "stdout"})
	mw := NewErrorHandlerMiddleware(log)

	app := fiber.New(fiber.Config{
		ErrorHandler: mw.Handler(),
	})
	app.Get("/test", func(c *fiber.Ctx) error {
		return exception.NotFound("resource not found")
	})

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, http.StatusNotFound, resp.StatusCode)
	body := readBody(t, resp)
	assert.Contains(t, body, "RESOURCE_NOT_FOUND")
	assert.Contains(t, body, "resource not found")
}

func TestErrorHandlerMiddleware_Internal(t *testing.T) {
	log := logger.New(logger.Config{Level: "info", Format: "json", Output: "stdout"})
	mw := NewErrorHandlerMiddleware(log)

	app := fiber.New(fiber.Config{
		ErrorHandler: mw.Handler(),
	})
	app.Get("/test", func(c *fiber.Ctx) error {
		return exception.Internal("internal error", nil)
	})

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
	body := readBody(t, resp)
	assert.Contains(t, body, "INTERNAL_ERROR")
}

func TestErrorHandlerMiddleware_PanicRecovery(t *testing.T) {
	log := logger.New(logger.Config{Level: "info", Format: "json", Output: "stdout"})
	mw := NewRecoverMiddleware(log)

	app := fiber.New()
	app.Use(mw.Handler())
	app.Get("/test", func(c *fiber.Ctx) error {
		panic("unexpected panic")
	})

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
	body := readBody(t, resp)
	assert.Contains(t, body, "INTERNAL_ERROR")
}

func TestErrorHandlerMiddleware_Validation(t *testing.T) {
	log := logger.New(logger.Config{Level: "info", Format: "json", Output: "stdout"})
	mw := NewErrorHandlerMiddleware(log)

	app := fiber.New(fiber.Config{
		ErrorHandler: mw.Handler(),
	})
	app.Get("/test", func(c *fiber.Ctx) error {
		details := map[string]interface{}{"field": "email", "message": "invalid format"}
		return exception.Validation("validation failed", details)
	})

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	body := readBody(t, resp)
	assert.Contains(t, body, "VALIDATION_ERROR")
	assert.Contains(t, body, "validation failed")
}

func TestNormalizeError(t *testing.T) {
	assert.Nil(t, exception.NormalizeError(nil))

	appErr := exception.NotFound("test")
	result := exception.NormalizeError(appErr)
	assert.Equal(t, appErr, result)

	result = exception.NormalizeError(exception.ErrNoRows)
	assert.Equal(t, exception.ErrCodeNotFound, result.Code)

	result = exception.NormalizeError(assert.AnError)
	assert.Equal(t, exception.ErrCodeInternal, result.Code)
}

var _ = http.StatusOK
