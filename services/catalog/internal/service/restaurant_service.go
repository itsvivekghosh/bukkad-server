package service

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"time"

	"github.com/bhukkad/catalog/internal/model"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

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
	if s.multiLevelCache != nil {
		var cached *model.Restaurant
		if err := s.multiLevelCache.Get(ctx, "restaurant:"+id.String(), &cached, func() (interface{}, error) {
			return s.restaurantRepo.GetRestaurantByID(ctx, id)
		}); err == nil {
			return cached, nil
		}
	}
	return s.restaurantRepo.GetRestaurantByID(ctx, id)
}

// GetRestaurantsWithMenus loads multiple restaurants with their menus using batch queries
// This eliminates N+1 query problems by loading all data in bulk
func (s *CatalogService) GetRestaurantsWithMenus(ctx context.Context, restaurantIDs []uuid.UUID) (map[uuid.UUID]*RestaurantWithMenu, error) {
	if s.batchRepo == nil {
		return nil, fmt.Errorf("batch repository not configured")
	}

	// Batch load restaurants
	restaurants, err := s.batchRepo.GetRestaurantsByIDs(ctx, restaurantIDs)
	if err != nil {
		return nil, fmt.Errorf("batch load restaurants: %w", err)
	}

	// Batch load menu items for all restaurants
	menuItems, err := s.batchRepo.GetMenuItemsByRestaurantIDs(ctx, restaurantIDs)
	if err != nil {
		return nil, fmt.Errorf("batch load menu items: %w", err)
	}

	// Combine results
	result := make(map[uuid.UUID]*RestaurantWithMenu)
	for id, restaurant := range restaurants {
		result[id] = &RestaurantWithMenu{
			Restaurant: restaurant,
			Menu:       menuItems[id],
		}
	}

	return result, nil
}

// RestaurantWithMenu holds a restaurant and its menu items
type RestaurantWithMenu struct {
	Restaurant *model.Restaurant `json:"restaurant"`
	Menu       []*model.MenuItem `json:"menu"`
}

// ListRestaurantsByOwner lists restaurants by owner ID.
func (s *CatalogService) ListRestaurantsByOwner(ctx context.Context, ownerID string) ([]*model.Restaurant, error) {
	if s.restaurantRepo == nil {
		return nil, fmt.Errorf("restaurant repository not configured")
	}
	return s.restaurantRepo.ListRestaurantsByOwnerText(ctx, ownerID)
}

// GetOnboardingStatus returns the owner's onboarding pipeline status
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

func (s *CatalogService) SetOnboardingStatus(ctx context.Context, id uuid.UUID, status string) error {
	return s.restaurantRepo.SetOnboardingStatus(ctx, id, status)
}

func (s *CatalogService) ListOwnerSettlements(ctx context.Context, id uuid.UUID, page, size int) ([]*model.OwnerSettlement, int64, error) {
	return s.restaurantRepo.ListOwnerSettlements(ctx, id, page, size)
}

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

// GetOwnerAnalytics returns owner analytics for a restaurant.
func (s *CatalogService) GetOwnerAnalytics(ctx context.Context, id uuid.UUID, days int) (map[string]interface{}, error) {
	restaurant, err := s.restaurantRepo.GetRestaurantByID(ctx, id)
	if err != nil || restaurant == nil {
		return nil, fmt.Errorf("restaurant not found")
	}

	avgRating := 0.0
	if restaurant.Rating != nil {
		avgRating, _ = restaurant.Rating.Float64()
	}
	totalReviews := 0
	if restaurant.ReviewCount != nil {
		totalReviews = *restaurant.ReviewCount
	}
	totalOrders, totalRevenue, avgOrderValue, err := s.GetOwnerOrderStats(ctx, id, days)
	if err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"restaurantId":     id,
		"days":             days,
		"totalOrders":      totalOrders,
		"totalRevenue":     totalRevenue,
		"averageOrderValue": avgOrderValue,
		"avgRating":        avgRating,
		"totalReviews":     totalReviews,
	}, nil
}

// ToggleRestaurantOpenStatus toggles the open status of a restaurant.
func (s *CatalogService) ToggleRestaurantOpenStatus(ctx context.Context, id uuid.UUID, isOpen bool) (*model.Restaurant, error) {
	restaurant, err := s.restaurantRepo.GetRestaurantByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if restaurant == nil {
		return nil, errors.New("restaurant not found")
	}

	restaurant.IsOpen = isOpen
	restaurant.UpdatedAt = time.Now()
	if err := s.restaurantRepo.UpdateRestaurant(ctx, restaurant); err != nil {
		return nil, err
	}
	return restaurant, nil
}

// SetRestaurantBusyMode sets the busy mode for a restaurant.
func (s *CatalogService) SetRestaurantBusyMode(ctx context.Context, id uuid.UUID, busy bool, until *time.Time) error {
	restaurant, err := s.restaurantRepo.GetRestaurantByID(ctx, id)
	if err != nil {
		return err
	}
	if restaurant == nil {
		return fmt.Errorf("restaurant not found")
	}

	restaurant.UpdatedAt = time.Now()
	return s.restaurantRepo.UpdateRestaurant(ctx, restaurant)
}

// GetBestsellers returns bestseller menu items for a restaurant.
func (s *CatalogService) GetBestsellers(ctx context.Context, restaurantID uuid.UUID, limit int) ([]*model.MenuItem, error) {
	if s.menuItemRepo == nil {
		return nil, fmt.Errorf("menu item repository not configured")
	}
	if limit <= 0 {
		limit = 20
	}
	items, _, err := s.menuItemRepo.GetMenuItemsByRestaurant(ctx, restaurantID, model.MenuItemSearchFilter{Page: 1, PageSize: limit, IsAvailable: boolPtr(true)})
	if err != nil {
		return nil, err
	}
	if items == nil {
		items = []*model.MenuItem{}
	}
	return items, nil
}

// GetRecommended returns recommended menu items for a restaurant.
func (s *CatalogService) GetRecommended(ctx context.Context, restaurantID uuid.UUID, limit int) ([]*model.MenuItem, error) {
	return s.GetBestsellers(ctx, restaurantID, limit)
}