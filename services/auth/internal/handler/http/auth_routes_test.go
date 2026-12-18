package http

import (
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/assert"
)

// Regression: RegisterRoutes must mount handlers on BOTH the legacy /auth
// prefix and the canonical /api/v1/auth prefix.
func TestRegisterRoutes_DualMount(t *testing.T) {
	app := fiber.New()
	h := &AuthHandler{}
	h.RegisterRoutes(app)

	found := map[string]bool{}
	for _, routes := range app.Stack() {
		for _, r := range routes {
			found[r.Method+" "+r.Path] = true
		}
	}
	for _, want := range []string{
		"POST /auth/register", "POST /api/v1/auth/register",
		"POST /auth/login", "POST /api/v1/auth/login",
		"GET /auth/encryption-key", "GET /api/v1/auth/encryption-key",
		"POST /auth/forgot-password", "POST /api/v1/auth/forgot-password",
		"POST /auth/complete-profile", "POST /api/v1/auth/complete-profile",
	} {
		assert.True(t, found[want], "missing route %s", want)
	}
}
