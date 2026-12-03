package dto

import (
	"time"

	"github.com/shopspring/decimal"
)

// OrderResponse represents the order response.
type OrderResponse struct {
	ID                    int64           `json:"id"`
	CustomerID            int64           `json:"customer_id"`
	RestaurantID          int64           `json:"restaurant_id"`
	Status                string          `json:"status"`
	TotalAmount           decimal.Decimal `json:"total_amount"`
	Currency              string          `json:"currency"`
	OrderNumber           string          `json:"order_number"`
	Subtotal              decimal.Decimal `json:"subtotal"`
	DeliveryFee           decimal.Decimal `json:"delivery_fee"`
	TaxAmount             decimal.Decimal `json:"tax_amount"`
	DiscountAmount        decimal.Decimal `json:"discount_amount"`
	LoyaltyPointsRedeemed int             `json:"loyalty_points_redeemed"`
	TipAmount             decimal.Decimal `json:"tip_amount"`
	DeliveryAddressID     *int64          `json:"delivery_address_id,omitempty"`
	SpecialInstructions   string          `json:"special_instructions,omitempty"`
	EstimatedDeliveryTime *int            `json:"estimated_delivery_time,omitempty"`
	ScheduledAt           *time.Time      `json:"scheduled_at,omitempty"`
	LiveETAMinutes        *int            `json:"live_eta_minutes,omitempty"`
	LiveETAAt             *time.Time      `json:"live_eta_at,omitempty"`
	WalletAmountUsed      decimal.Decimal `json:"wallet_amount_used"`
	FulfillmentType       string          `json:"fulfillment_type"`
	DeviceID              string          `json:"device_id,omitempty"`
	GuestPhone            string          `json:"guest_phone,omitempty"`
	GiftMessage           string          `json:"gift_message,omitempty"`
	RecipientName         string          `json:"recipient_name,omitempty"`
	RecipientPhone        string          `json:"recipient_phone,omitempty"`
	CancellationReason    string          `json:"cancellation_reason,omitempty"`
	CancelledBy           string          `json:"cancelled_by,omitempty"`
	CouponID              *int64          `json:"coupon_id,omitempty"`
	Version               int64           `json:"version"`
	CreatedAt             time.Time       `json:"created_at"`
	UpdatedAt             time.Time       `json:"updated_at"`
	DeliveredAt           *time.Time      `json:"delivered_at,omitempty"`
	EstimatedDeliveryAt   *time.Time      `json:"estimated_delivery_at,omitempty"`
	Items                 []*OrderItemResponse `json:"items,omitempty"`
	Timeline              []*TimelineEventResponse `json:"timeline,omitempty"`
	DeliveryProof         *DeliveryProofResponse `json:"delivery_proof,omitempty"`
	Invoice               *InvoiceResponse `json:"invoice,omitempty"`
}

// OrderItemResponse represents the order item response.
type OrderItemResponse struct {
	ID                   int64           `json:"id"`
	OrderID              int64           `json:"order_id"`
	MenuItemID           int64           `json:"menu_item_id"`
	ItemName             string          `json:"item_name"`
	UnitPrice            decimal.Decimal `json:"unit_price"`
	Quantity             int             `json:"quantity"`
	SpecialInstructions  string          `json:"special_instructions,omitempty"`
	CreatedAt            time.Time       `json:"created_at"`
	Customizations       []*CustomizationResponse `json:"customizations,omitempty"`
}

// CustomizationResponse represents a customization response.
type CustomizationResponse struct {
	ID                   int64           `json:"id"`
	OrderItemID          int64           `json:"order_item_id"`
	CustomizationChoiceID int64          `json:"customization_choice_id"`
	AdditionalPrice      decimal.Decimal `json:"additional_price"`
}

// TimelineEventResponse represents a timeline event response.
type TimelineEventResponse struct {
	ID        int64     `json:"id"`
	OrderID   int64     `json:"order_id"`
	EventType string    `json:"event_type"`
	Status    string    `json:"status"`
	Message   string    `json:"message"`
	ActorID   *int64    `json:"actor_id,omitempty"`
	ActorRole string    `json:"actor_role,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

// DeliveryProofResponse represents a delivery proof response.
type DeliveryProofResponse struct {
	ID                int64      `json:"id"`
	OrderID           int64      `json:"order_id"`
	AgentID           *int64     `json:"agent_id,omitempty"`
	ProofType         string     `json:"proof_type"`
	Status            string     `json:"status"`
	OTPCodeHash       string     `json:"otp_code_hash,omitempty"`
	OTPIssuedAt       *time.Time `json:"otp_issued_at,omitempty"`
	OTPExpiresAt      *time.Time `json:"otp_expires_at,omitempty"`
	OTPAttempts       int        `json:"otp_attempts"`
	VerifiedAt        *time.Time `json:"verified_at,omitempty"`
	PhotoStorageKey   string     `json:"photo_storage_key,omitempty"`
	PhotoUploadedAt   *time.Time `json:"photo_uploaded_at,omitempty"`
	RecipientName     string     `json:"recipient_name,omitempty"`
	CaptureLatitude   *float64   `json:"capture_latitude,omitempty"`
	CaptureLongitude  *float64   `json:"capture_longitude,omitempty"`
	Notes             string     `json:"notes,omitempty"`
	CreatedAt         time.Time  `json:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at"`
}

