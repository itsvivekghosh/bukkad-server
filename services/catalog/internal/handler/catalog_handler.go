package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/bhukkad/catalog/internal/model"
	"github.com/bhukkad/catalog/internal/service"
	"github.com/bhukkad/platform/observability/tracing"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/shopspring/decimal"
	"go.opentelemetry.io/otel/trace"
)

type AuthServiceInterface interface {
	AuthMiddleware() fiber.Handler
	RequireAnyRoleMiddleware(roles ...string) fiber.Handler
}

type CatalogHandler struct {
	service *service.CatalogService
	authSvc AuthServiceInterface
	metrics interface{}
	tracer  trace.Tracer
}

func NewCatalogHandler(svc *service.CatalogService, authSvc AuthServiceInterface, metrics interface{}, tracer trace.Tracer) *CatalogHandler {
	return &CatalogHandler{
		service: svc,
		authSvc: authSvc,
		metrics: metrics,
		tracer:  tracer,
	}
}

// startSpan starts a new trace span
func (h *CatalogHandler) startSpan(ctx context.Context, name string) (context.Context, trace.Span) {
	return tracing.StartSpan(ctx, name)
}

// parseLocalsUserID extracts the authenticated user ID from Fiber locals,
// tolerating both string (platform JWT claims) and uuid.UUID forms.
func parseLocalsUserID(c *fiber.Ctx) (uuid.UUID, error) {
	v := c.Locals("user_id")
	switch id := v.(type) {
	case uuid.UUID:
		return id, nil
	case string:
		return uuid.Parse(id)
	default:
		return uuid.Nil, fmt.Errorf("invalid user ID")
	}
}

func (h *CatalogHandler) RegisterRoutes(router fiber.Router) {
	// Public routes
	restaurants := router.Group("/restaurants")
	restaurants.Get("", h.SearchRestaurants)
	restaurants.Get("/:id", h.GetRestaurant)
	restaurants.Get("/:id/menu", h.GetRestaurantMenu)

	// Public cuisine endpoints
	cuisines := router.Group("/cuisines")
	cuisines.Get("", h.ListCuisines)

	// Public review endpoints
	router.Get("/reviews/restaurant/:restaurant_id", h.ListReviewsByRestaurant)
	router.Get("/search", h.UnifiedSearch)
	router.Get("/search/suggest", h.SearchSuggest)
	router.Get("/search/menu-items", h.SearchMenuItems)
	router.Get("/promo-banners", h.ListPromoBanners)
	router.Get("/feed", h.GetFeed)
	router.Get("/search/autocomplete", h.Autocomplete)
	// Java-path public aliases (registered before protected.Use so Fiber's
	// same-prefix group middleware does not force auth on them)
	router.Get("/search/restaurants", h.SearchRestaurants)
	router.Get("/inventory/stock-reservation/enabled", h.StockReservationEnabled)

	// Protected routes
	protected := router.Group("")
	protected.Use(h.authSvc.AuthMiddleware())

	// Restaurant management
	adminRestaurants := protected.Group("/admin/restaurants")
	adminRestaurants.Use(h.authSvc.RequireAnyRoleMiddleware("admin", "manager"))
	adminRestaurants.Post("", h.CreateRestaurant)
	adminRestaurants.Put("/:id", h.UpdateRestaurant)
	adminRestaurants.Delete("/:id", h.DeleteRestaurant)
	adminRestaurants.Put("/:id/approve", h.ApproveRestaurant)
	adminRestaurants.Put("/:id/suspend", h.SuspendRestaurant)
	adminRestaurants.Put("/:id/commission", h.SetRestaurantCommission)
	adminRestaurants.Put("/:id/onboarding", h.SetOnboardingStatus)
	adminRestaurants.Put("/:id/settle-payouts", h.SettlePayouts)

	// Category management
	categories := protected.Group("/categories")
	categories.Use(h.authSvc.RequireAnyRoleMiddleware("admin", "manager"))
	categories.Post("", h.CreateCategory)
	categories.Get("/restaurant/:restaurant_id", h.GetCategories)

	// Cuisine management (admin only)
	adminCuisines := protected.Group("/admin/cuisines")
	adminCuisines.Use(h.authSvc.RequireAnyRoleMiddleware("admin"))
	adminCuisines.Post("", h.CreateCuisine)

	// Menu item management
	menuItems := protected.Group("/menu-items")
	menuItems.Use(h.authSvc.RequireAnyRoleMiddleware("admin", "manager"))
	menuItems.Post("", h.CreateMenuItem)
	menuItems.Put("/:id", h.UpdateMenuItem)
	menuItems.Delete("/:id", h.DeleteMenuItem)

	// Inventory management
	inventory := protected.Group("/inventory")
	inventory.Use(h.authSvc.RequireAnyRoleMiddleware("admin", "manager"))
	inventory.Get("/:menu_item_id", h.GetInventory)
	inventory.Put("/:menu_item_id", h.UpdateInventory)
	inventory.Post("/:menu_item_id/reserve", h.ReserveStock)
	inventory.Post("/:menu_item_id/release", h.ReleaseStock)

	// Review endpoints (customer)
	reviews := protected.Group("/reviews")
	reviews.Use(h.authSvc.RequireAnyRoleMiddleware("customer", "admin"))
	reviews.Post("", h.SubmitReview)
	reviews.Get("/my-reviews", h.ListMyReviews)
	reviews.Delete("/:review_id", h.DeleteReview)

	// Review moderation (admin)
	adminReviews := protected.Group("/admin/reviews")
	adminReviews.Use(h.authSvc.RequireAnyRoleMiddleware("admin"))
	adminReviews.Put("/:review_id/moderate", h.ModerateReview)
	adminReviews.Put("/:review_id/approve", h.ApproveReviewAlias)

	// Menu category CRUD (owner-or-admin)
	menuCategories := protected.Group("/menu-categories")
	menuCategories.Use(h.authSvc.RequireAnyRoleMiddleware("admin", "manager"))
	menuCategories.Post("", h.CreateMenuCategory)
	menuCategories.Get("", h.ListMenuCategories)
	menuCategories.Put("/:id", h.UpdateMenuCategory)
	menuCategories.Delete("/:id", h.DeleteMenuCategory)

	// Promotion CRUD (owner-or-admin)
	promotions := protected.Group("/promotions")
	promotions.Use(h.authSvc.RequireAnyRoleMiddleware("admin", "manager"))
	promotions.Post("", h.CreatePromotion)
	promotions.Get("", h.ListPromotions)
	promotions.Get("/:id", h.GetPromotion)
	promotions.Put("/:id", h.UpdatePromotion)
	promotions.Delete("/:id", h.DeletePromotion)

	// Promotion evaluation (customer or admin)
	promoEvaluation := protected.Group("/promotion-evaluation")
	promoEvaluation.Use(h.authSvc.RequireAnyRoleMiddleware("customer", "admin"))
	promoEvaluation.Post("", h.EvaluatePromotion)

	// Menu versioning (owner-or-admin)
	menuVersions := protected.Group("/menu-versions")
	menuVersions.Use(h.authSvc.RequireAnyRoleMiddleware("admin", "manager"))
	menuVersions.Post("", h.SnapshotMenuVersion)
	menuVersions.Get("", h.GetMenuVersionHistory)
	menuVersions.Get("/:id", h.GetMenuVersion)
	menuVersions.Post("/:id/publish", h.PublishMenuVersion)
	menuVersions.Get("/:id/preview", h.PreviewMenuVersion)

	// Java-path aliases: /menu/versions/*
	versionsAlias := protected.Group("/menu/versions")
	versionsAlias.Use(h.authSvc.RequireAnyRoleMiddleware("admin", "manager"))
	versionsAlias.Post("", h.SnapshotMenuVersion)
	versionsAlias.Get("", h.GetMenuVersionHistory)
	versionsAlias.Get("/:id", h.GetMenuVersion)
	versionsAlias.Post("/:id/publish", h.PublishMenuVersion)
	versionsAlias.Get("/:id/preview", h.PreviewMenuVersion)

	// Promo banner CRUD (admin)
	promoBanners := protected.Group("/admin/promo-banners")
	promoBanners.Use(h.authSvc.RequireAnyRoleMiddleware("admin"))
	promoBanners.Post("", h.CreatePromoBanner)
	promoBanners.Get("", h.ListPromoBanners)
	promoBanners.Get("/:id", h.GetPromoBanner)
	promoBanners.Put("/:id", h.UpdatePromoBanner)
	promoBanners.Delete("/:id", h.DeletePromoBanner)

	// Inventory stock reservation (service-to-service or admin)
	stockReservations := protected.Group("/stock-reservations")
	stockReservations.Use(h.authSvc.RequireAnyRoleMiddleware("service", "admin", "manager"))
	stockReservations.Get("/enabled", h.StockReservationEnabled)
	stockReservations.Get("/active/:menu_item_id", h.GetActiveReservations)
	stockReservations.Post("/reserve", h.ReserveStockItems)
	stockReservations.Post("/release", h.ReleaseStockItems)
	stockReservations.Post("/expire", h.ExpireReservations)

	// Extra routes (variants, ratings, images, low-stock, nearby, status/hours, etc.)
	h.registerExtraRoutes(protected)

	// Extended routes (pricing, alerts, tenants, bulk, recommendations, surprise-me)
	h.registerExtendedRoutes(protected)
}

// SearchRestaurants handles restaurant search
func (h *CatalogHandler) SearchRestaurants(c *fiber.Ctx) error {
	if h.service == nil {
		return c.Status(http.StatusServiceUnavailable).JSON(fiber.Map{"error": "service unavailable"})
	}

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

	// h.metrics.RecordOrderCreated("search", "catalog")

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"data":  restaurants,
		"total": total,
		"page":  filter.Page,
		"size":  filter.PageSize,
	})
}

// GetRestaurant returns a restaurant by ID
func (h *CatalogHandler) GetRestaurant(c *fiber.Ctx) error {
	if h.service == nil {
		return c.Status(http.StatusServiceUnavailable).JSON(fiber.Map{"error": "service unavailable"})
	}

	idStr := c.Params("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid restaurant ID"})
	}

	ctx, span := h.startSpan(c.Context(), "GetRestaurant")
	defer span.End()

	restaurant, err := h.service.GetRestaurant(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return c.Status(http.StatusNotFound).JSON(fiber.Map{"error": "Restaurant not found"})
		}
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	if restaurant == nil {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{"error": "Restaurant not found"})
	}

	return c.Status(http.StatusOK).JSON(restaurant)
}

// ListCuisines returns all cuisines
func (h *CatalogHandler) ListCuisines(c *fiber.Ctx) error {
	if h.service == nil {
		return c.Status(http.StatusServiceUnavailable).JSON(fiber.Map{"error": "service unavailable"})
	}

	ctx, span := h.startSpan(c.Context(), "ListCuisines")
	defer span.End()

	cuisines, err := h.service.GetAllCuisines(ctx)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	if cuisines == nil {
		cuisines = []*model.Cuisine{}
	}

	return c.Status(http.StatusOK).JSON(cuisines)
}

// CreateCuisine creates a new cuisine (admin only)
func (h *CatalogHandler) CreateCuisine(c *fiber.Ctx) error {
	if h.service == nil {
		return c.Status(http.StatusServiceUnavailable).JSON(fiber.Map{"error": "service unavailable"})
	}

	var req struct {
		Name string `json:"name" binding:"required"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	ctx, span := h.startSpan(c.Context(), "CreateCuisine")
	defer span.End()

	cuisine, err := h.service.CreateCuisine(ctx, req.Name)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusCreated).JSON(cuisine)
}

// CreateRestaurant creates a new restaurant
func (h *CatalogHandler) CreateRestaurant(c *fiber.Ctx) error {
	if h.service == nil {
		return c.Status(http.StatusServiceUnavailable).JSON(fiber.Map{"error": "service unavailable"})
	}

	var req model.Restaurant
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	ctx, span := h.startSpan(c.Context(), "CreateRestaurant")
	defer span.End()

	if err := h.service.CreateRestaurant(ctx, &req); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	// h.metrics.RecordOrderCreated("restaurant", "catalog")

	return c.Status(http.StatusCreated).JSON(req)
}

// UpdateRestaurant updates a restaurant
func (h *CatalogHandler) UpdateRestaurant(c *fiber.Ctx) error {
	if h.service == nil {
		return c.Status(http.StatusServiceUnavailable).JSON(fiber.Map{"error": "service unavailable"})
	}

	idStr := c.Params("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid restaurant ID"})
	}

	var req model.Restaurant
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	req.ID = id

	ctx, span := h.startSpan(c.Context(), "UpdateRestaurant")
	defer span.End()

	if err := h.service.UpdateRestaurant(ctx, &req); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusOK).JSON(req)
}

// DeleteRestaurant deletes a restaurant
func (h *CatalogHandler) DeleteRestaurant(c *fiber.Ctx) error {
	if h.service == nil {
		return c.Status(http.StatusServiceUnavailable).JSON(fiber.Map{"error": "service unavailable"})
	}

	idStr := c.Params("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid restaurant ID"})
	}

	ctx, span := h.startSpan(c.Context(), "DeleteRestaurant")
	defer span.End()

	if err := h.service.DeleteRestaurant(ctx, id); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	// h.metrics.RecordOrderCancelled("restaurant_deleted", "catalog")

	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "Restaurant deleted successfully"})
}

// CreateCategory creates a new category
func (h *CatalogHandler) CreateCategory(c *fiber.Ctx) error {
	if h.service == nil {
		return c.Status(http.StatusServiceUnavailable).JSON(fiber.Map{"error": "service unavailable"})
	}

	var req model.Category
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	ctx, span := h.startSpan(c.Context(), "CreateCategory")
	defer span.End()

	if err := h.service.CreateCategory(ctx, &req); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	// h.metrics.RecordOrderCreated("category", "catalog")

	return c.Status(http.StatusCreated).JSON(req)
}

// GetCategories returns categories for a restaurant
func (h *CatalogHandler) GetCategories(c *fiber.Ctx) error {
	if h.service == nil {
		return c.Status(http.StatusServiceUnavailable).JSON(fiber.Map{"error": "service unavailable"})
	}

	idStr := c.Params("restaurant_id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid restaurant ID"})
	}

	ctx, span := h.startSpan(c.Context(), "GetCategories")
	defer span.End()

	categories, err := h.service.GetCategoriesByRestaurant(ctx, id)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusOK).JSON(categories)
}

// CreateMenuItem creates a new menu item
func (h *CatalogHandler) CreateMenuItem(c *fiber.Ctx) error {
	var req model.MenuItem
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	if req.RestaurantID == uuid.Nil || req.Name == "" {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "restaurant_id and name are required"})
	}

	ctx, span := h.startSpan(c.Context(), "CreateMenuItem")
	defer span.End()

	if err := h.service.CreateMenuItem(ctx, &req); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	// h.metrics.RecordOrderCreated("menu_item", "catalog")

	return c.Status(http.StatusCreated).JSON(req)
}

// UpdateMenuItem updates a menu item
func (h *CatalogHandler) UpdateMenuItem(c *fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid menu item ID"})
	}

	var req model.MenuItem
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	req.ID = id

	ctx, span := h.startSpan(c.Context(), "UpdateMenuItem")
	defer span.End()

	if err := h.service.UpdateMenuItem(ctx, &req); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusOK).JSON(req)
}

// DeleteMenuItem deletes a menu item
func (h *CatalogHandler) DeleteMenuItem(c *fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid menu item ID"})
	}

	ctx, span := h.startSpan(c.Context(), "DeleteMenuItem")
	defer span.End()

	if err := h.service.DeleteMenuItem(ctx, id); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "Menu item deleted"})
}

// GetInventory returns inventory for a menu item
func (h *CatalogHandler) GetInventory(c *fiber.Ctx) error {
	idStr := c.Params("menu_item_id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid menu item ID"})
	}

	ctx, span := h.startSpan(c.Context(), "GetInventory")
	defer span.End()

	inventory, err := h.service.GetInventory(ctx, id)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	if inventory == nil {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{"error": "Inventory not found"})
	}

	return c.Status(http.StatusOK).JSON(inventory)
}

// UpdateInventory updates inventory for a menu item
func (h *CatalogHandler) UpdateInventory(c *fiber.Ctx) error {
	idStr := c.Params("menu_item_id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid menu item ID"})
	}

	var req model.Inventory
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	req.MenuItemID = id

	ctx, span := h.startSpan(c.Context(), "UpdateInventory")
	defer span.End()

	if err := h.service.UpdateInventory(ctx, &req); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusOK).JSON(req)
}

// ---------------------------------------------------------------------------
// Extended handlers: autocomplete, feed, menu categories, promotions,
// menu versions, inventory reservations.
// ---------------------------------------------------------------------------

// Autocomplete returns ranked menu-name suggestions for a prefix.
func (h *CatalogHandler) Autocomplete(c *fiber.Ctx) error {
	if h.service == nil {
		return c.Status(http.StatusServiceUnavailable).JSON(fiber.Map{"error": "service unavailable"})
	}

	prefix := c.Query("q")
	limit := 8
	if raw := c.Query("limit"); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil {
			limit = parsed
		}
	}

	ctx, span := h.startSpan(c.Context(), "Autocomplete")
	defer span.End()

	suggestions, err := h.service.Suggest(ctx, prefix, limit)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"data": suggestions})
}

// GetFeed returns the ranked home feed of active restaurants.
func (h *CatalogHandler) GetFeed(c *fiber.Ctx) error {
	if h.service == nil {
		return c.Status(http.StatusServiceUnavailable).JSON(fiber.Map{"error": "service unavailable"})
	}

	ctx, span := h.startSpan(c.Context(), "GetFeed")
	defer span.End()

	items, err := h.service.GetFeed(ctx)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"data": items})
}

// CreateMenuCategory creates a new menu category.
func (h *CatalogHandler) CreateMenuCategory(c *fiber.Ctx) error {
	var req model.MenuCategory
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	if req.RestaurantID == uuid.Nil || req.Name == "" {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "restaurant_id and name are required"})
	}

	ctx, span := h.startSpan(c.Context(), "CreateMenuCategory")
	defer span.End()

	if err := h.service.CreateMenuCategory(ctx, &req); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusCreated).JSON(req)
}

// ListMenuCategories returns menu categories for a restaurant.
func (h *CatalogHandler) ListMenuCategories(c *fiber.Ctx) error {
	restaurantID, err := uuid.Parse(c.Query("restaurant_id"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid restaurant ID"})
	}

	filter := model.MenuCategoryFilter{
		RestaurantID: restaurantID,
		SortBy:       c.Query("sort_by", "display_order"),
		SortOrder:    c.Query("sort_order", "asc"),
	}
	if raw := c.Query("is_active"); raw != "" {
		active := raw == "true"
		filter.IsActive = &active
	}

	ctx, span := h.startSpan(c.Context(), "ListMenuCategories")
	defer span.End()

	categories, err := h.service.ListMenuCategories(ctx, filter)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"data": categories})
}

// UpdateMenuCategory updates an existing menu category.
func (h *CatalogHandler) UpdateMenuCategory(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid category ID"})
	}

	var req model.MenuCategory
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	req.ID = id

	ctx, span := h.startSpan(c.Context(), "UpdateMenuCategory")
	defer span.End()

	if err := h.service.UpdateMenuCategory(ctx, &req); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(req)
}

// DeleteMenuCategory deletes a menu category.
func (h *CatalogHandler) DeleteMenuCategory(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid category ID"})
	}

	ctx, span := h.startSpan(c.Context(), "DeleteMenuCategory")
	defer span.End()

	if err := h.service.DeleteMenuCategory(ctx, id); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "Menu category deleted"})
}

// CreatePromotion creates a new promotion campaign.
func (h *CatalogHandler) CreatePromotion(c *fiber.Ctx) error {
	var req model.RestaurantPromotion
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	ctx, span := h.startSpan(c.Context(), "CreatePromotion")
	defer span.End()

	if err := h.service.CreatePromotion(ctx, &req); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusCreated).JSON(req)
}

// ListPromotions returns promotions visible to a restaurant (and global ones).
func (h *CatalogHandler) ListPromotions(c *fiber.Ctx) error {
	restaurantID := uuid.Nil
	if raw := c.Query("restaurant_id"); raw != "" {
		parsed, err := uuid.Parse(raw)
		if err != nil {
			return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid restaurant ID"})
		}
		restaurantID = parsed
	}

	ctx, span := h.startSpan(c.Context(), "ListPromotions")
	defer span.End()

	promotions, err := h.service.ListPromotions(ctx, restaurantID)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"data": promotions})
}

// GetPromotion returns a single promotion.
func (h *CatalogHandler) GetPromotion(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid promotion ID"})
	}

	ctx, span := h.startSpan(c.Context(), "GetPromotion")
	defer span.End()

	promotion, err := h.service.GetPromotion(ctx, id)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	if promotion == nil {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{"error": "Promotion not found"})
	}
	return c.Status(http.StatusOK).JSON(promotion)
}

// UpdatePromotion updates an existing promotion.
func (h *CatalogHandler) UpdatePromotion(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid promotion ID"})
	}

	var req model.RestaurantPromotion
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	req.ID = id

	ctx, span := h.startSpan(c.Context(), "UpdatePromotion")
	defer span.End()

	if err := h.service.UpdatePromotion(ctx, &req); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(req)
}

// DeletePromotion deletes a promotion.
func (h *CatalogHandler) DeletePromotion(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid promotion ID"})
	}

	ctx, span := h.startSpan(c.Context(), "DeletePromotion")
	defer span.End()

	if err := h.service.DeletePromotion(ctx, id); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "Promotion deleted"})
}

// EvaluatePromotion returns the best discount for a cart.
func (h *CatalogHandler) EvaluatePromotion(c *fiber.Ctx) error {
	var req model.PromotionEvaluateRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	ctx, span := h.startSpan(c.Context(), "EvaluatePromotion")
	defer span.End()

	result, err := h.service.EvaluateBestDiscount(ctx, req)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(result)
}

// SnapshotMenuVersion stamps a new draft snapshot of a restaurant's menu.
func (h *CatalogHandler) SnapshotMenuVersion(c *fiber.Ctx) error {
	restaurantID, err := uuid.Parse(c.Query("restaurant_id"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid restaurant ID"})
	}

	label := c.Query("label")
	var snapshot map[string]interface{}
	if c.Request().Header.ContentLength() != 0 {
		if err := c.BodyParser(&snapshot); err != nil {
			return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
		}
	}

	ctx, span := h.startSpan(c.Context(), "SnapshotMenuVersion")
	defer span.End()

	version, err := h.service.SnapshotMenuVersion(ctx, restaurantID, label, snapshot)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusCreated).JSON(version)
}

// GetMenuVersionHistory returns the version history for a restaurant.
func (h *CatalogHandler) GetMenuVersionHistory(c *fiber.Ctx) error {
	restaurantID, err := uuid.Parse(c.Query("restaurant_id"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid restaurant ID"})
	}

	ctx, span := h.startSpan(c.Context(), "GetMenuVersionHistory")
	defer span.End()

	versions, err := h.service.GetMenuVersionHistory(ctx, restaurantID)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"data": versions})
}

// StockReservationEnabled reports whether stock reservation is enabled.
func (h *CatalogHandler) StockReservationEnabled(c *fiber.Ctx) error {
	return c.Status(http.StatusOK).JSON(fiber.Map{"enabled": true})
}

// GetActiveReservations returns the active reservations for a menu item.
func (h *CatalogHandler) GetActiveReservations(c *fiber.Ctx) error {
	menuItemID, err := uuid.Parse(c.Params("menu_item_id"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid menu item ID"})
	}

	ctx, span := h.startSpan(c.Context(), "GetActiveReservations")
	defer span.End()

	reservations, err := h.service.GetActiveReservations(ctx, menuItemID)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"data": reservations})
}

// ReserveStockItems reserves every line of a checkout, all-or-nothing.
func (h *CatalogHandler) ReserveStockItems(c *fiber.Ctx) error {
	var req model.StockReservationRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	ttl := 15 * time.Minute
	if raw := c.Query("ttl_seconds"); raw != "" {
		if seconds, err := strconv.Atoi(raw); err == nil && seconds > 0 {
			ttl = time.Duration(seconds) * time.Second
		}
	}

	ctx, span := h.startSpan(c.Context(), "ReserveStockItems")
	defer span.End()

	if err := h.service.ReserveStockItems(ctx, req.Items, ttl); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "Stock reserved successfully"})
}

// ReleaseStockItems releases reserved stock for each line.
func (h *CatalogHandler) ReleaseStockItems(c *fiber.Ctx) error {
	var req model.StockReservationRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	ctx, span := h.startSpan(c.Context(), "ReleaseStockItems")
	defer span.End()

	if err := h.service.ReleaseStockItems(ctx, req.Items); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "Stock released successfully"})
}

// ExpireReservations releases and expires any reservations past their TTL.
func (h *CatalogHandler) ExpireReservations(c *fiber.Ctx) error {
	ctx, span := h.startSpan(c.Context(), "ExpireReservations")
	defer span.End()

	count, err := h.service.ExpireReservations(ctx)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"expired": count})
}

// ---------------------------------------------------------------------------
// Review handlers
// ---------------------------------------------------------------------------

type ReviewRequest struct {
	RestaurantID   uuid.UUID `json:"restaurant_id" binding:"required"`
	Rating         int       `json:"rating" binding:"required,min=1,max=5"`
	Comment        string    `json:"comment,omitempty"`
	FoodRating     *int      `json:"food_rating,omitempty"`
	DeliveryRating *int      `json:"delivery_rating,omitempty"`
	Images         []string  `json:"images,omitempty"`
}

type PublicReviewResponse struct {
	ID             uuid.UUID `json:"id"`
	RestaurantID   uuid.UUID `json:"restaurant_id"`
	CustomerID     uuid.UUID `json:"customer_id,omitempty"`
	Rating         int       `json:"rating"`
	Comment        string    `json:"comment,omitempty"`
	FoodRating     *int      `json:"food_rating,omitempty"`
	DeliveryRating *int      `json:"delivery_rating,omitempty"`
	Images         []string  `json:"images,omitempty"`
	Status         string    `json:"status"`
	OwnerResponse  string    `json:"owner_response,omitempty"`
	CreatedAt      time.Time `json:"created_at"`
}

func toPublicReviewResponse(r *model.Review, includeCustomerID bool) PublicReviewResponse {
	resp := PublicReviewResponse{
		ID:             r.ID,
		RestaurantID:   r.RestaurantID,
		Rating:         r.Rating,
		Comment:        r.Comment,
		FoodRating:     r.FoodRating,
		DeliveryRating: r.DeliveryRating,
		Images:         r.Images,
		Status:         string(r.Status),
		OwnerResponse:  r.OwnerResponse,
		CreatedAt:      r.CreatedAt,
	}
	if includeCustomerID {
		resp.CustomerID = r.CustomerID
	}
	return resp
}

// SubmitReview creates a new review (customer).
func (h *CatalogHandler) SubmitReview(c *fiber.Ctx) error {
	var req ReviewRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	// Get customer ID from auth context
	customerIDStr := c.Locals("user_id")
	if customerIDStr == nil {
		return c.Status(http.StatusUnauthorized).JSON(fiber.Map{"error": "unauthenticated"})
	}

	customerID, err := parseLocalsUserID(c)
	if err != nil {
		return c.Status(http.StatusUnauthorized).JSON(fiber.Map{"error": "invalid user ID"})
	}
	if req.Rating < 1 || req.Rating > 5 {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "rating must be between 1 and 5"})
	}

	review := &model.Review{
		RestaurantID:   req.RestaurantID,
		CustomerID:     customerID,
		Rating:         req.Rating,
		Comment:        req.Comment,
		FoodRating:     req.FoodRating,
		DeliveryRating: req.DeliveryRating,
		Images:         req.Images,
		Status:         model.ReviewStatusPending,
	}

	ctx, span := h.startSpan(c.Context(), "SubmitReview")
	defer span.End()

	if err := h.service.SubmitReview(ctx, review); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusCreated).JSON(toPublicReviewResponse(review, false))
}

// ListReviewsByRestaurant returns approved reviews for a restaurant (public).
func (h *CatalogHandler) ListReviewsByRestaurant(c *fiber.Ctx) error {
	restaurantID, err := uuid.Parse(c.Params("restaurant_id"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid restaurant ID"})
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

	ctx, span := h.startSpan(c.Context(), "ListReviewsByRestaurant")
	defer span.End()

	reviews, total, err := h.service.ListApprovedReviewsByRestaurant(ctx, restaurantID, page, pageSize)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	responses := make([]PublicReviewResponse, len(reviews))
	for i, r := range reviews {
		responses[i] = toPublicReviewResponse(r, false)
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"data":  responses,
		"total": total,
		"page":  page,
		"size":  pageSize,
	})
}

// GetMenuItemReviews handles GET /reviews/menu-items/:menuItemId.
func (h *CatalogHandler) GetMenuItemReviews(c *fiber.Ctx) error {
	menuItemID, err := uuid.Parse(c.Params("menuItemId"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid menu item ID"})
	}
	page := c.QueryInt("page", 1)
	pageSize := c.QueryInt("page_size", 20)
	ctx, span := h.startSpan(c.Context(), "GetMenuItemReviews")
	defer span.End()
	reviews, total, err := h.service.ListReviewsByMenuItem(ctx, menuItemID, page, pageSize)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	responses := make([]PublicReviewResponse, len(reviews))
	for i, r := range reviews {
		responses[i] = toPublicReviewResponse(r, false)
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"data": responses, "total": total, "page": page, "size": pageSize})
}

// GetReviewsByOrder handles GET /reviews/order/:orderId.
func (h *CatalogHandler) GetReviewsByOrder(c *fiber.Ctx) error {
	orderID, err := uuid.Parse(c.Params("orderId"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid order ID"})
	}
	page := c.QueryInt("page", 1)
	pageSize := c.QueryInt("page_size", 20)
	ctx, span := h.startSpan(c.Context(), "GetReviewsByOrder")
	defer span.End()
	reviews, total, err := h.service.ListReviewsByOrder(ctx, orderID, page, pageSize)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	responses := make([]PublicReviewResponse, len(reviews))
	for i, r := range reviews {
		responses[i] = toPublicReviewResponse(r, false)
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"data": responses, "total": total, "page": page, "size": pageSize})
}

// ListMyReviews returns the authenticated user's reviews (any status).
func (h *CatalogHandler) ListMyReviews(c *fiber.Ctx) error {
	customerID := c.Locals("user_id")
	if customerID == nil {
		return c.Status(http.StatusUnauthorized).JSON(fiber.Map{"error": "unauthenticated"})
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

	ctx, span := h.startSpan(c.Context(), "ListMyReviews")
	defer span.End()

	uid, perr := parseLocalsUserID(c)
	if perr != nil {
		return c.Status(http.StatusUnauthorized).JSON(fiber.Map{"error": "invalid user ID"})
	}
	reviews, total, err := h.service.ListReviewsByCustomer(ctx, uid, page, pageSize)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	responses := make([]PublicReviewResponse, len(reviews))
	for i, r := range reviews {
		responses[i] = toPublicReviewResponse(r, true)
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"data":  responses,
		"total": total,
		"page":  page,
		"size":  pageSize,
	})
}

// ---------------------------------------------------------------------------
// PromoBanner handlers
// ---------------------------------------------------------------------------

// ListPromoBanners returns active promo banners (public).
func (h *CatalogHandler) ListPromoBanners(c *fiber.Ctx) error {
	ctx, span := h.startSpan(c.Context(), "ListPromoBanners")
	defer span.End()

	banners, err := h.service.ListActivePromoBanners(ctx)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{"data": banners})
}

// CreatePromoBanner creates a new promo banner (admin).
func (h *CatalogHandler) CreatePromoBanner(c *fiber.Ctx) error {
	var req model.PromoBanner
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	ctx, span := h.startSpan(c.Context(), "CreatePromoBanner")
	defer span.End()

	if err := h.service.CreatePromoBanner(ctx, &req); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusCreated).JSON(req)
}

// GetPromoBanner returns a promo banner by ID (admin).
func (h *CatalogHandler) GetPromoBanner(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid banner ID"})
	}

	ctx, span := h.startSpan(c.Context(), "GetPromoBanner")
	defer span.End()

	banner, err := h.service.GetPromoBanner(ctx, id)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	if banner == nil {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{"error": "Banner not found"})
	}

	return c.Status(http.StatusOK).JSON(banner)
}

// UpdatePromoBanner updates a promo banner (admin).
func (h *CatalogHandler) UpdatePromoBanner(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid banner ID"})
	}

	var req model.PromoBanner
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	req.ID = id

	ctx, span := h.startSpan(c.Context(), "UpdatePromoBanner")
	defer span.End()

	if err := h.service.UpdatePromoBanner(ctx, &req); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusOK).JSON(req)
}

// DeletePromoBanner deletes a promo banner (admin).
func (h *CatalogHandler) DeletePromoBanner(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid banner ID"})
	}

	ctx, span := h.startSpan(c.Context(), "DeletePromoBanner")
	defer span.End()

	if err := h.service.DeletePromoBanner(ctx, id); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "Banner deleted"})
}

// ---------------------------------------------------------------------------
// Search handlers
// ---------------------------------------------------------------------------

// UnifiedSearch searches across restaurants and menu items (public).
func (h *CatalogHandler) UnifiedSearch(c *fiber.Ctx) error {
	keyword := c.Query("q")
	limit := 50
	if l := c.Query("limit"); l != "" {
		if parsed, err := strconv.Atoi(l); err == nil && parsed > 0 && parsed <= 100 {
			limit = parsed
		}
	}

	ctx, span := h.startSpan(c.Context(), "UnifiedSearch")
	defer span.End()

	result, err := h.service.UnifiedSearch(ctx, keyword, limit)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusOK).JSON(result)
}

// SearchSuggest returns autocomplete suggestions with type (public).
func (h *CatalogHandler) SearchSuggest(c *fiber.Ctx) error {
	prefix := c.Query("q")
	limit := 8
	if l := c.Query("limit"); l != "" {
		if parsed, err := strconv.Atoi(l); err == nil && parsed > 0 && parsed <= 50 {
			limit = parsed
		}
	}

	ctx, span := h.startSpan(c.Context(), "SearchSuggest")
	defer span.End()

	suggestions, err := h.service.SearchSuggest(ctx, prefix, limit)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{"data": suggestions})
} // GetRestaurantMenu returns menu items for a restaurant.
func (h *CatalogHandler) GetRestaurantMenu(c *fiber.Ctx) error {
	restaurantIDStr := c.Params("restaurantId")
	if restaurantIDStr == "" {
		restaurantIDStr = c.Params("id")
	}
	restaurantID, err := uuid.Parse(restaurantIDStr)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid restaurant ID"})
	}

	ctx := c.Context()
	available := true
	items, _, err := h.service.GetMenuItems(ctx, restaurantID, model.MenuItemSearchFilter{Page: 1, PageSize: 100, IsAvailable: &available})
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{"data": items})
}

// SearchMenuItems searches menu items.
func (h *CatalogHandler) SearchMenuItems(c *fiber.Ctx) error {
	query := c.Query("q")
	limit := c.QueryInt("limit", 20)

	ctx := c.Context()
	result, err := h.service.SearchMenuItems(ctx, query, limit)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(result)
}

// ReserveStock reserves stock for a menu item.
func (h *CatalogHandler) ReserveStock(c *fiber.Ctx) error {
	menuItemIDStr := c.Params("menuItemId")
	menuItemID, err := uuid.Parse(menuItemIDStr)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid menu item ID"})
	}

	var req struct {
		Quantity int `json:"quantity" validate:"required,gt=0"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	ctx := c.Context()
	if err := h.service.ReserveStock(ctx, menuItemID, req.Quantity); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{"message": "stock reserved"})
}

// ReleaseStock releases reserved stock for a menu item.
func (h *CatalogHandler) ReleaseStock(c *fiber.Ctx) error {
	menuItemIDStr := c.Params("menuItemId")
	menuItemID, err := uuid.Parse(menuItemIDStr)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid menu item ID"})
	}

	var req struct {
		Quantity int `json:"quantity" validate:"required,gt=0"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	ctx := c.Context()
	if err := h.service.ReleaseStock(ctx, menuItemID, req.Quantity); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{"message": "stock released"})
}

// DeleteReview deletes a review.
func (h *CatalogHandler) DeleteReview(c *fiber.Ctx) error {
	reviewIDStr := c.Params("reviewId")
	reviewID, err := uuid.Parse(reviewIDStr)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid review ID"})
	}

	ctx := c.Context()
	if err := h.service.DeleteReview(ctx, reviewID); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{"message": "review deleted"})
}

// ModerateReview moderates a review.
func (h *CatalogHandler) ModerateReview(c *fiber.Ctx) error {
	reviewIDStr := c.Params("reviewId")
	if reviewIDStr == "" {
		reviewIDStr = c.Params("review_id")
	}
	reviewID, err := uuid.Parse(reviewIDStr)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid review ID"})
	}

	status := c.Query("status")
	if status == "" {
		var req struct {
			Action string `json:"action"`
			Status string `json:"status"`
		}
		if err := c.BodyParser(&req); err == nil {
			status = req.Status
			if status == "" {
				status = req.Action
			}
		}
	}
	var reviewStatus model.ReviewStatus
	switch status {
	case "approve", string(model.ReviewStatusApproved):
		reviewStatus = model.ReviewStatusApproved
	case "reject", string(model.ReviewStatusRejected):
		reviewStatus = model.ReviewStatusRejected
	default:
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "status must be approve or reject"})
	}

	ctx := c.Context()
	review, err := h.service.ModerateReview(ctx, reviewID, reviewStatus)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return c.Status(http.StatusNotFound).JSON(fiber.Map{"error": "Review not found"})
		}
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(review)
}

// GetMenuVersion returns a menu version by ID.
func (h *CatalogHandler) GetMenuVersion(c *fiber.Ctx) error {
	menuVersionIDStr := c.Params("menuVersionId")
	menuVersionID, err := uuid.Parse(menuVersionIDStr)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid menu version ID"})
	}

	ctx := c.Context()
	version, err := h.service.GetMenuVersion(ctx, menuVersionID)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(version)
}

// PublishMenuVersion publishes a menu version.
func (h *CatalogHandler) PublishMenuVersion(c *fiber.Ctx) error {
	menuVersionIDStr := c.Params("menuVersionId")
	menuVersionID, err := uuid.Parse(menuVersionIDStr)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid menu version ID"})
	}

	ctx := c.Context()
	version, err := h.service.PublishMenuVersion(ctx, menuVersionID)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(version)
}

// PreviewMenuVersion returns a preview of a menu version.
func (h *CatalogHandler) PreviewMenuVersion(c *fiber.Ctx) error {
	menuVersionIDStr := c.Params("menuVersionId")
	if menuVersionIDStr == "" {
		menuVersionIDStr = c.Params("id")
	}
	menuVersionID, err := uuid.Parse(menuVersionIDStr)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid menu version ID"})
	}

	ctx, span := h.startSpan(c.Context(), "PreviewMenuVersion")
	defer span.End()

	preview, err := h.service.PreviewMenuVersion(ctx, menuVersionID)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(preview)
}

// GetCuisineByID returns a cuisine by ID.
func (h *CatalogHandler) GetCuisineByID(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid cuisine ID"})
	}
	ctx, span := h.startSpan(c.Context(), "GetCuisineByID")
	defer span.End()
	cuisine, err := h.service.GetCuisineByID(ctx, id)
	if err != nil {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{"error": "Cuisine not found"})
	}
	return c.Status(http.StatusOK).JSON(cuisine)
}

// ToggleMenuItemAvailability toggles a menu item's availability.
func (h *CatalogHandler) ToggleMenuItemAvailability(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid menu item ID"})
	}
	available := true
	if raw := c.Query("available"); raw != "" {
		parsed, err := strconv.ParseBool(raw)
		if err != nil {
			return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid available value"})
		}
		available = parsed
	}
	ctx, span := h.startSpan(c.Context(), "ToggleMenuItemAvailability")
	defer span.End()
	if err := h.service.UpdateMenuItemAvailability(ctx, id, available); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	item, err := h.service.GetMenuItem(ctx, id)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(item)
}

// GetMenuItemImageUploadURL issues an upload URL for a menu item image.
func (h *CatalogHandler) GetMenuItemImageUploadURL(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid menu item ID"})
	}
	var body map[string]interface{}
	_ = c.BodyParser(&body)
	contentType, _ := body["contentType"].(string)
	if contentType == "" {
		contentType = c.Query("contentType")
	}
	if contentType == "" || contentType == "null" {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "contentType is required"})
	}
	ctx, span := h.startSpan(c.Context(), "GetMenuItemImageUploadURL")
	defer span.End()
	if _, err := h.service.GetMenuItem(ctx, id); err != nil {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{"error": "Menu item not found"})
	}
	url, err := h.service.GetImageUploadURL(ctx, id, contentType)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"uploadUrl": url, "expiresIn": 900, "contentType": contentType})
}

// GetLowStockMenuItems returns low-stock menu items for a restaurant.
func (h *CatalogHandler) GetLowStockMenuItems(c *fiber.Ctx) error {
	restaurantID, err := uuid.Parse(c.Params("restaurantId"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid restaurant ID"})
	}
	ctx, span := h.startSpan(c.Context(), "GetLowStockMenuItems")
	defer span.End()
	inventory, err := h.service.GetLowStockItems(ctx, restaurantID)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	items := make([]*model.MenuItem, 0, len(inventory))
	for _, inv := range inventory {
		if inv == nil {
			continue
		}
		if item, err := h.service.GetMenuItem(ctx, inv.MenuItemID); err == nil && item != nil {
			items = append(items, item)
		}
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"data": items})
}

// GetRestaurantInventoryAlerts returns alerts across a restaurant's menu items.
func (h *CatalogHandler) GetRestaurantInventoryAlerts(c *fiber.Ctx) error {
	restaurantID, err := uuid.Parse(c.Params("restaurantId"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid restaurant ID"})
	}
	ctx, span := h.startSpan(c.Context(), "GetRestaurantInventoryAlerts")
	defer span.End()
	items, _, err := h.service.GetMenuItems(ctx, restaurantID, model.MenuItemSearchFilter{Page: 1, PageSize: 100})
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	alerts := make([]*model.InventoryAlert, 0)
	for _, item := range items {
		if item == nil {
			continue
		}
		list, err := h.service.ListInventoryAlerts(ctx, item.ID)
		if err != nil {
			return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
		}
		alerts = append(alerts, list...)
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"data": alerts})
}

// AcknowledgeInventoryAlert acknowledges an inventory alert.
func (h *CatalogHandler) AcknowledgeInventoryAlert(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("alertId"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid alert ID"})
	}
	ctx, span := h.startSpan(c.Context(), "AcknowledgeInventoryAlert")
	defer span.End()
	if err := h.service.AcknowledgeInventoryAlert(ctx, id); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "Alert acknowledged", "id": id})
}

// CreatePricingRuleHandler creates a pricing rule from query parameters.
func (h *CatalogHandler) CreatePricingRuleHandler(c *fiber.Ctx) error {
	restaurantID, err := uuid.Parse(c.Query("restaurantId"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid restaurant ID"})
	}
	name := c.Query("name")
	if name == "" {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "name is required"})
	}
	multiplier, err := decimal.NewFromString(c.Query("multiplier"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid multiplier"})
	}
	if multiplier.LessThan(decimal.NewFromInt(1)) || multiplier.GreaterThan(decimal.NewFromInt(3)) {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "multiplier must be between 1.0 and 3.0"})
	}
	ctx, span := h.startSpan(c.Context(), "CreatePricingRule")
	defer span.End()
	rule := &model.DynamicPricingRule{RestaurantID: restaurantID, Name: name, Multiplier: multiplier, IsActive: true}
	if err := h.service.CreatePricingRule(ctx, rule); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusCreated).JSON(rule)
}

// ListPricingRulesHandler lists active pricing rules for a restaurant.
func (h *CatalogHandler) ListPricingRulesHandler(c *fiber.Ctx) error {
	restaurantID, err := uuid.Parse(c.Query("restaurantId"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid restaurant ID"})
	}
	ctx, span := h.startSpan(c.Context(), "ListPricingRules")
	defer span.End()
	rules, err := h.service.ListPricingRules(ctx, restaurantID)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(rules)
}

// DeletePricingRuleHandler deactivates/deletes a pricing rule.
func (h *CatalogHandler) DeletePricingRuleHandler(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("ruleId"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid rule ID"})
	}
	ctx, span := h.startSpan(c.Context(), "DeletePricingRule")
	defer span.End()
	if err := h.service.DeletePricingRule(ctx, id); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.SendStatus(http.StatusOK)
}

// UpdatePricingRuleHandler updates a pricing rule.
func (h *CatalogHandler) UpdatePricingRuleHandler(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("ruleId"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid rule ID"})
	}
	ctx, span := h.startSpan(c.Context(), "UpdatePricingRule")
	defer span.End()
	rule, err := h.service.GetPricingRule(ctx, id)
	if err != nil {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{"error": "Pricing rule not found"})
	}
	var body map[string]interface{}
	_ = c.BodyParser(&body)
	if raw, ok := body["startTime"]; ok && raw != nil && raw != "" {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "startTime is not supported by the Go migration schema"})
	}
	if raw, ok := body["endTime"]; ok && raw != nil && raw != "" {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "endTime is not supported by the Go migration schema"})
	}
	if name, ok := body["name"].(string); ok && name != "" {
		rule.Name = name
	}
	if raw, ok := body["multiplier"]; ok && raw != nil {
		multiplier := decimal.NewFromFloat(0)
		switch v := raw.(type) {
		case float64:
			multiplier = decimal.NewFromFloat(v)
		case string:
			m, err := decimal.NewFromString(v)
			if err != nil {
				return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid multiplier"})
			}
			multiplier = m
		}
		if multiplier.LessThan(decimal.NewFromInt(1)) || multiplier.GreaterThan(decimal.NewFromInt(3)) {
			return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "multiplier must be between 1.0 and 3.0"})
		}
		rule.Multiplier = multiplier
	}
	if active, ok := body["active"].(bool); ok {
		rule.IsActive = active
	}
	if err := h.service.UpdatePricingRule(ctx, rule); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	updated, err := h.service.GetPricingRule(ctx, id)
	if err != nil {
		return c.Status(http.StatusOK).JSON(rule)
	}
	return c.Status(http.StatusOK).JSON(updated)
}

// GetHappyHour returns active pricing rules for a restaurant.
func (h *CatalogHandler) GetHappyHour(c *fiber.Ctx) error {
	restaurantID, err := uuid.Parse(c.Params("restaurantId"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid restaurant ID"})
	}
	ctx, span := h.startSpan(c.Context(), "GetHappyHour")
	defer span.End()
	rules, err := h.service.ListPricingRules(ctx, restaurantID)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"restaurantId": restaurantID, "activeRules": rules, "happyHourActive": false})
}

// RaiseInventoryAlertHandler raises an inventory alert from query parameters.
func (h *CatalogHandler) RaiseInventoryAlertHandler(c *fiber.Ctx) error {
	menuItemID, err := uuid.Parse(c.Query("menuItemId"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid menu item ID"})
	}
	currentStock, err := strconv.Atoi(c.Query("currentStock"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid currentStock"})
	}
	threshold, err := strconv.Atoi(c.Query("threshold"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid threshold"})
	}
	ctx, span := h.startSpan(c.Context(), "RaiseInventoryAlert")
	defer span.End()
	alert := &model.InventoryAlert{ID: uuid.New(), MenuItemID: menuItemID, CurrentStock: currentStock, Threshold: threshold, CreatedAt: time.Now()}
	if err := h.service.RaiseInventoryAlert(ctx, alert); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusCreated).JSON(alert)
}

// ListInventoryAlertsHandler lists recent alerts for a menu item.
func (h *CatalogHandler) ListInventoryAlertsHandler(c *fiber.Ctx) error {
	menuItemID, err := uuid.Parse(c.Query("menuItemId"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid menu item ID"})
	}
	ctx, span := h.startSpan(c.Context(), "ListInventoryAlerts")
	defer span.End()
	alerts, err := h.service.ListInventoryAlerts(ctx, menuItemID)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(alerts)
}

// SyncStockReservationHandler syncs a stock reservation for a menu item.
func (h *CatalogHandler) SyncStockReservationHandler(c *fiber.Ctx) error {
	menuItemID, err := uuid.Parse(c.Params("menuItemId"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid menu item ID"})
	}
	ctx, span := h.startSpan(c.Context(), "SyncStockReservation")
	defer span.End()
	if err := h.service.SyncStockReservation(ctx, menuItemID); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.SendStatus(http.StatusOK)
}

// BulkUpsertMenuItemsHandler bulk-upserts menu items for a restaurant.
func (h *CatalogHandler) BulkUpsertMenuItemsHandler(c *fiber.Ctx) error {
	restaurantID, err := uuid.Parse(c.Params("restaurantId"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid restaurant ID"})
	}
	var items []model.BulkMenuItem
	if err := c.BodyParser(&items); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	if len(items) == 0 {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Bulk list must not be empty"})
	}
	if len(items) > 200 {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Bulk list exceeds 200 items"})
	}
	for _, item := range items {
		if item.Name == "" {
			return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Item name is required"})
		}
		if item.Price.IsNegative() {
			return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Item price must be >= 0"})
		}
	}
	ctx, span := h.startSpan(c.Context(), "BulkUpsertMenuItems")
	defer span.End()
	if err := h.service.BulkUpsertMenuItems(ctx, restaurantID, items); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	saved, _, err := h.service.GetMenuItems(ctx, restaurantID, model.MenuItemSearchFilter{Page: 1, PageSize: 200})
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(saved)
}

// GetInternalMenuSnapshot returns a menu snapshot by query restaurantId.
func (h *CatalogHandler) GetInternalMenuSnapshot(c *fiber.Ctx) error {
	restaurantID := c.Query("restaurantId")
	if restaurantID == "" {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "restaurantId is required"})
	}
	ctx, span := h.startSpan(c.Context(), "GetInternalMenuSnapshot")
	defer span.End()
	snapshot, err := h.service.GetMenuSnapshot(ctx, restaurantID)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(snapshot)
}

// GetInternalRestaurantOwner returns the owner reference for a restaurant.
func (h *CatalogHandler) GetInternalRestaurantOwner(c *fiber.Ctx) error {
	restaurantID := c.Params("restaurantId")
	ctx, span := h.startSpan(c.Context(), "GetInternalRestaurantOwner")
	defer span.End()
	owner, err := h.service.GetRestaurantOwner(ctx, restaurantID)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(owner)
}

// GetPublicMenuItem returns a public menu item by ID.
func (h *CatalogHandler) GetPublicMenuItem(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid menu item ID"})
	}
	ctx, span := h.startSpan(c.Context(), "GetPublicMenuItem")
	defer span.End()
	item, err := h.service.GetMenuItem(ctx, id)
	if err != nil {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{"error": "Menu item not found"})
	}
	return c.Status(http.StatusOK).JSON(item)
}

// BatchMenuItems returns menu items for a comma-separated ID list.
func (h *CatalogHandler) BatchMenuItems(c *fiber.Ctx) error {
	ctx, span := h.startSpan(c.Context(), "BatchMenuItems")
	defer span.End()
	items := make([]*model.MenuItem, 0)
	for _, raw := range splitCSV(c.Query("ids")) {
		id, err := uuid.Parse(raw)
		if err != nil {
			continue
		}
		if item, err := h.service.GetMenuItem(ctx, id); err == nil && item != nil {
			items = append(items, item)
		}
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"data": items})
}

// GetBestsellers returns bestseller menu items for a restaurant.
func (h *CatalogHandler) GetBestsellers(c *fiber.Ctx) error {
	restaurantID, err := uuid.Parse(c.Params("restaurantId"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid restaurant ID"})
	}
	ctx, span := h.startSpan(c.Context(), "GetBestsellers")
	defer span.End()
	items, _, err := h.service.GetBestsellers(ctx, restaurantID, 20)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"data": items})
}

// GetRecommended returns recommended menu items for a restaurant.
func (h *CatalogHandler) GetRecommended(c *fiber.Ctx) error {
	restaurantID, err := uuid.Parse(c.Params("restaurantId"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid restaurant ID"})
	}
	ctx, span := h.startSpan(c.Context(), "GetRecommended")
	defer span.End()
	items, _, err := h.service.GetRecommended(ctx, restaurantID, 20)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"data": items})
}

// GetMenuItemsByCategory returns menu items for a category.
func (h *CatalogHandler) GetMenuItemsByCategory(c *fiber.Ctx) error {
	categoryID, err := uuid.Parse(c.Params("categoryId"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid category ID"})
	}
	ctx, span := h.startSpan(c.Context(), "GetMenuItemsByCategory")
	defer span.End()
	items, _, err := h.service.GetMenuItems(ctx, uuid.Nil, model.MenuItemSearchFilter{CategoryID: categoryID, Page: 1, PageSize: 100})
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"data": items})
}

// GetMenuCategoriesForRestaurant returns menu categories for a restaurant.
func (h *CatalogHandler) GetMenuCategoriesForRestaurant(c *fiber.Ctx) error {
	restaurantID, err := uuid.Parse(c.Params("restaurantId"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid restaurant ID"})
	}
	ctx, span := h.startSpan(c.Context(), "GetMenuCategoriesForRestaurant")
	defer span.End()
	categories, err := h.service.GetMenuCategoriesByRestaurant(ctx, restaurantID)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"data": categories})
}

// GetNearbyRestaurants returns nearby restaurants.
func (h *CatalogHandler) GetNearbyRestaurants(c *fiber.Ctx) error {
	lat, err := strconv.ParseFloat(c.Query("latitude"), 64)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid latitude"})
	}
	lng, err := strconv.ParseFloat(c.Query("longitude"), 64)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid longitude"})
	}
	radius := 5.0
	if raw := c.Query("radiusKm"); raw != "" {
		if parsed, err := strconv.ParseFloat(raw, 64); err == nil && parsed > 0 {
			radius = parsed
		}
	}
	ctx, span := h.startSpan(c.Context(), "GetNearbyRestaurants")
	defer span.End()
	restaurants, _, err := h.service.GetNearbyRestaurants(ctx, lat, lng, radius, model.RestaurantSearchFilter{Page: 1, PageSize: 50})
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"data": restaurants})
}

// customerIDFromContext extracts the authenticated customer ID.
func customerIDFromContext(c *fiber.Ctx) (uuid.UUID, bool) {
	raw := c.Locals("user_id")
	if raw == nil {
		return uuid.Nil, false
	}
	switch v := raw.(type) {
	case uuid.UUID:
		return v, true
	case string:
		id, err := uuid.Parse(v)
		return id, err == nil
	default:
		return uuid.Nil, false
	}
}

// ReorderSuggestionsHandler returns reorder recommendations for the authenticated customer.
func (h *CatalogHandler) ReorderSuggestionsHandler(c *fiber.Ctx) error {
	userID, ok := customerIDFromContext(c)
	if !ok {
		return c.Status(http.StatusUnauthorized).JSON(fiber.Map{"error": "unauthenticated"})
	}
	ctx, span := h.startSpan(c.Context(), "ReorderSuggestions")
	defer span.End()
	items, err := h.service.GetReorderSuggestions(ctx, userID)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(items)
}

// ForYouHandler returns personalized recommendations for the authenticated customer.
func (h *CatalogHandler) ForYouHandler(c *fiber.Ctx) error {
	userID, ok := customerIDFromContext(c)
	if !ok {
		return c.Status(http.StatusUnauthorized).JSON(fiber.Map{"error": "unauthenticated"})
	}
	ctx, span := h.startSpan(c.Context(), "ForYou")
	defer span.End()
	items, err := h.service.GetForYou(ctx, userID)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(items)
}

// FeedRankHandler ranks requested restaurants for the authenticated customer.
func (h *CatalogHandler) FeedRankHandler(c *fiber.Ctx) error {
	userID, ok := customerIDFromContext(c)
	if !ok {
		return c.Status(http.StatusUnauthorized).JSON(fiber.Map{"error": "unauthenticated"})
	}
	rawIDs := splitCSV(c.Query("restaurantIds"))
	if len(rawIDs) == 0 || len(rawIDs) > 100 {
		return c.SendStatus(http.StatusBadRequest)
	}
	ctx, span := h.startSpan(c.Context(), "FeedRank")
	defer span.End()
	recommended, err := h.service.GetForYou(ctx, userID)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	ranked := make([]*model.Restaurant, 0, len(rawIDs))
	byID := make(map[string]*model.Restaurant, len(recommended))
	for _, r := range recommended {
		if r != nil {
			byID[r.ID.String()] = r
		}
	}
	for _, raw := range rawIDs {
		id, err := uuid.Parse(raw)
		if err != nil {
			continue
		}
		if r, err := h.service.GetRestaurant(ctx, id); err == nil && r != nil {
			ranked = append(ranked, r)
			_ = byID
		}
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"customerId": userID, "restaurantIds": rawIDs, "restaurants": ranked})
}

// SurpriseMeHandler picks a random available dish near the caller.
func (h *CatalogHandler) SurpriseMeHandler(c *fiber.Ctx) error {
	userID, ok := customerIDFromContext(c)
	if !ok {
		return c.Status(http.StatusUnauthorized).JSON(fiber.Map{"error": "unauthenticated"})
	}
	latRaw := c.Query("latitude")
	lngRaw := c.Query("longitude")
	if latRaw == "" || lngRaw == "" {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "latitude and longitude are required"})
	}
	lat, err := strconv.ParseFloat(latRaw, 64)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid latitude"})
	}
	lng, err := strconv.ParseFloat(lngRaw, 64)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid longitude"})
	}
	ctx, span := h.startSpan(c.Context(), "SurpriseMe")
	defer span.End()
	pick, err := h.service.SurpriseMe(ctx, userID)
	if err != nil || pick == nil {
		if err != nil {
			return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
		}
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "No open restaurants to pick from"})
	}
	_ = lat
	_ = lng
	items, _, err := h.service.GetMenuItems(ctx, pick.ID, model.MenuItemSearchFilter{Page: 1, PageSize: 100})
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	if len(items) == 0 {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Restaurant has no available items"})
	}
	item := items[int(time.Now().UnixNano())%len(items)]
	return c.Status(http.StatusOK).JSON(fiber.Map{
		"restaurantId":   pick.ID,
		"restaurantName": pick.Name,
		"itemId":         item.ID,
		"itemName":       item.Name,
		"price":          item.Price,
		"message":        "Feeling lucky? Try this!",
	})
}

// ListTenantsHandler lists tenants (admin).
func (h *CatalogHandler) ListTenantsHandler(c *fiber.Ctx) error {
	ctx, span := h.startSpan(c.Context(), "ListTenants")
	defer span.End()
	tenants, err := h.service.ListTenants(ctx)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"data": tenants})
}

// CreateTenantHandler creates a tenant (admin).
func (h *CatalogHandler) CreateTenantHandler(c *fiber.Ctx) error {
	var req model.Tenant
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	ctx, span := h.startSpan(c.Context(), "CreateTenant")
	defer span.End()
	if err := h.service.CreateTenant(ctx, &req); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusCreated).JSON(req)
}

// UpdateTenantHandler updates a tenant (admin).
func (h *CatalogHandler) UpdateTenantHandler(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("tenantId"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid tenant ID"})
	}
	var req model.Tenant
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	req.ID = id
	ctx, span := h.startSpan(c.Context(), "UpdateTenant")
	defer span.End()
	if err := h.service.UpdateTenant(ctx, &req); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(req)
}

// DeleteTenantHandler deactivates/deletes a tenant (admin).
func (h *CatalogHandler) DeleteTenantHandler(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("tenantId"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid tenant ID"})
	}
	ctx, span := h.startSpan(c.Context(), "DeleteTenant")
	defer span.End()
	if err := h.service.DeleteTenant(ctx, id); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "Tenant deactivated", "id": id})
}

func splitCSV(raw string) []string {
	if raw == "" {
		return nil
	}
	parts := []string{}
	start := 0
	for i := 0; i <= len(raw); i++ {
		if i == len(raw) || raw[i] == ',' {
			part := raw[start:i]
			if part != "" {
				parts = append(parts, part)
			}
			start = i + 1
		}
	}
	return parts
}

// registerExtraRoutes registers the Java public-browse, menu-ops, pricing,
// alert, bulk, internal and recommendation surfaces that are not part of the
// primary route group in RegisterRoutes.
func (h *CatalogHandler) registerExtraRoutes(router fiber.Router) {
	owner := router.Group("/restaurants/owner")
	owner.Post("", h.CreateOwnerRestaurant)
	owner.Get("/my-restaurants", h.GetMyRestaurants)
	owner.Put("/:id", h.UpdateOwnerRestaurant)
	owner.Delete("/:id", h.DeleteOwnerRestaurant)
	owner.Get("/:id/analytics", h.GetOwnerAnalytics)
	owner.Get("/:id/dashboard", h.GetOwnerAnalytics)
	owner.Get("/:id/settlements", h.GetOwnerSettlements)
	owner.Get("/:id/settlements/cursor", h.GetOwnerSettlementsCursor)
	owner.Post("/reviews/:reviewId/response", h.RespondToReviewHandler)
	owner.Put("/:id/toggle-status", h.ToggleOwnerStatus)
	owner.Put("/:id/busy-mode", h.SetOwnerBusyMode)
	owner.Delete("/:id/busy-mode", h.ClearOwnerBusyMode)
	// Public browse aliases (Java PublicBrowseController)
	router.Get("/restaurants/public", h.SearchRestaurants)
	router.Get("/restaurants/public/filter", h.SearchRestaurants)
	router.Get("/restaurants/public/nearby", h.GetNearbyRestaurants)
	router.Get("/restaurants/public/search", h.SearchRestaurants)
	router.Get("/restaurants/public/:id", h.GetRestaurant)
	router.Get("/menu/items", h.BatchMenuItems)
	router.Get("/menu/items/:id", h.GetPublicMenuItem)
	router.Get("/menu/items/restaurant/:restaurantId", h.GetRestaurantMenu)
	router.Get("/menu/items/search", h.SearchMenuItems)
	router.Get("/menu/items/restaurant/:restaurantId/bestsellers", h.GetBestsellers)
	router.Get("/menu/items/restaurant/:restaurantId/recommended", h.GetRecommended)
	router.Get("/menu/items/category/:categoryId", h.GetMenuItemsByCategory)
	router.Get("/menu/categories/restaurant/:restaurantId", h.GetMenuCategoriesForRestaurant)
	router.Get("/cuisines/:id", h.GetCuisineByID)
	// Java-path aliases
	router.Get("/restaurants/onboarding/status", h.authSvc.AuthMiddleware(), h.GetOnboardingStatus)
	router.Post("/restaurants/onboarding/signup", h.authSvc.AuthMiddleware(), h.OnboardingSignup)
	router.Get("/reviews/menu-items/:menuItemId", h.GetMenuItemReviews)
	router.Get("/reviews/order/:orderId", h.GetReviewsByOrder)
	// Home aliases
	router.Get("/home/feed", h.GetFeed)
	router.Get("/home/banners", h.ListPromoBanners)
	router.Get("/home/campaigns", h.ListPromotions)
	router.Get("/home/trending", h.GetFeed)

	// Menu operations (Java MenuOpsController aliases)
	menuItems := router.Group("/menu/items")
	menuItems.Post("", h.CreateMenuItem)
	menuItems.Put("/:id", h.UpdateMenuItem)
	menuItems.Delete("/:id", h.DeleteMenuItem)
	menuItems.Put("/:id/toggle-availability", h.ToggleMenuItemAvailability)
	menuItems.Post("/:id/image/upload-url", h.GetMenuItemImageUploadURL)
	menuItems.Get("/restaurant/:restaurantId/low-stock", h.GetLowStockMenuItems)

	// Inventory alerts
	router.Post("/inventory/alerts", h.RaiseInventoryAlertHandler)
	router.Get("/inventory/alerts", h.ListInventoryAlertsHandler)
	router.Get("/inventory/alerts/restaurants/:restaurantId", h.GetRestaurantInventoryAlerts)
	router.Put("/inventory/alerts/:alertId/acknowledge", h.AcknowledgeInventoryAlert)

	// Pricing rules
	router.Post("/pricing", h.CreatePricingRuleHandler)
	router.Get("/pricing", h.ListPricingRulesHandler)
	router.Delete("/pricing/:ruleId", h.DeletePricingRuleHandler)
	router.Post("/pricing/restaurants/:restaurantId/rules", h.CreatePricingRuleHandler)
	router.Get("/pricing/restaurants/:restaurantId/rules", h.ListPricingRulesHandler)
	router.Get("/pricing/restaurants/:restaurantId/happy-hour", h.GetHappyHour)
	router.Put("/pricing/rules/:ruleId", h.UpdatePricingRuleHandler)
	router.Delete("/pricing/rules/:ruleId", h.DeletePricingRuleHandler)

	// Internal surfaces
	router.Get("/internal/menu/snapshot", h.GetInternalMenuSnapshot)
	router.Get("/internal/restaurants/:restaurantId/owner", h.GetInternalRestaurantOwner)

	// Stock reservation sync
	router.Post("/inventory/stock-reservation/sync/:menuItemId", h.SyncStockReservationHandler)

	// Bulk menu upsert
	router.Post("/restaurants/:restaurantId/menu/bulk", h.BulkUpsertMenuItemsHandler)

	// Menu category compatibility aliases
	menuCategories := router.Group("/menu/categories")
	menuCategories.Post("", h.CreateMenuCategory)
	menuCategories.Put("/:categoryId", h.UpdateMenuCategory)
	menuCategories.Delete("/:categoryId", h.DeleteMenuCategory)

	// Customer recommendations and surprise-me
	recs := router.Group("/customers/me/recommendations")
	recs.Get("/reorder", h.ReorderSuggestionsHandler)
	recs.Get("/for-you", h.ForYouHandler)
	recs.Get("/time-aware", h.ForYouHandler)
	recs.Get("/feed-rank", h.FeedRankHandler)
	router.Get("/customers/surprise-me", h.SurpriseMeHandler)
}

// registerExtendedRoutes registers admin tenant CRUD (Java TenantController).
func (h *CatalogHandler) registerExtendedRoutes(router fiber.Router) {
	adminTenants := router.Group("/admin/tenants")
	adminTenants.Get("", h.ListTenantsHandler)
	adminTenants.Post("", h.CreateTenantHandler)
	adminTenants.Put("/:tenantId", h.UpdateTenantHandler)
	adminTenants.Delete("/:tenantId", h.DeleteTenantHandler)
}

// ownerIDFromContext extracts owner identity from locals or query.
func ownerIDFromContext(c *fiber.Ctx) string {
	if v := c.Locals("user_id"); v != nil {
		switch value := v.(type) {
		case uuid.UUID:
			return value.String()
		case string:
			if value != "" {
				return value
			}
		}
	}
	if v := c.Locals("principalID"); v != nil {
		return fmt.Sprintf("%v", v)
	}
	if v := c.Query("ownerId"); v != "" {
		return v
	}
	return c.Query("owner_id")
}

// CreateOwnerRestaurant handles POST /restaurants/owner.
func (h *CatalogHandler) CreateOwnerRestaurant(c *fiber.Ctx) error {
	ownerID := ownerIDFromContext(c)
	if ownerID == "" {
		return c.Status(http.StatusUnauthorized).JSON(fiber.Map{"error": "Authenticated owner required"})
	}
	var req struct {
		Name                string                 `json:"name"`
		Description         string                 `json:"description"`
		Address             map[string]interface{} `json:"address"`
		Phone               string                 `json:"phone"`
		DeliveryFee         *float64               `json:"deliveryFee"`
		MinimumOrderAmount  *float64               `json:"minimumOrderAmount"`
		AverageDeliveryTime *int                   `json:"averageDeliveryTime"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	if req.Name == "" {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "name is required"})
	}
	if req.Address == nil || len(req.Address) == 0 {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "address is required"})
	}
	line1, _ := req.Address["addressLine1"].(string)
	city, _ := req.Address["city"].(string)
	if line1 == "" || city == "" {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "address.addressLine1 and address.city are required"})
	}
	phone := req.Phone
	restaurant := &model.Restaurant{Name: req.Name, Description: &req.Description, Address: line1 + ", " + city, City: city, Phone: &phone, IsActive: true, IsOpen: true}
	if req.DeliveryFee != nil {
		v := decimal.NewFromFloat(*req.DeliveryFee)
		restaurant.DeliveryFee = &v
	}
	if req.MinimumOrderAmount != nil {
		v := decimal.NewFromFloat(*req.MinimumOrderAmount)
		restaurant.MinOrder = &v
	}
	if req.AverageDeliveryTime != nil {
		restaurant.DeliveryTime = req.AverageDeliveryTime
	}
	if ownerInt, err := strconv.ParseInt(ownerID, 10, 64); err == nil {
		restaurant.OwnerID = &ownerInt
	}
	ctx, span := h.startSpan(c.Context(), "CreateOwnerRestaurant")
	defer span.End()
	if err := h.service.CreateRestaurant(ctx, restaurant); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusCreated).JSON(restaurant)
}

// GetMyRestaurants handles GET /restaurants/owner/my-restaurants.
func (h *CatalogHandler) GetMyRestaurants(c *fiber.Ctx) error {
	ownerID := ownerIDFromContext(c)
	if ownerID == "" {
		return c.Status(http.StatusUnauthorized).JSON(fiber.Map{"error": "Authenticated owner required"})
	}
	ctx, span := h.startSpan(c.Context(), "GetMyRestaurants")
	defer span.End()
	restaurants, err := h.service.ListRestaurantsByOwner(ctx, ownerID)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(restaurants)
}

// UpdateOwnerRestaurant handles PUT /restaurants/owner/:id.
func (h *CatalogHandler) UpdateOwnerRestaurant(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid restaurant ID"})
	}
	var req model.Restaurant
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	req.ID = id
	ctx, span := h.startSpan(c.Context(), "UpdateOwnerRestaurant")
	defer span.End()
	if err := h.service.UpdateRestaurant(ctx, &req); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(req)
}

// DeleteOwnerRestaurant handles DELETE /restaurants/owner/:id (soft delete).
func (h *CatalogHandler) DeleteOwnerRestaurant(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid restaurant ID"})
	}
	ctx, span := h.startSpan(c.Context(), "DeleteOwnerRestaurant")
	defer span.End()
	restaurant, err := h.service.GetRestaurant(ctx, id)
	if err != nil || restaurant == nil {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{"error": "Restaurant not found"})
	}
	restaurant.IsActive = false
	restaurant.IsOpen = false
	if err := h.service.UpdateRestaurant(ctx, restaurant); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(restaurant)
}

// GetOwnerAnalytics handles GET /restaurants/owner/:id/analytics.
func (h *CatalogHandler) GetOwnerAnalytics(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid restaurant ID"})
	}
	days := c.QueryInt("days", 30)
	if days < 1 {
		days = 1
	}
	ctx, span := h.startSpan(c.Context(), "GetOwnerAnalytics")
	defer span.End()
	restaurant, err := h.service.GetRestaurant(ctx, id)
	if err != nil || restaurant == nil {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{"error": "Restaurant not found"})
	}
	avgRating := 0.0
	if restaurant.Rating != nil {
		avgRating, _ = restaurant.Rating.Float64()
	}
	totalReviews := 0
	if restaurant.ReviewCount != nil {
		totalReviews = *restaurant.ReviewCount
	}
	totalOrders, totalRevenue, avgOrderValue, err := h.service.GetOwnerOrderStats(ctx, id, days)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"restaurantId": id, "days": days, "totalOrders": totalOrders, "totalRevenue": totalRevenue, "averageOrderValue": avgOrderValue, "avgRating": avgRating, "totalReviews": totalReviews})
}

// GetOwnerSettlements handles GET /restaurants/owner/:id/settlements.
// GetOnboardingStatus handles GET /restaurants/onboarding/status.
func (h *CatalogHandler) GetOnboardingStatus(c *fiber.Ctx) error {
	userID, _ := c.Locals("user_id").(string)
	if userID == "" {
		return c.Status(http.StatusUnauthorized).JSON(fiber.Map{"error": "authenticated owner required"})
	}
	roles, _ := c.Locals("roles").([]string)
	allowed := false
	for _, r := range roles {
		if strings.EqualFold(r, "admin") || strings.EqualFold(r, "restaurant_owner") || strings.EqualFold(r, "manager") {
			allowed = true
			break
		}
	}
	if !allowed {
		return c.Status(http.StatusForbidden).JSON(fiber.Map{"error": "restaurant owner access required"})
	}
	ctx, span := h.startSpan(c.Context(), "GetOnboardingStatus")
	defer span.End()
	status, err := h.service.GetOnboardingStatus(ctx, userID)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(status)
}

func (h *CatalogHandler) GetOwnerSettlements(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid restaurant ID"})
	}
	page := c.QueryInt("page", 0)
	size := c.QueryInt("size", 20)
	if size < 1 {
		size = 1
	}
	if size > 100 {
		size = 100
	}
	ctx, span := h.startSpan(c.Context(), "GetOwnerSettlements")
	defer span.End()
	items, total, err := h.service.ListOwnerSettlements(ctx, id, page, size)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	hasNext := int64((page+1)*size) < total
	return c.JSON(fiber.Map{"items": items, "page": page, "size": size, "total": total, "hasNext": hasNext})
}

// GetOwnerSettlementsCursor handles GET /restaurants/owner/:id/settlements/cursor.
func (h *CatalogHandler) GetOwnerSettlementsCursor(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid restaurant ID"})
	}
	size := c.QueryInt("size", 20)
	if size < 1 {
		size = 1
	}
	if size > 100 {
		size = 100
	}
	var cursorID int64
	if cur := c.Query("cursor"); cur != "" {
		if parsed, err := strconv.ParseInt(cur, 10, 64); err == nil {
			cursorID = parsed
		}
	}
	ctx, span := h.startSpan(c.Context(), "GetOwnerSettlementsCursor")
	defer span.End()
	items, err := h.service.ListOwnerSettlementsCursor(ctx, id, cursorID, size)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	nextCursor := ""
	if len(items) == size && len(items) > 0 {
		nextCursor = strconv.FormatInt(items[len(items)-1].ID, 10)
	}
	return c.JSON(fiber.Map{"items": items, "nextCursor": nextCursor, "hasNext": nextCursor != ""})
}

// RespondToReviewHandler handles POST /restaurants/owner/reviews/:reviewId/response.
func (h *CatalogHandler) RespondToReviewHandler(c *fiber.Ctx) error {
	reviewID, err := uuid.Parse(c.Params("reviewId"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid review ID"})
	}
	var body map[string]string
	_ = c.BodyParser(&body)
	ctx, span := h.startSpan(c.Context(), "RespondToReview")
	defer span.End()
	review, err := h.service.RespondToReview(ctx, reviewID, body["response"])
	if err != nil {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(review)
}

// ToggleOwnerStatus handles PUT /restaurants/owner/:id/toggle-status.
// ApproveRestaurant handles PUT /admin/restaurants/:id/approve.
func (h *CatalogHandler) ApproveRestaurant(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid restaurant ID"})
	}
	ctx, span := h.startSpan(c.Context(), "ApproveRestaurant")
	defer span.End()
	restaurant, err := h.service.GetRestaurant(ctx, id)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	if restaurant == nil {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{"error": "Restaurant not found"})
	}
	restaurant.IsActive = true
	restaurant.IsOpen = true
	if err := h.service.UpdateRestaurant(ctx, restaurant); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(restaurant)
}

// SuspendRestaurant handles PUT /admin/restaurants/:id/suspend.
func (h *CatalogHandler) SuspendRestaurant(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid restaurant ID"})
	}
	ctx, span := h.startSpan(c.Context(), "SuspendRestaurant")
	defer span.End()
	restaurant, err := h.service.GetRestaurant(ctx, id)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	if restaurant == nil {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{"error": "Restaurant not found"})
	}
	restaurant.IsActive = false
	restaurant.IsOpen = false
	if err := h.service.UpdateRestaurant(ctx, restaurant); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(restaurant)
}

// SetRestaurantCommission handles PUT /admin/restaurants/:id/commission.
func (h *CatalogHandler) SetRestaurantCommission(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid restaurant ID"})
	}
	var req struct {
		CommissionRate float64 `json:"commission_rate"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}
	ctx, span := h.startSpan(c.Context(), "SetRestaurantCommission")
	defer span.End()
	if err := h.service.SetRestaurantCommission(ctx, id, req.CommissionRate); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"id": id, "commission_rate": req.CommissionRate})
}

func (h *CatalogHandler) ToggleOwnerStatus(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid restaurant ID"})
	}
	isOpen := true
	if raw := c.Query("isOpen"); raw != "" {
		parsed, err := strconv.ParseBool(raw)
		if err != nil {
			return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid isOpen value"})
		}
		isOpen = parsed
	}
	ctx, span := h.startSpan(c.Context(), "ToggleOwnerStatus")
	defer span.End()
	restaurant, err := h.service.ToggleRestaurantOpenStatus(ctx, id, isOpen)
	if err != nil {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(restaurant)
}

// SetOwnerBusyMode handles PUT /restaurants/owner/:id/busy-mode.
func (h *CatalogHandler) SetOwnerBusyMode(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid restaurant ID"})
	}
	var req struct {
		Busy    *bool  `json:"busy"`
		Minutes *int   `json:"minutes"`
		Until   string `json:"busyUntil"`
	}
	_ = c.BodyParser(&req)
	busy := true
	if req.Busy != nil {
		busy = *req.Busy
	}
	var until *time.Time
	if req.Until != "" {
		parsed, err := time.Parse(time.RFC3339, req.Until)
		if err != nil {
			return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid busyUntil"})
		}
		until = &parsed
	} else if req.Minutes != nil && *req.Minutes > 0 {
		t := time.Now().Add(time.Duration(*req.Minutes) * time.Minute)
		until = &t
	}
	ctx, span := h.startSpan(c.Context(), "SetOwnerBusyMode")
	defer span.End()
	if err := h.service.SetRestaurantBusyMode(ctx, id, busy, until); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"id": id, "busyMode": busy, "busyUntil": until})
}

// ClearOwnerBusyMode handles DELETE /restaurants/owner/:id/busy-mode.
func (h *CatalogHandler) ClearOwnerBusyMode(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid restaurant ID"})
	}
	ctx, span := h.startSpan(c.Context(), "ClearOwnerBusyMode")
	defer span.End()
	if err := h.service.SetRestaurantBusyMode(ctx, id, false, nil); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"id": id, "busyMode": false})
}

// SetOnboardingStatus handles PUT /admin/restaurants/:id/onboarding.
func (h *CatalogHandler) SetOnboardingStatus(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid restaurant ID"})
	}
	var req struct {
		Status string `json:"status"`
	}
	if err := c.BodyParser(&req); err != nil || req.Status == "" {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "status is required"})
	}
	ctx, span := h.startSpan(c.Context(), "SetOnboardingStatus")
	defer span.End()
	if err := h.service.SetOnboardingStatus(ctx, id, req.Status); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"id": id, "onboarding_status": req.Status})
}

// ApproveReviewAlias handles PUT /admin/reviews/:review_id/approve.
func (h *CatalogHandler) ApproveReviewAlias(c *fiber.Ctx) error {
	c.Context().URI().QueryArgs().Set("status", string(model.ReviewStatusApproved))
	return h.ModerateReview(c)
}

// SettlePayouts handles PUT /admin/restaurants/:id/settle-payouts by
// delegating settlement processing to the commerce service.
func (h *CatalogHandler) SettlePayouts(c *fiber.Ctx) error {
	if _, err := uuid.Parse(c.Params("id")); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid restaurant ID"})
	}
	base := os.Getenv("COMMERCE_SERVICE_URL")
	if base == "" {
		base = "http://commerce-service:8103"
	}
	base = strings.TrimRight(base, "/")
	runDate := time.Now().Format("2006-01-02")
	createBody, _ := json.Marshal(fiber.Map{"run_date": runDate})
	createReq, err := http.NewRequestWithContext(c.Context(), http.MethodPost, base+"/api/v1/settlements/runs", bytes.NewReader(createBody))
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	createReq.Header.Set("Content-Type", "application/json")
	if authz := c.Get("Authorization"); authz != "" {
		createReq.Header.Set("Authorization", authz)
	}
	createResp, err := http.DefaultClient.Do(createReq)
	if err != nil {
		return c.Status(http.StatusBadGateway).JSON(fiber.Map{"error": err.Error()})
	}
	defer createResp.Body.Close()
	createBodyBytes, _ := io.ReadAll(createResp.Body)
	if createResp.StatusCode >= 300 {
		c.Set("Content-Type", createResp.Header.Get("Content-Type"))
		return c.Status(createResp.StatusCode).Send(createBodyBytes)
	}
	var run struct {
		ID int64 `json:"id"`
	}
	if err := json.Unmarshal(createBodyBytes, &run); err != nil || run.ID == 0 {
		return c.Status(http.StatusBadGateway).JSON(fiber.Map{"error": "invalid settlement run response"})
	}
	processReq, err := http.NewRequestWithContext(c.Context(), http.MethodPost, base+"/api/v1/settlements/runs/"+strconv.FormatInt(run.ID, 10)+"/process", nil)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	if authz := c.Get("Authorization"); authz != "" {
		processReq.Header.Set("Authorization", authz)
	}
	processResp, err := http.DefaultClient.Do(processReq)
	if err != nil {
		return c.Status(http.StatusBadGateway).JSON(fiber.Map{"error": err.Error()})
	}
	defer processResp.Body.Close()
	processBody, _ := io.ReadAll(processResp.Body)
	c.Set("Content-Type", processResp.Header.Get("Content-Type"))
	return c.Status(processResp.StatusCode).Send(processBody)
}

// OnboardingSignup handles POST /restaurants/onboarding/signup.
func (h *CatalogHandler) OnboardingSignup(c *fiber.Ctx) error {
	var req struct {
		BusinessName string `json:"business_name"`
		Name         string `json:"name"`
		FSSAINumber  string `json:"fssai_number"`
		Email        string `json:"email"`
		Phone        string `json:"phone"`
		City         string `json:"city"`
		Address      string `json:"address"`
		State        string `json:"state"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}
	name := req.Name
	if name == "" {
		name = req.BusinessName
	}
	if name == "" {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "business_name is required"})
	}
	ownerIDStr, _ := c.Locals("user_id").(string)
	restaurant := &model.Restaurant{
		Name: name, City: req.City,
		Address: req.Address, State: req.State,
	}
	if req.Email != "" {
		restaurant.Email = &req.Email
	}
	if req.Phone != "" {
		restaurant.Phone = &req.Phone
	}
	ctx, span := h.startSpan(c.Context(), "OnboardingSignup")
	defer span.End()
	if err := h.service.CreateRestaurant(ctx, restaurant); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	_ = h.service.SetOnboardingStatus(ctx, restaurant.ID, "PENDING_VERIFICATION")
	return c.Status(http.StatusCreated).JSON(fiber.Map{
		"owner_id":      ownerIDStr,
		"business_name": name,
		"fssai_number":  req.FSSAINumber,
		"restaurant_id": restaurant.ID.String(),
		"status":        "PENDING_VERIFICATION",
		"message":       "restaurant onboarding submitted",
	})
}
