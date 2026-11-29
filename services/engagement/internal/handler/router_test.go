package handler

import (
	"testing"

	"github.com/gofiber/fiber/v2"
)

// buildTestRouter constructs the engagement router with nil-backed handlers so
// route registration order can be inspected without a database.
func buildTestRouter() *fiber.App {
	return NewRouter(
		NewSocialHandler(nil),
		NewNotificationHandler(nil),
		NewGrowthHandler(nil),
		NewReferralHandler(nil),
		NewSurveyHandler(nil),
		NewFraudHandler(nil),
		NewChatHandler(nil),
		NewSupportHandler(nil),
		NewHealthHandler(),
		NewLoyaltyHandler(nil),
		NewChatSessionHandler(nil),
		NewAffiliateHandler(nil),
		NewFraudDetectionHandler(nil),
		NewSupportChatHandler(nil),
		NewOrderLiveHandler(nil),
		NewSupportBotHandler(nil),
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

// TestStaticRoutesRegisteredBeforeParamRoutes guards against Fiber's
// first-match-wins routing shadowing static paths with a param route.
func TestStaticRoutesRegisteredBeforeParamRoutes(t *testing.T) {
	app := buildTestRouter()

	cases := []struct {
		name       string
		staticPath string
		paramPath  string
	}{
		{"loyalty/reconcile", "/api/v1/loyalty/reconcile", "/api/v1/loyalty/:customerID"},
		{"loyalty/me", "/api/v1/loyalty/me", "/api/v1/loyalty/:customerID"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			staticIdx := routeIndex(app, fiber.MethodGet, tc.staticPath)
			if staticIdx < 0 {
				t.Fatalf("static route %s not registered", tc.staticPath)
			}
			paramIdx := routeIndex(app, fiber.MethodGet, tc.paramPath)
			if paramIdx < 0 {
				t.Fatalf("param route %s not registered", tc.paramPath)
			}
			if staticIdx > paramIdx {
				t.Fatalf("static route %s (idx %d) must be registered before param route %s (idx %d); otherwise it is shadowed",
					tc.staticPath, staticIdx, tc.paramPath, paramIdx)
			}
		})
	}
}

// TestNoDuplicateRoutes ensures a (method, path) pair is registered at most once.
func TestNoDuplicateRoutes(t *testing.T) {
	app := buildTestRouter()

	seen := make(map[string]int)
	for _, r := range app.GetRoutes() {
		key := r.Method + " " + r.Path
		seen[key]++
		if seen[key] > 1 {
			t.Errorf("duplicate route registered: %s", key)
		}
	}
}

// TestNewRoutesRegistered verifies the newly added routes are registered.
func TestNewRoutesRegistered(t *testing.T) {
	app := buildTestRouter()

	newRoutes := []struct {
		method string
		path   string
	}{
		{fiber.MethodGet, "/api/v1/loyalty/me"},
		{fiber.MethodGet, "/api/v1/fraud/stats"},
	}

	for _, r := range newRoutes {
		if routeIndex(app, r.method, r.path) < 0 {
			t.Errorf("new route not registered: %s %s", r.method, r.path)
		}
	}
}