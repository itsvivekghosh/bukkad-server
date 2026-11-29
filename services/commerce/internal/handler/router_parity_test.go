package handler

import (
	"testing"

	"github.com/gofiber/fiber/v2"

	"com.bhukkad/platform-lib/routetest"
)

// buildParityRouter constructs the commerce router with nil-backed handlers so
// route registration can be inspected without a database.
func buildParityRouter() *fiber.App {
	return NewRouter(
		nil, // orderHandler
		nil, // paymentHandler
		nil, // walletHandler
		nil, // deliveryHandler
		NewHealthHandler(),
		nil, // cartHandler
		nil, // subscriptionHandler
		nil, // giftCardHandler
		nil, // groupOrderHandler
		nil, // dunningHandler
		nil, // settlementHandler
		nil, // couponHandler
		nil, // customerOrderHandler
	).App()
}

func TestOrderRoutesRegistered(t *testing.T) {
	app := buildParityRouter()
	routetest.AssertRegistered(t, app, fiber.MethodPost, "/api/v1/orders")
	routetest.AssertRegistered(t, app, fiber.MethodGet, "/api/v1/orders/:id")
	routetest.AssertRegistered(t, app, fiber.MethodGet, "/api/v1/orders/customer/:customerID")
	routetest.AssertRegistered(t, app, fiber.MethodPatch, "/api/v1/orders/:id/status")
	routetest.AssertRegistered(t, app, fiber.MethodPost, "/api/v1/orders/:id/cancel")
}

func TestNoDuplicateRoutes(t *testing.T) {
	routetest.AssertNoDuplicates(t, buildParityRouter())
}