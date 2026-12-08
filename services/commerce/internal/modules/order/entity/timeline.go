package entity

import (
	"time"
)

// OrderTimelineEvent represents an order timeline event entity.
type OrderTimelineEvent struct {
	ID        int64     `gorm:"primaryKey" json:"id"`
	OrderID   int64     `gorm:"index;not null" json:"order_id"`
	EventType string    `gorm:"size:50;not null" json:"event_type"`
	Status    string    `gorm:"size:50;not null" json:"status"`
	Message   string    `gorm:"type:text" json:"message"`
	ActorID   *int64    `json:"actor_id,omitempty"`
	ActorRole string    `gorm:"size:50" json:"actor_role"`
	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`
}

// TableName returns the table name for OrderTimelineEvent.
func (OrderTimelineEvent) TableName() string {
	return "order_timeline_events"
}

// OrderDeliveryProof represents an order delivery proof entity.
type OrderDeliveryProof struct {
	ID                int64      `gorm:"primaryKey" json:"id"`
	OrderID           int64      `gorm:"index;not null" json:"order_id"`
	AgentID           *int64     `json:"agent_id,omitempty"`
	ProofType         string     `gorm:"size:50;not null" json:"proof_type"`
	Status            string     `gorm:"size:20;not null;default:'PENDING'" json:"status"`
	OTPCodeHash       string     `gorm:"size:100" json:"otp_code_hash"`
	OTPIssuedAt       *time.Time `json:"otp_issued_at,omitempty"`
	OTPExpiresAt      *time.Time `json:"otp_expires_at,omitempty"`
	OTPAttempts       int        `gorm:"default:0" json:"otp_attempts"`
	VerifiedAt        *time.Time `json:"verified_at,omitempty"`
	PhotoStorageKey   string     `gorm:"size:500" json:"photo_storage_key"`
	PhotoUploadedAt   *time.Time `json:"photo_uploaded_at,omitempty"`
	RecipientName     string     `gorm:"size:100" json:"recipient_name"`
	CaptureLatitude   *float64   `json:"capture_latitude,omitempty"`
	CaptureLongitude  *float64   `json:"capture_longitude,omitempty"`
	Notes             string     `gorm:"type:text" json:"notes"`
	CreatedAt         time.Time  `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt         time.Time  `gorm:"autoUpdateTime" json:"updated_at"`
}

// TableName returns the table name for OrderDeliveryProof.
func (OrderDeliveryProof) TableName() string {
	return "order_delivery_proofs"
}

// OrderETASnapshot represents an order ETA snapshot entity.
type OrderETASnapshot struct {
	ID                   int64      `gorm:"primaryKey" json:"id"`
	OrderID              int64      `gorm:"index;not null" json:"order_id"`
	ETAMinutes           int        `gorm:"not null" json:"eta_minutes"`
	ActualMinutes        *int       `json:"actual_minutes,omitempty"`
	ConfidenceLowMinutes *int       `json:"confidence_low_minutes,omitempty"`
	ConfidenceHighMinutes *int      `json:"confidence_high_minutes,omitempty"`
	TrafficFactor        *float64   `json:"traffic_factor,omitempty"`
	SurgeMultiplier      *float64   `json:"surge_multiplier,omitempty"`
	FactorsSummary       string     `gorm:"type:text" json:"factors_summary"`
	CreatedAt            time.Time  `gorm:"autoCreateTime" json:"created_at"`
	ETAAt                *time.Time `json:"eta_at,omitempty"`
}

// TableName returns the table name for OrderETASnapshot.
func (OrderETASnapshot) TableName() string {
	return "order_eta_snapshots"
}