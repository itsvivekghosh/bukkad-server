package service

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type OrderFromPostIdempotencyService struct {
	db           *pgxpool.Pool
	ttl          time.Duration
}

func NewOrderFromPostIdempotencyService(db *pgxpool.Pool) *OrderFromPostIdempotencyService {
	return &OrderFromPostIdempotencyService{
		db:  db,
		ttl: 24 * time.Hour,
	}
}

func (o *OrderFromPostIdempotencyService) CheckAndStore(ctx context.Context, key, postID, userID string) (string, error) {
	var existingOrderID string
	err := o.db.QueryRow(ctx, `
		SELECT order_id FROM idempotency_keys 
		WHERE key = $1 AND post_id = $2 AND user_id = $3 AND expires_at > NOW()`,
		key, postID, userID).Scan(&existingOrderID)
	
	if err == nil && existingOrderID != "" {
		return existingOrderID, nil
	}
	
	// Store new idempotency key (order_id will be filled later)
	_, err = o.db.Exec(ctx, `
		INSERT INTO idempotency_keys (key, post_id, user_id, order_id, expires_at, created_at)
		VALUES ($1, $2, $3, '', $4, NOW())
		ON CONFLICT (key, post_id, user_id) DO UPDATE SET expires_at = $4`,
		key, postID, userID, time.Now().Add(o.ttl))
	
	return "", err
}

func (o *OrderFromPostIdempotencyService) Complete(ctx context.Context, key, postID, userID, orderID string) error {
	_, err := o.db.Exec(ctx, `
		UPDATE idempotency_keys SET order_id = $1 WHERE key = $2 AND post_id = $3 AND user_id = $4`,
		orderID, key, postID, userID)
	return err
}

func (o *OrderFromPostIdempotencyService) GetOrderID(ctx context.Context, key, postID, userID string) (string, error) {
	var orderID string
	err := o.db.QueryRow(ctx, `
		SELECT order_id FROM idempotency_keys 
		WHERE key = $1 AND post_id = $2 AND user_id = $3 AND expires_at > NOW()`,
		key, postID, userID).Scan(&orderID)
	return orderID, err
}

func (o *OrderFromPostIdempotencyService) CleanupExpired(ctx context.Context) (int64, error) {
	result, err := o.db.Exec(ctx, `DELETE FROM idempotency_keys WHERE expires_at <= NOW()`)
	return result.RowsAffected(), err
}