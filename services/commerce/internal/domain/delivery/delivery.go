package delivery

import (
	"time"
)

type AgentStatus string

const (
	AgentStatusActive   = "ACTIVE"
	AgentStatusInactive = "INACTIVE"
	AgentStatusOffline  = "OFFLINE"
	AgentStatusBusy     = "BUSY"
)

type AssignmentStatus string

const (
	AssignmentStatusPending   = "PENDING"
	AssignmentStatusAssigned  = "ASSIGNED"
	AssignmentStatusPickedUp  = "PICKED_UP"
	AssignmentStatusDelivered = "DELIVERED"
	AssignmentStatusCancelled = "CANCELLED"
)

type BatchStatus string

const (
	BatchStatusCreated  = "CREATED"
	BatchStatusActive   = "ACTIVE"
	BatchStatusCompleted = "COMPLETED"
	BatchStatusCancelled = "CANCELLED"
)

type DeliveryAgent struct {
	ID        int64     `json:"id" db:"id"`
	Name      string    `json:"name" db:"name"`
	Phone     string    `json:"phone" db:"phone"`
	IsActive  bool      `json:"is_active" db:"is_active"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
}

type AgentShift struct {
	ID        int64     `json:"id" db:"id"`
	AgentID   int64     `json:"agent_id" db:"agent_id"`
	StartTime time.Time `json:"start_time" db:"start_time"`
	EndTime   *time.Time `json:"end_time,omitempty" db:"end_time"`
	Status    string    `json:"status" db:"status"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

type CityConfig struct {
	ID        int64     `json:"id" db:"id"`
	CityName  string    `json:"city_name" db:"city_name"`
	Currency  string    `json:"currency" db:"currency"`
	Timezone  string    `json:"timezone" db:"timezone"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

type DeliveryAssignment struct {
	ID          int64     `json:"id" db:"id"`
	OrderID     int64     `json:"order_id" db:"order_id"`
	AgentID     int64     `json:"agent_id" db:"agent_id"`
	Status      AssignmentStatus `json:"status" db:"status"`
	AssignedAt  time.Time `json:"assigned_at" db:"assigned_at"`
	PickedUpAt  *time.Time `json:"picked_up_at,omitempty" db:"picked_up_at"`
	DeliveredAt *time.Time `json:"delivered_at,omitempty" db:"delivered_at"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
}

type DeliveryZone struct {
	ID         int64     `json:"id" db:"id"`
	Name       string    `json:"name" db:"name"`
	CenterLat  float64   `json:"center_lat" db:"center_lat"`
	CenterLng  float64   `json:"center_lng" db:"center_lng"`
	RadiusKm   float64   `json:"radius_km" db:"radius_km"`
	IsActive   bool      `json:"is_active" db:"is_active"`
	CreatedAt  time.Time `json:"created_at" db:"created_at"`
}

type OrderDeliveryProof struct {
	ID                int64     `json:"id" db:"id"`
	OrderID           int64     `json:"order_id" db:"order_id"`
	AgentID           *int64    `json:"agent_id,omitempty" db:"agent_id"`
	ProofType         string    `json:"proof_type" db:"proof_type"`
	Status            string    `json:"status" db:"status"`
	OTPCodeHash       string    `json:"otp_code_hash" db:"otp_code_hash"`
	OTPIssuedAt       *time.Time `json:"otp_issued_at,omitempty" db:"otp_issued_at"`
	OTPExpiresAt      *time.Time `json:"otp_expires_at,omitempty" db:"otp_expires_at"`
	OTPAttempts       int       `json:"otp_attempts" db:"otp_attempts"`
	VerifiedAt        *time.Time `json:"verified_at,omitempty" db:"verified_at"`
	PhotoStorageKey   string    `json:"photo_storage_key" db:"photo_storage_key"`
	PhotoUploadedAt   *time.Time `json:"photo_uploaded_at,omitempty" db:"photo_uploaded_at"`
	RecipientName     string    `json:"recipient_name" db:"recipient_name"`
	CaptureLatitude   *float64  `json:"capture_latitude,omitempty" db:"capture_latitude"`
	CaptureLongitude  *float64  `json:"capture_longitude,omitempty" db:"capture_longitude"`
	Notes             string    `json:"notes" db:"notes"`
	CreatedAt         time.Time `json:"created_at" db:"created_at"`
	UpdatedAt         time.Time `json:"updated_at" db:"updated_at"`
}

type RiderDeliveryBatch struct {
	ID        int64      `json:"id" db:"id"`
	AgentID   int64      `json:"agent_id" db:"agent_id"`
	Status    BatchStatus `json:"status" db:"status"`
	CreatedAt time.Time  `json:"created_at" db:"created_at"`
}

type RiderDeliveryBatchOrder struct {
	ID        int64     `json:"id" db:"id"`
	BatchID   int64     `json:"batch_id" db:"batch_id"`
	OrderID   int64     `json:"order_id" db:"order_id"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

type RiderEarnings struct {
	ID           int64     `json:"id" db:"id"`
	AgentID      int64     `json:"agent_id" db:"agent_id"`
	OrderID      int64     `json:"order_id" db:"order_id"`
	Amount       float64   `json:"amount" db:"amount"`
	Status       string    `json:"status" db:"status"`
	PaidAt       *time.Time `json:"paid_at,omitempty" db:"paid_at"`
	CreatedAt    time.Time  `json:"created_at" db:"created_at"`
	BonusAmount  float64   `json:"bonus_amount" db:"bonus_amount"`
	BonusReason  string    `json:"bonus_reason" db:"bonus_reason"`
}

type RiderLocationUpdate struct {
	ID        int64     `json:"id" db:"id"`
	AgentID   int64     `json:"agent_id" db:"agent_id"`
	Latitude  float64   `json:"latitude" db:"latitude"`
	Longitude float64   `json:"longitude" db:"longitude"`
	RecordedAt time.Time `json:"recorded_at" db:"recorded_at"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

type ZoneSurgeRule struct {
	ID        int64     `json:"id" db:"id"`
	ZoneID    int64     `json:"zone_id" db:"zone_id"`
	DayOfWeek *int      `json:"day_of_week,omitempty" db:"day_of_week"`
	StartTime string    `json:"start_time" db:"start_time"`
	EndTime   string    `json:"end_time" db:"end_time"`
	Multiplier float64  `json:"multiplier" db:"multiplier"`
	Active    bool      `json:"active" db:"active"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

type RiderEarning struct {
	ID          int64      `json:"id" db:"id"`
	AgentID     int64      `json:"agent_id" db:"agent_id"`
	OrderID     int64      `json:"order_id" db:"order_id"`
	Amount      float64    `json:"amount" db:"amount"`
	BonusAmount float64    `json:"bonus_amount" db:"bonus_amount"`
	BonusReason *string    `json:"bonus_reason,omitempty" db:"bonus_reason"`
	Status      string     `json:"status" db:"status"`
	PaidAt      *time.Time `json:"paid_at,omitempty" db:"paid_at"`
	CreatedAt   time.Time  `json:"created_at" db:"created_at"`
}

type AgentCODWallet struct {
	ID                  int64     `json:"id" db:"id"`
	AgentID             int64     `json:"agent_id" db:"agent_id"`
	TotalCashCollected  float64   `json:"total_cash_collected" db:"total_cash_collected"`
	TotalCashDeposited  float64   `json:"total_cash_deposited" db:"total_cash_deposited"`
	LastReconciledAt    *time.Time `json:"last_reconciled_at,omitempty" db:"last_reconciled_at"`
	CreatedAt           time.Time `json:"created_at" db:"created_at"`
}

type DeliveryAgentCreateRequest struct {
	Name  string `json:"name" validate:"required"`
	Phone string `json:"phone"`
}

type DeliveryAssignmentCreateRequest struct {
	OrderID int64 `json:"order_id" validate:"required"`
	AgentID int64 `json:"agent_id" validate:"required"`
}

type DeliveryAgentResponse struct {
	*DeliveryAgent
	CurrentShift *AgentShift `json:"current_shift,omitempty"`
	Earnings     *RiderEarningsSummary `json:"earnings_summary,omitempty"`
}

type RiderEarningsSummary struct {
	TotalEarnings    float64 `json:"total_earnings"`
	PendingEarnings  float64 `json:"pending_earnings"`
	CompletedOrders  int     `json:"completed_orders"`
	CancelledOrders  int     `json:"cancelled_orders"`
}

type ServiceabilityCheckResponse struct {
	Serviceable  bool    `json:"serviceable"`
	Distance     float64 `json:"distance_km"`
	EstimatedTime int    `json:"estimated_time_min"`
	ZoneID       int64   `json:"zone_id,omitempty"`
	ZoneName     string  `json:"zone_name,omitempty"`
}