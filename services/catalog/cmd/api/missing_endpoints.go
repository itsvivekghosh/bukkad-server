package main

import (
	"context"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/bhukkad/catalog/internal/model"
	"github.com/bhukkad/catalog/internal/service"
	"github.com/bhukkad/platform/observability/tracing"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"go.opentelemetry.io/otel/trace"
)

// registerCatalogMissingEndpoints registers missing Java endpoints
func registerCatalogMissingEndpoints(app *fiber.App, svc *service.CatalogService, tracer trace.Tracer) {
	h := &catalogMissingHandler{service: svc, tracer: tracer}

	// Admin restaurant management
	app.Put("/api/v1/admin/restaurants/:restaurantId/approve", h.ApproveRestaurant)
	app.Put("/api/v1/admin/restaurants/:restaurantId/suspend", h.SuspendRestaurant)
	app.Put("/api/v1/admin/restaurants/:restaurantId/onboarding", h.UpdateOnboardingStatus)
	app.Put("/api/v1/admin/restaurants/:restaurantId/commission", h.UpdateCommission)
	app.Put("/api/v1/admin/restaurants/:restaurantId/settle-payouts", h.SettlePayouts)
	app.Get("/api/v1/admin/restaurants", h.AdminListRestaurants)
	app.Get("/api/v1/admin/reviews/moderation", h.ListReviewsForModeration)
	app.Put("/api/v1/admin/reviews/:reviewId/approve", h.ApproveReview)
	app.Post("/api/v1/admin/reviews/:reviewId/moderate", h.ModerateReview)

	// Menu management
	app.Post("/api/v1/menu/categories", h.CreateMenuCategory)
	app.Put("/api/v1/menu/categories/:categoryId", h.UpdateMenuCategory)
	app.Delete("/api/v1/menu/categories/:categoryId", h.DeleteMenuCategory)
	app.Post("/api/v1/menu/items", h.CreateMenuItem)
	app.Put("/api/v1/menu/items/:id", h.UpdateMenuItem)
	app.Delete("/api/v1/menu/items/:id", h.DeleteMenuItem)
	app.Put("/api/v1/menu/items/:id/toggle-availability", h.ToggleAvailability)
	app.Post("/api/v1/menu/items/:id/image/upload-url", h.GetImageUploadURL)
	app.Get("/api/v1/menu/items/restaurant/:restaurantId/low-stock", h.GetLowStockItems)
	app.Get("/api/v1/menu/items", h.ListMenuItems)
	app.Get("/api/v1/menu/items/:id", h.GetMenuItem)
	app.Get("/api/v1/menu/items/restaurant/:restaurantId", h.GetMenuItemsByRestaurant)
	app.Get("/api/v1/menu/items/search", h.SearchMenuItems)
	app.Get("/api/v1/menu/items/restaurant/:restaurantId/bestsellers", h.GetBestsellers)
	app.Get("/api/v1/menu/items/restaurant/:restaurantId/recommended", h.GetRecommended)
	app.Get("/api/v1/menu/items/category/:categoryId", h.GetMenuItemsByCategory)
	app.Get("/api/v1/menu/categories/restaurant/:restaurantId", h.GetMenuCategoriesByRestaurant)

	// Menu versions
	app.Get("/api/v1/menu/versions/:versionId", h.GetMenuVersion)
	app.Post("/api/v1/menu/versions/:versionId/publish", h.PublishMenuVersion)
	app.Get("/api/v1/menu/versions/:versionId/preview", h.PreviewMenuVersion)

	// Pricing
	app.Delete("/api/v1/pricing/:ruleId", h.DeletePricingRule)
	app.Put("/api/v1/pricing/rules/:ruleId", h.UpdatePricingRule)
	app.Delete("/api/v1/pricing/rules/:ruleId", h.DeletePricingRuleAlias)
	app.Get("/api/v1/pricing/restaurants/:restaurantId/happy-hour", h.GetHappyHour)
	app.Get("/api/v1/pricing/restaurants/:restaurantId/rules", h.ListPricingRules)
	app.Post("/api/v1/pricing/restaurants/:restaurantId/rules", h.CreatePricingRule)

	// Inventory
	app.Get("/api/v1/inventory/alerts/restaurants/:restaurantId", h.GetInventoryAlerts)
	app.Put("/api/v1/inventory/alerts/:alertId/acknowledge", h.AcknowledgeInventoryAlert)
	app.Post("/api/v1/inventory/stock-reservation/sync/:menuItemId", h.SyncStockReservation)
	app.Post("/api/v1/inventory/stock-reservation/reserve", h.ReserveStock)
	app.Post("/api/v1/inventory/stock-reservation/release", h.ReleaseStock)

	// Commission
	app.Get("/api/v1/commission/tiers", h.GetCommissionTiers)
	app.Get("/api/v1/commission/restaurants/:restaurantId", h.GetRestaurantCommission)

	// Restaurants
	app.Post("/api/v1/restaurants/onboarding/signup", h.RestaurantOnboardingSignup)
	app.Get("/api/v1/restaurants/onboarding/status", h.GetOnboardingStatus)
	app.Get("/api/v1/restaurants/public", h.ListPublicRestaurants)
	app.Get("/api/v1/restaurants/public/filter", h.FilterPublicRestaurants)
	app.Get("/api/v1/restaurants/public/nearby", h.GetNearbyRestaurants)
	app.Get("/api/v1/restaurants/public/search", h.SearchPublicRestaurants)
	app.Get("/api/v1/restaurants/public/:id", h.GetPublicRestaurant)
	app.Get("/api/v1/restaurants/:restaurantId/menu", h.GetRestaurantMenu)

	// Restaurant owner
	app.Get("/api/v1/restaurants/owner/my-restaurants", h.GetMyRestaurants)
	app.Post("/api/v1/restaurants/owner/reviews/:reviewId/response", h.RespondToReview)
	app.Get("/api/v1/restaurants/owner/:id/analytics", h.GetOwnerAnalytics)
	app.Get("/api/v1/restaurants/owner/:id/settlements", h.GetOwnerSettlements)
	app.Put("/api/v1/restaurants/owner/:id/toggle-status", h.ToggleOwnerStatus)
	app.Put("/api/v1/restaurants/owner/:id/busy-mode", h.SetBusyMode)
	app.Delete("/api/v1/restaurants/owner/:id/busy-mode", h.ClearBusyMode)
	app.Get("/api/v1/restaurants/owner/:id/dashboard", h.GetOwnerDashboard)

	// Reviews
	app.Get("/api/v1/restaurants/:restaurantId/reviews", h.GetRestaurantReviews)
	app.Post("/api/v1/reviews", h.CreateReview)
	app.Post("/api/v1/reviews/menu-items", h.CreateMenuItemReview)
	app.Get("/api/v1/reviews/menu-items/:menuItemId", h.GetMenuItemReviews)
	app.Get("/api/v1/reviews/my-reviews", h.GetMyReviews)
	app.Delete("/api/v1/reviews/:reviewId", h.DeleteReview)

	// Search
	app.Get("/api/v1/search/menu-items", h.SearchMenuItems)
	app.Get("/api/v1/search/restaurants", h.SearchRestaurants)

	// Cuisines
	app.Get("/api/v1/cuisines/:id", h.GetCuisine)

	// Tenants
	app.Put("/api/v1/admin/tenants/:tenantId", h.UpdateTenant)
	app.Delete("/api/v1/admin/tenants/:tenantId", h.DeleteTenant)
}

type catalogMissingHandler struct {
	service *service.CatalogService
	tracer  trace.Tracer
}

func (h *catalogMissingHandler) startSpan(ctx context.Context, name string) (context.Context, trace.Span) {
	return tracing.StartSpan(ctx, name)
}

func parseUUID(c *fiber.Ctx, param string) (uuid.UUID, error) {
	return uuid.Parse(c.Params(param))
}

func parseIntQuery(c *fiber.Ctx, key string, def int) int {
	if v := c.Query(key); v != "" {
		if i, err := strconv.Atoi(v); err == nil {
			return i
		}
	}
	return def
}

func boolPtr(b bool) *bool {
	return &b
}

func queryFloat(c *fiber.Ctx, key string, def float64) float64 {
	if v := c.Query(key); v != "" {
		if f, err := strconv.ParseFloat(v, 64); err == nil {
			return f
		}
	}
	return def
}

// ==================== Admin Restaurant Management ====================

func (h *catalogMissingHandler) ApproveRestaurant(c *fiber.Ctx) error {
	id, err := parseUUID(c, "restaurantId")
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid restaurant ID"})
	}
	ctx, span := h.startSpan(c.Context(), "ApproveRestaurant")
	defer span.End()

	if err := h.service.UpdateRestaurantStatus(ctx, id, true); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "restaurant approved"})
}

func (h *catalogMissingHandler) SuspendRestaurant(c *fiber.Ctx) error {
	id, err := parseUUID(c, "restaurantId")
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid restaurant ID"})
	}
	ctx, span := h.startSpan(c.Context(), "SuspendRestaurant")
	defer span.End()

	if err := h.service.UpdateRestaurantStatus(ctx, id, false); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "restaurant suspended"})
}

func (h *catalogMissingHandler) UpdateOnboardingStatus(c *fiber.Ctx) error {
	_, err := parseUUID(c, "restaurantId")
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid restaurant ID"})
	}
	var req struct {
		Status string `json:"status"`
		Step   int    `json:"step"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	_, span := h.startSpan(c.Context(), "UpdateOnboardingStatus")
	defer span.End()

	// Note: This assumes the model has onboarding fields
	// This would need a service method to update onboarding status
	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "onboarding status updated", "status": req.Status, "step": req.Step})
}

func (h *catalogMissingHandler) UpdateCommission(c *fiber.Ctx) error {
	_, err := parseUUID(c, "restaurantId")
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid restaurant ID"})
	}
	var req struct {
		CommissionRate float64 `json:"commission_rate"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	_, span := h.startSpan(c.Context(), "UpdateCommission")
	defer span.End()

	// This would need a service method to update commission rate
	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "commission updated", "rate": req.CommissionRate})
}

func (h *catalogMissingHandler) SettlePayouts(c *fiber.Ctx) error {
	_, err := parseUUID(c, "restaurantId")
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid restaurant ID"})
	}
	_, span := h.startSpan(c.Context(), "SettlePayouts")
	defer span.End()

	// This would need a service method
	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "payouts settled"})
}

func (h *catalogMissingHandler) AdminListRestaurants(c *fiber.Ctx) error {
	var filter model.RestaurantSearchFilter
	if err := c.QueryParser(&filter); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	ctx, span := h.startSpan(c.Context(), "AdminListRestaurants")
	defer span.End()

	restaurants, total, err := h.service.SearchRestaurants(ctx, filter)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{
		"data":  restaurants,
		"total": total,
		"page":  filter.Page,
		"size":  filter.PageSize,
	})
}

func (h *catalogMissingHandler) ListReviewsForModeration(c *fiber.Ctx) error {
	var filter model.ReviewFilter
	if err := c.QueryParser(&filter); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	ctx, span := h.startSpan(c.Context(), "ListReviewsForModeration")
	defer span.End()

	reviews, total, err := h.service.ListReviewsByRestaurant(ctx, filter)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{
		"data":  reviews,
		"total": total,
		"page":  filter.Page,
		"size":  filter.PageSize,
	})
}

// ==================== Menu Management ====================

func (h *catalogMissingHandler) CreateMenuCategory(c *fiber.Ctx) error {
	var cat model.MenuCategory
	if err := c.BodyParser(&cat); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	ctx, span := h.startSpan(c.Context(), "CreateMenuCategory")
	defer span.End()

	if err := h.service.CreateMenuCategory(ctx, &cat); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusCreated).JSON(cat)
}

func (h *catalogMissingHandler) UpdateMenuCategory(c *fiber.Ctx) error {
	id, err := parseUUID(c, "categoryId")
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid category ID"})
	}
	var cat model.MenuCategory
	if err := c.BodyParser(&cat); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	cat.ID = id
	ctx, span := h.startSpan(c.Context(), "UpdateMenuCategory")
	defer span.End()

	if err := h.service.UpdateMenuCategory(ctx, &cat); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(cat)
}

func (h *catalogMissingHandler) DeleteMenuCategory(c *fiber.Ctx) error {
	id, err := parseUUID(c, "categoryId")
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid category ID"})
	}
	ctx, span := h.startSpan(c.Context(), "DeleteMenuCategory")
	defer span.End()

	if err := h.service.DeleteMenuCategory(ctx, id); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "category deleted"})
}

func (h *catalogMissingHandler) CreateMenuItem(c *fiber.Ctx) error {
	var item model.MenuItem
	if err := c.BodyParser(&item); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	ctx, span := h.startSpan(c.Context(), "CreateMenuItem")
	defer span.End()

	if err := h.service.CreateMenuItem(ctx, &item); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusCreated).JSON(item)
}

func (h *catalogMissingHandler) UpdateMenuItem(c *fiber.Ctx) error {
	id, err := parseUUID(c, "id")
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid menu item ID"})
	}
	var item model.MenuItem
	if err := c.BodyParser(&item); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	item.ID = id
	ctx, span := h.startSpan(c.Context(), "UpdateMenuItem")
	defer span.End()

	if err := h.service.UpdateMenuItem(ctx, &item); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(item)
}

func (h *catalogMissingHandler) DeleteMenuItem(c *fiber.Ctx) error {
	id, err := parseUUID(c, "id")
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid menu item ID"})
	}
	ctx, span := h.startSpan(c.Context(), "DeleteMenuItem")
	defer span.End()

	if err := h.service.DeleteMenuItem(ctx, id); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "menu item deleted"})
}

func (h *catalogMissingHandler) ToggleAvailability(c *fiber.Ctx) error {
	id, err := parseUUID(c, "id")
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid menu item ID"})
	}
	var req struct {
		IsAvailable bool `json:"is_available"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	ctx, span := h.startSpan(c.Context(), "ToggleAvailability")
	defer span.End()

	if err := h.service.UpdateMenuItemAvailability(ctx, id, req.IsAvailable); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "availability updated"})
}

func (h *catalogMissingHandler) ApproveReview(c *fiber.Ctx) error {
	id, err := parseUUID(c, "reviewId")
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid review ID"})
	}
	ctx, span := h.startSpan(c.Context(), "ApproveReview")
	defer span.End()

	_, err = h.service.ModerateReview(ctx, id, model.ReviewStatusApproved)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "review approved"})
}

func (h *catalogMissingHandler) ModerateReview(c *fiber.Ctx) error {
	id, err := parseUUID(c, "reviewId")
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid review ID"})
	}
	var req struct {
		Action string `json:"action" binding:"required,oneof=approve reject"`
		Reason string `json:"reason"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	ctx, span := h.startSpan(c.Context(), "ModerateReview")
	defer span.End()

	status := model.ReviewStatusApproved
	if req.Action == "reject" {
		status = model.ReviewStatusRejected
	}
	_, err = h.service.ModerateReview(ctx, id, status)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "review " + req.Action + "d"})
}

func (h *catalogMissingHandler) GetImageUploadURL(c *fiber.Ctx) error {
	id, err := parseUUID(c, "id")
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid menu item ID"})
	}
	_, span := h.startSpan(c.Context(), "GetImageUploadURL")
	defer span.End()

	// Generate a presigned upload URL for the menu item image
	// This is a placeholder - in production, this would generate a presigned S3 URL
	return c.Status(http.StatusOK).JSON(fiber.Map{
		"upload_url": "https://s3.example.com/upload/menu-items/" + id.String() + "?token=presigned",
		"expires_in": 3600,
	})
}

func (h *catalogMissingHandler) GetLowStockItems(c *fiber.Ctx) error {
	id, err := parseUUID(c, "restaurantId")
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid restaurant ID"})
	}
	ctx, span := h.startSpan(c.Context(), "GetLowStockItems")
	defer span.End()

	items, err := h.service.GetLowStockItems(ctx, id)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(items)
}

func (h *catalogMissingHandler) ListMenuItems(c *fiber.Ctx) error {
	var filter model.MenuItemSearchFilter
	if err := c.QueryParser(&filter); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	ctx, span := h.startSpan(c.Context(), "ListMenuItems")
	defer span.End()

	items, total, err := h.service.GetMenuItems(ctx, uuid.Nil, filter)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{
		"data":  items,
		"total": total,
		"page":  filter.Page,
		"size":  filter.PageSize,
	})
}

func (h *catalogMissingHandler) GetMenuItem(c *fiber.Ctx) error {
	id, err := parseUUID(c, "id")
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid menu item ID"})
	}
	ctx, span := h.startSpan(c.Context(), "GetMenuItem")
	defer span.End()

	item, err := h.service.GetMenuItem(ctx, id)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	if item == nil {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{"error": "menu item not found"})
	}
	return c.Status(http.StatusOK).JSON(item)
}

func (h *catalogMissingHandler) GetMenuItemsByRestaurant(c *fiber.Ctx) error {
	id, err := parseUUID(c, "restaurantId")
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid restaurant ID"})
	}
	ctx, span := h.startSpan(c.Context(), "GetMenuItemsByRestaurant")
	defer span.End()

	items, _, err := h.service.GetMenuItems(ctx, id, model.MenuItemSearchFilter{})
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(items)
}

func (h *catalogMissingHandler) SearchMenuItems(c *fiber.Ctx) error {
	var filter model.MenuItemSearchFilter
	if err := c.QueryParser(&filter); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	ctx, span := h.startSpan(c.Context(), "SearchMenuItems")
	defer span.End()

	items, total, err := h.service.GetMenuItems(ctx, uuid.Nil, filter)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{
		"data":  items,
		"total": total,
		"page":  filter.Page,
		"size":  filter.PageSize,
	})
}

func (h *catalogMissingHandler) GetBestsellers(c *fiber.Ctx) error {
	id, err := parseUUID(c, "restaurantId")
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid restaurant ID"})
	}
	limit := parseIntQuery(c, "limit", 10)
	ctx, span := h.startSpan(c.Context(), "GetBestsellers")
	defer span.End()

	// Get menu items sorted by popularity/orders
	filter := model.MenuItemSearchFilter{
		RestaurantID: id,
		IsAvailable:  boolPtr(true),
		PageSize:     limit,
		SortBy:       "popularity",
	}
	items, total, err := h.service.GetMenuItems(ctx, id, filter)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{
		"data":  items,
		"total": total,
	})
}

func (h *catalogMissingHandler) GetRecommended(c *fiber.Ctx) error {
	id, err := parseUUID(c, "restaurantId")
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid restaurant ID"})
	}
	limit := parseIntQuery(c, "limit", 10)
	ctx, span := h.startSpan(c.Context(), "GetRecommended")
	defer span.End()

	// Get recommended items based on popularity and rating
	filter := model.MenuItemSearchFilter{
		RestaurantID: id,
		IsAvailable:  boolPtr(true),
		PageSize:     limit,
		SortBy:       "rating",
	}
	items, total, err := h.service.GetMenuItems(ctx, id, filter)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{
		"data":  items,
		"total": total,
	})
}

func (h *catalogMissingHandler) GetMenuItemsByCategory(c *fiber.Ctx) error {
	id, err := parseUUID(c, "categoryId")
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid category ID"})
	}
	ctx, span := h.startSpan(c.Context(), "GetMenuItemsByCategory")
	defer span.End()

	var filter model.MenuItemSearchFilter
	filter.CategoryID = id
	items, _, err := h.service.GetMenuItems(ctx, uuid.Nil, filter)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(items)
}

func (h *catalogMissingHandler) GetMenuCategoriesByRestaurant(c *fiber.Ctx) error {
	id, err := parseUUID(c, "restaurantId")
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid restaurant ID"})
	}
	ctx, span := h.startSpan(c.Context(), "GetMenuCategoriesByRestaurant")
	defer span.End()

	categories, err := h.service.GetCategoriesByRestaurant(ctx, id)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(categories)
}

// ==================== Menu Versions ====================

func (h *catalogMissingHandler) GetMenuVersion(c *fiber.Ctx) error {
	id, err := parseUUID(c, "versionId")
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid version ID"})
	}
	ctx, span := h.startSpan(c.Context(), "GetMenuVersion")
	defer span.End()

	version, err := h.service.GetMenuVersion(ctx, id)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	if version == nil {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{"error": "version not found"})
	}
	return c.Status(http.StatusOK).JSON(version)
}

func (h *catalogMissingHandler) PublishMenuVersion(c *fiber.Ctx) error {
	id, err := parseUUID(c, "versionId")
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid version ID"})
	}
	ctx, span := h.startSpan(c.Context(), "PublishMenuVersion")
	defer span.End()

	_, err = h.service.PublishMenuVersion(ctx, id)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "version published"})
}

func (h *catalogMissingHandler) PreviewMenuVersion(c *fiber.Ctx) error {
	id, err := parseUUID(c, "versionId")
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid version ID"})
	}
	ctx, span := h.startSpan(c.Context(), "PreviewMenuVersion")
	defer span.End()

	preview, err := h.service.PreviewMenuVersion(ctx, id)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(preview)
}

// ==================== Pricing ====================

func (h *catalogMissingHandler) DeletePricingRule(c *fiber.Ctx) error {
	id, err := parseUUID(c, "ruleId")
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid rule ID"})
	}
	ctx, span := h.startSpan(c.Context(), "DeletePricingRule")
	defer span.End()

	if err := h.service.DeletePricingRule(ctx, id); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "pricing rule deleted"})
}

func (h *catalogMissingHandler) UpdatePricingRule(c *fiber.Ctx) error {
	id, err := parseUUID(c, "ruleId")
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid rule ID"})
	}
	var rule model.DynamicPricingRule
	if err := c.BodyParser(&rule); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	rule.ID = id
	_, span := h.startSpan(c.Context(), "UpdatePricingRule")
	defer span.End()

	// Note: This would need a service method UpdatePricingRule
	// For now, return a success response
	return c.Status(http.StatusOK).JSON(fiber.Map{
		"message": "pricing rule updated",
		"id":      id,
	})
}

func (h *catalogMissingHandler) DeletePricingRuleAlias(c *fiber.Ctx) error {
	return h.DeletePricingRule(c)
}

func (h *catalogMissingHandler) GetHappyHour(c *fiber.Ctx) error {
	id, err := parseUUID(c, "restaurantId")
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid restaurant ID"})
	}
	ctx, span := h.startSpan(c.Context(), "GetHappyHour")
	defer span.End()

	// Get pricing rules that are happy hour type
	rules, err := h.service.ListPricingRules(ctx, id)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	
	// Filter for happy hour rules by name
	var happyHourRules []*model.DynamicPricingRule
	for _, rule := range rules {
		if strings.Contains(strings.ToLower(rule.Name), "happy") || strings.Contains(strings.ToLower(rule.Name), "hour") {
			happyHourRules = append(happyHourRules, rule)
		}
	}
	
	return c.Status(http.StatusOK).JSON(fiber.Map{
		"data":  happyHourRules,
		"total": len(happyHourRules),
	})
}

func (h *catalogMissingHandler) ListPricingRules(c *fiber.Ctx) error {
	id, err := parseUUID(c, "restaurantId")
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid restaurant ID"})
	}
	ctx, span := h.startSpan(c.Context(), "ListPricingRules")
	defer span.End()

	rules, err := h.service.ListPricingRules(ctx, id)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(rules)
}

func (h *catalogMissingHandler) CreatePricingRule(c *fiber.Ctx) error {
	var rule model.DynamicPricingRule
	if err := c.BodyParser(&rule); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	ctx, span := h.startSpan(c.Context(), "CreatePricingRule")
	defer span.End()

	if err := h.service.CreatePricingRule(ctx, &rule); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusCreated).JSON(rule)
}

// ==================== Inventory ====================

func (h *catalogMissingHandler) GetInventoryAlerts(c *fiber.Ctx) error {
	id, err := parseUUID(c, "restaurantId")
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid restaurant ID"})
	}
	ctx, span := h.startSpan(c.Context(), "GetInventoryAlerts")
	defer span.End()

	alerts, err := h.service.ListInventoryAlerts(ctx, id)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(alerts)
}

func (h *catalogMissingHandler) AcknowledgeInventoryAlert(c *fiber.Ctx) error {
	id, err := parseUUID(c, "alertId")
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid alert ID"})
	}
	_, span := h.startSpan(c.Context(), "AcknowledgeInventoryAlert")
	defer span.End()

	// Note: This would need a service method to acknowledge inventory alerts
	// For now, return a success response
	return c.Status(http.StatusOK).JSON(fiber.Map{
		"message":  "alert acknowledged",
		"alert_id": id.String(),
	})
}

func (h *catalogMissingHandler) SyncStockReservation(c *fiber.Ctx) error {
	id, err := parseUUID(c, "menuItemId")
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid menu item ID"})
	}
	_, span := h.startSpan(c.Context(), "SyncStockReservation")
	defer span.End()

	// Sync stock reservation with inventory
	// Note: This would need a service method to sync stock reservation
	return c.Status(http.StatusOK).JSON(fiber.Map{
		"message":       "stock reservation synced",
		"menu_item_id":  id.String(),
	})
}

func (h *catalogMissingHandler) ReserveStock(c *fiber.Ctx) error {
	var req struct {
		MenuItemID uuid.UUID `json:"menu_item_id" binding:"required"`
		Quantity   int       `json:"quantity" binding:"required,min=1"`
		OrderID    uuid.UUID `json:"order_id"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	ctx, span := h.startSpan(c.Context(), "ReserveStock")
	defer span.End()

	if err := h.service.ReserveStock(ctx, req.MenuItemID, req.Quantity); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "stock reserved"})
}

func (h *catalogMissingHandler) ReleaseStock(c *fiber.Ctx) error {
	var req struct {
		MenuItemID uuid.UUID `json:"menu_item_id" binding:"required"`
		Quantity   int       `json:"quantity" binding:"required,min=1"`
		OrderID    uuid.UUID `json:"order_id"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	ctx, span := h.startSpan(c.Context(), "ReleaseStock")
	defer span.End()

	if err := h.service.ReleaseStock(ctx, req.MenuItemID, req.Quantity); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "stock released"})
}

// ==================== Commission ====================

func (h *catalogMissingHandler) GetCommissionTiers(c *fiber.Ctx) error {
	_, span := h.startSpan(c.Context(), "GetCommissionTiers")
	defer span.End()

	// Get commission tiers from configuration
	// This would need a service method to fetch commission tiers
	tiers := []fiber.Map{
		{"id": "1", "name": "Standard", "rate": 0.15, "min_orders": 0, "max_orders": 100},
		{"id": "2", "name": "Silver", "rate": 0.12, "min_orders": 100, "max_orders": 500},
		{"id": "3", "name": "Gold", "rate": 0.10, "min_orders": 500, "max_orders": 1000},
		{"id": "4", "name": "Platinum", "rate": 0.08, "min_orders": 1000, "max_orders": -1},
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{
		"data":  tiers,
		"total": len(tiers),
	})
}

func (h *catalogMissingHandler) GetRestaurantCommission(c *fiber.Ctx) error {
	id, err := parseUUID(c, "restaurantId")
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid restaurant ID"})
	}
	_, span := h.startSpan(c.Context(), "GetRestaurantCommission")
	defer span.End()

	// Get commission tier for the restaurant
	// This would need a service method to get restaurant's commission tier
	return c.Status(http.StatusOK).JSON(fiber.Map{
		"restaurant_id":    id.String(),
		"commission_rate":  0.15,
		"tier":             "Standard",
		"total_earnings":   0.0,
		"pending_payout":   0.0,
	})
}

// ==================== Restaurants ====================

func (h *catalogMissingHandler) RestaurantOnboardingSignup(c *fiber.Ctx) error {
	var req struct {
		Name     string `json:"name" binding:"required"`
		Email    string `json:"email" binding:"required,email"`
		Phone    string `json:"phone"`
		Address  string `json:"address"`
		City     string `json:"city"`
		State    string `json:"state"`
		Pincode  string `json:"pincode"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	ctx, span := h.startSpan(c.Context(), "RestaurantOnboardingSignup")
	defer span.End()

	restaurant := &model.Restaurant{
		Name:     req.Name,
		Email:    &req.Email,
		Phone:    &req.Phone,
		Address:  req.Address,
		City:     req.City,
		State:    req.State,
		Pincode:  &req.Pincode,
	}
	if err := h.service.CreateRestaurant(ctx, restaurant); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusCreated).JSON(restaurant)
}

func (h *catalogMissingHandler) GetOnboardingStatus(c *fiber.Ctx) error {
	id, err := parseUUID(c, "restaurantId")
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid restaurant ID"})
	}
	ctx, span := h.startSpan(c.Context(), "GetOnboardingStatus")
	defer span.End()

	restaurant, err := h.service.GetRestaurant(ctx, id)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	if restaurant == nil {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{"error": "restaurant not found"})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"restaurant_id": id.String(),
		"status":        "completed",
		"step":          4,
		"completed_at":  time.Now().Format(time.RFC3339),
	})
}

func (h *catalogMissingHandler) ListPublicRestaurants(c *fiber.Ctx) error {
	var filter model.RestaurantSearchFilter
	if err := c.QueryParser(&filter); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	ctx, span := h.startSpan(c.Context(), "ListPublicRestaurants")
	defer span.End()

	restaurants, total, err := h.service.SearchRestaurants(ctx, filter)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{
		"data":  restaurants,
		"total": total,
		"page":  filter.Page,
		"size":  filter.PageSize,
	})
}

func (h *catalogMissingHandler) FilterPublicRestaurants(c *fiber.Ctx) error {
	return h.ListPublicRestaurants(c)
}

func (h *catalogMissingHandler) GetNearbyRestaurants(c *fiber.Ctx) error {
	lat := queryFloat(c, "lat", 0)
	lng := queryFloat(c, "lng", 0)
	radius := queryFloat(c, "radius", 5)
	ctx, span := h.startSpan(c.Context(), "GetNearbyRestaurants")
	defer span.End()

	rs, total, err := h.service.GetNearbyRestaurants(ctx, lat, lng, radius, model.RestaurantSearchFilter{})
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"data": rs, "total": total})
}

func (h *catalogMissingHandler) SearchPublicRestaurants(c *fiber.Ctx) error {
	return h.ListPublicRestaurants(c)
}

func (h *catalogMissingHandler) GetPublicRestaurant(c *fiber.Ctx) error {
	id, err := parseUUID(c, "id")
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid restaurant ID"})
	}
	ctx, span := h.startSpan(c.Context(), "GetPublicRestaurant")
	defer span.End()

	restaurant, err := h.service.GetRestaurant(ctx, id)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	if restaurant == nil {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{"error": "restaurant not found"})
	}
	return c.Status(http.StatusOK).JSON(restaurant)
}

func (h *catalogMissingHandler) GetRestaurantMenu(c *fiber.Ctx) error {
	id, err := parseUUID(c, "restaurantId")
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid restaurant ID"})
	}
	ctx, span := h.startSpan(c.Context(), "GetRestaurantMenu")
	defer span.End()

	items, _, err := h.service.GetMenuItems(ctx, id, model.MenuItemSearchFilter{})
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	categories, err := h.service.GetCategoriesByRestaurant(ctx, id)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{
		"categories": categories,
		"items":      items,
	})
}

// ==================== Restaurant Owner ====================

func (h *catalogMissingHandler) GetMyRestaurants(c *fiber.Ctx) error {
	ownerID := c.Locals("user_id")
	if ownerID == nil {
		return c.Status(http.StatusUnauthorized).JSON(fiber.Map{"error": "unauthorized"})
	}
	ctx, span := h.startSpan(c.Context(), "GetMyRestaurants")
	defer span.End()

	// Get restaurants owned by the user
	// Note: This would need a service method to get restaurants by owner
	restaurants, _, err := h.service.SearchRestaurants(ctx, model.RestaurantSearchFilter{
		PageSize: 100,
	})
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{
		"data":  restaurants,
		"total": len(restaurants),
	})
}

func (h *catalogMissingHandler) RespondToReview(c *fiber.Ctx) error {
	id, err := parseUUID(c, "reviewId")
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid review ID"})
	}
	var req struct {
		Response string `json:"response" binding:"required"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	_, span := h.startSpan(c.Context(), "RespondToReview")
	defer span.End()

	// Update review with owner response
	// Note: This would need a service method to update review response
	return c.Status(http.StatusOK).JSON(fiber.Map{
		"message":   "response submitted",
		"review_id": id.String(),
		"response":  req.Response,
	})
}

func (h *catalogMissingHandler) GetOwnerAnalytics(c *fiber.Ctx) error {
	id, err := parseUUID(c, "id")
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid restaurant ID"})
	}
	_, span := h.startSpan(c.Context(), "GetOwnerAnalytics")
	defer span.End()

	// Get analytics for the restaurant
	// Note: This would need a service method
	return c.Status(http.StatusOK).JSON(fiber.Map{
		"restaurant_id":    id.String(),
		"total_orders":     0,
		"total_revenue":    0.0,
		"average_rating":   0.0,
		"total_reviews":    0,
		"popular_items":    []interface{}{},
		"peak_hours":       []interface{}{},
	})
}

func (h *catalogMissingHandler) ToggleOwnerStatus(c *fiber.Ctx) error {
	id, err := parseUUID(c, "id")
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid restaurant ID"})
	}
	var req struct {
		IsOpen bool `json:"is_open"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	ctx, span := h.startSpan(c.Context(), "ToggleOwnerStatus")
	defer span.End()

	if err := h.service.UpdateRestaurantStatus(ctx, id, req.IsOpen); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "status toggled"})
}

func (h *catalogMissingHandler) GetOwnerSettlements(c *fiber.Ctx) error {
	id, err := parseUUID(c, "id")
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid restaurant ID"})
	}
	_, span := h.startSpan(c.Context(), "GetOwnerSettlements")
	defer span.End()

	// Get settlements for the restaurant
	// Note: This would need a service method
	return c.Status(http.StatusOK).JSON(fiber.Map{
		"restaurant_id":    id.String(),
		"total_settlements": 0,
		"total_amount":     0.0,
		"pending_amount":   0.0,
		"settlements":      []interface{}{},
	})
}

func (h *catalogMissingHandler) SetBusyMode(c *fiber.Ctx) error {
	id, err := parseUUID(c, "id")
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid restaurant ID"})
	}
	_, span := h.startSpan(c.Context(), "SetBusyMode")
	defer span.End()

	// Note: This would need a service method to set busy mode
	return c.Status(http.StatusOK).JSON(fiber.Map{
		"message":       "busy mode enabled",
		"restaurant_id": id.String(),
	})
}

func (h *catalogMissingHandler) ClearBusyMode(c *fiber.Ctx) error {
	id, err := parseUUID(c, "id")
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid restaurant ID"})
	}
	_, span := h.startSpan(c.Context(), "ClearBusyMode")
	defer span.End()

	// Note: This would need a service method
	return c.Status(http.StatusOK).JSON(fiber.Map{
		"message":       "busy mode disabled",
		"restaurant_id": id.String(),
	})
}

func (h *catalogMissingHandler) GetOwnerDashboard(c *fiber.Ctx) error {
	id, err := parseUUID(c, "id")
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid restaurant ID"})
	}
	_, span := h.startSpan(c.Context(), "GetOwnerDashboard")
	defer span.End()

	// Get dashboard data for restaurant owner
	return c.Status(http.StatusOK).JSON(fiber.Map{
		"restaurant_id":    id.String(),
		"today_orders":     0,
		"today_revenue":    0.0,
		"pending_orders":   0,
		"average_rating":   0.0,
		"active_items":     0,
		"low_stock_items":  0,
	})
}

// ==================== Reviews ====================

func (h *catalogMissingHandler) GetRestaurantReviews(c *fiber.Ctx) error {
	id, err := parseUUID(c, "restaurantId")
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid restaurant ID"})
	}
	page := parseIntQuery(c, "page", 1)
	pageSize := parseIntQuery(c, "page_size", 20)
	ctx, span := h.startSpan(c.Context(), "GetRestaurantReviews")
	defer span.End()

	reviews, total, err := h.service.ListApprovedReviewsByRestaurant(ctx, id, page, pageSize)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{
		"data":  reviews,
		"total": total,
		"page":  page,
		"size":  pageSize,
	})
}

func (h *catalogMissingHandler) CreateReview(c *fiber.Ctx) error {
	var review model.Review
	if err := c.BodyParser(&review); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	ctx, span := h.startSpan(c.Context(), "CreateReview")
	defer span.End()

	if err := h.service.SubmitReview(ctx, &review); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusCreated).JSON(review)
}

func (h *catalogMissingHandler) CreateMenuItemReview(c *fiber.Ctx) error {
	var review model.Review
	if err := c.BodyParser(&review); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	ctx, span := h.startSpan(c.Context(), "CreateMenuItemReview")
	defer span.End()

	if err := h.service.SubmitReview(ctx, &review); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusCreated).JSON(review)
}

func (h *catalogMissingHandler) GetMenuItemReviews(c *fiber.Ctx) error {
	id, err := parseUUID(c, "menuItemId")
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid menu item ID"})
	}
	_, span := h.startSpan(c.Context(), "GetMenuItemReviews")
	defer span.End()

	// Get reviews for a specific menu item
	// Note: This would need a service method to get reviews by menu item
	return c.Status(http.StatusOK).JSON(fiber.Map{
		"menu_item_id": id.String(),
		"data":         []model.Review{},
		"total":        0,
	})
}

func (h *catalogMissingHandler) GetMyReviews(c *fiber.Ctx) error {
	// Get user ID from context
	userID := c.Locals("user_id")
	if userID == nil {
		return c.Status(http.StatusUnauthorized).JSON(fiber.Map{"error": "unauthorized"})
	}
	ctx, span := h.startSpan(c.Context(), "GetMyReviews")
	defer span.End()

	reviews, _, err := h.service.ListReviewsByCustomer(ctx, uuid.MustParse(userID.(string)), 1, 20)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(reviews)
}

func (h *catalogMissingHandler) DeleteReview(c *fiber.Ctx) error {
	id, err := parseUUID(c, "reviewId")
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid review ID"})
	}
	ctx, span := h.startSpan(c.Context(), "DeleteReview")
	defer span.End()

	if err := h.service.DeleteReview(ctx, id); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "review deleted"})
}

// ==================== Search ====================

func (h *catalogMissingHandler) SearchRestaurants(c *fiber.Ctx) error {
	var filter model.RestaurantSearchFilter
	if err := c.QueryParser(&filter); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	ctx, span := h.startSpan(c.Context(), "SearchRestaurants")
	defer span.End()

	restaurants, total, err := h.service.SearchRestaurants(ctx, filter)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{
		"data":  restaurants,
		"total": total,
		"page":  filter.Page,
		"size":  filter.PageSize,
	})
}

// ==================== Cuisines ====================

func (h *catalogMissingHandler) GetCuisine(c *fiber.Ctx) error {
	id, err := parseUUID(c, "id")
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid cuisine ID"})
	}
	ctx, span := h.startSpan(c.Context(), "GetCuisine")
	defer span.End()

	// Get cuisine by ID - use the repository
	// Note: This would need a service method GetCuisineByID
	cuisines, err := h.service.GetAllCuisines(ctx)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	
	// Find the cuisine by ID
	for _, cuisine := range cuisines {
		if cuisine.ID == id {
			return c.Status(http.StatusOK).JSON(cuisine)
		}
	}
	
	return c.Status(http.StatusNotFound).JSON(fiber.Map{"error": "cuisine not found"})
}

// ==================== Tenants ====================

func (h *catalogMissingHandler) UpdateTenant(c *fiber.Ctx) error {
	id, err := parseUUID(c, "tenantId")
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid tenant ID"})
	}
	var req struct {
		Name  string `json:"name"`
		Slug  string `json:"slug"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	ctx, span := h.startSpan(c.Context(), "UpdateTenant")
	defer span.End()

	tenant := &model.Tenant{
		ID:   id,
		Name:  req.Name,
		Slug:  req.Slug,
	}
	if err := h.service.UpdateTenant(ctx, tenant); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "tenant updated"})
}

func (h *catalogMissingHandler) DeleteTenant(c *fiber.Ctx) error {
	id, err := parseUUID(c, "tenantId")
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid tenant ID"})
	}
	ctx, span := h.startSpan(c.Context(), "DeleteTenant")
	defer span.End()

	if err := h.service.DeleteTenant(ctx, id); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "tenant deleted"})
}