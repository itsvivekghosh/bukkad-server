package handler

import (
	"testing"

	"github.com/gofiber/fiber/v2"

	"com.bhukkad/platform-lib/routetest"
)

// buildParityRouter constructs the full identity router with nil-backed handlers
// so route registration can be inspected without a database.
func buildParityRouter() *fiber.App {
	return NewRouter(
		nil, // authHandler
		nil, // customerHandler
		nil, // referralHandler
		nil, // deviceTokenHandler
		nil, // apiKeyHandler
		nil, // fraudAuditHandler
		nil, // tenantMembershipHandler
		NewHealthHandler(),
		nil, // adminUserHandler
		nil, // affiliateHandler
		nil, // complianceHandler
		nil, // customerAccountHandler
		nil, // customerSelfHandler
		nil, // jwksHandler
		nil, // keyRotationHandler
		nil, // platformHandler
		nil, // tenantHandler
		nil, // authMiddleware
	).App()
}

func routeIndex(app *fiber.App, method, path string) int {
	for i, r := range app.GetRoutes() {
		if r.Method == method && r.Path == path {
			return i
		}
	}
	return -1
}

// TestCustomerSelfRoutesRegistered verifies the CustomerSelfController parity
// endpoints (profile-adjacent address CRUD + referral) are wired.
func TestCustomerSelfRoutesRegistered(t *testing.T) {
	app := buildParityRouter()

	required := []struct{ method, path string }{
		{fiber.MethodGet, "/api/v1/customers/me/addresses"},
		{fiber.MethodPost, "/api/v1/customers/me/addresses"},
		{fiber.MethodPut, "/api/v1/customers/me/addresses/:id"},
		{fiber.MethodPut, "/api/v1/customers/me/addresses/:id/set-default"},
		{fiber.MethodDelete, "/api/v1/customers/me/addresses/:id"},
		{fiber.MethodGet, "/api/v1/customers/me/referral"},
	}
	for _, r := range required {
		if routeIndex(app, r.method, r.path) < 0 {
			t.Errorf("route not registered: %s %s", r.method, r.path)
		}
	}
}

// TestSetDefaultRouteBeforeParamRoute ensures "/set-default" is not shadowed by
// the "/:id" param route.
func TestSetDefaultRouteBeforeParamRoute(t *testing.T) {
	app := buildParityRouter()

	staticIdx := routeIndex(app, fiber.MethodPut, "/api/v1/customers/me/addresses/:id/set-default")
	paramIdx := routeIndex(app, fiber.MethodPut, "/api/v1/customers/me/addresses/:id")
	if staticIdx < 0 || paramIdx < 0 {
		t.Fatalf("routes missing: static=%d param=%d", staticIdx, paramIdx)
	}
	if staticIdx > paramIdx {
		t.Fatalf("set-default route (idx %d) must precede :id route (idx %d)", staticIdx, paramIdx)
	}
}
// TestNoDuplicateRoutes ensures no (method, path) pair is registered twice.
func TestNoDuplicateRoutes(t *testing.T) {
	routetest.AssertNoDuplicates(t, buildParityRouter())
}
