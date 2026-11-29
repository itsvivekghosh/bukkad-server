package outbox

import (
	"context"
	"log"
	"time"
)

// Publisher publishes an outbox event to a downstream broker (e.g. Kafka).
type Publisher interface {
	Publish(ctx context.Context, event *Event) error
}

// PublisherFunc adapts a function to a Publisher.
type PublisherFunc func(ctx context.Context, event *Event) error

// Publish calls f(ctx, event).
func (f PublisherFunc) Publish(ctx context.Context, event *Event) error { return f(ctx, event) }

// Relay polls the outbox and publishes pending events.
type Relay struct {
	client    *Client
	publisher Publisher
	interval  time.Duration
	batchSize int
	maxRetry  int
}

// NewRelay creates a new outbox relay.
func NewRelay(client *Client, publisher Publisher, interval time.Duration, batchSize, maxRetry int) *Relay {
	if interval <= 0 {
		interval = 5 * time.Second
	}
	if batchSize <= 0 {
		batchSize = 100
	}
	if maxRetry <= 0 {
		maxRetry = 5
	}
	return &Relay{client: client, publisher: publisher, interval: interval, batchSize: batchSize, maxRetry: maxRetry}
}

// Run starts the relay loop until ctx is cancelled.
func (r *Relay) Run(ctx context.Context) {
	ticker := time.NewTicker(r.interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if err := r.drainOnce(ctx); err != nil {
				log.Printf("outbox relay drain error: %v", err)
			}
		}
	}
}

// drainOnce publishes one batch of pending events.
func (r *Relay) drainOnce(ctx context.Context) error {
	events, err := r.client.GetUnprocessed(ctx, r.batchSize)
	if err != nil {
		return err
	}
	for _, e := range events {
		if err := r.publisher.Publish(ctx, e); err != nil {
			log.Printf("outbox publish failed id=%s: %v", e.ID, err)
			continue
		}
		if err := r.client.MarkProcessed(ctx, e.ID); err != nil {
			log.Printf("outbox mark-processed failed id=%s: %v", e.ID, err)
		}
	}
	return nil
}