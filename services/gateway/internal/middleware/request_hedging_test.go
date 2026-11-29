package middleware

import (
	"net/http"
	"net/url"
	"testing"

	"github.com/gofiber/fiber/v2"
)

func TestEdgeRequestHedgingFilter_NoSecondaryURI(t *testing.T) {
	filter := NewEdgeRequestHedgingFilter("", 0.5)
	if filter == nil {
		t.Fatal("expected non-nil filter")
	}

	app := fiber.New()
	app.Use(filter.Middleware())
	app.Get("/api/v1/restaurants/public", func(c *fiber.Ctx) error {
		return c.SendString("ok")
	})

	req := http.Request{
		Method: "GET",
		URL:    &url.URL{Path: "/api/v1/restaurants/public"},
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
}

func TestEdgeRequestHedgingFilter_ZeroProbability(t *testing.T) {
	filter := NewEdgeRequestHedgingFilter("http://secondary:8080", 0.0)
	if filter == nil {
		t.Fatal("expected non-nil filter")
	}

	app := fiber.New()
	app.Use(filter.Middleware())
	app.Get("/api/v1/restaurants/public", func(c *fiber.Ctx) error {
		return c.SendString("ok")
	})

	req := http.Request{
		Method: "GET",
		URL:    &url.URL{Path: "/api/v1/restaurants/public"},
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
}

func TestEdgeRequestHedgingFilter_NonEligiblePath(t *testing.T) {
	filter := NewEdgeRequestHedgingFilter("http://secondary:8080", 1.0)
	if filter == nil {
		t.Fatal("expected non-nil filter")
	}

	app := fiber.New()
	app.Use(filter.Middleware())
	app.Get("/api/v1/orders", func(c *fiber.Ctx) error {
		return c.SendString("ok")
	})

	req := http.Request{
		Method: "GET",
		URL:    &url.URL{Path: "/api/v1/orders"},
		Header: make(http.Header),
	}
	resp, err := app.Test(&req, -1)
	if err != nil {
		t.Fatalf("test client error: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		t.Fatalf("expected 200 for non-eligible path, got %d", resp.StatusCode)
	}
}

func TestEdgeRequestHedgingFilter_NonGET(t *testing.T) {
	filter := NewEdgeRequestHedgingFilter("http://secondary:8080", 1.0)
	if filter == nil {
		t.Fatal("expected non-nil filter")
	}

	app := fiber.New()
	app.Use(filter.Middleware())
	app.Post("/api/v1/restaurants/public", func(c *fiber.Ctx) error {
		return c.SendString("ok")
	})

	req := http.Request{
		Method: "POST",
		URL:    &url.URL{Path: "/api/v1/restaurants/public"},
		Header: make(http.Header),
	}
	resp, err := app.Test(&req, -1)
	if err != nil {
		t.Fatalf("test client error: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		t.Fatalf("expected 200 for non-GET, got %d", resp.StatusCode)
	}
}

func TestIsEligiblePath(t *testing.T) {
	if !isEligiblePath("/api/v1/restaurants/public") {
		t.Fatal("expected eligible path")
	}
	if !isEligiblePath("/api/v1/cuisines") {
		t.Fatal("expected eligible path")
	}
	if !isEligiblePath("/api/v1/menu/items") {
		t.Fatal("expected eligible path")
	}
	if !isEligiblePath("/api/v1/feed") {
		t.Fatal("expected eligible path")
	}
	if isEligiblePath("/api/v1/orders") {
		t.Fatal("expected non-eligible path")
	}
	if isEligiblePath("/api/v1/payments") {
		t.Fatal("expected non-eligible path")
	}
}
