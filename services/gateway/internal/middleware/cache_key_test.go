package middleware

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"
)

func cacheKeyFor(t *testing.T, target string) string {
	t.Helper()
	app := fiber.New()
	var got string
	app.Get("/api/v1/restaurants", func(c *fiber.Ctx) error {
		got = defaultCacheKeyGenerator(c)
		return c.SendString("ok")
	})
	req := httptest.NewRequest(http.MethodGet, target, nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test: %v", err)
	}
	_, _ = io.Copy(io.Discard, resp.Body)
	return got
}

func TestDefaultCacheKeyGeneratorIncludesQuery(t *testing.T) {
	k1 := cacheKeyFor(t, "/api/v1/restaurants?page=1&size=20")
	k2 := cacheKeyFor(t, "/api/v1/restaurants?page=2&size=20")
	if k1 == k2 {
		t.Fatalf("cache keys collide across query strings: %q", k1)
	}
	if !strings.Contains(k1, "page=1") {
		t.Fatalf("cache key missing query: %q", k1)
	}
}

func TestDefaultCacheKeyGeneratorCanonicalOrder(t *testing.T) {
	k1 := cacheKeyFor(t, "/api/v1/search?b=2&a=1")
	k2 := cacheKeyFor(t, "/api/v1/search?a=1&b=2")
	if k1 != k2 {
		t.Fatalf("expected canonical query keys equal, got %q vs %q", k1, k2)
	}
}
