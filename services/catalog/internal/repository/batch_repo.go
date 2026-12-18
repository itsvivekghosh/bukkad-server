package repository

import (
	"context"
	"fmt"
	"strings"

	"github.com/bhukkad/catalog/internal/model"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// BatchRepository provides batch operations for catalog entities
type BatchRepository struct {
	db *pgxpool.Pool
}

func NewBatchRepository(db *pgxpool.Pool) *BatchRepository {
	return &BatchRepository{db: db}
}

// GetRestaurantsByIDs retrieves multiple restaurants efficiently
func (r *BatchRepository) GetRestaurantsByIDs(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]*model.Restaurant, error) {
	if len(ids) == 0 {
		return map[uuid.UUID]*model.Restaurant{}, nil
	}
	
	placeholders := make([]string, len(ids))
	args := make([]interface{}, len(ids))
	for i, id := range ids {
		placeholders[i] = fmt.Sprintf("$%d", i+1)
		args[i] = id
	}
	
	query := fmt.Sprintf(`
		SELECT id, name, description, address, phone, 
		       rating, image_url, is_active, is_open, created_at, updated_at
		FROM restaurants WHERE id IN (%s)
	`, strings.Join(placeholders, ","))
	
	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	
	result := make(map[uuid.UUID]*model.Restaurant)
	for rows.Next() {
		var rest model.Restaurant
		rows.Scan(&rest.ID, &rest.Name, &rest.Description, 
		    &rest.Address, &rest.Phone, &rest.Rating, &rest.ImageURL,
		    &rest.IsActive, &rest.IsOpen, &rest.CreatedAt, &rest.UpdatedAt)
		result[rest.ID] = &rest
	}
	return result, rows.Err()
}

// GetMenuItemsByRestaurantIDs retrieves menu items for multiple restaurants
func (r *BatchRepository) GetMenuItemsByRestaurantIDs(ctx context.Context, restaurantIDs []uuid.UUID) (map[uuid.UUID][]*model.MenuItem, error) {
	if len(restaurantIDs) == 0 {
		return map[uuid.UUID][]*model.MenuItem{}, nil
	}
	
	placeholders := make([]string, len(restaurantIDs))
	args := make([]interface{}, len(restaurantIDs))
	for i, id := range restaurantIDs {
		placeholders[i] = fmt.Sprintf("$%d", i+1)
		args[i] = id
	}
	
	query := fmt.Sprintf(`
		SELECT mi.id, mi.restaurant_id, mi.name, mi.description, 
		       mi.price, mi.category_id, mi.image_url, mi.is_available,
		       mi.created_at, mi.updated_at
		FROM menu_items mi
		WHERE mi.restaurant_id IN (%s)
		ORDER BY mi.restaurant_id, mi.display_order
	`, strings.Join(placeholders, ","))
	
	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	
	result := make(map[uuid.UUID][]*model.MenuItem)
	for rows.Next() {
		var mi model.MenuItem
		var restaurantID uuid.UUID
		rows.Scan(&mi.ID, &restaurantID, &mi.Name, &mi.Description,
		    &mi.Price, &mi.CategoryID, &mi.ImageURL, &mi.IsAvailable,
		    &mi.CreatedAt, &mi.UpdatedAt)
		result[restaurantID] = append(result[restaurantID], &mi)
	}
	return result, rows.Err()
}

// GetRestaurantWithMenu loads a restaurant with its complete menu in a single query
func (r *BatchRepository) GetRestaurantWithMenu(ctx context.Context, id uuid.UUID) (*RestaurantWithMenu, error) {
	query := `
		SELECT 
		    r.id, r.name, r.description, r.address, r.phone,
		    r.rating, r.image_url, r.is_active, r.is_open, r.created_at, r.updated_at,
		    json_agg(DISTINCT jsonb_build_object(
		        'id', mi.id, 'name', mi.name, 'price', mi.price,
		        'category', jsonb_build_object('id', c.id, 'name', c.name)
		    )) FILTER (WHERE mi.id IS NOT NULL) as menu
		FROM restaurants r
		LEFT JOIN menu_items mi ON mi.restaurant_id = r.id
		LEFT JOIN categories c ON c.id = mi.category_id
		WHERE r.id = $1
		GROUP BY r.id
	`
	
	var result RestaurantWithMenu
	err := r.db.QueryRow(ctx, query, id).Scan(
	    &result.Restaurant.ID, &result.Restaurant.Name, &result.Restaurant.Description,
	    &result.Restaurant.Address, &result.Restaurant.Phone, &result.Restaurant.Rating,
	    &result.Restaurant.ImageURL, &result.Restaurant.IsActive, &result.Restaurant.IsOpen,
	    &result.Restaurant.CreatedAt, &result.Restaurant.UpdatedAt,
	    &result.Menu,
	)
	return &result, err
}

type RestaurantWithMenu struct {
	Restaurant *model.Restaurant `json:"restaurant"`
	Menu       []model.MenuItem  `json:"menu"`
}

// GetCategoriesByRestaurantIDs retrieves categories for multiple restaurants efficiently
func (r *BatchRepository) GetCategoriesByRestaurantIDs(ctx context.Context, restaurantIDs []uuid.UUID) (map[uuid.UUID][]*model.Category, error) {
	if len(restaurantIDs) == 0 {
		return map[uuid.UUID][]*model.Category{}, nil
	}
	
	placeholders := make([]string, len(restaurantIDs))
	args := make([]interface{}, len(restaurantIDs))
	for i, id := range restaurantIDs {
		placeholders[i] = fmt.Sprintf("$%d", i+1)
		args[i] = id
	}
	
	query := fmt.Sprintf(`
		SELECT c.id, c.restaurant_id, c.name, c.description, c.image_url, c.display_order, c.is_active, c.created_at, c.updated_at
		FROM categories c
		WHERE c.restaurant_id IN (%s)
		ORDER BY c.restaurant_id, c.display_order
	`, strings.Join(placeholders, ","))
	
	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	
	result := make(map[uuid.UUID][]*model.Category)
	for rows.Next() {
		var cat model.Category
		var restaurantID uuid.UUID
		rows.Scan(&cat.ID, &restaurantID, &cat.Name, &cat.Description,
		    &cat.ImageURL, &cat.SortOrder, &cat.IsActive,
		    &cat.CreatedAt, &cat.UpdatedAt)
		result[restaurantID] = append(result[restaurantID], &cat)
	}
	return result, rows.Err()
}

// GetMenuItemsByIDs retrieves multiple menu items by their IDs in a single query
func (r *BatchRepository) GetMenuItemsByIDs(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]*model.MenuItem, error) {
	if len(ids) == 0 {
		return map[uuid.UUID]*model.MenuItem{}, nil
	}
	
	placeholders := make([]string, len(ids))
	args := make([]interface{}, len(ids))
	for i, id := range ids {
		placeholders[i] = fmt.Sprintf("$%d", i+1)
		args[i] = id
	}
	
	query := fmt.Sprintf(`
		SELECT id, restaurant_id, name, description, price, 
		       category_id, image_url, is_available, created_at, updated_at
		FROM menu_items WHERE id IN (%s)
	`, strings.Join(placeholders, ","))
	
	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	
	result := make(map[uuid.UUID]*model.MenuItem, len(ids))
	for rows.Next() {
		var mi model.MenuItem
		var restaurantID uuid.UUID
		rows.Scan(&mi.ID, &restaurantID, &mi.Name, &mi.Description,
		    &mi.Price, &mi.CategoryID, &mi.ImageURL, &mi.IsAvailable,
		    &mi.CreatedAt, &mi.UpdatedAt)
		result[mi.ID] = &mi
	}
	return result, rows.Err()
}
