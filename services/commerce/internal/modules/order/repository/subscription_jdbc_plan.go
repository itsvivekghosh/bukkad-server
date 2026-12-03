package repository

import (
	"context"
	"fmt"

	"github.com/bhukkad/commerce/internal/infrastructure/database"
	"github.com/bhukkad/commerce/internal/modules/order/entity"
	"github.com/bhukkad/commerce/pkg/pagination"
)

// SubscriptionJDBCRepository implements SubscriptionRepository using native SQL.
type SubscriptionJDBCRepository struct {
	client *database.SQLClient
}

// NewSubscriptionJDBCRepository creates a new SubscriptionJDBCRepository.
func NewSubscriptionJDBCRepository(client *database.SQLClient) *SubscriptionJDBCRepository {
	return &SubscriptionJDBCRepository{client: client}
}

// CreateSubscriptionPlan creates a new subscription plan.
func (r *SubscriptionJDBCRepository) CreateSubscriptionPlan(ctx context.Context, plan *entity.SubscriptionPlan) (*entity.SubscriptionPlan, error) {
	query := `
		INSERT INTO subscription_plans (user_id, restaurant_id, title, items_json, weekday, delivery_time, delivery_address_id, payment_method, status, start_date)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		RETURNING id, created_at, updated_at
	`
	err := r.client.QueryRow(ctx, query,
		plan.UserID, plan.RestaurantID, plan.Title, plan.ItemsJSON, plan.Weekday,
		plan.DeliveryTime, plan.DeliveryAddressID, plan.PaymentMethod, plan.Status, plan.StartDate,
	).Scan(&plan.ID, &plan.CreatedAt, &plan.UpdatedAt)
	return plan, err
}

// GetSubscriptionPlanByID retrieves a subscription plan by ID.
func (r *SubscriptionJDBCRepository) GetSubscriptionPlanByID(ctx context.Context, id int64) (*entity.SubscriptionPlan, error) {
	query := `SELECT id, user_id, restaurant_id, title, items_json, weekday, delivery_time, delivery_address_id, payment_method, status, start_date, next_delivery_date, created_at, updated_at FROM subscription_plans WHERE id = $1 AND deleted_at IS NULL`
	return r.scanSubscriptionPlan(r.client.QueryRow(ctx, query, id))
}

// GetSubscriptionPlansByUserID retrieves subscription plans by user ID.
func (r *SubscriptionJDBCRepository) GetSubscriptionPlansByUserID(ctx context.Context, userID int64) ([]*entity.SubscriptionPlan, error) {
	query := `SELECT id, user_id, restaurant_id, title, items_json, weekday, delivery_time, delivery_address_id, payment_method, status, start_date, next_delivery_date, created_at, updated_at FROM subscription_plans WHERE user_id = $1 AND deleted_at IS NULL`
	rows, err := r.client.Query(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return r.scanSubscriptionPlans(rows)
}

// UpdateSubscriptionPlan updates a subscription plan.
func (r *SubscriptionJDBCRepository) UpdateSubscriptionPlan(ctx context.Context, plan *entity.SubscriptionPlan) error {
	query := `
		UPDATE subscription_plans SET user_id = $2, restaurant_id = $3, title = $4, items_json = $5, weekday = $6, delivery_time = $7, delivery_address_id = $8, payment_method = $9, status = $10, start_date = $11, next_delivery_date = $12, updated_at = NOW()
		WHERE id = $1
	`
	_, err := r.client.Exec(ctx, query,
		plan.ID, plan.UserID, plan.RestaurantID, plan.Title, plan.ItemsJSON, plan.Weekday,
		plan.DeliveryTime, plan.DeliveryAddressID, plan.PaymentMethod, plan.Status, plan.StartDate, plan.NextDeliveryDate,
	)
	return err
}

// DeleteSubscriptionPlan deletes a subscription plan.
func (r *SubscriptionJDBCRepository) DeleteSubscriptionPlan(ctx context.Context, id int64) error {
	query := `UPDATE subscription_plans SET deleted_at = NOW() WHERE id = $1`
	_, err := r.client.Exec(ctx, query, id)
	return err
}

// ListSubscriptionPlans retrieves subscription plans with filtering and pagination.
func (r *SubscriptionJDBCRepository) ListSubscriptionPlans(ctx context.Context, filter SubscriptionFilter) ([]*entity.SubscriptionPlan, pagination.PageResponse, error) {
	whereClause := "WHERE deleted_at IS NULL"
	args := []interface{}{}
	argIndex := 1

	if filter.UserID != nil {
		whereClause += fmt.Sprintf(" AND user_id = $%d", argIndex)
		args = append(args, *filter.UserID)
		argIndex++
	}
	if filter.RestaurantID != nil {
		whereClause += fmt.Sprintf(" AND restaurant_id = $%d", argIndex)
		args = append(args, *filter.RestaurantID)
		argIndex++
	}
	if filter.Status != nil {
		whereClause += fmt.Sprintf(" AND status = $%d", argIndex)
		args = append(args, *filter.Status)
		argIndex++
	}

	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM subscription_plans %s", whereClause)
	var total int64
	if err := r.client.QueryRow(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, pagination.PageResponse{}, err
	}

	page := filter.Page
	if page < 1 {
		page = 1
	}
	size := filter.Size
	if size < 1 || size > 100 {
		size = 20
	}
	offset := (page - 1) * size

	selectQuery := fmt.Sprintf(`
		SELECT id, user_id, restaurant_id, title, items_json, weekday, delivery_time, delivery_address_id, payment_method, status, start_date, next_delivery_date, created_at, updated_at
		FROM subscription_plans %s ORDER BY created_at DESC LIMIT $%d OFFSET $%d
	`, whereClause, argIndex, argIndex+1)
	args = append(args, size, offset)

	rows, err := r.client.Query(ctx, selectQuery, args...)
	if err != nil {
		return nil, pagination.PageResponse{}, err
	}
	defer rows.Close()

	var plans []*entity.SubscriptionPlan
	for rows.Next() {
		plan, err := r.scanSubscriptionPlanRow(rows)
		if err != nil {
			return nil, pagination.PageResponse{}, err
		}
		plans = append(plans, plan)
	}

	pageResp := pagination.NewPageResponse(page, size, total)
	return plans, pageResp, nil
}

