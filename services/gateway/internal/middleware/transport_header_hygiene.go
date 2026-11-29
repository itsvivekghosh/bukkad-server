package middleware

import (
	"strings"

	"github.com/gofiber/fiber/v2"
)

// TransportHeaderHygieneFilter cleans transport headers on requests and responses.
type TransportHeaderHygieneFilter struct{}

// NewTransportHeaderHygieneFilter creates a new TransportHeaderHygieneFilter.
func NewTransportHeaderHygieneFilter() *TransportHeaderHygieneFilter {
	return &TransportHeaderHygieneFilter{}
}

// Middleware returns the Fiber handler for transport header hygiene.
func (f *TransportHeaderHygieneFilter) Middleware() fiber.Handler {
	return func(c *fiber.Ctx) error {
		// Request direction: remove Proxy-Connection and non-trailers TE
		c.Request().Header.Del("Proxy-Connection")
		te := c.Get("TE")
		if te != "" && strings.ToLower(strings.TrimSpace(te)) != "trailers" {
			c.Request().Header.Del("TE")
		}

		err := c.Next()
		if err != nil {
			return err
		}

		return nil
	}
}
