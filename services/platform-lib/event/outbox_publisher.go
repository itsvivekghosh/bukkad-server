package event

import (
	"context"

	"com.bhukkad/platform-lib/outbox"
)

// OutboxPublisher adapts an outbox.Client to the PlatformEventPublisher interface,
// persisting events to the outbox table for reliable relay.
type OutboxPublisher struct {
	client *outbox.Client
}

// NewOutboxPublisher creates a publisher backed by the outbox.
func NewOutboxPublisher(client *outbox.Client) *OutboxPublisher {
	return &OutboxPublisher{client: client}
}

// Publish enqueues the event into the outbox.
func (p *OutboxPublisher) Publish(ctx context.Context, e *PlatformEvent) error {
	if e == nil {
		return nil
	}
	return p.client.Enqueue(ctx, e.AggregateID, e.AggregateType, e.EventType, e.Payload)
}