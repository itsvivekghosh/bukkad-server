package service

import (
	"fmt"
	"context"
	"errors"
	"sync"
)

// TenantBillingWebhookHandler handles tenant billing webhooks.
type TenantBillingWebhookHandler struct {
	mu       sync.Mutex
	events   []BillingEvent
}

// BillingEvent represents a billing webhook event.
type BillingEvent struct {
	ID        string
	TenantID  int64
	Event     string
	Amount    float64
	Processed bool
}

// NewTenantBillingWebhookHandler creates a webhook handler.
func NewTenantBillingWebhookHandler() *TenantBillingWebhookHandler {
	return &TenantBillingWebhookHandler{}
}

// Handle processes a billing webhook event.
func (h *TenantBillingWebhookHandler) Handle(ctx context.Context, tenantID int64, event string, amount float64) (*BillingEvent, error) {
	if tenantID <= 0 {
		return nil, errors.New("tenant id required")
	}
	ev := &BillingEvent{ID: fmt.Sprintf("%d", tenantID), TenantID: tenantID, Event: event, Amount: amount, Processed: true}
	h.mu.Lock()
	h.events = append(h.events, *ev)
	h.mu.Unlock()
	return ev, nil
}

// Count returns the number of processed events.
func (h *TenantBillingWebhookHandler) Count() int {
	h.mu.Lock()
	defer h.mu.Unlock()
	return len(h.events)
}