package middleware

import (
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
)

func TestRateLimitFilter_Disabled(t *testing.T) {
	app := fiber.New()
	app.Use(NewEdgeRateLimitFilter(false, true).Middleware())
	app.Get("/test", func(c *fiber.Ctx) error {
		return c.SendString("ok")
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
	if resp.StatusCode != 200 {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
}

func TestRateLimitFilter_NonMatchingPath(t *testing.T) {
	app := fiber.New()
	app.Use(NewEdgeRateLimitFilter(true, true).Middleware())
	app.Get("/test", func(c *fiber.Ctx) error {
		return c.SendString("ok")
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
	if resp.StatusCode != 200 {
		t.Fatalf("expected 200 for non-rate-limited path, got %d", resp.StatusCode)
	}
}

func TestAccountLockoutFilter_Disabled(t *testing.T) {
	app := fiber.New()
	app.Use(NewEdgeAccountLockoutFilter(false, 5, 900, 900).Middleware())
	app.Post("/api/v1/auth/login", func(c *fiber.Ctx) error {
		return c.SendString("ok")
	})

	req := http.Request{
		Method: "POST",
		URL:    &url.URL{Path: "/api/v1/auth/login"},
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

func TestRequestValidationFilter_DisabledPath(t *testing.T) {
	app := fiber.New()
	app.Use(NewRequestValidationFilter(10, 1000).Middleware())
	app.Get("/test", func(c *fiber.Ctx) error {
		return c.SendString("ok")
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
	if resp.StatusCode != 200 {
		t.Fatalf("expected 200 for GET, got %d", resp.StatusCode)
	}
}

func TestFeatureFlags(t *testing.T) {
	flags := NewEdgeFeatureFlags(30 * time.Second)
	if flags == nil {
		t.Fatal("expected non-nil feature flags")
	}

	// Default: enabled
	if !flags.IsRouteEnabled("test-flag", 0) {
		t.Fatal("expected flag to be enabled by default")
	}

	// Override to disabled
	flags.PrimeOverride("test-flag", false)
	if flags.IsRouteEnabled("test-flag", 0) {
		t.Fatal("expected flag to be disabled after override")
	}

	// Remove override
	flags.RemoveOverride("test-flag")
	if !flags.IsRouteEnabled("test-flag", 0) {
		t.Fatal("expected flag to be enabled after removing override")
	}
}

func TestKillSwitchFilter(t *testing.T) {
	flags := NewEdgeFeatureFlags(30 * time.Second)
	flags.PrimeOverride("test-route", false)

	app := fiber.New()
	app.Use(NewEdgeKillSwitchFilter(flags, 30).Middleware())
	app.Get("/test", func(c *fiber.Ctx) error {
		return c.SendString("ok")
	})

	// Without flag key, should pass through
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
	if resp.StatusCode != 200 {
		t.Fatalf("expected 200 without flag key, got %d", resp.StatusCode)
	}
}

func TestSSEFilter(t *testing.T) {
	app := fiber.New()
	app.Use(NewConsistentHashSseFilter([]string{"http://backend-1:8080", "http://backend-2:8080"}).Middleware())
	app.Get("/api/v1/live/user1", func(c *fiber.Ctx) error {
		return c.SendString("ok")
	})

	req := http.Request{
		Method: "GET",
		URL:    &url.URL{Path: "/api/v1/live/user1"},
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

	// Non-SSE path should pass through unchanged
	req2 := http.Request{
		Method: "GET",
		URL:    &url.URL{Path: "/api/v1/other"},
		Header: make(http.Header),
	}
	resp2, err := app.Test(&req2, -1)
	if err != nil {
		t.Fatalf("test client error: %v", err)
	}
	defer resp2.Body.Close()
	if resp2.StatusCode != 404 {
		t.Fatalf("expected 404 for non-SSE path, got %d", resp2.StatusCode)
	}
}

func TestAuthorizationFilter_Disabled(t *testing.T) {
	app := fiber.New()
	app.Use(NewAuthorizationFilter(nil, false, "test-policy", "http").Middleware())
	app.Get("/test", func(c *fiber.Ctx) error {
		return c.SendString("ok")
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
	if resp.StatusCode != 200 {
		t.Fatalf("expected 200 when auth disabled, got %d", resp.StatusCode)
	}
}

func TestSizeLimit(t *testing.T) {
	app := fiber.New()
	app.Use(NewEdgeSizeLimitFilter(100, 1000).Middleware())
	app.Post("/test", func(c *fiber.Ctx) error {
		return c.SendString("ok")
	})

	// Use a body that exceeds the limit
	req := http.Request{
		Method: "POST",
		URL:    &url.URL{Path: "/test"},
		Header: http.Header{
			"Content-Type":   []string{"application/json"},
			"Content-Length": []string{"200"},
		},
		Body:       http.NoBody,
		ContentLength: 200,
	}
	_ = req

	// Use fiber's test approach with a body that exceeds the limit
	app2 := fiber.New()
	app2.Use(NewEdgeSizeLimitFilter(100, 1000).Middleware())
	app2.Post("/test", func(c *fiber.Ctx) error {
		return c.SendString("ok")
	})

	// Create request with oversized body using strings.NewReader
	body := strings.Repeat("x", 200)
	req2, _ := http.NewRequest("POST", "http://localhost/test", strings.NewReader(body))
	req2.Header.Set("Content-Type", "application/json")
	req2.Header.Set("Content-Length", "200")
	
	resp, err := app2.Test(req2, -1)
	if err != nil {
		t.Fatalf("test client error: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 413 {
		t.Fatalf("expected 413 for oversized request, got %d", resp.StatusCode)
	}
}

func TestSecureCookie(t *testing.T) {
	app := fiber.New()
	app.Use(NewSecureCookieFilter().Middleware())
	app.Get("/test", func(c *fiber.Ctx) error {
		c.Cookie(&fiber.Cookie{
			Name:  "session",
			Value: "abc123",
			Path:  "/",
		})
		return c.SendString("ok")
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
	if resp.StatusCode != 200 {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
	setCookie := resp.Header.Get("Set-Cookie")
	if setCookie == "" {
		t.Fatal("expected Set-Cookie header")
	}
	t.Logf("Set-Cookie header: %s", setCookie)
}

func stringsContains(s, substr string) bool {
	return strings.Contains(s, substr)
}
