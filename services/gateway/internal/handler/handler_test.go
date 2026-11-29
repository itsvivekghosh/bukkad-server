package handler

import (
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"
)

func TestEdgeApiErrors_Write(t *testing.T) {
	app := fiber.New()
	app.Get("/test", func(c *fiber.Ctx) error {
		return NewEdgeApiErrors().Write(c, 400, "BAD_REQUEST", "invalid input")
	})

	req := http.Request{
		Method: "GET",
		URL:    &url.URL{Path: "/test"},
		Header: make(http.Header),
	}
	resp, err := app.Test(&req, -1)
	if err != nil {
		t.Fatalf("test client error: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 400 {
		t.Fatalf("expected 400, got %d", resp.StatusCode)
	}
}

func TestFallbackHandler_Handle(t *testing.T) {
	app := fiber.New()
	app.All("/fallback/:service", NewFallbackHandler().Handle)

	req := http.Request{
		Method: "GET",
		URL:    &url.URL{Path: "/fallback/identity"},
		Header: make(http.Header),
	}
	resp, err := app.Test(&req, -1)
	if err != nil {
		t.Fatalf("test client error: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 503 {
		t.Fatalf("expected 503, got %d", resp.StatusCode)
	}
}

func TestFallbackHandler_MultipleMethods(t *testing.T) {
	app := fiber.New()
	app.All("/fallback/:service", NewFallbackHandler().Handle)

	methods := []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS", "HEAD"}
	for _, method := range methods {
		req := http.Request{
			Method: method,
			URL:    &url.URL{Path: "/fallback/catalog"},
			Header: make(http.Header),
		}
		resp, err := app.Test(&req, -1)
		if err != nil {
			t.Fatalf("test client error for %s: %v", method, err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != 503 {
			t.Fatalf("expected 503 for %s, got %d", method, resp.StatusCode)
		}
	}
}

func TestFallbackResponse_Fields(t *testing.T) {
	resp := FallbackResponse{Message: "test service is down"}
	if resp.Message != "test service is down" {
		t.Fatalf("expected message 'test service is down', got %s", resp.Message)
	}
}

var _ = strings.Contains
