package handler

import (
	"context"
	"time"

	"github.com/bhukkad/catalog/internal/model"
	"github.com/bhukkad/catalog/internal/service"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
)

// MockCatalogService mocks CatalogServiceInterface
type MockCatalogService struct {
	mock.Mock
}

// Restaurant operations
func (m *MockCatalogService) CreateRestaurant(ctx context.Context, restaurant *model.Restaurant) error {
	args := m.Called(ctx, restaurant)
	return args.Error(0)
}

func (m *MockCatalogService) GetRestaurant(ctx context.Context, id uuid.UUID) (*model.Restaurant, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.Restaurant), args.Error(1)
}

func (m *MockCatalogService) UpdateRestaurant(ctx context.Context, restaurant *model.Restaurant) error {
	args := m.Called(ctx, restaurant)
	return args.Error(0)
}

func (m *MockCatalogService) DeleteRestaurant(ctx context.Context, id uuid.UUID) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockCatalogService) SearchRestaurants(ctx context.Context, filter model.RestaurantSearchFilter) ([]*model.Restaurant, int64, error) {
	args := m.Called(ctx, filter)
	if args.Get(0) == nil {
		return nil, args.Get(1).(int64), args.Error(2)
	}
	return args.Get(0).([]*model.Restaurant), args.Get(1).(int64), args.Error(2)
}

func (m *MockCatalogService) GetNearbyRestaurants(ctx context.Context, lat, lng, radius float64, filter model.RestaurantSearchFilter) ([]*model.Restaurant, int64, error) {
	args := m.Called(ctx, lat, lng, radius, filter)
	if args.Get(0) == nil {
		return nil, args.Get(1).(int64), args.Error(2)
	}
	return args.Get(0).([]*model.Restaurant), args.Get(1).(int64), args.Error(2)
}

func (m *MockCatalogService) GetCategoriesByRestaurant(ctx context.Context, restaurantID uuid.UUID) ([]*model.Category, error) {
	args := m.Called(ctx, restaurantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*model.Category), args.Error(1)
}

func (m *MockCatalogService) CreateCategory(ctx context.Context, req *model.Category) error {
	args := m.Called(ctx, req)
	return args.Error(0)
}

func (m *MockCatalogService) SetRestaurantCommission(ctx context.Context, id uuid.UUID, rate float64) error {
	args := m.Called(ctx, id, rate)
	return args.Error(0)
}

func (m *MockCatalogService) SetOnboardingStatus(ctx context.Context, id uuid.UUID, status string) error {
	args := m.Called(ctx, id, status)
	return args.Error(0)
}

func (m *MockCatalogService) GetOnboardingStatus(ctx context.Context, userID string) (map[string]interface{}, error) {
	args := m.Called(ctx, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(map[string]interface{}), args.Error(1)
}

func (m *MockCatalogService) GetOwnerOrderStats(ctx context.Context, id uuid.UUID, days int) (int64, float64, float64, error) {
	args := m.Called(ctx, id, days)
	return args.Get(0).(int64), args.Get(1).(float64), args.Get(2).(float64), args.Error(3)
}

func (m *MockCatalogService) ListOwnerSettlements(ctx context.Context, id uuid.UUID, page, size int) ([]*model.OwnerSettlement, int64, error) {
	args := m.Called(ctx, id, page, size)
	if args.Get(0) == nil {
		return nil, args.Get(1).(int64), args.Error(2)
	}
	return args.Get(0).([]*model.OwnerSettlement), args.Get(1).(int64), args.Error(2)
}

func (m *MockCatalogService) ListOwnerSettlementsCursor(ctx context.Context, id uuid.UUID, cursorID int64, size int) ([]*model.OwnerSettlement, error) {
	args := m.Called(ctx, id, cursorID, size)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*model.OwnerSettlement), args.Error(1)
}

func (m *MockCatalogService) UpdateRestaurantStatus(ctx context.Context, id uuid.UUID, isOpen bool) error {
	args := m.Called(ctx, id, isOpen)
	return args.Error(0)
}

func (m *MockCatalogService) UpdateRestaurantOperatingHours(ctx context.Context, id uuid.UUID, hours string) error {
	args := m.Called(ctx, id, hours)
	return args.Error(0)
}

func (m *MockCatalogService) GetCommissionTiers(ctx context.Context) ([]model.CommissionTier, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]model.CommissionTier), args.Error(1)
}

func (m *MockCatalogService) GetRestaurantCommission(ctx context.Context, id uuid.UUID) (*model.RestaurantCommission, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.RestaurantCommission), args.Error(1)
}

func (m *MockCatalogService) SettlePayouts(ctx context.Context, id uuid.UUID) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockCatalogService) ToggleRestaurantOpenStatus(ctx context.Context, id uuid.UUID, isOpen bool) (*model.Restaurant, error) {
	args := m.Called(ctx, id, isOpen)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.Restaurant), args.Error(1)
}

func (m *MockCatalogService) SetRestaurantBusyMode(ctx context.Context, id uuid.UUID, busy bool, until *time.Time) error {
	args := m.Called(ctx, id, busy, until)
	return args.Error(0)
}

func (m *MockCatalogService) GetBestsellers(ctx context.Context, restaurantID uuid.UUID, limit int) ([]*model.MenuItem, error) {
	args := m.Called(ctx, restaurantID, limit)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*model.MenuItem), args.Error(1)
}

func (m *MockCatalogService) GetRecommended(ctx context.Context, restaurantID uuid.UUID, limit int) ([]*model.MenuItem, error) {
	args := m.Called(ctx, restaurantID, limit)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*model.MenuItem), args.Error(1)
}

func (m *MockCatalogService) ListRestaurantsByOwner(ctx context.Context, ownerID string) ([]*model.Restaurant, error) {
	args := m.Called(ctx, ownerID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*model.Restaurant), args.Error(1)
}

// Menu item operations
func (m *MockCatalogService) CreateMenuItem(ctx context.Context, item *model.MenuItem) error {
	args := m.Called(ctx, item)
	return args.Error(0)
}

func (m *MockCatalogService) GetMenuItems(ctx context.Context, restaurantID uuid.UUID, filter model.MenuItemSearchFilter) ([]*model.MenuItem, int64, error) {
	args := m.Called(ctx, restaurantID, filter)
	if args.Get(0) == nil {
		return nil, args.Get(1).(int64), args.Error(2)
	}
	return args.Get(0).([]*model.MenuItem), args.Get(1).(int64), args.Error(2)
}

func (m *MockCatalogService) GetMenuItem(ctx context.Context, id uuid.UUID) (*model.MenuItem, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.MenuItem), args.Error(1)
}

func (m *MockCatalogService) UpdateMenuItem(ctx context.Context, item *model.MenuItem) error {
	args := m.Called(ctx, item)
	return args.Error(0)
}

func (m *MockCatalogService) DeleteMenuItem(ctx context.Context, id uuid.UUID) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockCatalogService) UpdateMenuItemAvailability(ctx context.Context, id uuid.UUID, isAvailable bool) error {
	args := m.Called(ctx, id, isAvailable)
	return args.Error(0)
}

func (m *MockCatalogService) CreateMenuItemVariant(ctx context.Context, variant *model.MenuItemVariant) error {
	args := m.Called(ctx, variant)
	return args.Error(0)
}

func (m *MockCatalogService) GetMenuItemVariants(ctx context.Context, menuItemID uuid.UUID) ([]*model.MenuItemVariant, error) {
	args := m.Called(ctx, menuItemID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*model.MenuItemVariant), args.Error(1)
}

func (m *MockCatalogService) UpdateMenuItemVariant(ctx context.Context, variant *model.MenuItemVariant) error {
	args := m.Called(ctx, variant)
	return args.Error(0)
}

func (m *MockCatalogService) DeleteMenuItemVariant(ctx context.Context, id uuid.UUID) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockCatalogService) GetMenuItemsByIDs(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]*model.MenuItem, error) {
	args := m.Called(ctx, ids)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(map[uuid.UUID]*model.MenuItem), args.Error(1)
}

func (m *MockCatalogService) SearchMenuItems(ctx context.Context, query string, limit int) ([]*model.MenuItem, error) {
	args := m.Called(ctx, query, limit)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*model.MenuItem), args.Error(1)
}

func (m *MockCatalogService) BulkUpsertMenuItems(ctx context.Context, restaurantID uuid.UUID, items []model.BulkMenuItem) error {
	args := m.Called(ctx, restaurantID, items)
	return args.Error(0)
}

// Inventory operations
func (m *MockCatalogService) GetInventory(ctx context.Context, menuItemID uuid.UUID) (*model.Inventory, error) {
	args := m.Called(ctx, menuItemID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.Inventory), args.Error(1)
}

func (m *MockCatalogService) UpdateInventory(ctx context.Context, inventory *model.Inventory) error {
	args := m.Called(ctx, inventory)
	return args.Error(0)
}

func (m *MockCatalogService) ReserveStock(ctx context.Context, menuItemID uuid.UUID, quantity int) error {
	args := m.Called(ctx, menuItemID, quantity)
	return args.Error(0)
}

func (m *MockCatalogService) ReleaseStock(ctx context.Context, menuItemID uuid.UUID, quantity int) error {
	args := m.Called(ctx, menuItemID, quantity)
	return args.Error(0)
}

func (m *MockCatalogService) GetLowStockItems(ctx context.Context, restaurantID uuid.UUID) ([]*model.Inventory, error) {
	args := m.Called(ctx, restaurantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*model.Inventory), args.Error(1)
}

func (m *MockCatalogService) RaiseInventoryAlert(ctx context.Context, alert *model.InventoryAlert) error {
	args := m.Called(ctx, alert)
	return args.Error(0)
}

func (m *MockCatalogService) ListInventoryAlerts(ctx context.Context, menuItemID uuid.UUID) ([]*model.InventoryAlert, error) {
	args := m.Called(ctx, menuItemID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*model.InventoryAlert), args.Error(1)
}

func (m *MockCatalogService) AcknowledgeInventoryAlert(ctx context.Context, id uuid.UUID) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

// Rating operations
func (m *MockCatalogService) CreateRating(ctx context.Context, rating *model.Rating) error {
	args := m.Called(ctx, rating)
	return args.Error(0)
}

func (m *MockCatalogService) GetRatingsByEntity(ctx context.Context, entityType string, entityID uuid.UUID, filter model.SearchFilter) ([]*model.Rating, int64, error) {
	args := m.Called(ctx, entityType, entityID, filter)
	if args.Get(0) == nil {
		return nil, args.Get(1).(int64), args.Error(2)
	}
	return args.Get(0).([]*model.Rating), args.Get(1).(int64), args.Error(2)
}

// Image operations
func (m *MockCatalogService) UploadImage(ctx context.Context, image *model.Image) error {
	args := m.Called(ctx, image)
	return args.Error(0)
}

func (m *MockCatalogService) GetImagesByEntity(ctx context.Context, entityType string, entityID uuid.UUID) ([]*model.Image, error) {
	args := m.Called(ctx, entityType, entityID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*model.Image), args.Error(1)
}

func (m *MockCatalogService) DeleteImage(ctx context.Context, id uuid.UUID) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockCatalogService) GetImageUploadURL(ctx context.Context, id uuid.UUID, contentType string) (string, error) {
	args := m.Called(ctx, id, contentType)
	if args.Get(0) == nil {
		return "", args.Error(1)
	}
	return args.Get(0).(string), args.Error(1)
}

// Review operations
func (m *MockCatalogService) SubmitReview(ctx context.Context, review *model.Review) error {
	args := m.Called(ctx, review)
	return args.Error(0)
}

func (m *MockCatalogService) GetReview(ctx context.Context, id uuid.UUID) (*model.Review, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.Review), args.Error(1)
}

func (m *MockCatalogService) ModerateReview(ctx context.Context, id uuid.UUID, status model.ReviewStatus) (*model.Review, error) {
	args := m.Called(ctx, id, status)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.Review), args.Error(1)
}

func (m *MockCatalogService) DeleteReview(ctx context.Context, id uuid.UUID) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockCatalogService) ListReviewsByRestaurant(ctx context.Context, restaurantID uuid.UUID, page, pageSize int) ([]*model.Review, int64, error) {
	args := m.Called(ctx, restaurantID, page, pageSize)
	if args.Get(0) == nil {
		return nil, args.Get(1).(int64), args.Error(2)
	}
	return args.Get(0).([]*model.Review), args.Get(1).(int64), args.Error(2)
}

func (m *MockCatalogService) ListReviewsByMenuItem(ctx context.Context, menuItemID uuid.UUID, page, pageSize int) ([]*model.Review, int64, error) {
	args := m.Called(ctx, menuItemID, page, pageSize)
	if args.Get(0) == nil {
		return nil, args.Get(1).(int64), args.Error(2)
	}
	return args.Get(0).([]*model.Review), args.Get(1).(int64), args.Error(2)
}

func (m *MockCatalogService) ListReviewsByOrder(ctx context.Context, orderID uuid.UUID, page, pageSize int) ([]*model.Review, int64, error) {
	args := m.Called(ctx, orderID, page, pageSize)
	if args.Get(0) == nil {
		return nil, args.Get(1).(int64), args.Error(2)
	}
	return args.Get(0).([]*model.Review), args.Get(1).(int64), args.Error(2)
}

func (m *MockCatalogService) ListReviewsByCustomer(ctx context.Context, customerID uuid.UUID, page, pageSize int) ([]*model.Review, int64, error) {
	args := m.Called(ctx, customerID, page, pageSize)
	if args.Get(0) == nil {
		return nil, args.Get(1).(int64), args.Error(2)
	}
	return args.Get(0).([]*model.Review), args.Get(1).(int64), args.Error(2)
}

func (m *MockCatalogService) RespondToReview(ctx context.Context, reviewID uuid.UUID, response string) (*model.Review, error) {
	args := m.Called(ctx, reviewID, response)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.Review), args.Error(1)
}

// Promotion operations
func (m *MockCatalogService) CreatePromotion(ctx context.Context, promotion *model.RestaurantPromotion) error {
	args := m.Called(ctx, promotion)
	return args.Error(0)
}

func (m *MockCatalogService) GetPromotion(ctx context.Context, id uuid.UUID) (*model.RestaurantPromotion, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.RestaurantPromotion), args.Error(1)
}

func (m *MockCatalogService) ListPromotions(ctx context.Context, restaurantID uuid.UUID) ([]*model.RestaurantPromotion, error) {
	args := m.Called(ctx, restaurantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*model.RestaurantPromotion), args.Error(1)
}

func (m *MockCatalogService) UpdatePromotion(ctx context.Context, promotion *model.RestaurantPromotion) error {
	args := m.Called(ctx, promotion)
	return args.Error(0)
}

func (m *MockCatalogService) DeletePromotion(ctx context.Context, id uuid.UUID) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockCatalogService) EvaluateBestDiscount(ctx context.Context, req model.PromotionEvaluateRequest) (*model.PromotionDiscountResult, error) {
	args := m.Called(ctx, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.PromotionDiscountResult), args.Error(1)
}

// Promo banner operations
func (m *MockCatalogService) CreatePromoBanner(ctx context.Context, banner *model.PromoBanner) error {
	args := m.Called(ctx, banner)
	return args.Error(0)
}

func (m *MockCatalogService) GetPromoBanner(ctx context.Context, id uuid.UUID) (*model.PromoBanner, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.PromoBanner), args.Error(1)
}

func (m *MockCatalogService) UpdatePromoBanner(ctx context.Context, banner *model.PromoBanner) error {
	args := m.Called(ctx, banner)
	return args.Error(0)
}

func (m *MockCatalogService) DeletePromoBanner(ctx context.Context, id uuid.UUID) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockCatalogService) ListActivePromoBanners(ctx context.Context) ([]*model.PromoBanner, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*model.PromoBanner), args.Error(1)
}

// Pricing rule operations
func (m *MockCatalogService) CreatePricingRule(ctx context.Context, rule *model.DynamicPricingRule) error {
	args := m.Called(ctx, rule)
	return args.Error(0)
}

func (m *MockCatalogService) ListPricingRules(ctx context.Context, restaurantID uuid.UUID) ([]*model.DynamicPricingRule, error) {
	args := m.Called(ctx, restaurantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*model.DynamicPricingRule), args.Error(1)
}

func (m *MockCatalogService) GetPricingRule(ctx context.Context, id uuid.UUID) (*model.DynamicPricingRule, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.DynamicPricingRule), args.Error(1)
}

func (m *MockCatalogService) UpdatePricingRule(ctx context.Context, rule *model.DynamicPricingRule) error {
	args := m.Called(ctx, rule)
	return args.Error(0)
}

func (m *MockCatalogService) DeletePricingRule(ctx context.Context, id uuid.UUID) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

// Search operations
func (m *MockCatalogService) UnifiedSearch(ctx context.Context, keyword string, limit int) (interface{}, error) {
	args := m.Called(ctx, keyword, limit)
	return args.Get(0), args.Error(1)
}

func (m *MockCatalogService) SearchSuggest(ctx context.Context, prefix string, limit int) ([]string, error) {
	args := m.Called(ctx, prefix, limit)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]string), args.Error(1)
}

func (m *MockCatalogService) Suggest(ctx context.Context, prefix string, limit int) ([]model.AutocompleteSuggestion, error) {
	args := m.Called(ctx, prefix, limit)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]model.AutocompleteSuggestion), args.Error(1)
}

func (m *MockCatalogService) GetAllCuisines(ctx context.Context) ([]*model.Cuisine, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*model.Cuisine), args.Error(1)
}

func (m *MockCatalogService) CreateCuisine(ctx context.Context, name string) (*model.Cuisine, error) {
	args := m.Called(ctx, name)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.Cuisine), args.Error(1)
}

func (m *MockCatalogService) GetFeed(ctx context.Context) ([]*model.FeedItem, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*model.FeedItem), args.Error(1)
}

// Feed/Recommendation operations
func (m *MockCatalogService) GetReorderSuggestions(ctx context.Context, customerID uuid.UUID) ([]*model.MenuItem, error) {
	args := m.Called(ctx, customerID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*model.MenuItem), args.Error(1)
}

func (m *MockCatalogService) GetForYou(ctx context.Context, customerID uuid.UUID) ([]*model.MenuItem, error) {
	args := m.Called(ctx, customerID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*model.MenuItem), args.Error(1)
}

func (m *MockCatalogService) SurpriseMe(ctx context.Context, userID uuid.UUID) (*model.MenuItem, error) {
	args := m.Called(ctx, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.MenuItem), args.Error(1)
}

// Menu version operations
func (m *MockCatalogService) SnapshotMenuVersion(ctx context.Context, restaurantID uuid.UUID, label string, snapshot map[string]interface{}) (*model.MenuVersion, error) {
	args := m.Called(ctx, restaurantID, label, snapshot)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.MenuVersion), args.Error(1)
}

func (m *MockCatalogService) GetMenuVersion(ctx context.Context, id uuid.UUID) (*model.MenuVersion, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.MenuVersion), args.Error(1)
}

func (m *MockCatalogService) GetMenuVersionHistory(ctx context.Context, restaurantID uuid.UUID) ([]*model.MenuVersion, error) {
	args := m.Called(ctx, restaurantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*model.MenuVersion), args.Error(1)
}

func (m *MockCatalogService) PublishMenuVersion(ctx context.Context, id uuid.UUID) (*model.MenuVersion, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.MenuVersion), args.Error(1)
}

func (m *MockCatalogService) PreviewMenuVersion(ctx context.Context, id uuid.UUID) (map[string]interface{}, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(map[string]interface{}), args.Error(1)
}

func (m *MockCatalogService) GetMenuSnapshot(ctx context.Context, restaurantID string) (interface{}, error) {
	args := m.Called(ctx, restaurantID)
	return args.Get(0), args.Error(1)
}

func (m *MockCatalogService) GetRestaurantOwner(ctx context.Context, restaurantID string) (interface{}, error) {
	args := m.Called(ctx, restaurantID)
	return args.Get(0), args.Error(1)
}

// Menu category operations
func (m *MockCatalogService) CreateMenuCategory(ctx context.Context, category *model.MenuCategory) error {
	args := m.Called(ctx, category)
	return args.Error(0)
}

func (m *MockCatalogService) ListMenuCategories(ctx context.Context, filter model.MenuCategoryFilter) ([]*model.MenuCategory, error) {
	args := m.Called(ctx, filter)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*model.MenuCategory), args.Error(1)
}

func (m *MockCatalogService) UpdateMenuCategory(ctx context.Context, category *model.MenuCategory) error {
	args := m.Called(ctx, category)
	return args.Error(0)
}

func (m *MockCatalogService) DeleteMenuCategory(ctx context.Context, id uuid.UUID) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockCatalogService) GetMenuCategoriesByRestaurant(ctx context.Context, restaurantID uuid.UUID) ([]*model.MenuCategory, error) {
	args := m.Called(ctx, restaurantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*model.MenuCategory), args.Error(1)
}

func (m *MockCatalogService) GetCuisineByID(ctx context.Context, id uuid.UUID) (*model.Cuisine, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.Cuisine), args.Error(1)
}

// Experiment operations
func (m *MockCatalogService) RecordExperimentExposure(ctx context.Context, exposure *model.RestaurantExperiment) error {
	args := m.Called(ctx, exposure)
	return args.Error(0)
}

func (m *MockCatalogService) GetExperimentExposure(ctx context.Context, experimentKey string, userID uuid.UUID) (*model.RestaurantExperiment, error) {
	args := m.Called(ctx, experimentKey, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.RestaurantExperiment), args.Error(1)
}

// Inventory reservation operations
func (m *MockCatalogService) ReserveStockItems(ctx context.Context, items []model.StockReservationItem, ttl time.Duration) error {
	args := m.Called(ctx, items, ttl)
	return args.Error(0)
}

func (m *MockCatalogService) ReleaseStockItems(ctx context.Context, items []model.StockReservationItem) error {
	args := m.Called(ctx, items)
	return args.Error(0)
}

func (m *MockCatalogService) ExpireReservations(ctx context.Context) (int, error) {
	args := m.Called(ctx)
	return args.Int(0), args.Error(1)
}

func (m *MockCatalogService) GetActiveReservations(ctx context.Context, menuItemID uuid.UUID) ([]*model.InventoryReservation, error) {
	args := m.Called(ctx, menuItemID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*model.InventoryReservation), args.Error(1)
}

func (m *MockCatalogService) SyncStockReservation(ctx context.Context, menuItemID uuid.UUID) error {
	args := m.Called(ctx, menuItemID)
	return args.Error(0)
}

// Tenant operations
func (m *MockCatalogService) ListTenants(ctx context.Context) ([]*model.Tenant, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*model.Tenant), args.Error(1)
}

func (m *MockCatalogService) CreateTenant(ctx context.Context, tenant *model.Tenant) error {
	args := m.Called(ctx, tenant)
	return args.Error(0)
}

func (m *MockCatalogService) UpdateTenant(ctx context.Context, tenant *model.Tenant) error {
	args := m.Called(ctx, tenant)
	return args.Error(0)
}

func (m *MockCatalogService) DeleteTenant(ctx context.Context, id uuid.UUID) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

// Autocomplete operations
func (m *MockCatalogService) RefreshAutocomplete(ctx context.Context) error {
	args := m.Called(ctx)
	return args.Error(0)
}

// Compile-time check that MockCatalogService implements CatalogServiceInterface
var _ service.CatalogServiceInterface = (*MockCatalogService)(nil)

// MockAuthService implements AuthServiceInterface
type MockAuthService struct {
	mock.Mock
}

func (m *MockAuthService) AuthMiddleware() fiber.Handler {
	args := m.Called()
	return args.Get(0).(fiber.Handler)
}

func (m *MockAuthService) RequireAnyRoleMiddleware(roles ...string) fiber.Handler {
	args := m.Called(roles)
	return args.Get(0).(fiber.Handler)
}
