package entity

import "time"

// ChurnScore is a churn risk score.
type ChurnScore struct {
	ID         int64     `json:"id" db:"id"`
	CustomerID int64     `json:"customer_id" db:"customer_id"`
	Score      float64   `json:"score" db:"score"`
	Level      string    `json:"level" db:"level"`
	CreatedAt  time.Time `json:"created_at" db:"created_at"`
}

// AnalyticsExportTask is an async export task.
type AnalyticsExportTask struct {
	ID        int64     `json:"id" db:"id"`
	Entity    string    `json:"entity" db:"entity"`
	Status    string    `json:"status" db:"status"`
	Format    string    `json:"format" db:"format"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

// ExperimentExposure is an A/B exposure record.
type ExperimentExposure struct {
	ID          int64     `json:"id" db:"id"`
	Experiment  string    `json:"experiment" db:"experiment"`
	Variant     string    `json:"variant" db:"variant"`
	UserID      string    `json:"user_id" db:"user_id"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
}

// ApiKey is an API key.
type ApiKey struct {
	ID        int64     `json:"id" db:"id"`
	UserID    int64     `json:"user_id" db:"user_id"`
	KeyHash   string    `json:"key_hash" db:"key_hash"`
	Prefix    string    `json:"prefix" db:"prefix"`
	IsActive  bool      `json:"is_active" db:"is_active"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

// FeatureFlag is a feature flag.
type FeatureFlag struct {
	ID        int64     `json:"id" db:"id"`
	Key       string    `json:"key" db:"key"`
	Enabled   bool      `json:"enabled" db:"enabled"`
	Rollout   int       `json:"rollout" db:"rollout"`
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
}

// FraudReviewAction is a fraud review action.
type FraudReviewAction struct {
	ID        int64     `json:"id" db:"id"`
	EventID   int64     `json:"event_id" db:"event_id"`
	Action    string    `json:"action" db:"action"`
	Reviewer  string    `json:"reviewer" db:"reviewer"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

// DataExportRequest is a data export request.
type DataExportRequest struct {
	ID        int64     `json:"id" db:"id"`
	UserID    int64     `json:"user_id" db:"user_id"`
	Entity    string    `json:"entity" db:"entity"`
	Status    string    `json:"status" db:"status"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

// ConsentRecord is a consent record.
type ConsentRecord struct {
	ID        int64     `json:"id" db:"id"`
	UserID    int64     `json:"user_id" db:"user_id"`
	ConsentType string  `json:"consent_type" db:"consent_type"`
	Granted   bool      `json:"granted" db:"granted"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

// Dispute is a payment dispute.
type Dispute struct {
	ID        int64     `json:"id" db:"id"`
	OrderID   int64     `json:"order_id" db:"order_id"`
	Amount    float64   `json:"amount" db:"amount"`
	Reason    string    `json:"reason" db:"reason"`
	Status    string    `json:"status" db:"status"`
	OpenedAt  time.Time `json:"opened_at" db:"opened_at"`
}