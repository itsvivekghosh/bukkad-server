package handler

import (
	"testing"

	"github.com/gofiber/fiber/v2"
)

// buildTestRouter constructs the catalog router with nil-backed handlers. The
// handlers only store their service pointers, so they are safe to build without
// a database; these tests inspect route registration order, not handler output.
func buildTestRouter() *fiber.App {
	return NewRouter(
		NewHealthHandler(),
		NewCuisineHandler(nil),
		NewMenuCategoryHandler(nil),
		NewReviewHandler(nil),
		NewRestaurantHandler(nil, nil, nil),
		NewMenuItemHandler(nil),
		NewMenuVersionHandler(nil),
		NewPromotionCampaignHandler(nil),
		NewInventoryAlertHandler(nil),
		NewDynamicPricingHandler(nil),
		NewExperimentExposureHandler(nil),
		NewCampaignUsageHandler(nil),
		NewMenuItemRatingHandler(nil),
		NewSearchHandler(nil, nil),
		NewPromoBannerHandler(nil),
		NewSearchRecoHandler(nil, nil),
		NewMenuOpsHandler(nil, nil),
		NewPublicBrowseHandler(nil, nil),
		NewAdminRestaurantHandler(nil, nil),
		NewPromotionEvaluateHandler(nil),
		NewCommissionHandler(nil),
		NewOnboardingHandler(nil),
		NewCatalogTenantHandler(),
		NewInternalRestaurantHandler(nil),
	).App()
}

// routeIndex returns the registration index of the first route matching the
// given method and path, or -1 if not found.
func routeIndex(app *fiber.App, method, path string) int {
	for i, r := range app.GetRoutes() {
		if r.Method == method && r.Path == path {
			return i
		}
	}
	return -1
}

// TestStaticRoutesRegisteredBeforeParamRoutes guards against Fiber's
// first-match-wins routing shadowing static single-segment paths with "/:id".
func TestStaticRoutesRegisteredBeforeParamRoutes(t *testing.T) {
	app := buildTestRouter()

	cases := []struct {
		name       string
		staticPath string
		paramPath  string
	}{
		{"restaurants/search", "/api/v1/restaurants/search", "/api/v1/restaurants/:id"},
		{"restaurants/active-open", "/api/v1/restaurants/active-open", "/api/v1/restaurants/:id"},
		{"promotion-campaigns/active", "/api/v1/promotion-campaigns/active", "/api/v1/promotion-campaigns/:id"},
		{"inventory-alerts/active", "/api/v1/inventory-alerts/active", "/api/v1/inventory-alerts/:id"},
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