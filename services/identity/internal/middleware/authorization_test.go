package middleware

import (
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
)

type stubExtractor struct {
	id  int64
	err error
}

func (s stubExtractor) ExtractPrincipal(string) (int64, error) { return s.id, s.err }

func TestAuthorizationDisabledPassesThrough(t *testing.T) {
	app := fiber.New()
	f := NewAuthorizationFilter(stubExtractor{}, false, "p", "r")
	app.Use(f.Middleware())
	app.Get("/x", func(c *fiber.Ctx) error { return c.SendString("ok") })

	resp, err := app.Test(httptest.NewRequest("GET", "/x", nil))
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != 200 {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
}

func TestAuthorizationMissingHeader(t *testing.T) {
	app := fiber.New()
	f := NewAuthorizationFilter(stubExtractor{id: 1}, true, "p", "r")
	app.Use(f.Middleware())
	app.Get("/x", func(c *fiber.Ctx) error { return c.SendString("ok") })

	resp, _ := app.Test(httptest.NewRequest("GET", "/x", nil))
	if resp.StatusCode != 401 {
		t.Fatalf("expected 401, got %d", resp.StatusCode)
	}
}

func TestAuthorizationValidToken(t *testing.T) {
	app := fiber.New()
	f := NewAuthorizationFilter(stubExtractor{id: 42}, true, "p", "r")
	app.Use(f.Middleware())
	app.Get("/x", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"principal": c.Locals("principalID")})
	})

	req := httptest.NewRequest("GET", "/x", nil)
	req.Header.Set("Authorization", "Bearer sometoken")
	resp, _ := app.Test(req)
	if resp.StatusCode != 200 {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
}

func TestNewJWTValidatorFromEnvDisabled(t *testing.T) {
	t.Setenv("JWT_PUBLIC_KEY", "")
	t.Setenv("JWT_PUBLIC_KEY_PATH", "")
	if _, ok := NewJWTValidatorFromEnv(); ok {
		t.Fatal("expected auth disabled when no key configured")
	}
}