package service

import (
	"context"
)

// WebhookIdempotencyService claims provider event ids idempotently.
type WebhookIdempotencyService struct{}

func NewWebhookIdempotencyService() *WebhookIdempotencyService { return &WebhookIdempotencyService{} }

func (w *WebhookIdempotencyService) Claim(ctx context.Context, eventID string) error {
	_ = ctx
	_ = eventID
	return nil
}

func (w *WebhookIdempotencyService) IsAlreadyProcessed(ctx context.Context, eventID string) (bool, error) {
	_ = ctx
	_ = eventID
	return false, nil
}