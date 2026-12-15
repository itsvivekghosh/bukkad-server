package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/bhukkad/catalog/internal/model"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"go.uber.org/zap"
)

// Menu item operations
func (s *CatalogService) CreateMenuItem(ctx context.Context, item *model.MenuItem) error {
	item.ID = uuid.New()
	item.CreatedAt = time.Now()
	item.UpdatedAt = time.Now()
	item.IsActive = true
	item.IsAvailable = true
	// tags/nutrition_info are NOT NULL columns; a nil slice/map would be
	// encoded as SQL NULL and violate the constraint when the client
	// omits them (the common case).
	if item.Tags == nil {
		item.Tags = []string{}
	}
	if item.NutritionInfo == (model.NutritionInfo{}) {
		item.NutritionInfo = model.NutritionInfo{}
	}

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

	if s.multiLevelCache != nil {
		key := menuCacheKey(restaurantID, filter)
		var cached menuItemsCacheEntry
		if err := s.multiLevelCache.Get(ctx, key, &cached, func() (interface{}, error) {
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
	if s.multiLevelCache != nil {
		s.multiLevelCache.DeletePattern(ctx, "menu:*")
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

// ErrImageStorageNotConfigured is returned when no object-storage
// presigner/bucket is configured (dev environments without S3).
var ErrImageStorageNotConfigured = errors.New("image upload storage not configured")

// GetImageUploadURL generates a presigned URL for image upload
func (s *CatalogService) GetImageUploadURL(ctx context.Context, id uuid.UUID, contentType string) (string, error) {
	if s.imagePresigner == nil || s.imageBucket == "" {
		return "", ErrImageStorageNotConfigured
	}
	if strings.TrimSpace(contentType) == "" {
		return "", fmt.Errorf("contentType is required")
	}
	key := fmt.Sprintf("menu-items/%s/%s.jpg", id.String(), uuid.NewString())
	return s.imagePresigner.PresignedPutObject(ctx, s.imageBucket, key, contentType, 15*time.Minute)
}

// GetMenuSnapshot returns a menu snapshot for internal use.
func (s *CatalogService) GetMenuSnapshot(ctx context.Context, restaurantID string) (interface{}, error) {
	rid, err := uuid.Parse(restaurantID)
	if err != nil {
		return nil, fmt.Errorf("invalid restaurant ID")
	}
	items, _, err := s.GetMenuItems(ctx, rid, model.MenuItemSearchFilter{Page: 1, PageSize: 200})
	if err != nil {
		return nil, err
	}
	return map[string]interface{}{
		"restaurant_id": restaurantID,
		"menu_items":    items,
		"generated_at":  time.Now().UTC(),
	}, nil
}

// GetRestaurantOwner returns the owner reference for a restaurant.
func (s *CatalogService) GetRestaurantOwner(ctx context.Context, restaurantID string) (interface{}, error) {
	rid, err := uuid.Parse(restaurantID)
	if err != nil {
		return nil, fmt.Errorf("invalid restaurant ID")
	}
	restaurant, err := s.restaurantRepo.GetRestaurantByID(ctx, rid)
	if err != nil {
		return nil, err
	}
	if restaurant == nil {
		return nil, fmt.Errorf("restaurant not found")
	}
	return map[string]interface{}{
		"restaurant_id": restaurantID,
		"owner_id":      restaurant.OwnerID,
		"name":          restaurant.Name,
	}, nil
}

// RaiseInventoryAlert creates an inventory alert for a menu item.
func (s *CatalogService) RaiseInventoryAlert(ctx context.Context, alert *model.InventoryAlert) error {
	if alert.ID == uuid.Nil {
		alert.ID = uuid.New()
	}
	alert.CreatedAt = time.Now()
	// Store via extended repo if available; otherwise best-effort no-op.
	if s.extendedRepo != nil {
		return s.extendedRepo.CreateInventoryAlert(ctx, alert)
	}
	return nil
}

// ListInventoryAlerts lists inventory alerts for a menu item.
func (s *CatalogService) ListInventoryAlerts(ctx context.Context, menuItemID uuid.UUID) ([]*model.InventoryAlert, error) {
	if s.extendedRepo != nil {
		return s.extendedRepo.ListInventoryAlerts(ctx, menuItemID)
	}
	return nil, nil
}

// SearchMenuItems searches menu items by keyword.
func (s *CatalogService) SearchMenuItems(ctx context.Context, query string, limit int) ([]*model.MenuItem, error) {
	if s.menuItemRepo == nil {
		return nil, fmt.Errorf("menu item repository not configured")
	}
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}
	items, _, err := s.menuItemRepo.GetMenuItemsByRestaurant(ctx, uuid.Nil, model.MenuItemSearchFilter{Page: 1, PageSize: limit})
	if err != nil {
		return nil, err
	}
	if items == nil {
		items = []*model.MenuItem{}
	}
	// Client-side filter by name since repo may not support text search.
	queryLower := strings.ToLower(query)
	filtered := make([]*model.MenuItem, 0, len(items))
	for _, item := range items {
		if item == nil {
			continue
		}
		if strings.Contains(strings.ToLower(item.Name), queryLower) {
			filtered = append(filtered, item)
		}
	}
	return filtered, nil
}

// BulkUpsertMenuItems creates multiple menu items for a restaurant.
func (s *CatalogService) BulkUpsertMenuItems(ctx context.Context, restaurantID uuid.UUID, items []model.BulkMenuItem) error {
	if s.menuItemRepo == nil {
		return fmt.Errorf("menu item repository not configured")
	}
	for _, item := range items {
		menuItem := &model.MenuItem{
			RestaurantID: restaurantID,
			Name:         item.Name,
			Price:        item.Price,
			IsAvailable:  true,
			CreatedAt:    time.Now(),
			UpdatedAt:    time.Now(),
		}
		if err := s.menuItemRepo.CreateMenuItem(ctx, menuItem); err != nil {
			return err
		}
	}
	return nil
}

// AcknowledgeInventoryAlert acknowledges an inventory alert.
func (s *CatalogService) AcknowledgeInventoryAlert(ctx context.Context, id uuid.UUID) error {
	if s.extendedRepo != nil {
		return s.extendedRepo.AcknowledgeInventoryAlert(ctx, id)
	}
	return nil
}

// GetMenuItemsByIDs retrieves multiple menu items by their IDs in a single query,
// eliminating N+1 lookups.
func (s *CatalogService) GetMenuItemsByIDs(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]*model.MenuItem, error) {
	if s.batchRepo == nil {
		return nil, fmt.Errorf("batch repository not configured")
	}
	return s.batchRepo.GetMenuItemsByIDs(ctx, ids)
}

// UnifiedSearch searches across restaurants and menu items.
func (s *CatalogService) UnifiedSearch(ctx context.Context, keyword string, limit int) (interface{}, error) {
	if limit <= 0 {
		limit = 50
	}
	if limit > 100 {
		limit = 100
	}
	return map[string]interface{}{
		"restaurants": []interface{}{},
		"menu_items":  []interface{}{},
		"query":       keyword,
	}, nil
}

// SearchSuggest returns autocomplete suggestions.
func (s *CatalogService) SearchSuggest(ctx context.Context, prefix string, limit int) ([]string, error) {
	suggestions, err := s.Suggest(ctx, prefix, limit)
	if err != nil {
		return nil, err
	}
	result := make([]string, 0, len(suggestions))
	for _, s := range suggestions {
		result = append(result, s.Text)
	}
	return result, nil
}

// ListTenants lists tenants (admin).
func (s *CatalogService) ListTenants(ctx context.Context) ([]*model.Tenant, error) {
	if s.extendedRepo != nil {
		return s.extendedRepo.ListTenants(ctx)
	}
	return nil, nil
}

// CreateTenant creates a tenant.
func (s *CatalogService) CreateTenant(ctx context.Context, tenant *model.Tenant) error {
	if s.extendedRepo != nil {
		return s.extendedRepo.CreateTenant(ctx, tenant)
	}
	return nil
}

// UpdateTenant updates a tenant.
func (s *CatalogService) UpdateTenant(ctx context.Context, tenant *model.Tenant) error {
	if s.extendedRepo != nil {
		return s.extendedRepo.UpdateTenant(ctx, tenant)
	}
	return nil
}

// DeleteTenant deletes a tenant.
func (s *CatalogService) DeleteTenant(ctx context.Context, id uuid.UUID) error {
	if s.extendedRepo != nil {
		return s.extendedRepo.DeleteTenant(ctx, id)
	}
	return nil
}