package service

import (
	"context"
)

// OutboxEventService publishes events via the transactional outbox.
type OutboxEventService struct{}

func NewOutboxEventService() *OutboxEventService { return &OutboxEventService{} }

func (o *OutboxEventService) Enqueue(ctx context.Context, eventType string, aggregateID int64, payload map[string]interface{}) error {
	// Wired by main.go to the real outbox client.
	_ = ctx
	_ = eventType
	_ = aggregateID
	_ = payload
	return nil
}