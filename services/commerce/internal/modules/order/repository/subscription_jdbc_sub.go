package repository

import (
	"context"
	"fmt"

	"github.com/bhukkad/commerce/internal/modules/order/entity"
	"github.com/bhukkad/commerce/pkg/pagination"
	"github.com/google/uuid"
)

// CreateSubscription creates a new subscription.
func (r *SubscriptionJDBCRepository) CreateSubscription(ctx context.Context, sub *entity.Subscription) (*entity.Subscription, error) {
	query := `
		INSERT INTO subscriptions (id, customer_id, restaurant_id, status, items_json, fulfillment_type, scheduled_at, delivery_address_id, special_instructions)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		RETURNING created_at, updated_at
	`
	err := r.client.QueryRow(ctx, query,
		sub.ID, sub.CustomerID, sub.RestaurantID, sub.Status, sub.ItemsJSON,
		sub.FulfillmentType, sub.ScheduledAt, sub.DeliveryAddressID, sub.SpecialInstructions,
	).Scan(&sub.CreatedAt, &sub.UpdatedAt)
	return sub, err
}

// GetSubscriptionByID retrieves a subscription by ID.
func (r *SubscriptionJDBCRepository) GetSubscriptionByID(ctx context.Context, id uuid.UUID) (*entity.Subscription, error) {
	query := `SELECT id, customer_id, restaurant_id, status, items_json, fulfillment_type, scheduled_at, delivery_address_id, special_instructions, created_at, updated_at FROM subscriptions WHERE id = $1`
	return r.scanSubscription(r.client.QueryRow(ctx, query, id))
}

// GetSubscriptionsByUserID retrieves subscriptions by user ID.
func (r *SubscriptionJDBCRepository) GetSubscriptionsByUserID(ctx context.Context, userID int64) ([]*entity.Subscription, error) {
	query := `SELECT id, customer_id, restaurant_id, status, items_json, fulfillment_type, scheduled_at, delivery_address_id, special_instructions, created_at, updated_at FROM subscriptions WHERE customer_id = $1`
	rows, err := r.client.Query(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var subs []*entity.Subscription
	for rows.Next() {
		sub, err := r.scanSubscriptionRow(rows)
		if err != nil {
			return nil, err
		}
		subs = append(subs, sub)
	}
	return subs, nil
}

// UpdateSubscription updates a subscription.
func (r *SubscriptionJDBCRepository) UpdateSubscription(ctx context.Context, sub *entity.Subscription) error {
	query := `
		UPDATE subscriptions SET customer_id = $2, restaurant_id = $3, status = $4, items_json = $5, fulfillment_type = $6, scheduled_at = $7, delivery_address_id = $8, special_instructions = $9, updated_at = NOW()
		WHERE id = $1
	`
	_, err := r.client.Exec(ctx, query,
		sub.ID, sub.CustomerID, sub.RestaurantID, sub.Status, sub.ItemsJSON,
		sub.FulfillmentType, sub.ScheduledAt, sub.DeliveryAddressID, sub.SpecialInstructions,
	)
	return err
}

// DeleteSubscription deletes a subscription.
func (r *SubscriptionJDBCRepository) DeleteSubscription(ctx context.Context, id uuid.UUID) error {
	query := `DELETE FROM subscriptions WHERE id = $1`
	_, err := r.client.Exec(ctx, query, id)
	return err
}

// ListSubscriptions retrieves subscriptions with filtering and pagination.
func (r *SubscriptionJDBCRepository) ListSubscriptions(ctx context.Context, filter SubscriptionFilter) ([]*entity.Subscription, pagination.PageResponse, error) {
	whereClause := "WHERE 1=1"
	args := []interface{}{}
	argIndex := 1

	if filter.UserID != nil {
		whereClause += fmt.Sprintf(" AND customer_id = $%d", argIndex)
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

	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM subscriptions %s", whereClause)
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
		SELECT id, customer_id, restaurant_id, status, items_json, fulfillment_type, scheduled_at, delivery_address_id, special_instructions, created_at, updated_at
		FROM subscriptions %s ORDER BY created_at DESC LIMIT $%d OFFSET $%d
	`, whereClause, argIndex, argIndex+1)
	args = append(args, size, offset)

	rows, err := r.client.Query(ctx, selectQuery, args...)
	if err != nil {
		return nil, pagination.PageResponse{}, err
	}
	defer rows.Close()

	var subs []*entity.Subscription
	for rows.Next() {
		sub, err := r.scanSubscriptionRow(rows)
		if err != nil {
			return nil, pagination.PageResponse{}, err
		}
		subs = append(subs, sub)
	}

	pageResp := pagination.NewPageResponse(page, size, total)
	return subs, pageResp, nil
}

