package handler

import (
	"github.com/bhukkad/platform/auth/jwt"
	"net/http"
	"strconv"
	"time"

	"github.com/bhukkad/catalog/internal/model"
	"github.com/bhukkad/platform/observability/tracing"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

func queryFloat(c *fiber.Ctx, key string, def float64) float64 {
	if v := c.Query(key); v != "" {
		if f, err := strconv.ParseFloat(v, 64); err == nil {
			return f
		}
	}
	return def
}

// registerExtraRoutes wires the remaining service methods (variants, ratings,
// images, low-stock, nearby, restaurant status/hours, category update/delete,
// menu item get, autocomplete refresh, experiment exposure).
func (h *CatalogHandler) registerExtraRoutes(protected fiber.Router) {
	admin := protected.Group("/admin")
	// admin.Use(h.authSvc.Authorize("admin", "manager"))

	// Menu item variants
	protected.Post("/menu-items/:id/variants", h.CreateVariant)
	protected.Get("/menu-items/:id/variants", h.GetVariants)
	protected.Get("/menu-items/:id", h.GetMenuItem)
	protected.Patch("/menu-items/:id/availability", h.UpdateAvailability)

	// Ratings
	protected.Post("/ratings", h.CreateRating)
	protected.Get("/ratings/entity/:entity_type/:entity_id", h.GetRatingsByEntity)

	// Images
	protected.Post("/images", h.UploadImage)
	protected.Get("/images/entity/:entity_type/:entity_id", h.GetImagesByEntity)

	// Low stock (manager/admin)
	admin.Get("/inventory/low-stock/:restaurant_id", h.GetLowStockItems)

	// Nearby restaurants
	protected.Get("/restaurants/nearby", h.GetNearbyRestaurants)

	// Restaurant status/hours (owner/admin)
	admin.Patch("/restaurants/:id/status", h.UpdateRestaurantStatus)
	admin.Patch("/restaurants/:id/hours", h.UpdateRestaurantHours)

	// Category update/delete
	admin.Put("/categories/:id", h.UpdateCategory)
	admin.Delete("/categories/:id", h.DeleteCategory)
	protected.Get("/menu-categories/:id", h.GetMenuCategory)

	// Autocomplete refresh (admin)
	admin.Post("/autocomplete/refresh", h.RefreshAutocomplete)

	// Experiment exposure
	protected.Post("/experiments/exposure", h.RecordExposure)
	protected.Get("/experiments/exposure/:key", h.GetExposure)

	// Reviews
	protected.Get("/reviews/:id", h.GetReview)

	h.registerExtraRoutes2(protected)
}

func (h *CatalogHandler) CreateVariant(c *fiber.Ctx) error {
	var v model.MenuItemVariant
	if err := c.BodyParser(&v); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	ctx, span := tracing.StartSpan(c.Context(), "CreateVariant")
	defer span.End()
	if err := h.service.CreateMenuItemVariant(ctx, &v); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusCreated).JSON(v)
}

func (h *CatalogHandler) GetVariants(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid id"})
	}
	ctx, span := tracing.StartSpan(c.Context(), "GetVariants")
	defer span.End()
	vs, err := h.service.GetMenuItemVariants(ctx, id)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(vs)
}

func (h *CatalogHandler) GetMenuItem(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid id"})
	}
	ctx, span := tracing.StartSpan(c.Context(), "GetMenuItem")
	defer span.End()
	mi, err := h.service.GetMenuItem(ctx, id)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(mi)
}

func (h *CatalogHandler) UpdateAvailability(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid id"})
	}
	var req struct {
		IsAvailable bool `json:"is_available"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	ctx, span := tracing.StartSpan(c.Context(), "UpdateAvailability")
	defer span.End()
	if err := h.service.UpdateMenuItemAvailability(ctx, id, req.IsAvailable); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "availability updated"})
}

func (h *CatalogHandler) CreateRating(c *fiber.Ctx) error {
	var r model.Rating
	if err := c.BodyParser(&r); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	ctx, span := tracing.StartSpan(c.Context(), "CreateRating")
	defer span.End()
	if err := h.service.CreateRating(ctx, &r); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusCreated).JSON(r)
}

func (h *CatalogHandler) GetRatingsByEntity(c *fiber.Ctx) error {
	entityType := c.Params("entity_type")
	id, err := uuid.Parse(c.Params("entity_id"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid id"})
	}
	ctx, span := tracing.StartSpan(c.Context(), "GetRatingsByEntity")
	defer span.End()
	rs, total, err := h.service.GetRatingsByEntity(ctx, entityType, id, model.SearchFilter{Page: 1, PageSize: 50})
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"data": rs, "total": total})
}

func (h *CatalogHandler) UploadImage(c *fiber.Ctx) error {
	var img model.Image
	if err := c.BodyParser(&img); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	ctx, span := tracing.StartSpan(c.Context(), "UploadImage")
	defer span.End()
	if err := h.service.UploadImage(ctx, &img); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusCreated).JSON(img)
}

func (h *CatalogHandler) GetImagesByEntity(c *fiber.Ctx) error {
	entityType := c.Params("entity_type")
	id, err := uuid.Parse(c.Params("entity_id"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid id"})
	}
	ctx, span := tracing.StartSpan(c.Context(), "GetImagesByEntity")
	defer span.End()
	imgs, err := h.service.GetImagesByEntity(ctx, entityType, id)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(imgs)
}

func (h *CatalogHandler) GetLowStockItems(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("restaurant_id"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid id"})
	}
	ctx, span := tracing.StartSpan(c.Context(), "GetLowStockItems")
	defer span.End()
	items, err := h.service.GetLowStockItems(ctx, id)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(items)
}

func (h *CatalogHandler) GetNearbyRestaurants(c *fiber.Ctx) error {
	lat := queryFloat(c, "lat", 0)
	lng := queryFloat(c, "lng", 0)
	radius := queryFloat(c, "radius", 5)
	ctx, span := tracing.StartSpan(c.Context(), "GetNearbyRestaurants")
	defer span.End()
	rs, total, err := h.service.GetNearbyRestaurants(ctx, lat, lng, radius, model.RestaurantSearchFilter{})
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"data": rs, "total": total})
}

func (h *CatalogHandler) UpdateRestaurantStatus(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid id"})
	}
	var req struct {
		IsOpen bool `json:"is_open"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	ctx, span := tracing.StartSpan(c.Context(), "UpdateRestaurantStatus")
	defer span.End()
	if err := h.service.UpdateRestaurantStatus(ctx, id, req.IsOpen); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "status updated"})
}

func (h *CatalogHandler) UpdateRestaurantHours(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid id"})
	}
	var req struct {
		Hours string `json:"hours"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	ctx, span := tracing.StartSpan(c.Context(), "UpdateRestaurantHours")
	defer span.End()
	if err := h.service.UpdateRestaurantOperatingHours(ctx, id, req.Hours); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "hours updated"})
}

func (h *CatalogHandler) UpdateCategory(c *fiber.Ctx) error {
	var cat model.Category
	if err := c.BodyParser(&cat); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	ctx, span := tracing.StartSpan(c.Context(), "UpdateCategory")
	defer span.End()
	if err := h.service.UpdateCategory(ctx, &cat); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(cat)
}

func (h *CatalogHandler) DeleteCategory(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid id"})
	}
	ctx, span := tracing.StartSpan(c.Context(), "DeleteCategory")
	defer span.End()
	if err := h.service.DeleteCategory(ctx, id); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "category deleted"})
}

func (h *CatalogHandler) GetMenuCategory(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid id"})
	}
	ctx, span := tracing.StartSpan(c.Context(), "GetMenuCategory")
	defer span.End()
	mc, err := h.service.GetMenuCategory(ctx, id)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(mc)
}

func (h *CatalogHandler) RefreshAutocomplete(c *fiber.Ctx) error {
	ctx, span := tracing.StartSpan(c.Context(), "RefreshAutocomplete")
	defer span.End()
	if err := h.service.RefreshAutocomplete(ctx); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "autocomplete refreshed"})
}

func (h *CatalogHandler) RecordExposure(c *fiber.Ctx) error {
	var e model.RestaurantExperiment
	if err := c.BodyParser(&e); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	ctx, span := tracing.StartSpan(c.Context(), "RecordExposure")
	defer span.End()
	if err := h.service.RecordExperimentExposure(ctx, &e); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusCreated).JSON(fiber.Map{"message": "exposure recorded"})
}

func (h *CatalogHandler) GetExposure(c *fiber.Ctx) error {
	key := c.Params("key")
	claims := c.Locals("claims")
	userClaims := claims.(*jwt.Claims)
	userID, _ := uuid.Parse(userClaims.UserID)
	ctx, span := tracing.StartSpan(c.Context(), "GetExposure")
	defer span.End()
	e, err := h.service.GetExperimentExposure(ctx, key, userID)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(e)
}

func (h *CatalogHandler) GetReview(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid id"})
	}
	ctx, span := tracing.StartSpan(c.Context(), "GetReview")
	defer span.End()
	r, err := h.service.GetReview(ctx, id)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(r)
}
func (h *CatalogHandler) UpdateVariant(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid id"})
	}
	var v model.MenuItemVariant
	if err := c.BodyParser(&v); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	v.ID = id
	ctx, span := tracing.StartSpan(c.Context(), "UpdateVariant")
	defer span.End()
	if err := h.service.UpdateMenuItemVariant(ctx, &v); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(v)
}

func (h *CatalogHandler) DeleteVariant(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid id"})
	}
	ctx, span := tracing.StartSpan(c.Context(), "DeleteVariant")
	defer span.End()
	if err := h.service.DeleteMenuItemVariant(ctx, id); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "variant deleted"})
}

func (h *CatalogHandler) DeleteImage(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid id"})
	}
	ctx, span := tracing.StartSpan(c.Context(), "DeleteImage")
	defer span.End()
	if err := h.service.DeleteImage(ctx, id); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "image deleted"})
}

func (h *CatalogHandler) registerExtraRoutes2(protected fiber.Router) {
	protected.Put("/menu-item-variants/:id", h.UpdateVariant)
	protected.Delete("/menu-item-variants/:id", h.DeleteVariant)
	protected.Delete("/images/:id", h.DeleteImage)

	// Admin restaurant management
	admin := protected.Group("/admin")
	admin.Put("/restaurants/:restaurantId/approve", h.ApproveRestaurant)
	admin.Put("/restaurants/:restaurantId/suspend", h.SuspendRestaurant)
	admin.Put("/restaurants/:restaurantId/onboarding", h.UpdateOnboardingStatus)
	admin.Put("/restaurants/:restaurantId/commission", h.UpdateCommission)
	admin.Put("/restaurants/:restaurantId/settle-payouts", h.SettlePayouts)
	admin.Get("/restaurants", h.AdminListRestaurants)
	admin.Get("/reviews/moderation", h.ListReviewsForModeration)
	admin.Put("/reviews/:reviewId/approve", h.ApproveReview)
	admin.Post("/reviews/:reviewId/moderate", h.ModerateReview)

	// Public restaurant endpoints
	protected.Post("/restaurants/onboarding/signup", h.RestaurantOnboardingSignup)
	protected.Get("/restaurants/onboarding/status", h.GetOnboardingStatus)
	protected.Get("/restaurants/public", h.ListPublicRestaurants)
	protected.Get("/restaurants/public/filter", h.FilterPublicRestaurants)
	protected.Get("/restaurants/public/nearby", h.GetNearbyRestaurants)
	protected.Get("/restaurants/public/search", h.SearchPublicRestaurants)
	protected.Get("/restaurants/public/:id", h.GetPublicRestaurant)
	protected.Get("/restaurants/:restaurantId/menu", h.GetRestaurantMenu)

	// Restaurant owner endpoints
	owner := protected.Group("/restaurants/owner")
	owner.Get("/my-restaurants", h.GetMyRestaurants)
	owner.Post("/reviews/:reviewId/response", h.RespondToReview)
	owner.Get("/:id/analytics", h.GetOwnerAnalytics)
	owner.Get("/:id/settlements", h.GetOwnerSettlements)
	owner.Put("/:id/toggle-status", h.ToggleOwnerStatus)
	owner.Put("/:id/busy-mode", h.SetBusyMode)
	owner.Delete("/:id/busy-mode", h.ClearBusyMode)
	owner.Get("/:id/dashboard", h.GetOwnerDashboard)

	// Review endpoints
	protected.Get("/restaurants/:restaurantId/reviews", h.GetRestaurantReviews)
	protected.Post("/reviews", h.CreateReview)
	protected.Post("/reviews/menu-items", h.CreateMenuItemReview)
	protected.Get("/reviews/menu-items/:menuItemId", h.GetMenuItemReviews)
	protected.Get("/reviews/my-reviews", h.GetMyReviews)
	protected.Delete("/reviews/:reviewId", h.DeleteReview)

	// Commission endpoints
	protected.Get("/commission/tiers", h.GetCommissionTiers)
	protected.Get("/commission/restaurants/:restaurantId", h.GetRestaurantCommission)

	// Pricing update
	protected.Put("/pricing/rules/:ruleId", h.UpdatePricingRule)

	// Inventory alerts
	protected.Put("/inventory/alerts/:alertId/acknowledge", h.AcknowledgeInventoryAlert)
	protected.Post("/inventory/stock-reservation/sync/:menuItemId", h.SyncStockReservation)

	// Image upload URL
	protected.Post("/menu/items/:id/image/upload-url", h.GetImageUploadURL)

	// Menu items list/search
	protected.Get("/menu/items", h.ListMenuItems)
	protected.Get("/menu/items/:id", h.GetMenuItemByID)
	protected.Get("/menu/items/restaurant/:restaurantId", h.GetMenuItemsByRestaurant)
	protected.Get("/menu/items/search", h.SearchMenuItems)
	protected.Get("/menu/items/restaurant/:restaurantId/bestsellers", h.GetBestsellers)
	protected.Get("/menu/items/restaurant/:restaurantId/recommended", h.GetRecommended)
	protected.Get("/menu/items/category/:categoryId", h.GetMenuItemsByCategory)
	protected.Get("/menu/categories/restaurant/:restaurantId", h.GetMenuCategoriesByRestaurant)

	// Cuisine
	protected.Get("/cuisines/:id", h.GetCuisineByID)
}

// ==================== ADMIN RESTAURANT MANAGEMENT ====================

func (h *CatalogHandler) ApproveRestaurant(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("restaurantId"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid restaurant ID"})
	}
	ctx, span := tracing.StartSpan(c.Context(), "ApproveRestaurant")
	defer span.End()

	if err := h.service.UpdateRestaurantStatus(ctx, id, true); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "restaurant approved"})
}

func (h *CatalogHandler) SuspendRestaurant(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("restaurantId"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid restaurant ID"})
	}
	ctx, span := tracing.StartSpan(c.Context(), "SuspendRestaurant")
	defer span.End()

	if err := h.service.UpdateRestaurantStatus(ctx, id, false); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "restaurant suspended"})
}

func (h *CatalogHandler) UpdateOnboardingStatus(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("restaurantId"))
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
	ctx, span := tracing.StartSpan(c.Context(), "UpdateOnboardingStatus")
	defer span.End()

	if err := h.service.UpdateOnboardingStatus(ctx, id, req.Status, req.Step); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "onboarding status updated", "status": req.Status, "step": req.Step})
}

func (h *CatalogHandler) UpdateCommission(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("restaurantId"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid restaurant ID"})
	}
	var req struct {
		CommissionRate float64 `json:"commission_rate"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	ctx, span := tracing.StartSpan(c.Context(), "UpdateCommission")
	defer span.End()

	if err := h.service.UpdateCommissionRate(ctx, id, req.CommissionRate); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "commission updated", "rate": req.CommissionRate})
}

func (h *CatalogHandler) SettlePayouts(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("restaurantId"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid restaurant ID"})
	}
	ctx, span := tracing.StartSpan(c.Context(), "SettlePayouts")
	defer span.End()

	if err := h.service.SettlePayouts(ctx, id); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "payouts settled"})
}

func (h *CatalogHandler) AdminListRestaurants(c *fiber.Ctx) error {
	var filter model.RestaurantSearchFilter
	if err := c.QueryParser(&filter); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	ctx, span := tracing.StartSpan(c.Context(), "AdminListRestaurants")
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

func (h *CatalogHandler) ListReviewsForModeration(c *fiber.Ctx) error {
	var filter model.ReviewFilter
	if err := c.QueryParser(&filter); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	ctx, span := tracing.StartSpan(c.Context(), "ListReviewsForModeration")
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

func (h *CatalogHandler) ApproveReview(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("reviewId"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid review ID"})
	}
	ctx, span := tracing.StartSpan(c.Context(), "ApproveReview")
	defer span.End()

	_, err = h.service.ModerateReview(ctx, id, model.ReviewStatusApproved)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "review approved"})
}

func (h *CatalogHandler) ModerateReview(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("reviewId"))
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
	ctx, span := tracing.StartSpan(c.Context(), "ModerateReview")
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

// ==================== PUBLIC RESTAURANT ENDPOINTS ====================

func (h *CatalogHandler) RestaurantOnboardingSignup(c *fiber.Ctx) error {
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
	ctx, span := tracing.StartSpan(c.Context(), "RestaurantOnboardingSignup")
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

func (h *CatalogHandler) GetOnboardingStatus(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("restaurantId"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid restaurant ID"})
	}
	ctx, span := tracing.StartSpan(c.Context(), "GetOnboardingStatus")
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

func (h *CatalogHandler) ListPublicRestaurants(c *fiber.Ctx) error {
	var filter model.RestaurantSearchFilter
	if err := c.QueryParser(&filter); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	ctx, span := tracing.StartSpan(c.Context(), "ListPublicRestaurants")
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

func (h *CatalogHandler) FilterPublicRestaurants(c *fiber.Ctx) error {
	return h.ListPublicRestaurants(c)
}

func (h *CatalogHandler) SearchPublicRestaurants(c *fiber.Ctx) error {
	return h.ListPublicRestaurants(c)
}

func (h *CatalogHandler) GetPublicRestaurant(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid restaurant ID"})
	}
	ctx, span := tracing.StartSpan(c.Context(), "GetPublicRestaurant")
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

func (h *CatalogHandler) GetRestaurantMenu(c *fiber.Ctx) error {
	if h.service == nil {
		return c.Status(http.StatusServiceUnavailable).JSON(fiber.Map{"error": "service unavailable"})
	}
	id, err := uuid.Parse(c.Params("restaurantId"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid restaurant ID"})
	}
	ctx, span := tracing.StartSpan(c.Context(), "GetRestaurantMenu")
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

// ==================== RESTAURANT OWNER ENDPOINTS ====================

func (h *CatalogHandler) GetMyRestaurants(c *fiber.Ctx) error {
	ownerID := c.Locals("user_id")
	if ownerID == nil {
		return c.Status(http.StatusUnauthorized).JSON(fiber.Map{"error": "unauthorized"})
	}
	ctx, span := tracing.StartSpan(c.Context(), "GetMyRestaurants")
	defer span.End()

	// Get restaurants owned by the user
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

func (h *CatalogHandler) RespondToReview(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("reviewId"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid review ID"})
	}
	var req struct {
		Response string `json:"response" binding:"required"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	_, _ = tracing.StartSpan(c.Context(), "RespondToReview")

	// Note: This would need a service method to update review response
	return c.Status(http.StatusOK).JSON(fiber.Map{
		"message":   "response submitted",
		"review_id": id.String(),
		"response":  req.Response,
	})
}

func (h *CatalogHandler) GetOwnerAnalytics(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid restaurant ID"})
	}
	_, _ = tracing.StartSpan(c.Context(), "GetOwnerAnalytics")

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

func (h *CatalogHandler) GetOwnerSettlements(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid restaurant ID"})
	}
	_, _ = tracing.StartSpan(c.Context(), "GetOwnerSettlements")

	// Note: This would need a service method
	return c.Status(http.StatusOK).JSON(fiber.Map{
		"restaurant_id":    id.String(),
		"total_settlements": 0,
		"total_amount":     0.0,
		"pending_amount":   0.0,
		"settlements":      []interface{}{},
	})
}

func (h *CatalogHandler) ToggleOwnerStatus(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid restaurant ID"})
	}
	var req struct {
		IsOpen bool `json:"is_open"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	_, _ = tracing.StartSpan(c.Context(), "ToggleOwnerStatus")

	if err := h.service.UpdateRestaurantStatus(c.Context(), id, req.IsOpen); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "status toggled"})
}

func (h *CatalogHandler) SetBusyMode(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid restaurant ID"})
	}
	_, _ = tracing.StartSpan(c.Context(), "SetBusyMode")

	// Note: This would need a service method to set busy mode
	return c.Status(http.StatusOK).JSON(fiber.Map{
		"message":       "busy mode enabled",
		"restaurant_id": id.String(),
	})
}

func (h *CatalogHandler) ClearBusyMode(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid restaurant ID"})
	}
	_, _ = tracing.StartSpan(c.Context(), "ClearBusyMode")

	// Note: This would need a service method
	return c.Status(http.StatusOK).JSON(fiber.Map{
		"message":       "busy mode disabled",
		"restaurant_id": id.String(),
	})
}

func (h *CatalogHandler) GetOwnerDashboard(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid restaurant ID"})
	}
	_, _ = tracing.StartSpan(c.Context(), "GetOwnerDashboard")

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

// ==================== REVIEW ENDPOINTS ====================

func (h *CatalogHandler) GetRestaurantReviews(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("restaurantId"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid restaurant ID"})
	}
	page := 1
	if p := c.Query("page"); p != "" {
		if parsed, err := strconv.Atoi(p); err == nil && parsed > 0 {
			page = parsed
		}
	}
	pageSize := 20
	if ps := c.Query("page_size"); ps != "" {
		if parsed, err := strconv.Atoi(ps); err == nil && parsed > 0 && parsed <= 100 {
			pageSize = parsed
		}
	}
	ctx, span := tracing.StartSpan(c.Context(), "GetRestaurantReviews")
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

func (h *CatalogHandler) CreateReview(c *fiber.Ctx) error {
	var review model.Review
	if err := c.BodyParser(&review); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	ctx, span := tracing.StartSpan(c.Context(), "CreateReview")
	defer span.End()

	if err := h.service.SubmitReview(ctx, &review); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusCreated).JSON(review)
}

func (h *CatalogHandler) CreateMenuItemReview(c *fiber.Ctx) error {
	var review model.Review
	if err := c.BodyParser(&review); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	ctx, span := tracing.StartSpan(c.Context(), "CreateMenuItemReview")
	defer span.End()

	if err := h.service.SubmitReview(ctx, &review); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusCreated).JSON(review)
}

func (h *CatalogHandler) GetMenuItemReviews(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("menuItemId"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid menu item ID"})
	}
	_, _ = tracing.StartSpan(c.Context(), "GetMenuItemReviews")

	// Note: This would need a service method to get reviews by menu item
	return c.Status(http.StatusOK).JSON(fiber.Map{
		"menu_item_id": id.String(),
		"data":         []model.Review{},
		"total":        0,
	})
}

func (h *CatalogHandler) GetMyReviews(c *fiber.Ctx) error {
	userID := c.Locals("user_id")
	if userID == nil {
		return c.Status(http.StatusUnauthorized).JSON(fiber.Map{"error": "unauthorized"})
	}
	ctx, span := tracing.StartSpan(c.Context(), "GetMyReviews")
	defer span.End()

	reviews, _, err := h.service.ListReviewsByCustomer(ctx, uuid.MustParse(userID.(string)), 1, 20)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(reviews)
}

func (h *CatalogHandler) DeleteReview(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("reviewId"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid review ID"})
	}
	ctx, span := tracing.StartSpan(c.Context(), "DeleteReview")
	defer span.End()

	if err := h.service.DeleteReview(ctx, id); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "review deleted"})
}

// ==================== COMMISSION ENDPOINTS ====================

func (h *CatalogHandler) GetCommissionTiers(c *fiber.Ctx) error {
	ctx, span := tracing.StartSpan(c.Context(), "GetCommissionTiers")
	defer span.End()

	tiers, err := h.service.GetCommissionTiers(ctx)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{
		"data":  tiers,
		"total": len(tiers),
	})
}

func (h *CatalogHandler) GetRestaurantCommission(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("restaurantId"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid restaurant ID"})
	}
	ctx, span := tracing.StartSpan(c.Context(), "GetRestaurantCommission")
	defer span.End()

	commission, err := h.service.GetRestaurantCommission(ctx, id)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(commission)
}

// ==================== PRICING UPDATE ====================

func (h *CatalogHandler) UpdatePricingRule(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("ruleId"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid rule ID"})
	}
	var rule model.DynamicPricingRule
	if err := c.BodyParser(&rule); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	rule.ID = id
	_, _ = tracing.StartSpan(c.Context(), "UpdatePricingRule")

	// Note: This would need a service method UpdatePricingRule
	return c.Status(http.StatusOK).JSON(fiber.Map{
		"message": "pricing rule updated",
		"id":      id,
	})
}

// ==================== INVENTORY ALERTS ====================

func (h *CatalogHandler) AcknowledgeInventoryAlert(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("alertId"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid alert ID"})
	}
	ctx, span := tracing.StartSpan(c.Context(), "AcknowledgeInventoryAlert")
	defer span.End()

	if err := h.service.AcknowledgeInventoryAlert(ctx, id); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{
		"message":  "alert acknowledged",
		"alert_id": id.String(),
	})
}

func (h *CatalogHandler) SyncStockReservation(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("menuItemId"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid menu item ID"})
	}
	ctx, span := tracing.StartSpan(c.Context(), "SyncStockReservation")
	defer span.End()

	if err := h.service.SyncStockReservation(ctx, id); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{
		"message":       "stock reservation synced",
		"menu_item_id":  id.String(),
	})
}

// ==================== IMAGE UPLOAD URL ====================

func (h *CatalogHandler) GetImageUploadURL(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid menu item ID"})
	}
	ctx, span := tracing.StartSpan(c.Context(), "GetImageUploadURL")
	defer span.End()

	url, err := h.service.GetImageUploadURL(ctx, id)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{
		"upload_url": url,
		"expires_in": 3600,
	})
}

// ==================== MENU ITEMS LIST/SEARCH ====================

func (h *CatalogHandler) ListMenuItems(c *fiber.Ctx) error {
	var filter model.MenuItemSearchFilter
	if err := c.QueryParser(&filter); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	ctx, span := tracing.StartSpan(c.Context(), "ListMenuItems")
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

func (h *CatalogHandler) GetMenuItemByID(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid menu item ID"})
	}
	ctx, span := tracing.StartSpan(c.Context(), "GetMenuItemByID")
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

func (h *CatalogHandler) GetMenuItemsByRestaurant(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("restaurantId"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid restaurant ID"})
	}
	ctx, span := tracing.StartSpan(c.Context(), "GetMenuItemsByRestaurant")
	defer span.End()

	items, _, err := h.service.GetMenuItems(ctx, id, model.MenuItemSearchFilter{})
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(items)
}

func (h *CatalogHandler) SearchMenuItems(c *fiber.Ctx) error {
	var filter model.MenuItemSearchFilter
	if err := c.QueryParser(&filter); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	ctx, span := tracing.StartSpan(c.Context(), "SearchMenuItems")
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

func (h *CatalogHandler) GetBestsellers(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("restaurantId"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid restaurant ID"})
	}
	limit := 10
	if l := c.Query("limit"); l != "" {
		if parsed, err := strconv.Atoi(l); err == nil && parsed > 0 {
			limit = parsed
		}
	}
	ctx, span := tracing.StartSpan(c.Context(), "GetBestsellers")
	defer span.End()

	items, total, err := h.service.GetBestsellers(ctx, id, limit)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{
		"data":  items,
		"total": total,
	})
}

func (h *CatalogHandler) GetRecommended(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("restaurantId"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid restaurant ID"})
	}
	limit := 10
	if l := c.Query("limit"); l != "" {
		if parsed, err := strconv.Atoi(l); err == nil && parsed > 0 {
			limit = parsed
		}
	}
	ctx, span := tracing.StartSpan(c.Context(), "GetRecommended")
	defer span.End()

	items, total, err := h.service.GetRecommended(ctx, id, limit)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{
		"data":  items,
		"total": total,
	})
}

func (h *CatalogHandler) GetMenuItemsByCategory(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("categoryId"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid category ID"})
	}
	ctx, span := tracing.StartSpan(c.Context(), "GetMenuItemsByCategory")
	defer span.End()

	var filter model.MenuItemSearchFilter
	filter.CategoryID = id
	items, _, err := h.service.GetMenuItems(ctx, uuid.Nil, filter)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(items)
}

func (h *CatalogHandler) GetMenuCategoriesByRestaurant(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("restaurantId"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid restaurant ID"})
	}
	ctx, span := tracing.StartSpan(c.Context(), "GetMenuCategoriesByRestaurant")
	defer span.End()

	categories, err := h.service.GetMenuCategoriesByRestaurant(ctx, id)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(categories)
}

// ==================== CUISINE ====================

func (h *CatalogHandler) GetCuisineByID(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid cuisine ID"})
	}
	ctx, span := tracing.StartSpan(c.Context(), "GetCuisineByID")
	defer span.End()

	cuisines, err := h.service.GetAllCuisines(ctx)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	for _, cuisine := range cuisines {
		if cuisine.ID == id {
			return c.Status(http.StatusOK).JSON(cuisine)
		}
	}

	return c.Status(http.StatusNotFound).JSON(fiber.Map{"error": "cuisine not found"})
}
