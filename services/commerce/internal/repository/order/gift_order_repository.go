package order

import (
	"context"
	"fmt"

	"github.com/bhukkad/commerce/internal/domain/order"
)

// GiftOrderRepositoryInterface defines gift order repository operations.
type GiftOrderRepositoryInterface interface {
	CreateGiftOrder(ctx context.Context, g *order.GiftOrder) (*order.GiftOrder, error)
	GetGiftOrder(ctx context.Context, id int64) (*order.GiftOrder, error)
	UpdateGiftOrder(ctx context.Context, g *order.GiftOrder) error
	ListGiftOrders(ctx context.Context, customerID int64) ([]*order.GiftOrder, error)
}

func (r *Repository) CreateGiftOrder(ctx context.Context, g *order.GiftOrder) (*order.GiftOrder, error) {
	ctx, cancel := r.withTimeout(ctx)
	defer cancel()

	query := `
		INSERT INTO gift_orders (
			order_id, sender_user_id, recipient_name, recipient_phone, recipient_address_id, message, created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, NOW(), NOW())
		RETURNING id, created_at, updated_at
	`
	err := r.db.QueryRow(ctx, query,
		g.OrderID, g.SenderUserID, g.RecipientName, g.RecipientPhone, g.RecipientAddressID, g.Message,
	).Scan(&g.ID, &g.CreatedAt, &g.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("create gift order: %w", err)
	}
	return g, nil
}

func (r *Repository) GetGiftOrder(ctx context.Context, id int64) (*order.GiftOrder, error) {
	ctx, cancel := r.withTimeout(ctx)
	defer cancel()

	query := `SELECT id, order_id, sender_user_id, recipient_name, recipient_phone, recipient_address_id, message, created_at, updated_at FROM gift_orders WHERE id = $1`
	var g order.GiftOrder
	err := r.db.QueryRow(ctx, query, id).Scan(
		&g.ID, &g.OrderID, &g.SenderUserID, &g.RecipientName, &g.RecipientPhone,
		&g.RecipientAddressID, &g.Message, &g.CreatedAt, &g.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &g, nil
}

func (r *Repository) UpdateGiftOrder(ctx context.Context, g *order.GiftOrder) error {
	ctx, cancel := r.withTimeout(ctx)
	defer cancel()

	query := `
		UPDATE gift_orders SET
			recipient_name = $2, recipient_phone = $3, recipient_address_id = $4,
			message = $5, updated_at = NOW()
		WHERE id = $1
	`
	_, err := r.db.Exec(ctx, query, g.ID, g.RecipientName, g.RecipientPhone,
		g.RecipientAddressID, g.Message)
	return err
}

func (r *Repository) ListGiftOrders(ctx context.Context, customerID int64) ([]*order.GiftOrder, error) {
	ctx, cancel := r.withTimeout(ctx)
	defer cancel()

	query := `SELECT id, order_id, sender_user_id, recipient_name, recipient_phone, recipient_address_id, message, created_at, updated_at FROM gift_orders WHERE sender_user_id = $1 ORDER BY created_at DESC`
	rows, err := r.db.Query(ctx, query, customerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var orders []*order.GiftOrder
	for rows.Next() {
		var g order.GiftOrder
		err := rows.Scan(
			&g.ID, &g.OrderID, &g.SenderUserID, &g.RecipientName, &g.RecipientPhone,
			&g.RecipientAddressID, &g.Message, &g.CreatedAt, &g.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		orders = append(orders, &g)
	}
	return orders, rows.Err()
}