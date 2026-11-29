package middleware

import (
	"net/http"
	"net/url"
	"testing"

	"github.com/gofiber/fiber/v2"
)

func TestAPIVersioningFilter_V1(t *testing.T) {
	app := fiber.New()
	app.Use(NewAPIVersioningFilter().Middleware())
	app.Get("/api/v1/test", func(c *fiber.Ctx) error {
		return c.SendString("ok")
	})

	req := http.Request{
		Method: "GET",
		URL:    &url.URL{Path: "/api/v1/test"},
		Header: make(http.Header),
	}
	resp, err := app.Test(&req, -1)
	if err != nil {
		t.Fatalf("test client error: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
	if resp.Header.Get("Deprecation") != "true" {
		t.Fatal("expected Deprecation header for v1")
	}
	if resp.Header.Get("Sunset") == "" {
		t.Fatal("expected Sunset header for v1")
	}
}

func TestAPIVersioningFilter_V2(t *testing.T) {
	app := fiber.New()
	app.Use(NewAPIVersioningFilter().Middleware())
	app.Get("/api/v2/test", func(c *fiber.Ctx) error {
		return c.SendString("ok")
	})

	req := http.Request{
		Method: "GET",
		URL:    &url.URL{Path: "/api/v2/test"},
		Header: make(http.Header),
	}
	resp, err := app.Test(&req, -1)
	if err != nil {
		t.Fatalf("test client error: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
	if resp.Header.Get("Deprecation") != "" {
		t.Fatal("expected no Deprecation header for v2")
	}
}

func TestAPIVersioningFilter_Header(t *testing.T) {
	app := fiber.New()
	app.Use(NewAPIVersioningFilter().Middleware())
	app.Get("/api/test", func(c *fiber.Ctx) error {
		return c.SendString("ok")
	})

	req := http.Request{
		Method: "GET",
		URL:    &url.URL{Path: "/api/test"},
		Header: http.Header{
			"X-API-Version": []string{"2"},
		},
	}
	resp, err := app.Test(&req, -1)
	if err != nil {
		t.Fatalf("test client error: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
	if resp.Header.Get("Deprecation") != "" {
		t.Fatal("expected no Deprecation header for header-based v2")
	}
}
