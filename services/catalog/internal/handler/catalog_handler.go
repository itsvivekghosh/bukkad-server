package handler

import (
	"context"
	"fmt"

	"github.com/bhukkad/catalog/internal/service"
	"github.com/bhukkad/platform/authz"
	"github.com/bhukkad/platform/observability/tracing"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"go.opentelemetry.io/otel/trace"
)

// AuthServiceInterface defines the auth service methods needed by handlers.
type AuthServiceInterface interface {
	AuthMiddleware() fiber.Handler
	RequireAnyRoleMiddleware(roles ...string) fiber.Handler
}

// CatalogHandler is the main handler that composes all sub-handlers.
type CatalogHandler struct {
	RestaurantHandler   *RestaurantHandler
	MenuHandler         *MenuHandler
	ReviewHandler       *ReviewHandler
	PromotionHandler    *PromotionHandler
	InventoryHandler    *InventoryHandler
	MenuVersionHandler  *MenuVersionHandler
	SearchHandler       *SearchHandler
	FeedHandler         *FeedHandler
	TenantHandler       *TenantHandler
	InternalHandler     *InternalHandler

	authSvc      AuthServiceInterface
	metrics      interface{}
	tracer       trace.Tracer
	authzEngine  *authz.PolicyEngine
}

// NewCatalogHandler creates a new CatalogHandler with all sub-handlers.
func NewCatalogHandler(svc service.CatalogServiceInterface, authSvc AuthServiceInterface, metrics interface{}, tracer trace.Tracer, redisClient redis.UniversalClient) *CatalogHandler {
	h := &CatalogHandler{
		authSvc:   authSvc,
		metrics:   metrics,
		tracer:    tracer,
	}
	h.RestaurantHandler = NewRestaurantHandler(svc, authSvc, metrics, tracer, redisClient)
	h.MenuHandler = NewMenuHandler(svc, authSvc, metrics, tracer)
	h.ReviewHandler = NewReviewHandler(svc, authSvc, metrics, tracer)
	h.PromotionHandler = NewPromotionHandler(svc, authSvc, metrics, tracer)
	h.InventoryHandler = NewInventoryHandler(svc, authSvc, metrics, tracer)
	h.MenuVersionHandler = NewMenuVersionHandler(svc, authSvc, metrics, tracer)
	h.SearchHandler = NewSearchHandler(svc, authSvc, metrics, tracer)
	h.FeedHandler = NewFeedHandler(svc, authSvc, metrics, tracer)
	h.TenantHandler = NewTenantHandler(svc, authSvc, metrics, tracer)
	h.InternalHandler = NewInternalHandler(svc, authSvc, metrics, tracer)
	return h
}

// SetAuthzEngine installs the ABAC policy engine used by RegisterRoutes.
func (h *CatalogHandler) SetAuthzEngine(e *authz.PolicyEngine) {
	h.authzEngine = e
	h.RestaurantHandler.SetAuthzEngine(e)
	h.MenuHandler.SetAuthzEngine(e)
	h.ReviewHandler.SetAuthzEngine(e)
	h.PromotionHandler.SetAuthzEngine(e)
	h.InventoryHandler.SetAuthzEngine(e)
	h.MenuVersionHandler.SetAuthzEngine(e)
	h.SearchHandler.SetAuthzEngine(e)
	h.FeedHandler.SetAuthzEngine(e)
	h.TenantHandler.SetAuthzEngine(e)
	h.InternalHandler.SetAuthzEngine(e)
}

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

// RegisterRoutes registers all catalog routes.
func (h *CatalogHandler) RegisterRoutes(router fiber.Router) {
	// Public routes
	restaurants := router.Group("/restaurants")
	restaurants.Get("", h.RestaurantHandler.SearchRestaurants)
	// Specific /public/* routes MUST be registered before /:id, otherwise
	// Fiber captures "public" as the :id param (400 Invalid restaurant ID).
	restaurants.Get("/public", h.RestaurantHandler.SearchRestaurants)
	restaurants.Get("/public/filter", h.RestaurantHandler.SearchRestaurants)
	restaurants.Get("/public/nearby", h.RestaurantHandler.GetNearbyRestaurants)
	restaurants.Get("/public/search", h.RestaurantHandler.SearchRestaurants)
	restaurants.Get("/public/:id", h.RestaurantHandler.GetRestaurant)
	restaurants.Get("/:id", h.RestaurantHandler.GetRestaurant)
	restaurants.Get("/:id/menu", h.RestaurantHandler.GetRestaurantMenu)

	// Public cuisine endpoints
	cuisines := router.Group("/cuisines")
	cuisines.Get("", h.SearchHandler.ListCuisines)

	// Public review endpoints
	router.Get("/reviews/restaurant/:restaurant_id", h.ReviewHandler.ListReviewsByRestaurant)
	router.Get("/search", h.SearchHandler.UnifiedSearch)
	router.Get("/search/suggest", h.SearchHandler.SearchSuggest)
	router.Get("/search/menu-items", h.MenuHandler.SearchMenuItems)
	router.Get("/promo-banners", h.PromotionHandler.ListPromoBanners)
	router.Get("/feed", h.SearchHandler.GetFeed)
	router.Get("/search/autocomplete", h.SearchHandler.Autocomplete)
	// Java-path public aliases (registered before protected.Use so Fiber's
	// same-prefix group middleware does not force auth on them)
	router.Get("/search/restaurants", h.RestaurantHandler.SearchRestaurants)
	router.Get("/inventory/stock-reservation/enabled", h.RestaurantHandler.StockReservationEnabled)

	// Protected routes
	router.Get("/menu/items", h.MenuHandler.BatchMenuItems)
	// Specific segments before /:id, otherwise Fiber captures "search",
	// "restaurant" and "category" as the :id param (400 Invalid menu item ID).
	router.Get("/menu/items/restaurant/:restaurantId", h.RestaurantHandler.GetRestaurantMenu)
	router.Get("/menu/items/search", h.MenuHandler.SearchMenuItems)
	router.Get("/menu/items/restaurant/:restaurantId/bestsellers", h.RestaurantHandler.GetBestsellers)
	router.Get("/menu/items/restaurant/:restaurantId/recommended", h.RestaurantHandler.GetRecommended)
	router.Get("/menu/items/category/:categoryId", h.MenuHandler.GetMenuItemsByCategory)
	router.Get("/menu/items/:id", h.MenuHandler.GetPublicMenuItem)
	router.Get("/menu/categories/restaurant/:restaurantId", h.MenuHandler.GetMenuCategoriesForRestaurant)
	router.Get("/cuisines/:id", h.MenuHandler.GetCuisineByID)
	// Java-path aliases
	router.Get("/restaurants/onboarding/status", h.authSvc.AuthMiddleware(), h.RestaurantHandler.GetOnboardingStatus)
	router.Post("/restaurants/onboarding/signup", h.authSvc.AuthMiddleware(), h.RestaurantHandler.OnboardingSignup)
	router.Get("/reviews/menu-items/:menuItemId", h.ReviewHandler.GetMenuItemReviews)
	router.Get("/reviews/order/:orderId", h.ReviewHandler.GetReviewsByOrder)
	// Home aliases
	router.Get("/home/feed", h.SearchHandler.GetFeed)
	router.Get("/home/banners", h.PromotionHandler.ListPromoBanners)
	router.Get("/home/campaigns", h.SearchHandler.ListPromotions)
	router.Get("/home/trending", h.SearchHandler.GetFeed)
	protected := router.Group("")
	if h.authzEngine != nil {
		protected.Use(authz.RequirePermission(h.authzEngine, "catalog:admin", "access"))
	}

	// Restaurant management
	adminRestaurants := protected.Group("/admin/restaurants")
	adminRestaurants.Use(h.authSvc.RequireAnyRoleMiddleware("admin", "manager"))
	adminRestaurants.Get("", h.RestaurantHandler.ListAdminRestaurants)
	adminRestaurants.Post("", h.RestaurantHandler.CreateRestaurant)
	adminRestaurants.Put("/:id", h.RestaurantHandler.UpdateRestaurant)
	adminRestaurants.Delete("/:id", h.RestaurantHandler.DeleteRestaurant)
	adminRestaurants.Put("/:id/approve", h.RestaurantHandler.ApproveRestaurant)
	adminRestaurants.Put("/:id/suspend", h.RestaurantHandler.SuspendRestaurant)
	adminRestaurants.Put("/:id/commission", h.RestaurantHandler.SetRestaurantCommission)
	adminRestaurants.Put("/:id/onboarding", h.RestaurantHandler.SetOnboardingStatus)
	adminRestaurants.Put("/:id/settle-payouts", h.InternalHandler.SettlePayouts)

	// Category management
	categories := protected.Group("/categories")
	categories.Use(h.authSvc.RequireAnyRoleMiddleware("admin", "manager"))
	categories.Post("", h.RestaurantHandler.CreateCategory)
	categories.Get("/restaurant/:restaurant_id", h.RestaurantHandler.GetCategories)

	// Cuisine management (admin only)
	adminCuisines := protected.Group("/admin/cuisines")
	adminCuisines.Use(h.authSvc.RequireAnyRoleMiddleware("admin"))
	adminCuisines.Post("", h.SearchHandler.CreateCuisine)

	// Menu item management
	menuItems := protected.Group("/menu-items")
	menuItems.Use(h.authSvc.RequireAnyRoleMiddleware("admin", "manager"))
	menuItems.Post("", h.MenuHandler.CreateMenuItem)
	menuItems.Put("/:id", h.MenuHandler.UpdateMenuItem)
	menuItems.Delete("/:id", h.MenuHandler.DeleteMenuItem)

	// Inventory management
	inventory := protected.Group("/inventory")
	inventory.Use(h.authSvc.RequireAnyRoleMiddleware("admin", "manager"))
	inventory.Get("/:menu_item_id", h.InventoryHandler.GetInventory)
	inventory.Put("/:menu_item_id", h.InventoryHandler.UpdateInventory)
	inventory.Post("/:menu_item_id/reserve", h.InventoryHandler.ReserveStock)
	inventory.Post("/:menu_item_id/release", h.InventoryHandler.ReleaseStock)

	// Review endpoints (customer)
	reviews := protected.Group("/reviews")
	reviews.Use(h.authSvc.RequireAnyRoleMiddleware("customer", "admin"))
	reviews.Post("", h.ReviewHandler.SubmitReview)
	reviews.Get("/my-reviews", h.ReviewHandler.ListMyReviews)
	reviews.Delete("/:review_id", h.ReviewHandler.DeleteReview)

	// Review moderation (admin)
	adminReviews := protected.Group("/admin/reviews")
	adminReviews.Use(h.authSvc.RequireAnyRoleMiddleware("admin"))
	adminReviews.Put("/:review_id/moderate", h.ReviewHandler.ModerateReview)
	adminReviews.Put("/:review_id/approve", h.ReviewHandler.ApproveReviewAlias)

	// Menu category CRUD (owner-or-admin)
	menuCategories := protected.Group("/menu-categories")
	menuCategories.Use(h.authSvc.RequireAnyRoleMiddleware("admin", "manager"))
	menuCategories.Post("", h.MenuHandler.CreateMenuCategory)
	menuCategories.Get("", h.MenuHandler.ListMenuCategories)
	menuCategories.Put("/:id", h.MenuHandler.UpdateMenuCategory)
	menuCategories.Delete("/:id", h.MenuHandler.DeleteMenuCategory)

	// Promotion CRUD (owner-or-admin)
	promotions := protected.Group("/promotions")
	promotions.Use(h.authSvc.RequireAnyRoleMiddleware("admin", "manager"))
	promotions.Post("", h.PromotionHandler.CreatePromotion)
	promotions.Get("", h.PromotionHandler.ListPromotions)
	promotions.Get("/:id", h.PromotionHandler.GetPromotion)
	promotions.Put("/:id", h.PromotionHandler.UpdatePromotion)
	promotions.Delete("/:id", h.PromotionHandler.DeletePromotion)

	// Promotion evaluation (customer or admin)
	promoEvaluation := protected.Group("/promotion-evaluation")
	promoEvaluation.Use(h.authSvc.RequireAnyRoleMiddleware("customer", "admin"))
	promoEvaluation.Post("", h.PromotionHandler.EvaluatePromotion)

	// Menu versioning (owner-or-admin)
	menuVersions := protected.Group("/menu-versions")
	menuVersions.Use(h.authSvc.RequireAnyRoleMiddleware("admin", "manager"))
	menuVersions.Post("", h.MenuVersionHandler.SnapshotMenuVersion)
	menuVersions.Get("", h.MenuVersionHandler.GetMenuVersionHistory)
	menuVersions.Get("/:id", h.MenuVersionHandler.GetMenuVersion)
	menuVersions.Post("/:id/publish", h.MenuVersionHandler.PublishMenuVersion)
	menuVersions.Get("/:id/preview", h.MenuVersionHandler.PreviewMenuVersion)

	// Java-path aliases: /menu/versions/*
	versionsAlias := protected.Group("/menu/versions")
	versionsAlias.Use(h.authSvc.RequireAnyRoleMiddleware("admin", "manager"))
	versionsAlias.Post("", h.MenuVersionHandler.SnapshotMenuVersion)
	versionsAlias.Get("", h.MenuVersionHandler.GetMenuVersionHistory)
	versionsAlias.Get("/:id", h.MenuVersionHandler.GetMenuVersion)
	versionsAlias.Post("/:id/publish", h.MenuVersionHandler.PublishMenuVersion)
	versionsAlias.Get("/:id/preview", h.MenuVersionHandler.PreviewMenuVersion)

	// Promo banner CRUD (admin)
	promoBanners := protected.Group("/admin/promo-banners")
	promoBanners.Use(h.authSvc.RequireAnyRoleMiddleware("admin"))
	promoBanners.Post("", h.PromotionHandler.CreatePromoBanner)
	promoBanners.Get("", h.PromotionHandler.ListPromoBanners)
	promoBanners.Get("/:id", h.PromotionHandler.GetPromoBanner)
	promoBanners.Put("/:id", h.PromotionHandler.UpdatePromoBanner)
	promoBanners.Delete("/:id", h.PromotionHandler.DeletePromoBanner)

	// Postman-collection aliases: /admin/promotions/campaigns mirrors the
	// /promotions CRUD; /admin/promotions/banners mirrors /admin/promo-banners.
	promoCampaigns := protected.Group("/admin/promotions/campaigns")
	promoCampaigns.Use(h.authSvc.RequireAnyRoleMiddleware("admin", "manager"))
	promoCampaigns.Post("", h.PromotionHandler.CreatePromotion)
	promoCampaigns.Get("", h.PromotionHandler.ListPromotions)
	promoCampaigns.Get("/:id", h.PromotionHandler.GetPromotion)
	promoCampaigns.Put("/:id", h.PromotionHandler.UpdatePromotion)
	promoCampaigns.Delete("/:id", h.PromotionHandler.DeletePromotion)

	promoBannersAdmin := protected.Group("/admin/promotions/banners")
	promoBannersAdmin.Use(h.authSvc.RequireAnyRoleMiddleware("admin"))
	promoBannersAdmin.Post("", h.PromotionHandler.CreatePromoBanner)
	promoBannersAdmin.Get("", h.PromotionHandler.ListPromoBanners)
	promoBannersAdmin.Get("/:id", h.PromotionHandler.GetPromoBanner)
	promoBannersAdmin.Put("/:id", h.PromotionHandler.UpdatePromoBanner)
	promoBannersAdmin.Delete("/:id", h.PromotionHandler.DeletePromoBanner)

	// Inventory stock reservation (service-to-service or admin)
	stockReservations := protected.Group("/stock-reservations")
	stockReservations.Use(h.authSvc.RequireAnyRoleMiddleware("service", "admin", "manager"))
	stockReservations.Get("/enabled", h.RestaurantHandler.StockReservationEnabled)
	stockReservations.Get("/active/:menu_item_id", h.InventoryHandler.GetActiveReservations)
	stockReservations.Post("/reserve", h.InventoryHandler.ReserveStockItems)
	stockReservations.Post("/release", h.InventoryHandler.ReleaseStockItems)
	stockReservations.Post("/expire", h.InventoryHandler.ExpireReservations)

	// Extra routes (variants, ratings, images, low-stock, nearby, status/hours, etc.)
	h.registerExtraRoutes(protected)

	// Extended routes (pricing, alerts, tenants, bulk, recommendations, surprise-me)
	h.registerExtendedRoutes(protected)
}

// registerExtraRoutes registers the Java public-browse, menu-ops, pricing,
// alert, bulk, internal and recommendation surfaces that are not part of the
// primary route group in RegisterRoutes.
func (h *CatalogHandler) registerExtraRoutes(router fiber.Router) {
	owner := router.Group("/restaurants/owner")
	owner.Post("", h.InternalHandler.CreateOwnerRestaurant)
	owner.Get("/my-restaurants", h.InternalHandler.GetMyRestaurants)
	owner.Put("/:id", h.InternalHandler.UpdateOwnerRestaurant)
	owner.Delete("/:id", h.InternalHandler.DeleteOwnerRestaurant)
	owner.Get("/:id/analytics", h.InternalHandler.GetOwnerAnalytics)
	owner.Get("/:id/dashboard", h.InternalHandler.GetOwnerAnalytics)
	owner.Get("/:id/settlements", h.InternalHandler.GetOwnerSettlements)
	owner.Get("/:id/settlements/cursor", h.InternalHandler.GetOwnerSettlementsCursor)
	owner.Post("/reviews/:reviewId/response", h.InternalHandler.RespondToReviewHandler)
	owner.Put("/:id/toggle-status", h.InternalHandler.ToggleOwnerStatus)
	owner.Put("/:id/busy-mode", h.InternalHandler.SetOwnerBusyMode)
	owner.Delete("/:id/busy-mode", h.InternalHandler.ClearOwnerBusyMode)
	// Public browse aliases (Java PublicBrowseController)
	router.Get("/restaurants/public", h.RestaurantHandler.SearchRestaurants)
	router.Get("/restaurants/public/filter", h.RestaurantHandler.SearchRestaurants)
	router.Get("/restaurants/public/nearby", h.RestaurantHandler.GetNearbyRestaurants)
	router.Get("/restaurants/public/search", h.RestaurantHandler.SearchRestaurants)
	router.Get("/restaurants/public/:id", h.RestaurantHandler.GetRestaurant)

	// Menu operations (Java MenuOpsController aliases)
	menuItems := router.Group("/menu/items")
	menuItems.Post("", h.MenuHandler.CreateMenuItem)
	menuItems.Put("/:id", h.MenuHandler.UpdateMenuItem)
	menuItems.Delete("/:id", h.MenuHandler.DeleteMenuItem)
	menuItems.Put("/:id/toggle-availability", h.MenuHandler.ToggleMenuItemAvailability)
	menuItems.Post("/:id/image/upload-url", h.MenuHandler.GetMenuItemImageUploadURL)
	menuItems.Get("/restaurant/:restaurantId/low-stock", h.MenuHandler.GetLowStockMenuItems)

	// Inventory alerts
	router.Post("/inventory/alerts", h.InventoryHandler.RaiseInventoryAlertHandler)
	router.Get("/inventory/alerts", h.InventoryHandler.ListInventoryAlertsHandler)
	router.Get("/inventory/alerts/restaurants/:restaurantId", h.ReviewHandler.GetRestaurantInventoryAlerts)
	router.Put("/inventory/alerts/:alertId/acknowledge", h.ReviewHandler.AcknowledgeInventoryAlert)

	// Pricing rules
	router.Post("/pricing", h.PromotionHandler.CreatePricingRuleHandler)
	router.Get("/pricing", h.PromotionHandler.ListPricingRulesHandler)
	router.Delete("/pricing/:ruleId", h.PromotionHandler.DeletePricingRuleHandler)
	router.Post("/pricing/restaurants/:restaurantId/rules", h.PromotionHandler.CreatePricingRuleHandler)
	router.Get("/pricing/restaurants/:restaurantId/rules", h.PromotionHandler.ListPricingRulesHandler)
	router.Get("/pricing/restaurants/:restaurantId/happy-hour", h.PromotionHandler.GetHappyHour)
	router.Put("/pricing/rules/:ruleId", h.PromotionHandler.UpdatePricingRuleHandler)
	router.Delete("/pricing/rules/:ruleId", h.PromotionHandler.DeletePricingRuleHandler)

	// Internal surfaces
	router.Get("/internal/menu/snapshot", h.InternalHandler.GetInternalMenuSnapshot)
	router.Get("/internal/restaurants/:restaurantId/owner", h.InternalHandler.GetInternalRestaurantOwner)

	// Stock reservation sync
	router.Post("/inventory/stock-reservation/sync/:menuItemId", h.InventoryHandler.SyncStockReservationHandler)

	// Bulk menu upsert
	router.Post("/restaurants/:restaurantId/menu/bulk", h.MenuHandler.BulkUpsertMenuItemsHandler)

	// Menu category compatibility aliases
	menuCategories := router.Group("/menu/categories")
	menuCategories.Post("", h.MenuHandler.CreateMenuCategory)
	menuCategories.Put("/:categoryId", h.MenuHandler.UpdateMenuCategory)
	menuCategories.Delete("/:categoryId", h.MenuHandler.DeleteMenuCategory)

	// Customer recommendations and surprise-me
	recs := router.Group("/customers/me/recommendations")
	recs.Get("/reorder", h.FeedHandler.ReorderSuggestionsHandler)
	recs.Get("/for-you", h.FeedHandler.ForYouHandler)
	recs.Get("/time-aware", h.FeedHandler.ForYouHandler)
	recs.Get("/feed-rank", h.FeedHandler.FeedRankHandler)
	router.Get("/customers/surprise-me", h.FeedHandler.SurpriseMeHandler)
}

// registerExtendedRoutes registers admin tenant CRUD (Java TenantController).
func (h *CatalogHandler) registerExtendedRoutes(router fiber.Router) {
	adminTenants := router.Group("/admin/tenants")
	adminTenants.Get("", h.TenantHandler.ListTenantsHandler)
	adminTenants.Post("", h.TenantHandler.CreateTenantHandler)
	adminTenants.Put("/:tenantId", h.TenantHandler.UpdateTenantHandler)
	adminTenants.Delete("/:tenantId", h.TenantHandler.DeleteTenantHandler)
}