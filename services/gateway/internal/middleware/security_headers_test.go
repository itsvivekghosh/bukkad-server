package middleware

import (
	"net/http"
	"net/url"
	"testing"

	"github.com/gofiber/fiber/v2"
)

func TestTransportHeaderHygiene(t *testing.T) {
	app := fiber.New()
	app.Use(NewTransportHeaderHygieneFilter().Middleware())
	app.Get("/test", func(c *fiber.Ctx) error {
		return c.SendString("ok")
	})

	req := http.Request{
		Method: "GET",
		URL:    &url.URL{Path: "/test"},
		Header: http.Header{
			"Proxy-Connection": []string{"keep-alive"},
			"TE":               []string{"chunked"},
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
}

func TestUntrustedHeaderSanitizer(t *testing.T) {
	app := fiber.New()
	app.Use(NewUntrustedHeaderSanitizer().Middleware())
	app.Get("/test", func(c *fiber.Ctx) error {
		return c.SendString("ok")
	})

	req := http.Request{
		Method: "GET",
		URL:    &url.URL{Path: "/test"},
		Header: http.Header{
			"X-Service-Token": []string{"fake-token"},
			"X-Customer-Id":   []string{"fake-customer"},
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
}
