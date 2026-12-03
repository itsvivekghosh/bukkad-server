package dto

import (
	"time"
)

// DeliveryProofUpdateRequest represents the request to update a delivery proof.
type DeliveryProofUpdateRequest struct {
	Status          *string    `json:"status,omitempty" validate:"omitempty,oneof=PENDING VERIFIED REJECTED"`
	OTPCodeHash     *string    `json:"otp_code_hash,omitempty"`
	OTPIssuedAt     *time.Time `json:"otp_issued_at,omitempty"`
	OTPExpiresAt    *time.Time `json:"otp_expires_at,omitempty"`
	OTPAttempts     *int       `json:"otp_attempts,omitempty"`
	VerifiedAt      *time.Time `json:"verified_at,omitempty"`
	PhotoStorageKey *string    `json:"photo_storage_key,omitempty"`
	PhotoUploadedAt *time.Time `json:"photo_uploaded_at,omitempty"`
	RecipientName   *string    `json:"recipient_name,omitempty"`
	CaptureLatitude *float64   `json:"capture_latitude,omitempty"`
	CaptureLongitude *float64  `json:"capture_longitude,omitempty"`
	Notes           *string    `json:"notes,omitempty"`
}

// ETASnapshotResponse represents an ETA snapshot response.
type ETASnapshotResponse struct {
	ID                   int64     `json:"id"`
	OrderID              int64     `json:"order_id"`
	ETAMinutes           int       `json:"eta_minutes"`
	ActualMinutes        *int      `json:"actual_minutes,omitempty"`
	ConfidenceLowMinutes *int      `json:"confidence_low_minutes,omitempty"`
	ConfidenceHighMinutes *int     `json:"confidence_high_minutes,omitempty"`
	TrafficFactor        *float64  `json:"traffic_factor,omitempty"`
	SurgeMultiplier      *float64  `json:"surge_multiplier,omitempty"`
	FactorsSummary       string    `json:"factors_summary,omitempty"`
	CreatedAt            time.Time `json:"created_at"`
	ETAAt                *time.Time `json:"eta_at,omitempty"`
}

// SubscriptionDeliveryRequest represents a subscription delivery request.
type SubscriptionDeliveryRequest struct {
	SubscriptionPlanID int64     `json:"subscription_plan_id" validate:"required"`
	OrderID            *int64    `json:"order_id,omitempty"`
	ScheduledDate      time.Time `json:"scheduled_date" validate:"required"`
	Status             string    `json:"status" validate:"required"`
}

// SubscriptionDeliveryFilter represents filter parameters for subscription delivery queries.
type SubscriptionDeliveryFilter struct {
	SubscriptionPlanID *int64
	Status             *string
	Page               int `query:"page" validate:"omitempty,min=1"`
	Size               int `query:"size" validate:"omitempty,min=1,max=100"`
}