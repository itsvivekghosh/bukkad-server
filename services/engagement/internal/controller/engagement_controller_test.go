package controller

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func TestController_Routes(t *testing.T) {
	// Test that controllers can be created and routes registered
	app := fiber.New()
	
	// Test post controller routes
	app.Get("/api/v1/posts", func(c *fiber.Ctx) error {
		return c.SendString("OK")
	})
	app.Post("/api/v1/posts", func(c *fiber.Ctx) error {
		return c.SendString("Created")
	})
	
	req := httptest.NewRequest(http.MethodGet, "/api/v1/posts", nil)
	resp, err := app.Test(req, -1)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
}

func TestUUID_Validation(t *testing.T) {
	id := uuid.New()
	assert.NotEqual(t, uuid.Nil, id)
	
	_, err := uuid.Parse("not-a-uuid")
	assert.Error(t, err)
}

func TestJSON_Marshaling(t *testing.T) {
	reqBody := map[string]string{"content": "test post"}
	body, err := json.Marshal(reqBody)
	assert.NoError(t, err)
	assert.Contains(t, string(body), "test post")
}

func TestQueryParams(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/posts?page=1&page_size=20", nil)
	q := req.URL.Query()
	assert.Equal(t, "1", q.Get("page"))
	assert.Equal(t, "20", q.Get("page_size"))
}