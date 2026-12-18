package middleware

import (
	"crypto/subtle"
	"net/http"
	"strings"

	"github.com/gofiber/fiber/v2"
)

// CSRFMiddleware provides double-submit-cookie CSRF protection for
// cookie-authenticated, state-changing requests. Bearer-token API clients
// are exempt (CSRF requires ambient cookie credentials). Safe methods
// (GET/HEAD/OPTIONS) always pass. Enable per-service; the gateway is the
// primary enforcement point.
func CSRFMiddleware() fiber.Handler {
	return func(c *fiber.Ctx) error {
		switch c.Method() {
		case http.MethodGet, http.MethodHead, http.MethodOptions:
			return c.Next()
		}
		authHeader := c.Get("Authorization")
		if strings.HasPrefix(authHeader, "Bearer ") {
			return c.Next()
		}
		// No cookies at all => no ambient credentials to abuse, so CSRF
		// cannot apply. Without this exemption every anonymous
		// state-changing call (e.g. gateway login/register) is rejected.
		if c.Get("Cookie") == "" {
			return c.Next()
		}
		csrfToken := c.Get("X-CSRF-Token")
		cookieToken := string(c.Request().Header.Cookie("csrf_token"))
		if csrfToken == "" || cookieToken == "" || subtle.ConstantTimeCompare([]byte(csrfToken), []byte(cookieToken)) != 1 {
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
				"error":   "CSRF_TOKEN_MISMATCH",
				"message": "CSRF token mismatch",
			})
		}
		return c.Next()
	}
}
