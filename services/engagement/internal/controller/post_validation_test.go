package controller

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/assert"
)

// Regression: empty post content was accepted and inserted; the controller
// must validate before calling the service (service is nil here — a
// validation bypass would panic).
func TestPostController_CreatePost_EmptyContentRejected(t *testing.T) {
	app := fiber.New()
	c := &PostController{}
	app.Post("/posts", c.CreatePost)

	req := httptest.NewRequest(http.MethodPost, "/posts", bytes.NewReader([]byte(`{"user_id":"u1","content":"","post_type":"TEXT"}`)))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req, -1)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

func TestPostController_CreatePost_MissingUserIDRejected(t *testing.T) {
	app := fiber.New()
	c := &PostController{}
	app.Post("/posts", c.CreatePost)

	req := httptest.NewRequest(http.MethodPost, "/posts", bytes.NewReader([]byte(`{"content":"hello"}`)))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req, -1)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}
