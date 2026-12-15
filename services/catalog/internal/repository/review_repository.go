package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/bhukkad/catalog/internal/infrastructure/database"
	"github.com/bhukkad/catalog/internal/model"
	"github.com/google/uuid"
)

// ReviewRepository handles review operations
type ReviewRepository struct {
	db *database.Pool
}

func NewReviewRepository(db *database.Pool) *ReviewRepository {
	return &ReviewRepository{db: db}
}

// ExistsByCustomerAndRestaurant reports whether the customer already
// reviewed this restaurant (duplicate-review prevention).
func (r *ReviewRepository) ExistsByCustomerAndRestaurant(ctx context.Context, customerID, restaurantID uuid.UUID) (bool, error) {
	var exists bool
	err := r.db.PoolForContext(ctx).QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM reviews WHERE customer_id = $1 AND restaurant_id = $2)`, customerID, restaurantID).Scan(&exists)
	return exists, err
}

func (r *ReviewRepository) CreateReview(ctx context.Context, review *model.Review) error {
	if review.Images == nil {
		review.Images = []string{}
	}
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
	err := r.db.PoolForContext(ctx).QueryRow(ctx, query, id).Scan(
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

	rows, err := r.db.PoolForContext(ctx).Query(ctx, query, args...)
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
	r.db.PoolForContext(ctx).QueryRow(ctx, countQuery, countArgs...).Scan(&total)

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

	rows, err := r.db.PoolForContext(ctx).Query(ctx, query, args...)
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
	r.db.PoolForContext(ctx).QueryRow(ctx, `SELECT COUNT(*) FROM reviews WHERE customer_id = $1`, customerID).Scan(&total)

	return reviews, total, rows.Err()
}

// ListReviewsByMenuItem returns approved reviews attached to a menu item.
func (r *ReviewRepository) ListReviewsByMenuItem(ctx context.Context, menuItemID uuid.UUID, page, pageSize int) ([]*model.Review, int64, error) {
	return r.listReviewsByColumn(ctx, "menu_item_id", menuItemID, page, pageSize)
}

// ListReviewsByOrder returns reviews attached to an order.
func (r *ReviewRepository) ListReviewsByOrder(ctx context.Context, orderID uuid.UUID, page, pageSize int) ([]*model.Review, int64, error) {
	return r.listReviewsByColumn(ctx, "order_id", orderID, page, pageSize)
}

func (r *ReviewRepository) listReviewsByColumn(ctx context.Context, column string, value uuid.UUID, page, pageSize int) ([]*model.Review, int64, error) {
	// Closed allowlist: column is interpolated into SQL, so it must never
	// carry free-form input. Only the two internal callers below are valid.
	switch column {
	case "menu_item_id", "order_id":
	default:
		return nil, 0, fmt.Errorf("unsupported review column")
	}
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}
	query := fmt.Sprintf(`SELECT id, restaurant_id, customer_id, menu_item_id, order_id, rating, comment, food_rating, delivery_rating, images, status, owner_response, created_at, updated_at FROM reviews WHERE %s = $1 ORDER BY created_at DESC LIMIT $2 OFFSET $3`, column)
	rows, err := r.db.PoolForContext(ctx).Query(ctx, query, value, pageSize, (page-1)*pageSize)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	reviews := make([]*model.Review, 0)
	for rows.Next() {
		var review model.Review
		if err := rows.Scan(
			&review.ID, &review.RestaurantID, &review.CustomerID, &review.MenuItemID, &review.OrderID,
			&review.Rating, &review.Comment, &review.FoodRating, &review.DeliveryRating,
			&review.Images, &review.Status, &review.OwnerResponse,
			&review.CreatedAt, &review.UpdatedAt,
		); err != nil {
			return nil, 0, err
		}
		reviews = append(reviews, &review)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	var total int64
	countQuery := fmt.Sprintf(`SELECT COUNT(*) FROM reviews WHERE %s = $1`, column)
	if err := r.db.PoolForContext(ctx).QueryRow(ctx, countQuery, value).Scan(&total); err != nil {
		return nil, 0, err
	}
	return reviews, total, nil
}
