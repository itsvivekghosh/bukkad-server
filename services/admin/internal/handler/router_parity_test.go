package handler

import (
	"testing"

	"github.com/gofiber/fiber/v2"

	"com.bhukkad/platform-lib/routetest"
)

// buildParityRouter constructs the admin router with nil-backed handlers so
// route registration can be inspected without a database.
func buildParityRouter() *fiber.App {
	return NewRouter(
		nil, // analyticsHandler
		nil, // auditHandler
		nil, // fraudHandler
		nil, // experimentHandler
		nil, // supportHandler
		NewHealthHandler(),
		nil, // adminController
		nil, // adminOpsHandler
		nil, // featureFlagHandler
		nil, // analyticsExportHandler
		nil, // churnAdminHandler
		nil, // dlqManagementHandler
		nil, // disputeHandler
		nil, // adminGrowthHandler
	).App()
}

func TestAdminRoutesRegistered(t *testing.T) {
	app := buildParityRouter()
	routetest.AssertRegistered(t, app, fiber.MethodGet, "/api/v1/admin/audit-trail")
	routetest.AssertRegistered(t, app, fiber.MethodGet, "/api/v1/admin/fraud-alerts")
	routetest.AssertRegistered(t, app, fiber.MethodPost, "/api/v1/admin/fraud/flag")
	routetest.AssertRegistered(t, app, fiber.MethodGet, "/api/v1/admin/restaurants/stats")
	routetest.AssertRegistered(t, app, fiber.MethodGet, "/api/v1/admin/feature-flags")
	routetest.AssertRegistered(t, app, fiber.MethodPost, "/api/v1/admin/feature-flags")
	// New routes
	routetest.AssertRegistered(t, app, fiber.MethodGet, "/api/v1/analytics/export/orders")
	routetest.AssertRegistered(t, app, fiber.MethodGet, "/api/v1/analytics/export/restaurants")
	routetest.AssertRegistered(t, app, fiber.MethodGet, "/api/v1/analytics/export/riders")
	routetest.AssertRegistered(t, app, fiber.MethodGet, "/api/v1/analytics/export/payments")
	routetest.AssertRegistered(t, app, fiber.MethodGet, "/api/v1/admin/churn/high-risk")
	routetest.AssertRegistered(t, app, fiber.MethodPost, "/api/v1/admin/churn/rescore/:userID")
	routetest.AssertRegistered(t, app, fiber.MethodGet, "/api/v1/admin/dlq")
	routetest.AssertRegistered(t, app, fiber.MethodGet, "/api/v1/admin/dlq/count")
	routetest.AssertRegistered(t, app, fiber.MethodPost, "/api/v1/admin/dlq/reprocess")
	routetest.AssertRegistered(t, app, fiber.MethodPost, "/api/v1/admin/dlq/reprocess/batch")
	routetest.AssertRegistered(t, app, fiber.MethodDelete, "/api/v1/admin/dlq/skip")
	routetest.AssertRegistered(t, app, fiber.MethodPost, "/api/v1/customers/orders/:orderID/disputes")
	routetest.AssertRegistered(t, app, fiber.MethodGet, "/api/v1/customers/disputes")
	routetest.AssertRegistered(t, app, fiber.MethodGet, "/api/v1/admin/disputes")
	routetest.AssertRegistered(t, app, fiber.MethodGet, "/api/v1/admin/disputes/:disputeID")
	routetest.AssertRegistered(t, app, fiber.MethodPost, "/api/v1/admin/disputes/:disputeID/resolve")
	routetest.AssertRegistered(t, app, fiber.MethodPost, "/api/v1/admin/disputes/auto-resolve")
	routetest.AssertRegistered(t, app, fiber.MethodGet, "/api/v1/admin/growth/restaurants")
	routetest.AssertRegistered(t, app, fiber.MethodGet, "/api/v1/admin/growth/restaurants/top")
	routetest.AssertRegistered(t, app, fiber.MethodGet, "/api/v1/admin/growth/fraud/summary")
	routetest.AssertRegistered(t, app, fiber.MethodGet, "/api/v1/admin/support/tickets")
	routetest.AssertRegistered(t, app, fiber.MethodPut, "/api/v1/admin/support/tickets/:ticketID/status")
}

func TestNoDuplicateRoutes(t *testing.T) {
	routetest.AssertNoDuplicates(t, buildParityRouter())
}