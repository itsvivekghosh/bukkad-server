package repository

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/bhukkad/catalog/internal/infrastructure/database"
	"github.com/bhukkad/catalog/internal/model"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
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
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20, $21, $22, $23, $24)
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
	err := r.db.PoolForContext(ctx).QueryRow(ctx, query, id).Scan(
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
		query += fmt.Sprintf(" AND (search_vector @@ plainto_tsquery('english'::regconfig, $%d::text) OR name ILIKE $%d)", argCount, argCount+1)
		args = append(args, filter.Query, "%"+filter.Query+"%")
		argCount++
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

	rows, err := r.db.PoolForContext(ctx).Query(ctx, query, args...)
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
	r.db.PoolForContext(ctx).QueryRow(ctx, `SELECT COUNT(*) FROM restaurants WHERE is_active = true`).Scan(&total)

	return restaurants, total, rows.Err()
}

// ListActiveRestaurantsForFeed returns active restaurants projected as feed items
func (r *RestaurantRepository) ListActiveRestaurantsForFeed(ctx context.Context) ([]*model.FeedItem, error) {
	query := `SELECT id, name, address, image_url, rating, review_count, is_open FROM restaurants WHERE is_active = true ORDER BY created_at DESC`
	rows, err := r.db.PoolForContext(ctx).Query(ctx, query)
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

// ListRestaurantsByOwnerText returns restaurants whose owner_id matches the given text form.
func (r *RestaurantRepository) ListRestaurantsByOwnerText(ctx context.Context, ownerID string) ([]*model.Restaurant, error) {
	query := `SELECT id, name, description, address, city, state, pincode, latitude, longitude, phone, email, image_url, is_active, is_open, rating, review_count, min_order, delivery_fee, delivery_time, cuisines, tags, opening_hours, owner_id, busy_mode, busy_until, created_at, updated_at FROM restaurants WHERE owner_id::text = $1 ORDER BY created_at DESC`
	rows, err := r.db.PoolForContext(ctx).Query(ctx, query, ownerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var restaurants []*model.Restaurant
	for rows.Next() {
		var rest model.Restaurant
		var owner sql.NullInt64
		if err := rows.Scan(&rest.ID, &rest.Name, &rest.Description, &rest.Address, &rest.City, &rest.State, &rest.Pincode, &rest.Latitude, &rest.Longitude, &rest.Phone, &rest.Email, &rest.ImageURL, &rest.IsActive, &rest.IsOpen, &rest.Rating, &rest.ReviewCount, &rest.MinOrder, &rest.DeliveryFee, &rest.DeliveryTime, &rest.Cuisines, &rest.Tags, &rest.OpeningHours, &owner, &rest.BusyMode, &rest.BusyUntil, &rest.CreatedAt, &rest.UpdatedAt); err != nil {
			return nil, err
		}
		if owner.Valid {
			v := owner.Int64
			rest.OwnerID = &v
		}
		restaurants = append(restaurants, &rest)
	}
	return restaurants, rows.Err()
}

// SetRestaurantBusyMode updates busy_mode/busy_until for a restaurant.
func (r *RestaurantRepository) SetRestaurantBusyMode(ctx context.Context, id uuid.UUID, busy bool, until *time.Time) error {
	_, err := r.db.GetPool().Exec(ctx, `UPDATE restaurants SET busy_mode = $2, busy_until = $3, updated_at = NOW() WHERE id = $1`, id, busy, until)
	return err
}

// UpdateRestaurantCommission sets the commission rate percentage for a restaurant.
func (r *RestaurantRepository) UpdateRestaurantCommission(ctx context.Context, id uuid.UUID, rate float64) error {
	tag, err := r.db.GetPool().Exec(ctx, `UPDATE restaurants SET commission_rate = $2, updated_at = NOW() WHERE id = $1`, id, rate)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return nil
}

// GetOwnerOrderStats aggregates commerce orders for a restaurant over the
// last N days. Commerce orders key restaurants by BIGINT while catalog
// restaurants are UUIDs, so the match is on the textual form (returns
// zeros when no numeric-keyed orders exist for this restaurant).
func (r *RestaurantRepository) GetOwnerOrderStats(ctx context.Context, restaurantID uuid.UUID, days int) (totalOrders int64, totalRevenue float64, avgOrderValue float64, err error) {
	query := `SELECT COUNT(*), COALESCE(SUM(total_amount), 0), COALESCE(AVG(total_amount), 0)
		FROM orders
		WHERE (restaurant_uuid::text = $1 OR restaurant_id::text = $1) AND created_at >= NOW() - MAKE_INTERVAL(days => $2)`
	err = r.db.PoolForContext(ctx).QueryRow(ctx, query, restaurantID.String(), days).Scan(&totalOrders, &totalRevenue, &avgOrderValue)
	return totalOrders, totalRevenue, avgOrderValue, err
}

// ListOwnerSettlements returns a page of restaurant settlements.
func (r *RestaurantRepository) ListOwnerSettlements(ctx context.Context, restaurantID uuid.UUID, page, size int) ([]*model.OwnerSettlement, int64, error) {
	if page < 0 {
		page = 0
	}
	if size <= 0 {
		size = 20
	}
	query := `SELECT id, settlement_run_id, restaurant_id, restaurant_uuid::text, order_count, gross_amount, commission, net_amount, status, created_at
		FROM restaurant_settlements WHERE (restaurant_uuid::text = $1 OR restaurant_id::text = $1)
		ORDER BY created_at DESC LIMIT $2 OFFSET $3`
	rows, err := r.db.PoolForContext(ctx).Query(ctx, query, restaurantID.String(), size, page*size)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	settlements := make([]*model.OwnerSettlement, 0)
	for rows.Next() {
		var s model.OwnerSettlement
		if err := rows.Scan(&s.ID, &s.SettlementRunID, &s.RestaurantID, &s.RestaurantUUID, &s.OrderCount, &s.GrossAmount, &s.Commission, &s.NetAmount, &s.Status, &s.CreatedAt); err != nil {
			return nil, 0, err
		}
		settlements = append(settlements, &s)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	var total int64
	if err := r.db.PoolForContext(ctx).QueryRow(ctx, `SELECT COUNT(*) FROM restaurant_settlements WHERE (restaurant_uuid::text = $1 OR restaurant_id::text = $1)`, restaurantID.String()).Scan(&total); err != nil {
		return nil, 0, err
	}
	return settlements, total, nil
}

// ListOwnerSettlementsCursor returns settlements after the given cursor
// (last seen settlement ID, descending order).
func (r *RestaurantRepository) ListOwnerSettlementsCursor(ctx context.Context, restaurantID uuid.UUID, cursorID int64, size int) ([]*model.OwnerSettlement, error) {
	if size <= 0 {
		size = 20
	}
	query := `SELECT id, settlement_run_id, restaurant_id, restaurant_uuid::text, order_count, gross_amount, commission, net_amount, status, created_at
		FROM restaurant_settlements WHERE (restaurant_uuid::text = $1 OR restaurant_id::text = $1)`
	args := []interface{}{restaurantID.String()}
	if cursorID > 0 {
		query += ` AND id < $2`
		args = append(args, cursorID)
	}
	query += fmt.Sprintf(` ORDER BY id DESC LIMIT $%d`, len(args)+1)
	args = append(args, size)
	rows, err := r.db.PoolForContext(ctx).Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	settlements := make([]*model.OwnerSettlement, 0)
	for rows.Next() {
		var s model.OwnerSettlement
		if err := rows.Scan(&s.ID, &s.SettlementRunID, &s.RestaurantID, &s.RestaurantUUID, &s.OrderCount, &s.GrossAmount, &s.Commission, &s.NetAmount, &s.Status, &s.CreatedAt); err != nil {
			return nil, err
		}
		settlements = append(settlements, &s)
	}
	return settlements, rows.Err()
}

// SetOnboardingStatus updates restaurants.onboarding_status.
func (r *RestaurantRepository) SetOnboardingStatus(ctx context.Context, id uuid.UUID, status string) error {
	_, err := r.db.GetPool().Exec(ctx, `UPDATE restaurants SET onboarding_status = $2, updated_at = NOW() WHERE id = $1`, id, status)
	return err
}
