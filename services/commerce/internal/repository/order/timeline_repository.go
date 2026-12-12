package order

import (
	"context"
	"fmt"

	order_domain "github.com/bhukkad/commerce/internal/domain/order"
)

// TimelineRepositoryInterface defines timeline repository operations.
type TimelineRepositoryInterface interface {
	GetOrderTimeline(ctx context.Context, orderID int64) ([]*order_domain.OrderTimelineEvent, error)
	CreateOrderTimelineEvent(ctx context.Context, e *order_domain.OrderTimelineEvent) (*order_domain.OrderTimelineEvent, error)
}

func (r *Repository) GetOrderTimeline(ctx context.Context, orderID int64) ([]*order_domain.OrderTimelineEvent, error) {
	ctx, cancel := r.withTimeout(ctx)
	defer cancel()

	query := `SELECT id, order_id, event_type, status, message, actor_id, COALESCE(actor_role,'') as actor_role, created_at FROM order_timeline_events WHERE order_id = $1 ORDER BY created_at ASC`
	rows, err := r.db.Query(ctx, query, orderID)
	if err != nil {
		return nil, fmt.Errorf("failed to get order timeline: %w", err)
	}
	defer rows.Close()

	var events []*order_domain.OrderTimelineEvent
	for rows.Next() {
		var e order_domain.OrderTimelineEvent
		err := rows.Scan(
			&e.ID, &e.OrderID, &e.EventType, &e.Status,
			&e.Message, &e.ActorID, &e.ActorRole, &e.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan timeline event: %w", err)
		}
		events = append(events, &e)
	}
	return events, nil
}

func (r *Repository) CreateOrderTimelineEvent(ctx context.Context, e *order_domain.OrderTimelineEvent) (*order_domain.OrderTimelineEvent, error) {
	ctx, cancel := r.withTimeout(ctx)
	defer cancel()

	query := `
		INSERT INTO order_timeline_events (
			order_id, event_type, status, message, actor_id, actor_role, created_at
		) VALUES ($1, $2, $3, $4, $5, $6, NOW())
		RETURNING id, created_at
	`
	err := r.db.QueryRow(ctx, query,
		e.OrderID, e.EventType, e.Status, e.Message, e.ActorID, e.ActorRole,
	).Scan(&e.ID, &e.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("failed to create timeline event: %w", err)
	}
	return e, nil
}