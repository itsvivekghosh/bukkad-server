// Package event defines the platform domain event model and publisher abstraction.
package event

import (
	"context"
	"encoding/json"
	"time"
)

// PlatformEvent is the base envelope for all domain events.
type PlatformEvent struct {
	ID            string                 `json:"id"`
	EventType     string                 `json:"event_type"`
	AggregateID   string                 `json:"aggregate_id"`
	AggregateType string                 `json:"aggregate_type"`
	Payload       map[string]interface{} `json:"payload"`
	OccurredAt    time.Time              `json:"occurred_at"`
	TraceID       string                 `json:"trace_id,omitempty"`
}

// PlatformEventMessage is a transport-level wrapper for an event.
type PlatformEventMessage struct {
	Topic     string          `json:"topic"`
	Partition int             `json:"partition,omitempty"`
	Offset    int64           `json:"offset,omitempty"`
	Event     *PlatformEvent  `json:"event"`
	Raw       json.RawMessage `json:"raw,omitempty"`
}

// PlatformEventPublisher publishes domain events.
type PlatformEventPublisher interface {
	Publish(ctx context.Context, event *PlatformEvent) error
}

// NoOpEventPublisher discards events.
type NoOpEventPublisher struct{}

// Publish is a no-op.
func (NoOpEventPublisher) Publish(_ context.Context, _ *PlatformEvent) error { return nil }

// Domain event type constants.
const (
	OrderCreated          = "order.created"
	OrderStatusChanged    = "order.status_changed"
	OrderCancelled        = "order.cancelled"
	PaymentRequested      = "payment.requested"
	PaymentSucceeded      = "payment.succeeded"
	PaymentFailed         = "payment.failed"
	RestaurantCreated     = "restaurant.created"
	RestaurantUpdated     = "restaurant.updated"
	MenuItemChanged       = "menu_item.changed"
	MenuItemDeleted       = "menu_item.deleted"
	DisputeFiled          = "dispute.filed"
	DisputeResolved       = "dispute.resolved"
)

// NewEvent constructs a PlatformEvent.
func NewEvent(eventType, aggregateID, aggregateType string, payload map[string]interface{}) *PlatformEvent {
	return &PlatformEvent{
		EventType:     eventType,
		AggregateID:   aggregateID,
		AggregateType: aggregateType,
		Payload:       payload,
		OccurredAt:    time.Now(),
	}
}

// OrderEvents provides constructors for order domain events.
type OrderEvents struct{}

// Created builds an order.created event.
func (OrderEvents) Created(orderID string, payload map[string]interface{}) *PlatformEvent {
	return NewEvent(OrderCreated, orderID, "order", payload)
}

// StatusChanged builds an order.status_changed event.
func (OrderEvents) StatusChanged(orderID, status string) *PlatformEvent {
	return NewEvent(OrderStatusChanged, orderID, "order", map[string]interface{}{"status": status})
}

// PaymentEvents provides constructors for payment domain events.
type PaymentEvents struct{}

// Requested builds a payment.requested event.
func (PaymentEvents) Requested(paymentID string, payload map[string]interface{}) *PlatformEvent {
	return NewEvent(PaymentRequested, paymentID, "payment", payload)
}

// Succeeded builds a payment.succeeded event.
func (PaymentEvents) Succeeded(paymentID string) *PlatformEvent {
	return NewEvent(PaymentSucceeded, paymentID, "payment", nil)
}

// RestaurantEvents provides constructors for restaurant domain events.
type RestaurantEvents struct{}

// Created builds a restaurant.created event.
func (RestaurantEvents) Created(restaurantID string, payload map[string]interface{}) *PlatformEvent {
	return NewEvent(RestaurantCreated, restaurantID, "restaurant", payload)
}

// Updated builds a restaurant.updated event.
func (RestaurantEvents) Updated(restaurantID string) *PlatformEvent {
	return NewEvent(RestaurantUpdated, restaurantID, "restaurant", nil)
}

// DisputeEvents provides constructors for dispute domain events.
type DisputeEvents struct{}

// Filed builds a dispute.filed event.
func (DisputeEvents) Filed(disputeID string, payload map[string]interface{}) *PlatformEvent {
	return NewEvent(DisputeFiled, disputeID, "dispute", payload)
}

// Resolved builds a dispute.resolved event.
func (DisputeEvents) Resolved(disputeID string, payload map[string]interface{}) *PlatformEvent {
	return NewEvent(DisputeResolved, disputeID, "dispute", payload)
}