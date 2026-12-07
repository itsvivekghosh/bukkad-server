package handler

import (
	"context"
	"net/http"
	"strconv"
	"time"

	"github.com/bhukkad/catalog/internal/model"
	"github.com/bhukkad/catalog/internal/service"
	"github.com/bhukkad/platform/observability/tracing"
	"go.opentelemetry.io/otel/trace"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type AuthServiceInterface interface {
	AuthMiddleware() fiber.Handler
	RequireAnyRoleMiddleware(roles ...string) fiber.Handler
}

type CatalogHandler struct {
	service   *service.CatalogService
	authSvc   AuthServiceInterface
	metrics   interface{}
	tracer    trace.Tracer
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

	// Protected routes
	protected := router.Group("")
	// // protected.Use(h.authSvc.AuthMiddleware())
	
	// Restaurant management
	adminRestaurants := protected.Group("/admin/restaurants")
	// adminRestaurants.Use(h.authSvc.RequireAnyRoleMiddleware("admin", "manager"))
	adminRestaurants.Post("", h.CreateRestaurant)
	adminRestaurants.Put("/:id", h.UpdateRestaurant)
	adminRestaurants.Delete("/:id", h.DeleteRestaurant)

	// Category management
	categories := protected.Group("/categories")
	// categories.Use(h.authSvc.RequireAnyRoleMiddleware("admin", "manager"))
	categories.Post("", h.CreateCategory)
	categories.Get("/restaurant/:restaurant_id", h.GetCategories)

	// Cuisine management (admin only)
	adminCuisines := protected.Group("/admin/cuisines")
	// adminCuisines.Use(h.authSvc.RequireAnyRoleMiddleware("admin"))
	adminCuisines.Post("", h.CreateCuisine)

	// Menu item management
	menuItems := protected.Group("/menu-items")
	// menuItems.Use(h.authSvc.RequireAnyRoleMiddleware("admin", "manager"))
	menuItems.Post("", h.CreateMenuItem)
	menuItems.Put("/:id", h.UpdateMenuItem)
	menuItems.Delete("/:id", h.DeleteMenuItem)

	// Inventory management
	inventory := protected.Group("/inventory")
	// inventory.Use(h.authSvc.RequireAnyRoleMiddleware("admin", "manager"))
	inventory.Get("/:menu_item_id", h.GetInventory)
	inventory.Put("/:menu_item_id", h.UpdateInventory)
	inventory.Post("/:menu_item_id/reserve", h.ReserveStock)
	inventory.Post("/:menu_item_id/release", h.ReleaseStock)

	// Review endpoints (customer)
	reviews := protected.Group("/reviews")
	// reviews.Use(h.authSvc.RequireAnyRoleMiddleware("customer", "admin"))
	reviews.Post("", h.SubmitReview)
	reviews.Get("/my-reviews", h.ListMyReviews)
	reviews.Delete("/:review_id", h.DeleteReview)

	// Review moderation (admin)
	adminReviews := protected.Group("/admin/reviews")
	// adminReviews.Use(h.authSvc.RequireAnyRoleMiddleware("admin"))
	adminReviews.Put("/:review_id/moderate", h.ModerateReview)

	// Menu category CRUD (owner-or-admin)
	menuCategories := protected.Group("/menu-categories")
	// menuCategories.Use(h.authSvc.RequireAnyRoleMiddleware("admin", "manager"))
	menuCategories.Post("", h.CreateMenuCategory)
	menuCategories.Get("", h.ListMenuCategories)
	menuCategories.Put("/:id", h.UpdateMenuCategory)
	menuCategories.Delete("/:id", h.DeleteMenuCategory)

	// Promotion CRUD (owner-or-admin)
	promotions := protected.Group("/promotions")
	// promotions.Use(h.authSvc.RequireAnyRoleMiddleware("admin", "manager"))
	promotions.Post("", h.CreatePromotion)
	promotions.Get("", h.ListPromotions)
	promotions.Get("/:id", h.GetPromotion)
	promotions.Put("/:id", h.UpdatePromotion)
	promotions.Delete("/:id", h.DeletePromotion)

	// Promotion evaluation (customer or admin)
	promoEvaluation := protected.Group("/promotion-evaluation")
	// promoEvaluation.Use(h.authSvc.RequireAnyRoleMiddleware("customer", "admin"))
	promoEvaluation.Post("", h.EvaluatePromotion)

	// Menu versioning (owner-or-admin)
	menuVersions := protected.Group("/menu-versions")
	// menuVersions.Use(h.authSvc.RequireAnyRoleMiddleware("admin", "manager"))
	menuVersions.Post("", h.SnapshotMenuVersion)
	menuVersions.Get("", h.GetMenuVersionHistory)
	menuVersions.Get("/:id", h.GetMenuVersion)
	menuVersions.Post("/:id/publish", h.PublishMenuVersion)
	menuVersions.Get("/:id/preview", h.PreviewMenuVersion)

	// Promo banner CRUD (admin)
	promoBanners := protected.Group("/admin/promo-banners")
	// promoBanners.Use(h.authSvc.RequireAnyRoleMiddleware("admin"))
	promoBanners.Post("", h.CreatePromoBanner)
	promoBanners.Get("", h.ListPromoBanners)
	promoBanners.Get("/:id", h.GetPromoBanner)
	promoBanners.Put("/:id", h.UpdatePromoBanner)
	promoBanners.Delete("/:id", h.DeletePromoBanner)

	// Inventory stock reservation (service-to-service or admin)
	stockReservations := protected.Group("/stock-reservations")
	// stockReservations.Use(h.authSvc.RequireAnyRoleMiddleware("service", "admin", "manager"))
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

// GetRestaurantMenu returns the menu for a restaurant
func (h *CatalogHandler) GetRestaurantMenu(c *fiber.Ctx) error {
	if h.service == nil {
		return c.Status(http.StatusServiceUnavailable).JSON(fiber.Map{"error": "service unavailable"})
	}
	
	idStr := c.Params("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid restaurant ID"})
	}

	var filter model.MenuItemSearchFilter
	if err := c.QueryParser(&filter); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	ctx, span := h.startSpan(c.Context(), "GetRestaurantMenu")
	defer span.End()

	items, total, err := h.service.GetMenuItems(ctx, id, filter)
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
		"total":      total,
	})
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

// ReserveStock reserves stock for a menu item
func (h *CatalogHandler) ReserveStock(c *fiber.Ctx) error {
	idStr := c.Params("menu_item_id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid menu item ID"})
	}

	var req struct {
		Quantity int `json:"quantity" binding:"required,min=1"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	ctx, span := h.startSpan(c.Context(), "ReserveStock")
	defer span.End()

	if err := h.service.ReserveStock(ctx, id, req.Quantity); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "Stock reserved successfully"})
}

// ReleaseStock releases reserved stock for a menu item
func (h *CatalogHandler) ReleaseStock(c *fiber.Ctx) error {
	idStr := c.Params("menu_item_id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid menu item ID"})
	}

	var req struct {
		Quantity int `json:"quantity" binding:"required,min=1"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	ctx, span := h.startSpan(c.Context(), "ReleaseStock")
	defer span.End()

	if err := h.service.ReleaseStock(ctx, id, req.Quantity); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "Stock released successfully"})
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

// GetMenuVersion returns a single menu version.
func (h *CatalogHandler) GetMenuVersion(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid version ID"})
	}

	ctx, span := h.startSpan(c.Context(), "GetMenuVersion")
	defer span.End()

	version, err := h.service.GetMenuVersion(ctx, id)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	if version == nil {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{"error": "Menu version not found"})
	}
	return c.Status(http.StatusOK).JSON(version)
}

// PublishMenuVersion promotes a draft version to published.
func (h *CatalogHandler) PublishMenuVersion(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid version ID"})
	}

	ctx, span := h.startSpan(c.Context(), "PublishMenuVersion")
	defer span.End()

	version, err := h.service.PublishMenuVersion(ctx, id)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(version)
}

// PreviewMenuVersion renders a version's snapshot without publishing it.
func (h *CatalogHandler) PreviewMenuVersion(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid version ID"})
	}

	ctx, span := h.startSpan(c.Context(), "PreviewMenuVersion")
	defer span.End()

	snapshot, err := h.service.PreviewMenuVersion(ctx, id)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(snapshot)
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
	ID             uuid.UUID       `json:"id"`
	RestaurantID   uuid.UUID       `json:"restaurant_id"`
	CustomerID     uuid.UUID       `json:"customer_id,omitempty"`
	Rating         int             `json:"rating"`
	Comment        string          `json:"comment,omitempty"`
	FoodRating     *int            `json:"food_rating,omitempty"`
	DeliveryRating *int            `json:"delivery_rating,omitempty"`
	Images         []string        `json:"images,omitempty"`
	Status         string          `json:"status"`
	OwnerResponse  string          `json:"owner_response,omitempty"`
	CreatedAt      time.Time       `json:"created_at"`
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

	// Get customer ID from auth context (simplified - would use auth middleware in production)
	customerID := c.Locals("user_id")
	if customerID == nil {
		return c.Status(http.StatusUnauthorized).JSON(fiber.Map{"error": "unauthenticated"})
	}

	review := &model.Review{
		RestaurantID:   req.RestaurantID,
		CustomerID:     customerID.(uuid.UUID),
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

	reviews, total, err := h.service.ListReviewsByCustomer(ctx, customerID.(uuid.UUID), page, pageSize)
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

// ModerateReview moderates a review (admin).
func (h *CatalogHandler) ModerateReview(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("review_id"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid review ID"})
	}

	status := c.Query("status")
	if status != string(model.ReviewStatusApproved) && status != string(model.ReviewStatusRejected) {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid status, must be APPROVED or REJECTED"})
	}

	ctx, span := h.startSpan(c.Context(), "ModerateReview")
	defer span.End()

	review, err := h.service.ModerateReview(ctx, id, model.ReviewStatus(status))
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusOK).JSON(toPublicReviewResponse(review, true))
}

// DeleteReview deletes a review (customer or admin).
func (h *CatalogHandler) DeleteReview(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("review_id"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid review ID"})
	}

	ctx, span := h.startSpan(c.Context(), "DeleteReview")
	defer span.End()

	if err := h.service.DeleteReview(ctx, id); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{"id": id, "deleted": true})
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

// SearchMenuItems searches menu items (public).
func (h *CatalogHandler) SearchMenuItems(c *fiber.Ctx) error {
	keyword := c.Query("q")
	limit := 20
	if l := c.Query("limit"); l != "" {
		if parsed, err := strconv.Atoi(l); err == nil && parsed > 0 && parsed <= 100 {
			limit = parsed
		}
	}

	ctx, span := h.startSpan(c.Context(), "SearchMenuItems")
	defer span.End()

	result, err := h.service.SearchMenuItems(ctx, keyword, limit)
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
}