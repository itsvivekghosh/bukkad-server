package repository

import (
	"context"
	"fmt"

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
		UPDATE restaurants SET name = $2, description = $3, address = $4, city = $5, state = $6,
			pincode = $7, latitude = $8, longitude = $9, phone = $10, email = $11,
			image_url = $12, is_active = $13, is_open = $14, rating = $15, review_count = $16,
			min_order = $17, delivery_fee = $18, delivery_time = $19, cuisines = $20,
			tags = $21, opening_hours = $22, updated_at = $23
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

// ListActiveRestaurantsForFeed returns active restaurants projected as feed items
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