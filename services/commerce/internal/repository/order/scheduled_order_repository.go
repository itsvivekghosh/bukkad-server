package order

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/bhukkad/commerce/internal/domain/order"
	"github.com/google/uuid"
)

// ScheduledOrderRepositoryInterface defines scheduled order repository operations.
type ScheduledOrderRepositoryInterface interface {
	CreateScheduledOrder(ctx context.Context, so *order.ScheduledOrder) (*order.ScheduledOrder, error)
	GetScheduledOrder(ctx context.Context, id uuid.UUID) (*order.ScheduledOrder, error)
	UpdateScheduledOrder(ctx context.Context, so *order.ScheduledOrder) error
	ListScheduledOrders(ctx context.Context, customerID int64) ([]*order.ScheduledOrder, error)
	GetDueScheduledOrders(ctx context.Context) ([]*order.ScheduledOrder, error)
}

func (r *Repository) CreateScheduledOrder(ctx context.Context, so *order.ScheduledOrder) (*order.ScheduledOrder, error) {
	ctx, cancel := r.withTimeout(ctx)
	defer cancel()

	query := `
		INSERT INTO scheduled_orders (
			customer_id, restaurant_id, items, fulfillment_type, scheduled_at,
			delivery_address_id, special_instructions, status, created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, NOW(), NOW())
		RETURNING id, created_at, updated_at
	`
	itemsJSON, _ := json.Marshal(so.Items)
	err := r.db.QueryRow(ctx, query,
		so.CustomerID, so.RestaurantID, itemsJSON, so.FulfillmentType, so.ScheduledAt,
		so.DeliveryAddressID, so.SpecialInstructions, so.Status,
	).Scan(&so.ID, &so.CreatedAt, &so.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("create scheduled order: %w", err)
	}
	return so, nil
}

func (r *Repository) GetScheduledOrder(ctx context.Context, id uuid.UUID) (*order.ScheduledOrder, error) {
	ctx, cancel := r.withTimeout(ctx)
	defer cancel()

	query := `SELECT id, customer_id, restaurant_id, items, fulfillment_type, scheduled_at, delivery_address_id, special_instructions, status, created_at, updated_at FROM scheduled_orders WHERE id = $1`
	var so order.ScheduledOrder
	var itemsJSON []byte
	err := r.db.QueryRow(ctx, query, id).Scan(
		&so.ID, &so.CustomerID, &so.RestaurantID, &itemsJSON, &so.FulfillmentType,
		&so.ScheduledAt, &so.DeliveryAddressID, &so.SpecialInstructions, &so.Status,
		&so.CreatedAt, &so.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	json.Unmarshal(itemsJSON, &so.Items)
	return &so, nil
}

func (r *Repository) UpdateScheduledOrder(ctx context.Context, so *order.ScheduledOrder) error {
	ctx, cancel := r.withTimeout(ctx)
	defer cancel()

	query := `
		UPDATE scheduled_orders SET
			items = $2, fulfillment_type = $3, scheduled_at = $4,
			delivery_address_id = $5, special_instructions = $6, status = $7, updated_at = NOW()
		WHERE id = $1
	`
	itemsJSON, _ := json.Marshal(so.Items)
	_, err := r.db.Exec(ctx, query, so.ID, itemsJSON, so.FulfillmentType, so.ScheduledAt,
		so.DeliveryAddressID, so.SpecialInstructions, so.Status)
	return err
}

func (r *Repository) ListScheduledOrders(ctx context.Context, customerID int64) ([]*order.ScheduledOrder, error) {
	ctx, cancel := r.withTimeout(ctx)
	defer cancel()

	query := `SELECT id, customer_id, restaurant_id, items, fulfillment_type, scheduled_at, delivery_address_id, special_instructions, status, created_at, updated_at FROM scheduled_orders WHERE customer_id = $1 ORDER BY scheduled_at ASC`
	rows, err := r.db.Query(ctx, query, customerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var orders []*order.ScheduledOrder
	for rows.Next() {
		var so order.ScheduledOrder
		var itemsJSON []byte
		err := rows.Scan(
			&so.ID, &so.CustomerID, &so.RestaurantID, &itemsJSON, &so.FulfillmentType,
			&so.ScheduledAt, &so.DeliveryAddressID, &so.SpecialInstructions, &so.Status,
			&so.CreatedAt, &so.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		json.Unmarshal(itemsJSON, &so.Items)
		orders = append(orders, &so)
	}
	return orders, rows.Err()
}

func (r *Repository) GetDueScheduledOrders(ctx context.Context) ([]*order.ScheduledOrder, error) {
	ctx, cancel := r.withTimeout(ctx)
	defer cancel()

	query := `SELECT id, customer_id, restaurant_id, items, fulfillment_type, scheduled_at, delivery_address_id, special_instructions, status, created_at, updated_at FROM scheduled_orders WHERE status = 'PENDING' AND scheduled_at <= NOW() ORDER BY scheduled_at ASC`
	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var orders []*order.ScheduledOrder
	for rows.Next() {
		var so order.ScheduledOrder
		var itemsJSON []byte
		err := rows.Scan(
			&so.ID, &so.CustomerID, &so.RestaurantID, &itemsJSON, &so.FulfillmentType,
			&so.ScheduledAt, &so.DeliveryAddressID, &so.SpecialInstructions, &so.Status,
			&so.CreatedAt, &so.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		json.Unmarshal(itemsJSON, &so.Items)
		orders = append(orders, &so)
	}
	return orders, rows.Err()
}