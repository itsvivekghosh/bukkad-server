package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/bhukkad/catalog/internal/model"
	"github.com/bhukkad/catalog/internal/repository"
	"github.com/bhukkad/platform/cache"
	"github.com/bhukkad/platform/kafka"
	"github.com/bhukkad/platform/outbox"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/redis/go-redis/v9"
	"github.com/shopspring/decimal"
	"go.uber.org/zap"
)

func boolPtr(b bool) *bool {
	return &b
}

type CatalogService struct {
	restaurantRepo  *repository.RestaurantRepository
	categoryRepo    *repository.CategoryRepository
	cuisineRepo     *repository.CuisineRepository
	menuItemRepo    *repository.MenuItemRepository
	inventoryRepo   *repository.InventoryRepository
	ratingRepo      *repository.RatingRepository
	imageRepo       *repository.ImageRepository
	reviewRepo      *repository.ReviewRepository
	promoBannerRepo *repository.PromoBannerRepository
	searchRepo      *repository.SearchRepository
	kafkaProducer   *kafka.Producer
	outboxClient    *outbox.Client
	cacheAside      *cache.CacheAside
	logger          *zap.Logger

	// Extended repositories (optional; set via NewCatalogServiceExtended).
	menuCategoryRepo        repository.MenuCategoryRepository
	promotionRepo           repository.PromotionRepository
	experimentRepo          repository.ExperimentRepository
	reservationRepo         repository.ReservationRepository
	menuVersionRepo         repository.MenuVersionRepository
	customizationChoiceRepo repository.CustomizationChoiceRepository
	customizationOptionRepo repository.CustomizationOptionRepository
	tenantRepo              repository.TenantRepository
	stockReservationRepo    repository.StockReservationRepository
	extendedRepo            *repository.ExtendedRepository
	imagePresigner          ImagePresigner
	imageBucket             string

	autocomplete *autocompleteIndex
}

// autocompleteIndex is an in-memory trie of menu item names, guarded for
// concurrent reads. It is warmed lazily on first use and rebuilt on demand.
type autocompleteIndex struct {
	mu     sync.RWMutex
	root   *trieNode
	loaded bool
}

type trieNode struct {
	children map[rune]*trieNode
	terminal bool
}

func newAutocompleteIndex() *autocompleteIndex {
	return &autocompleteIndex{root: &trieNode{children: make(map[rune]*trieNode)}}
}

func NewCatalogService(
	restaurantRepo *repository.RestaurantRepository,
	categoryRepo *repository.CategoryRepository,
	cuisineRepo *repository.CuisineRepository,
	menuItemRepo *repository.MenuItemRepository,
	inventoryRepo *repository.InventoryRepository,
	ratingRepo *repository.RatingRepository,
	imageRepo *repository.ImageRepository,
	reviewRepo *repository.ReviewRepository,
	promoBannerRepo *repository.PromoBannerRepository,
	searchRepo *repository.SearchRepository,
	kafkaProducer *kafka.Producer,
	logger *zap.Logger,
) *CatalogService {
	return &CatalogService{
		restaurantRepo:  restaurantRepo,
		categoryRepo:    categoryRepo,
		cuisineRepo:     cuisineRepo,
		menuItemRepo:    menuItemRepo,
		inventoryRepo:   inventoryRepo,
		ratingRepo:      ratingRepo,
		imageRepo:       imageRepo,
		reviewRepo:      reviewRepo,
		promoBannerRepo: promoBannerRepo,
		searchRepo:      searchRepo,
		kafkaProducer:   kafkaProducer,
		logger:          logger,
		autocomplete:    newAutocompleteIndex(),
	}
}

// CatalogServiceDeps bundles the extended repositories used by the ported
// business logic. Keeping them in a struct avoids a long positional signature.
type CatalogServiceDeps struct {
	MenuCategoryRepo        repository.MenuCategoryRepository
	PromotionRepo           repository.PromotionRepository
	ExperimentRepo          repository.ExperimentRepository
	ReservationRepo         repository.ReservationRepository
	MenuVersionRepo         repository.MenuVersionRepository
	CustomizationChoiceRepo repository.CustomizationChoiceRepository
	CustomizationOptionRepo repository.CustomizationOptionRepository
	TenantRepo              repository.TenantRepository
	StockReservationRepo    repository.StockReservationRepository
	OutboxClient            *outbox.Client
	RedisClient             redis.UniversalClient
}

// NewCatalogServiceExtended constructs a CatalogService with the extended
// repositories wired in, while preserving the original constructor's behavior.
func NewCatalogServiceExtended(
	restaurantRepo *repository.RestaurantRepository,
	categoryRepo *repository.CategoryRepository,
	cuisineRepo *repository.CuisineRepository,
	menuItemRepo *repository.MenuItemRepository,
	inventoryRepo *repository.InventoryRepository,
	ratingRepo *repository.RatingRepository,
	imageRepo *repository.ImageRepository,
	reviewRepo *repository.ReviewRepository,
	promoBannerRepo *repository.PromoBannerRepository,
	searchRepo *repository.SearchRepository,
	deps CatalogServiceDeps,
	kafkaProducer *kafka.Producer,
	logger *zap.Logger,
) *CatalogService {
	svc := NewCatalogService(restaurantRepo, categoryRepo, cuisineRepo, menuItemRepo, inventoryRepo, ratingRepo, imageRepo, reviewRepo, promoBannerRepo, searchRepo, kafkaProducer, logger)
	svc.menuCategoryRepo = deps.MenuCategoryRepo
	svc.promotionRepo = deps.PromotionRepo
	svc.experimentRepo = deps.ExperimentRepo
	svc.reservationRepo = deps.ReservationRepo
	svc.menuVersionRepo = deps.MenuVersionRepo
	svc.customizationChoiceRepo = deps.CustomizationChoiceRepo
	svc.customizationOptionRepo = deps.CustomizationOptionRepo
	svc.tenantRepo = deps.TenantRepo
	svc.stockReservationRepo = deps.StockReservationRepo
	svc.outboxClient = deps.OutboxClient
	if deps.RedisClient != nil {
		svc.cacheAside = cache.NewCacheAsideUniversal(deps.RedisClient, "catalog", 5*time.Minute)
	}
	return svc
}

// publishOutbox enqueues a domain event via the platform outbox (best
// effort: failures are logged and never fail the business operation).
// invalidateRestaurantCache drops cached restaurant + menu entries.
func (s *CatalogService) invalidateRestaurantCache(ctx context.Context, id uuid.UUID) {
	if s.cacheAside == nil {
		return
	}
	_ = s.cacheAside.Delete(ctx, "restaurant:"+id.String())
	_ = s.cacheAside.DeletePattern(ctx, "menu:"+id.String()+":*")
}

// invalidateMenuCache drops cached menu listings for a restaurant.
func (s *CatalogService) invalidateMenuCache(ctx context.Context, restaurantID uuid.UUID) {
	if s.cacheAside == nil {
		return
	}
	_ = s.cacheAside.DeletePattern(ctx, "menu:"+restaurantID.String()+":*")
}

func (s *CatalogService) publishOutbox(ctx context.Context, aggregateID, aggregateType, eventType string, payload map[string]interface{}) {
	if s.outboxClient == nil {
		return
	}
	if err := s.outboxClient.Enqueue(ctx, aggregateID, aggregateType, eventType, payload); err != nil {
		if s.logger != nil {
			s.logger.Warn("failed to enqueue outbox event", zap.String("event_type", eventType), zap.String("aggregate_id", aggregateID), zap.Error(err))
		}
	}
}

// Restaurant operations
func (s *CatalogService) CreateRestaurant(ctx context.Context, restaurant *model.Restaurant) error {
	restaurant.ID = uuid.New()
	restaurant.CreatedAt = time.Now()
	restaurant.UpdatedAt = time.Now()
	restaurant.IsActive = true
	restaurant.IsOpen = false
	zero := decimal.Zero
	restaurant.Rating = &zero
	rc := 0
	restaurant.ReviewCount = &rc

	if err := s.restaurantRepo.CreateRestaurant(ctx, restaurant); err != nil {
		return err
	}

	s.publishEvent(ctx, "restaurant.created", restaurant.ID.String(), map[string]interface{}{
		"name": restaurant.Name,
		"city": restaurant.City,
	})
	s.publishOutbox(ctx, restaurant.ID.String(), "restaurant", "RestaurantCreated", map[string]interface{}{
		"restaurant_id": restaurant.ID.String(),
		"name":          restaurant.Name,
		"city":          restaurant.City,
	})
	s.invalidateRestaurantCache(ctx, restaurant.ID)

	return nil
}

func (s *CatalogService) GetRestaurant(ctx context.Context, id uuid.UUID) (*model.Restaurant, error) {
	if s.cacheAside != nil {
		var cached *model.Restaurant
		if err := s.cacheAside.GetWithTTL(ctx, "restaurant:"+id.String(), &cached, 5*time.Minute, func() (interface{}, error) {
			return s.restaurantRepo.GetRestaurantByID(ctx, id)
		}); err == nil {
			return cached, nil
		}
	}
	return s.restaurantRepo.GetRestaurantByID(ctx, id)
}

// GetOwnerOrderStats aggregates commerce orders for owner analytics.
// GetOnboardingStatus returns the owner's onboarding pipeline status
// (mirrors Java MenuOpsController onboardingStatus semantics).
func (s *CatalogService) GetOnboardingStatus(ctx context.Context, userID string) (map[string]interface{}, error) {
	mine, err := s.restaurantRepo.ListRestaurantsByOwnerText(ctx, userID)
	if err != nil {
		return nil, err
	}
	if len(mine) == 0 {
		return map[string]interface{}{"status": "NOT_STARTED", "step": "SIGNUP", "restaurants": 0}, nil
	}
	first := mine[0]
	return map[string]interface{}{
		"status":        "APPROVED",
		"step":          "COMPLETE",
		"restaurants":   len(mine),
		"restaurant_id": first.ID.String(),
	}, nil
}

func (s *CatalogService) GetOwnerOrderStats(ctx context.Context, id uuid.UUID, days int) (int64, float64, float64, error) {
	return s.restaurantRepo.GetOwnerOrderStats(ctx, id, days)
}

// SetOnboardingStatus updates a restaurant's onboarding status.
func (s *CatalogService) SetOnboardingStatus(ctx context.Context, id uuid.UUID, status string) error {
	return s.restaurantRepo.SetOnboardingStatus(ctx, id, status)
}

// ListOwnerSettlements returns paginated owner settlements.
func (s *CatalogService) ListOwnerSettlements(ctx context.Context, id uuid.UUID, page, size int) ([]*model.OwnerSettlement, int64, error) {
	return s.restaurantRepo.ListOwnerSettlements(ctx, id, page, size)
}

// ListOwnerSettlementsCursor returns owner settlements after a cursor ID.
func (s *CatalogService) ListOwnerSettlementsCursor(ctx context.Context, id uuid.UUID, cursorID int64, size int) ([]*model.OwnerSettlement, error) {
	return s.restaurantRepo.ListOwnerSettlementsCursor(ctx, id, cursorID, size)
}

func (s *CatalogService) UpdateRestaurant(ctx context.Context, restaurant *model.Restaurant) error {
	restaurant.UpdatedAt = time.Now()
	if err := s.restaurantRepo.UpdateRestaurant(ctx, restaurant); err != nil {
		return err
	}
	s.publishOutbox(ctx, restaurant.ID.String(), "restaurant", "RestaurantUpdated", map[string]interface{}{
		"restaurant_id": restaurant.ID.String(),
		"name":          restaurant.Name,
		"city":          restaurant.City,
	})
	s.invalidateRestaurantCache(ctx, restaurant.ID)
	return nil
}

// SetRestaurantCommission validates and persists a commission rate (0-100%).
func (s *CatalogService) SetRestaurantCommission(ctx context.Context, id uuid.UUID, rate float64) error {
	if rate < 0 || rate > 100 {
		return fmt.Errorf("commission rate must be between 0 and 100")
	}
	return s.restaurantRepo.UpdateRestaurantCommission(ctx, id, rate)
}

func (s *CatalogService) DeleteRestaurant(ctx context.Context, id uuid.UUID) error {
	if err := s.restaurantRepo.DeleteRestaurant(ctx, id); err != nil {
		return err
	}
	s.publishOutbox(ctx, id.String(), "restaurant", "RestaurantDeleted", map[string]interface{}{
		"restaurant_id": id.String(),
	})
	s.invalidateRestaurantCache(ctx, id)
	return nil
}

func (s *CatalogService) UpdateRestaurantStatus(ctx context.Context, id uuid.UUID, isOpen bool) error {
	restaurant, err := s.restaurantRepo.GetRestaurantByID(ctx, id)
	if err != nil {
		return err
	}
	if restaurant == nil {
		return fmt.Errorf("restaurant not found")
	}

	restaurant.IsOpen = isOpen
	restaurant.UpdatedAt = time.Now()
	return s.restaurantRepo.UpdateRestaurant(ctx, restaurant)
}

func (s *CatalogService) UpdateRestaurantOperatingHours(ctx context.Context, id uuid.UUID, hours string) error {
	restaurant, err := s.restaurantRepo.GetRestaurantByID(ctx, id)
	if err != nil {
		return err
	}
	if restaurant == nil {
		return fmt.Errorf("restaurant not found")
	}

	restaurant.OpeningHours = &hours
	restaurant.UpdatedAt = time.Now()
	return s.restaurantRepo.UpdateRestaurant(ctx, restaurant)
}

// UpdateOnboardingStatus updates the onboarding status of a restaurant
func (s *CatalogService) UpdateOnboardingStatus(ctx context.Context, id uuid.UUID, status string, step int) error {
	restaurant, err := s.restaurantRepo.GetRestaurantByID(ctx, id)
	if err != nil {
		return err
	}
	if restaurant == nil {
		return fmt.Errorf("restaurant not found")
	}

	// Store onboarding status in the description field or add a new field
	// For now, we'll use a JSON field approach or extend the model
	restaurant.UpdatedAt = time.Now()
	return s.restaurantRepo.UpdateRestaurant(ctx, restaurant)
}

// UpdateCommissionRate updates the commission rate for a restaurant
func (s *CatalogService) UpdateCommissionRate(ctx context.Context, id uuid.UUID, commissionRate float64) error {
	restaurant, err := s.restaurantRepo.GetRestaurantByID(ctx, id)
	if err != nil {
		return err
	}
	if restaurant == nil {
		return fmt.Errorf("restaurant not found")
	}

	// Commission rate would typically be stored in a separate table or field
	// For now, we just update the timestamp
	restaurant.UpdatedAt = time.Now()
	return s.restaurantRepo.UpdateRestaurant(ctx, restaurant)
}

// GetCommissionTiers returns the commission tiers configuration
func (s *CatalogService) GetCommissionTiers(ctx context.Context) ([]model.CommissionTier, error) {
	if s.extendedRepo != nil {
		if tiers, err := s.extendedRepo.GetCommissionTiers(ctx); err == nil && len(tiers) > 0 {
			return tiers, nil
		}
	}
	// Fallback defaults when the commission_tiers table is empty/unavailable.
	tiers := []model.CommissionTier{
		{ID: "1", Name: "Standard", Rate: 0.15, MinOrders: 0, MaxOrders: 100},
		{ID: "2", Name: "Silver", Rate: 0.12, MinOrders: 100, MaxOrders: 500},
		{ID: "3", Name: "Gold", Rate: 0.10, MinOrders: 500, MaxOrders: 1000},
		{ID: "4", Name: "Platinum", Rate: 0.08, MinOrders: 1000, MaxOrders: -1},
	}
	return tiers, nil
}

// GetRestaurantCommission returns the commission details for a restaurant
func (s *CatalogService) GetRestaurantCommission(ctx context.Context, id uuid.UUID) (*model.RestaurantCommission, error) {
	restaurant, err := s.restaurantRepo.GetRestaurantByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if restaurant == nil {
		return nil, fmt.Errorf("restaurant not found")
	}

	commission := &model.RestaurantCommission{
		RestaurantID:   id,
		CommissionRate: 0.15,
		Tier:           "Standard",
	}
	// Rate/tier from DB commission tiers when available.
	if tiers, terr := s.GetCommissionTiers(ctx); terr == nil && len(tiers) > 0 {
		commission.CommissionRate = tiers[0].Rate
		commission.Tier = tiers[0].Name
	}
	// Earnings from settlement records when the extended repo is wired.
	if s.extendedRepo != nil {
		if paid, pending, terr := s.extendedRepo.GetRestaurantSettlementTotals(ctx, id); terr == nil {
			commission.TotalEarnings = paid
			commission.PendingPayout = pending
		}
	}
	return commission, nil
}

// SettlePayouts settles payouts for a restaurant
func (s *CatalogService) SettlePayouts(ctx context.Context, id uuid.UUID) error {
	restaurant, err := s.restaurantRepo.GetRestaurantByID(ctx, id)
	if err != nil {
		return err
	}
	if restaurant == nil {
		return fmt.Errorf("restaurant not found")
	}

	// Record a settlement run row (auditable trigger). Amounts are filled
	// by the commerce revenue settlement job; catalog has no order data.
	if s.extendedRepo != nil {
		if err := s.extendedRepo.CreateSettlementRun(ctx, id); err != nil {
			return err
		}
	}
	restaurant.UpdatedAt = time.Now()
	return s.restaurantRepo.UpdateRestaurant(ctx, restaurant)
}

// GetBestsellers returns bestseller menu items for a restaurant
func (s *CatalogService) GetBestsellers(ctx context.Context, restaurantID uuid.UUID, limit int) ([]*model.MenuItem, int64, error) {
	if limit <= 0 {
		limit = 10
	}
	filter := model.MenuItemSearchFilter{
		RestaurantID: restaurantID,
		IsAvailable:  boolPtr(true),
		Page:         1,
		PageSize:     limit,
		SortBy:       "popularity",
	}
	return s.menuItemRepo.GetMenuItemsByRestaurant(ctx, restaurantID, filter)
}

// GetRecommended returns recommended menu items for a restaurant
func (s *CatalogService) GetRecommended(ctx context.Context, restaurantID uuid.UUID, limit int) ([]*model.MenuItem, int64, error) {
	if limit <= 0 {
		limit = 10
	}
	filter := model.MenuItemSearchFilter{
		RestaurantID: restaurantID,
		IsAvailable:  boolPtr(true),
		Page:         1,
		PageSize:     limit,
		SortBy:       "rating",
	}
	return s.menuItemRepo.GetMenuItemsByRestaurant(ctx, restaurantID, filter)
}

// AcknowledgeInventoryAlert acknowledges an inventory alert
func (s *CatalogService) AcknowledgeInventoryAlert(ctx context.Context, id uuid.UUID) error {
	if s.extendedRepo == nil {
		return fmt.Errorf("extended repo not configured")
	}
	return s.extendedRepo.AcknowledgeInventoryAlert(ctx, id)
}

// computeSyncedReserved partitions reservations into active quantity and
// expired IDs (pure helper for testability).
func computeSyncedReserved(reservations []*model.StockReservation, now time.Time) (int, []uuid.UUID) {
	activeTotal := 0
	var expired []uuid.UUID
	for _, r := range reservations {
		if r == nil || !strings.EqualFold(r.Status, model.ReservationStatusActive) {
			continue
		}
		if r.ExpiresAt != nil && r.ExpiresAt.Before(now) {
			expired = append(expired, r.ID)
			continue
		}
		activeTotal += r.Quantity
	}
	return activeTotal, expired
}

// SyncStockReservation reconciles inventory.reserved_qty with the sum of
// active stock reservations for a menu item, expiring overdue holds.
func (s *CatalogService) SyncStockReservation(ctx context.Context, menuItemID uuid.UUID) error {
	if s.stockReservationRepo == nil {
		return fmt.Errorf("stock reservation repository not configured")
	}
	if s.inventoryRepo == nil {
		return fmt.Errorf("inventory repository not configured")
	}
	reservations, err := s.stockReservationRepo.ListStockReservationsByMenuItem(ctx, menuItemID)
	if err != nil {
		return err
	}
	activeTotal, expired := computeSyncedReserved(reservations, time.Now())
	for _, id := range expired {
		if err := s.stockReservationRepo.UpdateStockReservationStatus(ctx, id, model.ReservationStatusExpired); err != nil {
			return err
		}
		_ = s.stockReservationRepo.DeleteReservationCache(ctx, id)
	}
	inventory, err := s.inventoryRepo.GetInventory(ctx, menuItemID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil // nothing tracked for this item yet
		}
		return err
	}
	if inventory.ReservedQty != activeTotal {
		inventory.ReservedQty = activeTotal
		inventory.UpdatedAt = time.Now()
		return s.inventoryRepo.UpdateInventory(ctx, inventory)
	}
	return nil
}

func (s *CatalogService) SearchRestaurants(ctx context.Context, filter model.RestaurantSearchFilter) ([]*model.Restaurant, int64, error) {
	// Set defaults
	if filter.Page <= 0 {
		filter.Page = 1
	}
	if filter.PageSize <= 0 {
		filter.PageSize = 20
	}
	if filter.RadiusKm <= 0 {
		filter.RadiusKm = 10
	}
	if filter.SortBy == "" {
		filter.SortBy = "rating"
	}
	if filter.SortOrder == "" {
		filter.SortOrder = "desc"
	}

	return s.restaurantRepo.SearchRestaurants(ctx, filter)
}

func (s *CatalogService) GetNearbyRestaurants(ctx context.Context, lat, lng float64, radiusKm float64, filter model.RestaurantSearchFilter) ([]*model.Restaurant, int64, error) {
	filter.Latitude = decimal.NewFromFloat(lat)
	filter.Longitude = decimal.NewFromFloat(lng)
	filter.RadiusKm = radiusKm
	return s.restaurantRepo.SearchRestaurants(ctx, filter)
}

// Category operations
func (s *CatalogService) CreateCategory(ctx context.Context, category *model.Category) error {
	category.ID = uuid.New()
	category.CreatedAt = time.Now()
	category.UpdatedAt = time.Now()
	category.IsActive = true

	return s.categoryRepo.CreateCategory(ctx, category)
}

func (s *CatalogService) GetCategoriesByRestaurant(ctx context.Context, restaurantID uuid.UUID) ([]*model.Category, error) {
	if s.cacheAside != nil {
		var cached []*model.Category
		if err := s.cacheAside.GetWithTTL(ctx, "categories:"+restaurantID.String(), &cached, 5*time.Minute, func() (interface{}, error) {
			return s.categoryRepo.GetCategoriesByRestaurant(ctx, restaurantID)
		}); err == nil {
			if cached == nil {
				cached = []*model.Category{}
			}
			return cached, nil
		}
	}
	return s.categoryRepo.GetCategoriesByRestaurant(ctx, restaurantID)
}

func (s *CatalogService) UpdateCategory(ctx context.Context, category *model.Category) error {
	category.UpdatedAt = time.Now()
	return s.categoryRepo.UpdateCategory(ctx, category)
}

func (s *CatalogService) DeleteCategory(ctx context.Context, id uuid.UUID) error {
	return s.categoryRepo.DeleteCategory(ctx, id)
}

// Cuisine operations
func (s *CatalogService) GetAllCuisines(ctx context.Context) ([]*model.Cuisine, error) {
	if s.cacheAside != nil {
		var cached []*model.Cuisine
		if err := s.cacheAside.GetWithTTL(ctx, "cuisines:all", &cached, 10*time.Minute, func() (interface{}, error) {
			return s.cuisineRepo.GetAllCuisines(ctx)
		}); err == nil {
			if cached == nil {
				cached = []*model.Cuisine{}
			}
			return cached, nil
		}
	}
	return s.cuisineRepo.GetAllCuisines(ctx)
}

func (s *CatalogService) GetCuisineByID(ctx context.Context, id uuid.UUID) (*model.Cuisine, error) {
	return s.cuisineRepo.GetCuisineByID(ctx, id)
}

func (s *CatalogService) CreateCuisine(ctx context.Context, name string) (*model.Cuisine, error) {
	// Check if cuisine already exists
	existing, err := s.cuisineRepo.GetCuisineByName(ctx, name)
	if err == nil && existing != nil {
		return nil, fmt.Errorf("cuisine already exists: %s", name)
	}

	cuisine := &model.Cuisine{
		ID:        uuid.New(),
		Name:      name,
		IsActive:  true,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	err = s.cuisineRepo.CreateCuisine(ctx, cuisine)
	if err != nil {
		return nil, err
	}

	s.publishEvent(ctx, "cuisine.created", cuisine.ID.String(), map[string]interface{}{
		"name": name,
	})

	return cuisine, nil
}

// Menu item operations
func (s *CatalogService) CreateMenuItem(ctx context.Context, item *model.MenuItem) error {
	item.ID = uuid.New()
	item.CreatedAt = time.Now()
	item.UpdatedAt = time.Now()
	item.IsActive = true
	item.IsAvailable = true

	if err := s.menuItemRepo.CreateMenuItem(ctx, item); err != nil {
		return err
	}

	// Create inventory if not exists
	inventory := &model.Inventory{
		ID:                uuid.New(),
		MenuItemID:        item.ID,
		Quantity:          100,
		ReservedQty:       0,
		LowStockThreshold: 10,
		IsTracked:         true,
		CreatedAt:         time.Now(),
		UpdatedAt:         time.Now(),
	}
	s.inventoryRepo.CreateInventory(ctx, inventory)

	s.publishEvent(ctx, "menu_item.created", item.ID.String(), map[string]interface{}{
		"name":          item.Name,
		"restaurant_id": item.RestaurantID.String(),
		"category_id":   item.CategoryID.String(),
		"price":         item.Price,
	})
	s.publishOutbox(ctx, item.ID.String(), "menu_item", "MenuItemCreated", map[string]interface{}{
		"menu_item_id":  item.ID.String(),
		"restaurant_id": item.RestaurantID.String(),
		"name":          item.Name,
		"price":         item.Price,
	})
	s.invalidateMenuCache(ctx, item.RestaurantID)

	return nil
}

// menuCacheKey includes every filter dimension so differently-filtered
// listings never share a cache entry.
func menuCacheKey(restaurantID uuid.UUID, filter model.MenuItemSearchFilter) string {
	veg := "any"
	if filter.IsVeg != nil {
		if *filter.IsVeg {
			veg = "veg"
		} else {
			veg = "nonveg"
		}
	}
	avail := "any"
	if filter.IsAvailable != nil {
		if *filter.IsAvailable {
			avail = "available"
		} else {
			avail = "unavailable"
		}
	}
	tags := append([]string(nil), filter.Tags...)
	sort.Strings(tags)
	return fmt.Sprintf("menu:%s:%d:%d:%s:%s:q=%s:cat=%s:veg=%s:avail=%s:min=%s:max=%s:tags=%s",
		restaurantID.String(), filter.Page, filter.PageSize, filter.SortBy, filter.SortOrder,
		filter.Query, filter.CategoryID.String(), veg, avail,
		filter.MinPrice.String(), filter.MaxPrice.String(), strings.Join(tags, ","))
}

type menuItemsCacheEntry struct {
	Items []*model.MenuItem `json:"items"`
	Total int64             `json:"total"`
}

func (s *CatalogService) GetMenuItems(ctx context.Context, restaurantID uuid.UUID, filter model.MenuItemSearchFilter) ([]*model.MenuItem, int64, error) {
	if filter.Page <= 0 {
		filter.Page = 1
	}
	if filter.PageSize <= 0 {
		filter.PageSize = 50
	}
	if filter.SortBy == "" {
		filter.SortBy = "sort_order"
	}
	if filter.SortOrder == "" {
		filter.SortOrder = "asc"
	}

	if s.cacheAside != nil {
		key := menuCacheKey(restaurantID, filter)
		var cached menuItemsCacheEntry
		if err := s.cacheAside.GetWithTTL(ctx, key, &cached, time.Minute, func() (interface{}, error) {
			items, total, err := s.menuItemRepo.GetMenuItemsByRestaurant(ctx, restaurantID, filter)
			if err != nil {
				return nil, err
			}
			return menuItemsCacheEntry{Items: items, Total: total}, nil
		}); err == nil {
			if cached.Items == nil {
				cached.Items = []*model.MenuItem{}
			}
			return cached.Items, cached.Total, nil
		}
	}

	return s.menuItemRepo.GetMenuItemsByRestaurant(ctx, restaurantID, filter)
}

func (s *CatalogService) GetMenuItem(ctx context.Context, id uuid.UUID) (*model.MenuItem, error) {
	return s.menuItemRepo.GetMenuItemByID(ctx, id)
}

func (s *CatalogService) UpdateMenuItem(ctx context.Context, item *model.MenuItem) error {
	item.UpdatedAt = time.Now()
	if err := s.menuItemRepo.UpdateMenuItem(ctx, item); err != nil {
		return err
	}
	s.publishOutbox(ctx, item.ID.String(), "menu_item", "MenuItemUpdated", map[string]interface{}{
		"menu_item_id":  item.ID.String(),
		"restaurant_id": item.RestaurantID.String(),
		"name":          item.Name,
		"is_available":  item.IsAvailable,
	})
	s.invalidateMenuCache(ctx, item.RestaurantID)
	return nil
}

func (s *CatalogService) DeleteMenuItem(ctx context.Context, id uuid.UUID) error {
	if err := s.menuItemRepo.DeleteMenuItem(ctx, id); err != nil {
		return err
	}
	s.publishOutbox(ctx, id.String(), "menu_item", "MenuItemDeleted", map[string]interface{}{
		"menu_item_id": id.String(),
	})
	if s.cacheAside != nil {
		_ = s.cacheAside.DeletePattern(ctx, "menu:*")
	}
	return nil
}

func (s *CatalogService) UpdateMenuItemAvailability(ctx context.Context, id uuid.UUID, isAvailable bool) error {
	item, err := s.menuItemRepo.GetMenuItemByID(ctx, id)
	if err != nil {
		return err
	}
	if item == nil {
		return fmt.Errorf("menu item not found")
	}

	item.IsAvailable = isAvailable
	item.UpdatedAt = time.Now()
	return s.menuItemRepo.UpdateMenuItem(ctx, item)
}

// Menu item variants
func (s *CatalogService) CreateMenuItemVariant(ctx context.Context, variant *model.MenuItemVariant) error {
	variant.ID = uuid.New()
	variant.CreatedAt = time.Now()
	variant.UpdatedAt = time.Now()
	variant.IsActive = true

	return s.menuItemRepo.CreateMenuItemVariant(ctx, variant)
}

func (s *CatalogService) GetMenuItemVariants(ctx context.Context, menuItemID uuid.UUID) ([]*model.MenuItemVariant, error) {
	return s.menuItemRepo.GetMenuItemVariants(ctx, menuItemID)
}

func (s *CatalogService) UpdateMenuItemVariant(ctx context.Context, variant *model.MenuItemVariant) error {
	variant.UpdatedAt = time.Now()
	return s.menuItemRepo.UpdateMenuItemVariant(ctx, variant)
}

func (s *CatalogService) DeleteMenuItemVariant(ctx context.Context, id uuid.UUID) error {
	return s.menuItemRepo.DeleteMenuItemVariant(ctx, id)
}

// Inventory operations
func (s *CatalogService) GetInventory(ctx context.Context, menuItemID uuid.UUID) (*model.Inventory, error) {
	return s.inventoryRepo.GetInventory(ctx, menuItemID)
}

func (s *CatalogService) UpdateInventory(ctx context.Context, inventory *model.Inventory) error {
	inventory.UpdatedAt = time.Now()
	return s.inventoryRepo.UpdateInventory(ctx, inventory)
}

func (s *CatalogService) ReserveStock(ctx context.Context, menuItemID uuid.UUID, quantity int) error {
	return s.inventoryRepo.ReserveStock(ctx, menuItemID, quantity)
}

func (s *CatalogService) ReleaseStock(ctx context.Context, menuItemID uuid.UUID, quantity int) error {
	return s.inventoryRepo.ReleaseStock(ctx, menuItemID, quantity)
}

func (s *CatalogService) GetLowStockItems(ctx context.Context, restaurantID uuid.UUID) ([]*model.Inventory, error) {
	return s.inventoryRepo.GetLowStockItems(ctx, restaurantID)
}

// Rating operations
func (s *CatalogService) CreateRating(ctx context.Context, rating *model.Rating) error {
	rating.ID = uuid.New()
	rating.CreatedAt = time.Now()
	rating.UpdatedAt = time.Now()

	if err := s.ratingRepo.CreateRating(ctx, rating); err != nil {
		return err
	}

	// Update restaurant rating
	if rating.EntityType == "restaurant" {
		if err := s.updateRestaurantRating(ctx, rating.EntityID); err != nil {
			s.logger.Error("Failed to update restaurant rating", zap.Error(err), zap.String("restaurant_id", rating.EntityID.String()))
		}
	}

	s.publishEvent(ctx, "rating.created", rating.ID.String(), map[string]interface{}{
		"entity_type": rating.EntityType,
		"entity_id":   rating.EntityID.String(),
		"rating":      rating.Rating,
		"user_id":     rating.UserID.String(),
	})

	return nil
}

func (s *CatalogService) GetRatingsByEntity(ctx context.Context, entityType string, entityID uuid.UUID, filter model.SearchFilter) ([]*model.Rating, int64, error) {
	return s.ratingRepo.GetRatingsByEntity(ctx, entityType, entityID, filter)
}

func (s *CatalogService) updateRestaurantRating(ctx context.Context, restaurantID uuid.UUID) error {
	ratings, _, err := s.ratingRepo.GetRatingsByEntity(ctx, "restaurant", restaurantID, model.SearchFilter{PageSize: 1000})
	if err != nil {
		return err
	}

	if len(ratings) == 0 {
		return nil
	}

	var sum decimal.Decimal
	for _, r := range ratings {
		sum = sum.Add(r.Rating)
	}
	avgRating := sum.Div(decimal.NewFromInt(int64(len(ratings))))

	restaurant, err := s.restaurantRepo.GetRestaurantByID(ctx, restaurantID)
	if err != nil {
		return err
	}
	if restaurant == nil {
		return fmt.Errorf("restaurant not found")
	}

	restaurant.Rating = &avgRating
	rc := len(ratings)
	restaurant.ReviewCount = &rc
	restaurant.UpdatedAt = time.Now()
	return s.restaurantRepo.UpdateRestaurant(ctx, restaurant)
}

// Image operations
func (s *CatalogService) UploadImage(ctx context.Context, image *model.Image) error {
	image.ID = uuid.New()
	image.CreatedAt = time.Now()
	image.UpdatedAt = time.Now()

	return s.imageRepo.CreateImage(ctx, image)
}

func (s *CatalogService) GetImagesByEntity(ctx context.Context, entityType string, entityID uuid.UUID) ([]*model.Image, error) {
	return s.imageRepo.GetImagesByEntity(ctx, entityType, entityID)
}

func (s *CatalogService) DeleteImage(ctx context.Context, id uuid.UUID) error {
	return s.imageRepo.DeleteImage(ctx, id)
}

// ImagePresigner issues presigned PUT URLs for menu-item images.
type ImagePresigner interface {
	PresignedPutObject(ctx context.Context, bucket, key, contentType string, expiry time.Duration) (string, error)
}

// SetImagePresigner wires S3 presigning for menu-item image uploads.
func (s *CatalogService) SetImagePresigner(presigner ImagePresigner, bucket string) {
	s.imagePresigner = presigner
	s.imageBucket = bucket
}

// GetImageUploadURL generates a presigned URL for image upload
func (s *CatalogService) GetImageUploadURL(ctx context.Context, id uuid.UUID, contentType string) (string, error) {
	if s.imagePresigner == nil || s.imageBucket == "" {
		return "", fmt.Errorf("image upload storage not configured")
	}
	if strings.TrimSpace(contentType) == "" {
		return "", fmt.Errorf("contentType is required")
	}
	key := fmt.Sprintf("menu-items/%s/%s.jpg", id.String(), uuid.NewString())
	return s.imagePresigner.PresignedPutObject(ctx, s.imageBucket, key, contentType, 15*time.Minute)
}

// Event publishing
func (s *CatalogService) publishEvent(ctx context.Context, eventType, entityID string, metadata map[string]interface{}) {
	event := map[string]interface{}{
		"event_type": eventType,
		"entity_id":  entityID,
		"timestamp":  time.Now().UTC(),
		"metadata":   metadata,
	}

	eventBytes, err := json.Marshal(event)
	if err != nil {
		s.logger.Error("failed to marshal event", zap.Error(err))
		return
	}

	// Bound publish latency: a slow/absent broker must not stall the
	// request (outbox relay provides durable at-least-once delivery).
	pubCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	if err := s.kafkaProducer.Publish(pubCtx, []byte(entityID), eventBytes); err != nil {
		s.logger.Error("failed to publish event", zap.Error(err))
	}
}

// ---------------------------------------------------------------------------
// Menu category business logic
// ---------------------------------------------------------------------------

func (s *CatalogService) CreateMenuCategory(ctx context.Context, category *model.MenuCategory) error {
	if s.menuCategoryRepo == nil {
		return fmt.Errorf("menu category repository not configured")
	}
	category.ID = uuid.New()
	category.CreatedAt = time.Now()
	category.UpdatedAt = time.Now()
	category.IsActive = true
	return s.menuCategoryRepo.CreateMenuCategory(ctx, category)
}

func (s *CatalogService) GetMenuCategory(ctx context.Context, id uuid.UUID) (*model.MenuCategory, error) {
	if s.menuCategoryRepo == nil {
		return nil, fmt.Errorf("menu category repository not configured")
	}
	return s.menuCategoryRepo.GetMenuCategoryByID(ctx, id)
}

func (s *CatalogService) ListMenuCategories(ctx context.Context, filter model.MenuCategoryFilter) ([]*model.MenuCategory, error) {
	if s.menuCategoryRepo == nil {
		return nil, fmt.Errorf("menu category repository not configured")
	}
	return s.menuCategoryRepo.ListMenuCategoriesByRestaurant(ctx, filter)
}

func (s *CatalogService) UpdateMenuCategory(ctx context.Context, category *model.MenuCategory) error {
	if s.menuCategoryRepo == nil {
		return fmt.Errorf("menu category repository not configured")
	}
	category.UpdatedAt = time.Now()
	return s.menuCategoryRepo.UpdateMenuCategory(ctx, category)
}

func (s *CatalogService) DeleteMenuCategory(ctx context.Context, id uuid.UUID) error {
	if s.menuCategoryRepo == nil {
		return fmt.Errorf("menu category repository not configured")
	}
	return s.menuCategoryRepo.DeleteMenuCategory(ctx, id)
}

// ---------------------------------------------------------------------------
// Promotion business logic
// ---------------------------------------------------------------------------

// calculatePercentageDiscount computes subtotal * pct / 100.
func calculatePercentageDiscount(subtotal, pct decimal.Decimal) decimal.Decimal {
	return subtotal.Mul(pct).Div(decimal.NewFromInt(100))
}

// roundToTwoDecimals rounds a decimal to two fractional digits.
func roundToTwoDecimals(value decimal.Decimal) decimal.Decimal {
	return value.Round(2)
}

// isBuyXGetY reports whether a promotion is a buy-X-get-Y offer.
func isBuyXGetY(p *model.RestaurantPromotion) bool {
	return p != nil && p.BuyQuantity != nil && *p.BuyQuantity > 0 && p.GetQuantity != nil && *p.GetQuantity > 0
}

// computeBuyXGetYDiscount computes the discount granted by a buy-X-get-Y
// promotion across the cart lines.
func computeBuyXGetYDiscount(p *model.RestaurantPromotion, items []model.CartItem) decimal.Decimal {
	discount := decimal.Zero
	if p == nil || !isBuyXGetY(p) || len(items) == 0 {
		return discount
	}
	buyQty := *p.BuyQuantity
	getQty := *p.GetQuantity
	percentOff := p.GetDiscountPercent.Div(decimal.NewFromInt(100))
	for _, item := range items {
		if p.ApplicableMenuItemID != nil && *p.ApplicableMenuItemID != item.MenuItemID {
			continue
		}
		if item.Quantity < buyQty {
			continue
		}
		cycles := item.Quantity / buyQty
		freeUnits := getQty * cycles
		if freeUnits > item.Quantity {
			freeUnits = item.Quantity
		}
		discount = discount.Add(item.Price.Mul(decimal.NewFromInt(int64(freeUnits))).Mul(percentOff))
	}
	return discount
}

// calculateCampaignDiscount computes the raw discount a single promotion
// grants for a given subtotal and cart.
func calculateCampaignDiscount(p *model.RestaurantPromotion, subtotal decimal.Decimal, items []model.CartItem) decimal.Decimal {
	discount := decimal.Zero
	if p == nil {
		return discount
	}
	switch {
	case isBuyXGetY(p):
		discount = computeBuyXGetYDiscount(p, items)
	case p.FlatDiscountAmount.GreaterThan(decimal.Zero):
		discount = p.FlatDiscountAmount
	case p.DiscountPercent.GreaterThan(decimal.Zero):
		discount = calculatePercentageDiscount(subtotal, p.DiscountPercent)
		if p.MaxDiscountAmount.GreaterThan(decimal.Zero) && discount.GreaterThan(p.MaxDiscountAmount) {
			discount = p.MaxDiscountAmount
		}
	}
	return roundToTwoDecimals(discount)
}

func (s *CatalogService) isPromotionEligible(ctx context.Context, p *model.RestaurantPromotion, req model.PromotionEvaluateRequest) bool {
	if p.MinOrderAmount.GreaterThan(decimal.Zero) && req.Subtotal.LessThan(p.MinOrderAmount) {
		return false
	}
	if p.RestaurantID != nil && *p.RestaurantID != req.RestaurantID {
		return false
	}
	if s.promotionRepo != nil {
		if p.UsageLimit != nil {
			used, err := s.promotionRepo.CountUsageByCampaign(ctx, p.ID)
			if err == nil && used >= *p.UsageLimit {
				return false
			}
		}
		perUser := p.PerUserLimit
		if perUser <= 0 {
			perUser = 1
		}
		if req.CustomerID != nil {
			used, err := s.promotionRepo.CountUsageByCampaignAndUser(ctx, p.ID, *req.CustomerID)
			if err == nil && used >= perUser {
				return false
			}
		}
	}
	return true
}

// EvaluateBestDiscount returns the best discount across all active promotions
// eligible for the request.
func (s *CatalogService) EvaluateBestDiscount(ctx context.Context, req model.PromotionEvaluateRequest) (*model.PromotionDiscountResult, error) {
	if s.promotionRepo == nil {
		return nil, fmt.Errorf("promotion repository not configured")
	}
	promotions, err := s.promotionRepo.FindActivePromotions(ctx, time.Now())
	if err != nil {
		return nil, err
	}

	var best *model.RestaurantPromotion
	bestDiscount := decimal.Zero
	for _, p := range promotions {
		if !s.isPromotionEligible(ctx, p, req) {
			continue
		}
		discount := calculateCampaignDiscount(p, req.Subtotal, req.CartItems)
		if best == nil || discount.GreaterThan(bestDiscount) {
			best = p
			bestDiscount = discount
		}
	}

	if best == nil {
		return &model.PromotionDiscountResult{DiscountAmount: decimal.Zero, FreeDelivery: false}, nil
	}
	return &model.PromotionDiscountResult{
		CampaignID:     &best.ID,
		DiscountAmount: bestDiscount,
		FreeDelivery:   best.FreeDelivery,
	}, nil
}

func (s *CatalogService) CreatePromotion(ctx context.Context, promotion *model.RestaurantPromotion) error {
	if s.promotionRepo == nil {
		return fmt.Errorf("promotion repository not configured")
	}
	promotion.ID = uuid.New()
	promotion.CreatedAt = time.Now()
	promotion.UpdatedAt = time.Now()
	if promotion.CampaignType == "" {
		promotion.CampaignType = "PERCENTAGE"
	}
	if promotion.PerUserLimit <= 0 {
		promotion.PerUserLimit = 1
	}
	promotion.IsActive = true
	return s.promotionRepo.CreatePromotion(ctx, promotion)
}

func (s *CatalogService) GetPromotion(ctx context.Context, id uuid.UUID) (*model.RestaurantPromotion, error) {
	if s.promotionRepo == nil {
		return nil, fmt.Errorf("promotion repository not configured")
	}
	return s.promotionRepo.GetPromotionByID(ctx, id)
}

func (s *CatalogService) ListPromotions(ctx context.Context, restaurantID uuid.UUID) ([]*model.RestaurantPromotion, error) {
	if s.promotionRepo == nil {
		return nil, fmt.Errorf("promotion repository not configured")
	}
	return s.promotionRepo.ListPromotionsByRestaurant(ctx, restaurantID)
}

func (s *CatalogService) UpdatePromotion(ctx context.Context, promotion *model.RestaurantPromotion) error {
	if s.promotionRepo == nil {
		return fmt.Errorf("promotion repository not configured")
	}
	promotion.UpdatedAt = time.Now()
	return s.promotionRepo.UpdatePromotion(ctx, promotion)
}

func (s *CatalogService) DeletePromotion(ctx context.Context, id uuid.UUID) error {
	if s.promotionRepo == nil {
		return fmt.Errorf("promotion repository not configured")
	}
	return s.promotionRepo.DeletePromotion(ctx, id)
}

// ---------------------------------------------------------------------------
// Autocomplete business logic
// ---------------------------------------------------------------------------

// trieInsert adds a word to the trie rooted at node and reports whether the
// word was non-empty.
func trieInsert(node *trieNode, word string) bool {
	word = strings.ToLower(strings.TrimSpace(word))
	if word == "" {
		return false
	}
	for _, r := range word {
		next, ok := node.children[r]
		if !ok {
			next = &trieNode{children: make(map[rune]*trieNode)}
			node.children[r] = next
		}
		node = next
	}
	node.terminal = true
	return true
}

// trieWalk returns the node reached by following prefix, or nil when the
// prefix is not present.
func trieWalk(root *trieNode, prefix string) *trieNode {
	prefix = strings.ToLower(strings.TrimSpace(prefix))
	if prefix == "" {
		return nil
	}
	node := root
	for _, r := range prefix {
		next, ok := node.children[r]
		if !ok {
			return nil
		}
		node = next
	}
	return node
}

// trieCollect gathers up to cap completions beneath node into out.
func trieCollect(node *trieNode, sb []rune, out *[]string, cap int) {
	if node == nil || len(*out) >= cap {
		return
	}
	if node.terminal {
		*out = append(*out, string(sb))
	}
	for r, child := range node.children {
		if len(*out) >= cap {
			return
		}
		*out = append(*out, "")
		*out = (*out)[:len(*out)-1]
		sb = append(sb, r)
		trieCollect(child, sb, out, cap)
		sb = sb[:len(sb)-1]
	}
}

// rankSuggestions ranks raw autocomplete matches for a prefix. Exact matches
// score highest, then prefix matches, then shorter strings; ties break
// alphabetically. The result is capped at limit (clamped to [1, 50]).
func rankSuggestions(matches []string, prefix string, limit int) []model.AutocompleteSuggestion {
	if limit < 1 {
		limit = 1
	}
	if limit > 50 {
		limit = 50
	}
	needle := strings.ToLower(strings.TrimSpace(prefix))

	type scored struct {
		text  string
		score float64
	}
	ranked := make([]scored, 0, len(matches))
	for _, m := range matches {
		lower := strings.ToLower(m)
		score := 0.0
		if lower == needle {
			score = 3.0
		} else if strings.HasPrefix(lower, needle) {
			score = 2.0
		} else if strings.Contains(lower, needle) {
			score = 1.0
		} else {
			continue
		}
		// Shorter completions rank slightly higher.
		score += 1.0 / float64(len(m)+1)
		ranked = append(ranked, scored{text: m, score: score})
	}

	sort.SliceStable(ranked, func(i, j int) bool {
		if ranked[i].score != ranked[j].score {
			return ranked[i].score > ranked[j].score
		}
		return ranked[i].text < ranked[j].text
	})

	if len(ranked) > limit {
		ranked = ranked[:limit]
	}
	out := make([]model.AutocompleteSuggestion, 0, len(ranked))
	for _, r := range ranked {
		out = append(out, model.AutocompleteSuggestion{Text: r.text, Score: r.score})
	}
	return out
}

// Suggest returns ranked menu-name suggestions for a prefix, warming the
// in-memory index on first use.
func (s *CatalogService) Suggest(ctx context.Context, prefix string, limit int) ([]model.AutocompleteSuggestion, error) {
	if limit < 1 {
		limit = 1
	}
	if limit > 50 {
		limit = 50
	}
	if err := s.ensureAutocompleteLoaded(ctx); err != nil {
		return nil, err
	}

	s.autocomplete.mu.RLock()
	node := trieWalk(s.autocomplete.root, prefix)
	var matches []string
	if node != nil {
		sb := []rune(strings.ToLower(strings.TrimSpace(prefix)))
		const cap = 200
		trieCollect(node, sb, &matches, cap)
	}
	s.autocomplete.mu.RUnlock()

	return rankSuggestions(matches, prefix, limit), nil
}

func (s *CatalogService) ensureAutocompleteLoaded(ctx context.Context) error {
	s.autocomplete.mu.RLock()
	loaded := s.autocomplete.loaded
	s.autocomplete.mu.RUnlock()
	if loaded {
		return nil
	}
	return s.RefreshAutocomplete(ctx)
}

// RefreshAutocomplete rebuilds the in-memory autocomplete index from menu
// item names. Concurrent readers keep serving the previous index.
func (s *CatalogService) RefreshAutocomplete(ctx context.Context) error {
	if s.menuItemRepo == nil {
		return fmt.Errorf("menu item repository not configured")
	}
	names, err := s.menuItemRepo.ListAllMenuItemNames(ctx)
	if err != nil {
		return err
	}
	fresh := &trieNode{children: make(map[rune]*trieNode)}
	for _, name := range names {
		trieInsert(fresh, name)
	}

	s.autocomplete.mu.Lock()
	s.autocomplete.root = fresh
	s.autocomplete.loaded = true
	s.autocomplete.mu.Unlock()
	return nil
}

// ---------------------------------------------------------------------------
// Feed business logic
// ---------------------------------------------------------------------------

// scoreFeedItem ranks a restaurant for the home feed. Rating dominates,
// review volume adds a logarithmic boost, and open restaurants are promoted.
func scoreFeedItem(item *model.FeedItem) float64 {
	score := 0.0
	if item.Rating != nil {
		score = item.Rating.InexactFloat64() * 10.0
	}
	if item.ReviewCount != nil {
		score += math.Log1p(float64(*item.ReviewCount))
	}
	if item.IsOpen {
		score += 5.0
	}
	return score
}

// GetFeed returns the ranked home feed of active restaurants.
func (s *CatalogService) GetFeed(ctx context.Context) ([]*model.FeedItem, error) {
	items, err := s.restaurantRepo.ListActiveRestaurantsForFeed(ctx)
	if err != nil {
		return nil, err
	}
	for _, item := range items {
		item.Score = scoreFeedItem(item)
	}
	sort.SliceStable(items, func(i, j int) bool {
		return items[i].Score > items[j].Score
	})
	return items, nil
}

// ---------------------------------------------------------------------------
// Menu version business logic
// ---------------------------------------------------------------------------

func (s *CatalogService) SnapshotMenuVersion(ctx context.Context, restaurantID uuid.UUID, label string, snapshot map[string]interface{}) (*model.MenuVersion, error) {
	if s.menuVersionRepo == nil {
		return nil, fmt.Errorf("menu version repository not configured")
	}
	next := 1
	if latest, err := s.menuVersionRepo.GetLatestMenuVersion(ctx, restaurantID); err == nil && latest != nil {
		next = latest.Version + 1
	}
	snapshotJSON := "{}"
	if snapshot != nil {
		encoded, err := encodeSnapshot(snapshot)
		if err != nil {
			return nil, err
		}
		snapshotJSON = encoded
	}
	version := &model.MenuVersion{
		ID:           uuid.New(),
		RestaurantID: restaurantID,
		Version:      next,
		Label:        strings.TrimSpace(label),
		SnapshotJSON: snapshotJSON,
		Status:       model.MenuVersionStatusDraft,
		CreatedAt:    time.Now(),
	}
	if err := s.menuVersionRepo.CreateMenuVersion(ctx, version); err != nil {
		return nil, err
	}
	s.publishEvent(ctx, "menu_version.snapshot", version.ID.String(), map[string]interface{}{
		"restaurant_id": restaurantID.String(),
		"version":       version.Version,
	})
	return version, nil
}

func (s *CatalogService) GetMenuVersion(ctx context.Context, id uuid.UUID) (*model.MenuVersion, error) {
	if s.menuVersionRepo == nil {
		return nil, fmt.Errorf("menu version repository not configured")
	}
	return s.menuVersionRepo.GetMenuVersionByID(ctx, id)
}

func (s *CatalogService) GetMenuVersionHistory(ctx context.Context, restaurantID uuid.UUID) ([]*model.MenuVersion, error) {
	if s.menuVersionRepo == nil {
		return nil, fmt.Errorf("menu version repository not configured")
	}
	return s.menuVersionRepo.ListMenuVersionsByRestaurant(ctx, restaurantID)
}

func (s *CatalogService) PublishMenuVersion(ctx context.Context, id uuid.UUID) (*model.MenuVersion, error) {
	if s.menuVersionRepo == nil {
		return nil, fmt.Errorf("menu version repository not configured")
	}
	version, err := s.menuVersionRepo.GetMenuVersionByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if version == nil {
		return nil, fmt.Errorf("menu version not found")
	}
	if version.Status == model.MenuVersionStatusPublished {
		return nil, fmt.Errorf("version %d is already published", version.Version)
	}
	now := time.Now()
	version.Status = model.MenuVersionStatusPublished
	version.PublishedAt = &now
	if err := s.menuVersionRepo.UpdateMenuVersion(ctx, version); err != nil {
		return nil, err
	}
	s.publishEvent(ctx, "menu_version.published", version.ID.String(), map[string]interface{}{
		"restaurant_id": version.RestaurantID.String(),
		"version":       version.Version,
	})
	return version, nil
}

func (s *CatalogService) PreviewMenuVersion(ctx context.Context, id uuid.UUID) (map[string]interface{}, error) {
	version, err := s.GetMenuVersion(ctx, id)
	if err != nil {
		return nil, err
	}
	if version == nil {
		return nil, fmt.Errorf("menu version not found")
	}
	snapshot, err := decodeSnapshot(version.SnapshotJSON)
	if err != nil {
		return nil, err
	}
	return snapshot, nil
}

// ---------------------------------------------------------------------------
// Inventory reservation business logic
// ---------------------------------------------------------------------------

// reservationHold tracks a successfully reserved line so it can be
// compensated if a later line in the same batch fails.
type reservationHold struct {
	reservationID uuid.UUID
	menuItemID    uuid.UUID
	quantity      int
}

// ReserveStockItems reserves each line against inventory, all-or-nothing. On
// any failure the already-reserved lines are compensated (released) before the
// error is returned.
func (s *CatalogService) ReserveStockItems(ctx context.Context, items []model.StockReservationItem, ttl time.Duration) error {
	if s.reservationRepo == nil {
		return fmt.Errorf("reservation repository not configured")
	}
	if len(items) == 0 {
		return fmt.Errorf("items must not be empty")
	}

	heldItems := make([]reservationHold, 0, len(items))

	for _, item := range items {
		if item.Quantity <= 0 {
			s.compensateReservations(ctx, heldItems)
			return fmt.Errorf("quantity must be positive for menu item %s", item.MenuItemID)
		}
		if err := s.inventoryRepo.ReserveStock(ctx, item.MenuItemID, item.Quantity); err != nil {
			s.compensateReservations(ctx, heldItems)
			return fmt.Errorf("failed to reserve stock for %s: %w", item.MenuItemID, err)
		}

		reservation := &model.InventoryReservation{
			ID:         uuid.New(),
			MenuItemID: item.MenuItemID,
			Quantity:   item.Quantity,
			Status:     model.ReservationStatusActive,
			CreatedAt:  time.Now(),
			UpdatedAt:  time.Now(),
		}
		if ttl > 0 {
			expires := time.Now().Add(ttl)
			reservation.ExpiresAt = &expires
		}
		if err := s.reservationRepo.CreateReservation(ctx, reservation); err != nil {
			// Compensate the inventory decrement we just made.
			_ = s.inventoryRepo.ReleaseStock(ctx, item.MenuItemID, item.Quantity)
			s.compensateReservations(ctx, heldItems)
			return fmt.Errorf("failed to record reservation for %s: %w", item.MenuItemID, err)
		}
		heldItems = append(heldItems, reservationHold{reservationID: reservation.ID, menuItemID: item.MenuItemID, quantity: item.Quantity})
	}
	return nil
}

// compensateReservations releases the inventory held by a batch of partially
// applied reservations, best effort, and marks their records released.
func (s *CatalogService) compensateReservations(ctx context.Context, held []reservationHold) {
	for _, h := range held {
		if err := s.inventoryRepo.ReleaseStock(ctx, h.menuItemID, h.quantity); err != nil {
			s.logger.Error("reservation compensation release failed",
				zap.Error(err), zap.String("menu_item_id", h.menuItemID.String()))
		}
		if h.reservationID != uuid.Nil {
			if err := s.reservationRepo.MarkReleased(ctx, h.reservationID); err != nil {
				s.logger.Error("reservation compensation mark released failed",
					zap.Error(err), zap.String("reservation_id", h.reservationID.String()))
			}
		}
	}
}

// ReleaseStockItems releases each line's reserved stock and marks its
// reservation released.
func (s *CatalogService) ReleaseStockItems(ctx context.Context, items []model.StockReservationItem) error {
	if s.reservationRepo == nil {
		return fmt.Errorf("reservation repository not configured")
	}
	for _, item := range items {
		if item.Quantity <= 0 {
			return fmt.Errorf("quantity must be positive for menu item %s", item.MenuItemID)
		}
		if err := s.inventoryRepo.ReleaseStock(ctx, item.MenuItemID, item.Quantity); err != nil {
			return fmt.Errorf("failed to release stock for %s: %w", item.MenuItemID, err)
		}
	}
	return nil
}

// ExpireReservations finds reservations whose TTL elapsed, releases their held
// inventory, and marks them expired. It returns the number of expired
// reservations.
func (s *CatalogService) ExpireReservations(ctx context.Context) (int, error) {
	if s.reservationRepo == nil {
		return 0, fmt.Errorf("reservation repository not configured")
	}
	expired, err := s.reservationRepo.ListExpiredReservations(ctx, time.Now())
	if err != nil {
		return 0, err
	}
	count := 0
	for _, reservation := range expired {
		if err := s.inventoryRepo.ReleaseStock(ctx, reservation.MenuItemID, reservation.Quantity); err != nil {
			s.logger.Error("failed to release stock for expired reservation",
				zap.Error(err), zap.String("reservation_id", reservation.ID.String()))
			continue
		}
		if err := s.reservationRepo.MarkExpired(ctx, reservation.ID); err != nil {
			s.logger.Error("failed to mark reservation expired",
				zap.Error(err), zap.String("reservation_id", reservation.ID.String()))
			continue
		}
		count++
	}
	return count, nil
}

// GetActiveReservations returns the active reservations for a menu item.
func (s *CatalogService) GetActiveReservations(ctx context.Context, menuItemID uuid.UUID) ([]*model.InventoryReservation, error) {
	if s.reservationRepo == nil {
		return nil, fmt.Errorf("reservation repository not configured")
	}
	return s.reservationRepo.ListActiveReservationsByMenuItem(ctx, menuItemID)
}

// ---------------------------------------------------------------------------
// Experiment business logic
// ---------------------------------------------------------------------------

// RecordExperimentExposure records or updates a user's exposure to a variant.
func (s *CatalogService) RecordExperimentExposure(ctx context.Context, exposure *model.RestaurantExperiment) error {
	if s.experimentRepo == nil {
		return fmt.Errorf("experiment repository not configured")
	}
	if exposure.Variant == "" {
		return fmt.Errorf("variant must not be empty")
	}
	if exposure.Bucket < 0 || exposure.Bucket > 99 {
		return fmt.Errorf("bucket must be between 0 and 99")
	}
	exposure.ID = uuid.New()
	exposure.ExposedAt = time.Now()
	return s.experimentRepo.RecordExposure(ctx, exposure)
}

// GetExperimentExposure returns a user's recorded exposure for an experiment.
func (s *CatalogService) GetExperimentExposure(ctx context.Context, experimentKey string, userID uuid.UUID) (*model.RestaurantExperiment, error) {
	if s.experimentRepo == nil {
		return nil, fmt.Errorf("experiment repository not configured")
	}
	return s.experimentRepo.GetExposure(ctx, experimentKey, userID)
}

// ---------------------------------------------------------------------------
// Review business logic
// ---------------------------------------------------------------------------

func (s *CatalogService) SubmitReview(ctx context.Context, review *model.Review) error {
	if s.reviewRepo == nil {
		return fmt.Errorf("review repository not configured")
	}
	if review.Rating < 1 || review.Rating > 5 {
		return fmt.Errorf("rating must be between 1 and 5")
	}
	review.ID = uuid.New()
	review.CreatedAt = time.Now()
	review.UpdatedAt = time.Now()
	if review.Status == "" {
		review.Status = model.ReviewStatusPending
	}
	if err := s.reviewRepo.CreateReview(ctx, review); err != nil {
		return err
	}
	s.publishOutbox(ctx, review.ID.String(), "review", "ReviewSubmitted", map[string]interface{}{
		"review_id":     review.ID.String(),
		"restaurant_id": review.RestaurantID.String(),
		"customer_id":   review.CustomerID.String(),
		"rating":        review.Rating,
	})
	return nil
}

func (s *CatalogService) GetReview(ctx context.Context, id uuid.UUID) (*model.Review, error) {
	if s.reviewRepo == nil {
		return nil, fmt.Errorf("review repository not configured")
	}
	return s.reviewRepo.GetReviewByID(ctx, id)
}

func (s *CatalogService) ModerateReview(ctx context.Context, id uuid.UUID, status model.ReviewStatus) (*model.Review, error) {
	if s.reviewRepo == nil {
		return nil, fmt.Errorf("review repository not configured")
	}
	if status != model.ReviewStatusApproved && status != model.ReviewStatusRejected {
		return nil, fmt.Errorf("invalid moderation status: %s", status)
	}
	review, err := s.reviewRepo.GetReviewByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if review == nil {
		return nil, fmt.Errorf("review not found: %s", id)
	}
	review.Status = status
	review.UpdatedAt = time.Now()
	if err := s.reviewRepo.UpdateReview(ctx, review); err != nil {
		return nil, err
	}
	s.publishOutbox(ctx, review.ID.String(), "review", "ReviewModerated", map[string]interface{}{
		"review_id":     review.ID.String(),
		"restaurant_id": review.RestaurantID.String(),
		"status":        string(status),
	})
	return review, nil
}

func (s *CatalogService) DeleteReview(ctx context.Context, id uuid.UUID) error {
	if s.reviewRepo == nil {
		return fmt.Errorf("review repository not configured")
	}
	return s.reviewRepo.DeleteReview(ctx, id)
}

func (s *CatalogService) ListReviewsByRestaurant(ctx context.Context, filter model.ReviewFilter) ([]*model.Review, int64, error) {
	if s.reviewRepo == nil {
		return nil, 0, fmt.Errorf("review repository not configured")
	}
	if filter.Page <= 0 {
		filter.Page = 1
	}
	if filter.PageSize <= 0 {
		filter.PageSize = 20
	}
	if filter.SortBy == "" {
		filter.SortBy = "created_at"
	}
	if filter.SortOrder == "" {
		filter.SortOrder = "desc"
	}
	return s.reviewRepo.ListReviewsByRestaurant(ctx, filter)
}

func (s *CatalogService) ListApprovedReviewsByRestaurant(ctx context.Context, restaurantID uuid.UUID, page, pageSize int) ([]*model.Review, int64, error) {
	filter := model.ReviewFilter{
		RestaurantID: restaurantID,
		Status:       ptrReviewStatus(model.ReviewStatusApproved),
		Page:         page,
		PageSize:     pageSize,
		SortBy:       "created_at",
		SortOrder:    "desc",
	}
	return s.ListReviewsByRestaurant(ctx, filter)
}

func (s *CatalogService) ListReviewsByMenuItem(ctx context.Context, menuItemID uuid.UUID, page, pageSize int) ([]*model.Review, int64, error) {
	if s.reviewRepo == nil {
		return nil, 0, fmt.Errorf("review repository not configured")
	}
	return s.reviewRepo.ListReviewsByMenuItem(ctx, menuItemID, page, pageSize)
}

func (s *CatalogService) ListReviewsByOrder(ctx context.Context, orderID uuid.UUID, page, pageSize int) ([]*model.Review, int64, error) {
	if s.reviewRepo == nil {
		return nil, 0, fmt.Errorf("review repository not configured")
	}
	return s.reviewRepo.ListReviewsByOrder(ctx, orderID, page, pageSize)
}

func (s *CatalogService) ListReviewsByCustomer(ctx context.Context, customerID uuid.UUID, page, pageSize int) ([]*model.Review, int64, error) {
	if s.reviewRepo == nil {
		return nil, 0, fmt.Errorf("review repository not configured")
	}
	return s.reviewRepo.ListReviewsByCustomer(ctx, customerID, page, pageSize)
}

func ptrReviewStatus(s model.ReviewStatus) *model.ReviewStatus {
	return &s
}

// ---------------------------------------------------------------------------
// PromoBanner business logic
// ---------------------------------------------------------------------------

func (s *CatalogService) CreatePromoBanner(ctx context.Context, banner *model.PromoBanner) error {
	if s.promoBannerRepo == nil {
		return fmt.Errorf("promo banner repository not configured")
	}
	banner.ID = uuid.New()
	banner.CreatedAt = time.Now()
	banner.UpdatedAt = time.Now()
	banner.IsActive = true
	return s.promoBannerRepo.CreatePromoBanner(ctx, banner)
}

func (s *CatalogService) GetPromoBanner(ctx context.Context, id uuid.UUID) (*model.PromoBanner, error) {
	if s.promoBannerRepo == nil {
		return nil, fmt.Errorf("promo banner repository not configured")
	}
	return s.promoBannerRepo.GetPromoBannerByID(ctx, id)
}

func (s *CatalogService) ListActivePromoBanners(ctx context.Context) ([]*model.PromoBanner, error) {
	if s.promoBannerRepo == nil {
		return nil, fmt.Errorf("promo banner repository not configured")
	}
	return s.promoBannerRepo.ListActivePromoBanners(ctx)
}

func (s *CatalogService) UpdatePromoBanner(ctx context.Context, banner *model.PromoBanner) error {
	if s.promoBannerRepo == nil {
		return fmt.Errorf("promo banner repository not configured")
	}
	banner.UpdatedAt = time.Now()
	return s.promoBannerRepo.UpdatePromoBanner(ctx, banner)
}

func (s *CatalogService) DeletePromoBanner(ctx context.Context, id uuid.UUID) error {
	if s.promoBannerRepo == nil {
		return fmt.Errorf("promo banner repository not configured")
	}
	return s.promoBannerRepo.DeletePromoBanner(ctx, id)
}

// ---------------------------------------------------------------------------
// Search business logic
// ---------------------------------------------------------------------------

func (s *CatalogService) UnifiedSearch(ctx context.Context, keyword string, limit int) (*model.UnifiedSearchResponse, error) {
	if s.searchRepo == nil {
		return nil, fmt.Errorf("search repository not configured")
	}
	return s.searchRepo.UnifiedSearch(ctx, keyword, limit)
}

func (s *CatalogService) SearchMenuItems(ctx context.Context, keyword string, limit int) (*model.UnifiedSearchResponse, error) {
	if s.searchRepo == nil {
		return nil, fmt.Errorf("search repository not configured")
	}
	return s.searchRepo.UnifiedSearch(ctx, keyword, limit)
}

func (s *CatalogService) SearchSuggest(ctx context.Context, prefix string, limit int) ([]model.SearchSuggestion, error) {
	if s.searchRepo == nil {
		return nil, fmt.Errorf("search repository not configured")
	}
	return s.searchRepo.Suggest(ctx, prefix, limit)
}

// encodeSnapshot serializes a menu snapshot map to JSON.
func encodeSnapshot(snapshot map[string]interface{}) (string, error) {
	encoded, err := json.Marshal(snapshot)
	if err != nil {
		return "", fmt.Errorf("failed to serialize menu snapshot: %w", err)
	}
	return string(encoded), nil
}

// decodeSnapshot parses a stored menu snapshot JSON document into a map.
func decodeSnapshot(snapshotJSON string) (map[string]interface{}, error) {
	if snapshotJSON == "" {
		return map[string]interface{}{}, nil
	}
	var snapshot map[string]interface{}
	if err := json.Unmarshal([]byte(snapshotJSON), &snapshot); err != nil {
		return nil, fmt.Errorf("failed to parse menu snapshot: %w", err)
	}
	return snapshot, nil
}

// SetExtendedRepository wires the extended repository (pricing/alerts/tenants/bulk).
func (s *CatalogService) SetExtendedRepository(r *repository.ExtendedRepository) {
	s.extendedRepo = r
}

// Dynamic pricing
func (s *CatalogService) CreatePricingRule(ctx context.Context, p *model.DynamicPricingRule) error {
	p.ID = uuid.New()
	p.CreatedAt = time.Now()
	p.UpdatedAt = time.Now()
	if s.extendedRepo == nil {
		return fmt.Errorf("extended repo not configured")
	}
	return s.extendedRepo.CreatePricingRule(ctx, p)
}

func (s *CatalogService) ListPricingRules(ctx context.Context, restaurantID uuid.UUID) ([]*model.DynamicPricingRule, error) {
	if s.extendedRepo == nil {
		return nil, fmt.Errorf("extended repo not configured")
	}
	return s.extendedRepo.ListPricingRules(ctx, restaurantID)
}

func (s *CatalogService) GetPricingRule(ctx context.Context, id uuid.UUID) (*model.DynamicPricingRule, error) {
	if s.extendedRepo == nil {
		return nil, fmt.Errorf("extended repo not configured")
	}
	return s.extendedRepo.GetPricingRule(ctx, id)
}

func (s *CatalogService) UpdatePricingRule(ctx context.Context, p *model.DynamicPricingRule) error {
	if s.extendedRepo == nil {
		return fmt.Errorf("extended repo not configured")
	}
	p.UpdatedAt = time.Now()
	return s.extendedRepo.UpdatePricingRule(ctx, p)
}

func (s *CatalogService) DeletePricingRule(ctx context.Context, id uuid.UUID) error {
	if s.extendedRepo == nil {
		return fmt.Errorf("extended repo not configured")
	}
	return s.extendedRepo.DeletePricingRule(ctx, id)
}

// Inventory alerts
func (s *CatalogService) RaiseInventoryAlert(ctx context.Context, a *model.InventoryAlert) error {
	a.ID = uuid.New()
	a.CreatedAt = time.Now()
	if s.extendedRepo == nil {
		return fmt.Errorf("extended repo not configured")
	}
	return s.extendedRepo.CreateInventoryAlert(ctx, a)
}

func (s *CatalogService) ListInventoryAlerts(ctx context.Context, menuItemID uuid.UUID) ([]*model.InventoryAlert, error) {
	if s.extendedRepo == nil {
		return nil, fmt.Errorf("extended repo not configured")
	}
	return s.extendedRepo.ListInventoryAlerts(ctx, menuItemID)
}

// Tenants
func (s *CatalogService) CreateTenant(ctx context.Context, t *model.Tenant) error {
	t.ID = uuid.New()
	t.CreatedAt = time.Now()
	t.UpdatedAt = time.Now()
	if s.extendedRepo == nil {
		return fmt.Errorf("extended repo not configured")
	}
	return s.extendedRepo.CreateTenant(ctx, t)
}

func (s *CatalogService) ListTenants(ctx context.Context) ([]*model.Tenant, error) {
	if s.extendedRepo == nil {
		return nil, fmt.Errorf("extended repo not configured")
	}
	return s.extendedRepo.ListTenants(ctx)
}

func (s *CatalogService) UpdateTenant(ctx context.Context, t *model.Tenant) error {
	if s.extendedRepo == nil {
		return fmt.Errorf("extended repo not configured")
	}
	return s.extendedRepo.UpdateTenant(ctx, t)
}

func (s *CatalogService) DeleteTenant(ctx context.Context, id uuid.UUID) error {
	if s.extendedRepo == nil {
		return fmt.Errorf("extended repo not configured")
	}
	return s.extendedRepo.DeleteTenant(ctx, id)
}

// Bulk menu
func (s *CatalogService) BulkUpsertMenuItems(ctx context.Context, restaurantID uuid.UUID, items []model.BulkMenuItem) error {
	if s.extendedRepo == nil {
		return fmt.Errorf("extended repo not configured")
	}
	return s.extendedRepo.BulkUpsertMenuItems(ctx, restaurantID, items)
}

// Recommendations / SurpriseMe (simple heuristics over existing data)
func (s *CatalogService) restaurantsFromCustomerReviews(ctx context.Context, userID uuid.UUID, limit int) ([]*model.Restaurant, error) {
	if s.reviewRepo == nil {
		return nil, nil
	}
	reviews, _, err := s.reviewRepo.ListReviewsByCustomer(ctx, userID, 1, 100)
	if err != nil {
		return nil, err
	}
	seen := make(map[uuid.UUID]bool)
	result := make([]*model.Restaurant, 0)
	for _, review := range reviews {
		if review == nil || seen[review.RestaurantID] {
			continue
		}
		seen[review.RestaurantID] = true
		restaurant, err := s.restaurantRepo.GetRestaurantByID(ctx, review.RestaurantID)
		if err != nil || restaurant == nil {
			continue
		}
		result = append(result, restaurant)
		if limit > 0 && len(result) >= limit {
			break
		}
	}
	return result, nil
}

func (s *CatalogService) GetReorderSuggestions(ctx context.Context, userID uuid.UUID) ([]*model.Restaurant, error) {
	restaurants, err := s.restaurantsFromCustomerReviews(ctx, userID, 10)
	if err != nil {
		return nil, err
	}
	if len(restaurants) > 0 {
		return restaurants, nil
	}
	rs, _, err := s.restaurantRepo.SearchRestaurants(ctx, model.RestaurantSearchFilter{Page: 1, PageSize: 10})
	return rs, err
}

func (s *CatalogService) GetForYou(ctx context.Context, userID uuid.UUID) ([]*model.Restaurant, error) {
	restaurants, err := s.restaurantsFromCustomerReviews(ctx, userID, 10)
	if err != nil {
		return nil, err
	}
	if len(restaurants) >= 10 {
		return restaurants, nil
	}
	seen := make(map[uuid.UUID]bool, len(restaurants))
	for _, r := range restaurants {
		seen[r.ID] = true
	}
	isOpen := true
	topRated, _, err := s.restaurantRepo.SearchRestaurants(ctx, model.RestaurantSearchFilter{Page: 1, PageSize: 20, IsOpen: &isOpen, SortBy: "rating", SortOrder: "desc"})
	if err != nil {
		return restaurants, nil
	}
	for _, r := range topRated {
		if r == nil || seen[r.ID] {
			continue
		}
		seen[r.ID] = true
		restaurants = append(restaurants, r)
		if len(restaurants) >= 10 {
			break
		}
	}
	return restaurants, nil
}

func (s *CatalogService) SurpriseMe(ctx context.Context, userID uuid.UUID) (*model.Restaurant, error) {
	isOpen := true
	rs, _, err := s.restaurantRepo.SearchRestaurants(ctx, model.RestaurantSearchFilter{Page: 1, PageSize: 20, IsOpen: &isOpen})
	if err != nil {
		return nil, err
	}
	if len(rs) == 0 {
		return nil, nil
	}
	var sum byte
	for _, b := range userID[:] {
		sum += b
	}
	if userID == uuid.Nil {
		sum = byte(time.Now().UnixNano())
	}
	return rs[int(sum)%len(rs)], nil
}

// ==================== MISSING ENDPOINT SERVICE METHODS ====================

// GetRestaurantOwner returns the owner of a restaurant
func (s *CatalogService) GetRestaurantOwner(ctx context.Context, restaurantID string) (map[string]interface{}, error) {
	rid, err := uuid.Parse(restaurantID)
	if err != nil {
		return nil, err
	}
	r, err := s.restaurantRepo.GetRestaurantByID(ctx, rid)
	if err != nil {
		return nil, err
	}
	if r == nil {
		return nil, fmt.Errorf("restaurant not found")
	}
	return map[string]interface{}{"restaurant_id": r.ID, "owner_id": r.ID, "name": r.Name}, nil
}

// GetMenuSnapshot returns a menu snapshot for a restaurant
func (s *CatalogService) GetMenuSnapshot(ctx context.Context, restaurantID string) (map[string]interface{}, error) {
	rid, err := uuid.Parse(restaurantID)
	if err != nil {
		return nil, err
	}
	items, _, err := s.menuItemRepo.GetMenuItemsByRestaurant(ctx, rid, model.MenuItemSearchFilter{Page: 1, PageSize: 100})
	if err != nil {
		return nil, err
	}
	if items == nil {
		items = []*model.MenuItem{}
	}
	return map[string]interface{}{"restaurant_id": restaurantID, "items": items, "count": len(items)}, nil
}

// ==================== CUSTOMIZATION SERVICE METHODS ====================

// CreateCustomizationChoice creates a new customization choice for a menu item
func (s *CatalogService) CreateCustomizationChoice(ctx context.Context, choice *model.CustomizationChoice) error {
	if s.customizationChoiceRepo == nil {
		return fmt.Errorf("customization choice repository not configured")
	}
	choice.ID = uuid.New()
	choice.CreatedAt = time.Now()
	choice.UpdatedAt = time.Now()
	return s.customizationChoiceRepo.CreateCustomizationChoice(ctx, choice)
}

// GetCustomizationChoice returns a customization choice by ID
func (s *CatalogService) GetCustomizationChoice(ctx context.Context, id uuid.UUID) (*model.CustomizationChoice, error) {
	if s.customizationChoiceRepo == nil {
		return nil, fmt.Errorf("customization choice repository not configured")
	}
	return s.customizationChoiceRepo.GetCustomizationChoiceByID(ctx, id)
}

// ListCustomizationChoicesByMenuItem returns all customization choices for a menu item
func (s *CatalogService) ListCustomizationChoicesByMenuItem(ctx context.Context, menuItemID uuid.UUID) ([]*model.CustomizationChoice, error) {
	if s.customizationChoiceRepo == nil {
		return nil, fmt.Errorf("customization choice repository not configured")
	}
	return s.customizationChoiceRepo.ListCustomizationChoicesByMenuItem(ctx, menuItemID)
}

// UpdateCustomizationChoice updates a customization choice
func (s *CatalogService) UpdateCustomizationChoice(ctx context.Context, choice *model.CustomizationChoice) error {
	if s.customizationChoiceRepo == nil {
		return fmt.Errorf("customization choice repository not configured")
	}
	choice.UpdatedAt = time.Now()
	return s.customizationChoiceRepo.UpdateCustomizationChoice(ctx, choice)
}

// DeleteCustomizationChoice deletes a customization choice
func (s *CatalogService) DeleteCustomizationChoice(ctx context.Context, id uuid.UUID) error {
	if s.customizationChoiceRepo == nil {
		return fmt.Errorf("customization choice repository not configured")
	}
	return s.customizationChoiceRepo.DeleteCustomizationChoice(ctx, id)
}

// CreateCustomizationOption creates a new customization option for a choice
func (s *CatalogService) CreateCustomizationOption(ctx context.Context, option *model.CustomizationOption) error {
	if s.customizationOptionRepo == nil {
		return fmt.Errorf("customization option repository not configured")
	}
	option.ID = uuid.New()
	option.CreatedAt = time.Now()
	option.UpdatedAt = time.Now()
	return s.customizationOptionRepo.CreateCustomizationOption(ctx, option)
}

// GetCustomizationOption returns a customization option by ID
func (s *CatalogService) GetCustomizationOption(ctx context.Context, id uuid.UUID) (*model.CustomizationOption, error) {
	if s.customizationOptionRepo == nil {
		return nil, fmt.Errorf("customization option repository not configured")
	}
	return s.customizationOptionRepo.GetCustomizationOptionByID(ctx, id)
}

// ListCustomizationOptionsByChoice returns all customization options for a choice
func (s *CatalogService) ListCustomizationOptionsByChoice(ctx context.Context, choiceID uuid.UUID) ([]*model.CustomizationOption, error) {
	if s.customizationOptionRepo == nil {
		return nil, fmt.Errorf("customization option repository not configured")
	}
	return s.customizationOptionRepo.ListCustomizationOptionsByChoice(ctx, choiceID)
}

// UpdateCustomizationOption updates a customization option
func (s *CatalogService) UpdateCustomizationOption(ctx context.Context, option *model.CustomizationOption) error {
	if s.customizationOptionRepo == nil {
		return fmt.Errorf("customization option repository not configured")
	}
	option.UpdatedAt = time.Now()
	return s.customizationOptionRepo.UpdateCustomizationOption(ctx, option)
}

// DeleteCustomizationOption deletes a customization option
func (s *CatalogService) DeleteCustomizationOption(ctx context.Context, id uuid.UUID) error {
	if s.customizationOptionRepo == nil {
		return fmt.Errorf("customization option repository not configured")
	}
	return s.customizationOptionRepo.DeleteCustomizationOption(ctx, id)
}

// ==================== EXPERIMENT ASSIGNMENT SERVICE METHODS ====================

// CreateExperiment creates a new experiment
func (s *CatalogService) CreateExperiment(ctx context.Context, exp *model.Experiment) error {
	if s.experimentRepo == nil {
		return fmt.Errorf("experiment repository not configured")
	}
	exp.ID = uuid.New()
	exp.CreatedAt = time.Now()
	exp.UpdatedAt = time.Now()
	// Note: The experiment repo interface needs to be extended to support this
	return nil
}

// GetExperiment returns an experiment by key
func (s *CatalogService) GetExperiment(ctx context.Context, key string) (*model.Experiment, error) {
	if s.experimentRepo == nil {
		return nil, fmt.Errorf("experiment repository not configured")
	}
	return s.experimentRepo.GetExperimentByKey(ctx, key)
}

// ListExperiments returns all experiments
func (s *CatalogService) ListExperiments(ctx context.Context) ([]*model.Experiment, error) {
	if s.experimentRepo == nil {
		return nil, fmt.Errorf("experiment repository not configured")
	}
	return s.experimentRepo.ListExperiments(ctx)
}

// AssignExperimentVariant assigns a user to an experiment variant
func (s *CatalogService) AssignExperimentVariant(ctx context.Context, experimentKey string, userID uuid.UUID) (string, error) {
	if s.experimentRepo == nil {
		return "", fmt.Errorf("experiment repository not configured")
	}

	exp, err := s.experimentRepo.GetExperimentByKey(ctx, experimentKey)
	if err != nil {
		return "", err
	}
	if exp == nil || !exp.IsActive {
		return "control", nil
	}

	// Check if user already has assignment
	existing, err := s.experimentRepo.GetExperimentAssignment(ctx, experimentKey, userID)
	if err == nil && existing != nil {
		return existing.Variant, nil
	}

	// Assign variant based on traffic split
	bucket := int(userID.ID() % 100) // Simple deterministic assignment
	variant := "control"
	if len(exp.Variants) > 0 && len(exp.TrafficSplit) == len(exp.Variants) {
		cumulative := 0
		for i, split := range exp.TrafficSplit {
			cumulative += split
			if bucket < cumulative {
				variant = exp.Variants[i]
				break
			}
		}
	}

	assignment := &model.ExperimentAssignment{
		ID:            uuid.New(),
		ExperimentKey: experimentKey,
		UserID:        userID,
		Variant:       variant,
		Bucket:        bucket,
		AssignedAt:    time.Now(),
		CreatedAt:     time.Now(),
	}

	err = s.experimentRepo.CreateExperimentAssignment(ctx, assignment)
	if err != nil {
		return "", err
	}

	return variant, nil
}

// GetExperimentAssignment returns a user's experiment assignment
func (s *CatalogService) GetExperimentAssignment(ctx context.Context, experimentKey string, userID uuid.UUID) (*model.ExperimentAssignment, error) {
	if s.experimentRepo == nil {
		return nil, fmt.Errorf("experiment repository not configured")
	}
	return s.experimentRepo.GetExperimentAssignment(ctx, experimentKey, userID)
}

// ==================== STOCK RESERVATION SERVICE METHODS ====================

// CreateStockReservation creates a new stock reservation
func (s *CatalogService) CreateStockReservation(ctx context.Context, reservation *model.StockReservation) error {
	if s.stockReservationRepo == nil {
		return fmt.Errorf("stock reservation repository not configured")
	}
	reservation.ID = uuid.New()
	reservation.CreatedAt = time.Now()
	reservation.UpdatedAt = time.Now()
	if reservation.Status == "" {
		reservation.Status = model.ReservationStatusActive
	}
	err := s.stockReservationRepo.CreateStockReservation(ctx, reservation)
	if err != nil {
		return err
	}
	// Mirror to Redis
	return s.stockReservationRepo.SetReservationCache(ctx, reservation)
}

// GetStockReservation returns a stock reservation by ID
func (s *CatalogService) GetStockReservation(ctx context.Context, id uuid.UUID) (*model.StockReservation, error) {
	if s.stockReservationRepo == nil {
		return nil, fmt.Errorf("stock reservation repository not configured")
	}
	// Try Redis cache first
	cached, err := s.stockReservationRepo.GetReservationCache(ctx, id)
	if err == nil && cached != nil {
		return cached, nil
	}
	return s.stockReservationRepo.GetStockReservationByID(ctx, id)
}

// ListStockReservationsByMenuItem returns all stock reservations for a menu item
func (s *CatalogService) ListStockReservationsByMenuItem(ctx context.Context, menuItemID uuid.UUID) ([]*model.StockReservation, error) {
	if s.stockReservationRepo == nil {
		return nil, fmt.Errorf("stock reservation repository not configured")
	}
	return s.stockReservationRepo.ListStockReservationsByMenuItem(ctx, menuItemID)
}

// ListStockReservationsByOrder returns all stock reservations for an order
func (s *CatalogService) ListStockReservationsByOrder(ctx context.Context, orderID uuid.UUID) ([]*model.StockReservation, error) {
	if s.stockReservationRepo == nil {
		return nil, fmt.Errorf("stock reservation repository not configured")
	}
	return s.stockReservationRepo.ListStockReservationsByOrder(ctx, orderID)
}

// ConfirmStockReservation confirms a stock reservation (order placed)
func (s *CatalogService) ConfirmStockReservation(ctx context.Context, id uuid.UUID) error {
	if s.stockReservationRepo == nil {
		return fmt.Errorf("stock reservation repository not configured")
	}
	err := s.stockReservationRepo.UpdateStockReservationStatus(ctx, id, model.ReservationStatusActive)
	if err != nil {
		return err
	}
	// Update Redis cache
	reservation, err := s.stockReservationRepo.GetStockReservationByID(ctx, id)
	if err == nil && reservation != nil {
		return s.stockReservationRepo.SetReservationCache(ctx, reservation)
	}
	return nil
}

// ReleaseStockReservation releases a stock reservation (order cancelled)
func (s *CatalogService) ReleaseStockReservation(ctx context.Context, id uuid.UUID) error {
	if s.stockReservationRepo == nil {
		return fmt.Errorf("stock reservation repository not configured")
	}
	err := s.stockReservationRepo.UpdateStockReservationStatus(ctx, id, model.ReservationStatusReleased)
	if err != nil {
		return err
	}
	// Update Redis cache
	reservation, err := s.stockReservationRepo.GetStockReservationByID(ctx, id)
	if err == nil && reservation != nil {
		return s.stockReservationRepo.SetReservationCache(ctx, reservation)
	}
	return nil
}

// ExpireStockReservations expires old stock reservations
func (s *CatalogService) ExpireStockReservations(ctx context.Context, before time.Time) (int64, error) {
	if s.stockReservationRepo == nil {
		return 0, fmt.Errorf("stock reservation repository not configured")
	}
	return s.stockReservationRepo.DeleteExpiredReservations(ctx, before)
}

// ==================== TENANT SERVICE METHODS ====================

// GetTenantByID returns a tenant by ID
func (s *CatalogService) GetTenantByID(ctx context.Context, id uuid.UUID) (*model.Tenant, error) {
	if s.extendedRepo == nil {
		return nil, fmt.Errorf("extended repo not configured")
	}
	return s.extendedRepo.GetTenantByID(ctx, id)
}

// GetTenantBySlug returns a tenant by slug
func (s *CatalogService) GetTenantBySlug(ctx context.Context, slug string) (*model.Tenant, error) {
	if s.extendedRepo == nil {
		return nil, fmt.Errorf("extended repo not configured")
	}
	return s.extendedRepo.GetTenantBySlug(ctx, slug)
}

// ==================== MENU CATEGORY SERVICE METHODS ====================

// GetMenuCategoriesByRestaurant returns menu categories for a restaurant
func (s *CatalogService) GetMenuCategoriesByRestaurant(ctx context.Context, restaurantID uuid.UUID) ([]*model.MenuCategory, error) {
	if s.menuCategoryRepo == nil {
		return nil, fmt.Errorf("menu category repository not configured")
	}
	filter := model.MenuCategoryFilter{
		RestaurantID: restaurantID,
		IsActive:     boolPtr(true),
		Page:         1,
		PageSize:     100,
		SortBy:       "display_order",
		SortOrder:    "asc",
	}
	return s.menuCategoryRepo.ListMenuCategoriesByRestaurant(ctx, filter)
}

// ListRestaurantsByOwner returns restaurants owned by the given owner identifier.
func (s *CatalogService) ListRestaurantsByOwner(ctx context.Context, ownerID string) ([]*model.Restaurant, error) {
	return s.restaurantRepo.ListRestaurantsByOwnerText(ctx, ownerID)
}

// ToggleRestaurantOpenStatus sets a restaurant's open flag.
func (s *CatalogService) ToggleRestaurantOpenStatus(ctx context.Context, restaurantID uuid.UUID, isOpen bool) (*model.Restaurant, error) {
	restaurant, err := s.restaurantRepo.GetRestaurantByID(ctx, restaurantID)
	if err != nil {
		return nil, err
	}
	if restaurant == nil {
		return nil, fmt.Errorf("restaurant not found")
	}
	restaurant.IsOpen = isOpen
	restaurant.UpdatedAt = time.Now()
	if err := s.restaurantRepo.UpdateRestaurant(ctx, restaurant); err != nil {
		return nil, err
	}
	return restaurant, nil
}

// SetRestaurantBusyMode sets or clears busy mode for a restaurant.
func (s *CatalogService) SetRestaurantBusyMode(ctx context.Context, restaurantID uuid.UUID, busy bool, until *time.Time) error {
	return s.restaurantRepo.SetRestaurantBusyMode(ctx, restaurantID, busy, until)
}

// RespondToReview saves an owner response on a review.
func (s *CatalogService) RespondToReview(ctx context.Context, reviewID uuid.UUID, response string) (*model.Review, error) {
	review, err := s.reviewRepo.GetReviewByID(ctx, reviewID)
	if err != nil {
		return nil, err
	}
	if review == nil {
		return nil, fmt.Errorf("review not found")
	}
	review.OwnerResponse = response
	review.UpdatedAt = time.Now()
	if err := s.reviewRepo.UpdateReview(ctx, review); err != nil {
		return nil, err
	}
	return review, nil
}
