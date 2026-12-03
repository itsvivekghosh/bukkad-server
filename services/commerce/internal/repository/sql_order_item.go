package repository

import (
	"context"
	"database/sql"
	"time"

	"github.com/bhukkad/commerce/internal/entity"
)

// SQLOrderItemRepository is a PostgreSQL-backed OrderItemRepository.
type SQLOrderItemRepository struct {
	db *sql.DB
}

// NewSQLOrderItemRepository creates a new SQL-backed OrderItemRepository.
func NewSQLOrderItemRepository(db *sql.DB) *SQLOrderItemRepository {
	return &SQLOrderItemRepository{db: db}
}

func (r *SQLOrderItemRepository) Create(ctx context.Context, item *entity.OrderItem) error {
	if item.CreatedAt.IsZero() {
		item.CreatedAt = time.Now().UTC()
	}
	return r.db.QueryRowContext(ctx, `
		INSERT INTO order_items (id, order_id, menu_item_id, item_name, quantity, unit_price, total_price, created_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8)
		RETURNING id, created_at
	`, item.ID, item.OrderID, item.MenuItemID, item.ItemName, item.Quantity, item.UnitPrice, item.TotalPrice, item.CreatedAt).
		Scan(&item.ID, &item.CreatedAt)
}

func (r *SQLOrderItemRepository) FindByOrderID(ctx context.Context, orderID int64) ([]*entity.OrderItem, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, order_id, menu_item_id, item_name, quantity, unit_price, total_price, created_at
		FROM order_items WHERE order_id = $1 ORDER BY id
	`, orderID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []*entity.OrderItem
	for rows.Next() {
		var it entity.OrderItem
		if err := rows.Scan(&it.ID, &it.OrderID, &it.MenuItemID, &it.ItemName, &it.Quantity, &it.UnitPrice, &it.TotalPrice, &it.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, &it)
	}
	return out, rows.Err()
}