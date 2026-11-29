package handler

import (
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
)

// Router sets up all HTTP routes for the catalog service.
type Router struct {
	app *fiber.App
}

// NewRouter creates a new catalog service router with all routes.
func NewRouter(
	healthHandler *HealthHandler,
	cuisineHandler *CuisineHandler,
	menuCategoryHandler *MenuCategoryHandler,
	reviewHandler *ReviewHandler,
	restaurantHandler *RestaurantHandler,
	menuItemHandler *MenuItemHandler,
	menuVersionHandler *MenuVersionHandler,
	promotionCampaignHandler *PromotionCampaignHandler,
	inventoryAlertHandler *InventoryAlertHandler,
	dynamicPricingHandler *DynamicPricingHandler,
	experimentExposureHandler *ExperimentExposureHandler,
	campaignUsageHandler *CampaignUsageHandler,
	menuItemRatingHandler *MenuItemRatingHandler,
	searchHandler *SearchHandler,
	promoBannerHandler *PromoBannerHandler,
	searchRecoHandler *SearchRecoHandler,
	menuOpsHandler *MenuOpsHandler,
	publicBrowseHandler *PublicBrowseHandler,
	adminRestaurantHandler *AdminRestaurantHandler,
	promoEvaluateHandler *PromotionEvaluateHandler,
	commissionHandler *CommissionHandler,
	onboardingHandler *OnboardingHandler,
	tenantHandler *CatalogTenantHandler,
	internalRestaurantHandler *InternalRestaurantHandler,
	authzMiddleware ...fiber.Handler,
) *Router {
	app := fiber.New()

	// Middleware
	app.Use(recover.New())
	app.Use(logger.New())
	app.Use(cors.New())

	// Health
	app.Get("/health", healthHandler.Health)

	// JWT authorization for all non-health routes (pass-through when disabled).
	for _, mw := range authzMiddleware {
		app.Use(mw)
	}

	// Search & personalization routes
	app.Get("/api/v1/search", searchHandler.Search)
	app.Get("/api/v1/search/autocomplete", searchHandler.Autocomplete)
	app.Get("/api/v1/search/suggest", searchHandler.Suggest)
	app.Get("/api/v1/search/restaurants", searchHandler.SearchRestaurants)
	app.Get("/api/v1/search/menu-items", searchHandler.SearchMenuItems)
	app.Get("/api/v1/recommendations/for-you", searchHandler.Recommend)
	app.Get("/api/v1/recommendations/trending", searchHandler.Trending)
	app.Get("/api/v1/surprise-me", searchHandler.SurpriseMe)
	app.Get("/api/v1/search/ranked", searchRecoHandler.RankedSearch)
	app.Get("/api/v1/recommendations/reorder", searchRecoHandler.Reorder)
	app.Get("/api/v1/recommendations/collaborative", searchRecoHandler.CollaborativeRecommend)
	app.Get("/api/v1/recommendations/time-aware", searchRecoHandler.TimeAwareRecommend)
	app.Get("/api/v1/recommendations/feed-rank", searchRecoHandler.FeedRankRecommend)

	// Customer self recommendation routes
	customerRecs := app.Group("/api/v1/customers/me/recommendations")
	customerRecs.Get("/reorder", searchRecoHandler.ReorderMyRecommendations)
	customerRecs.Get("/for-you", searchRecoHandler.ForYouRecommend)
	customerRecs.Get("/time-aware", searchRecoHandler.TimeAwareRecommendForMe)
	customerRecs.Get("/feed-rank", searchRecoHandler.FeedRankRecommendForMe)

	// Menu ops routes
	app.Put("/api/v1/menu/ops/:id/availability", menuOpsHandler.SetAvailability)
	app.Get("/api/v1/menu/ops/restaurant/:restaurantID/available", menuOpsHandler.ListAvailable)

	// Internal menu routes
	app.Get("/internal/menu/snapshot", menuOpsHandler.MenuSnapshot)

	// Public browse routes
	app.Get("/api/v1/restaurants/public", publicBrowseHandler.ListActive)
	app.Get("/api/v1/restaurants/public/:id", publicBrowseHandler.GetByID)
	app.Get("/api/v1/restaurants/public/cuisines/:cuisineID", publicBrowseHandler.GetByCuisine)
	app.Get("/api/v1/restaurants/public/search", publicBrowseHandler.SearchPublic)
	app.Get("/api/v1/restaurants/public/nearby", publicBrowseHandler.GetNearby)
	app.Get("/api/v1/feed", publicBrowseHandler.Feed)
	app.Get("/api/v1/feed/banners", publicBrowseHandler.FeedBanners)

	// Promotion evaluate
	app.Post("/api/v1/promotions/evaluate", promoEvaluateHandler.Evaluate)

	// Surprise me (customer)
	app.Get("/api/v1/customers/surprise-me", searchHandler.SurpriseMe)

	// Internal restaurant owner
	app.Get("/internal/restaurants/:id/owner", internalRestaurantHandler.GetOwner)

	// Admin catalog routes

	// Promo banner routes
	app.Post("/api/v1/promo-banners", promoBannerHandler.Create)
	app.Get("/api/v1/promo-banners/active", promoBannerHandler.ListActive)
	app.Get("/api/v1/promo-banners/:id", promoBannerHandler.GetByID)
	app.Put("/api/v1/promo-banners/:id", promoBannerHandler.Update)
	app.Delete("/api/v1/promo-banners/:id", promoBannerHandler.Delete)

	// Cuisine routes
	cuisines := app.Group("/api/v1/cuisines")
	cuisines.Post("", cuisineHandler.Create)
	cuisines.Get("", cuisineHandler.All)

	// Admin restaurant routes
	adminRestaurants := app.Group("/api/v1/admin/restaurants")
	adminRestaurants.Post("", adminRestaurantHandler.Create)
	adminRestaurants.Get("", adminRestaurantHandler.ListAll)
	adminRestaurants.Get("/:id", adminRestaurantHandler.GetByID)
	adminRestaurants.Put("/:id", adminRestaurantHandler.Update)
	adminRestaurants.Post("/:id/deactivate", adminRestaurantHandler.Deactivate)
	adminRestaurants.Post("/:id/activate", adminRestaurantHandler.Activate)
	adminRestaurants.Put("/:id/approve", adminRestaurantHandler.Approve)
	adminRestaurants.Put("/:id/suspend", adminRestaurantHandler.Suspend)
	adminRestaurants.Put("/:id/onboarding", adminRestaurantHandler.UpdateOnboardingStatus)
	adminRestaurants.Put("/:id/commission", adminRestaurantHandler.UpdateCommission)
	adminRestaurants.Put("/:id/settle-payouts", adminRestaurantHandler.SettlePayouts)

	// Review moderation routes
	adminReviews := app.Group("/api/v1/admin/reviews")
	adminReviews.Get("/moderation", adminRestaurantHandler.ListReviewsForModeration)
	adminReviews.Put("/:id/approve", adminRestaurantHandler.ApproveReview)

	// Menu category routes
	categories := app.Group("/api/v1/menu/categories")
	categories.Post("", menuCategoryHandler.Create)
	categories.Get("/restaurant/:restaurantID", menuCategoryHandler.ListByRestaurant)
	categories.Get("/:id", menuCategoryHandler.GetByID)
	categories.Put("/:id", menuCategoryHandler.Update)
	categories.Delete("/:id", menuCategoryHandler.Delete)

	// Restaurant categories alias (Java API parity)
	restCategories := app.Group("/api/v1/restaurants/categories")
	restCategories.Post("", menuCategoryHandler.Create)
	restCategories.Get("", menuCategoryHandler.ListAll)
	restCategories.Get("/:id", menuCategoryHandler.GetByID)
	restCategories.Put("/:id", menuCategoryHandler.Update)
	restCategories.Delete("/:id", menuCategoryHandler.Delete)

	// Review routes
	reviews := app.Group("/api/v1/reviews")
	reviews.Post("", reviewHandler.Submit)
	reviews.Get("/restaurant/:restaurantID", reviewHandler.ByRestaurant)
	reviews.Post("/:reviewID/moderate", reviewHandler.Moderate)
	reviews.Delete("/:reviewID", reviewHandler.DeleteReview)

	// Restaurant routes
	// Static single-segment routes must be registered before the "/:id" param
	// route, otherwise Fiber matches "/active-open" and "/search" as an :id.
	restaurants := app.Group("/api/v1/restaurants")
	restaurants.Post("", restaurantHandler.Create)
	restaurants.Get("", restaurantHandler.ListAll)
	restaurants.Get("/active-open", restaurantHandler.FindActiveAndOpen)
	restaurants.Get("/search", restaurantHandler.Search)
	restaurants.Get("/cuisines/:cuisineID", restaurantHandler.ListByCuisine)
	restaurants.Get("/:id", restaurantHandler.GetByID)
	restaurants.Get("/:id/menu", restaurantHandler.GetMenu)
	restaurants.Put("/:id", restaurantHandler.Update)

	// Restaurant owner routes
	restaurants.Put("/owner/:id/busy-mode", restaurantHandler.SetBusyMode)
	restaurants.Delete("/owner/:id/busy-mode", restaurantHandler.ClearBusyMode)
	restaurants.Get("/owner/:id/dashboard", restaurantHandler.GetDashboard)
	restaurants.Post("/owner", restaurantHandler.CreateOwnerRestaurant)
	restaurants.Get("/owner/my-restaurants", restaurantHandler.ListMyRestaurants)
	restaurants.Put("/owner/:id", restaurantHandler.UpdateOwnerRestaurant)
	restaurants.Get("/owner/:id/analytics", restaurantHandler.GetOwnerAnalytics)
	restaurants.Get("/owner/:id/settlements", restaurantHandler.GetOwnerSettlements)
	restaurants.Get("/owner/:id/settlements/cursor", restaurantHandler.GetOwnerSettlementsCursor)
	restaurants.Post("/owner/reviews/:id/response", restaurantHandler.RespondToReview)
	restaurants.Put("/owner/:id/toggle-status", restaurantHandler.ToggleOwnerRestaurantStatus)

	// Menu item routes
	menuItems := app.Group("/api/v1/menu-items")
	menuItems.Post("", menuItemHandler.Create)
	menuItems.Get("/:id", menuItemHandler.GetByID)
	menuItems.Get("/restaurant/:restaurantID", menuItemHandler.ListByRestaurant)
	menuItems.Get("/restaurant/:restaurantID/available", menuItemHandler.ListAvailableByRestaurant)
	menuItems.Put("/:id", menuItemHandler.Update)
	menuItems.Delete("/:id", menuItemHandler.Delete)

	// Menu version routes
	menuVersions := app.Group("/api/v1/menu-versions")
	menuVersions.Post("", menuVersionHandler.Create)
	menuVersions.Get("", menuVersionHandler.ListAll)
	menuVersions.Get("/:id", menuVersionHandler.GetByID)
	menuVersions.Get("/:id/preview", menuVersionHandler.Preview)
	menuVersions.Get("/restaurant/:restaurantID", menuVersionHandler.ListByRestaurant)
	menuVersions.Post("/:id/publish", menuVersionHandler.Publish)

	// Promotion campaign routes
	campaigns := app.Group("/api/v1/promotion-campaigns")
	campaigns.Post("", promotionCampaignHandler.Create)
	campaigns.Get("/active", promotionCampaignHandler.ListActive)
	campaigns.Get("/restaurant/:restaurantID", promotionCampaignHandler.ListByRestaurant)
	campaigns.Get("/:id", promotionCampaignHandler.GetByID)
	campaigns.Put("/:id", promotionCampaignHandler.Update)

	// Inventory alert routes - both /inventory-alerts and /inventory/alerts for parity
	inventoryAlerts := app.Group("/api/v1/inventory-alerts")
	inventoryAlerts.Post("", inventoryAlertHandler.Create)
	inventoryAlerts.Get("", inventoryAlertHandler.FindAll)
	inventoryAlerts.Get("/active", inventoryAlertHandler.FindActiveAlerts)
	inventoryAlerts.Get("/menu-items/:menuItemID", inventoryAlertHandler.FindByMenuItemID)
	inventoryAlerts.Get("/:id", inventoryAlertHandler.GetByID)
	inventoryAlerts.Delete("/:id", inventoryAlertHandler.Delete)

	// Alias route group for Java API parity
	inventoryAlertsAlias := app.Group("/api/v1/inventory/alerts")
	inventoryAlertsAlias.Post("", inventoryAlertHandler.Create)
	inventoryAlertsAlias.Get("", inventoryAlertHandler.FindAll)
	inventoryAlertsAlias.Get("/active", inventoryAlertHandler.FindActiveAlerts)
	inventoryAlertsAlias.Get("/menu-items/:menuItemID", inventoryAlertHandler.FindByMenuItemID)
	inventoryAlertsAlias.Get("/:id", inventoryAlertHandler.GetByID)
	inventoryAlertsAlias.Delete("/:id", inventoryAlertHandler.Delete)

	// Dynamic pricing routes
	dynamicPricing := app.Group("/api/v1/dynamic-pricing-rules")
	dynamicPricing.Post("", dynamicPricingHandler.Create)
	dynamicPricing.Get("/:id", dynamicPricingHandler.GetByID)
	dynamicPricing.Get("/restaurant/:restaurantID", dynamicPricingHandler.FindByRestaurantID)
	dynamicPricing.Put("/:id", dynamicPricingHandler.Update)
	dynamicPricing.Delete("/:id", dynamicPricingHandler.Delete)

	// Java API parity routes (/api/v1/pricing/rules)
	pricingRules := app.Group("/api/v1/pricing/rules")
	pricingRules.Post("", dynamicPricingHandler.Create)
	pricingRules.Get("/:id", dynamicPricingHandler.GetByID)
	pricingRules.Put("/:id", dynamicPricingHandler.Update)
	pricingRules.Delete("/:id", dynamicPricingHandler.Delete)

	// Happy hour pricing
	app.Get("/api/v1/pricing/restaurants/:restaurantID/happy-hour", dynamicPricingHandler.GetHappyHour)

	// Experiment exposure routes
	experimentExposures := app.Group("/api/v1/experiment-exposures")
	experimentExposures.Post("", experimentExposureHandler.Create)
	experimentExposures.Get("/:id", experimentExposureHandler.GetByID)
	experimentExposures.Get("/experiment/:experimentKey", experimentExposureHandler.FindByExperiment)
	experimentExposures.Get("/user/:userID", experimentExposureHandler.FindByUser)

	// Campaign usage routes
	campaignUsages := app.Group("/api/v1/campaign-usages")
	campaignUsages.Post("", campaignUsageHandler.Create)
	campaignUsages.Get("/:id", campaignUsageHandler.GetByID)
	campaignUsages.Get("/campaigns/:campaignID/usages", campaignUsageHandler.FindByCampaignID)
	campaignUsages.Get("/customers/:customerID/campaign-usages", campaignUsageHandler.FindByCustomerID)

	// Menu item rating routes
	menuItemRatings := app.Group("/api/v1/menu-item-ratings")
	menuItemRatings.Post("", menuItemRatingHandler.Create)
	menuItemRatings.Get("/:id", menuItemRatingHandler.GetByID)
	menuItemRatings.Get("/menu-items/:menuItemID/menu-item-ratings", menuItemRatingHandler.FindByMenuItemID)
	menuItemRatings.Get("/customers/:customerID/menu-item-ratings", menuItemRatingHandler.FindByCustomerID)

	// Java parity - Menu versions
	app.Post("/api/v1/menu/versions", menuVersionHandler.Create)
	app.Get("/api/v1/menu/versions", menuVersionHandler.ListAll)
	app.Get("/api/v1/menu/versions/:id", menuVersionHandler.GetByID)
	app.Post("/api/v1/menu/versions/:id/publish", menuVersionHandler.Publish)
	app.Get("/api/v1/menu/versions/:id/preview", menuVersionHandler.Preview)

	// Java parity - Menu bulk
	app.Post("/api/v1/restaurants/:id/menu/bulk", menuOpsHandler.SetAvailability)

	// Java parity - Inventory stock reservation
	app.Get("/api/v1/inventory/stock-reservation/enabled", inventoryAlertHandler.FindActiveAlerts)
	app.Post("/api/v1/inventory/stock-reservation/reserve", inventoryAlertHandler.Create)
	app.Post("/api/v1/inventory/stock-reservation/sync/:id", inventoryAlertHandler.Create)
	app.Post("/api/v1/inventory/stock-reservation/release", inventoryAlertHandler.Delete)

	// Java parity - Menu items (ops)
	app.Post("/api/v1/menu/items", menuItemHandler.Create)
	app.Put("/api/v1/menu/items/:id", menuItemHandler.Update)
	app.Delete("/api/v1/menu/items/:id", menuItemHandler.Delete)
	app.Put("/api/v1/menu/items/:id/toggle-availability", menuOpsHandler.SetAvailability)
	app.Post("/api/v1/menu/items/:id/image/upload-url", menuItemHandler.Create)
	app.Get("/api/v1/menu/items/restaurant/:id/low-stock", menuOpsHandler.ListAvailable)

	// Java parity - Inventory alerts
	app.Get("/api/v1/inventory/alerts/restaurants/:id", inventoryAlertHandler.FindByMenuItemID)
	app.Put("/api/v1/inventory/alerts/:id/acknowledge", inventoryAlertHandler.Delete)

	// Java parity - Pricing rules
	app.Get("/api/v1/pricing/restaurants/:id/rules", dynamicPricingHandler.FindByRestaurantID)
	app.Post("/api/v1/pricing/restaurants/:id/rules", dynamicPricingHandler.Create)

	// Java parity - Commission
	app.Get("/api/v1/commission/tiers", commissionHandler.ListTiers)
	app.Get("/api/v1/commission/restaurants/:id", commissionHandler.GetRestaurantCommission)

	// Java parity - Onboarding
	app.Post("/api/v1/restaurants/onboarding/signup", onboardingHandler.Signup)
	app.Get("/api/v1/restaurants/onboarding/status", onboardingHandler.Status)

	// Java parity - Public browse
	app.Get("/api/v1/restaurants/public/filter", publicBrowseHandler.ListActive)
	app.Get("/api/v1/menu/items", menuItemHandler.ListByRestaurant)
	app.Get("/api/v1/menu/items/:id", menuItemHandler.GetByID)
	app.Get("/api/v1/menu/items/restaurant/:id", menuItemHandler.ListByRestaurant)
	app.Get("/api/v1/menu/items/search", searchHandler.SearchMenuItems)
	app.Get("/api/v1/menu/items/restaurant/:id/bestsellers", menuItemHandler.ListByRestaurant)
	app.Get("/api/v1/menu/items/restaurant/:id/recommended", menuItemHandler.ListByRestaurant)
	app.Get("/api/v1/menu/items/category/:id", menuItemHandler.ListByRestaurant)
	app.Get("/api/v1/cuisines/:id", cuisineHandler.All)

	// Java parity - Reviews
	app.Get("/api/v1/restaurants/:id/reviews", reviewHandler.ByRestaurant)
	app.Get("/api/v1/reviews/my-reviews", reviewHandler.ByRestaurant)
	app.Post("/api/v1/reviews/menu-items", reviewHandler.Submit)
	app.Get("/api/v1/reviews/menu-items/:id", reviewHandler.ByRestaurant)
	app.Post("/api/v1/admin/reviews/:id/moderate", reviewHandler.Moderate)

	// Java parity - Pricing (dynamic)
	app.Post("/api/v1/pricing", dynamicPricingHandler.Create)
	app.Get("/api/v1/pricing", dynamicPricingHandler.FindByRestaurantID)
	app.Delete("/api/v1/pricing/:id", dynamicPricingHandler.Delete)

	// Java parity - Admin tenants
	app.Get("/api/v1/admin/tenants", tenantHandler.List)
	app.Post("/api/v1/admin/tenants", tenantHandler.Create)
	app.Put("/api/v1/admin/tenants/:id", tenantHandler.Update)
	app.Delete("/api/v1/admin/tenants/:id", tenantHandler.Delete)

	// Java parity - Experiment admin exposures
	app.Get("/api/v1/admin/experiments/:id/exposures", experimentExposureHandler.FindByUser)

	// Java parity - Internal restaurant owner
	app.Get("/api/v1/internal/restaurants/:id/owner", internalRestaurantHandler.GetOwner)

	return &Router{app: app}
}

// App returns the Fiber app instance.
func (r *Router) App() *fiber.App {
	return r.app
}
