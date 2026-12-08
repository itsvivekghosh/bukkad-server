package entity

import (
	"time"
	)

// Order represents an order entity.
type Order struct {
	ID                   int64     `json:"id" db:"id"`
	CustomerID           int64     `json:"customer_id" db:"customer_id"`
	RestaurantID         int64     `json:"restaurant_id" db:"restaurant_id"`
	Status               string    `json:"status" db:"status"`
	TotalAmount          float64   `json:"total_amount" db:"total_amount"`
	Currency             string    `json:"currency" db:"currency"`
	OrderNumber          string    `json:"order_number" db:"order_number"`
	DeliveredAt          *time.Time `json:"delivered_at,omitempty" db:"delivered_at"`
	EstimatedDeliveryAt  *time.Time `json:"estimated_delivery_at,omitempty" db:"estimated_delivery_at"`
	DeliveryAgentID      *int64    `json:"delivery_agent_id,omitempty" db:"delivery_agent_id"`
	WalletAmountUsed     float64   `json:"wallet_amount_used" db:"wallet_amount_used"`
	ScheduledAt          *time.Time `json:"scheduled_at,omitempty" db:"scheduled_at"`
	CancellationReason   string    `json:"cancellation_reason,omitempty" db:"cancellation_reason"`
	SpecialInstructions  string    `json:"special_instructions,omitempty" db:"special_instructions"`
	Subtotal             float64   `json:"subtotal" db:"subtotal"`
	DeliveryFee          float64   `json:"delivery_fee" db:"delivery_fee"`
	TaxAmount            float64   `json:"tax_amount" db:"tax_amount"`
	DiscountAmount       float64   `json:"discount_amount" db:"discount_amount"`
	LoyaltyPointsRedeemed int      `json:"loyalty_points_redeemed" db:"loyalty_points_redeemed"`
	TipAmount            float64   `json:"tip_amount" db:"tip_amount"`
	DeliveryAddressID    *int64    `json:"delivery_address_id,omitempty" db:"delivery_address_id"`
	EstimatedDeliveryTime int       `json:"estimated_delivery_time" db:"estimated_delivery_time"`
	CreatedAt            time.Time `json:"created_at" db:"created_at"`
	UpdatedAt            time.Time `json:"updated_at" db:"updated_at"`
	Items                []*OrderItem `json:"items,omitempty" db:"-"`
}

// OrderItem represents an order item entity.
type OrderItem struct {
	ID           int64     `json:"id" db:"id"`
	OrderID      int64     `json:"order_id" db:"order_id"`
	MenuItemID   int64     `json:"menu_item_id" db:"menu_item_id"`
	ItemName     string    `json:"item_name" db:"item_name"`
	Quantity     int       `json:"quantity" db:"quantity"`
	UnitPrice    float64   `json:"unit_price" db:"unit_price"`
	TotalPrice   float64   `json:"total_price" db:"total_price"`
	CreatedAt    time.Time `json:"created_at" db:"created_at"`
}

// Payment represents a payment entity.
type Payment struct {
	ID             int64     `json:"id" db:"id"`
	OrderID        int64     `db:"order_id"`
	CustomerID     string    `db:"customer_id"`
	Amount         float64   `db:"amount"`
	Currency       string    `db:"currency"`
	Status         string    `db:"status"`
	Provider       string    `db:"provider"`
	GatewayRef     string    `db:"gateway_ref"`
	IdempotencyKey string    `db:"idempotency_key"`
	CreatedAt      time.Time `db:"created_at"`
	UpdatedAt      time.Time `db:"updated_at"`
}

// WalletBalance represents a wallet balance entity.
type WalletBalance struct {
	ID          int64     `json:"id" db:"id"`
	CustomerID  string    `json:"customer_id" db:"customer_id"`
	Balance     float64   `json:"balance" db:"balance"`
	Currency    string    `json:"currency" db:"currency"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`
}

// WalletTransaction represents a wallet transaction entity.
type WalletTransaction struct {
	ID          int64     `json:"id" db:"id"`
	WalletID    int64     `json:"wallet_id" db:"wallet_id"`
	CustomerID  string    `json:"customer_id" db:"customer_id"`
	Amount      float64   `json:"amount" db:"amount"`
	BalanceAfter float64  `json:"balance_after" db:"balance_after"`
	Type        string    `json:"type" db:"type"`
	Status      string    `json:"status" db:"status"`
	Reference   string    `json:"reference" db:"reference"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
}

// DeliveryAgent represents a delivery partner entity.
type DeliveryAgent struct {
	ID          int64     `json:"id" db:"id"`
	UserID      int64     `json:"user_id" db:"user_id"`
	PhoneNumber string    `json:"phone_number" db:"phone_number"`
	Phone       string    `json:"phone" db:"phone"`
	VehicleType string    `json:"vehicle_type" db:"vehicle_type"`
	IsActive    bool      `json:"is_active" db:"is_active"`
	IsOnline    bool      `json:"is_online" db:"is_online"`
	CurrentLat  float64   `json:"current_lat" db:"current_lat"`
	CurrentLng  float64   `json:"current_lng" db:"current_lng"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`
}

// DeliveryAssignment represents a delivery assignment entity.
type DeliveryAssignment struct {
	ID             int64     `json:"id" db:"id"`
	OrderID        int64     `json:"order_id" db:"order_id"`
	AgentID        string    `json:"agent_id" db:"agent_id"`
	Status         string    `json:"status" db:"status"`
	AssignedAt     time.Time `json:"assigned_at" db:"assigned_at"`
	PickedUpAt     *time.Time `json:"picked_up_at,omitempty" db:"picked_up_at"`
	DeliveredAt    *time.Time `json:"delivered_at,omitempty" db:"delivered_at"`
	CreatedAt      time.Time `json:"created_at" db:"created_at"`
}

// Cart represents a shopping cart entity.
type Cart struct {
	ID         int64     `json:"id" db:"id"`
	CustomerID string    `json:"customer_id" db:"customer_id"`
	CreatedAt  time.Time `json:"created_at" db:"created_at"`
	UpdatedAt  time.Time `json:"updated_at" db:"updated_at"`
}

// CartItem represents an item in a shopping cart entity.
type CartItem struct {
	ID         int64     `json:"id" db:"id"`
	CartID     int64     `json:"cart_id" db:"cart_id"`
	MenuItemID int64     `json:"menu_item_id" db:"menu_item_id"`
	ItemName   string    `json:"item_name" db:"item_name"`
	Quantity   int       `json:"quantity" db:"quantity"`
	UnitPrice  float64   `json:"unit_price" db:"unit_price"`
	TotalPrice float64   `json:"total_price" db:"total_price"`
	CreatedAt  time.Time `json:"created_at" db:"created_at"`
}

// GiftCard represents a purchasable/redeemable gift card entity.
type GiftCard struct {
	ID           int64     `json:"id" db:"id"`
	Code         string    `json:"code" db:"code"`
	Amount       float64   `json:"amount" db:"amount"`
	Balance      float64   `json:"balance" db:"balance"`
	Status       string    `json:"status" db:"status"`
	PurchasedBy  *int64    `json:"purchased_by,omitempty" db:"purchased_by"`
	RecipientEmail string   `json:"recipient_email,omitempty" db:"recipient_email"`
	RecipientName  string    `json:"recipient_name,omitempty" db:"recipient_name"`
	Message      string    `json:"message,omitempty" db:"message"`
	RedeemedBy   *int64    `json:"redeemed_by,omitempty" db:"redeemed_by"`
	RedeemedAt   *time.Time `json:"redeemed_at,omitempty" db:"redeemed_at"`
	CreatedAt    time.Time `json:"created_at" db:"created_at"`
	ExpiresAt    *time.Time `json:"expires_at,omitempty" db:"expires_at"`
}

// GiftCardStatus constants.
const (
	GiftCardStatusActive    string = "ACTIVE"
	GiftCardStatusRedeemed  string = "REDEEMED"
	GiftCardStatusExpired   string = "EXPIRED"
	GiftCardStatusCancelled string = "CANCELLED"
	GiftCardStatusExhausted string = "EXHAUSTED"
)

// GroupOrder represents a collaborative group order entity.
type GroupOrder struct {
	ID          int64     `json:"id" db:"id"`
	HostUserID  int64     `json:"host_user_id" db:"host_user_id"`
	Title       string    `json:"title,omitempty" db:"title"`
	Status      string    `json:"status" db:"status"`
	RestaurantID int64    `json:"restaurant_id" db:"restaurant_id"`
	PlacedAt    *time.Time `json:"placed_at,omitempty" db:"placed_at"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`
}

// GroupOrderStatus constants.
const (
	GroupOrderStatusOpen     string = "OPEN"
	GroupOrderStatusPlaced   string = "PLACED"
	GroupOrderStatusCancelled string = "CANCELLED"
)

// Subscription represents a customer's recurring order subscription entity.
type Subscription struct {
	ID           int64     `json:"id" db:"id"`
	CustomerID   int64     `json:"customer_id" db:"customer_id"`
	RestaurantID int64     `json:"restaurant_id" db:"restaurant_id"`
	Plan         string    `json:"plan" db:"plan"`
	Status       string    `json:"status" db:"status"`
	CreatedAt    time.Time `json:"created_at" db:"created_at"`
	UpdatedAt    time.Time `json:"updated_at" db:"updated_at"`
}

// SubscriptionStatus constants.
const (
	SubscriptionStatusActive  string = "ACTIVE"
	SubscriptionStatusCancelled string = "CANCELLED"
)

// SubscriptionPlan represents a weekly recurring meal plan entity.
type SubscriptionPlan struct {
	ID                int64     `json:"id" db:"id"`
	UserID            int64     `json:"user_id" db:"user_id"`
	RestaurantID      int64     `json:"restaurant_id" db:"restaurant_id"`
	Title             string    `json:"title" db:"title"`
	ItemsJSON         string    `json:"items_json" db:"items_json"`
	Weekday           string    `json:"weekday" db:"weekday"`
	DeliveryTime      string    `json:"delivery_time" db:"delivery_time"`
	DeliveryAddressID int64     `json:"delivery_address_id" db:"delivery_address_id"`
	PaymentMethod     string    `json:"payment_method" db:"payment_method"`
	Status            string    `json:"status" db:"status"`
	StartDate         string    `json:"start_date" db:"start_date"`
	NextDeliveryDate  *string   `json:"next_delivery_date,omitempty" db:"next_delivery_date"`
	CreatedAt         time.Time `json:"created_at" db:"created_at"`
}

// SubscriptionPlanStatus constants.
const (
	SubscriptionPlanStatusActive  string = "ACTIVE"
	SubscriptionPlanStatusCancelled string = "CANCELLED"
	SubscriptionPlanStatusPaused    string = "PAUSED"
)

// SubscriptionDelivery represents a scheduled delivery for a subscription plan entity.
type SubscriptionDelivery struct {
	ID            int64     `json:"id" db:"id"`
	PlanID        int64     `json:"plan_id" db:"plan_id"`
	ScheduledDate string    `json:"scheduled_date" db:"scheduled_date"`
	OrderID       *int64    `json:"order_id,omitempty" db:"order_id"`
	Status        string    `json:"status" db:"status"`
}

// SubscriptionDeliveryStatus constants.
const (
	SubscriptionDeliveryStatusPending string = "PENDING"
	SubscriptionDeliveryStatusPlaced   string = "PLACED"
	SubscriptionDeliveryStatusSkipped   string = "SKIPPED"
	SubscriptionDeliveryStatusFailed   string = "FAILED"
)

// DunningRun schedules retry attempts for failed payments entity.
type DunningRun struct {
	ID         int64     `json:"id" db:"id"`
	PaymentID  int64     `json:"payment_id" db:"payment_id"`
	Attempt    int       `json:"attempt" db:"attempt"`
	Status     string    `json:"status" db:"status"`
	ScheduledAt time.Time `json:"scheduled_at" db:"scheduled_at"`
	CreatedAt  time.Time `json:"created_at" db:"created_at"`
}

// DunningRunStatus constants.
const (
	DunningRunStatusScheduled string = "SCHEDULED"
)

// SettlementRun records a settlement batch run entity.
type SettlementRun struct {
	ID        int64     `json:"id" db:"id"`
	RunDate   string    `json:"run_date" db:"run_date"`
	Status    string    `json:"status" db:"status"`
	TotalAmount float64 `json:"total_amount" db:"total_amount"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
}

// RestaurantSettlement records per-restaurant settlement details entity.
type RestaurantSettlement struct {
	ID             int64     `json:"id" db:"id"`
	SettlementRunID int64    `json:"settlement_run_id" db:"settlement_run_id"`
	RestaurantID   int64     `json:"restaurant_id" db:"restaurant_id"`
	OrderCount     int       `json:"order_count" db:"order_count"`
	GrossAmount    float64   `json:"gross_amount" db:"gross_amount"`
	Commission     float64   `json:"commission" db:"commission"`
	NetAmount      float64   `json:"net_amount" db:"net_amount"`
	Status         string    `json:"status" db:"status"`
}

// OrderStatus constants.
const (
	StatusCreated         OrderStatus = "CREATED"
	StatusConfirmed       OrderStatus = "CONFIRMED"
	StatusPlaced          OrderStatus = "PLACED"
	StatusScheduled       OrderStatus = "SCHEDULED"
	StatusAwaitingPayment OrderStatus = "AWAITING_PAYMENT"
	StatusPaymentFailed   OrderStatus = "PAYMENT_FAILED"
	StatusPreparing       OrderStatus = "PREPARING"
	StatusReadyForPickup  OrderStatus = "READY_FOR_PICKUP"
	StatusOutForDelivery  OrderStatus = "OUT_FOR_DELIVERY"
	StatusDelivered       OrderStatus = "DELIVERED"
	StatusCancelled       OrderStatus = "CANCELLED"
	StatusRefunded        OrderStatus = "REFUNDED"
)

// OrderStatus is an order status type.
type OrderStatus string

// PaymentStatus constants.
const (
	PaymentStatusPending   string = "PENDING"
	PaymentStatusSuccess   string = "SUCCESS"
	PaymentStatusFailed    string = "FAILED"
	PaymentStatusRefunded  string = "REFUNDED"
	PaymentStatusProcessing string = "PROCESSING"
)

// PaymentStatus is a payment status type.
type PaymentStatus string

// WalletTransactionType constants.
const (
	WalletTransactionTypeTopUp   string = "topup"
	WalletTransactionTypePayment string = "payment"
)

// WalletTransactionType is a wallet transaction type.
type WalletTransactionType string

// DeliveryStatus constants.
const (
	DeliveryStatusAssigned   string = "ASSIGNED"
	DeliveryStatusPickedUp   string = "PICKED_UP"
	DeliveryStatusDelivered  string = "DELIVERED"
	DeliveryStatusFailed     string = "FAILED"
)

// DeliveryStatus is a delivery status type.
type DeliveryStatus string

// OrderTimelineEvent represents an order timeline event.
type OrderTimelineEvent struct {
	ID        int64     `json:"id" db:"id"`
	OrderID   int64     `json:"order_id" db:"order_id"`
	EventType string    `json:"event_type" db:"event_type"`
	Status    string    `json:"status,omitempty" db:"status"`
	Message   string    `json:"message,omitempty" db:"message"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

// DisputeStatus represents the status of a dispute.
type DisputeStatus string

const (
	DisputeStatusOpen     DisputeStatus = "OPEN"
	DisputeStatusResolved DisputeStatus = "RESOLVED"
	DisputeStatusRejected DisputeStatus = "REJECTED"
)

// Dispute represents a dispute entity.
type Dispute struct {
	ID          int64         `json:"id" db:"id"`
	OrderID     int64         `json:"order_id" db:"order_id"`
	CustomerID  int64         `json:"customer_id" db:"customer_id"`
	Reason      string        `json:"reason" db:"reason"`
	Status      DisputeStatus `json:"status" db:"status"`
	CreatedAt   time.Time     `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time     `json:"updated_at" db:"updated_at"`
	ResolvedAt  *time.Time    `json:"resolved_at,omitempty" db:"resolved_at"`
}

// CommissionTierService computes commission percentages based on order count.
type CommissionTierService struct{}

// NewCommissionTierService creates a new commission tier service.
func NewCommissionTierService() *CommissionTierService {
	return &CommissionTierService{}
}

// CommissionFor returns the commission percentage for a given order count.
func (s *CommissionTierService) CommissionFor(orderCount int) float64 {
	if orderCount >= 1000 {
		return 5.0
	}
	if orderCount >= 500 {
		return 7.5
	}
	if orderCount >= 100 {
		return 10.0
	}
	return 15.0
}