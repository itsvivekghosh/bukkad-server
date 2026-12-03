package repository

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/bhukkad/catalog/internal/model"
	"github.com/bhukkad/catalog/internal/infrastructure/database"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

// RestaurantRepository handles restaurant operations
type RestaurantRepository struct {
	db *database.Pool
}

func NewRestaurantRepository(db *database.Pool) *RestaurantRepository {
	return &RestaurantRepository{db: db}
}

func (r *RestaurantRepository) CreateRestaurant(ctx context.Context, restaurant *model.Restaurant) error {
	query := `
		INSERT INTO restaurants (id, name, description, address, city, state, pincode, latitude, longitude, phone, email, image_url, is_active, is_open, rating, review_count, min_order, delivery_fee, delivery_time, cuisines, tags, opening_hours, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20, $21, $22, $23)
	`
	_, err := r.db.GetPool().Exec(ctx, query,
		restaurant.ID, restaurant.Name, restaurant.Description,
		restaurant.Address, restaurant.City, restaurant.State, restaurant.Pincode,
		restaurant.Latitude, restaurant.Longitude, restaurant.Phone, restaurant.Email,
		restaurant.ImageURL, restaurant.IsActive, restaurant.IsOpen,
		restaurant.Rating, restaurant.ReviewCount, restaurant.MinOrder,
		restaurant.DeliveryFee, restaurant.DeliveryTime,
		restaurant.Cuisines, restaurant.Tags, restaurant.OpeningHours,
		restaurant.CreatedAt, restaurant.UpdatedAt,
	)
	return err
}

func (r *RestaurantRepository) GetRestaurantByID(ctx context.Context, id uuid.UUID) (*model.Restaurant, error) {
	query := `SELECT id, name, description, address, city, state, pincode, latitude, longitude, phone, email, image_url, is_active, is_open, rating, review_count, min_order, delivery_fee, delivery_time, cuisines, tags, opening_hours, created_at, updated_at FROM restaurants WHERE id = $1`
	
	var restaurant model.Restaurant
	err := r.db.GetPool().QueryRow(ctx, query, id).Scan(
		&restaurant.ID, &restaurant.Name, &restaurant.Description,
		&restaurant.Address, &restaurant.City, &restaurant.State, &restaurant.Pincode,
		&restaurant.Latitude, &restaurant.Longitude, &restaurant.Phone, &restaurant.Email,
		&restaurant.ImageURL, &restaurant.IsActive, &restaurant.IsOpen,
		&restaurant.Rating, &restaurant.ReviewCount, &restaurant.MinOrder,
		&restaurant.DeliveryFee, &restaurant.DeliveryTime,
		&restaurant.Cuisines, &restaurant.Tags, &restaurant.OpeningHours,
		&restaurant.CreatedAt, &restaurant.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &restaurant, nil
}

func (r *RestaurantRepository) UpdateRestaurant(ctx context.Context, restaurant *model.Restaurant) error {
	query := `
		UPDATE restaurants SET name = $2, description = $3, address = $3, city = $4, state = $5,
			pincode = $6, latitude = $7, longitude = $8, phone = $9, email = $10,
			image_url = $11, is_active = $12, is_open = $12, rating = $13, review_count = $14,
			min_order = $15, delivery_fee = $16, delivery_time = $17, cuisines = $18,
			tags = $19, opening_hours = $20, updated_at = $21
		WHERE id = $1
	`
	_, err := r.db.GetPool().Exec(ctx, query,
		restaurant.ID, restaurant.Name, restaurant.Description,
		restaurant.Address, restaurant.City, restaurant.State, restaurant.Pincode,
		restaurant.Latitude, restaurant.Longitude, restaurant.Phone, restaurant.Email,
		restaurant.ImageURL, restaurant.IsActive, restaurant.IsOpen,
		restaurant.Rating, restaurant.ReviewCount, restaurant.MinOrder,
		restaurant.DeliveryFee, restaurant.DeliveryTime,
		restaurant.Cuisines, restaurant.Tags, restaurant.OpeningHours,
		restaurant.UpdatedAt,
	)
	return err
}

func (r *RestaurantRepository) DeleteRestaurant(ctx context.Context, id uuid.UUID) error {
	query := `DELETE FROM restaurants WHERE id = $1`
	_, err := r.db.GetPool().Exec(ctx, query, id)
	return err
}

func (r *RestaurantRepository) SearchRestaurants(ctx context.Context, filter model.RestaurantSearchFilter) ([]*model.Restaurant, int64, error) {
	// Simplified search - in production would use PostGIS for geo queries
	query := `SELECT id, name, description, address, city, state, pincode, latitude, longitude, phone, email, image_url, is_active, is_open, rating, review_count, min_order, delivery_fee, delivery_time, cuisines, tags, opening_hours, created_at, updated_at FROM restaurants WHERE is_active = true`
	
	args := []interface{}{}
	argCount := 0

	if filter.Query != "" {
		argCount++
		query += fmt.Sprintf(" AND (name ILIKE $%d OR description ILIKE $%d)", argCount, argCount)
		args = append(args, "%"+filter.Query+"%")
	}

	if len(filter.Cuisines) > 0 {
		argCount++
		query += fmt.Sprintf(" AND cuisines && $%d", argCount)
		args = append(args, filter.Cuisines)
	}

	if filter.MinRating > 0 {
		argCount++
		query += fmt.Sprintf(" AND rating >= $%d", argCount)
		args = append(args, decimal.NewFromFloat(filter.MinRating))
	}

	query += " ORDER BY rating DESC, review_count DESC"
	
	argCount++
	query += fmt.Sprintf(" LIMIT $%d", argCount)
	args = append(args, filter.PageSize)

	argCount++
	query += fmt.Sprintf(" OFFSET $%d", argCount)
	args = append(args, (filter.Page-1)*filter.PageSize)

	rows, err := r.db.GetPool().Query(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var restaurants []*model.Restaurant
	for rows.Next() {
		var restaurant model.Restaurant
		err := rows.Scan(
			&restaurant.ID, &restaurant.Name, &restaurant.Description,
			&restaurant.Address, &restaurant.City, &restaurant.State, &restaurant.Pincode,
			&restaurant.Latitude, &restaurant.Longitude, &restaurant.Phone, &restaurant.Email,
			&restaurant.ImageURL, &restaurant.IsActive, &restaurant.IsOpen,
			&restaurant.Rating, &restaurant.ReviewCount, &restaurant.MinOrder,
			&restaurant.DeliveryFee, &restaurant.DeliveryTime,
			&restaurant.Cuisines, &restaurant.Tags, &restaurant.OpeningHours,
			&restaurant.CreatedAt, &restaurant.UpdatedAt,
		)
		if err != nil {
			return nil, 0, err
		}
		restaurants = append(restaurants, &restaurant)
	}

	var total int64
	r.db.GetPool().QueryRow(ctx, `SELECT COUNT(*) FROM restaurants WHERE is_active = true`).Scan(&total)

	return restaurants, total, rows.Err()
}

// CategoryRepository handles category operations
type CategoryRepository struct {
	db *database.Pool
}

func NewCategoryRepository(db *database.Pool) *CategoryRepository {
	return &CategoryRepository{db: db}
}

func (r *CategoryRepository) CreateCategory(ctx context.Context, category *model.Category) error {
	query := `INSERT INTO categories (id, restaurant_id, name, description, image_url, sort_order, is_active, created_at, updated_at) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`
	_, err := r.db.GetPool().Exec(ctx, query, category.ID, category.RestaurantID, category.Name, category.Description, category.ImageURL, category.SortOrder, category.IsActive, category.CreatedAt, category.UpdatedAt)
	return err
}

func (r *CategoryRepository) GetCategoriesByRestaurant(ctx context.Context, restaurantID uuid.UUID) ([]*model.Category, error) {
	query := `SELECT id, restaurant_id, name, description, image_url, sort_order, is_active, created_at, updated_at FROM categories WHERE restaurant_id = $1 AND is_active = true ORDER BY sort_order`
	
	rows, err := r.db.GetPool().Query(ctx, query, restaurantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var categories []*model.Category
	for rows.Next() {
		var category model.Category
		err := rows.Scan(&category.ID, &category.RestaurantID, &category.Name, &category.Description, &category.ImageURL, &category.SortOrder, &category.IsActive, &category.CreatedAt, &category.UpdatedAt)
		if err != nil {
			return nil, err
		}
		categories = append(categories, &category)
	}
	return categories, rows.Err()
}

func (r *CategoryRepository) UpdateCategory(ctx context.Context, category *model.Category) error {
	query := `UPDATE categories SET name = $2, description = $3, image_url = $4, sort_order = $5, is_active = $6, updated_at = $7 WHERE id = $1`
	_, err := r.db.GetPool().Exec(ctx, query, category.ID, category.Name, category.Description, category.ImageURL, category.SortOrder, category.IsActive, category.UpdatedAt)
	return err
}

func (r *CategoryRepository) DeleteCategory(ctx context.Context, id uuid.UUID) error {
	query := `DELETE FROM categories WHERE id = $1`
	_, err := r.db.GetPool().Exec(ctx, query, id)
	return err
}

// CuisineRepository handles cuisine operations
type CuisineRepository struct {
	db *database.Pool
}

func NewCuisineRepository(db *database.Pool) *CuisineRepository {
	return &CuisineRepository{db: db}
}

func (r *CuisineRepository) GetAllCuisines(ctx context.Context) ([]*model.Cuisine, error) {
	query := `SELECT id, name, image_url, is_active, created_at, updated_at FROM cuisines WHERE is_active = true ORDER BY name`
	
	rows, err := r.db.GetPool().Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var cuisines []*model.Cuisine
	for rows.Next() {
		var cuisine model.Cuisine
		err := rows.Scan(&cuisine.ID, &cuisine.Name, &cuisine.ImageURL, &cuisine.IsActive, &cuisine.CreatedAt, &cuisine.UpdatedAt)
		if err != nil {
			return nil, err
		}
		cuisines = append(cuisines, &cuisine)
	}
	return cuisines, rows.Err()
}

func (r *CuisineRepository) CreateCuisine(ctx context.Context, cuisine *model.Cuisine) error {
	query := `INSERT INTO cuisines (id, name, image_url, is_active, created_at, updated_at) VALUES ($1, $2, $3, $4, $5, $6)`
	_, err := r.db.GetPool().Exec(ctx, query, cuisine.ID, cuisine.Name, cuisine.ImageURL, cuisine.IsActive, cuisine.CreatedAt, cuisine.UpdatedAt)
	return err
}

func (r *CuisineRepository) GetCuisineByName(ctx context.Context, name string) (*model.Cuisine, error) {
	query := `SELECT id, name, image_url, is_active, created_at, updated_at FROM cuisines WHERE name = $1`
	
	var cuisine model.Cuisine
	err := r.db.GetPool().QueryRow(ctx, query, name).Scan(&cuisine.ID, &cuisine.Name, &cuisine.ImageURL, &cuisine.IsActive, &cuisine.CreatedAt, &cuisine.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &cuisine, nil
}

// MenuItemRepository handles menu item operations
type MenuItemRepository struct {
	db *database.Pool
}

func NewMenuItemRepository(db *database.Pool) *MenuItemRepository {
	return &MenuItemRepository{db: db}
}

func (r *MenuItemRepository) CreateMenuItem(ctx context.Context, item *model.MenuItem) error {
	query := `INSERT INTO menu_items (id, restaurant_id, category_id, name, description, image_url, price, original_price, is_veg, is_active, is_available, sort_order, tags, nutrition_info, created_at, updated_at) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16)`
	_, err := r.db.GetPool().Exec(ctx, query, item.ID, item.RestaurantID, item.CategoryID, item.Name, item.Description, item.ImageURL, item.Price, item.OriginalPrice, item.IsVeg, item.IsActive, item.IsAvailable, item.SortOrder, item.Tags, item.NutritionInfo, item.CreatedAt, item.UpdatedAt)
	return err
}

func (r *MenuItemRepository) GetMenuItemByID(ctx context.Context, id uuid.UUID) (*model.MenuItem, error) {
	query := `SELECT id, restaurant_id, category_id, name, description, image_url, price, original_price, is_veg, is_active, is_available, sort_order, tags, nutrition_info, created_at, updated_at FROM menu_items WHERE id = $1`
	
	var item model.MenuItem
	err := r.db.GetPool().QueryRow(ctx, query, id).Scan(&item.ID, &item.RestaurantID, &item.CategoryID, &item.Name, &item.Description, &item.ImageURL, &item.Price, &item.OriginalPrice, &item.IsVeg, &item.IsActive, &item.IsAvailable, &item.SortOrder, &item.Tags, &item.NutritionInfo, &item.CreatedAt, &item.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *MenuItemRepository) GetMenuItemsByRestaurant(ctx context.Context, restaurantID uuid.UUID, filter model.MenuItemSearchFilter) ([]*model.MenuItem, int64, error) {
	query := `SELECT id, restaurant_id, category_id, name, description, image_url, price, original_price, is_veg, is_active, is_available, sort_order, tags, nutrition_info, created_at, updated_at FROM menu_items WHERE restaurant_id = $1 AND is_active = true`
	
	args := []interface{}{restaurantID}
	argCount := 1

	if filter.CategoryID != uuid.Nil {
		argCount++
		query += fmt.Sprintf(" AND category_id = $%d", argCount)
		args = append(args, filter.CategoryID)
	}

	if filter.IsVeg != nil {
		argCount++
		query += fmt.Sprintf(" AND is_veg = $%d", argCount)
		args = append(args, *filter.IsVeg)
	}

	if filter.IsAvailable != nil {
		argCount++
		query += fmt.Sprintf(" AND is_available = $%d", argCount)
		args = append(args, *filter.IsAvailable)
	}

	if filter.MinPrice.GreaterThan(decimal.Zero) {
		argCount++
		query += fmt.Sprintf(" AND price >= $%d", argCount)
		args = append(args, filter.MinPrice)
	}

	if filter.MaxPrice.GreaterThan(decimal.Zero) {
		argCount++
		query += fmt.Sprintf(" AND price <= $%d", argCount)
		args = append(args, filter.MaxPrice)
	}

	query += " ORDER BY sort_order, name"
	
	argCount++
	query += fmt.Sprintf(" LIMIT $%d", argCount+1)
	args = append(args, filter.PageSize)

	argCount++
	query += fmt.Sprintf(" OFFSET $%d", argCount+1)
	args = append(args, (filter.Page-1)*filter.PageSize)

	rows, err := r.db.GetPool().Query(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var items []*model.MenuItem
	for rows.Next() {
		var item model.MenuItem
		var nutritionInfo model.NutritionInfo
		err := rows.Scan(&item.ID, &item.RestaurantID, &item.CategoryID, &item.Name, &item.Description, &item.ImageURL, &item.Price, &item.OriginalPrice, &item.IsVeg, &item.IsActive, &item.IsAvailable, &item.SortOrder, &item.Tags, &nutritionInfo, &item.CreatedAt, &item.UpdatedAt)
		if err != nil {
			return nil, 0, err
		}
		item.NutritionInfo = nutritionInfo
		items = append(items, &item)
	}

	var total int64
	r.db.GetPool().QueryRow(ctx, `SELECT COUNT(*) FROM menu_items WHERE restaurant_id = $1 AND is_active = true`, restaurantID).Scan(&total)

	return items, total, rows.Err()
}

func (r *MenuItemRepository) UpdateMenuItem(ctx context.Context, item *model.MenuItem) error {
	query := `UPDATE menu_items SET restaurant_id = $2, category_id = $3, name = $4, description = $5, image_url = $6, price = $7, original_price = $8, is_veg = $9, is_active = $10, is_available = $11, sort_order = $12, tags = $13, nutrition_info = $14, updated_at = $15 WHERE id = $1`
	_, err := r.db.GetPool().Exec(ctx, query,
		item.ID, item.RestaurantID, item.CategoryID, item.Name, item.Description,
		item.ImageURL, item.Price, item.OriginalPrice, item.IsVeg,
		item.IsActive, item.IsAvailable, item.SortOrder, item.Tags,
		item.NutritionInfo, item.UpdatedAt,
	)
	return err
}

func (r *MenuItemRepository) DeleteMenuItem(ctx context.Context, id uuid.UUID) error {
	query := `DELETE FROM menu_items WHERE id = $1`
	_, err := r.db.GetPool().Exec(ctx, query, id)
	return err
}

func (r *MenuItemRepository) CreateMenuItemVariant(ctx context.Context, variant *model.MenuItemVariant) error {
	query := `INSERT INTO menu_item_variants (id, menu_item_id, name, price, is_default, is_active, sort_order, created_at, updated_at) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`
	_, err := r.db.GetPool().Exec(ctx, query, variant.ID, variant.MenuItemID, variant.Name, variant.Price, variant.IsDefault, variant.IsActive, variant.SortOrder, variant.CreatedAt, variant.UpdatedAt)
	return err
}

func (r *MenuItemRepository) GetMenuItemVariants(ctx context.Context, menuItemID uuid.UUID) ([]*model.MenuItemVariant, error) {
	query := `SELECT id, menu_item_id, name, price, is_default, is_active, sort_order, created_at, updated_at FROM menu_item_variants WHERE menu_item_id = $1 AND is_active = true ORDER BY sort_order`
	
	rows, err := r.db.GetPool().Query(ctx, query, menuItemID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var variants []*model.MenuItemVariant
	for rows.Next() {
		var variant model.MenuItemVariant
		err := rows.Scan(&variant.ID, &variant.MenuItemID, &variant.Name, &variant.Price, &variant.IsDefault, &variant.IsActive, &variant.SortOrder, &variant.CreatedAt, &variant.UpdatedAt)
		if err != nil {
			return nil, err
		}
		variants = append(variants, &variant)
	}
	return variants, rows.Err()
}

func (r *MenuItemRepository) UpdateMenuItemVariant(ctx context.Context, variant *model.MenuItemVariant) error {
	variant.UpdatedAt = time.Now()
	query := `UPDATE menu_item_variants SET name = $2, price = $3, is_default = $3, is_active = $4, sort_order = $5, updated_at = $6 WHERE id = $1`
	_, err := r.db.GetPool().Exec(ctx, query, variant.ID, variant.Name, variant.Price, variant.IsDefault, variant.IsActive, variant.SortOrder, variant.UpdatedAt)
	return err
}

func (r *MenuItemRepository) DeleteMenuItemVariant(ctx context.Context, id uuid.UUID) error {
	query := `DELETE FROM menu_item_variants WHERE id = $1`
	_, err := r.db.GetPool().Exec(ctx, query, id)
	return err
}

// InventoryRepository handles inventory operations
type InventoryRepository struct {
	db *database.Pool
}

func NewInventoryRepository(db *database.Pool) *InventoryRepository {
	return &InventoryRepository{db: db}
}

func (r *InventoryRepository) CreateInventory(ctx context.Context, inventory *model.Inventory) error {
	query := `INSERT INTO inventory (id, menu_item_id, quantity, reserved_qty, low_stock_threshold, is_tracked, created_at, updated_at) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`
	_, err := r.db.GetPool().Exec(ctx, query, inventory.ID, inventory.MenuItemID, inventory.Quantity, inventory.ReservedQty, inventory.LowStockThreshold, inventory.IsTracked, inventory.CreatedAt, inventory.UpdatedAt)
	return err
}

func (r *InventoryRepository) GetInventory(ctx context.Context, menuItemID uuid.UUID) (*model.Inventory, error) {
	query := `SELECT id, menu_item_id, quantity, reserved_qty, low_stock_threshold, is_tracked, created_at, updated_at FROM inventory WHERE menu_item_id = $1`
	
	var inventory model.Inventory
	err := r.db.GetPool().QueryRow(ctx, query, menuItemID).Scan(&inventory.ID, &inventory.MenuItemID, &inventory.Quantity, &inventory.ReservedQty, &inventory.LowStockThreshold, &inventory.IsTracked, &inventory.CreatedAt, &inventory.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &inventory, nil
}

func (r *InventoryRepository) UpdateInventory(ctx context.Context, inventory *model.Inventory) error {
	query := `UPDATE inventory SET quantity = $2, reserved_qty = $3, low_stock_threshold = $4, is_tracked = $5, updated_at = $6 WHERE id = $1`
	_, err := r.db.GetPool().Exec(ctx, query, inventory.ID, inventory.Quantity, inventory.ReservedQty, inventory.LowStockThreshold, inventory.IsTracked, inventory.UpdatedAt)
	return err
}

func (r *InventoryRepository) ReserveStock(ctx context.Context, menuItemID uuid.UUID, quantity int) error {
	query := `UPDATE inventory SET reserved_qty = reserved_qty + $2, updated_at = NOW() WHERE menu_item_id = $1 AND (quantity - reserved_qty) >= $2`
	_, err := r.db.GetPool().Exec(ctx, query, menuItemID, quantity)
	return err
}

func (r *InventoryRepository) ReleaseStock(ctx context.Context, menuItemID uuid.UUID, quantity int) error {
	query := `UPDATE inventory SET reserved_qty = reserved_qty - $2, updated_at = NOW() WHERE menu_item_id = $1 AND reserved_qty >= $2`
	_, err := r.db.GetPool().Exec(ctx, query, menuItemID, quantity)
	return err
}

func (r *InventoryRepository) GetLowStockItems(ctx context.Context, restaurantID uuid.UUID) ([]*model.Inventory, error) {
	query := `
		SELECT i.id, i.menu_item_id, i.quantity, i.reserved_qty, i.low_stock_threshold, i.is_tracked, i.created_at, i.updated_at
		FROM inventory i
		JOIN menu_items mi ON i.menu_item_id = mi.id
		WHERE mi.restaurant_id = $1 AND i.is_tracked = true AND i.quantity - i.reserved_qty <= i.low_stock_threshold
	`
	
	rows, err := r.db.GetPool().Query(ctx, query, restaurantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var inventories []*model.Inventory
	for rows.Next() {
		var inventory model.Inventory
		err := rows.Scan(&inventory.ID, &inventory.MenuItemID, &inventory.Quantity, &inventory.ReservedQty, &inventory.LowStockThreshold, &inventory.IsTracked, &inventory.CreatedAt, &inventory.UpdatedAt)
		if err != nil {
			return nil, err
		}
		inventories = append(inventories, &inventory)
	}
	return inventories, rows.Err()
}

type RatingRepository struct {
	db *database.Pool
}

func NewRatingRepository(db *database.Pool) *RatingRepository {
	return &RatingRepository{db: db}
}

func (r *RatingRepository) CreateRating(ctx context.Context, rating *model.Rating) error {
	query := `
		INSERT INTO ratings (id, user_id, entity_type, entity_id, rating, title, content, photos, is_verified, is_anonymous, helpful_count, status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)
	`
	_, err := r.db.GetPool().Exec(ctx, query,
		rating.ID, rating.UserID, rating.EntityType, rating.EntityID,
		rating.Rating, rating.Title, rating.Content, rating.Photos,
		rating.IsVerified, rating.IsAnonymous, rating.HelpfulCount, rating.Status,
		rating.CreatedAt, rating.UpdatedAt,
	)
	return err
}

func (r *RatingRepository) GetRatingByID(ctx context.Context, id uuid.UUID) (*model.Rating, error) {
	query := `SELECT id, user_id, entity_type, entity_id, rating, title, content, photos, is_verified, is_anonymous, helpful_count, status, created_at, updated_at FROM ratings WHERE id = $1`
	
	var rating model.Rating
	err := r.db.GetPool().QueryRow(ctx, query, id).Scan(
		&rating.ID, &rating.UserID, &rating.EntityType, &rating.EntityID,
		&rating.Rating, &rating.Title, &rating.Content, &rating.Photos,
		&rating.IsVerified, &rating.IsAnonymous, &rating.HelpfulCount, &rating.Status,
		&rating.CreatedAt, &rating.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &rating, nil
}

func (r *RatingRepository) GetRatingsByEntity(ctx context.Context, entityType string, entityID uuid.UUID, filter model.SearchFilter) ([]*model.Rating, int64, error) {
	query := `SELECT id, user_id, entity_type, entity_id, rating, title, content, photos, is_verified, is_anonymous, helpful_count, status, created_at, updated_at FROM ratings WHERE entity_type = $1 AND entity_id = $2 AND status = 'approved'`
	
	args := []interface{}{entityType, entityID}
	argCount := 2

	if filter.Rating != nil {
		argCount++
		query += fmt.Sprintf(" AND rating >= $%d", argCount)
		args = append(args, *filter.Rating)
	}

	query += " ORDER BY created_at DESC"
	
	argCount++
	query += fmt.Sprintf(" LIMIT $%d", argCount)
	args = append(args, filter.PageSize)

	argCount++
	query += fmt.Sprintf(" OFFSET $%d", argCount)
	args = append(args, (filter.Page-1)*filter.PageSize)

	rows, err := r.db.GetPool().Query(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var ratings []*model.Rating
	for rows.Next() {
		var rating model.Rating
		err := rows.Scan(
			&rating.ID, &rating.UserID, &rating.EntityType, &rating.EntityID,
			&rating.Rating, &rating.Title, &rating.Content, &rating.Photos,
			&rating.IsVerified, &rating.IsAnonymous, &rating.HelpfulCount, &rating.Status,
			&rating.CreatedAt, &rating.UpdatedAt,
		)
		if err != nil {
			return nil, 0, err
		}
		ratings = append(ratings, &rating)
	}

	var total int64
	r.db.GetPool().QueryRow(ctx, `SELECT COUNT(*) FROM ratings WHERE entity_type = $1 AND entity_id = $2 AND status = 'approved'`, entityType, entityID).Scan(&total)

	return ratings, total, rows.Err()
}

func (r *RatingRepository) UpdateRating(ctx context.Context, rating *model.Rating) error {
	rating.UpdatedAt = time.Now()
	query := `UPDATE ratings SET rating = $2, title = $3, content = $4, photos = $4, is_verified = $5, is_anonymous = $6, helpful_count = $6, status = $7, updated_at = $8 WHERE id = $1`
	_, err := r.db.GetPool().Exec(ctx, query, rating.ID, rating.Rating, rating.Title, rating.Content, rating.Photos, rating.IsVerified, rating.IsAnonymous, rating.HelpfulCount, rating.Status, rating.UpdatedAt)
	return err
}

type ImageRepository struct {
	db *database.Pool
}

func NewImageRepository(db *database.Pool) *ImageRepository {
	return &ImageRepository{db: db}
}

func (r *ImageRepository) CreateImage(ctx context.Context, image *model.Image) error {
	query := `INSERT INTO images (id, entity_type, entity_id, url, alt_text, sort_order, is_primary, created_at, updated_at) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`
	_, err := r.db.GetPool().Exec(ctx, query, image.ID, image.EntityType, image.EntityID, image.URL, image.AltText, image.SortOrder, image.IsPrimary, image.CreatedAt, image.UpdatedAt)
	return err
}

func (r *ImageRepository) GetImagesByEntity(ctx context.Context, entityType string, entityID uuid.UUID) ([]*model.Image, error) {
	query := `SELECT id, entity_type, entity_id, url, alt_text, sort_order, is_primary, created_at, updated_at FROM images WHERE entity_type = $1 AND entity_id = $2 ORDER BY sort_order`
	
	rows, err := r.db.GetPool().Query(ctx, query, entityType, entityID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var images []*model.Image
	for rows.Next() {
		var image model.Image
		err := rows.Scan(&image.ID, &image.EntityType, &image.EntityID, &image.URL, &image.AltText, &image.SortOrder, &image.IsPrimary, &image.CreatedAt, &image.UpdatedAt)
		if err != nil {
			return nil, err
		}
		images = append(images, &image)
	}
	return images, rows.Err()
}

func (r *ImageRepository) DeleteImage(ctx context.Context, id uuid.UUID) error {
	query := `DELETE FROM images WHERE id = $1`
	_, err := r.db.GetPool().Exec(ctx, query, id)
	return err
}

// ---------------------------------------------------------------------------
// Extended repositories (menu categories, promotions, experiments,
// inventory reservations, menu versions, autocomplete source).
// ---------------------------------------------------------------------------

// MenuCategoryRepository handles menu_categories CRUD and listing.
type MenuCategoryRepository interface {
	CreateMenuCategory(ctx context.Context, category *model.MenuCategory) error
	GetMenuCategoryByID(ctx context.Context, id uuid.UUID) (*model.MenuCategory, error)
	ListMenuCategoriesByRestaurant(ctx context.Context, filter model.MenuCategoryFilter) ([]*model.MenuCategory, error)
	UpdateMenuCategory(ctx context.Context, category *model.MenuCategory) error
	DeleteMenuCategory(ctx context.Context, id uuid.UUID) error
}

type menuCategoryRepository struct {
	db *database.Pool
}

// NewMenuCategoryRepository constructs a MenuCategoryRepository backed by pgx.
func NewMenuCategoryRepository(db *database.Pool) MenuCategoryRepository {
	return &menuCategoryRepository{db: db}
}

const menuCategoryColumns = `id, restaurant_id, name, description, display_order, is_active, created_at, updated_at`

func (r *menuCategoryRepository) CreateMenuCategory(ctx context.Context, category *model.MenuCategory) error {
	query := `INSERT INTO menu_categories (id, restaurant_id, name, description, display_order, is_active, created_at, updated_at) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`
	_, err := r.db.GetPool().Exec(ctx, query,
		category.ID, category.RestaurantID, category.Name, category.Description,
		category.DisplayOrder, category.IsActive, category.CreatedAt, category.UpdatedAt,
	)
	return err
}

func (r *menuCategoryRepository) GetMenuCategoryByID(ctx context.Context, id uuid.UUID) (*model.MenuCategory, error) {
	query := `SELECT ` + menuCategoryColumns + ` FROM menu_categories WHERE id = $1`
	var category model.MenuCategory
	err := r.db.GetPool().QueryRow(ctx, query, id).Scan(
		&category.ID, &category.RestaurantID, &category.Name, &category.Description,
		&category.DisplayOrder, &category.IsActive, &category.CreatedAt, &category.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &category, nil
}

func (r *menuCategoryRepository) ListMenuCategoriesByRestaurant(ctx context.Context, filter model.MenuCategoryFilter) ([]*model.MenuCategory, error) {
	if filter.Page <= 0 {
		filter.Page = 1
	}
	if filter.PageSize <= 0 {
		filter.PageSize = 100
	}

	query := `SELECT ` + menuCategoryColumns + ` FROM menu_categories WHERE restaurant_id = $1`
	args := []interface{}{filter.RestaurantID}
	argCount := 1

	if filter.IsActive != nil {
		argCount++
		query += fmt.Sprintf(" AND is_active = $%d", argCount)
		args = append(args, *filter.IsActive)
	}

	sortBy := "display_order"
	if filter.SortBy == "name" {
		sortBy = "name"
	}
	sortOrder := "ASC"
	if filter.SortOrder == "desc" {
		sortOrder = "DESC"
	}
	query += fmt.Sprintf(" ORDER BY %s %s, created_at ASC", sortBy, sortOrder)

	argCount++
	query += fmt.Sprintf(" LIMIT $%d", argCount)
	args = append(args, filter.PageSize)
	argCount++
	query += fmt.Sprintf(" OFFSET $%d", argCount)
	args = append(args, (filter.Page-1)*filter.PageSize)

	rows, err := r.db.GetPool().Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var categories []*model.MenuCategory
	for rows.Next() {
		var category model.MenuCategory
		if err := rows.Scan(
			&category.ID, &category.RestaurantID, &category.Name, &category.Description,
			&category.DisplayOrder, &category.IsActive, &category.CreatedAt, &category.UpdatedAt,
		); err != nil {
			return nil, err
		}
		categories = append(categories, &category)
	}
	return categories, rows.Err()
}

func (r *menuCategoryRepository) UpdateMenuCategory(ctx context.Context, category *model.MenuCategory) error {
	query := `UPDATE menu_categories SET name = $2, description = $3, display_order = $4, is_active = $5, updated_at = $6 WHERE id = $1`
	_, err := r.db.GetPool().Exec(ctx, query,
		category.ID, category.Name, category.Description,
		category.DisplayOrder, category.IsActive, category.UpdatedAt,
	)
	return err
}

func (r *menuCategoryRepository) DeleteMenuCategory(ctx context.Context, id uuid.UUID) error {
	_, err := r.db.GetPool().Exec(ctx, `DELETE FROM menu_categories WHERE id = $1`, id)
	return err
}

// PromotionRepository handles promotion campaign persistence and usage counts.
type PromotionRepository interface {
	CreatePromotion(ctx context.Context, promotion *model.RestaurantPromotion) error
	UpdatePromotion(ctx context.Context, promotion *model.RestaurantPromotion) error
	DeletePromotion(ctx context.Context, id uuid.UUID) error
	GetPromotionByID(ctx context.Context, id uuid.UUID) (*model.RestaurantPromotion, error)
	FindActivePromotions(ctx context.Context, now time.Time) ([]*model.RestaurantPromotion, error)
	ListPromotionsByRestaurant(ctx context.Context, restaurantID uuid.UUID) ([]*model.RestaurantPromotion, error)
	CountUsageByCampaign(ctx context.Context, campaignID uuid.UUID) (int, error)
	CountUsageByCampaignAndUser(ctx context.Context, campaignID, userID uuid.UUID) (int, error)
}

type promotionRepository struct {
	db *database.Pool
}

// NewPromotionRepository constructs a PromotionRepository backed by pgx.
func NewPromotionRepository(db *database.Pool) PromotionRepository {
	return &promotionRepository{db: db}
}

const promotionColumns = `id, restaurant_id, name, description, campaign_type, discount_percent, flat_discount_amount, max_discount_amount, min_order_amount, free_delivery, priority, usage_limit, per_user_limit, buy_quantity, get_quantity, get_discount_percent, applicable_menu_item_id, starts_at, ends_at, is_active, created_at, updated_at`

func scanPromotion(row interface{ Scan(...interface{}) error }) (*model.RestaurantPromotion, error) {
	var p model.RestaurantPromotion
	err := row.Scan(
		&p.ID, &p.RestaurantID, &p.Name, &p.Description, &p.CampaignType,
		&p.DiscountPercent, &p.FlatDiscountAmount, &p.MaxDiscountAmount, &p.MinOrderAmount,
		&p.FreeDelivery, &p.Priority, &p.UsageLimit, &p.PerUserLimit,
		&p.BuyQuantity, &p.GetQuantity, &p.GetDiscountPercent, &p.ApplicableMenuItemID,
		&p.StartsAt, &p.EndsAt, &p.IsActive, &p.CreatedAt, &p.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *promotionRepository) CreatePromotion(ctx context.Context, promotion *model.RestaurantPromotion) error {
	query := `INSERT INTO restaurant_promotions (` + promotionColumns + `) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20, $21, $22)`
	_, err := r.db.GetPool().Exec(ctx, query,
		promotion.ID, promotion.RestaurantID, promotion.Name, promotion.Description, promotion.CampaignType,
		promotion.DiscountPercent, promotion.FlatDiscountAmount, promotion.MaxDiscountAmount, promotion.MinOrderAmount,
		promotion.FreeDelivery, promotion.Priority, promotion.UsageLimit, promotion.PerUserLimit,
		promotion.BuyQuantity, promotion.GetQuantity, promotion.GetDiscountPercent, promotion.ApplicableMenuItemID,
		promotion.StartsAt, promotion.EndsAt, promotion.IsActive, promotion.CreatedAt, promotion.UpdatedAt,
	)
	return err
}

func (r *promotionRepository) UpdatePromotion(ctx context.Context, promotion *model.RestaurantPromotion) error {
	query := `UPDATE restaurant_promotions SET restaurant_id = $2, name = $3, description = $4, campaign_type = $5,
		discount_percent = $6, flat_discount_amount = $7, max_discount_amount = $8, min_order_amount = $9,
		free_delivery = $10, priority = $11, usage_limit = $12, per_user_limit = $13, buy_quantity = $14,
		get_quantity = $15, get_discount_percent = $16, applicable_menu_item_id = $17, starts_at = $18,
		ends_at = $19, is_active = $20, updated_at = $21 WHERE id = $1`
	_, err := r.db.GetPool().Exec(ctx, query,
		promotion.ID, promotion.RestaurantID, promotion.Name, promotion.Description, promotion.CampaignType,
		promotion.DiscountPercent, promotion.FlatDiscountAmount, promotion.MaxDiscountAmount, promotion.MinOrderAmount,
		promotion.FreeDelivery, promotion.Priority, promotion.UsageLimit, promotion.PerUserLimit,
		promotion.BuyQuantity, promotion.GetQuantity, promotion.GetDiscountPercent, promotion.ApplicableMenuItemID,
		promotion.StartsAt, promotion.EndsAt, promotion.IsActive, promotion.UpdatedAt,
	)
	return err
}

func (r *promotionRepository) DeletePromotion(ctx context.Context, id uuid.UUID) error {
	_, err := r.db.GetPool().Exec(ctx, `DELETE FROM restaurant_promotions WHERE id = $1`, id)
	return err
}

func (r *promotionRepository) GetPromotionByID(ctx context.Context, id uuid.UUID) (*model.RestaurantPromotion, error) {
	query := `SELECT ` + promotionColumns + ` FROM restaurant_promotions WHERE id = $1`
	return scanPromotion(r.db.GetPool().QueryRow(ctx, query, id))
}

func (r *promotionRepository) FindActivePromotions(ctx context.Context, now time.Time) ([]*model.RestaurantPromotion, error) {
	query := `SELECT ` + promotionColumns + ` FROM restaurant_promotions
		WHERE is_active = true AND starts_at <= $1 AND ends_at >= $1
		ORDER BY priority DESC, created_at ASC`
	rows, err := r.db.GetPool().Query(ctx, query, now)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var promotions []*model.RestaurantPromotion
	for rows.Next() {
		p, err := scanPromotion(rows)
		if err != nil {
			return nil, err
		}
		promotions = append(promotions, p)
	}
	return promotions, rows.Err()
}

func (r *promotionRepository) ListPromotionsByRestaurant(ctx context.Context, restaurantID uuid.UUID) ([]*model.RestaurantPromotion, error) {
	query := `SELECT ` + promotionColumns + ` FROM restaurant_promotions
		WHERE restaurant_id = $1 OR restaurant_id IS NULL
		ORDER BY priority DESC, created_at DESC`
	rows, err := r.db.GetPool().Query(ctx, query, restaurantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var promotions []*model.RestaurantPromotion
	for rows.Next() {
		p, err := scanPromotion(rows)
		if err != nil {
			return nil, err
		}
		promotions = append(promotions, p)
	}
	return promotions, rows.Err()
}

func (r *promotionRepository) CountUsageByCampaign(ctx context.Context, campaignID uuid.UUID) (int, error) {
	var count int
	err := r.db.GetPool().QueryRow(ctx, `SELECT COUNT(*) FROM promotion_usages WHERE campaign_id = $1`, campaignID).Scan(&count)
	return count, err
}

func (r *promotionRepository) CountUsageByCampaignAndUser(ctx context.Context, campaignID, userID uuid.UUID) (int, error) {
	var count int
	err := r.db.GetPool().QueryRow(ctx, `SELECT COUNT(*) FROM promotion_usages WHERE campaign_id = $1 AND user_id = $2`, campaignID, userID).Scan(&count)
	return count, err
}

// ExperimentRepository handles experiment exposure persistence.
type ExperimentRepository interface {
	RecordExposure(ctx context.Context, exposure *model.RestaurantExperiment) error
	GetExposure(ctx context.Context, experimentKey string, userID uuid.UUID) (*model.RestaurantExperiment, error)
	ListExposuresByKey(ctx context.Context, experimentKey string) ([]*model.RestaurantExperiment, error)
}

type experimentRepository struct {
	db *database.Pool
}

// NewExperimentRepository constructs an ExperimentRepository backed by pgx.
func NewExperimentRepository(db *database.Pool) ExperimentRepository {
	return &experimentRepository{db: db}
}

func (r *experimentRepository) RecordExposure(ctx context.Context, exposure *model.RestaurantExperiment) error {
	query := `INSERT INTO restaurant_experiments (id, experiment_key, user_id, variant, bucket, exposed_at)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (experiment_key, user_id) DO UPDATE SET variant = EXCLUDED.variant, bucket = EXCLUDED.bucket`
	_, err := r.db.GetPool().Exec(ctx, query, exposure.ID, exposure.ExperimentKey, exposure.UserID, exposure.Variant, exposure.Bucket, exposure.ExposedAt)
	return err
}

func (r *experimentRepository) GetExposure(ctx context.Context, experimentKey string, userID uuid.UUID) (*model.RestaurantExperiment, error) {
	query := `SELECT id, experiment_key, user_id, variant, bucket, exposed_at FROM restaurant_experiments WHERE experiment_key = $1 AND user_id = $2`
	var e model.RestaurantExperiment
	err := r.db.GetPool().QueryRow(ctx, query, experimentKey, userID).Scan(&e.ID, &e.ExperimentKey, &e.UserID, &e.Variant, &e.Bucket, &e.ExposedAt)
	if err != nil {
		return nil, err
	}
	return &e, nil
}

func (r *experimentRepository) ListExposuresByKey(ctx context.Context, experimentKey string) ([]*model.RestaurantExperiment, error) {
	query := `SELECT id, experiment_key, user_id, variant, bucket, exposed_at FROM restaurant_experiments WHERE experiment_key = $1 ORDER BY exposed_at DESC`
	rows, err := r.db.GetPool().Query(ctx, query, experimentKey)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var exposures []*model.RestaurantExperiment
	for rows.Next() {
		var e model.RestaurantExperiment
		if err := rows.Scan(&e.ID, &e.ExperimentKey, &e.UserID, &e.Variant, &e.Bucket, &e.ExposedAt); err != nil {
			return nil, err
		}
		exposures = append(exposures, &e)
	}
	return exposures, rows.Err()
}

// ReservationRepository handles inventory reservation lifecycle.
type ReservationRepository interface {
	CreateReservation(ctx context.Context, reservation *model.InventoryReservation) error
	GetReservationByID(ctx context.Context, id uuid.UUID) (*model.InventoryReservation, error)
	ListActiveReservationsByMenuItem(ctx context.Context, menuItemID uuid.UUID) ([]*model.InventoryReservation, error)
	ListExpiredReservations(ctx context.Context, now time.Time) ([]*model.InventoryReservation, error)
	MarkReleased(ctx context.Context, id uuid.UUID) error
	MarkExpired(ctx context.Context, id uuid.UUID) error
}

type reservationRepository struct {
	db *database.Pool
}

// NewReservationRepository constructs a ReservationRepository backed by pgx.
func NewReservationRepository(db *database.Pool) ReservationRepository {
	return &reservationRepository{db: db}
}

func (r *reservationRepository) CreateReservation(ctx context.Context, reservation *model.InventoryReservation) error {
	query := `INSERT INTO inventory_reservations (id, menu_item_id, quantity, status, expires_at, created_at, updated_at) VALUES ($1, $2, $3, $4, $5, $6, $7)`
	_, err := r.db.GetPool().Exec(ctx, query, reservation.ID, reservation.MenuItemID, reservation.Quantity, reservation.Status, reservation.ExpiresAt, reservation.CreatedAt, reservation.UpdatedAt)
	return err
}

func (r *reservationRepository) GetReservationByID(ctx context.Context, id uuid.UUID) (*model.InventoryReservation, error) {
	query := `SELECT id, menu_item_id, quantity, status, expires_at, created_at, updated_at FROM inventory_reservations WHERE id = $1`
	var res model.InventoryReservation
	err := r.db.GetPool().QueryRow(ctx, query, id).Scan(&res.ID, &res.MenuItemID, &res.Quantity, &res.Status, &res.ExpiresAt, &res.CreatedAt, &res.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &res, nil
}

func (r *reservationRepository) ListActiveReservationsByMenuItem(ctx context.Context, menuItemID uuid.UUID) ([]*model.InventoryReservation, error) {
	query := `SELECT id, menu_item_id, quantity, status, expires_at, created_at, updated_at FROM inventory_reservations WHERE menu_item_id = $1 AND status = $2 ORDER BY created_at DESC`
	rows, err := r.db.GetPool().Query(ctx, query, menuItemID, model.ReservationStatusActive)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var reservations []*model.InventoryReservation
	for rows.Next() {
		var res model.InventoryReservation
		if err := rows.Scan(&res.ID, &res.MenuItemID, &res.Quantity, &res.Status, &res.ExpiresAt, &res.CreatedAt, &res.UpdatedAt); err != nil {
			return nil, err
		}
		reservations = append(reservations, &res)
	}
	return reservations, rows.Err()
}

func (r *reservationRepository) ListExpiredReservations(ctx context.Context, now time.Time) ([]*model.InventoryReservation, error) {
	query := `SELECT id, menu_item_id, quantity, status, expires_at, created_at, updated_at FROM inventory_reservations
		WHERE status = $1 AND expires_at IS NOT NULL AND expires_at <= $2 ORDER BY expires_at ASC`
	rows, err := r.db.GetPool().Query(ctx, query, model.ReservationStatusActive, now)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var reservations []*model.InventoryReservation
	for rows.Next() {
		var res model.InventoryReservation
		if err := rows.Scan(&res.ID, &res.MenuItemID, &res.Quantity, &res.Status, &res.ExpiresAt, &res.CreatedAt, &res.UpdatedAt); err != nil {
			return nil, err
		}
		reservations = append(reservations, &res)
	}
	return reservations, rows.Err()
}

func (r *reservationRepository) MarkReleased(ctx context.Context, id uuid.UUID) error {
	query := `UPDATE inventory_reservations SET status = $2, updated_at = $3 WHERE id = $1`
	_, err := r.db.GetPool().Exec(ctx, query, id, model.ReservationStatusReleased, time.Now())
	return err
}

func (r *reservationRepository) MarkExpired(ctx context.Context, id uuid.UUID) error {
	query := `UPDATE inventory_reservations SET status = $2, updated_at = $3 WHERE id = $1`
	_, err := r.db.GetPool().Exec(ctx, query, id, model.ReservationStatusExpired, time.Now())
	return err
}

// MenuVersionRepository handles versioned menu snapshots.
type MenuVersionRepository interface {
	CreateMenuVersion(ctx context.Context, version *model.MenuVersion) error
	GetMenuVersionByID(ctx context.Context, id uuid.UUID) (*model.MenuVersion, error)
	ListMenuVersionsByRestaurant(ctx context.Context, restaurantID uuid.UUID) ([]*model.MenuVersion, error)
	GetLatestMenuVersion(ctx context.Context, restaurantID uuid.UUID) (*model.MenuVersion, error)
	UpdateMenuVersion(ctx context.Context, version *model.MenuVersion) error
	DeleteMenuVersion(ctx context.Context, id uuid.UUID) error
}

type menuVersionRepository struct {
	db *database.Pool
}

// NewMenuVersionRepository constructs a MenuVersionRepository backed by pgx.
func NewMenuVersionRepository(db *database.Pool) MenuVersionRepository {
	return &menuVersionRepository{db: db}
}

const menuVersionColumns = `id, restaurant_id, version, label, snapshot_json, status, published_at, created_at`

func scanMenuVersion(row interface{ Scan(...interface{}) error }) (*model.MenuVersion, error) {
	var v model.MenuVersion
	err := row.Scan(&v.ID, &v.RestaurantID, &v.Version, &v.Label, &v.SnapshotJSON, &v.Status, &v.PublishedAt, &v.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &v, nil
}

func (r *menuVersionRepository) CreateMenuVersion(ctx context.Context, version *model.MenuVersion) error {
	query := `INSERT INTO menu_versions (id, restaurant_id, version, label, snapshot_json, status, published_at, created_at) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`
	_, err := r.db.GetPool().Exec(ctx, query, version.ID, version.RestaurantID, version.Version, version.Label, version.SnapshotJSON, version.Status, version.PublishedAt, version.CreatedAt)
	return err
}

func (r *menuVersionRepository) GetMenuVersionByID(ctx context.Context, id uuid.UUID) (*model.MenuVersion, error) {
	query := `SELECT ` + menuVersionColumns + ` FROM menu_versions WHERE id = $1`
	return scanMenuVersion(r.db.GetPool().QueryRow(ctx, query, id))
}

func (r *menuVersionRepository) ListMenuVersionsByRestaurant(ctx context.Context, restaurantID uuid.UUID) ([]*model.MenuVersion, error) {
	query := `SELECT ` + menuVersionColumns + ` FROM menu_versions WHERE restaurant_id = $1 ORDER BY version DESC`
	rows, err := r.db.GetPool().Query(ctx, query, restaurantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var versions []*model.MenuVersion
	for rows.Next() {
		v, err := scanMenuVersion(rows)
		if err != nil {
			return nil, err
		}
		versions = append(versions, v)
	}
	return versions, rows.Err()
}

func (r *menuVersionRepository) GetLatestMenuVersion(ctx context.Context, restaurantID uuid.UUID) (*model.MenuVersion, error) {
	query := `SELECT ` + menuVersionColumns + ` FROM menu_versions WHERE restaurant_id = $1 ORDER BY version DESC LIMIT 1`
	return scanMenuVersion(r.db.GetPool().QueryRow(ctx, query, restaurantID))
}

func (r *menuVersionRepository) UpdateMenuVersion(ctx context.Context, version *model.MenuVersion) error {
	query := `UPDATE menu_versions SET label = $2, snapshot_json = $3, status = $4, published_at = $5 WHERE id = $1`
	_, err := r.db.GetPool().Exec(ctx, query, version.ID, version.Label, version.SnapshotJSON, version.Status, version.PublishedAt)
	return err
}

func (r *menuVersionRepository) DeleteMenuVersion(ctx context.Context, id uuid.UUID) error {
	_, err := r.db.GetPool().Exec(ctx, `DELETE FROM menu_versions WHERE id = $1`, id)
	return err
}

// ListAllMenuItemNames returns every menu item name, used to warm the
// autocomplete index.
func (r *MenuItemRepository) ListAllMenuItemNames(ctx context.Context) ([]string, error) {
	rows, err := r.db.GetPool().Query(ctx, `SELECT name FROM menu_items WHERE is_active = true`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var names []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, err
		}
		names = append(names, name)
	}
	return names, rows.Err()
}

// ListActiveRestaurantsForFeed returns active restaurants projected as feed
// items (id, name, address, image_url, rating, review_count, is_open).
func (r *RestaurantRepository) ListActiveRestaurantsForFeed(ctx context.Context) ([]*model.FeedItem, error) {
	query := `SELECT id, name, address, image_url, rating, review_count, is_open FROM restaurants WHERE is_active = true ORDER BY created_at DESC`
	rows, err := r.db.GetPool().Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []*model.FeedItem
	for rows.Next() {
		var item model.FeedItem
		if err := rows.Scan(&item.ID, &item.Name, &item.Address, &item.ImageURL, &item.Rating, &item.ReviewCount, &item.IsOpen); err != nil {
			return nil, err
		}
		items = append(items, &item)
	}
	return items, rows.Err()
}

// ---------------------------------------------------------------------------
// Review repository
// ---------------------------------------------------------------------------

// ReviewRepository handles review operations
type ReviewRepository struct {
	db *database.Pool
}

func NewReviewRepository(db *database.Pool) *ReviewRepository {
	return &ReviewRepository{db: db}
}

func (r *ReviewRepository) CreateReview(ctx context.Context, review *model.Review) error {
	query := `
		INSERT INTO reviews (id, restaurant_id, customer_id, rating, comment, food_rating, delivery_rating, images, status, owner_response, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
	`
	_, err := r.db.GetPool().Exec(ctx, query,
		review.ID, review.RestaurantID, review.CustomerID,
		review.Rating, review.Comment, review.FoodRating, review.DeliveryRating,
		review.Images, review.Status, review.OwnerResponse,
		review.CreatedAt, review.UpdatedAt,
	)
	return err
}

func (r *ReviewRepository) GetReviewByID(ctx context.Context, id uuid.UUID) (*model.Review, error) {
	query := `SELECT id, restaurant_id, customer_id, rating, comment, food_rating, delivery_rating, images, status, owner_response, created_at, updated_at FROM reviews WHERE id = $1`
	
	var review model.Review
	err := r.db.GetPool().QueryRow(ctx, query, id).Scan(
		&review.ID, &review.RestaurantID, &review.CustomerID,
		&review.Rating, &review.Comment, &review.FoodRating, &review.DeliveryRating,
		&review.Images, &review.Status, &review.OwnerResponse,
		&review.CreatedAt, &review.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &review, nil
}

func (r *ReviewRepository) UpdateReview(ctx context.Context, review *model.Review) error {
	review.UpdatedAt = time.Now()
	query := `UPDATE reviews SET rating = $2, comment = $3, food_rating = $4, delivery_rating = $5, images = $6, status = $7, owner_response = $8, updated_at = $9 WHERE id = $1`
	_, err := r.db.GetPool().Exec(ctx, query,
		review.ID, review.Rating, review.Comment, review.FoodRating, review.DeliveryRating,
		review.Images, review.Status, review.OwnerResponse, review.UpdatedAt,
	)
	return err
}

func (r *ReviewRepository) DeleteReview(ctx context.Context, id uuid.UUID) error {
	query := `DELETE FROM reviews WHERE id = $1`
	_, err := r.db.GetPool().Exec(ctx, query, id)
	return err
}

func (r *ReviewRepository) ListReviewsByRestaurant(ctx context.Context, filter model.ReviewFilter) ([]*model.Review, int64, error) {
	if filter.Page <= 0 {
		filter.Page = 1
	}
	if filter.PageSize <= 0 {
		filter.PageSize = 20
	}

	query := `SELECT id, restaurant_id, customer_id, rating, comment, food_rating, delivery_rating, images, status, owner_response, created_at, updated_at FROM reviews WHERE restaurant_id = $1`
	args := []interface{}{filter.RestaurantID}
	argCount := 1

	if filter.Status != nil {
		argCount++
		query += fmt.Sprintf(" AND status = $%d", argCount)
		args = append(args, *filter.Status)
	}

	if filter.CustomerID != nil {
		argCount++
		query += fmt.Sprintf(" AND customer_id = $%d", argCount)
		args = append(args, *filter.CustomerID)
	}

	sortBy := "created_at"
	if filter.SortBy == "rating" {
		sortBy = "rating"
	}
	sortOrder := "DESC"
	if filter.SortOrder == "asc" {
		sortOrder = "ASC"
	}
	query += fmt.Sprintf(" ORDER BY %s %s", sortBy, sortOrder)

	argCount++
	query += fmt.Sprintf(" LIMIT $%d", argCount)
	args = append(args, filter.PageSize)

	argCount++
	query += fmt.Sprintf(" OFFSET $%d", argCount)
	args = append(args, (filter.Page-1)*filter.PageSize)

	rows, err := r.db.GetPool().Query(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var reviews []*model.Review
	for rows.Next() {
		var review model.Review
		err := rows.Scan(
			&review.ID, &review.RestaurantID, &review.CustomerID,
			&review.Rating, &review.Comment, &review.FoodRating, &review.DeliveryRating,
			&review.Images, &review.Status, &review.OwnerResponse,
			&review.CreatedAt, &review.UpdatedAt,
		)
		if err != nil {
			return nil, 0, err
		}
		reviews = append(reviews, &review)
	}

	var total int64
	countQuery := `SELECT COUNT(*) FROM reviews WHERE restaurant_id = $1`
	countArgs := []interface{}{filter.RestaurantID}
	if filter.Status != nil {
		countQuery += ` AND status = $2`
		countArgs = append(countArgs, *filter.Status)
	}
	if filter.CustomerID != nil {
		countQuery += fmt.Sprintf(" AND customer_id = $%d", len(countArgs)+1)
		countArgs = append(countArgs, *filter.CustomerID)
	}
	r.db.GetPool().QueryRow(ctx, countQuery, countArgs...).Scan(&total)

	return reviews, total, rows.Err()
}

func (r *ReviewRepository) ListReviewsByCustomer(ctx context.Context, customerID uuid.UUID, page, pageSize int) ([]*model.Review, int64, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}

	query := `SELECT id, restaurant_id, customer_id, rating, comment, food_rating, delivery_rating, images, status, owner_response, created_at, updated_at FROM reviews WHERE customer_id = $1 ORDER BY created_at DESC`
	args := []interface{}{customerID}
	argCount := 1

	argCount++
	query += fmt.Sprintf(" LIMIT $%d", argCount)
	args = append(args, pageSize)

	argCount++
	query += fmt.Sprintf(" OFFSET $%d", argCount)
	args = append(args, (page-1)*pageSize)

	rows, err := r.db.GetPool().Query(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var reviews []*model.Review
	for rows.Next() {
		var review model.Review
		err := rows.Scan(
			&review.ID, &review.RestaurantID, &review.CustomerID,
			&review.Rating, &review.Comment, &review.FoodRating, &review.DeliveryRating,
			&review.Images, &review.Status, &review.OwnerResponse,
			&review.CreatedAt, &review.UpdatedAt,
		)
		if err != nil {
			return nil, 0, err
		}
		reviews = append(reviews, &review)
	}

	var total int64
	r.db.GetPool().QueryRow(ctx, `SELECT COUNT(*) FROM reviews WHERE customer_id = $1`, customerID).Scan(&total)

	return reviews, total, rows.Err()
}

// ---------------------------------------------------------------------------
// PromoBanner repository
// ---------------------------------------------------------------------------

// PromoBannerRepository handles promo banner operations
type PromoBannerRepository struct {
	db *database.Pool
}

func NewPromoBannerRepository(db *database.Pool) *PromoBannerRepository {
	return &PromoBannerRepository{db: db}
}

func (r *PromoBannerRepository) CreatePromoBanner(ctx context.Context, banner *model.PromoBanner) error {
	query := `INSERT INTO promo_banners (id, title, image_url, campaign_id, is_active, created_at, updated_at) VALUES ($1, $2, $3, $4, $5, $6, $7)`
	_, err := r.db.GetPool().Exec(ctx, query, banner.ID, banner.Title, banner.ImageURL, banner.CampaignID, banner.IsActive, banner.CreatedAt, banner.UpdatedAt)
	return err
}

func (r *PromoBannerRepository) GetPromoBannerByID(ctx context.Context, id uuid.UUID) (*model.PromoBanner, error) {
	query := `SELECT id, title, image_url, campaign_id, is_active, created_at, updated_at FROM promo_banners WHERE id = $1`
	
	var banner model.PromoBanner
	err := r.db.GetPool().QueryRow(ctx, query, id).Scan(&banner.ID, &banner.Title, &banner.ImageURL, &banner.CampaignID, &banner.IsActive, &banner.CreatedAt, &banner.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &banner, nil
}

func (r *PromoBannerRepository) ListActivePromoBanners(ctx context.Context) ([]*model.PromoBanner, error) {
	query := `SELECT id, title, image_url, campaign_id, is_active, created_at, updated_at FROM promo_banners WHERE is_active = true ORDER BY created_at DESC`
	
	rows, err := r.db.GetPool().Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var banners []*model.PromoBanner
	for rows.Next() {
		var banner model.PromoBanner
		err := rows.Scan(&banner.ID, &banner.Title, &banner.ImageURL, &banner.CampaignID, &banner.IsActive, &banner.CreatedAt, &banner.UpdatedAt)
		if err != nil {
			return nil, err
		}
		banners = append(banners, &banner)
	}
	return banners, rows.Err()
}

func (r *PromoBannerRepository) UpdatePromoBanner(ctx context.Context, banner *model.PromoBanner) error {
	banner.UpdatedAt = time.Now()
	query := `UPDATE promo_banners SET title = $2, image_url = $3, campaign_id = $4, is_active = $5, updated_at = $6 WHERE id = $1`
	_, err := r.db.GetPool().Exec(ctx, query, banner.ID, banner.Title, banner.ImageURL, banner.CampaignID, banner.IsActive, banner.UpdatedAt)
	return err
}

func (r *PromoBannerRepository) DeletePromoBanner(ctx context.Context, id uuid.UUID) error {
	query := `DELETE FROM promo_banners WHERE id = $1`
	_, err := r.db.GetPool().Exec(ctx, query, id)
	return err
}

// ---------------------------------------------------------------------------
// Search repository (PostgreSQL-based)
// ---------------------------------------------------------------------------

// SearchRepository handles unified search across restaurants and menu items
type SearchRepository struct {
	db *database.Pool
}

func NewSearchRepository(db *database.Pool) *SearchRepository {
	return &SearchRepository{db: db}
}

// escapeLike escapes LIKE metacharacters (%, _, \) to prevent pattern injection.
func escapeLike(raw string) string {
	raw = strings.ReplaceAll(raw, "\\", "\\\\")
	raw = strings.ReplaceAll(raw, "%", "\\%")
	raw = strings.ReplaceAll(raw, "_", "\\_")
	return strings.ToLower(raw)
}

func (r *SearchRepository) UnifiedSearch(ctx context.Context, keyword string, limit int) (*model.UnifiedSearchResponse, error) {
	if keyword == "" {
		return &model.UnifiedSearchResponse{
			Restaurants:     []*model.RestaurantSearchResult{},
			MenuItems:       []*model.MenuItemSearchResult{},
			RestaurantCount: 0,
			MenuItemCount:   0,
		}, nil
	}

	if limit <= 0 {
		limit = 50
	}

	searchTerm := escapeLike(keyword)
	likePattern := "%" + searchTerm + "%"

	// Search restaurants
	restaurantQuery := `
		SELECT id, name, description, image_url, is_open, is_active, rating, review_count, cuisines, 0.0 as distance_km
		FROM restaurants
		WHERE is_active = true AND (name ILIKE $1 OR description ILIKE $1 OR cuisines @> $2)
		LIMIT $3
	`
	
	rows, err := r.db.GetPool().Query(ctx, restaurantQuery, likePattern, []string{strings.ToLower(keyword)}, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var restaurants []*model.RestaurantSearchResult
	for rows.Next() {
		var rst model.RestaurantSearchResult
		var cuisines []string
		err := rows.Scan(
			&rst.ID, &rst.Name, &rst.Description, &rst.ImageURL, &rst.IsOpen, &rst.IsActive,
			&rst.AverageRating, &rst.TotalReviews, &cuisines, &rst.DistanceKm,
		)
		if err != nil {
			return nil, err
		}
		if len(cuisines) > 0 {
			rst.CuisineSummary = strings.Join(cuisines, ", ")
		}
		restaurants = append(restaurants, &rst)
	}

	// Search menu items
	menuQuery := `
		SELECT mi.id, mi.name, mi.description, mi.price, mi.original_price, mi.image_url,
		       mi.is_available, mi.is_veg, 0 as preparation_time, false as bestseller,
		       r.name as restaurant_name, 0.0 as restaurant_distance_km,
		       c.name as category_name
		FROM menu_items mi
		JOIN restaurants r ON mi.restaurant_id = r.id
		LEFT JOIN categories c ON mi.category_id = c.id
		WHERE mi.is_active = true AND r.is_active = true AND (mi.name ILIKE $1 OR mi.description ILIKE $1)
		LIMIT $2
	`
	
	rows, err = r.db.GetPool().Query(ctx, menuQuery, likePattern, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var menuItems []*model.MenuItemSearchResult
	for rows.Next() {
		var mit model.MenuItemSearchResult
		var originalPrice decimal.Decimal
		err := rows.Scan(
			&mit.ID, &mit.Name, &mit.Description, &mit.Price, &originalPrice, &mit.ImageURL,
			&mit.Available, &mit.IsVeg, &mit.PreparationTime, &mit.Bestseller,
			&mit.RestaurantName, &mit.RestaurantDistanceKm, &mit.CategoryName,
		)
		if err != nil {
			return nil, err
		}
		mit.OriginalPrice = originalPrice
		mit.FoodType = "VEG"
		if !mit.IsVeg {
			mit.FoodType = "NON_VEG"
		}
		menuItems = append(menuItems, &mit)
	}

	return &model.UnifiedSearchResponse{
		Restaurants:     restaurants,
		MenuItems:       menuItems,
		RestaurantCount: len(restaurants),
		MenuItemCount:   len(menuItems),
	}, nil
}

func (r *SearchRepository) Suggest(ctx context.Context, prefix string, limit int) ([]model.SearchSuggestion, error) {
	if prefix == "" {
		return []model.SearchSuggestion{}, nil
	}
	if limit <= 0 {
		limit = 8
	}
	if limit > 50 {
		limit = 50
	}

	searchTerm := escapeLike(prefix)
	likePattern := searchTerm + "%"

	var suggestions []model.SearchSuggestion

	// Restaurant name prefix search
	restaurantQuery := `SELECT name FROM restaurants WHERE is_active = true AND name ILIKE $1 ORDER BY rating DESC LIMIT $2`
	rows, err := r.db.GetPool().Query(ctx, restaurantQuery, likePattern, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, err
		}
		suggestions = append(suggestions, model.SearchSuggestion{Text: name, Type: "RESTAURANT"})
		if len(suggestions) >= limit {
			return suggestions, nil
		}
	}

	// Menu item name prefix search for remaining slots
	remaining := limit - len(suggestions)
	if remaining > 0 {
		menuQuery := `SELECT name FROM menu_items WHERE is_active = true AND name ILIKE $1 ORDER BY sort_order LIMIT $2`
		rows, err = r.db.GetPool().Query(ctx, menuQuery, likePattern, remaining)
		if err != nil {
			return nil, err
		}
		defer rows.Close()

		for rows.Next() {
			var name string
			if err := rows.Scan(&name); err != nil {
				return nil, err
			}
			suggestions = append(suggestions, model.SearchSuggestion{Text: name, Type: "MENU_ITEM"})
		}
	}

	return suggestions, nil
}
// ============================================================================
// Extended Catalog Repository (pricing, alerts, tenants, bulk)
// ============================================================================

type ExtendedRepository struct{ db *database.Pool }

func NewExtendedRepository(db *database.Pool) *ExtendedRepository { return &ExtendedRepository{db: db} }

func (r *ExtendedRepository) CreatePricingRule(ctx context.Context, p *model.DynamicPricingRule) error {
	q := `INSERT INTO dynamic_pricing_rules (id, restaurant_id, name, multiplier, is_active, created_at, updated_at) VALUES ($1,$2,$3,$4,$5,$6,$7)`
	_, err := r.db.GetPool().Exec(ctx, q, p.ID, p.RestaurantID, p.Name, p.Multiplier, p.IsActive, p.CreatedAt, p.UpdatedAt)
	return err
}

func (r *ExtendedRepository) ListPricingRules(ctx context.Context, restaurantID uuid.UUID) ([]*model.DynamicPricingRule, error) {
	q := `SELECT id, restaurant_id, name, multiplier, is_active, created_at, updated_at FROM dynamic_pricing_rules WHERE restaurant_id=$1 AND is_active=true`
	rows, err := r.db.GetPool().Query(ctx, q, restaurantID)
	if err != nil { return nil, err }
	defer rows.Close()
	var out []*model.DynamicPricingRule
	for rows.Next() {
		var p model.DynamicPricingRule
		if err := rows.Scan(&p.ID, &p.RestaurantID, &p.Name, &p.Multiplier, &p.IsActive, &p.CreatedAt, &p.UpdatedAt); err != nil { return nil, err }
		out = append(out, &p)
	}
	return out, rows.Err()
}

func (r *ExtendedRepository) DeletePricingRule(ctx context.Context, id uuid.UUID) error {
	_, err := r.db.GetPool().Exec(ctx, `DELETE FROM dynamic_pricing_rules WHERE id=$1`, id)
	return err
}

func (r *ExtendedRepository) CreateInventoryAlert(ctx context.Context, a *model.InventoryAlert) error {
	q := `INSERT INTO inventory_alerts (id, menu_item_id, current_stock, threshold, acknowledged, created_at) VALUES ($1,$2,$3,$4,$5,$6)`
	_, err := r.db.GetPool().Exec(ctx, q, a.ID, a.MenuItemID, a.CurrentStock, a.Threshold, a.Acknowledged, a.CreatedAt)
	return err
}

func (r *ExtendedRepository) ListInventoryAlerts(ctx context.Context, menuItemID uuid.UUID) ([]*model.InventoryAlert, error) {
	q := `SELECT id, menu_item_id, current_stock, threshold, acknowledged, created_at FROM inventory_alerts WHERE menu_item_id=$1 ORDER BY created_at DESC`
	rows, err := r.db.GetPool().Query(ctx, q, menuItemID)
	if err != nil { return nil, err }
	defer rows.Close()
	var out []*model.InventoryAlert
	for rows.Next() {
		var a model.InventoryAlert
		if err := rows.Scan(&a.ID, &a.MenuItemID, &a.CurrentStock, &a.Threshold, &a.Acknowledged, &a.CreatedAt); err != nil { return nil, err }
		out = append(out, &a)
	}
	return out, rows.Err()
}

func (r *ExtendedRepository) CreateTenant(ctx context.Context, t *model.Tenant) error {
	q := `INSERT INTO tenants (id, name, slug, is_active, created_at, updated_at) VALUES ($1,$2,$3,$4,$5,$6)`
	_, err := r.db.GetPool().Exec(ctx, q, t.ID, t.Name, t.Slug, t.IsActive, t.CreatedAt, t.UpdatedAt)
	return err
}

func (r *ExtendedRepository) ListTenants(ctx context.Context) ([]*model.Tenant, error) {
	rows, err := r.db.GetPool().Query(ctx, `SELECT id, name, slug, is_active, created_at, updated_at FROM tenants ORDER BY created_at DESC`)
	if err != nil { return nil, err }
	defer rows.Close()
	var out []*model.Tenant
	for rows.Next() {
		var t model.Tenant
		if err := rows.Scan(&t.ID, &t.Name, &t.Slug, &t.IsActive, &t.CreatedAt, &t.UpdatedAt); err != nil { return nil, err }
		out = append(out, &t)
	}
	return out, rows.Err()
}

func (r *ExtendedRepository) UpdateTenant(ctx context.Context, t *model.Tenant) error {
	_, err := r.db.GetPool().Exec(ctx, `UPDATE tenants SET name=$2, slug=$3, is_active=$4, updated_at=$5 WHERE id=$1`, t.ID, t.Name, t.Slug, t.IsActive, time.Now())
	return err
}

func (r *ExtendedRepository) DeleteTenant(ctx context.Context, id uuid.UUID) error {
	_, err := r.db.GetPool().Exec(ctx, `DELETE FROM tenants WHERE id=$1`, id)
	return err
}

func (r *ExtendedRepository) BulkUpsertMenuItems(ctx context.Context, restaurantID uuid.UUID, items []model.BulkMenuItem) error {
	for _, it := range items {
		_, err := r.db.GetPool().Exec(ctx, `INSERT INTO menu_items (id, restaurant_id, name, price, is_available, created_at, updated_at) VALUES ($1,$2,$3,$4,$5,NOW(),NOW()) ON CONFLICT (id) DO UPDATE SET name=$3, price=$4, is_available=$5`,
			uuid.New(), restaurantID, it.Name, it.Price, it.Available)
		if err != nil { return err }
	}
	return nil
}
