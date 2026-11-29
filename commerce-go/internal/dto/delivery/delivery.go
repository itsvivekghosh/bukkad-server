package delivery

import (
	"time"
)

// Request DTOs
type CreateAgentRequest struct {
	Name  string `json:"name" validate:"required"`
	Phone string `json:"phone"`
}

type UpdateAgentRequest struct {
	Name  *string `json:"name"`
	Phone *string `json:"phone"`
}

type CreateAssignmentRequest struct {
	OrderID int64 `json:"order_id" validate:"required"`
	AgentID int64 `json:"agent_id" validate:"required"`
}

type UpdateAssignmentStatusRequest struct {
	Status string `json:"status" validate:"required"`
}

type CreateZoneRequest struct {
	Name     string `json:"name" validate:"required"`
	IsActive *bool  `json:"is_active"`
}

type CreateBatchRequest struct {
	AgentID int64 `json:"agent_id" validate:"required"`
}

type AddOrderToBatchRequest struct {
	OrderID int64 `json:"order_id" validate:"required"`
}

type UpdateBatchStatusRequest struct {
	Status string `json:"status" validate:"required"`
}

type UpdateLocationRequest struct {
	Latitude  float64 `json:"latitude" validate:"required"`
	Longitude float64 `json:"longitude" validate:"required"`
}

type CreateCityConfigRequest struct {
	CityName  string `json:"city_name" validate:"required"`
	Currency  string `json:"currency" validate:"required"`
	Timezone  string `json:"timezone" validate:"required"`
}

type CreateZoneSurgeRuleRequest struct {
	ZoneID     int64     `json:"zone_id" validate:"required"`
	DayOfWeek  *int      `json:"day_of_week"`
	StartTime  string    `json:"start_time" validate:"required"`
	EndTime    string    `json:"end_time" validate:"required"`
	Multiplier float64   `json:"multiplier" validate:"required,gt=0"`
	Active     *bool     `json:"active"`
}

// Response DTOs
type DeliveryAgentResponse struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Phone     string    `json:"phone"`
	IsActive  bool      `json:"is_active"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	CurrentShift *AgentShiftResponse `json:"current_shift,omitempty"`
	Earnings  *RiderEarningsSummaryResponse `json:"earnings_summary,omitempty"`
}

type AgentShiftResponse struct {
	ID        int64      `json:"id"`
	AgentID   int64      `json:"agent_id"`
	StartTime time.Time  `json:"start_time"`
	EndTime   *time.Time `json:"end_time,omitempty"`
	Status    string     `json:"status"`
	CreatedAt time.Time  `json:"created_at"`
}

type DeliveryAssignmentResponse struct {
	ID          int64                   `json:"id"`
	OrderID     int64                   `json:"order_id"`
	AgentID     int64                   `json:"agent_id"`
	Status      string                  `json:"status"`
	AssignedAt  time.Time               `json:"assigned_at"`
	PickedUpAt  *time.Time              `json:"picked_up_at,omitempty"`
	DeliveredAt *time.Time              `json:"delivered_at,omitempty"`
	CreatedAt   time.Time               `json:"created_at"`
}

type DeliveryZoneResponse struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	IsActive  bool      `json:"is_active"`
	CreatedAt time.Time `json:"created_at"`
}

type DeliveryAssignmentListResponse struct {
	Assignments []DeliveryAssignmentResponse `json:"assignments"`
	Total       int64                        `json:"total"`
	Page        int                          `json:"page"`
	PageSize    int                          `json:"page_size"`
}

type DeliveryZoneListResponse struct {
	Zones  []DeliveryZoneResponse `json:"zones"`
	Total  int64                  `json:"total"`
	Page   int                    `json:"page"`
	PageSize int                  `json:"page_size"`
}

type DeliveryAgentListResponse struct {
	Agents []DeliveryAgentResponse `json:"agents"`
	Total  int64                   `json:"total"`
	Page   int                     `json:"page"`
	PageSize int                    `json:"page_size"`
}

type AgentShiftListResponse struct {
	Shifts []AgentShiftResponse `json:"shifts"`
	Total  int64                `json:"total"`
	Page   int                  `json:"page"`
	PageSize int                `json:"page_size"`
}

type CityConfigResponse struct {
	ID        int64     `json:"id"`
	CityName  string    `json:"city_name"`
	Currency  string    `json:"currency"`
	Timezone  string    `json:"timezone"`
	CreatedAt time.Time `json:"created_at"`
}

type CityConfigListResponse struct {
	Cities []CityConfigResponse `json:"cities"`
	Total  int64                `json:"total"`
	Page   int                  `json:"page"`
	PageSize int                `json:"page_size"`
}

type DeliveryProofResponse struct {
	ID                int64      `json:"id"`
	OrderID           int64      `json:"order_id"`
	AgentID           *int64     `json:"agent_id,omitempty"`
	ProofType         string     `json:"proof_type"`
	Status            string     `json:"status"`
	OTPCodeHash       string     `json:"otp_code_hash"`
	OTPIssuedAt       *time.Time `json:"otp_issued_at,omitempty"`
	OTPExpiresAt      *time.Time `json:"otp_expires_at,omitempty"`
	OTPAttempts       int        `json:"otp_attempts"`
	VerifiedAt        *time.Time `json:"verified_at,omitempty"`
	PhotoStorageKey   string     `json:"photo_storage_key"`
	PhotoUploadedAt   *time.Time `json:"photo_uploaded_at,omitempty"`
	RecipientName     string     `json:"recipient_name"`
	CaptureLatitude   *float64   `json:"capture_latitude,omitempty"`
	CaptureLongitude  *float64   `json:"capture_longitude,omitempty"`
	Notes             string     `json:"notes"`
	CreatedAt         time.Time  `json:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at"`
}

type RiderDeliveryBatchResponse struct {
	ID        int64                  `json:"id"`
	AgentID   int64                  `json:"agent_id"`
	Status    string                 `json:"status"`
	CreatedAt time.Time              `json:"created_at"`
	Orders    []RiderDeliveryBatchOrderResponse `json:"orders,omitempty"`
}

type RiderDeliveryBatchOrderResponse struct {
	ID        int64     `json:"id"`
	BatchID   int64     `json:"batch_id"`
	OrderID   int64     `json:"order_id"`
	CreatedAt time.Time `json:"created_at"`
}

type RiderDeliveryBatchListResponse struct {
	Batches []RiderDeliveryBatchResponse `json:"batches"`
	Total   int64                        `json:"total"`
	Page    int                          `json:"page"`
	PageSize int                         `json:"page_size"`
}

type RiderEarningsResponse struct {
	ID           int64     `json:"id"`
	AgentID      int64     `json:"agent_id"`
	OrderID      int64     `json:"order_id"`
	Amount       float64   `json:"amount"`
	Status       string    `json:"status"`
	PaidAt       *time.Time `json:"paid_at,omitempty"`
	CreatedAt    time.Time  `json:"created_at"`
	BonusAmount  float64   `json:"bonus_amount"`
	BonusReason  string    `json:"bonus_reason"`
}

type RiderEarningsListResponse struct {
	Earnings []RiderEarningsResponse `json:"earnings"`
	Total    int64                   `json:"total"`
	Page     int                     `json:"page"`
	PageSize int                     `json:"page_size"`
}

type RiderEarningsSummaryResponse struct {
	TotalEarnings    float64 `json:"total_earnings"`
	PendingEarnings  float64 `json:"pending_earnings"`
	CompletedOrders  int     `json:"completed_orders"`
	CancelledOrders  int     `json:"cancelled_orders"`
}

type RiderLocationHistoryResponse struct {
	Locations []RiderLocationUpdateResponse `json:"locations"`
	Total     int64                         `json:"total"`
	Page      int                           `json:"page"`
	PageSize  int                           `json:"page_size"`
}

type RiderLocationUpdateResponse struct {
	ID        int64     `json:"id"`
	AgentID   int64     `json:"agent_id"`
	Latitude  float64   `json:"latitude"`
	Longitude float64   `json:"longitude"`
	RecordedAt time.Time `json:"recorded_at"`
	CreatedAt time.Time `json:"created_at"`
}

type AgentCODWalletResponse struct {
	ID                  int64     `json:"id"`
	AgentID             int64     `json:"agent_id"`
	TotalCashCollected  float64   `json:"total_cash_collected"`
	TotalCashDeposited  float64   `json:"total_cash_deposited"`
	LastReconciledAt    *time.Time `json:"last_reconciled_at,omitempty"`
	CreatedAt           time.Time  `json:"created_at"`
}

type ZoneSurgeRuleResponse struct {
	ID        int64     `json:"id"`
	ZoneID    int64     `json:"zone_id"`
	DayOfWeek *int      `json:"day_of_week,omitempty"`
	StartTime string    `json:"start_time"`
	EndTime   string    `json:"end_time"`
	Multiplier float64  `json:"multiplier"`
	Active    bool      `json:"active"`
	CreatedAt time.Time `json:"created_at"`
}

type ZoneSurgeRuleListResponse struct {
	Rules []ZoneSurgeRuleResponse `json:"rules"`
	Total int64                   `json:"total"`
	Page  int                     `json:"page"`
	PageSize int                  `json:"page_size"`
}