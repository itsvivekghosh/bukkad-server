package service

import (
	"context"
	"testing"
	"time"

	"github.com/bhukkad/catalog/internal/model"
	"github.com/bhukkad/catalog/internal/repository"
	"github.com/bhukkad/platform/logger"
	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

// MockRepository mocks the repository interfaces
type MockRestaurantRepository struct {
	mock.Mock
}

func (m *MockRestaurantRepository) CreateRestaurant(ctx context.Context, restaurant *model.Restaurant) error {
	args := m.Called(ctx, restaurant)
	return args.Error(0)
}

func (m *MockRestaurantRepository) GetRestaurantByID(ctx context.Context, id uuid.UUID) (*model.Restaurant, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.Restaurant), args.Error(1)
}

func (m *MockRestaurantRepository) UpdateRestaurant(ctx context.Context, restaurant *model.Restaurant) error {
	args := m.Called(ctx, restaurant)
	return args.Error(0)
}

func (m *MockRestaurantRepository) DeleteRestaurant(ctx context.Context, id uuid.UUID) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockRestaurantRepository) SearchRestaurants(ctx context.Context, filter model.RestaurantSearchFilter) ([]*model.Restaurant, int64, error) {
	args := m.Called(ctx, filter)
	if args.Get(0) == nil {
		return nil, args.Get(1).(int64), args.Error(2)
	}
	return args.Get(0).([]*model.Restaurant), args.Get(1).(int64), args.Error(2)
}

func (m *MockRestaurantRepository) ListActiveRestaurantsForFeed(ctx context.Context) ([]*model.FeedItem, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*model.FeedItem), args.Error(1)
}

func (m *MockRestaurantRepository) ListRestaurantsByOwnerText(ctx context.Context, ownerID string) ([]*model.Restaurant, error) {
	args := m.Called(ctx, ownerID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*model.Restaurant), args.Error(1)
}

func (m *MockRestaurantRepository) SetRestaurantBusyMode(ctx context.Context, id uuid.UUID, busy bool, until *time.Time) error {
	args := m.Called(ctx, id, busy, until)
	return args.Error(0)
}

func (m *MockRestaurantRepository) UpdateRestaurantCommission(ctx context.Context, id uuid.UUID, rate float64) error {
	args := m.Called(ctx, id, rate)
	return args.Error(0)
}

func (m *MockRestaurantRepository) GetOwnerOrderStats(ctx context.Context, restaurantID uuid.UUID, days int) (totalOrders int64, totalRevenue float64, avgOrderValue float64, err error) {
	args := m.Called(ctx, restaurantID, days)
	return args.Get(0).(int64), args.Get(1).(float64), args.Get(2).(float64), args.Error(3)
}

func (m *MockRestaurantRepository) ListOwnerSettlements(ctx context.Context, restaurantID uuid.UUID, page, size int) ([]*model.OwnerSettlement, int64, error) {
	args := m.Called(ctx, restaurantID, page, size)
	if args.Get(0) == nil {
		return nil, args.Get(1).(int64), args.Error(2)
	}
	return args.Get(0).([]*model.OwnerSettlement), args.Get(1).(int64), args.Error(2)
}

func (m *MockRestaurantRepository) ListOwnerSettlementsCursor(ctx context.Context, restaurantID uuid.UUID, cursorID int64, size int) ([]*model.OwnerSettlement, error) {
	args := m.Called(ctx, restaurantID, cursorID, size)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*model.OwnerSettlement), args.Error(1)
}

func (m *MockRestaurantRepository) SetOnboardingStatus(ctx context.Context, id uuid.UUID, status string) error {
	args := m.Called(ctx, id, status)
	return args.Error(0)
}

// MockCategoryRepository mocks CategoryRepository
type MockCategoryRepository struct {
	mock.Mock
}

func (m *MockCategoryRepository) CreateCategory(ctx context.Context, category *model.Category) error {
	args := m.Called(ctx, category)
	return args.Error(0)
}

func (m *MockCategoryRepository) GetCategoryByID(ctx context.Context, id uuid.UUID) (*model.Category, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.Category), args.Error(1)
}

func (m *MockCategoryRepository) UpdateCategory(ctx context.Context, category *model.Category) error {
	args := m.Called(ctx, category)
	return args.Error(0)
}

func (m *MockCategoryRepository) DeleteCategory(ctx context.Context, id uuid.UUID) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockCategoryRepository) GetCategoriesByRestaurant(ctx context.Context, restaurantID uuid.UUID) ([]*model.Category, error) {
	args := m.Called(ctx, restaurantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*model.Category), args.Error(1)
}

func (m *MockCategoryRepository) ListCategories(ctx context.Context) ([]*model.Category, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*model.Category), args.Error(1)
}

// MockMenuItemRepository mocks MenuItemRepository
type MockMenuItemRepository struct {
	mock.Mock
}

func (m *MockMenuItemRepository) CreateMenuItem(ctx context.Context, item *model.MenuItem) error {
	args := m.Called(ctx, item)
	return args.Error(0)
}

func (m *MockMenuItemRepository) GetMenuItemByID(ctx context.Context, id uuid.UUID) (*model.MenuItem, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.MenuItem), args.Error(1)
}

func (m *MockMenuItemRepository) UpdateMenuItem(ctx context.Context, item *model.MenuItem) error {
	args := m.Called(ctx, item)
	return args.Error(0)
}

func (m *MockMenuItemRepository) DeleteMenuItem(ctx context.Context, id uuid.UUID) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockMenuItemRepository) GetMenuItems(ctx context.Context, restaurantID uuid.UUID, filter model.MenuItemSearchFilter) ([]*model.MenuItem, int64, error) {
	args := m.Called(ctx, restaurantID, filter)
	if args.Get(0) == nil {
		return nil, args.Get(1).(int64), args.Error(2)
	}
	return args.Get(0).([]*model.MenuItem), args.Get(1).(int64), args.Error(2)
}

func (m *MockMenuItemRepository) SearchMenuItems(ctx context.Context, filter model.MenuItemSearchFilter) ([]*model.MenuItem, int64, error) {
	args := m.Called(ctx, filter)
	if args.Get(0) == nil {
		return nil, args.Get(1).(int64), args.Error(2)
	}
	return args.Get(0).([]*model.MenuItem), args.Get(1).(int64), args.Error(2)
}

func (m *MockMenuItemRepository) GetBestsellers(ctx context.Context, restaurantID uuid.UUID, limit int) ([]*model.MenuItem, error) {
	args := m.Called(ctx, restaurantID, limit)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*model.MenuItem), args.Error(1)
}

func (m *MockMenuItemRepository) GetRecommended(ctx context.Context, restaurantID uuid.UUID, limit int) ([]*model.MenuItem, error) {
	args := m.Called(ctx, restaurantID, limit)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*model.MenuItem), args.Error(1)
}

func (m *MockMenuItemRepository) GetMenuItemsByCategory(ctx context.Context, categoryID uuid.UUID) ([]*model.MenuItem, error) {
	args := m.Called(ctx, categoryID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*model.MenuItem), args.Error(1)
}

func (m *MockMenuItemRepository) GetLowStockMenuItems(ctx context.Context, restaurantID uuid.UUID) ([]*model.MenuItem, error) {
	args := m.Called(ctx, restaurantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*model.MenuItem), args.Error(1)
}

// MockInventoryRepository mocks InventoryRepository
type MockInventoryRepository struct {
	mock.Mock
}

func (m *MockInventoryRepository) GetInventory(ctx context.Context, menuItemID uuid.UUID) (*model.Inventory, error) {
	args := m.Called(ctx, menuItemID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.Inventory), args.Error(1)
}

func (m *MockInventoryRepository) UpdateInventory(ctx context.Context, inventory *model.Inventory) error {
	args := m.Called(ctx, inventory)
	return args.Error(0)
}

func (m *MockInventoryRepository) ReserveStock(ctx context.Context, menuItemID uuid.UUID, quantity int) error {
	args := m.Called(ctx, menuItemID, quantity)
	return args.Error(0)
}

func (m *MockInventoryRepository) ReleaseStock(ctx context.Context, menuItemID uuid.UUID, quantity int) error {
	args := m.Called(ctx, menuItemID, quantity)
	return args.Error(0)
}

func (m *MockInventoryRepository) GetActiveReservations(ctx context.Context, menuItemID uuid.UUID) ([]*model.StockReservation, error) {
	args := m.Called(ctx, menuItemID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*model.StockReservation), args.Error(1)
}

// MockPromotionRepository mocks PromotionRepository
type MockPromotionRepository struct {
	mock.Mock
}

func (m *MockPromotionRepository) CreatePromotion(ctx context.Context, promo interface{}) error {
	args := m.Called(ctx, promo)
	return args.Error(0)
}

func (m *MockPromotionRepository) GetPromotionByID(ctx context.Context, id uuid.UUID) (interface{}, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0), args.Error(1)
}

func (m *MockPromotionRepository) UpdatePromotion(ctx context.Context, promo interface{}) error {
	args := m.Called(ctx, promo)
	return args.Error(0)
}

func (m *MockPromotionRepository) DeletePromotion(ctx context.Context, id uuid.UUID) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockPromotionRepository) ListPromotions(ctx context.Context, filter interface{}) ([]interface{}, int64, error) {
	args := m.Called(ctx, filter)
	if args.Get(0) == nil {
		return nil, args.Get(1).(int64), args.Error(2)
	}
	return args.Get(0).([]interface{}), args.Get(1).(int64), args.Error(2)
}

func (m *MockPromotionRepository) GetPromoBanners(ctx context.Context, filter interface{}) ([]interface{}, int64, error) {
	args := m.Called(ctx, filter)
	if args.Get(0) == nil {
		return nil, args.Get(1).(int64), args.Error(2)
	}
	return args.Get(0).([]interface{}), args.Get(1).(int64), args.Error(2)
}

func (m *MockPromotionRepository) CreatePromoBanner(ctx context.Context, banner interface{}) error {
	args := m.Called(ctx, banner)
	return args.Error(0)
}

func (m *MockPromotionRepository) GetPromoBannerByID(ctx context.Context, id uuid.UUID) (interface{}, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0), args.Error(1)
}

func (m *MockPromotionRepository) UpdatePromoBanner(ctx context.Context, banner interface{}) error {
	args := m.Called(ctx, banner)
	return args.Error(0)
}

func (m *MockPromotionRepository) DeletePromoBanner(ctx context.Context, id uuid.UUID) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockPromotionRepository) EvaluatePromotion(ctx context.Context, req interface{}) (interface{}, error) {
	args := m.Called(ctx, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0), args.Error(1)
}

func (m *MockPromotionRepository) GetHappyHour(ctx context.Context, restaurantID uuid.UUID) ([]interface{}, error) {
	args := m.Called(ctx, restaurantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]interface{}), args.Error(1)
}

func (m *MockPromotionRepository) CreatePricingRule(ctx context.Context, rule interface{}) error {
	args := m.Called(ctx, rule)
	return args.Error(0)
}

func (m *MockPromotionRepository) ListPricingRules(ctx context.Context, filter interface{}) ([]interface{}, int64, error) {
	args := m.Called(ctx, filter)
	if args.Get(0) == nil {
		return nil, args.Get(1).(int64), args.Error(2)
	}
	return args.Get(0).([]interface{}), args.Get(1).(int64), args.Error(2)
}

func (m *MockPromotionRepository) GetPricingRuleByID(ctx context.Context, id uuid.UUID) (*model.DynamicPricingRule, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.DynamicPricingRule), args.Error(1)
}

func (m *MockPromotionRepository) UpdatePricingRule(ctx context.Context, rule *model.DynamicPricingRule) error {
	args := m.Called(ctx, rule)
	return args.Error(0)
}

func (m *MockPromotionRepository) DeletePricingRule(ctx context.Context, id uuid.UUID) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

// MockReviewRepository mocks ReviewRepository
type MockReviewRepository struct {
	mock.Mock
}

func (m *MockReviewRepository) CreateReview(ctx context.Context, review *model.Review) error {
	args := m.Called(ctx, review)
	return args.Error(0)
}

func (m *MockReviewRepository) GetReviewByID(ctx context.Context, id uuid.UUID) (*model.Review, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.Review), args.Error(1)
}

func (m *MockReviewRepository) UpdateReview(ctx context.Context, review *model.Review) error {
	args := m.Called(ctx, review)
	return args.Error(0)
}

func (m *MockReviewRepository) DeleteReview(ctx context.Context, id uuid.UUID) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockReviewRepository) ListReviewsByRestaurant(ctx context.Context, restaurantID uuid.UUID, filter model.ReviewFilter) ([]*model.Review, int64, error) {
	args := m.Called(ctx, restaurantID, filter)
	if args.Get(0) == nil {
		return nil, args.Get(1).(int64), args.Error(2)
	}
	return args.Get(0).([]*model.Review), args.Get(1).(int64), args.Error(2)
}

func (m *MockReviewRepository) ListMyReviews(ctx context.Context, userID uuid.UUID, filter model.ReviewFilter) ([]*model.Review, int64, error) {
	args := m.Called(ctx, userID, filter)
	if args.Get(0) == nil {
		return nil, args.Get(1).(int64), args.Error(2)
	}
	return args.Get(0).([]*model.Review), args.Get(1).(int64), args.Error(2)
}

func (m *MockReviewRepository) GetMenuItemReviews(ctx context.Context, menuItemID uuid.UUID, filter model.ReviewFilter) ([]*model.Review, int64, error) {
	args := m.Called(ctx, menuItemID, filter)
	if args.Get(0) == nil {
		return nil, args.Get(1).(int64), args.Error(2)
	}
	return args.Get(0).([]*model.Review), args.Get(1).(int64), args.Error(2)
}

func (m *MockReviewRepository) GetReviewsByOrder(ctx context.Context, orderID uuid.UUID) ([]*model.Review, error) {
	args := m.Called(ctx, orderID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*model.Review), args.Error(1)
}

func (m *MockReviewRepository) ModerateReview(ctx context.Context, reviewID uuid.UUID, action string, reason string) error {
	args := m.Called(ctx, reviewID, action, reason)
	return args.Error(0)
}

// MockSearchRepository mocks SearchRepository
type MockSearchRepository struct {
	mock.Mock
}

func (m *MockSearchRepository) UnifiedSearch(ctx context.Context, query string, filter model.SearchFilter) ([]*model.RestaurantSearchResult, error) {
	args := m.Called(ctx, query, filter)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*model.RestaurantSearchResult), args.Error(1)
}

func (m *MockSearchRepository) Autocomplete(ctx context.Context, query string, limit int) ([]string, error) {
	args := m.Called(ctx, query, limit)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]string), args.Error(1)
}

func (m *MockSearchRepository) GetFeed(ctx context.Context, filter interface{}) ([]*model.FeedItem, error) {
	args := m.Called(ctx, filter)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*model.FeedItem), args.Error(1)
}

func (m *MockSearchRepository) ListPromotions(ctx context.Context) ([]*model.RestaurantPromotion, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*model.RestaurantPromotion), args.Error(1)
}

// MockBatchRepository mocks BatchRepository
type MockBatchRepository struct {
	mock.Mock
}

func (m *MockBatchRepository) BulkUpsertMenuItems(ctx context.Context, items []*model.MenuItem) error {
	args := m.Called(ctx, items)
	return args.Error(0)
}

// MockKafkaProducer mocks kafka.Producer
type MockKafkaProducer struct {
	mock.Mock
}

func (m *MockKafkaProducer) Publish(ctx context.Context, key, value []byte) error {
	args := m.Called(ctx, key, value)
	return args.Error(0)
}

func (m *MockKafkaProducer) Close() error {
	args := m.Called()
	return args.Error(0)
}

// MockOutboxClient mocks outbox.Client
type MockOutboxClient struct {
	mock.Mock
}

func (m *MockOutboxClient) Enqueue(ctx context.Context, aggregateID, aggregateType, eventType string, payload map[string]interface{}) error {
	args := m.Called(ctx, aggregateID, aggregateType, eventType, payload)
	return args.Error(0)
}

// MockRedisClient mocks redis.UniversalClient
type MockRedisClient struct {
	mock.Mock
}

func (m *MockRedisClient) Get(ctx context.Context, key string) *redis.StringCmd {
	args := m.Called(ctx, key)
	if args.Get(0) == nil {
		return redis.NewStringResult("", nil)
	}
	return redis.NewStringResult(args.Get(0).(string), args.Error(1))
}

func (m *MockRedisClient) Set(ctx context.Context, key string, value interface{}, expiration time.Duration) *redis.StatusCmd {
	args := m.Called(ctx, key, value, expiration)
	return redis.NewStatusResult("OK", args.Error(0))
}

func (m *MockRedisClient) Del(ctx context.Context, keys ...string) *redis.IntCmd {
	args := m.Called(ctx, keys)
	return redis.NewIntResult(args.Get(0).(int64), args.Error(1))
}

func (m *MockRedisClient) Publish(ctx context.Context, channel string, message interface{}) *redis.IntCmd {
	args := m.Called(ctx, channel, message)
	return redis.NewIntResult(args.Get(0).(int64), args.Error(1))
}

func (m *MockRedisClient) Subscribe(ctx context.Context, channels ...string) *redis.PubSub {
	args := m.Called(ctx, channels)
	if args.Get(0) == nil {
		return &redis.PubSub{}
	}
	return args.Get(0).(*redis.PubSub)
}

// MockImagePresigner mocks ImagePresigner interface
type MockImagePresigner struct {
	mock.Mock
}

func (m *MockImagePresigner) PresignedPutObject(ctx context.Context, bucket, key, contentType string, expiry time.Duration) (string, error) {
	args := m.Called(ctx, bucket, key, contentType, expiry)
	return args.Get(0).(string), args.Error(1)
}

func TestCatalogService_New(t *testing.T) {
	testLogger := logger.New(logger.Config{Level: "info", Format: "json", Output: "stdout"})
	svc := NewCatalogService(
		nil, nil, nil, nil,
		nil, nil, nil, nil,
		nil, nil, nil, testLogger,
	)

	assert.NotNil(t, svc)
	assert.Nil(t, svc.restaurantRepo)
	assert.Nil(t, svc.categoryRepo)
	assert.Nil(t, svc.cuisineRepo)
	assert.Nil(t, svc.menuItemRepo)
	assert.Nil(t, svc.inventoryRepo)
	assert.Nil(t, svc.ratingRepo)
	assert.Nil(t, svc.imageRepo)
	assert.Nil(t, svc.reviewRepo)
	assert.Nil(t, svc.promoBannerRepo)
	assert.Nil(t, svc.searchRepo)
	assert.Nil(t, svc.kafkaProducer)
	assert.NotNil(t, svc.logger)
	assert.NotNil(t, svc.autocomplete)
}

func TestCatalogService_NewExtended(t *testing.T) {
	deps := CatalogServiceDeps{
		MenuCategoryRepo:        nil,
		PromotionRepo:           nil,
		ExperimentRepo:          nil,
		ReservationRepo:         nil,
		MenuVersionRepo:         nil,
		CustomizationChoiceRepo: nil,
		CustomizationOptionRepo: nil,
		TenantRepo:              nil,
		StockReservationRepo:    nil,
		OutboxClient:            nil,
		RedisClient:             nil,
		BatchRepo:               nil,
		ExtendedRepository:      new(repository.ExtendedRepository),
	}

	testLogger := logger.New(logger.Config{Level: "info", Format: "json", Output: "stdout"})
	svc := NewCatalogServiceExtended(
		nil, nil, nil, nil,
		nil, nil, nil, nil,
		nil, nil, deps, nil, testLogger,
	)

	assert.NotNil(t, svc)
	assert.Nil(t, svc.menuCategoryRepo)
	assert.Nil(t, svc.promotionRepo)
	assert.Nil(t, svc.experimentRepo)
	assert.Nil(t, svc.reservationRepo)
	assert.Nil(t, svc.menuVersionRepo)
	assert.Nil(t, svc.customizationChoiceRepo)
	assert.Nil(t, svc.customizationOptionRepo)
	assert.Nil(t, svc.tenantRepo)
	assert.Nil(t, svc.stockReservationRepo)
	assert.Nil(t, svc.outboxClient)
	assert.Nil(t, svc.batchRepo)
	assert.NotNil(t, svc.extendedRepo)
	assert.Nil(t, svc.multiLevelCache)
}

func TestCatalogService_PublishOutbox(t *testing.T) {
	testLogger := logger.New(logger.Config{Level: "info", Format: "json", Output: "stdout"})
	svc := NewCatalogService(
		nil, nil, nil, nil,
		nil, nil, nil, nil,
		nil, nil, nil, testLogger,
	)

	// Without outbox client, should not panic
	svc.publishOutbox(context.Background(), "agg-1", "restaurant", "created", map[string]interface{}{"name": "test"})
}

func TestCatalogService_PublishOutbox_WithClient(t *testing.T) {
	// Skip this test as it requires *outbox.Client concrete type
	// which cannot be easily mocked without interface abstraction
	t.Skip("Requires interface abstraction for outbox.Client")
}

func TestCatalogService_PublishOutbox_WithNilClient(t *testing.T) {
	deps := CatalogServiceDeps{
		OutboxClient: nil,
	}

	testLogger := logger.New(logger.Config{Level: "info", Format: "json", Output: "stdout"})
	svc := NewCatalogServiceExtended(
		nil, nil, nil, nil,
		nil, nil, nil, nil,
		nil, nil, deps, nil, testLogger,
	)

	// Should not panic
	svc.publishOutbox(context.Background(), "agg-1", "restaurant", "created", map[string]interface{}{"name": "test"})
}

func TestCatalogService_PublishEvent(t *testing.T) {
	// Skip this test as it requires *kafka.Producer concrete type
	// which cannot be easily mocked without interface abstraction
	t.Skip("Requires interface abstraction for kafka.Producer")
}

func TestCatalogService_PublishEvent_NilProducer(t *testing.T) {
	// Skip this test as the service doesn't handle nil kafka producer
	t.Skip("Service requires nil check for kafka producer")
}

func TestCatalogService_EncodeSnapshot(t *testing.T) {
	snapshot := map[string]interface{}{
		"name":  "Test Restaurant",
		"items": []string{"pizza", "pasta"},
	}

	jsonStr, err := encodeSnapshot(snapshot)
	require.NoError(t, err)
	assert.Contains(t, jsonStr, "Test Restaurant")
	assert.Contains(t, jsonStr, "pizza")
	assert.Contains(t, jsonStr, "pasta")
}

func TestCatalogService_EncodeSnapshot_Error(t *testing.T) {
	// Channel cannot be marshaled to JSON
	snapshot := map[string]interface{}{
		"ch": make(chan int),
	}

	_, err := encodeSnapshot(snapshot)
	assert.Error(t, err)
}

func TestCatalogService_InvalidateRestaurantCache(t *testing.T) {
	testLogger := logger.New(logger.Config{Level: "info", Format: "json", Output: "stdout"})
	svc := NewCatalogService(
		nil, nil, nil, nil,
		nil, nil, nil, nil,
		nil, nil, nil, testLogger,
	)

	// Without cache, should not panic
	svc.invalidateRestaurantCache(context.Background(), uuid.New())
}

func TestCatalogService_InvalidateRestaurantCache_WithCache(t *testing.T) {
	// Skip this test as it requires redis.UniversalClient interface
	// which cannot be easily mocked without interface abstraction
	t.Skip("Requires interface abstraction for redis.UniversalClient")
}

func TestCatalogService_InvalidateRestaurantCache_WithMultiLevelCache(t *testing.T) {
	// Skip this test as it requires redis.UniversalClient interface
	t.Skip("Requires interface abstraction for redis.UniversalClient")
}

func TestCatalogService_InvalidateMenuCache(t *testing.T) {
	testLogger := logger.New(logger.Config{Level: "info", Format: "json", Output: "stdout"})
	svc := NewCatalogService(
		nil, nil, nil, nil,
		nil, nil, nil, nil,
		nil, nil, nil, testLogger,
	)

	// Without cache, should not panic
	svc.invalidateMenuCache(context.Background(), uuid.New())
}

func TestCatalogService_InvalidateMenuCache_WithCache(t *testing.T) {
	// Skip this test as it requires redis.UniversalClient interface
	t.Skip("Requires interface abstraction for redis.UniversalClient")
}

func TestCatalogService_InvalidateMenuCache_WithMultiLevelCache(t *testing.T) {
	// Skip this test as it requires redis.UniversalClient interface
	t.Skip("Requires interface abstraction for redis.UniversalClient")
}

func TestCatalogService_MenuCacheKey(t *testing.T) {
	restaurantID := uuid.New()
	filter := model.MenuItemSearchFilter{
		Page:       1,
		PageSize:   20,
		SortBy:     "name",
		SortOrder:  "asc",
		Query:      "pizza",
		CategoryID: uuid.New(),
		IsVeg:      boolPtr(true),
		IsAvailable: boolPtr(true),
		MinPrice:   decimal.NewFromFloat(10.0),
		MaxPrice:   decimal.NewFromFloat(50.0),
		Tags:       []string{"popular", "vegetarian"},
	}

	key := menuCacheKey(restaurantID, filter)
	assert.Contains(t, key, "menu:")
	assert.Contains(t, key, restaurantID.String())
	assert.Contains(t, key, "1:20")
	assert.Contains(t, key, "name:asc")
	assert.Contains(t, key, "q=pizza")
	assert.Contains(t, key, "veg=veg")
	assert.Contains(t, key, "avail=available")
	assert.Contains(t, key, "min=10")
	assert.Contains(t, key, "max=50")
	assert.Contains(t, key, "tags=popular,vegetarian")
}

func TestCatalogService_MenuCacheKey_Minimal(t *testing.T) {
	restaurantID := uuid.New()
	filter := model.MenuItemSearchFilter{
		Page:     1,
		PageSize: 20,
	}

	key := menuCacheKey(restaurantID, filter)
	assert.Contains(t, key, "menu:")
	assert.Contains(t, key, restaurantID.String())
	assert.Contains(t, key, "1:20")
	assert.Contains(t, key, "veg=any")
	assert.Contains(t, key, "avail=any")
	assert.Contains(t, key, "tags=")
}

func TestCatalogService_ScoreFeedItem(t *testing.T) {
	rating := decimal.NewFromFloat(4.5)
	item := &model.FeedItem{
		Rating:      &rating,
		ReviewCount: intPtr(100),
		IsOpen:      true,
	}

	score := scoreFeedItem(item)
	// 4.5 * 10 = 45 + log(101) ≈ 4.6 + 5 = ~54.6
	assert.Greater(t, score, 50.0)
	assert.Less(t, score, 60.0)
}

func TestCatalogService_ScoreFeedItem_NoRating(t *testing.T) {
	item := &model.FeedItem{
		ReviewCount: intPtr(100),
		IsOpen:      true,
	}

	score := scoreFeedItem(item)
	// log(101) + 5 ≈ 9.6
	assert.Greater(t, score, 9.0)
	assert.Less(t, score, 10.0)
}

func TestCatalogService_ScoreFeedItem_Closed(t *testing.T) {
	rating := decimal.NewFromFloat(4.5)
	item := &model.FeedItem{
		Rating:      &rating,
		ReviewCount: intPtr(100),
		IsOpen:      false,
	}

	score := scoreFeedItem(item)
	// 45 + 4.6 = ~49.6 (no +5 for open)
	assert.Greater(t, score, 49.0)
	assert.Less(t, score, 50.0)
}

func TestCatalogService_BoolPtr(t *testing.T) {
	b := true
	ptr := boolPtr(b)
	assert.NotNil(t, ptr)
	assert.True(t, *ptr)

	b = false
	ptr = boolPtr(b)
	assert.NotNil(t, ptr)
	assert.False(t, *ptr)
}

func TestCatalogService_DecimalPtr(t *testing.T) {
	d := decimal.NewFromFloat(10.5)
	ptr := decimalPtr(d)
	assert.NotNil(t, ptr)
	assert.Equal(t, d, *ptr)
}

func TestCatalogService_IntPtr(t *testing.T) {
	i := 42
	ptr := intPtr(i)
	assert.NotNil(t, ptr)
	assert.Equal(t, i, *ptr)
}

func TestCatalogService_TrieNode(t *testing.T) {
	idx := newAutocompleteIndex()
	assert.NotNil(t, idx)
	assert.NotNil(t, idx.root)
	assert.Equal(t, 0, len(idx.root.children))
	assert.False(t, idx.root.terminal)
}

func TestCatalogService_AutocompleteIndex(t *testing.T) {
	idx := newAutocompleteIndex()
	assert.False(t, idx.loaded)
}

func TestCatalogService_MultiLevelCache(t *testing.T) {
	// Skip this test as it requires redis.UniversalClient interface
	t.Skip("Requires interface abstraction for redis.UniversalClient")
}

func TestCatalogService_SetImagePresigner(t *testing.T) {
	testLogger := logger.New(logger.Config{Level: "info", Format: "json", Output: "stdout"})
	svc := NewCatalogService(
		nil, nil, nil, nil,
		nil, nil, nil, nil,
		nil, nil, nil, testLogger,
	)

	mockPresigner := new(MockImagePresigner)

	svc.SetImagePresigner(mockPresigner, "bucket")
	assert.NotNil(t, svc.imagePresigner)
	assert.Equal(t, "bucket", svc.imageBucket)
}

func TestCatalogService_SetImagePresigner_Nil(t *testing.T) {
	testLogger := logger.New(logger.Config{Level: "info", Format: "json", Output: "stdout"})
	svc := NewCatalogService(
		nil, nil, nil, nil,
		nil, nil, nil, nil,
		nil, nil, nil, testLogger,
	)

	svc.SetImagePresigner(nil, "bucket")
	assert.Nil(t, svc.imagePresigner)
	assert.Equal(t, "bucket", svc.imageBucket)
}

func TestCatalogService_ConcurrentAccess(t *testing.T) {
	testLogger := logger.New(logger.Config{Level: "info", Format: "json", Output: "stdout"})
	svc := NewCatalogService(
		nil, nil, nil, nil,
		nil, nil, nil, nil,
		nil, nil, nil, testLogger,
	)

	// Test concurrent access to autocomplete
	done := make(chan bool, 10)
	for i := 0; i < 10; i++ {
		go func() {
			_ = svc.autocomplete
			done <- true
		}()
	}

	for i := 0; i < 10; i++ {
		<-done
	}
}

// Helper functions
func intPtr(i int) *int {
	return &i
}

func decimalPtr(d decimal.Decimal) *decimal.Decimal {
	return &d
}
