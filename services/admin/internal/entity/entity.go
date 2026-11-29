package entity

import (
	"time"
)

// AnalyticsMetric represents an analytics metric entity.
type AnalyticsMetric struct {
	ID        int64     `json:"id" db:"id"`
	Metric    string    `json:"metric" db:"metric"`
	Value     float64   `json:"value" db:"value"`
	Date      string    `json:"date" db:"date"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

// AuditEvent represents an audit event entity.
type AuditEvent struct {
	ID        int64     `json:"id" db:"id"`
	ActorID   string    `json:"actor_id" db:"actor_id"`
	Action    string    `json:"action" db:"action"`
	Resource  string    `json:"resource" db:"resource"`
	ResourceID string   `json:"resource_id" db:"resource_id"`
	Details   string    `json:"details,omitempty" db:"details"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

// FraudScore represents a fraud score entity.
type FraudScore struct {
	ID         int64     `json:"id" db:"id"`
	EntityID   string    `json:"entity_id" db:"entity_id"`
	EntityType string    `json:"entity_type" db:"entity_type"`
	Score      float64   `json:"score" db:"score"`
	Level      string    `json:"level" db:"level"`
	CreatedAt  time.Time `json:"created_at" db:"created_at"`
}

// Experiment represents an A/B test experiment entity.
type Experiment struct {
	ID        int64     `json:"id" db:"id"`
	Name      string    `json:"name" db:"name"`
	Description string   `json:"description,omitempty" db:"description"`
	Status    string    `json:"status" db:"status"`
	StartDate string    `json:"start_date" db:"start_date"`
	EndDate   string    `json:"end_date,omitempty" db:"end_date"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

// SupportTicket represents a support ticket entity.
type SupportTicket struct {
	ID          int64     `json:"id" db:"id"`
	UserID      string    `json:"user_id" db:"user_id"`
	Subject     string    `json:"subject" db:"subject"`
	Description string    `json:"description" db:"description"`
	Status      string    `json:"status" db:"status"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
}

// FraudEvent represents a fraud detection event entity.
type FraudEvent struct {
	ID        int64     `json:"id" db:"id"`
	CustomerID int64    `json:"customer_id" db:"customer_id"`
	Rule      string    `json:"rule" db:"rule"`
	Severity  string    `json:"severity" db:"severity"`
	Status    string    `json:"status" db:"status"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

// RestaurantOrderStat represents per-restaurant order statistics.
type RestaurantOrderStat struct {
	RestaurantID   int64     `json:"restaurant_id" db:"restaurant_id"`
	RestaurantName string    `json:"restaurant_name" db:"restaurant_name"`
	OrderCount     int       `json:"order_count" db:"order_count"`
	TotalAmount    float64   `json:"total_amount" db:"total_amount"`
	Currency       string    `json:"currency" db:"currency"`
}