package service

import (
	"context"
	"sync"
)

// OrderLiveEventConsumer consumes order live events and forwards to the relay.
type OrderLiveEventConsumer struct {
	mu    sync.RWMutex
	relay *OrderLiveRelay
	seen  map[string]bool
}

// NewOrderLiveEventConsumer creates a consumer.
func NewOrderLiveEventConsumer(relay *OrderLiveRelay) *OrderLiveEventConsumer {
	return &OrderLiveEventConsumer{relay: relay, seen: make(map[string]bool)}
}

// Consume processes an event (idempotent by event ID).
func (c *OrderLiveEventConsumer) Consume(ctx context.Context, e OrderLiveEvent) error {
	key := itoa(int(e.OrderID)) + ":" + e.EventType
	c.mu.Lock()
	if c.seen[key] {
		c.mu.Unlock()
		return nil // already processed (idempotent)
	}
	c.seen[key] = true
	c.mu.Unlock()

	if c.relay != nil {
		c.relay.Publish(e)
	}
	return nil
}
