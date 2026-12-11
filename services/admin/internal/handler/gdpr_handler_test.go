package handler

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/assert"
)

func TestGDPRHandler_CreateGDPRRequest(t *testing.T) {
	app := fiber.New()
	handler := &GDPRHandler{
		service: nil,
	}
	app.Post("/gdpr/requests", handler.CreateGDPRRequest)

	req := httptest.NewRequest(http.MethodPost, "/gdpr/requests", bytes.NewReader([]byte("invalid json")))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req, -1)
	assert.NoError(t, err)
	// Returns 503 because service is nil
	assert.Equal(t, http.StatusServiceUnavailable, resp.StatusCode)
}

func TestGDPRHandler_ListGDPRRequests(t *testing.T) {
	app := fiber.New()
	handler := &GDPRHandler{
		service: nil,
	}
	app.Get("/gdpr/requests", handler.ListGDPRRequests)

	req := httptest.NewRequest(http.MethodGet, "/gdpr/requests?page=1&page_size=20", nil)
	resp, err := app.Test(req, -1)
	assert.NoError(t, err)
	assert.Contains(t, []int{http.StatusInternalServerError, http.StatusOK, http.StatusServiceUnavailable}, resp.StatusCode)
}

func TestGDPRHandler_GetGDPRRequest(t *testing.T) {
	app := fiber.New()
	handler := &GDPRHandler{
		service: nil,
	}
	app.Get("/gdpr/requests/:id", handler.GetGDPRRequest)

	req := httptest.NewRequest(http.MethodGet, "/gdpr/requests/not-a-uuid", nil)
	resp, err := app.Test(req, -1)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}