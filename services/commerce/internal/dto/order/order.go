package order

import (
	"time"

	"github.com/shopspring/decimal"
)

// Request DTOs
type CreateOrderRequest struct {
	CustomerID        int64   `json:"customer_id" validate:"required"`
	RestaurantID      int64   `json:"restaurant_id" validate:"required"`
	Items             []OrderItemRequest      `json:"items" validate:"required,min=1"`
	DeliveryAddressID *int64                  `json:"delivery_address_id"`
	SpecialInstructions string                `json:"special_instructions"`
	ScheduledAt       *time.Time              `json:"scheduled_at"`
	FulfillmentType   string                  `json:"fulfillment_type"`
	CouponCode        string                  `json:"coupon_code"`
	WalletAmountUsed  string                  `json:"wallet_amount_used"`
	TipAmount         string                  `json:"tip_amount"`
	DeviceID          string                  `json:"device_id"`
	GuestPhone        string                  `json:"guest_phone"`
	GiftMessage       string                  `json:"gift_message"`
	RecipientName     string                  `json:"recipient_name"`
	RecipientPhone    string                  `json:"recipient_phone"`
	IdempotencyKey    string                  `json:"idempotency_key" validate:"required"`
}

type OrderItemRequest struct {
	MenuItemID           int64                   `json:"menu_item_id" validate:"required"`
	ItemName             string                  `json:"item_name" validate:"required"`
	UnitPrice            decimal.Decimal         `json:"unit_price" validate:"required"`
	Quantity             int                     `json:"quantity" validate:"required,min=1"`
	SpecialInstructions  string                  `json:"special_instructions"`
	Customizations       []CustomizationRequest  `json:"customizations"`
}

type CustomizationRequest struct {
	CustomizationChoiceID int64           `json:"customization_choice_id" validate:"required"`
	AdditionalPrice       decimal.Decimal `json:"additional_price"`
}

type UpdateOrderRequest struct {
	Status              *string `json:"status"`
	SpecialInstructions *string          `json:"special_instructions"`
	ScheduledAt         *time.Time       `json:"scheduled_at"`
	DeliveryAddressID   *int64           `json:"delivery_address_id"`
	TipAmount           *string          `json:"tip_amount"`
}

type CouponRequest struct {
	Code                  string          `json:"code" validate:"required"`
	Description           string          `json:"description"`
	DiscountType          string          `json:"discount_type" validate:"required,oneof=PERCENTAGE FLAT"`
	DiscountValue         decimal.Decimal `json:"discount_value" validate:"required"`
	MinimumOrderAmount    *decimal.Decimal `json:"minimum_order_amount"`
	MaximumDiscountAmount *decimal.Decimal `json:"maximum_discount_amount"`
	ValidFrom             time.Time       `json:"valid_from" validate:"required"`
	ValidUntil            time.Time       `json:"valid_until" validate:"required"`
	UsageLimit            *int            `json:"usage_limit"`
	PerUserLimit          *int            `json:"per_user_limit"`
	Active                bool            `json:"active"`
	RestaurantID          *int64          `json:"restaurant_id"`
}

type GiftCardPurchaseRequest struct {
	Amount         decimal.Decimal `json:"amount" validate:"required,gt=0"`
	RecipientEmail string          `json:"recipient_email" validate:"required,email"`
	RecipientName  string          `json:"recipient_name" validate:"required"`
	Message        string          `json:"message"`
}

type GiftCardRedeemRequest struct {
	Code string `json:"code" validate:"required"`
}

type SubscriptionPlanRequest struct {
	Title             string          `json:"title" validate:"required"`
	Items             []SubscriptionItemRequest `json:"items" validate:"required,min=1"`
	Weekday           string          `json:"weekday" validate:"required"`
	DeliveryTime      string          `json:"delivery_time" validate:"required"`
	DeliveryAddressID int64           `json:"delivery_address_id" validate:"required"`
	PaymentMethod     string          `json:"payment_method" validate:"required"`
}

type SubscriptionItemRequest struct {
	MenuItemID  int64           `json:"menu_item_id" validate:"required"`
	Quantity    int             `json:"quantity" validate:"required,min=1"`
	UnitPrice   decimal.Decimal `json:"unit_price" validate:"required,gt=0"`
}

type GroupOrderRequest struct {
	RestaurantID int64  `json:"restaurant_id" validate:"required"`
	Title        string `json:"title" validate:"required"`
}

type GroupOrderInviteRequest struct {
	PhoneNumbers []string `json:"phone_numbers" validate:"required,min=1"`
}

type GroupOrderSplitRequest struct {
	Splits []GroupOrderSplitItem `json:"splits" validate:"required,min=1"`
}

type GroupOrderSplitItem struct {
	CustomerID int64           `json:"customer_id" validate:"required"`
	Amount     decimal.Decimal `json:"amount" validate:"required,gt=0"`
}

type BatchOrderRequest struct {
	Orders []CreateOrderRequest `json:"orders" validate:"required,min=1,max=100"`
}

// Response DTOs
type OrderResponse struct {
	ID                    int64                   `json:"id"`
	CustomerID            int64                   `json:"customer_id"`
	RestaurantID          int64                   `json:"restaurant_id"`
	Status                string                  `json:"status"`
	TotalAmount           decimal.Decimal         `json:"total_amount"`
	Currency              string                  `json:"currency"`
	OrderNumber           string                  `json:"order_number"`
	CreatedAt             time.Time               `json:"created_at"`
	UpdatedAt             time.Time               `json:"updated_at"`
	DeliveredAt           *time.Time              `json:"delivered_at,omitempty"`
	EstimatedDeliveryAt   *time.Time              `json:"estimated_delivery_at,omitempty"`
	Subtotal              decimal.Decimal         `json:"subtotal"`
	DeliveryFee           decimal.Decimal         `json:"delivery_fee"`
	TaxAmount             decimal.Decimal         `json:"tax_amount"`
	DiscountAmount        decimal.Decimal         `json:"discount_amount"`
	LoyaltyPointsRedeemed int                     `json:"loyalty_points_redeemed"`
	TipAmount             decimal.Decimal         `json:"tip_amount"`
	DeliveryAddressID     *int64                  `json:"delivery_address_id,omitempty"`
	SpecialInstructions   string                  `json:"special_instructions"`
	EstimatedDeliveryTime *int                    `json:"estimated_delivery_time,omitempty"`
	ScheduledAt           *time.Time              `json:"scheduled_at,omitempty"`
	LiveETAMinutes        *int                    `json:"live_eta_minutes,omitempty"`
	LiveETAAt             *time.Time              `json:"live_eta_at,omitempty"`
	WalletAmountUsed      decimal.Decimal         `json:"wallet_amount_used"`
	FulfillmentType       string                  `json:"fulfillment_type"`
	DeviceID              string                  `json:"device_id"`
	GuestPhone            string                  `json:"guest_phone"`
	GiftMessage           string                  `json:"gift_message"`
	RecipientName         string                  `json:"recipient_name"`
	RecipientPhone        string                  `json:"recipient_phone"`
	CancellationReason    string                  `json:"cancellation_reason"`
	CancelledBy           string                  `json:"cancelled_by"`
	CouponID              *int64                  `json:"coupon_id,omitempty"`
	Version               int64                   `json:"version"`
	Items                 []OrderItemResponse     `json:"items"`
	Timeline              []OrderTimelineEventResponse `json:"timeline"`
	DeliveryProof         *OrderDeliveryProofResponse `json:"delivery_proof,omitempty"`
	Invoice               *OrderInvoiceResponse   `json:"invoice,omitempty"`
}

type OrderItemResponse struct {
	ID                    int64                   `json:"id"`
	OrderID               int64                   `json:"order_id"`
	MenuItemID            int64                   `json:"menu_item_id"`
	ItemName              string                  `json:"item_name"`
	UnitPrice             decimal.Decimal         `json:"unit_price"`
	Quantity              int                     `json:"quantity"`
	CreatedAt             time.Time               `json:"created_at"`
	SpecialInstructions   string                  `json:"special_instructions"`
	Customizations        []OrderItemCustomizationResponse `json:"customizations"`
}

type OrderItemCustomizationResponse struct {
	ID                   int64           `json:"id"`
	OrderItemID          int64           `json:"order_item_id"`
	CustomizationChoiceID int64          `json:"customization_choice_id"`
	AdditionalPrice      decimal.Decimal `json:"additional_price"`
}

type OrderTimelineEventResponse struct {
	ID        int64     `json:"id"`
	OrderID   int64     `json:"order_id"`
	EventType string    `json:"event_type"`
	CreatedAt time.Time `json:"created_at"`
	Status    string    `json:"status"`
	Message   string    `json:"message"`
	ActorID   *int64    `json:"actor_id,omitempty"`
	ActorRole string    `json:"actor_role"`
}

type OrderDeliveryProofResponse struct {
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

type OrderInvoiceResponse struct {
	ID              int64           `json:"id"`
	OrderID         int64           `json:"order_id"`
	InvoiceNumber   string          `json:"invoice_number"`
	GSTAmount       decimal.Decimal `json:"gst_amount"`
	Total           decimal.Decimal `json:"total"`
	CreatedAt       time.Time       `json:"created_at"`
	Subtotal        decimal.Decimal `json:"subtotal"`
	DeliveryFee     decimal.Decimal `json:"delivery_fee"`
	TaxAmount       decimal.Decimal `json:"tax_amount"`
	CGSTAmount      decimal.Decimal `json:"cgst_amount"`
	SGSTAmount      decimal.Decimal `json:"sgst_amount"`
	DiscountAmount  decimal.Decimal `json:"discount_amount"`
	TotalAmount     decimal.Decimal `json:"total_amount"`
	RestaurantGSTIN string          `json:"restaurant_gstin"`
	IssuedAt        time.Time       `json:"issued_at"`
	PDFStorageKey   string          `json:"pdf_storage_key"`
	PDFGeneratedAt  *time.Time      `json:"pdf_generated_at,omitempty"`
	EmailedAt       *time.Time      `json:"emailed_at,omitempty"`
	EmailRecipient  string          `json:"email_recipient"`
	EmailAttempts   int             `json:"email_attempts"`
}

type OrderListResponse struct {
	Orders   []OrderResponse `json:"orders"`
	Total    int64           `json:"total"`
	Page     int             `json:"page"`
	PageSize int             `json:"page_size"`
}

type CartResponse struct {
	ID           int64               `json:"id"`
	CustomerID   int64               `json:"customer_id"`
	Status       string              `json:"status"`
	CreatedAt    time.Time           `json:"created_at"`
	UpdatedAt    time.Time           `json:"updated_at"`
	RestaurantID *int64              `json:"restaurant_id,omitempty"`
	CouponCode   string              `json:"coupon_code"`
	Items        []CartItemResponse  `json:"items"`
}

type CartItemResponse struct {
	ID                   int64                     `json:"id"`
	CartID               int64                     `json:"cart_id"`
	MenuItemID           int64                     `json:"menu_item_id"`
	ItemName             string                    `json:"item_name"`
	UnitPrice            decimal.Decimal           `json:"unit_price"`
	Quantity             int                       `json:"quantity"`
	CreatedAt            time.Time                 `json:"created_at"`
	SpecialInstructions  string                    `json:"special_instructions"`
	Customizations       []CartItemCustomizationResponse `json:"customizations"`
}

type CartItemCustomizationResponse struct {
	ID                   int64           `json:"id"`
	CartItemID           int64           `json:"cart_item_id"`
	CustomizationChoiceID int64          `json:"customization_choice_id"`
	AdditionalPrice      decimal.Decimal `json:"additional_price"`
}

type CouponResponse struct {
	ID                    int64           `json:"id"`
	Code                  string          `json:"code"`
	Description           string          `json:"description"`
	DiscountType          string          `json:"discount_type"`
	DiscountValue         decimal.Decimal `json:"discount_value"`
	MinimumOrderAmount    *decimal.Decimal `json:"minimum_order_amount,omitempty"`
	MaximumDiscountAmount *decimal.Decimal `json:"maximum_discount_amount,omitempty"`
	ValidFrom             time.Time       `json:"valid_from"`
	ValidUntil            time.Time       `json:"valid_until"`
	UsageLimit            *int            `json:"usage_limit,omitempty"`
	UsedCount             int             `json:"used_count"`
	PerUserLimit          *int            `json:"per_user_limit,omitempty"`
	Active                bool            `json:"active"`
	RestaurantID          *int64          `json:"restaurant_id,omitempty"`
	CreatedAt             time.Time       `json:"created_at"`
}

type GiftCardResponse struct {
	ID              int64           `json:"id"`
	Code            string          `json:"code"`
	Balance         decimal.Decimal `json:"balance"`
	Status          string          `json:"status"`
	CreatedAt       time.Time       `json:"created_at"`
	ExpiresAt       *time.Time      `json:"expires_at,omitempty"`
	Amount          decimal.Decimal `json:"amount"`
	PurchasedBy     *int64          `json:"purchased_by,omitempty"`
	RecipientEmail  string          `json:"recipient_email"`
	RecipientName   string          `json:"recipient_name"`
	Message         string          `json:"message"`
	RedeemedBy      *int64          `json:"redeemed_by,omitempty"`
	RedeemedAt      *time.Time      `json:"redeemed_at,omitempty"`
}

type SubscriptionPlanResponse struct {
	ID                  int64     `json:"id"`
	UserID              int64     `json:"user_id"`
	RestaurantID        int64     `json:"restaurant_id"`
	Title               string    `json:"title"`
	ItemsJSON           string    `json:"items_json"`
	Weekday             string    `json:"weekday"`
	DeliveryTime        string    `json:"delivery_time"`
	DeliveryAddressID   int64     `json:"delivery_address_id"`
	PaymentMethod       string    `json:"payment_method"`
	Status              string    `json:"status"`
	StartDate           time.Time `json:"start_date"`
	NextDeliveryDate    *time.Time `json:"next_delivery_date,omitempty"`
	CreatedAt           time.Time `json:"created_at"`
}

type GroupOrderResponse struct {
	ID          int64                   `json:"id"`
	HostUserID  int64                   `json:"host_user_id"`
	RestaurantID int64                  `json:"restaurant_id"`
	Status      string                  `json:"status"`
	CreatedAt   time.Time               `json:"created_at"`
	UpdatedAt   time.Time               `json:"updated_at"`
	Title       string                  `json:"title"`
	PlacedAt    *time.Time              `json:"placed_at,omitempty"`
	Members     []GroupOrderMemberResponse `json:"members"`
}

type GroupOrderMemberResponse struct {
	ID                  int64           `json:"id"`
	GroupOrderID        int64           `json:"group_order_id"`
	CustomerID          int64           `json:"customer_id"`
	Status              string          `json:"status"`
	CreatedAt           time.Time       `json:"created_at"`
	InvitePhone         string          `json:"invite_phone"`
	AmountContribution  *decimal.Decimal `json:"amount_contribution,omitempty"`
	Paid                bool            `json:"paid"`
	JoinedAt            *time.Time      `json:"joined_at,omitempty"`
}