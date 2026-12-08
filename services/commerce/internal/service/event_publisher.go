package service

import (
	"context"
	"fmt"
)

// OutboxClient is the minimal outbox enqueue interface (satisfied by *outbox.Client).
type OutboxClient interface {
	Enqueue(ctx context.Context, aggregateID, aggregateType, eventType string, payload map[string]interface{}) error
}

// OutboxEventPublisher publishes domain events to the outbox for reliable relay.
type OutboxEventPublisher struct {
	Client OutboxClient
}

// PublishOrderCreated enqueues an order.created event.
func (p *OutboxEventPublisher) PublishOrderCreated(ctx context.Context, orderID, customerID, restaurantID int64) error {
	if p.Client == nil {
		return nil
	}
	return p.Client.Enqueue(ctx, fmt.Sprintf("%d", orderID), "order", "order.created", map[string]interface{}{
		"order_id":      orderID,
		"customer_id":   customerID,
		"restaurant_id": restaurantID,
	})
}