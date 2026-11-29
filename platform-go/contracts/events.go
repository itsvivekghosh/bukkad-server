// Package contracts defines the shared Kafka event envelope and common event
// types used across services. A single versioned envelope keeps producers and
// consumers in sync as the platform evolves.
package contracts

import (
	"time"

	"github.com/google/uuid"
)

// Version is the current event schema version.
const Version = "1.0"

// Event is the versioned envelope wrapping every domain event published to Kafka.
type Event struct {
	ID         string                 `json:"id"`
	Type       string                 `json:"type"`
	Version    string                 `json:"version"`
	Timestamp  time.Time              `json:"timestamp"`
	Source     string                 `json:"source"`
	TenantID   string                 `json:"tenant_id,omitempty"`
	UserID     string                 `json:"user_id,omitempty"`
	EntityID   string                 `json:"entity_id,omitempty"`
	CorrelationID string              `json:"correlation_id,omitempty"`
	Payload    map[string]interface{} `json:"payload"`
}

// New builds a versioned event envelope.
func New(eventType, source, entityID string, payload map[string]interface{}) *Event {
	return &Event{
		ID:        uuid.New().String(),
		Type:      eventType,
		Version:   Version,
		Timestamp: time.Now().UTC(),
		Source:    source,
		EntityID:  entityID,
		Payload:   payload,
	}
}

// Common event type constants (shared vocabulary across services).
const (
	UserRegistered    = "user.registered"
	UserLoggedIn      = "user.logged_in"
	OrderCreated      = "order.created"
	OrderStatusChanged = "order.status_changed"
	PaymentSucceeded  = "payment.succeeded"
	PaymentFailed     = "payment.failed"
	ReviewSubmitted   = "review.submitted"
	NotificationSent  = "notification.sent"
	FraudAlertRaised  = "fraud.alert_raised"
	StreamStarted     = "stream.started"
	SurveySubmitted   = "survey.submitted"
	ExperimentAssigned = "experiment.assigned"
)