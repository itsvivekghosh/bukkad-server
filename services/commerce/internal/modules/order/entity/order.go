package entity

import (
	"time"

	"github.com/shopspring/decimal"
)

// OrderStatus represents the status of an order.
type OrderStatus string

const (
	OrderStatusCreated     OrderStatus = "CREATED"
	OrderStatusConfirmed   OrderStatus = "CONFIRMED"
	OrderStatusPreparing   OrderStatus = "PREPARING"
	OrderStatusReady       OrderStatus = "READY"
	OrderStatusPickedUp    OrderStatus = "PICKED_UP"
	OrderStatusDelivered   OrderStatus = "DELIVERED"
	OrderStatusCancelled   OrderStatus = "CANCELLED"
	OrderStatusRefunded    OrderStatus = "REFUNDED"
)

// FulfillmentType represents the type of order fulfillment.
type FulfillmentType string

const (
	FulfillmentDelivery FulfillmentType = "DELIVERY"
	FulfillmentPickup   FulfillmentType = "PICKUP"
)

// Order represents an order entity.
type Order struct {
	ID                    int64           `gorm:"primaryKey" json:"id"`
	CustomerID            int64           `gorm:"index;not null" json:"customer_id"`
	RestaurantID          int64           `gorm:"index;not null" json:"restaurant_id"`
	Status                OrderStatus     `gorm:"not null;default:'CREATED'" json:"status"`
	TotalAmount           decimal.Decimal `gorm:"type:decimal(12,2);not null" json:"total_amount"`
	Currency              string          `gorm:"size:3;not null;default:'INR'" json:"currency"`
	OrderNumber           string          `gorm:"uniqueIndex;not null" json:"order_number"`
	Subtotal              decimal.Decimal `gorm:"type:decimal(12,2);not null" json:"subtotal"`
	DeliveryFee           decimal.Decimal `gorm:"type:decimal(12,2);not null" json:"delivery_fee"`
	TaxAmount             decimal.Decimal `gorm:"type:decimal(12,2);not null" json:"tax_amount"`
	DiscountAmount        decimal.Decimal `gorm:"type:decimal(12,2);not null;default:0" json:"discount_amount"`
	LoyaltyPointsRedeemed int             `json:"loyalty_points_redeemed"`
	TipAmount             decimal.Decimal `gorm:"type:decimal(12,2);default:0" json:"tip_amount"`
	DeliveryAddressID     *int64          `json:"delivery_address_id,omitempty"`
	SpecialInstructions   string          `gorm:"type:text" json:"special_instructions"`
	EstimatedDeliveryTime *int            `json:"estimated_delivery_time,omitempty"`
	ScheduledAt           *time.Time      `json:"scheduled_at,omitempty"`
	LiveETAMinutes        *int            `json:"live_eta_minutes,omitempty"`
	LiveETAAt             *time.Time      `json:"live_eta_at,omitempty"`
	WalletAmountUsed      decimal.Decimal `gorm:"type:decimal(12,2);default:0" json:"wallet_amount_used"`
	FulfillmentType       FulfillmentType `gorm:"size:20;not null" json:"fulfillment_type"`
	DeviceID              string          `gorm:"size:100" json:"device_id"`
	GuestPhone            string          `gorm:"size:20" json:"guest_phone"`
	GiftMessage           string          `gorm:"type:text" json:"gift_message"`
	RecipientName         string          `gorm:"size:100" json:"recipient_name"`
	RecipientPhone        string          `gorm:"size:20" json:"recipient_phone"`
	CancellationReason    string          `gorm:"type:text" json:"cancellation_reason"`
	CancelledBy           string          `gorm:"size:50" json:"cancelled_by"`
	CouponID              *int64          `json:"coupon_id,omitempty"`
	Version               int64           `gorm:"default:1" json:"version"`
	CreatedAt             time.Time       `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt             time.Time       `gorm:"autoUpdateTime" json:"updated_at"`
	DeliveredAt           *time.Time      `json:"delivered_at,omitempty"`
	EstimatedDeliveryAt   *time.Time      `json:"estimated_delivery_at,omitempty"`
	DeletedAt             *time.Time      `gorm:"index" json:"-"`
}

// TableName returns the table name for Order.
func (Order) TableName() string {
	return "orders"
}