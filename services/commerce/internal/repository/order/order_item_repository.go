package order

import (
	"context"
	"fmt"

	order_domain "github.com/bhukkad/commerce/internal/domain/order"
)

// OrderItemRepositoryInterface defines order item repository operations.
type OrderItemRepositoryInterface interface {
	CreateOrderItem(ctx context.Context, item *order_domain.OrderItem) error
	GetOrderItems(ctx context.Context, orderID int64) ([]*order_domain.OrderItem, error)
	UpdateOrderItem(ctx context.Context, item *order_domain.OrderItem) error
	DeleteOrderItem(ctx context.Context, itemID int64) error
}

func (r *Repository) createOrderItemWithQuerier(ctx context.Context, q querier, item *order_domain.OrderItem) error {
	query := `
		INSERT INTO order_items (order_id, menu_item_id, menu_item_uuid, item_name, unit_price, quantity, special_instructions)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, created_at
	`
	err := q.QueryRow(ctx, query,
		item.OrderID, item.MenuItemID, item.MenuItemUUID, item.ItemName, item.UnitPrice,
		item.Quantity, item.SpecialInstructions,
	).Scan(&item.ID, &item.CreatedAt)
	if err != nil {
		return fmt.Errorf("failed to create order item: %w", err)
	}
	return nil
}

func (r *Repository) CreateOrderItem(ctx context.Context, item *order_domain.OrderItem) error {
	ctx, cancel := r.withTimeout(ctx)
	defer cancel()
	return r.createOrderItemWithQuerier(ctx, r.db, item)
}

func (r *Repository) GetOrderItems(ctx context.Context, orderID int64) ([]*order_domain.OrderItem, error) {
	ctx, cancel := r.withTimeout(ctx)
	defer cancel()

	query := `
		SELECT id, order_id, menu_item_id, item_name, unit_price, quantity, special_instructions, created_at
		FROM order_items WHERE order_id = $1 ORDER BY created_at
	`
	rows, err := r.db.Query(ctx, query, orderID)
	if err != nil {
		return nil, fmt.Errorf("failed to get order items: %w", err)
	}
	defer rows.Close()

	var items []*order_domain.OrderItem
	for rows.Next() {
		var item order_domain.OrderItem
		err := rows.Scan(
			&item.ID, &item.OrderID, &item.MenuItemID, &item.ItemName,
			&item.UnitPrice, &item.Quantity, &item.SpecialInstructions, &item.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan order item: %w", err)
		}
		items = append(items, &item)
	}
	return items, nil
}

func (r *Repository) UpdateOrderItem(ctx context.Context, item *order_domain.OrderItem) error {
	ctx, cancel := r.withTimeout(ctx)
	defer cancel()

	query := `
		UPDATE order_items SET menu_item_id=$1, item_name=$2, unit_price=$3, quantity=$4, special_instructions=$5
		WHERE id=$6
	`
	cmdTag, err := r.db.Exec(ctx, query,
		item.MenuItemID, item.ItemName, item.UnitPrice, item.Quantity,
		item.SpecialInstructions, item.ID,
	)
	if err != nil {
		return fmt.Errorf("failed to update order item: %w", err)
	}
	if cmdTag.RowsAffected() == 0 {
		return fmt.Errorf("order item not found: %d", item.ID)
	}
	return nil
}

func (r *Repository) DeleteOrderItem(ctx context.Context, itemID int64) error {
	ctx, cancel := r.withTimeout(ctx)
	defer cancel()

	query := `DELETE FROM order_items WHERE id = $1`
	cmdTag, err := r.db.Exec(ctx, query, itemID)
	if err != nil {
		return fmt.Errorf("failed to delete order item: %w", err)
	}
	if cmdTag.RowsAffected() == 0 {
		return fmt.Errorf("order item not found: %d", itemID)
	}
	return nil
}
