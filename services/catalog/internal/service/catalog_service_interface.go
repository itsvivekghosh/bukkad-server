package service

import (
	"context"
	"time"

	"github.com/bhukkad/catalog/internal/model"
	"github.com/google/uuid"
)

// CatalogServiceInterface defines the contract for the catalog service.
// All methods used by HTTP handlers are declared here for mockability.
type CatalogServiceInterface interface {
	// Restaurant operations
	CreateRestaurant(ctx context.Context, restaurant *model.Restaurant) error
	GetRestaurant(ctx context.Context, id uuid.UUID) (*model.Restaurant, error)
	UpdateRestaurant(ctx context.Context, restaurant *model.Restaurant) error
	DeleteRestaurant(ctx context.Context, id uuid.UUID) error
	SearchRestaurants(ctx context.Context, filter model.RestaurantSearchFilter) ([]*model.Restaurant, int64, error)
	GetNearbyRestaurants(ctx context.Context, lat, lng, radius float64, filter model.RestaurantSearchFilter) ([]*model.Restaurant, int64, error)
	GetCategoriesByRestaurant(ctx context.Context, restaurantID uuid.UUID) ([]*model.Category, error)
	CreateCategory(ctx context.Context, req *model.Category) error
	SetRestaurantCommission(ctx context.Context, id uuid.UUID, rate float64) error
	SetOnboardingStatus(ctx context.Context, id uuid.UUID, status string) error
	GetOnboardingStatus(ctx context.Context, userID string) (map[string]interface{}, error)
	GetOwnerOrderStats(ctx context.Context, id uuid.UUID, days int) (int64, float64, float64, error)
	ListOwnerSettlements(ctx context.Context, id uuid.UUID, page, size int) ([]*model.OwnerSettlement, int64, error)
	ListOwnerSettlementsCursor(ctx context.Context, id uuid.UUID, cursorID int64, size int) ([]*model.OwnerSettlement, error)
	UpdateRestaurantStatus(ctx context.Context, id uuid.UUID, isOpen bool) error
	UpdateRestaurantOperatingHours(ctx context.Context, id uuid.UUID, hours string) error
	GetCommissionTiers(ctx context.Context) ([]model.CommissionTier, error)
	GetRestaurantCommission(ctx context.Context, id uuid.UUID) (*model.RestaurantCommission, error)
	SettlePayouts(ctx context.Context, id uuid.UUID) error
	ToggleRestaurantOpenStatus(ctx context.Context, id uuid.UUID, isOpen bool) (*model.Restaurant, error)
	SetRestaurantBusyMode(ctx context.Context, id uuid.UUID, busy bool, until *time.Time) error
	GetBestsellers(ctx context.Context, restaurantID uuid.UUID, limit int) ([]*model.MenuItem, error)
	GetRecommended(ctx context.Context, restaurantID uuid.UUID, limit int) ([]*model.MenuItem, error)
	ListRestaurantsByOwner(ctx context.Context, ownerID string) ([]*model.Restaurant, error)

	// Menu item operations
	CreateMenuItem(ctx context.Context, item *model.MenuItem) error
	GetMenuItems(ctx context.Context, restaurantID uuid.UUID, filter model.MenuItemSearchFilter) ([]*model.MenuItem, int64, error)
	GetMenuItem(ctx context.Context, id uuid.UUID) (*model.MenuItem, error)
	UpdateMenuItem(ctx context.Context, item *model.MenuItem) error
	DeleteMenuItem(ctx context.Context, id uuid.UUID) error
	UpdateMenuItemAvailability(ctx context.Context, id uuid.UUID, isAvailable bool) error
	CreateMenuItemVariant(ctx context.Context, variant *model.MenuItemVariant) error
	GetMenuItemVariants(ctx context.Context, menuItemID uuid.UUID) ([]*model.MenuItemVariant, error)
	UpdateMenuItemVariant(ctx context.Context, variant *model.MenuItemVariant) error
	DeleteMenuItemVariant(ctx context.Context, id uuid.UUID) error
	GetMenuItemsByIDs(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]*model.MenuItem, error)
	SearchMenuItems(ctx context.Context, query string, limit int) ([]*model.MenuItem, error)
	BulkUpsertMenuItems(ctx context.Context, restaurantID uuid.UUID, items []model.BulkMenuItem) error

	// Inventory operations
	GetInventory(ctx context.Context, menuItemID uuid.UUID) (*model.Inventory, error)
	UpdateInventory(ctx context.Context, inventory *model.Inventory) error
	ReserveStock(ctx context.Context, menuItemID uuid.UUID, quantity int) error
	ReleaseStock(ctx context.Context, menuItemID uuid.UUID, quantity int) error
	GetLowStockItems(ctx context.Context, restaurantID uuid.UUID) ([]*model.Inventory, error)
	RaiseInventoryAlert(ctx context.Context, alert *model.InventoryAlert) error
	ListInventoryAlerts(ctx context.Context, menuItemID uuid.UUID) ([]*model.InventoryAlert, error)
	AcknowledgeInventoryAlert(ctx context.Context, id uuid.UUID) error

	// Rating operations
	CreateRating(ctx context.Context, rating *model.Rating) error
	GetRatingsByEntity(ctx context.Context, entityType string, entityID uuid.UUID, filter model.SearchFilter) ([]*model.Rating, int64, error)

	// Image operations
	UploadImage(ctx context.Context, image *model.Image) error
	GetImagesByEntity(ctx context.Context, entityType string, entityID uuid.UUID) ([]*model.Image, error)
	DeleteImage(ctx context.Context, id uuid.UUID) error
	GetImageUploadURL(ctx context.Context, id uuid.UUID, contentType string) (string, error)

	// Review operations
	SubmitReview(ctx context.Context, review *model.Review) error
	GetReview(ctx context.Context, id uuid.UUID) (*model.Review, error)
	ModerateReview(ctx context.Context, id uuid.UUID, status model.ReviewStatus) (*model.Review, error)
	DeleteReview(ctx context.Context, id uuid.UUID) error
	ListReviewsByRestaurant(ctx context.Context, restaurantID uuid.UUID, page, pageSize int) ([]*model.Review, int64, error)
	ListReviewsByMenuItem(ctx context.Context, menuItemID uuid.UUID, page, pageSize int) ([]*model.Review, int64, error)
	ListReviewsByOrder(ctx context.Context, orderID uuid.UUID, page, pageSize int) ([]*model.Review, int64, error)
	ListReviewsByCustomer(ctx context.Context, customerID uuid.UUID, page, pageSize int) ([]*model.Review, int64, error)
	RespondToReview(ctx context.Context, reviewID uuid.UUID, response string) (*model.Review, error)

	// Promotion operations
	CreatePromotion(ctx context.Context, promotion *model.RestaurantPromotion) error
	GetPromotion(ctx context.Context, id uuid.UUID) (*model.RestaurantPromotion, error)
	ListPromotions(ctx context.Context, restaurantID uuid.UUID) ([]*model.RestaurantPromotion, error)
	UpdatePromotion(ctx context.Context, promotion *model.RestaurantPromotion) error
	DeletePromotion(ctx context.Context, id uuid.UUID) error
	EvaluateBestDiscount(ctx context.Context, req model.PromotionEvaluateRequest) (*model.PromotionDiscountResult, error)

	// Promo banner operations
	CreatePromoBanner(ctx context.Context, banner *model.PromoBanner) error
	GetPromoBanner(ctx context.Context, id uuid.UUID) (*model.PromoBanner, error)
	UpdatePromoBanner(ctx context.Context, banner *model.PromoBanner) error
	DeletePromoBanner(ctx context.Context, id uuid.UUID) error
	ListActivePromoBanners(ctx context.Context) ([]*model.PromoBanner, error)

	// Pricing rule operations
	CreatePricingRule(ctx context.Context, rule *model.DynamicPricingRule) error
	ListPricingRules(ctx context.Context, restaurantID uuid.UUID) ([]*model.DynamicPricingRule, error)
	GetPricingRule(ctx context.Context, id uuid.UUID) (*model.DynamicPricingRule, error)
	UpdatePricingRule(ctx context.Context, rule *model.DynamicPricingRule) error
	DeletePricingRule(ctx context.Context, id uuid.UUID) error

	// Search operations
	UnifiedSearch(ctx context.Context, keyword string, limit int) (interface{}, error)
	SearchSuggest(ctx context.Context, prefix string, limit int) ([]string, error)
	Suggest(ctx context.Context, prefix string, limit int) ([]model.AutocompleteSuggestion, error)
	GetAllCuisines(ctx context.Context) ([]*model.Cuisine, error)
	CreateCuisine(ctx context.Context, name string) (*model.Cuisine, error)
	GetFeed(ctx context.Context) ([]*model.FeedItem, error)

	// Feed/Recommendation operations
	GetReorderSuggestions(ctx context.Context, customerID uuid.UUID) ([]*model.MenuItem, error)
	GetForYou(ctx context.Context, customerID uuid.UUID) ([]*model.MenuItem, error)
	SurpriseMe(ctx context.Context, userID uuid.UUID) (*model.MenuItem, error)

	// Menu version operations
	SnapshotMenuVersion(ctx context.Context, restaurantID uuid.UUID, label string, snapshot map[string]interface{}) (*model.MenuVersion, error)
	GetMenuVersion(ctx context.Context, id uuid.UUID) (*model.MenuVersion, error)
	GetMenuVersionHistory(ctx context.Context, restaurantID uuid.UUID) ([]*model.MenuVersion, error)
	PublishMenuVersion(ctx context.Context, id uuid.UUID) (*model.MenuVersion, error)
	PreviewMenuVersion(ctx context.Context, id uuid.UUID) (map[string]interface{}, error)
	GetMenuSnapshot(ctx context.Context, restaurantID string) (interface{}, error)
	GetRestaurantOwner(ctx context.Context, restaurantID string) (interface{}, error)

	// Menu category operations
	CreateMenuCategory(ctx context.Context, category *model.MenuCategory) error
	ListMenuCategories(ctx context.Context, filter model.MenuCategoryFilter) ([]*model.MenuCategory, error)
	UpdateMenuCategory(ctx context.Context, category *model.MenuCategory) error
	DeleteMenuCategory(ctx context.Context, id uuid.UUID) error
	GetMenuCategoriesByRestaurant(ctx context.Context, restaurantID uuid.UUID) ([]*model.MenuCategory, error)
	GetCuisineByID(ctx context.Context, id uuid.UUID) (*model.Cuisine, error)

	// Experiment operations
	RecordExperimentExposure(ctx context.Context, exposure *model.RestaurantExperiment) error
	GetExperimentExposure(ctx context.Context, experimentKey string, userID uuid.UUID) (*model.RestaurantExperiment, error)

	// Inventory reservation operations
	ReserveStockItems(ctx context.Context, items []model.StockReservationItem, ttl time.Duration) error
	ReleaseStockItems(ctx context.Context, items []model.StockReservationItem) error
	ExpireReservations(ctx context.Context) (int, error)
	GetActiveReservations(ctx context.Context, menuItemID uuid.UUID) ([]*model.InventoryReservation, error)
	SyncStockReservation(ctx context.Context, menuItemID uuid.UUID) error

	// Tenant operations
	ListTenants(ctx context.Context) ([]*model.Tenant, error)
	CreateTenant(ctx context.Context, tenant *model.Tenant) error
	UpdateTenant(ctx context.Context, tenant *model.Tenant) error
	DeleteTenant(ctx context.Context, id uuid.UUID) error

	// Autocomplete operations
	RefreshAutocomplete(ctx context.Context) error
}

// Compile-time check that CatalogService implements CatalogServiceInterface
var _ CatalogServiceInterface = (*CatalogService)(nil)
