package handler

import (
	"net/http"
	"strconv"
	"time"

	"github.com/bhukkad/catalog-go/internal/model"
	"github.com/bhukkad/catalog-go/internal/service"
	"github.com/bhukkad/platform-go/v2/auth"
	"github.com/bhukkad/platform-go/v2/observability/metrics"
	"github.com/bhukkad/platform-go/v2/observability/tracing"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type CatalogHandler struct {
	service   *service.CatalogService
	authSvc   *auth.AuthService
	metrics   *metrics.Metrics
	tracer    *tracing.Tracer
}

func NewCatalogHandler(svc *service.CatalogService, authSvc *auth.AuthService, metrics *metrics.Metrics, tracer *tracing.Tracer) *CatalogHandler {
	return &CatalogHandler{
		service: svc,
		authSvc: authSvc,
		metrics: metrics,
		tracer:  tracer,
	}
}

func (h *CatalogHandler) RegisterRoutes(router *gin.RouterGroup) {
	// Public routes
	restaurants := router.Group("/restaurants")
	restaurants.GET("", h.SearchRestaurants)
	restaurants.GET("/:id", h.GetRestaurant)
	restaurants.GET("/:id/menu", h.GetRestaurantMenu)

	// Public cuisine endpoints
	cuisines := router.Group("/cuisines")
	cuisines.GET("", h.ListCuisines)

	// Public review endpoints
	router.GET("/reviews/restaurant/:restaurant_id", h.ListReviewsByRestaurant)
	router.GET("/search", h.UnifiedSearch)
	router.GET("/search/suggest", h.SearchSuggest)
	router.GET("/promo-banners", h.ListPromoBanners)
	router.GET("/feed", h.GetFeed)
	router.GET("/search/autocomplete", h.Autocomplete)

	// Protected routes
	protected := router.Group("")
	protected.Use(h.authSvc.AuthMiddleware())
	
	// Restaurant management
	adminRestaurants := protected.Group("/admin/restaurants")
	adminRestaurants.Use(h.authSvc.RequireAnyRoleMiddleware("admin", "manager"))
	adminRestaurants.POST("", h.CreateRestaurant)
	adminRestaurants.PUT("/:id", h.UpdateRestaurant)
	adminRestaurants.DELETE("/:id", h.DeleteRestaurant)

	// Category management
	categories := protected.Group("/categories")
	categories.Use(h.authSvc.RequireAnyRoleMiddleware("admin", "manager"))
	categories.POST("", h.CreateCategory)
	categories.GET("/restaurant/:restaurant_id", h.GetCategories)

	// Cuisine management (admin only)
	adminCuisines := protected.Group("/admin/cuisines")
	adminCuisines.Use(h.authSvc.RequireAnyRoleMiddleware("admin"))
	adminCuisines.POST("", h.CreateCuisine)

	// Menu item management
	menuItems := protected.Group("/menu-items")
	menuItems.Use(h.authSvc.RequireAnyRoleMiddleware("admin", "manager"))
	menuItems.POST("", h.CreateMenuItem)
	menuItems.PUT("/:id", h.UpdateMenuItem)
	menuItems.DELETE("/:id", h.DeleteMenuItem)

	// Inventory management
	inventory := protected.Group("/inventory")
	inventory.Use(h.authSvc.RequireAnyRoleMiddleware("admin", "manager"))
	inventory.GET("/:menu_item_id", h.GetInventory)
	inventory.PUT("/:menu_item_id", h.UpdateInventory)
	inventory.POST("/:menu_item_id/reserve", h.ReserveStock)
	inventory.POST("/:menu_item_id/release", h.ReleaseStock)

	// Review endpoints (customer)
	reviews := protected.Group("/reviews")
	reviews.Use(h.authSvc.RequireAnyRoleMiddleware("customer", "admin"))
	reviews.POST("", h.SubmitReview)
	reviews.GET("/my-reviews", h.ListMyReviews)
	reviews.DELETE("/:review_id", h.DeleteReview)

	// Review moderation (admin)
	adminReviews := protected.Group("/admin/reviews")
	adminReviews.Use(h.authSvc.RequireAnyRoleMiddleware("admin"))
	adminReviews.PUT("/:review_id/moderate", h.ModerateReview)

	// Menu category CRUD (owner-or-admin)
	menuCategories := protected.Group("/menu-categories")
	menuCategories.Use(h.authSvc.RequireAnyRoleMiddleware("admin", "manager"))
	menuCategories.POST("", h.CreateMenuCategory)
	menuCategories.GET("", h.ListMenuCategories)
	menuCategories.PUT("/:id", h.UpdateMenuCategory)
	menuCategories.DELETE("/:id", h.DeleteMenuCategory)

	// Promotion CRUD (owner-or-admin)
	promotions := protected.Group("/promotions")
	promotions.Use(h.authSvc.RequireAnyRoleMiddleware("admin", "manager"))
	promotions.POST("", h.CreatePromotion)
	promotions.GET("", h.ListPromotions)
	promotions.GET("/:id", h.GetPromotion)
	promotions.PUT("/:id", h.UpdatePromotion)
	promotions.DELETE("/:id", h.DeletePromotion)

	// Promotion evaluation (customer or admin)
	promoEvaluation := protected.Group("/promotion-evaluation")
	promoEvaluation.Use(h.authSvc.RequireAnyRoleMiddleware("customer", "admin"))
	promoEvaluation.POST("", h.EvaluatePromotion)

	// Menu versioning (owner-or-admin)
	menuVersions := protected.Group("/menu-versions")
	menuVersions.Use(h.authSvc.RequireAnyRoleMiddleware("admin", "manager"))
	menuVersions.POST("", h.SnapshotMenuVersion)
	menuVersions.GET("", h.GetMenuVersionHistory)
	menuVersions.GET("/:id", h.GetMenuVersion)
	menuVersions.POST("/:id/publish", h.PublishMenuVersion)
	menuVersions.GET("/:id/preview", h.PreviewMenuVersion)

	// Promo banner CRUD (admin)
	promoBanners := protected.Group("/admin/promo-banners")
	promoBanners.Use(h.authSvc.RequireAnyRoleMiddleware("admin"))
	promoBanners.POST("", h.CreatePromoBanner)
	promoBanners.GET("", h.ListPromoBanners)
	promoBanners.GET("/:id", h.GetPromoBanner)
	promoBanners.PUT("/:id", h.UpdatePromoBanner)
	promoBanners.DELETE("/:id", h.DeletePromoBanner)

	// Inventory stock reservation (service-to-service or admin)
	stockReservations := protected.Group("/stock-reservations")
	stockReservations.Use(h.authSvc.RequireAnyRoleMiddleware("service", "admin", "manager"))
	stockReservations.GET("/enabled", h.StockReservationEnabled)
	stockReservations.GET("/active/:menu_item_id", h.GetActiveReservations)
	stockReservations.POST("/reserve", h.ReserveStockItems)
	stockReservations.POST("/release", h.ReleaseStockItems)
	stockReservations.POST("/expire", h.ExpireReservations)

	// Extra routes (variants, ratings, images, low-stock, nearby, status/hours, etc.)
	h.registerExtraRoutes(protected)

	// Extended routes (pricing, alerts, tenants, bulk, recommendations, surprise-me)
	h.registerExtendedRoutes(protected)
}

// SearchRestaurants handles restaurant search
func (h *CatalogHandler) SearchRestaurants(c *gin.Context) {
	var filter model.RestaurantSearchFilter
	
	if err := c.ShouldBindQuery(&filter); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "SearchRestaurants")
	defer span.End()

	restaurants, total, err := h.service.SearchRestaurants(ctx, filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	h.metrics.RecordOrderCreated("search", "catalog")

	c.JSON(http.StatusOK, gin.H{
		"data":  restaurants,
		"total": total,
		"page":  filter.Page,
		"size":  filter.PageSize,
	})
}

// GetRestaurant returns a restaurant by ID
func (h *CatalogHandler) GetRestaurant(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid restaurant ID"})
		return
	}

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "GetRestaurant")
	defer span.End()

	restaurant, err := h.service.GetRestaurant(ctx, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if restaurant == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Restaurant not found"})
		return
	}

	c.JSON(http.StatusOK, restaurant)
}

// ListCuisines returns all cuisines
func (h *CatalogHandler) ListCuisines(c *gin.Context) {
	ctx, span := h.tracer.StartSpan(c.Request.Context(), "ListCuisines")
	defer span.End()

	cuisines, err := h.service.GetAllCuisines(ctx)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, cuisines)
}

// CreateCuisine creates a new cuisine (admin only)
func (h *CatalogHandler) CreateCuisine(c *gin.Context) {
	var req struct {
		Name string `json:"name" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "CreateCuisine")
	defer span.End()

	cuisine, err := h.service.CreateCuisine(ctx, req.Name)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, cuisine)
}

// GetRestaurantMenu returns the menu for a restaurant
func (h *CatalogHandler) GetRestaurantMenu(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid restaurant ID"})
		return
	}

	var filter model.MenuItemSearchFilter
	if err := c.ShouldBindQuery(&filter); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "GetRestaurantMenu")
	defer span.End()

	items, total, err := h.service.GetMenuItems(ctx, id, filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	categories, err := h.service.GetCategoriesByRestaurant(ctx, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"categories": categories,
		"items":      items,
		"total":      total,
	})
}

// CreateRestaurant creates a new restaurant
func (h *CatalogHandler) CreateRestaurant(c *gin.Context) {
	var req model.Restaurant
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "CreateRestaurant")
	defer span.End()

	if err := h.service.CreateRestaurant(ctx, &req); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	h.metrics.RecordOrderCreated("restaurant", "catalog")

	c.JSON(http.StatusCreated, req)
}

// UpdateRestaurant updates a restaurant
func (h *CatalogHandler) UpdateRestaurant(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid restaurant ID"})
		return
	}

	var req model.Restaurant
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	req.ID = id

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "UpdateRestaurant")
	defer span.End()

	if err := h.service.UpdateRestaurant(ctx, &req); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, req)
}

// DeleteRestaurant deletes a restaurant
func (h *CatalogHandler) DeleteRestaurant(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid restaurant ID"})
		return
	}

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "DeleteRestaurant")
	defer span.End()

	if err := h.service.DeleteRestaurant(ctx, id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	h.metrics.RecordOrderCancelled("restaurant_deleted", "catalog")

	c.JSON(http.StatusOK, gin.H{"message": "Restaurant deleted successfully"})
}

// CreateCategory creates a new category
func (h *CatalogHandler) CreateCategory(c *gin.Context) {
	var req model.Category
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "CreateCategory")
	defer span.End()

	if err := h.service.CreateCategory(ctx, &req); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	h.metrics.RecordOrderCreated("category", "catalog")

	c.JSON(http.StatusCreated, req)
}

// GetCategories returns categories for a restaurant
func (h *CatalogHandler) GetCategories(c *gin.Context) {
	idStr := c.Param("restaurant_id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid restaurant ID"})
		return
	}

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "GetCategories")
	defer span.End()

	categories, err := h.service.GetCategoriesByRestaurant(ctx, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, categories)
}

// CreateMenuItem creates a new menu item
func (h *CatalogHandler) CreateMenuItem(c *gin.Context) {
	var req model.MenuItem
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "CreateMenuItem")
	defer span.End()

	if err := h.service.CreateMenuItem(ctx, &req); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	h.metrics.RecordOrderCreated("menu_item", "catalog")

	c.JSON(http.StatusCreated, req)
}

// UpdateMenuItem updates a menu item
func (h *CatalogHandler) UpdateMenuItem(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid menu item ID"})
		return
	}

	var req model.MenuItem
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	req.ID = id

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "UpdateMenuItem")
	defer span.End()

	if err := h.service.UpdateMenuItem(ctx, &req); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, req)
}

// DeleteMenuItem deletes a menu item
func (h *CatalogHandler) DeleteMenuItem(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid menu item ID"})
		return
	}

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "DeleteMenuItem")
	defer span.End()

	if err := h.service.DeleteMenuItem(ctx, id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Menu item deleted"})
}

// GetInventory returns inventory for a menu item
func (h *CatalogHandler) GetInventory(c *gin.Context) {
	idStr := c.Param("menu_item_id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid menu item ID"})
		return
	}

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "GetInventory")
	defer span.End()

	inventory, err := h.service.GetInventory(ctx, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if inventory == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Inventory not found"})
		return
	}

	c.JSON(http.StatusOK, inventory)
}

// UpdateInventory updates inventory for a menu item
func (h *CatalogHandler) UpdateInventory(c *gin.Context) {
	idStr := c.Param("menu_item_id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid menu item ID"})
		return
	}

	var req model.Inventory
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	req.MenuItemID = id

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "UpdateInventory")
	defer span.End()

	if err := h.service.UpdateInventory(ctx, &req); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, req)
}

// ReserveStock reserves stock for a menu item
func (h *CatalogHandler) ReserveStock(c *gin.Context) {
	idStr := c.Param("menu_item_id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid menu item ID"})
		return
	}

	var req struct {
		Quantity int `json:"quantity" binding:"required,min=1"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "ReserveStock")
	defer span.End()

	if err := h.service.ReserveStock(ctx, id, req.Quantity); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Stock reserved successfully"})
}

// ReleaseStock releases reserved stock for a menu item
func (h *CatalogHandler) ReleaseStock(c *gin.Context) {
	idStr := c.Param("menu_item_id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid menu item ID"})
		return
	}

	var req struct {
		Quantity int `json:"quantity" binding:"required,min=1"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "ReleaseStock")
	defer span.End()

	if err := h.service.ReleaseStock(ctx, id, req.Quantity); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Stock released successfully"})
}

// ---------------------------------------------------------------------------
// Extended handlers: autocomplete, feed, menu categories, promotions,
// menu versions, inventory reservations.
// ---------------------------------------------------------------------------

// Autocomplete returns ranked menu-name suggestions for a prefix.
func (h *CatalogHandler) Autocomplete(c *gin.Context) {
	prefix := c.Query("q")
	limit := 8
	if raw := c.Query("limit"); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil {
			limit = parsed
		}
	}

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "Autocomplete")
	defer span.End()

	suggestions, err := h.service.Suggest(ctx, prefix, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": suggestions})
}

// GetFeed returns the ranked home feed of active restaurants.
func (h *CatalogHandler) GetFeed(c *gin.Context) {
	ctx, span := h.tracer.StartSpan(c.Request.Context(), "GetFeed")
	defer span.End()

	items, err := h.service.GetFeed(ctx)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": items})
}

// CreateMenuCategory creates a new menu category.
func (h *CatalogHandler) CreateMenuCategory(c *gin.Context) {
	var req model.MenuCategory
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "CreateMenuCategory")
	defer span.End()

	if err := h.service.CreateMenuCategory(ctx, &req); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, req)
}

// ListMenuCategories returns menu categories for a restaurant.
func (h *CatalogHandler) ListMenuCategories(c *gin.Context) {
	restaurantID, err := uuid.Parse(c.Query("restaurant_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid restaurant ID"})
		return
	}

	filter := model.MenuCategoryFilter{
		RestaurantID: restaurantID,
		SortBy:       c.DefaultQuery("sort_by", "display_order"),
		SortOrder:    c.DefaultQuery("sort_order", "asc"),
	}
	if raw := c.Query("is_active"); raw != "" {
		active := raw == "true"
		filter.IsActive = &active
	}

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "ListMenuCategories")
	defer span.End()

	categories, err := h.service.ListMenuCategories(ctx, filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": categories})
}

// UpdateMenuCategory updates an existing menu category.
func (h *CatalogHandler) UpdateMenuCategory(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid category ID"})
		return
	}

	var req model.MenuCategory
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	req.ID = id

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "UpdateMenuCategory")
	defer span.End()

	if err := h.service.UpdateMenuCategory(ctx, &req); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, req)
}

// DeleteMenuCategory deletes a menu category.
func (h *CatalogHandler) DeleteMenuCategory(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid category ID"})
		return
	}

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "DeleteMenuCategory")
	defer span.End()

	if err := h.service.DeleteMenuCategory(ctx, id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Menu category deleted"})
}

// CreatePromotion creates a new promotion campaign.
func (h *CatalogHandler) CreatePromotion(c *gin.Context) {
	var req model.RestaurantPromotion
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "CreatePromotion")
	defer span.End()

	if err := h.service.CreatePromotion(ctx, &req); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, req)
}

// ListPromotions returns promotions visible to a restaurant (and global ones).
func (h *CatalogHandler) ListPromotions(c *gin.Context) {
	restaurantID := uuid.Nil
	if raw := c.Query("restaurant_id"); raw != "" {
		parsed, err := uuid.Parse(raw)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid restaurant ID"})
			return
		}
		restaurantID = parsed
	}

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "ListPromotions")
	defer span.End()

	promotions, err := h.service.ListPromotions(ctx, restaurantID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": promotions})
}

// GetPromotion returns a single promotion.
func (h *CatalogHandler) GetPromotion(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid promotion ID"})
		return
	}

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "GetPromotion")
	defer span.End()

	promotion, err := h.service.GetPromotion(ctx, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if promotion == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Promotion not found"})
		return
	}
	c.JSON(http.StatusOK, promotion)
}

// UpdatePromotion updates an existing promotion.
func (h *CatalogHandler) UpdatePromotion(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid promotion ID"})
		return
	}

	var req model.RestaurantPromotion
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	req.ID = id

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "UpdatePromotion")
	defer span.End()

	if err := h.service.UpdatePromotion(ctx, &req); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, req)
}

// DeletePromotion deletes a promotion.
func (h *CatalogHandler) DeletePromotion(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid promotion ID"})
		return
	}

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "DeletePromotion")
	defer span.End()

	if err := h.service.DeletePromotion(ctx, id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Promotion deleted"})
}

// EvaluatePromotion returns the best discount for a cart.
func (h *CatalogHandler) EvaluatePromotion(c *gin.Context) {
	var req model.PromotionEvaluateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "EvaluatePromotion")
	defer span.End()

	result, err := h.service.EvaluateBestDiscount(ctx, req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, result)
}

// SnapshotMenuVersion stamps a new draft snapshot of a restaurant's menu.
func (h *CatalogHandler) SnapshotMenuVersion(c *gin.Context) {
	restaurantID, err := uuid.Parse(c.Query("restaurant_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid restaurant ID"})
		return
	}

	label := c.Query("label")
	var snapshot map[string]interface{}
	if c.Request.ContentLength != 0 {
		if err := c.ShouldBindJSON(&snapshot); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
	}

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "SnapshotMenuVersion")
	defer span.End()

	version, err := h.service.SnapshotMenuVersion(ctx, restaurantID, label, snapshot)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, version)
}

// GetMenuVersionHistory returns the version history for a restaurant.
func (h *CatalogHandler) GetMenuVersionHistory(c *gin.Context) {
	restaurantID, err := uuid.Parse(c.Query("restaurant_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid restaurant ID"})
		return
	}

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "GetMenuVersionHistory")
	defer span.End()

	versions, err := h.service.GetMenuVersionHistory(ctx, restaurantID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": versions})
}

// GetMenuVersion returns a single menu version.
func (h *CatalogHandler) GetMenuVersion(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid version ID"})
		return
	}

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "GetMenuVersion")
	defer span.End()

	version, err := h.service.GetMenuVersion(ctx, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if version == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Menu version not found"})
		return
	}
	c.JSON(http.StatusOK, version)
}

// PublishMenuVersion promotes a draft version to published.
func (h *CatalogHandler) PublishMenuVersion(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid version ID"})
		return
	}

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "PublishMenuVersion")
	defer span.End()

	version, err := h.service.PublishMenuVersion(ctx, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, version)
}

// PreviewMenuVersion renders a version's snapshot without publishing it.
func (h *CatalogHandler) PreviewMenuVersion(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid version ID"})
		return
	}

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "PreviewMenuVersion")
	defer span.End()

	snapshot, err := h.service.PreviewMenuVersion(ctx, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, snapshot)
}

// StockReservationEnabled reports whether stock reservation is enabled.
func (h *CatalogHandler) StockReservationEnabled(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"enabled": true})
}

// GetActiveReservations returns the active reservations for a menu item.
func (h *CatalogHandler) GetActiveReservations(c *gin.Context) {
	menuItemID, err := uuid.Parse(c.Param("menu_item_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid menu item ID"})
		return
	}

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "GetActiveReservations")
	defer span.End()

	reservations, err := h.service.GetActiveReservations(ctx, menuItemID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": reservations})
}

// ReserveStockItems reserves every line of a checkout, all-or-nothing.
func (h *CatalogHandler) ReserveStockItems(c *gin.Context) {
	var req model.StockReservationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ttl := 15 * time.Minute
	if raw := c.Query("ttl_seconds"); raw != "" {
		if seconds, err := strconv.Atoi(raw); err == nil && seconds > 0 {
			ttl = time.Duration(seconds) * time.Second
		}
	}

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "ReserveStockItems")
	defer span.End()

	if err := h.service.ReserveStockItems(ctx, req.Items, ttl); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Stock reserved successfully"})
}

// ReleaseStockItems releases reserved stock for each line.
func (h *CatalogHandler) ReleaseStockItems(c *gin.Context) {
	var req model.StockReservationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "ReleaseStockItems")
	defer span.End()

	if err := h.service.ReleaseStockItems(ctx, req.Items); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Stock released successfully"})
}

// ExpireReservations releases and expires any reservations past their TTL.
func (h *CatalogHandler) ExpireReservations(c *gin.Context) {
	ctx, span := h.tracer.StartSpan(c.Request.Context(), "ExpireReservations")
	defer span.End()

	count, err := h.service.ExpireReservations(ctx)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"expired": count})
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
func (h *CatalogHandler) SubmitReview(c *gin.Context) {
	var req ReviewRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Get customer ID from auth context (simplified - would use auth middleware in production)
	customerID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthenticated"})
		return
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

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "SubmitReview")
	defer span.End()

	if err := h.service.SubmitReview(ctx, review); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, toPublicReviewResponse(review, false))
}

// ListReviewsByRestaurant returns approved reviews for a restaurant (public).
func (h *CatalogHandler) ListReviewsByRestaurant(c *gin.Context) {
	restaurantID, err := uuid.Parse(c.Param("restaurant_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid restaurant ID"})
		return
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

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "ListReviewsByRestaurant")
	defer span.End()

	reviews, total, err := h.service.ListApprovedReviewsByRestaurant(ctx, restaurantID, page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	responses := make([]PublicReviewResponse, len(reviews))
	for i, r := range reviews {
		responses[i] = toPublicReviewResponse(r, false)
	}

	c.JSON(http.StatusOK, gin.H{
		"data":  responses,
		"total": total,
		"page":  page,
		"size":  pageSize,
	})
}

// ListMyReviews returns the authenticated user's reviews (any status).
func (h *CatalogHandler) ListMyReviews(c *gin.Context) {
	customerID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthenticated"})
		return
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

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "ListMyReviews")
	defer span.End()

	reviews, total, err := h.service.ListReviewsByCustomer(ctx, customerID.(uuid.UUID), page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	responses := make([]PublicReviewResponse, len(reviews))
	for i, r := range reviews {
		responses[i] = toPublicReviewResponse(r, true)
	}

	c.JSON(http.StatusOK, gin.H{
		"data":  responses,
		"total": total,
		"page":  page,
		"size":  pageSize,
	})
}

// ModerateReview moderates a review (admin).
func (h *CatalogHandler) ModerateReview(c *gin.Context) {
	id, err := uuid.Parse(c.Param("review_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid review ID"})
		return
	}

	status := c.Query("status")
	if status != string(model.ReviewStatusApproved) && status != string(model.ReviewStatusRejected) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid status, must be APPROVED or REJECTED"})
		return
	}

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "ModerateReview")
	defer span.End()

	review, err := h.service.ModerateReview(ctx, id, model.ReviewStatus(status))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, toPublicReviewResponse(review, true))
}

// DeleteReview deletes a review (customer or admin).
func (h *CatalogHandler) DeleteReview(c *gin.Context) {
	id, err := uuid.Parse(c.Param("review_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid review ID"})
		return
	}

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "DeleteReview")
	defer span.End()

	if err := h.service.DeleteReview(ctx, id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"id": id, "deleted": true})
}

// ---------------------------------------------------------------------------
// PromoBanner handlers
// ---------------------------------------------------------------------------

// ListPromoBanners returns active promo banners (public).
func (h *CatalogHandler) ListPromoBanners(c *gin.Context) {
	ctx, span := h.tracer.StartSpan(c.Request.Context(), "ListPromoBanners")
	defer span.End()

	banners, err := h.service.ListActivePromoBanners(ctx)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": banners})
}

// CreatePromoBanner creates a new promo banner (admin).
func (h *CatalogHandler) CreatePromoBanner(c *gin.Context) {
	var req model.PromoBanner
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "CreatePromoBanner")
	defer span.End()

	if err := h.service.CreatePromoBanner(ctx, &req); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, req)
}

// GetPromoBanner returns a promo banner by ID (admin).
func (h *CatalogHandler) GetPromoBanner(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid banner ID"})
		return
	}

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "GetPromoBanner")
	defer span.End()

	banner, err := h.service.GetPromoBanner(ctx, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if banner == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Banner not found"})
		return
	}

	c.JSON(http.StatusOK, banner)
}

// UpdatePromoBanner updates a promo banner (admin).
func (h *CatalogHandler) UpdatePromoBanner(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid banner ID"})
		return
	}

	var req model.PromoBanner
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	req.ID = id

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "UpdatePromoBanner")
	defer span.End()

	if err := h.service.UpdatePromoBanner(ctx, &req); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, req)
}

// DeletePromoBanner deletes a promo banner (admin).
func (h *CatalogHandler) DeletePromoBanner(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid banner ID"})
		return
	}

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "DeletePromoBanner")
	defer span.End()

	if err := h.service.DeletePromoBanner(ctx, id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Banner deleted"})
}

// ---------------------------------------------------------------------------
// Search handlers
// ---------------------------------------------------------------------------

// UnifiedSearch searches across restaurants and menu items (public).
func (h *CatalogHandler) UnifiedSearch(c *gin.Context) {
	keyword := c.Query("q")
	limit := 50
	if l := c.Query("limit"); l != "" {
		if parsed, err := strconv.Atoi(l); err == nil && parsed > 0 && parsed <= 100 {
			limit = parsed
		}
	}

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "UnifiedSearch")
	defer span.End()

	result, err := h.service.UnifiedSearch(ctx, keyword, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, result)
}

// SearchSuggest returns autocomplete suggestions with type (public).
func (h *CatalogHandler) SearchSuggest(c *gin.Context) {
	prefix := c.Query("q")
	limit := 8
	if l := c.Query("limit"); l != "" {
		if parsed, err := strconv.Atoi(l); err == nil && parsed > 0 && parsed <= 50 {
			limit = parsed
		}
	}

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "SearchSuggest")
	defer span.End()

	suggestions, err := h.service.SearchSuggest(ctx, prefix, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": suggestions})
}