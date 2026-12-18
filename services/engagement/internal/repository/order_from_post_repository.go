package repository

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

type OrderFromPostRepository struct {
	db *pgxpool.Pool
}

func NewOrderFromPostRepository(db *pgxpool.Pool) *OrderFromPostRepository {
	return &OrderFromPostRepository{db: db}
}

func (r *OrderFromPostRepository) Create(ctx context.Context, o *OrderFromPost) error {
	_, err := r.db.Exec(ctx, `
		INSERT INTO orders_from_posts (id, post_id, user_id, order_id, idempotency_key, status, created_at, updated_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8)
		ON CONFLICT (idempotency_key) DO NOTHING`,
		o.ID, o.PostID, o.UserID, o.OrderID, o.IdempotencyKey, o.Status, o.CreatedAt, o.UpdatedAt)
	return err
}

func (r *OrderFromPostRepository) GetByIdempotencyKey(ctx context.Context, key string) (*OrderFromPost, error) {
	var o OrderFromPost
	err := r.db.QueryRow(ctx, `
		SELECT id, post_id, user_id, order_id, idempotency_key, status, created_at, updated_at
		FROM orders_from_posts WHERE idempotency_key = $1`, key).Scan(
		&o.ID, &o.PostID, &o.UserID, &o.OrderID, &o.IdempotencyKey, &o.Status, &o.CreatedAt, &o.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &o, nil
}

func (r *OrderFromPostRepository) GetByPostID(ctx context.Context, postID string) ([]*OrderFromPost, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, post_id, user_id, order_id, idempotency_key, status, created_at, updated_at
		FROM orders_from_posts WHERE post_id = $1 ORDER BY created_at DESC`, postID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var orders []*OrderFromPost
	for rows.Next() {
		var o OrderFromPost
		if err := rows.Scan(&o.ID, &o.PostID, &o.UserID, &o.OrderID, &o.IdempotencyKey, &o.Status, &o.CreatedAt, &o.UpdatedAt); err != nil {
			return nil, err
		}
		orders = append(orders, &o)
	}
	return orders, nil
}

func (r *OrderFromPostRepository) UpdateStatus(ctx context.Context, id, status string) error {
	_, err := r.db.Exec(ctx, `
		UPDATE orders_from_posts SET status = $2, updated_at = NOW() WHERE id = $1`, id, status)
	return err
}

func (r *OrderFromPostRepository) GetByID(ctx context.Context, id string) (*OrderFromPost, error) {
	var o OrderFromPost
	err := r.db.QueryRow(ctx, `
		SELECT id, post_id, user_id, order_id, idempotency_key, status, created_at, updated_at
		FROM orders_from_posts WHERE id = $1`, id).Scan(
		&o.ID, &o.PostID, &o.UserID, &o.OrderID, &o.IdempotencyKey, &o.Status, &o.CreatedAt, &o.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &o, nil
}