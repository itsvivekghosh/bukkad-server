package repository

import (
	"context"
	"database/sql"
	"errors"

	"com.bhukkad/catalog/internal/entity"
)

// CuisineRepository provides cuisine data access.
type CuisineRepository interface {
	Create(ctx context.Context, c *entity.Cuisine) error
	FindByID(ctx context.Context, id int64) (*entity.Cuisine, error)
	List(ctx context.Context, offset, limit int) ([]*entity.Cuisine, error)
	All(ctx context.Context) ([]*entity.Cuisine, error)
}

type cuisineRepository struct {
	db *sql.DB
}

func NewCuisineRepository(db *sql.DB) CuisineRepository {
	return &cuisineRepository{db: db}
}

func (r *cuisineRepository) Create(ctx context.Context, c *entity.Cuisine) error {
	err := r.db.QueryRowContext(ctx, `
		INSERT INTO cuisines (name, created_at)
		VALUES ($1, now())
		RETURNING id, created_at
	`, c.Name).Scan(&c.ID, &c.CreatedAt)
	return err
}

func (r *cuisineRepository) FindByID(ctx context.Context, id int64) (*entity.Cuisine, error) {
	var c entity.Cuisine
	err := r.db.QueryRowContext(ctx, `SELECT id, name, created_at FROM cuisines WHERE id = $1`, id).Scan(&c.ID, &c.Name, &c.CreatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, errors.New("cuisine not found")
		}
		return nil, err
	}
	return &c, nil
}

func (r *cuisineRepository) List(ctx context.Context, offset, limit int) ([]*entity.Cuisine, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id, name, created_at FROM cuisines ORDER BY name LIMIT $1 OFFSET $2`, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var cuisines []*entity.Cuisine
	for rows.Next() {
		var c entity.Cuisine
		if err := rows.Scan(&c.ID, &c.Name, &c.CreatedAt); err != nil {
			return nil, err
		}
		cuisines = append(cuisines, &c)
	}
	return cuisines, nil
}

func (r *cuisineRepository) All(ctx context.Context) ([]*entity.Cuisine, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id, name, created_at FROM cuisines ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var cuisines []*entity.Cuisine
	for rows.Next() {
		var c entity.Cuisine
		if err := rows.Scan(&c.ID, &c.Name, &c.CreatedAt); err != nil {
			return nil, err
		}
		cuisines = append(cuisines, &c)
	}
	return cuisines, nil
}

// MenuCategoryRepository provides menu category data access.
type MenuCategoryRepository interface {
	Create(ctx context.Context, category *entity.MenuCategory) error
	FindByID(ctx context.Context, id int64) (*entity.MenuCategory, error)
	ListByRestaurant(ctx context.Context, restaurantID int64) ([]*entity.MenuCategory, error)
	FindByRestaurantAndActive(ctx context.Context, restaurantID int64) ([]*entity.MenuCategory, error)
	FindAll(ctx context.Context, offset, limit int) ([]*entity.MenuCategory, error)
	Update(ctx context.Context, category *entity.MenuCategory) error
	Delete(ctx context.Context, id int64) error
}

type menuCategoryRepository struct {
	db *sql.DB
}

func NewMenuCategoryRepository(db *sql.DB) MenuCategoryRepository {
	return &menuCategoryRepository{db: db}
}

func (r *menuCategoryRepository) Create(ctx context.Context, category *entity.MenuCategory) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO menu_categories (restaurant_id, name, description, display_order, active, created_at)
		VALUES ($1, $2, $3, $4, $5, now())
	`, category.RestaurantID, category.Name, category.Description, category.DisplayOrder, category.Active)
	return err
}

func (r *menuCategoryRepository) FindByID(ctx context.Context, id int64) (*entity.MenuCategory, error) {
	var c entity.MenuCategory
	err := r.db.QueryRowContext(ctx, `
		SELECT id, restaurant_id, name, description, display_order, active, created_at
		FROM menu_categories WHERE id = $1
	`, id).Scan(&c.ID, &c.RestaurantID, &c.Name, &c.Description, &c.DisplayOrder, &c.Active, &c.CreatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, errors.New("menu category not found")
		}
		return nil, err
	}
	return &c, nil
}

func (r *menuCategoryRepository) ListByRestaurant(ctx context.Context, restaurantID int64) ([]*entity.MenuCategory, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, restaurant_id, name, description, display_order, active, created_at
		FROM menu_categories WHERE restaurant_id = $1
		ORDER BY display_order ASC
	`, restaurantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var categories []*entity.MenuCategory
	for rows.Next() {
		var c entity.MenuCategory
		if err := rows.Scan(&c.ID, &c.RestaurantID, &c.Name, &c.Description, &c.DisplayOrder, &c.Active, &c.CreatedAt); err != nil {
			return nil, err
		}
		categories = append(categories, &c)
	}
	return categories, nil
}

func (r *menuCategoryRepository) FindByRestaurantAndActive(ctx context.Context, restaurantID int64) ([]*entity.MenuCategory, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, restaurant_id, name, description, display_order, active, created_at
		FROM menu_categories WHERE restaurant_id = $1 AND active = true
		ORDER BY display_order ASC
	`, restaurantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var categories []*entity.MenuCategory
	for rows.Next() {
		var c entity.MenuCategory
		if err := rows.Scan(&c.ID, &c.RestaurantID, &c.Name, &c.Description, &c.DisplayOrder, &c.Active, &c.CreatedAt); err != nil {
			return nil, err
		}
		categories = append(categories, &c)
	}
	return categories, nil
}

func (r *menuCategoryRepository) FindAll(ctx context.Context, offset, limit int) ([]*entity.MenuCategory, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id, restaurant_id, name, description, display_order, active, created_at FROM menu_categories ORDER BY display_order LIMIT $1 OFFSET $2`, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var categories []*entity.MenuCategory
	for rows.Next() {
		var c entity.MenuCategory
		if err := rows.Scan(&c.ID, &c.RestaurantID, &c.Name, &c.Description, &c.DisplayOrder, &c.Active, &c.CreatedAt); err != nil {
			return nil, err
		}
		categories = append(categories, &c)
	}
	return categories, rows.Err()
}

func (r *menuCategoryRepository) Update(ctx context.Context, category *entity.MenuCategory) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE menu_categories SET name = $2, description = $3, display_order = $4, active = $5
		WHERE id = $1
	`, category.ID, category.Name, category.Description, category.DisplayOrder, category.Active)
	return err
}

func (r *menuCategoryRepository) Delete(ctx context.Context, id int64) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM menu_categories WHERE id = $1`, id)
	return err
}

// ReviewRepository provides review data access.
type ReviewRepository interface {
	Create(ctx context.Context, review *entity.Review) error
	FindByID(ctx context.Context, id int64) (*entity.Review, error)
	ApprovedByRestaurant(ctx context.Context, restaurantID int64, offset, limit int) ([]*entity.Review, error)
	ByCustomer(ctx context.Context, customerID string, offset, limit int) ([]*entity.Review, error)
	Moderate(ctx context.Context, id int64, status string) error
	Delete(ctx context.Context, id int64) error
	DeleteFor(ctx context.Context, principal CustomerPrincipal, id int64) error
	FindByRestaurantID(ctx context.Context, restaurantID int64, offset, limit int) ([]*entity.Review, error)
	ListForModeration(ctx context.Context, offset, limit int) ([]*entity.Review, error)
}

type reviewRepository struct {
	db *sql.DB
}

func NewReviewRepository(db *sql.DB) ReviewRepository {
	return &reviewRepository{db: db}
}

func (r *reviewRepository) Create(ctx context.Context, review *entity.Review) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO reviews (restaurant_id, menu_item_id, customer_id, rating, comment, status, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, now())
	`, review.RestaurantID, review.MenuItemID, review.CustomerID, review.Rating, review.Comment, entity.ReviewStatusPending)
	return err
}

func (r *reviewRepository) FindByID(ctx context.Context, id int64) (*entity.Review, error) {
	var review entity.Review
	err := r.db.QueryRowContext(ctx, `
		SELECT id, restaurant_id, menu_item_id, customer_id, rating, comment, status, created_at
		FROM reviews WHERE id = $1
	`, id).Scan(&review.ID, &review.RestaurantID, &review.MenuItemID, &review.CustomerID, &review.Rating, &review.Comment, &review.Status, &review.CreatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, errors.New("review not found")
		}
		return nil, err
	}
	return &review, nil
}

func (r *reviewRepository) ApprovedByRestaurant(ctx context.Context, restaurantID int64, offset, limit int) ([]*entity.Review, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, restaurant_id, menu_item_id, customer_id, rating, comment, status, created_at
		FROM reviews WHERE restaurant_id = $1 AND status = $2
		ORDER BY created_at DESC
		LIMIT $3 OFFSET $4
	`, restaurantID, entity.ReviewStatusApproved, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var reviews []*entity.Review
	for rows.Next() {
		var review entity.Review
		if err := rows.Scan(&review.ID, &review.RestaurantID, &review.MenuItemID, &review.CustomerID, &review.Rating, &review.Comment, &review.Status, &review.CreatedAt); err != nil {
			return nil, err
		}
		reviews = append(reviews, &review)
	}
	return reviews, nil
}

func (r *reviewRepository) ByCustomer(ctx context.Context, customerID string, offset, limit int) ([]*entity.Review, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, restaurant_id, menu_item_id, customer_id, rating, comment, status, created_at
		FROM reviews WHERE customer_id = $1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3
	`, customerID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var reviews []*entity.Review
	for rows.Next() {
		var review entity.Review
		if err := rows.Scan(&review.ID, &review.RestaurantID, &review.MenuItemID, &review.CustomerID, &review.Rating, &review.Comment, &review.Status, &review.CreatedAt); err != nil {
			return nil, err
		}
		reviews = append(reviews, &review)
	}
	return reviews, nil
}

func (r *reviewRepository) FindByRestaurantID(ctx context.Context, restaurantID int64, offset, limit int) ([]*entity.Review, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, restaurant_id, customer_id, rating, comment, status, created_at
		FROM reviews WHERE restaurant_id = $1 ORDER BY created_at DESC LIMIT $2 OFFSET $3
	`, restaurantID, offset, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var reviews []*entity.Review
	for rows.Next() {
		var review entity.Review
		if err := rows.Scan(&review.ID, &review.RestaurantID, &review.CustomerID, &review.Rating, &review.Comment, &review.Status, &review.CreatedAt); err != nil {
			return nil, err
		}
		reviews = append(reviews, &review)
	}
	return reviews, nil
}

func (r *reviewRepository) Moderate(ctx context.Context, id int64, status string) error {
	_, err := r.db.ExecContext(ctx, `UPDATE reviews SET status = $2 WHERE id = $1`, id, status)
	return err
}

func (r *reviewRepository) Delete(ctx context.Context, id int64) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM reviews WHERE id = $1`, id)
	return err
}

func (r *reviewRepository) DeleteFor(ctx context.Context, principal CustomerPrincipal, id int64) error {
	var review entity.Review
	err := r.db.QueryRowContext(ctx, `
		SELECT id, restaurant_id, menu_item_id, customer_id, rating, comment, status, created_at
		FROM reviews WHERE id = $1
	`, id).Scan(&review.ID, &review.RestaurantID, &review.MenuItemID, &review.CustomerID, &review.Rating, &review.Comment, &review.Status, &review.CreatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return errors.New("review not found")
		}
		return err
	}
	if review.CustomerID != principal.UserID() && !principal.IsAdmin() {
		return errors.New("unauthorized to delete this review")
	}
	_, err = r.db.ExecContext(ctx, `DELETE FROM reviews WHERE id = $1`, id)
	return err
}

func (r *reviewRepository) ListForModeration(ctx context.Context, offset, limit int) ([]*entity.Review, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, restaurant_id, menu_item_id, customer_id, rating, comment, status, created_at
		FROM reviews WHERE status = $1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3
	`, entity.ReviewStatusPending, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var reviews []*entity.Review
	for rows.Next() {
		var review entity.Review
		if err := rows.Scan(&review.ID, &review.RestaurantID, &review.MenuItemID, &review.CustomerID, &review.Rating, &review.Comment, &review.Status, &review.CreatedAt); err != nil {
			return nil, err
		}
		reviews = append(reviews, &review)
	}
	return reviews, nil
}

// CustomerPrincipal represents an authenticated customer principal.
type CustomerPrincipal interface {
	UserID() string
	IsAdmin() bool
}

var ErrNotFound = errors.New("not found")

// RestaurantRepository provides restaurant data access.
type RestaurantRepository interface {
	Create(ctx context.Context, r *entity.Restaurant) error
	FindByID(ctx context.Context, id int64) (*entity.Restaurant, error)
	FindByCuisine(ctx context.Context, cuisineID int64, offset, limit int) ([]*entity.Restaurant, error)
	ListByCuisine(ctx context.Context, cuisineID int64, offset, limit int) ([]*entity.Restaurant, error)
	FindActiveAndOpen(ctx context.Context, offset, limit int) ([]*entity.Restaurant, error)
	ListActive(ctx context.Context, offset, limit int) ([]*entity.Restaurant, error)
	ListAll(ctx context.Context, offset, limit int) ([]*entity.Restaurant, error)
	Search(ctx context.Context, query string, offset, limit int) ([]*entity.Restaurant, error)
	SearchByName(ctx context.Context, keyword string, offset, limit int) ([]*entity.Restaurant, error)
	Update(ctx context.Context, r *entity.Restaurant) error
	CountByCuisine(ctx context.Context, cuisineID int64) (int64, error)
}

type restaurantRepository struct {
	db *sql.DB
}

func NewRestaurantRepository(db *sql.DB) RestaurantRepository {
	return &restaurantRepository{db: db}
}

func (r *restaurantRepository) Create(ctx context.Context, rest *entity.Restaurant) error {
	err := r.db.QueryRowContext(ctx, `
		INSERT INTO restaurants (name, description, cuisine_id, address, phone, image_url, opening_time, closing_time, is_active, is_open, is_pure_veg, avg_rating, total_reviews, minimum_order_amount, delivery_fee, free_delivery_available, free_delivery_above, commission_percent, latitude, longitude, delivery_radius_km, owner_id, license_number, fssai_number, busy_mode, extra_prep_minutes, onboarding_status, onboarding_rejection_reason, tenant_id, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20, $21, $22, $23, $24, $25, $26, $27, $28, $29, now(), now())
		RETURNING id, created_at, updated_at
	`, rest.Name, rest.Description, rest.CuisineID, rest.Address, rest.Phone, rest.ImageURL, rest.OpeningTime, rest.ClosingTime, rest.IsActive, rest.IsOpen, rest.IsPureVeg, rest.AvgRating, rest.TotalReviews, rest.MinimumOrderAmount, rest.DeliveryFee, rest.FreeDeliveryAvailable, rest.FreeDeliveryAbove, rest.CommissionPercent, rest.Latitude, rest.Longitude, rest.DeliveryRadiusKm, rest.OwnerID, rest.LicenseNumber, rest.FssaiNumber, rest.BusyMode, rest.ExtraPrepMinutes, rest.OnboardingStatus, rest.OnboardingRejectionReason, rest.TenantID).Scan(&rest.ID, &rest.CreatedAt, &rest.UpdatedAt)
	return err
}

func (r *restaurantRepository) FindByID(ctx context.Context, id int64) (*entity.Restaurant, error) {
	var rest entity.Restaurant
	err := r.db.QueryRowContext(ctx, `
		SELECT id, name, description, cuisine_id, address, phone, image_url, opening_time, closing_time, is_active, is_open, is_pure_veg, avg_rating, total_reviews, minimum_order_amount, delivery_fee, free_delivery_available, free_delivery_above, commission_percent, latitude, longitude, delivery_radius_km, owner_id, license_number, fssai_number, busy_mode, extra_prep_minutes, onboarding_status, onboarding_rejection_reason, tenant_id, created_at, updated_at
		FROM restaurants WHERE id = $1
	`, id).Scan(&rest.ID, &rest.Name, &rest.Description, &rest.CuisineID, &rest.Address, &rest.Phone, &rest.ImageURL, &rest.OpeningTime, &rest.ClosingTime, &rest.IsActive, &rest.IsOpen, &rest.IsPureVeg, &rest.AvgRating, &rest.TotalReviews, &rest.MinimumOrderAmount, &rest.DeliveryFee, &rest.FreeDeliveryAvailable, &rest.FreeDeliveryAbove, &rest.CommissionPercent, &rest.Latitude, &rest.Longitude, &rest.DeliveryRadiusKm, &rest.OwnerID, &rest.LicenseNumber, &rest.FssaiNumber, &rest.BusyMode, &rest.ExtraPrepMinutes, &rest.OnboardingStatus, &rest.OnboardingRejectionReason, &rest.TenantID, &rest.CreatedAt, &rest.UpdatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &rest, nil
}

func (r *restaurantRepository) ListByCuisine(ctx context.Context, cuisineID int64, offset, limit int) ([]*entity.Restaurant, error) {
	return r.FindByCuisine(ctx, cuisineID, offset, limit)
}

func (r *restaurantRepository) FindByCuisine(ctx context.Context, cuisineID int64, offset, limit int) ([]*entity.Restaurant, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, name, description, cuisine_id, address, phone, image_url, opening_time, closing_time, is_active, is_open, is_pure_veg, avg_rating, total_reviews, minimum_order_amount, delivery_fee, free_delivery_available, free_delivery_above, commission_percent, latitude, longitude, delivery_radius_km, owner_id, license_number, fssai_number, busy_mode, extra_prep_minutes, onboarding_status, onboarding_rejection_reason, tenant_id, created_at, updated_at
		FROM restaurants WHERE cuisine_id = $1 AND is_active = true ORDER BY avg_rating DESC LIMIT $2 OFFSET $3
	`, cuisineID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var restaurants []*entity.Restaurant
	for rows.Next() {
		var rest entity.Restaurant
		if err := rows.Scan(&rest.ID, &rest.Name, &rest.Description, &rest.CuisineID, &rest.Address, &rest.Phone, &rest.ImageURL, &rest.OpeningTime, &rest.ClosingTime, &rest.IsActive, &rest.IsOpen, &rest.IsPureVeg, &rest.AvgRating, &rest.TotalReviews, &rest.MinimumOrderAmount, &rest.DeliveryFee, &rest.FreeDeliveryAvailable, &rest.FreeDeliveryAbove, &rest.CommissionPercent, &rest.Latitude, &rest.Longitude, &rest.DeliveryRadiusKm, &rest.OwnerID, &rest.LicenseNumber, &rest.FssaiNumber, &rest.BusyMode, &rest.ExtraPrepMinutes, &rest.OnboardingStatus, &rest.OnboardingRejectionReason, &rest.TenantID, &rest.CreatedAt, &rest.UpdatedAt); err != nil {
			return nil, err
		}
		restaurants = append(restaurants, &rest)
	}
	return restaurants, nil
}

func (r *restaurantRepository) FindActiveAndOpen(ctx context.Context, offset, limit int) ([]*entity.Restaurant, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, name, description, cuisine_id, address, phone, image_url, opening_time, closing_time, is_active, is_open, is_pure_veg, avg_rating, total_reviews, minimum_order_amount, delivery_fee, free_delivery_available, free_delivery_above, commission_percent, latitude, longitude, delivery_radius_km, owner_id, license_number, fssai_number, busy_mode, extra_prep_minutes, onboarding_status, onboarding_rejection_reason, tenant_id, created_at, updated_at
		FROM restaurants WHERE is_active = true AND is_open = true ORDER BY avg_rating DESC LIMIT $1 OFFSET $2
	`, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var restaurants []*entity.Restaurant
	for rows.Next() {
		var rest entity.Restaurant
		if err := rows.Scan(&rest.ID, &rest.Name, &rest.Description, &rest.CuisineID, &rest.Address, &rest.Phone, &rest.ImageURL, &rest.OpeningTime, &rest.ClosingTime, &rest.IsActive, &rest.IsOpen, &rest.IsPureVeg, &rest.AvgRating, &rest.TotalReviews, &rest.MinimumOrderAmount, &rest.DeliveryFee, &rest.FreeDeliveryAvailable, &rest.FreeDeliveryAbove, &rest.CommissionPercent, &rest.Latitude, &rest.Longitude, &rest.DeliveryRadiusKm, &rest.OwnerID, &rest.LicenseNumber, &rest.FssaiNumber, &rest.BusyMode, &rest.ExtraPrepMinutes, &rest.OnboardingStatus, &rest.OnboardingRejectionReason, &rest.TenantID, &rest.CreatedAt, &rest.UpdatedAt); err != nil {
			return nil, err
		}
		restaurants = append(restaurants, &rest)
	}
	return restaurants, nil
}

func (r *restaurantRepository) ListActive(ctx context.Context, offset, limit int) ([]*entity.Restaurant, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, name, description, cuisine_id, address, phone, image_url, opening_time, closing_time, is_active, is_open, is_pure_veg, avg_rating, total_reviews, minimum_order_amount, delivery_fee, free_delivery_available, free_delivery_above, commission_percent, latitude, longitude, delivery_radius_km, owner_id, license_number, fssai_number, busy_mode, extra_prep_minutes, onboarding_status, onboarding_rejection_reason, tenant_id, created_at, updated_at
		FROM restaurants WHERE is_active = true ORDER BY avg_rating DESC LIMIT $1 OFFSET $2
	`, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var restaurants []*entity.Restaurant
	for rows.Next() {
		var rest entity.Restaurant
		if err := rows.Scan(&rest.ID, &rest.Name, &rest.Description, &rest.CuisineID, &rest.Address, &rest.Phone, &rest.ImageURL, &rest.OpeningTime, &rest.ClosingTime, &rest.IsActive, &rest.IsOpen, &rest.IsPureVeg, &rest.AvgRating, &rest.TotalReviews, &rest.MinimumOrderAmount, &rest.DeliveryFee, &rest.FreeDeliveryAvailable, &rest.FreeDeliveryAbove, &rest.CommissionPercent, &rest.Latitude, &rest.Longitude, &rest.DeliveryRadiusKm, &rest.OwnerID, &rest.LicenseNumber, &rest.FssaiNumber, &rest.BusyMode, &rest.ExtraPrepMinutes, &rest.OnboardingStatus, &rest.OnboardingRejectionReason, &rest.TenantID, &rest.CreatedAt, &rest.UpdatedAt); err != nil {
			return nil, err
		}
		restaurants = append(restaurants, &rest)
	}
	return restaurants, nil
}

func (r *restaurantRepository) ListAll(ctx context.Context, offset, limit int) ([]*entity.Restaurant, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, name, description, cuisine_id, address, phone, image_url, opening_time, closing_time, is_active, is_open, is_pure_veg, avg_rating, total_reviews, minimum_order_amount, delivery_fee, free_delivery_available, free_delivery_above, commission_percent, latitude, longitude, delivery_radius_km, owner_id, license_number, fssai_number, busy_mode, extra_prep_minutes, onboarding_status, onboarding_rejection_reason, tenant_id, created_at, updated_at
		FROM restaurants ORDER BY created_at DESC LIMIT $1 OFFSET $2
	`, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var restaurants []*entity.Restaurant
	for rows.Next() {
		var rest entity.Restaurant
		if err := rows.Scan(&rest.ID, &rest.Name, &rest.Description, &rest.CuisineID, &rest.Address, &rest.Phone, &rest.ImageURL, &rest.OpeningTime, &rest.ClosingTime, &rest.IsActive, &rest.IsOpen, &rest.IsPureVeg, &rest.AvgRating, &rest.TotalReviews, &rest.MinimumOrderAmount, &rest.DeliveryFee, &rest.FreeDeliveryAvailable, &rest.FreeDeliveryAbove, &rest.CommissionPercent, &rest.Latitude, &rest.Longitude, &rest.DeliveryRadiusKm, &rest.OwnerID, &rest.LicenseNumber, &rest.FssaiNumber, &rest.BusyMode, &rest.ExtraPrepMinutes, &rest.OnboardingStatus, &rest.OnboardingRejectionReason, &rest.TenantID, &rest.CreatedAt, &rest.UpdatedAt); err != nil {
			return nil, err
		}
		restaurants = append(restaurants, &rest)
	}
	return restaurants, nil
}

func (r *restaurantRepository) SearchByName(ctx context.Context, keyword string, offset, limit int) ([]*entity.Restaurant, error) {
	return r.Search(ctx, keyword, offset, limit)
}

func (r *restaurantRepository) Search(ctx context.Context, query string, offset, limit int) ([]*entity.Restaurant, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, name, description, cuisine_id, address, phone, image_url, opening_time, closing_time, is_active, is_open, is_pure_veg, avg_rating, total_reviews, minimum_order_amount, delivery_fee, free_delivery_available, free_delivery_above, commission_percent, latitude, longitude, delivery_radius_km, owner_id, license_number, fssai_number, busy_mode, extra_prep_minutes, onboarding_status, onboarding_rejection_reason, tenant_id, created_at, updated_at
		FROM restaurants WHERE is_active = true AND (name ILIKE $1 OR description ILIKE $1) ORDER BY avg_rating DESC LIMIT $2 OFFSET $3
	`, "%"+query+"%", limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var restaurants []*entity.Restaurant
	for rows.Next() {
		var rest entity.Restaurant
		if err := rows.Scan(&rest.ID, &rest.Name, &rest.Description, &rest.CuisineID, &rest.Address, &rest.Phone, &rest.ImageURL, &rest.OpeningTime, &rest.ClosingTime, &rest.IsActive, &rest.IsOpen, &rest.IsPureVeg, &rest.AvgRating, &rest.TotalReviews, &rest.MinimumOrderAmount, &rest.DeliveryFee, &rest.FreeDeliveryAvailable, &rest.FreeDeliveryAbove, &rest.CommissionPercent, &rest.Latitude, &rest.Longitude, &rest.DeliveryRadiusKm, &rest.OwnerID, &rest.LicenseNumber, &rest.FssaiNumber, &rest.BusyMode, &rest.ExtraPrepMinutes, &rest.OnboardingStatus, &rest.OnboardingRejectionReason, &rest.TenantID, &rest.CreatedAt, &rest.UpdatedAt); err != nil {
			return nil, err
		}
		restaurants = append(restaurants, &rest)
	}
	return restaurants, nil
}

func (r *restaurantRepository) Update(ctx context.Context, rest *entity.Restaurant) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE restaurants SET name = $2, description = $3, cuisine_id = $4, address = $5, phone = $6, image_url = $7, opening_time = $8, closing_time = $9, is_active = $10, is_open = $11, is_pure_veg = $12, avg_rating = $13, total_reviews = $14, minimum_order_amount = $15, delivery_fee = $16, free_delivery_available = $17, free_delivery_above = $18, commission_percent = $19, latitude = $20, longitude = $21, delivery_radius_km = $22, owner_id = $23, license_number = $24, fssai_number = $25, busy_mode = $26, extra_prep_minutes = $27, onboarding_status = $28, onboarding_rejection_reason = $29, tenant_id = $30, updated_at = now()
		WHERE id = $1
	`, rest.ID, rest.Name, rest.Description, rest.CuisineID, rest.Address, rest.Phone, rest.ImageURL, rest.OpeningTime, rest.ClosingTime, rest.IsActive, rest.IsOpen, rest.IsPureVeg, rest.AvgRating, rest.TotalReviews, rest.MinimumOrderAmount, rest.DeliveryFee, rest.FreeDeliveryAvailable, rest.FreeDeliveryAbove, rest.CommissionPercent, rest.Latitude, rest.Longitude, rest.DeliveryRadiusKm, rest.OwnerID, rest.LicenseNumber, rest.FssaiNumber, rest.BusyMode, rest.ExtraPrepMinutes, rest.OnboardingStatus, rest.OnboardingRejectionReason, rest.TenantID)
	return err
}

func (r *restaurantRepository) CountByCuisine(ctx context.Context, cuisineID int64) (int64, error) {
	var count int64
	err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM restaurants WHERE cuisine_id = $1 AND is_active = true`, cuisineID).Scan(&count)
	return count, err
}

// MenuItemRepository provides menu item data access.
type MenuItemRepository interface {
	Create(ctx context.Context, item *entity.MenuItem) error
	FindByID(ctx context.Context, id int64) (*entity.MenuItem, error)
	FindByRestaurantID(ctx context.Context, restaurantID int64, offset, limit int) ([]*entity.MenuItem, error)
	ListByRestaurant(ctx context.Context, restaurantID int64, offset, limit int) ([]*entity.MenuItem, error)
	FindAvailableByRestaurantID(ctx context.Context, restaurantID int64, offset, limit int) ([]*entity.MenuItem, error)
	Update(ctx context.Context, item *entity.MenuItem) error
	Delete(ctx context.Context, id int64) error
}

type menuItemRepository struct {
	db *sql.DB
}

func NewMenuItemRepository(db *sql.DB) MenuItemRepository {
	return &menuItemRepository{db: db}
}

func (r *menuItemRepository) Create(ctx context.Context, item *entity.MenuItem) error {
	err := r.db.QueryRowContext(ctx, `
		INSERT INTO menu_items (restaurant_id, name, description, price, category, is_available, is_veg, is_spicy, image_url, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, now())
		RETURNING id, created_at
	`, item.RestaurantID, item.Name, item.Description, item.Price, item.Category, item.IsAvailable, item.IsVeg, item.IsSpicy, item.ImageURL).Scan(&item.ID, &item.CreatedAt)
	return err
}

func (r *menuItemRepository) FindByID(ctx context.Context, id int64) (*entity.MenuItem, error) {
	var item entity.MenuItem
	err := r.db.QueryRowContext(ctx, `SELECT id, restaurant_id, name, description, price, category, is_available, is_veg, is_spicy, image_url, created_at, updated_at FROM menu_items WHERE id = $1`, id).Scan(&item.ID, &item.RestaurantID, &item.Name, &item.Description, &item.Price, &item.Category, &item.IsAvailable, &item.IsVeg, &item.IsSpicy, &item.ImageURL, &item.CreatedAt, &item.UpdatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &item, nil
}

func (r *menuItemRepository) ListByRestaurant(ctx context.Context, restaurantID int64, offset, limit int) ([]*entity.MenuItem, error) {
	return r.FindByRestaurantID(ctx, restaurantID, offset, limit)
}

func (r *menuItemRepository) FindByRestaurantID(ctx context.Context, restaurantID int64, offset, limit int) ([]*entity.MenuItem, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, restaurant_id, name, description, price, category, is_available, is_veg, is_spicy, image_url, created_at, updated_at
		FROM menu_items WHERE restaurant_id = $1 ORDER BY created_at DESC LIMIT $2 OFFSET $3
	`, restaurantID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []*entity.MenuItem
	for rows.Next() {
		var item entity.MenuItem
		if err := rows.Scan(&item.ID, &item.RestaurantID, &item.Name, &item.Description, &item.Price, &item.Category, &item.IsAvailable, &item.IsVeg, &item.IsSpicy, &item.ImageURL, &item.CreatedAt, &item.UpdatedAt); err != nil {
			return nil, err
		}
		items = append(items, &item)
	}
	return items, nil
}

func (r *menuItemRepository) FindAvailableByRestaurantID(ctx context.Context, restaurantID int64, offset, limit int) ([]*entity.MenuItem, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, restaurant_id, name, description, price, category, is_available, is_veg, is_spicy, image_url, created_at, updated_at
		FROM menu_items WHERE restaurant_id = $1 AND is_available = true ORDER BY created_at DESC LIMIT $2 OFFSET $3
	`, restaurantID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []*entity.MenuItem
	for rows.Next() {
		var item entity.MenuItem
		if err := rows.Scan(&item.ID, &item.RestaurantID, &item.Name, &item.Description, &item.Price, &item.Category, &item.IsAvailable, &item.IsVeg, &item.IsSpicy, &item.ImageURL, &item.CreatedAt, &item.UpdatedAt); err != nil {
			return nil, err
		}
		items = append(items, &item)
	}
	return items, nil
}

func (r *menuItemRepository) Update(ctx context.Context, item *entity.MenuItem) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE menu_items SET name = $2, description = $3, price = $4, category = $5, is_available = $6, is_veg = $7, is_spicy = $8, image_url = $9, updated_at = now()
		WHERE id = $1
	`, item.ID, item.Name, item.Description, item.Price, item.Category, item.IsAvailable, item.IsVeg, item.IsSpicy, item.ImageURL)
	return err
}

func (r *menuItemRepository) Delete(ctx context.Context, id int64) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM menu_items WHERE id = $1`, id)
	return err
}

// MenuVersionRepository provides menu version data access.
type MenuVersionRepository interface {
	Create(ctx context.Context, mv *entity.MenuVersion) error
	FindByID(ctx context.Context, id int64) (*entity.MenuVersion, error)
	FindByRestaurantID(ctx context.Context, restaurantID int64, offset, limit int) ([]*entity.MenuVersion, error)
	FindAll(ctx context.Context, offset, limit int) ([]*entity.MenuVersion, error)
	Publish(ctx context.Context, id int64) error
}

type menuVersionRepository struct {
	db *sql.DB
}

func NewMenuVersionRepository(db *sql.DB) MenuVersionRepository {
	return &menuVersionRepository{db: db}
}

func (r *menuVersionRepository) Create(ctx context.Context, mv *entity.MenuVersion) error {
	err := r.db.QueryRowContext(ctx, `
		INSERT INTO menu_versions (restaurant_id, version, label, snapshot_json, status, created_at)
		VALUES ($1, $2, $3, $4, $5, now())
		RETURNING id, created_at
	`, mv.RestaurantID, mv.Version, mv.Label, mv.SnapshotJSON, mv.Status).Scan(&mv.ID, &mv.CreatedAt)
	return err
}

func (r *menuVersionRepository) FindByID(ctx context.Context, id int64) (*entity.MenuVersion, error) {
	var mv entity.MenuVersion
	err := r.db.QueryRowContext(ctx, `SELECT id, restaurant_id, version, label, snapshot_json, status, published_at, created_at FROM menu_versions WHERE id = $1`, id).Scan(&mv.ID, &mv.RestaurantID, &mv.Version, &mv.Label, &mv.SnapshotJSON, &mv.Status, &mv.PublishedAt, &mv.CreatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &mv, nil
}

func (r *menuVersionRepository) FindByRestaurantID(ctx context.Context, restaurantID int64, offset, limit int) ([]*entity.MenuVersion, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, restaurant_id, version, label, snapshot_json, status, published_at, created_at
		FROM menu_versions WHERE restaurant_id = $1 ORDER BY created_at DESC LIMIT $2 OFFSET $3
	`, restaurantID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var versions []*entity.MenuVersion
	for rows.Next() {
		var mv entity.MenuVersion
		if err := rows.Scan(&mv.ID, &mv.RestaurantID, &mv.Version, &mv.Label, &mv.SnapshotJSON, &mv.Status, &mv.PublishedAt, &mv.CreatedAt); err != nil {
			return nil, err
		}
		versions = append(versions, &mv)
	}
	return versions, nil
}

func (r *menuVersionRepository) FindAll(ctx context.Context, offset, limit int) ([]*entity.MenuVersion, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id, restaurant_id, version, label, items_json, status, published_at, created_at FROM menu_versions ORDER BY created_at DESC LIMIT $1 OFFSET $2`, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var versions []*entity.MenuVersion
	for rows.Next() {
		var mv entity.MenuVersion
		if err := rows.Scan(&mv.ID, &mv.RestaurantID, &mv.Version, &mv.Label, &mv.SnapshotJSON, &mv.Status, &mv.PublishedAt, &mv.CreatedAt); err != nil {
			return nil, err
		}
		versions = append(versions, &mv)
	}
	return versions, rows.Err()
}

func (r *menuVersionRepository) Publish(ctx context.Context, id int64) error {
	_, err := r.db.ExecContext(ctx, `UPDATE menu_versions SET status = 'PUBLISHED', published_at = now() WHERE id = $1`, id)
	return err
}

// PromotionCampaignRepository provides promotion campaign data access.
type PromotionCampaignRepository interface {
	Create(ctx context.Context, pc *entity.PromotionCampaign) error
	FindByID(ctx context.Context, id int64) (*entity.PromotionCampaign, error)
	FindActive(ctx context.Context, offset, limit int) ([]*entity.PromotionCampaign, error)
	FindByRestaurantID(ctx context.Context, restaurantID int64, offset, limit int) ([]*entity.PromotionCampaign, error)
	Update(ctx context.Context, pc *entity.PromotionCampaign) error
}

type promotionCampaignRepository struct {
	db *sql.DB
}

func NewPromotionCampaignRepository(db *sql.DB) PromotionCampaignRepository {
	return &promotionCampaignRepository{db: db}
}

func (r *promotionCampaignRepository) Create(ctx context.Context, pc *entity.PromotionCampaign) error {
	err := r.db.QueryRowContext(ctx, `
		INSERT INTO promotion_campaigns (name, description, discount_percent, max_discount, starts_at, ends_at, active, campaign_type, discount_percent2, min_order_amount, restaurant_id, max_discount_amount, flat_discount_amount, free_delivery, priority, usage_limit, per_user_limit, buy_quantity, get_quantity, get_discount_percent, target_segment, applicable_menu_item_id, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20, $21, $22, $23, now())
		RETURNING id, created_at
	`, pc.Name, pc.Description, pc.DiscountPercent, pc.MaxDiscount, pc.StartsAt, pc.EndsAt, pc.Active, pc.CampaignType, pc.DiscountPercent2, pc.MinOrderAmount, pc.RestaurantID, pc.MaxDiscountAmount2, pc.FlatDiscountAmount, pc.FreeDelivery, pc.Priority, pc.UsageLimit, pc.PerUserLimit, pc.BuyQuantity, pc.GetQuantity, pc.GetDiscountPercent, pc.TargetSegment, pc.ApplicableMenuItemID).Scan(&pc.ID, &pc.CreatedAt)
	return err
}

func (r *promotionCampaignRepository) FindByID(ctx context.Context, id int64) (*entity.PromotionCampaign, error) {
	var pc entity.PromotionCampaign
	err := r.db.QueryRowContext(ctx, `SELECT id, name, description, discount_percent, max_discount, starts_at, ends_at, active, campaign_type, discount_percent2, min_order_amount, restaurant_id, max_discount_amount, flat_discount_amount, free_delivery, priority, usage_limit, per_user_limit, buy_quantity, get_quantity, get_discount_percent, target_segment, applicable_menu_item_id, created_at FROM promotion_campaigns WHERE id = $1`, id).Scan(&pc.ID, &pc.Name, &pc.Description, &pc.DiscountPercent, &pc.MaxDiscount, &pc.StartsAt, &pc.EndsAt, &pc.Active, &pc.CampaignType, &pc.DiscountPercent2, &pc.MinOrderAmount, &pc.RestaurantID, &pc.MaxDiscountAmount2, &pc.FlatDiscountAmount, &pc.FreeDelivery, &pc.Priority, &pc.UsageLimit, &pc.PerUserLimit, &pc.BuyQuantity, &pc.GetQuantity, &pc.GetDiscountPercent, &pc.TargetSegment, &pc.ApplicableMenuItemID, &pc.CreatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &pc, nil
}

func (r *promotionCampaignRepository) FindActive(ctx context.Context, offset, limit int) ([]*entity.PromotionCampaign, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, name, description, discount_percent, max_discount, starts_at, ends_at, active, campaign_type, discount_percent2, min_order_amount, restaurant_id, max_discount_amount, flat_discount_amount, free_delivery, priority, usage_limit, per_user_limit, buy_quantity, get_quantity, get_discount_percent, target_segment, applicable_menu_item_id, created_at
		FROM promotion_campaigns WHERE active = true AND starts_at <= now() AND ends_at > now() ORDER BY created_at DESC LIMIT $1 OFFSET $2
	`, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var campaigns []*entity.PromotionCampaign
	for rows.Next() {
		var pc entity.PromotionCampaign
		if err := rows.Scan(&pc.ID, &pc.Name, &pc.Description, &pc.DiscountPercent, &pc.MaxDiscount, &pc.StartsAt, &pc.EndsAt, &pc.Active, &pc.CampaignType, &pc.DiscountPercent2, &pc.MinOrderAmount, &pc.RestaurantID, &pc.MaxDiscountAmount2, &pc.FlatDiscountAmount, &pc.FreeDelivery, &pc.Priority, &pc.UsageLimit, &pc.PerUserLimit, &pc.BuyQuantity, &pc.GetQuantity, &pc.GetDiscountPercent, &pc.TargetSegment, &pc.ApplicableMenuItemID, &pc.CreatedAt); err != nil {
			return nil, err
		}
		campaigns = append(campaigns, &pc)
	}
	return campaigns, nil
}

func (r *promotionCampaignRepository) FindByRestaurantID(ctx context.Context, restaurantID int64, offset, limit int) ([]*entity.PromotionCampaign, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, name, description, discount_percent, max_discount, starts_at, ends_at, active, campaign_type, discount_percent2, min_order_amount, restaurant_id, max_discount_amount, flat_discount_amount, free_delivery, priority, usage_limit, per_user_limit, buy_quantity, get_quantity, get_discount_percent, target_segment, applicable_menu_item_id, created_at
		FROM promotion_campaigns WHERE restaurant_id = $1 AND active = true AND starts_at <= now() AND ends_at > now() ORDER BY created_at DESC LIMIT $2 OFFSET $3
	`, restaurantID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var campaigns []*entity.PromotionCampaign
	for rows.Next() {
		var pc entity.PromotionCampaign
		if err := rows.Scan(&pc.ID, &pc.Name, &pc.Description, &pc.DiscountPercent, &pc.MaxDiscount, &pc.StartsAt, &pc.EndsAt, &pc.Active, &pc.CampaignType, &pc.DiscountPercent2, &pc.MinOrderAmount, &pc.RestaurantID, &pc.MaxDiscountAmount2, &pc.FlatDiscountAmount, &pc.FreeDelivery, &pc.Priority, &pc.UsageLimit, &pc.PerUserLimit, &pc.BuyQuantity, &pc.GetQuantity, &pc.GetDiscountPercent, &pc.TargetSegment, &pc.ApplicableMenuItemID, &pc.CreatedAt); err != nil {
			return nil, err
		}
		campaigns = append(campaigns, &pc)
	}
	return campaigns, nil
}

func (r *promotionCampaignRepository) Update(ctx context.Context, pc *entity.PromotionCampaign) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE promotion_campaigns SET name = $2, description = $3, discount_percent = $4, max_discount = $5, starts_at = $6, ends_at = $7, active = $8, campaign_type = $9, discount_percent2 = $10, min_order_amount = $11, restaurant_id = $12, max_discount_amount = $13, flat_discount_amount = $14, free_delivery = $15, priority = $16, usage_limit = $17, per_user_limit = $18, buy_quantity = $19, get_quantity = $20, get_discount_percent = $21, target_segment = $22, applicable_menu_item_id = $23, updated_at = now()
		WHERE id = $1
	`, pc.ID, pc.Name, pc.Description, pc.DiscountPercent, pc.MaxDiscount, pc.StartsAt, pc.EndsAt, pc.Active, pc.CampaignType, pc.DiscountPercent2, pc.MinOrderAmount, pc.RestaurantID, pc.MaxDiscountAmount2, pc.FlatDiscountAmount, pc.FreeDelivery, pc.Priority, pc.UsageLimit, pc.PerUserLimit, pc.BuyQuantity, pc.GetQuantity, pc.GetDiscountPercent, pc.TargetSegment, pc.ApplicableMenuItemID)
	return err
}

// PromoBannerRepository provides promo banner data access.
type PromoBannerRepository interface {
	Create(ctx context.Context, pb *entity.PromoBanner) error
	FindByID(ctx context.Context, id int64) (*entity.PromoBanner, error)
	FindActive(ctx context.Context, offset, limit int) ([]*entity.PromoBanner, error)
	Update(ctx context.Context, pb *entity.PromoBanner) error
	Delete(ctx context.Context, id int64) error
}

type promoBannerRepository struct {
	db *sql.DB
}

func NewPromoBannerRepository(db *sql.DB) PromoBannerRepository {
	return &promoBannerRepository{db: db}
}

func (r *promoBannerRepository) Create(ctx context.Context, pb *entity.PromoBanner) error {
	err := r.db.QueryRowContext(ctx, `
		INSERT INTO promo_banners (name, image_url, campaign_id, active, created_at)
		VALUES ($1, $2, $3, $4, now())
		RETURNING id, created_at
	`, pb.Name, pb.ImageURL, pb.CampaignID, pb.Active).Scan(&pb.ID, &pb.CreatedAt)
	return err
}

func (r *promoBannerRepository) FindByID(ctx context.Context, id int64) (*entity.PromoBanner, error) {
	var pb entity.PromoBanner
	err := r.db.QueryRowContext(ctx, `SELECT id, name, image_url, campaign_id, active, created_at FROM promo_banners WHERE id = $1`, id).Scan(&pb.ID, &pb.Name, &pb.ImageURL, &pb.CampaignID, &pb.Active, &pb.CreatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &pb, nil
}

func (r *promoBannerRepository) FindActive(ctx context.Context, offset, limit int) ([]*entity.PromoBanner, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id, name, image_url, campaign_id, active, created_at FROM promo_banners WHERE active = true ORDER BY created_at DESC LIMIT $1 OFFSET $2`, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var banners []*entity.PromoBanner
	for rows.Next() {
		var pb entity.PromoBanner
		if err := rows.Scan(&pb.ID, &pb.Name, &pb.ImageURL, &pb.CampaignID, &pb.Active, &pb.CreatedAt); err != nil {
			return nil, err
		}
		banners = append(banners, &pb)
	}
	return banners, nil
}

func (r *promoBannerRepository) Update(ctx context.Context, pb *entity.PromoBanner) error {
	_, err := r.db.ExecContext(ctx, `UPDATE promo_banners SET name = $2, image_url = $3, campaign_id = $4, active = $5 WHERE id = $1`, pb.ID, pb.Name, pb.ImageURL, pb.CampaignID, pb.Active)
	return err
}

func (r *promoBannerRepository) Delete(ctx context.Context, id int64) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM promo_banners WHERE id = $1`, id)
	return err
}

// InventoryAlertRepository provides inventory alert data access.
type InventoryAlertRepository interface {
	Create(ctx context.Context, ia *entity.InventoryAlert) error
	FindByID(ctx context.Context, id int64) (*entity.InventoryAlert, error)
	FindByMenuItemID(ctx context.Context, menuItemID int64) ([]*entity.InventoryAlert, error)
	FindActiveAlerts(ctx context.Context, offset, limit int) ([]*entity.InventoryAlert, error)
	FindAll(ctx context.Context, offset, limit int) ([]*entity.InventoryAlert, error)
	Delete(ctx context.Context, id int64) error
	Resolve(ctx context.Context, id int64) error
}

type inventoryAlertRepository struct {
	db *sql.DB
}

func NewInventoryAlertRepository(db *sql.DB) InventoryAlertRepository {
	return &inventoryAlertRepository{db: db}
}

func (r *inventoryAlertRepository) Create(ctx context.Context, ia *entity.InventoryAlert) error {
	err := r.db.QueryRowContext(ctx, `
		INSERT INTO inventory_alerts (menu_item_id, threshold, current_stock, alert_type, created_at)
		VALUES ($1, $2, $3, $4, now())
		RETURNING id, created_at
	`, ia.MenuItemID, ia.Threshold, ia.CurrentStock, ia.AlertType).Scan(&ia.ID, &ia.CreatedAt)
	return err
}

func (r *inventoryAlertRepository) FindByID(ctx context.Context, id int64) (*entity.InventoryAlert, error) {
	var ia entity.InventoryAlert
	err := r.db.QueryRowContext(ctx, `SELECT id, menu_item_id, threshold, current_stock, alert_type, created_at FROM inventory_alerts WHERE id = $1`, id).Scan(&ia.ID, &ia.MenuItemID, &ia.Threshold, &ia.CurrentStock, &ia.AlertType, &ia.CreatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &ia, nil
}

func (r *inventoryAlertRepository) FindByMenuItemID(ctx context.Context, menuItemID int64) ([]*entity.InventoryAlert, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id, menu_item_id, threshold, current_stock, alert_type, created_at FROM inventory_alerts WHERE menu_item_id = $1 ORDER BY created_at DESC`, menuItemID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var alerts []*entity.InventoryAlert
	for rows.Next() {
		var ia entity.InventoryAlert
		if err := rows.Scan(&ia.ID, &ia.MenuItemID, &ia.Threshold, &ia.CurrentStock, &ia.AlertType, &ia.CreatedAt); err != nil {
			return nil, err
		}
		alerts = append(alerts, &ia)
	}
	return alerts, nil
}

func (r *inventoryAlertRepository) FindActiveAlerts(ctx context.Context, offset, limit int) ([]*entity.InventoryAlert, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id, menu_item_id, threshold, current_stock, alert_type, created_at FROM inventory_alerts ORDER BY created_at DESC LIMIT $1 OFFSET $2`, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var alerts []*entity.InventoryAlert
	for rows.Next() {
		var ia entity.InventoryAlert
		if err := rows.Scan(&ia.ID, &ia.MenuItemID, &ia.Threshold, &ia.CurrentStock, &ia.AlertType, &ia.CreatedAt); err != nil {
			return nil, err
		}
		alerts = append(alerts, &ia)
	}
	return alerts, nil
}

func (r *inventoryAlertRepository) Delete(ctx context.Context, id int64) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM inventory_alerts WHERE id = $1`, id)
	return err
}

func (r *inventoryAlertRepository) Resolve(ctx context.Context, id int64) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM inventory_alerts WHERE id = $1`, id)
	return err
}

func (r *inventoryAlertRepository) FindAll(ctx context.Context, offset, limit int) ([]*entity.InventoryAlert, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id, menu_item_id, threshold, current_stock, alert_type, created_at FROM inventory_alerts ORDER BY created_at DESC LIMIT $1 OFFSET $2`, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var alerts []*entity.InventoryAlert
	for rows.Next() {
		var ia entity.InventoryAlert
		if err := rows.Scan(&ia.ID, &ia.MenuItemID, &ia.Threshold, &ia.CurrentStock, &ia.AlertType, &ia.CreatedAt); err != nil {
			return nil, err
		}
		alerts = append(alerts, &ia)
	}
	return alerts, rows.Err()
}

// InventoryRepository provides inventory data access.
type DynamicPricingRuleRepository interface {
	Create(ctx context.Context, dpr *entity.DynamicPricingRule) error
	FindByID(ctx context.Context, id int64) (*entity.DynamicPricingRule, error)
	FindByRestaurantID(ctx context.Context, restaurantID int64, activeOnly bool) ([]*entity.DynamicPricingRule, error)
	Update(ctx context.Context, dpr *entity.DynamicPricingRule) error
	Delete(ctx context.Context, id int64) error
}

type dynamicPricingRuleRepository struct {
	db *sql.DB
}

func NewDynamicPricingRuleRepository(db *sql.DB) DynamicPricingRuleRepository {
	return &dynamicPricingRuleRepository{db: db}
}

func (r *dynamicPricingRuleRepository) Create(ctx context.Context, dpr *entity.DynamicPricingRule) error {
	err := r.db.QueryRowContext(ctx, `
		INSERT INTO dynamic_pricing_rules (restaurant_id, rule_name, multiplier, start_time, end_time, active, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, now())
		RETURNING id, created_at
	`, dpr.RestaurantID, dpr.RuleName, dpr.Multiplier, dpr.StartTime, dpr.EndTime, dpr.Active).Scan(&dpr.ID, &dpr.CreatedAt)
	return err
}

func (r *dynamicPricingRuleRepository) FindByID(ctx context.Context, id int64) (*entity.DynamicPricingRule, error) {
	var dpr entity.DynamicPricingRule
	err := r.db.QueryRowContext(ctx, `SELECT id, restaurant_id, rule_name, multiplier, start_time, end_time, active, created_at FROM dynamic_pricing_rules WHERE id = $1`, id).Scan(&dpr.ID, &dpr.RestaurantID, &dpr.RuleName, &dpr.Multiplier, &dpr.StartTime, &dpr.EndTime, &dpr.Active, &dpr.CreatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &dpr, nil
}

func (r *dynamicPricingRuleRepository) FindByRestaurantID(ctx context.Context, restaurantID int64, activeOnly bool) ([]*entity.DynamicPricingRule, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id, restaurant_id, rule_name, multiplier, start_time, end_time, active, created_at FROM dynamic_pricing_rules WHERE restaurant_id = $1 ORDER BY created_at DESC`, restaurantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var rules []*entity.DynamicPricingRule
	for rows.Next() {
		var dpr entity.DynamicPricingRule
		if err := rows.Scan(&dpr.ID, &dpr.RestaurantID, &dpr.RuleName, &dpr.Multiplier, &dpr.StartTime, &dpr.EndTime, &dpr.Active, &dpr.CreatedAt); err != nil {
			return nil, err
		}
		rules = append(rules, &dpr)
	}
	return rules, nil
}

func (r *dynamicPricingRuleRepository) Update(ctx context.Context, dpr *entity.DynamicPricingRule) error {
	_, err := r.db.ExecContext(ctx, `UPDATE dynamic_pricing_rules SET rule_name = $2, multiplier = $3, start_time = $4, end_time = $5, active = $6 WHERE id = $1`, dpr.ID, dpr.RuleName, dpr.Multiplier, dpr.StartTime, dpr.EndTime, dpr.Active)
	return err
}

func (r *dynamicPricingRuleRepository) Delete(ctx context.Context, id int64) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM dynamic_pricing_rules WHERE id = $1`, id)
	return err
}

// ExperimentExposureRepository provides experiment exposure data access.
type ExperimentExposureRepository interface {
	Create(ctx context.Context, ee *entity.ExperimentExposure) error
	FindByID(ctx context.Context, id int64) (*entity.ExperimentExposure, error)
	FindByExperiment(ctx context.Context, experimentKey string, offset, limit int) ([]*entity.ExperimentExposure, error)
	FindByUser(ctx context.Context, userID int64, offset, limit int) ([]*entity.ExperimentExposure, error)
}

type experimentExposureRepository struct {
	db *sql.DB
}

func NewExperimentExposureRepository(db *sql.DB) ExperimentExposureRepository {
	return &experimentExposureRepository{db: db}
}

func (r *experimentExposureRepository) Create(ctx context.Context, ee *entity.ExperimentExposure) error {
	err := r.db.QueryRowContext(ctx, `
		INSERT INTO experiment_exposures (experiment_key, user_id, variant, bucket, exposed_at)
		VALUES ($1, $2, $3, $4, now())
		RETURNING id, created_at
	`, ee.ExperimentKey, ee.UserID, ee.Variant, ee.Bucket).Scan(&ee.ID, &ee.CreatedAt)
	return err
}

func (r *experimentExposureRepository) FindByID(ctx context.Context, id int64) (*entity.ExperimentExposure, error) {
	var ee entity.ExperimentExposure
	err := r.db.QueryRowContext(ctx, `SELECT id, experiment_key, user_id, variant, bucket, exposed_at FROM experiment_exposures WHERE id = $1`, id).Scan(&ee.ID, &ee.ExperimentKey, &ee.UserID, &ee.Variant, &ee.Bucket, &ee.ExposedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &ee, nil
}

func (r *experimentExposureRepository) FindByExperiment(ctx context.Context, experimentKey string, offset, limit int) ([]*entity.ExperimentExposure, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id, experiment_key, user_id, variant, bucket, exposed_at FROM experiment_exposures WHERE experiment_key = $1 ORDER BY exposed_at DESC LIMIT $2 OFFSET $3`, experimentKey, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var exposures []*entity.ExperimentExposure
	for rows.Next() {
		var ee entity.ExperimentExposure
		if err := rows.Scan(&ee.ID, &ee.ExperimentKey, &ee.UserID, &ee.Variant, &ee.Bucket, &ee.ExposedAt); err != nil {
			return nil, err
		}
		exposures = append(exposures, &ee)
	}
	return exposures, nil
}

func (r *experimentExposureRepository) FindByUser(ctx context.Context, userID int64, offset, limit int) ([]*entity.ExperimentExposure, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id, experiment_key, user_id, variant, bucket, exposed_at FROM experiment_exposures WHERE user_id = $1 ORDER BY exposed_at DESC LIMIT $2 OFFSET $3`, userID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var exposures []*entity.ExperimentExposure
	for rows.Next() {
		var ee entity.ExperimentExposure
		if err := rows.Scan(&ee.ID, &ee.ExperimentKey, &ee.UserID, &ee.Variant, &ee.Bucket, &ee.ExposedAt); err != nil {
			return nil, err
		}
		exposures = append(exposures, &ee)
	}
	return exposures, nil
}

// CampaignUsageRepository provides campaign usage data access.
type CampaignUsageRepository interface {
	Create(ctx context.Context, cu *entity.CampaignUsage) error
	FindByID(ctx context.Context, id int64) (*entity.CampaignUsage, error)
	FindByCampaignID(ctx context.Context, campaignID int64, offset, limit int) ([]*entity.CampaignUsage, error)
	FindByCustomerID(ctx context.Context, customerID int64, offset, limit int) ([]*entity.CampaignUsage, error)
}

type campaignUsageRepository struct {
	db *sql.DB
}

func NewCampaignUsageRepository(db *sql.DB) CampaignUsageRepository {
	return &campaignUsageRepository{db: db}
}

func (r *campaignUsageRepository) Create(ctx context.Context, cu *entity.CampaignUsage) error {
	err := r.db.QueryRowContext(ctx, `
		INSERT INTO campaign_usages (campaign_id, customer_id, order_id, used_at)
		VALUES ($1, $2, $3, now())
		RETURNING id, used_at
	`, cu.CampaignID, cu.CustomerID, cu.OrderID).Scan(&cu.ID, &cu.UsedAt)
	return err
}

func (r *campaignUsageRepository) FindByID(ctx context.Context, id int64) (*entity.CampaignUsage, error) {
	var cu entity.CampaignUsage
	err := r.db.QueryRowContext(ctx, `SELECT id, campaign_id, customer_id, order_id, used_at FROM campaign_usages WHERE id = $1`, id).Scan(&cu.ID, &cu.CampaignID, &cu.CustomerID, &cu.OrderID, &cu.UsedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &cu, nil
}

func (r *campaignUsageRepository) FindByCampaignID(ctx context.Context, campaignID int64, offset, limit int) ([]*entity.CampaignUsage, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id, campaign_id, customer_id, order_id, used_at FROM campaign_usages WHERE campaign_id = $1 ORDER BY used_at DESC LIMIT $2 OFFSET $3`, campaignID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var usages []*entity.CampaignUsage
	for rows.Next() {
		var cu entity.CampaignUsage
		if err := rows.Scan(&cu.ID, &cu.CampaignID, &cu.CustomerID, &cu.OrderID, &cu.UsedAt); err != nil {
			return nil, err
		}
		usages = append(usages, &cu)
	}
	return usages, nil
}

func (r *campaignUsageRepository) FindByCustomerID(ctx context.Context, customerID int64, offset, limit int) ([]*entity.CampaignUsage, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id, campaign_id, customer_id, order_id, used_at FROM campaign_usages WHERE customer_id = $1 ORDER BY used_at DESC LIMIT $2 OFFSET $3`, customerID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var usages []*entity.CampaignUsage
	for rows.Next() {
		var cu entity.CampaignUsage
		if err := rows.Scan(&cu.ID, &cu.CampaignID, &cu.CustomerID, &cu.OrderID, &cu.UsedAt); err != nil {
			return nil, err
		}
		usages = append(usages, &cu)
	}
	return usages, nil
}

// MenuItemRatingRepository provides menu item rating data access.
type MenuItemRatingRepository interface {
	Create(ctx context.Context, mir *entity.MenuItemRating) error
	FindByID(ctx context.Context, id int64) (*entity.MenuItemRating, error)
	FindByMenuItemID(ctx context.Context, menuItemID int64, offset, limit int) ([]*entity.MenuItemRating, error)
	FindByCustomerID(ctx context.Context, customerID int64, offset, limit int) ([]*entity.MenuItemRating, error)
}

type menuItemRatingRepository struct {
	db *sql.DB
}

func NewMenuItemRatingRepository(db *sql.DB) MenuItemRatingRepository {
	return &menuItemRatingRepository{db: db}
}

func (r *menuItemRatingRepository) Create(ctx context.Context, mir *entity.MenuItemRating) error {
	err := r.db.QueryRowContext(ctx, `
		INSERT INTO menu_item_ratings (menu_item_id, customer_id, rating, created_at)
		VALUES ($1, $2, $3, now())
		RETURNING id, created_at
	`, mir.MenuItemID, mir.CustomerID, mir.Rating).Scan(&mir.ID, &mir.CreatedAt)
	return err
}

func (r *menuItemRatingRepository) FindByID(ctx context.Context, id int64) (*entity.MenuItemRating, error) {
	var mir entity.MenuItemRating
	err := r.db.QueryRowContext(ctx, `SELECT id, menu_item_id, customer_id, rating, created_at FROM menu_item_ratings WHERE id = $1`, id).Scan(&mir.ID, &mir.MenuItemID, &mir.CustomerID, &mir.Rating, &mir.CreatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &mir, nil
}

func (r *menuItemRatingRepository) FindByMenuItemID(ctx context.Context, menuItemID int64, offset, limit int) ([]*entity.MenuItemRating, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id, menu_item_id, customer_id, rating, created_at FROM menu_item_ratings WHERE menu_item_id = $1 ORDER BY created_at DESC LIMIT $2 OFFSET $3`, menuItemID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var ratings []*entity.MenuItemRating
	for rows.Next() {
		var mir entity.MenuItemRating
		if err := rows.Scan(&mir.ID, &mir.MenuItemID, &mir.CustomerID, &mir.Rating, &mir.CreatedAt); err != nil {
			return nil, err
		}
		ratings = append(ratings, &mir)
	}
	return ratings, nil
}

func (r *menuItemRatingRepository) FindByCustomerID(ctx context.Context, customerID int64, offset, limit int) ([]*entity.MenuItemRating, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id, menu_item_id, customer_id, rating, created_at FROM menu_item_ratings WHERE customer_id = $1 ORDER BY created_at DESC LIMIT $2 OFFSET $3`, customerID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var ratings []*entity.MenuItemRating
	for rows.Next() {
		var mir entity.MenuItemRating
		if err := rows.Scan(&mir.ID, &mir.MenuItemID, &mir.CustomerID, &mir.Rating, &mir.CreatedAt); err != nil {
			return nil, err
		}
		ratings = append(ratings, &mir)
	}
	return ratings, nil
}
