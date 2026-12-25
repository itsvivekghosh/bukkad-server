package order

import (
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

// ErrCartNotFound is returned when an operation targets a cart that does
// not exist. Handlers map it to 404 instead of leaking it as a 500.
var ErrCartNotFound = errors.New("cart not found")

type OrderStatus string

const (
	OrderStatusCreated   OrderStatus = "CREATED"
	OrderStatusConfirmed OrderStatus = "CONFIRMED"
	OrderStatusPreparing OrderStatus = "PREPARING"
	OrderStatusReady     OrderStatus = "READY"
	OrderStatusPickedUp  OrderStatus = "PICKED_UP"
	OrderStatusDelivered OrderStatus = "DELIVERED"
	OrderStatusCancelled OrderStatus = "CANCELLED"
	OrderStatusRefunded  OrderStatus = "REFUNDED"
	OrderStatusScheduled OrderStatus = "SCHEDULED"
)

type FulfillmentType string

const (
	FulfillmentDelivery FulfillmentType = "DELIVERY"
	FulfillmentPickup   FulfillmentType = "PICKUP"
)

type Order struct {
	ID                    int64           `json:"id" db:"id"`
	CustomerID            int64           `json:"customer_id" db:"customer_id"`
	RestaurantID          int64           `json:"restaurant_id" db:"restaurant_id"`
	RestaurantUUID        *string         `json:"restaurant_uuid,omitempty" db:"restaurant_uuid"`
	Status                OrderStatus     `json:"status" db:"status"`
	TotalAmount           decimal.Decimal `json:"total_amount" db:"total_amount"`
	Currency              string          `json:"currency" db:"currency"`
	CreatedAt             time.Time       `json:"created_at" db:"created_at"`
	UpdatedAt             time.Time       `json:"updated_at" db:"updated_at"`
	OrderNumber           string          `json:"order_number" db:"order_number"`
	DeliveredAt           *time.Time      `json:"delivered_at,omitempty" db:"delivered_at"`
	EstimatedDeliveryAt   *time.Time      `json:"estimated_delivery_at,omitempty" db:"estimated_delivery_at"`
	Subtotal              decimal.Decimal `json:"subtotal" db:"subtotal"`
	DeliveryFee           decimal.Decimal `json:"delivery_fee" db:"delivery_fee"`
	TaxAmount             decimal.Decimal `json:"tax_amount" db:"tax_amount"`
	DiscountAmount        decimal.Decimal `json:"discount_amount" db:"discount_amount"`
	LoyaltyPointsRedeemed int             `json:"loyalty_points_redeemed" db:"loyalty_points_redeemed"`
	TipAmount             decimal.Decimal `json:"tip_amount" db:"tip_amount"`
	DeliveryAddressID     *int64          `json:"delivery_address_id,omitempty" db:"delivery_address_id"`
	SpecialInstructions   string          `json:"special_instructions" db:"special_instructions"`
	EstimatedDeliveryTime *int            `json:"estimated_delivery_time,omitempty" db:"estimated_delivery_time"`
	ScheduledAt           *time.Time      `json:"scheduled_at,omitempty" db:"scheduled_at"`
	LiveETAMinutes        *int            `json:"live_eta_minutes,omitempty" db:"live_eta_minutes"`
	LiveETAAt             *time.Time      `json:"live_eta_at,omitempty" db:"live_eta_at"`
	WalletAmountUsed      decimal.Decimal `json:"wallet_amount_used" db:"wallet_amount_used"`
	FulfillmentType       FulfillmentType `json:"fulfillment_type" db:"fulfillment_type"`
	DeviceID              string          `json:"device_id" db:"device_id"`
	GuestPhone            string          `json:"guest_phone" db:"guest_phone"`
	GiftMessage           string          `json:"gift_message" db:"gift_message"`
	RecipientName         string          `json:"recipient_name" db:"recipient_name"`
	RecipientPhone        string          `json:"recipient_phone" db:"recipient_phone"`
	CancellationReason    string          `json:"cancellation_reason" db:"cancellation_reason"`
	CancelledBy           string          `json:"cancelled_by" db:"cancelled_by"`
	CouponID              *int64          `json:"coupon_id,omitempty" db:"coupon_id"`
	Version               int64                     `json:"version" db:"version"`
	TransitionHistory     *OrderTransitionHistory   `json:"transition_history,omitempty" db:"-"`
	IdempotencyKey        *string                   `json:"idempotency_key,omitempty" db:"idempotency_key"`
	ModifiableUntil       *time.Time                `json:"modifiable_until,omitempty" db:"modifiable_until"`
}

func (o *Order) CanCancel() bool {
	return o.Status == OrderStatusCreated || o.Status == OrderStatusConfirmed
}

// CanModify returns true if the order can still be modified (before modification window closes).
func (o *Order) CanModify() bool {
	if o.ModifiableUntil == nil {
		// No modification window set - allow modification if not yet delivered
		return o.Status != OrderStatusDelivered && o.Status != OrderStatusCancelled
	}
	return time.Now().Before(*o.ModifiableUntil) && o.Status != OrderStatusDelivered && o.Status != OrderStatusCancelled
}

type OrderItem struct {
	ID                  int64     `json:"id" db:"id"`
	OrderID             int64     `json:"order_id" db:"order_id"`
	MenuItemID          int64     `json:"menu_item_id" db:"menu_item_id"`
	MenuItemUUID        *string   `json:"menu_item_uuid,omitempty" db:"menu_item_uuid"`
	ItemName            string             `json:"item_name" db:"item_name"`
	UnitPrice           decimal.Decimal  `json:"unit_price" db:"unit_price"`
	Quantity            int              `json:"quantity" db:"quantity"`
	CreatedAt           time.Time `json:"created_at" db:"created_at"`
	SpecialInstructions string    `json:"special_instructions" db:"special_instructions"`
}

type OrderItemCustomization struct {
	ID                    int64              `json:"id" db:"id"`
	OrderItemID           int64              `json:"order_item_id" db:"order_item_id"`
	CustomizationChoiceID int64              `json:"customization_choice_id" db:"customization_choice_id"`
	AdditionalPrice       decimal.Decimal    `json:"additional_price" db:"additional_price"`
}

type Cart struct {
	ID           int64     `json:"id" db:"id"`
	CustomerID   int64     `json:"customer_id" db:"customer_id"`
	Status       string    `json:"status" db:"status"`
	CreatedAt    time.Time `json:"created_at" db:"created_at"`
	UpdatedAt    time.Time `json:"updated_at" db:"updated_at"`
	RestaurantID *int64    `json:"restaurant_id,omitempty" db:"restaurant_id"`
	CouponCode   string    `json:"coupon_code" db:"coupon_code"`
}

type CartItem struct {
	ID                  int64                   `json:"id" db:"id"`
	CartID              int64                   `json:"cart_id" db:"cart_id"`
	MenuItemID          int64                   `json:"menu_item_id" db:"menu_item_id"`
	MenuUUID            uuid.UUID              `json:"menu_item_uuid" db:"menu_item_uuid"`
	ItemName            string                  `json:"item_name" db:"item_name"`
	UnitPrice           decimal.Decimal         `json:"unit_price" db:"unit_price"`
	Quantity            int                     `json:"quantity" db:"quantity"`
	CreatedAt           time.Time               `json:"created_at" db:"created_at"`
	SpecialInstructions string                  `json:"special_instructions" db:"special_instructions"`
	Customizations      []CartItemCustomization `json:"customizations,omitempty"`
}

type CartItemCustomization struct {
	ID                    int64              `json:"id" db:"id"`
	CartItemID            int64              `json:"cart_item_id" db:"cart_item_id"`
	CustomizationChoiceID int64              `json:"customization_choice_id" db:"customization_choice_id"`
	AdditionalPrice       decimal.Decimal    `json:"additional_price" db:"additional_price"`
}

type Coupon struct {
	ID                    int64     `json:"id" db:"id"`
	Code                  string    `json:"code" db:"code"`
	Description           string    `json:"description" db:"description"`
	DiscountType          string            `json:"discount_type" db:"discount_type"`
	DiscountValue         decimal.Decimal `json:"discount_value" db:"discount_value"`
	MinimumOrderAmount    *decimal.Decimal `json:"minimum_order_amount,omitempty" db:"minimum_order_amount"`
	MaximumDiscountAmount *decimal.Decimal `json:"maximum_discount_amount,omitempty" db:"maximum_discount_amount"`
	ValidFrom             time.Time `json:"valid_from" db:"valid_from"`
	ValidUntil            time.Time `json:"valid_until" db:"valid_until"`
	UsageLimit            *int      `json:"usage_limit,omitempty" db:"usage_limit"`
	UsedCount             int       `json:"used_count" db:"used_count"`
	PerUserLimit          *int      `json:"per_user_limit,omitempty" db:"per_user_limit"`
	Active                bool      `json:"active" db:"active"`
	RestaurantID          *int64    `json:"restaurant_id,omitempty" db:"restaurant_id"`
	CreatedAt             time.Time `json:"created_at" db:"created_at"`
}

type CouponUsage struct {
	ID         int64     `json:"id" db:"id"`
	CouponID   int64     `json:"coupon_id" db:"coupon_id"`
	CustomerID int64     `json:"customer_id" db:"customer_id"`
	OrderID    *int64    `json:"order_id,omitempty" db:"order_id"`
	UsedAt     time.Time `json:"used_at" db:"used_at"`
}

type SubscriptionPlan struct {
	ID                int64      `json:"id" db:"id"`
	UserID            int64      `json:"user_id" db:"user_id"`
	RestaurantID      int64      `json:"restaurant_id" db:"restaurant_id"`
	Title             string     `json:"title" db:"title"`
	ItemsJSON         string     `json:"items_json" db:"items_json"`
	Weekday           string     `json:"weekday" db:"weekday"`
	DeliveryTime      string     `json:"delivery_time" db:"delivery_time"`
	DeliveryAddressID int64      `json:"delivery_address_id" db:"delivery_address_id"`
	PaymentMethod     string     `json:"payment_method" db:"payment_method"`
	Status            string     `json:"status" db:"status"`
	StartDate         time.Time  `json:"start_date" db:"start_date"`
	NextDeliveryDate  *time.Time `json:"next_delivery_date,omitempty" db:"next_delivery_date"`
	CreatedAt         time.Time  `json:"created_at" db:"created_at"`
}

type SubscriptionDelivery struct {
	ID                 int64     `json:"id" db:"id"`
	SubscriptionPlanID int64     `json:"subscription_plan_id" db:"subscription_plan_id"`
	OrderID            *int64    `json:"order_id,omitempty" db:"order_id"`
	ScheduledDate      time.Time `json:"scheduled_date" db:"scheduled_date"`
	Status             string    `json:"status" db:"status"`
}

type GiftCard struct {
	ID             int64             `json:"id" db:"id"`
	Code           string            `json:"code" db:"code"`
	Balance        decimal.Decimal   `json:"balance" db:"balance"`
	Status         string            `json:"status" db:"status"`
	CreatedAt      time.Time         `json:"created_at" db:"created_at"`
	UpdatedAt      time.Time         `json:"updated_at" db:"updated_at"`
	ExpiresAt      *time.Time        `json:"expires_at,omitempty" db:"expires_at"`
	Amount         decimal.Decimal   `json:"amount" db:"amount"`
	PurchasedBy    *int64            `json:"purchased_by,omitempty" db:"purchased_by"`
	RecipientEmail string     `json:"recipient_email" db:"recipient_email"`
	RecipientName  string     `json:"recipient_name" db:"recipient_name"`
	Message        string     `json:"message" db:"message"`
	RedeemedBy     *int64     `json:"redeemed_by,omitempty" db:"redeemed_by"`
	RedeemedAt     *time.Time `json:"redeemed_at,omitempty" db:"redeemed_at"`
}

type GiftOrder struct {
	ID                 int64     `json:"id" db:"id"`
	OrderID            int64     `json:"order_id" db:"order_id"`
	SenderUserID       *int64    `json:"sender_user_id,omitempty" db:"sender_user_id"`
	RecipientName      string    `json:"recipient_name" db:"recipient_name"`
	RecipientPhone     string    `json:"recipient_phone" db:"recipient_phone"`
	RecipientAddressID *int64    `json:"recipient_address_id,omitempty" db:"recipient_address_id"`
	Message            string    `json:"message" db:"message"`
	CreatedAt          time.Time `json:"created_at" db:"created_at"`
	UpdatedAt          time.Time `json:"updated_at" db:"updated_at"`
}

type GroupOrder struct {
	ID           int64      `json:"id" db:"id"`
	HostUserID   int64      `json:"host_user_id" db:"host_user_id"`
	RestaurantID int64      `json:"restaurant_id" db:"restaurant_id"`
	Status       string     `json:"status" db:"status"`
	CreatedAt    time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at" db:"updated_at"`
	Title        string     `json:"title" db:"title"`
	PlacedAt     *time.Time `json:"placed_at,omitempty" db:"placed_at"`
}

type GroupOrderMember struct {
	ID                 int64      `json:"id" db:"id"`
	GroupOrderID       int64      `json:"group_order_id" db:"group_order_id"`
	CustomerID         int64      `json:"customer_id" db:"customer_id"`
	Status             string     `json:"status" db:"status"`
	CreatedAt          time.Time  `json:"created_at" db:"created_at"`
	InvitePhone        string     `json:"invite_phone" db:"invite_phone"`
	AmountContribution *decimal.Decimal `json:"amount_contribution,omitempty" db:"amount_contribution"`
	Paid               bool       `json:"paid" db:"paid"`
	JoinedAt           *time.Time `json:"joined_at,omitempty" db:"joined_at"`
}

type OrderTimelineEvent struct {
	ID        int64     `json:"id" db:"id"`
	OrderID   int64     `json:"order_id" db:"order_id"`
	EventType string    `json:"event_type" db:"event_type"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	Status    string    `json:"status" db:"status"`
	Message   string    `json:"message" db:"message"`
	ActorID   *int64    `json:"actor_id,omitempty" db:"actor_id"`
	ActorRole string    `json:"actor_role" db:"actor_role"`
}

type OrderDeliveryProof struct {
	ID               int64      `json:"id" db:"id"`
	OrderID          int64      `json:"order_id" db:"order_id"`
	AgentID          *int64     `json:"agent_id,omitempty" db:"agent_id"`
	ProofType        string     `json:"proof_type" db:"proof_type"`
	Status           string     `json:"status" db:"status"`
	OTPCodeHash      string     `json:"otp_code_hash" db:"otp_code_hash"`
	OTPIssuedAt      *time.Time `json:"otp_issued_at,omitempty" db:"otp_issued_at"`
	OTPExpiresAt     *time.Time `json:"otp_expires_at,omitempty" db:"otp_expires_at"`
	OTPAttempts      int        `json:"otp_attempts" db:"otp_attempts"`
	VerifiedAt       *time.Time `json:"verified_at,omitempty" db:"verified_at"`
	PhotoStorageKey  string     `json:"photo_storage_key" db:"photo_storage_key"`
	PhotoUploadedAt  *time.Time `json:"photo_uploaded_at,omitempty" db:"photo_uploaded_at"`
	RecipientName    string     `json:"recipient_name" db:"recipient_name"`
	CaptureLatitude  *float64   `json:"capture_latitude,omitempty" db:"capture_latitude"`
	CaptureLongitude *float64   `json:"capture_longitude,omitempty" db:"capture_longitude"`
	Notes            string     `json:"notes" db:"notes"`
	CreatedAt        time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at" db:"updated_at"`
}

type OrderETASnapshot struct {
	ID                    int64      `json:"id" db:"id"`
	OrderID               int64      `json:"order_id" db:"order_id"`
	ETAMinutes            int        `json:"eta_minutes" db:"eta_minutes"`
	ActualMinutes         *int       `json:"actual_minutes,omitempty" db:"actual_minutes"`
	CreatedAt             time.Time  `json:"created_at" db:"created_at"`
	ETAAt                 *time.Time `json:"eta_at,omitempty" db:"eta_at"`
	ConfidenceLowMinutes  *int       `json:"confidence_low_minutes,omitempty" db:"confidence_low_minutes"`
	ConfidenceHighMinutes *int       `json:"confidence_high_minutes,omitempty" db:"confidence_high_minutes"`
	TrafficFactor         *decimal.Decimal `json:"traffic_factor,omitempty" db:"traffic_factor"`
	SurgeMultiplier       *decimal.Decimal `json:"surge_multiplier,omitempty" db:"surge_multiplier"`
	FactorsSummary        string     `json:"factors_summary" db:"factors_summary"`
}

type OrderInvoice struct {
	ID              int64      `json:"id" db:"id"`
	OrderID         int64      `json:"order_id" db:"order_id"`
	OrderNumber     string     `json:"order_number" db:"order_number"`
	InvoiceNumber   string     `json:"invoice_number" db:"invoice_number"`
	Currency        string     `json:"currency" db:"currency"`
	CustomerID      int64      `json:"customer_id" db:"customer_id"`
	RestaurantID    int64      `json:"restaurant_id" db:"restaurant_id"`
	GSTAmount       decimal.Decimal `json:"gst_amount" db:"gst_amount"`
	Total           decimal.Decimal `json:"total" db:"total"`
	CreatedAt       time.Time       `json:"created_at" db:"created_at"`
	UpdatedAt       time.Time       `json:"updated_at" db:"updated_at"`
	Subtotal        decimal.Decimal `json:"subtotal" db:"subtotal"`
	DeliveryFee     decimal.Decimal `json:"delivery_fee" db:"delivery_fee"`
	TaxAmount       decimal.Decimal `json:"tax_amount" db:"tax_amount"`
	CGSTAmount      decimal.Decimal `json:"cgst_amount" db:"cgst_amount"`
	SGSTAmount      decimal.Decimal `json:"sgst_amount" db:"sgst_amount"`
	DiscountAmount  decimal.Decimal `json:"discount_amount" db:"discount_amount"`
	TotalAmount     decimal.Decimal `json:"total_amount" db:"total_amount"`
	RestaurantGSTIN string     `json:"restaurant_gstin" db:"restaurant_gstin"`
	IssuedAt        time.Time  `json:"issued_at" db:"issued_at"`
	PDFStorageKey   string     `json:"pdf_storage_key" db:"pdf_storage_key"`
	PDFGeneratedAt  *time.Time `json:"pdf_generated_at,omitempty" db:"pdf_generated_at"`
	EmailedAt       *time.Time `json:"emailed_at,omitempty" db:"emailed_at"`
	EmailRecipient  string     `json:"email_recipient" db:"email_recipient"`
	EmailAttempts   int        `json:"email_attempts" db:"email_attempts"`
}

type Payment struct {
	ID            int64      `json:"id" db:"id"`
	OrderID       int64      `json:"order_id" db:"order_id"`
	CustomerID    int64             `json:"customer_id" db:"customer_id"`
	Amount        decimal.Decimal   `json:"amount" db:"amount"`
	Currency      string            `json:"currency" db:"currency"`
	Method        string     `json:"method" db:"method"`
	Status        string     `json:"status" db:"status"`
	TransactionID string     `json:"transaction_id" db:"transaction_id"`
	Provider      string     `json:"provider" db:"provider"`
	PaidAt        *time.Time `json:"paid_at,omitempty" db:"paid_at"`
	CreatedAt     time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at" db:"updated_at"`
}

type Dispute struct {
	ID         int64     `json:"id" db:"id"`
	PaymentID  int64     `json:"payment_id" db:"payment_id"`
	CustomerID int64     `json:"customer_id" db:"customer_id"`
	OrderID    int64     `json:"order_id" db:"order_id"`
	Reason     string          `json:"reason" db:"reason"`
	Status     string          `json:"status" db:"status"`
	Amount     decimal.Decimal `json:"amount" db:"amount"`
	Resolution string          `json:"resolution" db:"resolution"`
	CreatedAt  time.Time `json:"created_at" db:"created_at"`
	UpdatedAt  time.Time `json:"updated_at" db:"updated_at"`
}

type OrderCreateRequest struct {
	CustomerID          int64              `json:"customer_id" validate:"required" form:"customer_id" query:"customer_id"`
	RestaurantID        int64              `json:"restaurant_id" validate:"required" form:"restaurant_id" query:"restaurant_id"`
	RestaurantUUID      string             `json:"restaurant_uuid" form:"restaurant_uuid" query:"restaurant_uuid"`
	Items               []OrderItemRequest `json:"items" validate:"required,min=1" form:"items" query:"items"`
	DeliveryAddressID   *int64             `json:"delivery_address_id" form:"delivery_address_id" query:"delivery_address_id"`
	SpecialInstructions string             `json:"special_instructions" form:"special_instructions" query:"special_instructions"`
	ScheduledAt         *time.Time         `json:"scheduled_at" form:"scheduled_at" query:"scheduled_at"`
	FulfillmentType     FulfillmentType    `json:"fulfillment_type" form:"fulfillment_type" query:"fulfillment_type"`
	CouponCode          string             `json:"coupon_code" form:"coupon_code" query:"coupon_code"`
	WalletAmountUsed    decimal.Decimal `json:"wallet_amount_used" form:"wallet_amount_used" query:"wallet_amount_used"`
	TipAmount           decimal.Decimal `json:"tip_amount" form:"tip_amount" query:"tip_amount"`
	DeviceID            string             `json:"device_id" form:"device_id" query:"device_id"`
	GuestPhone          string             `json:"guest_phone" form:"guest_phone" query:"guest_phone"`
	GiftMessage         string             `json:"gift_message" form:"gift_message" query:"gift_message"`
	RecipientName       string             `json:"recipient_name" form:"recipient_name" query:"recipient_name"`
	RecipientPhone      string             `json:"recipient_phone" form:"recipient_phone" query:"recipient_phone"`
	IdempotencyKey      string             `json:"idempotency_key" validate:"required" form:"idempotency_key" query:"idempotency_key"`
}

type OrderItemRequest struct {
	MenuItemID          int64                  `json:"menu_item_id" form:"menu_item_id" query:"menu_item_id"`
	MenuItemUUID        string                 `json:"menu_item_uuid" form:"menu_item_uuid" query:"menu_item_uuid"`
	ItemName            string                 `json:"item_name" validate:"required" form:"item_name" query:"item_name"`
	UnitPrice           decimal.Decimal      `json:"unit_price" validate:"required" form:"unit_price" query:"unit_price"`
	Quantity            int                  `json:"quantity" validate:"required,min=1" form:"quantity" query:"quantity"`
	SpecialInstructions string                 `json:"special_instructions" form:"special_instructions" query:"special_instructions"`
	Customizations      []CustomizationRequest `json:"customizations" form:"customizations" query:"customizations"`
}

type CustomizationRequest struct {
	CustomizationChoiceID int64              `json:"customization_choice_id" validate:"required"`
	AdditionalPrice       decimal.Decimal    `json:"additional_price"`
}

type SubscriptionItemRequest struct {
	MenuItemID int64 `json:"menu_item_id" validate:"required"`
	Quantity   int   `json:"quantity" validate:"required,min=1"`
}

// OrderCreateAsyncResponse is returned immediately for async order creation (202 Accepted).
type OrderCreateAsyncResponse struct {
	OrderID     int64  `json:"order_id"`
	OrderNumber string `json:"order_number"`
	Status      string `json:"status"`
	PollURL     string `json:"poll_url"`
}

type OrderResponse struct {
	*Order
	Items         []OrderItemResponse   `json:"items"`
	Timeline      []*OrderTimelineEvent `json:"timeline"`
	DeliveryProof *OrderDeliveryProof   `json:"delivery_proof,omitempty"`
	Invoice       *OrderInvoice         `json:"invoice,omitempty"`
}

type OrderItemResponse struct {
	*OrderItem
	Customizations []OrderItemCustomization `json:"customizations"`
}

// ScheduledOrder represents a scheduled order
type ScheduledOrder struct {
	ID                  uuid.UUID          `json:"id" db:"id"`
	CustomerID          int64              `json:"customer_id" db:"customer_id"`
	RestaurantID        int64              `json:"restaurant_id" db:"restaurant_id"`
	Status              string             `json:"status" db:"status"` // PENDING, PROCESSED, FAILED
	Items               []OrderItemRequest `json:"items" db:"items"`
	FulfillmentType     FulfillmentType    `json:"fulfillment_type" db:"fulfillment_type"`
	ScheduledAt         *time.Time         `json:"scheduled_at,omitempty" db:"scheduled_at"`
	DeliveryAddressID   *int64             `json:"delivery_address_id,omitempty" db:"delivery_address_id"`
	SpecialInstructions string             `json:"special_instructions,omitempty" db:"special_instructions"`
	CreatedAt           time.Time          `json:"created_at" db:"created_at"`
	UpdatedAt           time.Time          `json:"updated_at" db:"updated_at"`
}

// Invoice represents an order invoice
type Invoice struct {
	ID              uuid.UUID `json:"id" db:"id"`
	OrderID         int64     `json:"order_id" db:"order_id"`
	InvoiceNumber   string    `json:"invoice_number" db:"invoice_number"`
	Subtotal        decimal.Decimal `json:"subtotal" db:"subtotal"`
	DeliveryFee     decimal.Decimal `json:"delivery_fee" db:"delivery_fee"`
	TaxAmount       decimal.Decimal `json:"tax_amount" db:"tax_amount"`
	CGSTAmount      decimal.Decimal `json:"cgst_amount" db:"cgst_amount"`
	SGSTAmount      decimal.Decimal `json:"sgst_amount" db:"sgst_amount"`
	DiscountAmount  decimal.Decimal `json:"discount_amount" db:"discount_amount"`
	TotalAmount     decimal.Decimal `json:"total_amount" db:"total_amount"`
	RestaurantGSTIN string    `json:"restaurant_gstin" db:"restaurant_gstin"`
	IssuedAt        time.Time `json:"issued_at" db:"issued_at"`
	CreatedAt       time.Time `json:"created_at" db:"created_at"`
	UpdatedAt       time.Time `json:"updated_at" db:"updated_at"`
}

// OrderETA represents an order ETA estimate
type OrderETA struct {
	ID             int64     `json:"id" db:"id"`
	OrderID        int64     `json:"order_id" db:"order_id"`
	RestaurantID   int64     `json:"restaurant_id" db:"restaurant_id"`
	ETAMinutes     int       `json:"eta_minutes" db:"eta_minutes"`
	ConfidenceLow  int       `json:"confidence_low" db:"confidence_low"`
	ConfidenceHigh int       `json:"confidence_high" db:"confidence_high"`
	CalculatedAt   time.Time `json:"calculated_at" db:"calculated_at"`
	Factors        string    `json:"factors" db:"factors"`
	CreatedAt      time.Time `json:"created_at" db:"created_at"`
	UpdatedAt      time.Time `json:"updated_at" db:"updated_at"`
}

// CouponFilter represents filters for querying coupons
type CouponFilter struct {
	RestaurantID *int64
	Active       *bool
	Code         *string
	Limit        int
	Offset       int
	CursorID     int64 // Cursor-based pagination: coupons with id < cursorID
}

// OrderFilter represents filters for querying orders
type OrderFilter struct {
	CustomerID   *int64
	RestaurantID *int64
	Status       *string
	Limit        int
	Offset       int
	CursorID     int64 // Cursor-based pagination: orders with id < cursorID
}

// RestaurantSettlement represents a restaurant settlement
type RestaurantSettlement struct {
	ID             int64      `json:"id" db:"id"`
	RestaurantID   int64      `json:"restaurant_id" db:"restaurant_id"`
	PeriodStart    time.Time  `json:"period_start" db:"period_start"`
	PeriodEnd      time.Time  `json:"period_end" db:"period_end"`
	TotalOrders    int             `json:"total_orders" db:"total_orders"`
	TotalRevenue   decimal.Decimal `json:"total_revenue" db:"total_revenue"`
	CommissionRate decimal.Decimal `json:"commission_rate" db:"commission_rate"`
	CommissionAmt  decimal.Decimal `json:"commission_amount" db:"commission_amount"`
	NetAmount      decimal.Decimal `json:"net_amount" db:"net_amount"`
	Status         string     `json:"status" db:"status"`
	CreatedAt      time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at" db:"updated_at"`
	PaidAt         *time.Time `json:"paid_at,omitempty" db:"paid_at"`
}

// RestaurantSettlementFilter represents filters for querying restaurant settlements
type RestaurantSettlementFilter struct {
	RestaurantID *int64
	Status       *string
	PeriodStart  *time.Time
	PeriodEnd    *time.Time
	Limit        int
	Offset       int
}

// RestaurantCommission represents a restaurant commission
type RestaurantCommission struct {
	ID             int64     `json:"id" db:"id"`
	RestaurantID   int64     `json:"restaurant_id" db:"restaurant_id"`
	OrderID        int64     `json:"order_id" db:"order_id"`
	CommissionRate decimal.Decimal `json:"commission_rate" db:"commission_rate"`
	CommissionAmt  decimal.Decimal `json:"commission_amount" db:"commission_amount"`
	Status         string    `json:"status" db:"status"`
	CreatedAt      time.Time `json:"created_at" db:"created_at"`
	UpdatedAt      time.Time `json:"updated_at" db:"updated_at"`
}

// RestaurantCommissionFilter represents filters for querying restaurant commissions
type RestaurantCommissionFilter struct {
	RestaurantID *int64
	Status       *string
	DateFrom     *time.Time
	DateTo       *time.Time
	Limit        int
	Offset       int
}

// Subscription represents a recurring order subscription
type Subscription struct {
	ID                  uuid.UUID          `json:"id" db:"id"`
	CustomerID          int64              `json:"customer_id" db:"customer_id"`
	RestaurantID        int64              `json:"restaurant_id" db:"restaurant_id"`
	Status              string             `json:"status" db:"status"`
	Items               []OrderItemRequest `json:"items"`
	FulfillmentType     FulfillmentType    `json:"fulfillment_type"`
	ScheduledAt         *time.Time         `json:"scheduled_at,omitempty" db:"scheduled_at"`
	DeliveryAddressID   *int64             `json:"delivery_address_id,omitempty" db:"delivery_address_id"`
	SpecialInstructions string             `json:"special_instructions,omitempty" db:"special_instructions"`
	CreatedAt           time.Time          `json:"created_at" db:"created_at"`
	UpdatedAt           time.Time          `json:"updated_at" db:"updated_at"`
}

// OrderUpdateRequest represents a request to update an order
type OrderUpdateRequest struct {
	CustomerID          *int64           `json:"customer_id"`
	RestaurantID        *int64           `json:"restaurant_id"`
	Status              *OrderStatus     `json:"status"`
	TotalAmount         *decimal.Decimal   `json:"total_amount"`
	DeliveryAddressID   *int64           `json:"delivery_address_id"`
	SpecialInstructions *string          `json:"special_instructions"`
	FulfillmentType     *FulfillmentType `json:"fulfillment_type"`
}
