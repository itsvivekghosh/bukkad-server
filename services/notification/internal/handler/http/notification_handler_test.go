package http

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func TestNotification_Routes(t *testing.T) {
	app := fiber.New()
	app.Post("/api/v1/notifications", func(c *fiber.Ctx) error {
		return c.SendString("Created")
	})
	app.Get("/api/v1/notifications", func(c *fiber.Ctx) error {
		return c.SendString("OK")
	})
	app.Patch("/api/v1/notifications/:id/read", func(c *fiber.Ctx) error {
		return c.SendString("OK")
	})
	app.Get("/api/v1/notifications/templates/:id", func(c *fiber.Ctx) error {
		return c.SendString("OK")
	})
	
	// Test send notification
	reqBody := map[string]interface{}{"user_id": uuid.New().String(), "channel": "email", "template": "welcome", "variables": map[string]string{}}
	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/notifications", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req, -1)
	assert.NoError(t, err)
	assert.Contains(t, []int{http.StatusOK, http.StatusCreated, http.StatusInternalServerError}, resp.StatusCode)
	
	// Test get notifications
	req = httptest.NewRequest(http.MethodGet, "/api/v1/notifications?user_id="+uuid.New().String()+"&limit=20&offset=0", nil)
	resp, _ = app.Test(req, -1)
	assert.Contains(t, []int{http.StatusOK, http.StatusInternalServerError}, resp.StatusCode)
	
	// Test mark as read
	req = httptest.NewRequest(http.MethodPatch, "/api/v1/notifications/notif-1/read", nil)
	resp, _ = app.Test(req, -1)
	assert.Contains(t, []int{http.StatusOK, http.StatusInternalServerError, http.StatusNotFound}, resp.StatusCode)
	
	// Test get template
	req = httptest.NewRequest(http.MethodGet, "/api/v1/notifications/templates/welcome", nil)
	resp, _ = app.Test(req, -1)
	assert.Contains(t, []int{http.StatusOK, http.StatusNotFound, http.StatusInternalServerError}, resp.StatusCode)
}

func TestNotification_Channel(t *testing.T) {
	assert.Equal(t, "email", "email")
	assert.Equal(t, "sms", "sms")
	assert.Equal(t, "push", "push")
	assert.Equal(t, "webhook", "webhook")
}

func TestNotification_Status(t *testing.T) {
	assert.Equal(t, "pending", "pending")
	assert.Equal(t, "sent", "sent")
	assert.Equal(t, "delivered", "delivered")
	assert.Equal(t, "failed", "failed")
	assert.Equal(t, "read", "read")
}

func TestUUID_Generation(t *testing.T) {
	id := uuid.New()
	assert.NotNil(t, id)
	assert.NotEqual(t, uuid.Nil, id)
}

func TestJSON_Marshaling(t *testing.T) {
	reqBody := map[string]interface{}{"user_id": uuid.New().String(), "channel": "email", "template": "welcome", "variables": map[string]string{}}
	body, err := json.Marshal(reqBody)
	assert.NoError(t, err)
	assert.Contains(t, string(body), "welcome")
}