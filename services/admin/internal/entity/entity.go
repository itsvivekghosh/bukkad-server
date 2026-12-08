package entity

import (
	"time"

	"github.com/bhukkad/admin/internal/model"
	"github.com/google/uuid"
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

// ChurnScore represents a user churn risk score.
type ChurnScore struct {
	ID          uuid.UUID `json:"id" db:"id"`
	UserID      uuid.UUID `json:"user_id" db:"user_id"`
	Score       float64   `json:"score" db:"score"`
	RiskLevel   string    `json:"risk_level" db:"risk_level"` // low, medium, high, critical
	Factors     string    `json:"factors,omitempty" db:"factors"` // JSON array of risk factors
	LastOrderAt *time.Time `json:"last_order_at,omitempty" db:"last_order_at"`
	TotalOrders int64     `json:"total_orders" db:"total_orders"`
	TotalSpent  float64   `json:"total_spent" db:"total_spent"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`
}

// AnalyticsExportTask represents an analytics export task.
type AnalyticsExportTask struct {
	ID          uuid.UUID  `json:"id" db:"id"`
	Type        string     `json:"type" db:"type"` // payments, restaurants, riders, orders
	Status      string     `json:"status" db:"status"` // pending, processing, completed, failed
	FilterJSON  string     `json:"filter_json,omitempty" db:"filter_json"` // JSON filter
	FilePath    string     `json:"file_path,omitempty" db:"file_path"`
	FileSize    int64      `json:"file_size" db:"file_size"`
	RecordCount int        `json:"record_count" db:"record_count"`
	ErrorMsg    string     `json:"error_message,omitempty" db:"error_message"`
	StartedAt   *time.Time `json:"started_at,omitempty" db:"started_at"`
	CompletedAt *time.Time `json:"completed_at,omitempty" db:"completed_at"`
	CreatedAt   time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at" db:"updated_at"`
}

// ExperimentExposure represents an experiment exposure record.
type ExperimentExposure struct {
	ID            uuid.UUID `json:"id" db:"id"`
	ExperimentKey string    `json:"experiment_key" db:"experiment_key"`
	UserID        uuid.UUID `json:"user_id" db:"user_id"`
	Variant       string    `json:"variant" db:"variant"`
	Bucket        int       `json:"bucket" db:"bucket"`
	CreatedAt     time.Time `json:"created_at" db:"created_at"`
}

// ApiKey represents an API key entity.
type ApiKey struct {
	ID          uuid.UUID  `json:"id" db:"id"`
	Name        string     `json:"name" db:"name"`
	KeyHash     string     `json:"-" db:"key_hash"`
	Prefix      string     `json:"prefix" db:"prefix"`
	Permissions string     `json:"permissions" db:"permissions"` // JSON array
	ExpiresAt   *time.Time `json:"expires_at,omitempty" db:"expires_at"`
	LastUsedAt  *time.Time `json:"last_used_at,omitempty" db:"last_used_at"`
	CreatedAt   time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at" db:"updated_at"`
}

// FeatureFlag represents a feature flag entity.
type FeatureFlag struct {
	ID          uuid.UUID `json:"id" db:"id"`
	Key         string    `json:"key" db:"key"`
	Name        string    `json:"name" db:"name"`
	Description string    `json:"description,omitempty" db:"description"`
	Enabled     bool      `json:"enabled" db:"enabled"`
	Rules       string    `json:"rules,omitempty" db:"rules"` // JSON targeting rules
	RolloutPct  int       `json:"rollout_pct" db:"rollout_pct"` // 0-100
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`
	CreatedBy   uuid.UUID `json:"created_by" db:"created_by"`
}

// FraudReviewAction represents a fraud review action.
type FraudReviewAction struct {
	ID          uuid.UUID  `json:"id" db:"id"`
	EventID     uuid.UUID  `json:"event_id" db:"event_id"`
	AdminID     uuid.UUID  `json:"admin_id" db:"admin_id"`
	Action      string     `json:"action" db:"action"` // approve, reject, escalate
	Reason      string     `json:"reason" db:"reason"`
	CreatedAt   time.Time  `json:"created_at" db:"created_at"`
}

// DataExportRequest represents a data export request.
type DataExportRequest struct {
	ID          uuid.UUID   `json:"id" db:"id"`
	UserID      uuid.UUID   `json:"user_id" db:"user_id"`
	Type        string      `json:"type" db:"type"` // gdpr, analytics, compliance
	Status      string      `json:"status" db:"status"` // pending, processing, completed, failed
	Format      string      `json:"format" db:"format"` // csv, json
	FilterJSON  string      `json:"filter_json,omitempty" db:"filter_json"`
	FilePath    string      `json:"file_path,omitempty" db:"file_path"`
	FileSize    int64       `json:"file_size" db:"file_size"`
	RecordCount int         `json:"record_count" db:"record_count"`
	ErrorMsg    string      `json:"error_message,omitempty" db:"error_message"`
	StartedAt   *time.Time  `json:"started_at,omitempty" db:"started_at"`
	CompletedAt *time.Time  `json:"completed_at,omitempty" db:"completed_at"`
	CreatedAt   time.Time   `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time   `json:"updated_at" db:"updated_at"`
}

// ConsentRecord represents a user consent record.
type ConsentRecord struct {
	ID           uuid.UUID  `json:"id" db:"id"`
	UserID       uuid.UUID  `json:"user_id" db:"user_id"`
	Purpose      string     `json:"purpose" db:"purpose"`
	Consented    bool       `json:"consented" db:"consented"`
	ConsentedAt  time.Time  `json:"consented_at" db:"consented_at"`
	ExpiresAt    *time.Time `json:"expires_at,omitempty" db:"expires_at"`
	LegalBasis   string     `json:"legal_basis,omitempty" db:"legal_basis"`
	WithdrawnAt  *time.Time `json:"withdrawn_at,omitempty" db:"withdrawn_at"`
	CreatedAt    time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at" db:"updated_at"`
}

// Dispute represents a dispute entity.
type Dispute struct {
	ID                 uuid.UUID  `json:"id" db:"id"`
	OrderID            string     `json:"order_id" db:"order_id"`
	CustomerID         uuid.UUID  `json:"customer_id" db:"customer_id"`
	Type               string     `json:"type" db:"type"`
	Status             string     `json:"status" db:"status"`
	CustomerEvidence   string     `json:"customer_evidence" db:"customer_evidence"`
	RiderEvidence      string     `json:"rider_evidence,omitempty" db:"rider_evidence"`
	RestaurantEvidence string     `json:"restaurant_evidence,omitempty" db:"restaurant_evidence"`
	ResolutionNotes    string     `json:"resolution_notes,omitempty" db:"resolution_notes"`
	Resolution         string     `json:"resolution,omitempty" db:"resolution"`
	RefundAmount       float64    `json:"refund_amount" db:"refund_amount"`
	ResolvedByID       *uuid.UUID `json:"resolved_by_id,omitempty" db:"resolved_by_id"`
	ResolvedAt         *time.Time `json:"resolved_at,omitempty" db:"resolved_at"`
	CreatedAt          time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt          time.Time  `json:"updated_at" db:"updated_at"`
}