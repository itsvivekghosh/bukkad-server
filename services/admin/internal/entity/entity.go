package entity

import (
	"time"

	"github.com/bhukkad/admin/internal/model"
)

// AnalyticsMetric represents an analytics metric entity.
type AnalyticsMetric struct {
	ID        int64     `json:"id"`
	Metric    string    `json:"metric"`
	Value     float64   `json:"value"`
	Date      string    `json:"date"`
	CreatedAt time.Time `json:"created_at"`
}

// AuditEvent represents an audit event entity.
type AuditEvent struct {
	ID         int64     `json:"id"`
	ActorID    string    `json:"actor_id"`
	Action     string    `json:"action"`
	Resource   string    `json:"resource"`
	ResourceID string    `json:"resource_id"`
	Details    string    `json:"details"`
	CreatedAt  time.Time `json:"created_at"`
}

// FraudScore represents a fraud score entity.
type FraudScore struct {
	ID         int64     `json:"id"`
	EntityID   string    `json:"entity_id"`
	EntityType string    `json:"entity_type"`
	Score      float64   `json:"score"`
	Level      string    `json:"level"`
	CreatedAt  time.Time `json:"created_at"`
}

// Experiment is an alias for model.Experiment.
type Experiment = model.Experiment

// SupportTicket is an alias for model.SupportTicket.
type SupportTicket = model.SupportTicket