package dto

import (
	"time"

	"github.com/shopspring/decimal"
)

// OrderItemRequest represents an order item request.
type OrderItemRequest struct {
	MenuItemID           int64                   `json:"menu_item_id" validate:"required"`
	ItemName             string                  `json:"item_name" validate:"required"`
	UnitPrice            decimal.Decimal         `json:"unit_price" validate:"required"`
	Quantity             int                     `json:"quantity" validate:"required,min=1"`
	SpecialInstructions  string                  `json:"special_instructions"`
	Customizations       []CustomizationRequest  `json:"customizations"`
}

// CustomizationRequest represents a customization request.
type CustomizationRequest struct {
	CustomizationChoiceID int64           `json:"customization_choice_id" validate:"required"`
	AdditionalPrice       decimal.Decimal `json:"additional_price"`
}

// OrderCreateRequest represents the request to create an order.
type OrderCreateRequest struct {
	CustomerID           int64                   `json:"customer_id" validate:"required"`
	RestaurantID         int64                   `json:"restaurant_id" validate:"required"`
	Items                []OrderItemRequest      `json:"items" validate:"required,min=1"`
	DeliveryAddressID    *int64                  `json:"delivery_address_id"`
	SpecialInstructions  string                  `json:"special_instructions"`
	ScheduledAt          *time.Time              `json:"scheduled_at"`
	FulfillmentType      string                  `json:"fulfillment_type" validate:"required,oneof=DELIVERY PICKUP"`
	CouponCode           string                  `json:"coupon_code"`
	WalletAmountUsed     decimal.Decimal         `json:"wallet_amount_used"`
	TipAmount            decimal.Decimal         `json:"tip_amount"`
	DeviceID             string                  `json:"device_id"`
	GuestPhone           string                  `json:"guest_phone"`
	GiftMessage          string                  `json:"gift_message"`
	RecipientName        string                  `json:"recipient_name"`
	RecipientPhone       string                  `json:"recipient_phone"`
	IdempotencyKey       string                  `json:"idempotency_key" validate:"required"`
}

// OrderUpdateRequest represents the request to update an order.
type OrderUpdateRequest struct {
	Status               *string    `json:"status,omitempty" validate:"omitempty,oneof=CREATED CONFIRMED PREPARING READY PICKED_UP DELIVERED CANCELLED REFUNDED"`
	SpecialInstructions  *string    `json:"special_instructions,omitempty"`
	EstimatedDeliveryTime *int      `json:"estimated_delivery_time,omitempty"`
	ScheduledAt          *time.Time `json:"scheduled_at,omitempty"`
	CancellationReason   *string    `json:"cancellation_reason,omitempty"`
	CancelledBy          *string    `json:"cancelled_by,omitempty"`
	LiveETAMinutes       *int       `json:"live_eta_minutes,omitempty"`
	LiveETAAt            *time.Time `json:"live_eta_at,omitempty"`
	EstimatedDeliveryAt  *time.Time `json:"estimated_delivery_at,omitempty"`
	TipAmount            *decimal.Decimal `json:"tip_amount,omitempty"`
}

// OrderFilter represents filter parameters for order queries.
type OrderFilter struct {
	CustomerID   *int64
	RestaurantID *int64
	Status       *string
	From         *time.Time
	To           *time.Time
	Page         int    `query:"page" validate:"omitempty,min=1"`
	Size         int    `query:"size" validate:"omitempty,min=1,max=100"`
	Sort         string `query:"sort"`
}

// CartCreateRequest represents the request to create a cart.
type CartCreateRequest struct {
	CustomerID   int64   `json:"customer_id" validate:"required"`
	RestaurantID *int64  `json:"restaurant_id,omitempty"`
	CouponCode   string  `json:"coupon_code"`
}

// CartUpdateRequest represents the request to update a cart.
type CartUpdateRequest struct {
	Status     *string `json:"status,omitempty"`
	CouponCode *string `json:"coupon_code,omitempty"`
}

// CartItemRequest represents a cart item request.
type CartItemRequest struct {
	MenuItemID           int64                   `json:"menu_item_id" validate:"required"`
	ItemName             string                  `json:"item_name" validate:"required"`
	UnitPrice            decimal.Decimal         `json:"unit_price" validate:"required"`
	Quantity             int                     `json:"quantity" validate:"required,min=1"`
	SpecialInstructions  string                  `json:"special_instructions"`
	Customizations       []CustomizationRequest  `json:"customizations"`
}

// CartItemCustomizationRequest represents a cart item customization request.
type CartItemCustomizationRequest struct {
	CustomizationChoiceID int64           `json:"customization_choice_id" validate:"required"`
	AdditionalPrice       decimal.Decimal `json:"additional_price"`
}

// CouponCreateRequest represents the request to create a coupon.
type CouponCreateRequest struct {
	Code                  string          `json:"code" validate:"required,max=50"`
	Description           string          `json:"description"`
	DiscountType          string          `json:"discount_type" validate:"required,oneof=PERCENTAGE FIXED"`
	DiscountValue         decimal.Decimal `json:"discount_value" validate:"required"`
	MinimumOrderAmount    *decimal.Decimal `json:"minimum_order_amount,omitempty"`
	MaximumDiscountAmount *decimal.Decimal `json:"maximum_discount_amount,omitempty"`
	ValidFrom             time.Time       `json:"valid_from" validate:"required"`
	ValidUntil            time.Time       `json:"valid_until" validate:"required"`
	UsageLimit            *int            `json:"usage_limit,omitempty"`
	PerUserLimit          *int            `json:"per_user_limit,omitempty"`
	Active                bool            `json:"active"`
	RestaurantID          *int64          `json:"restaurant_id,omitempty"`
}

// CouponUpdateRequest represents the request to update a coupon.
type CouponUpdateRequest struct {
	Description           *string          `json:"description,omitempty"`
	DiscountType          *string          `json:"discount_type,omitempty" validate:"omitempty,oneof=PERCENTAGE FIXED"`
	DiscountValue         *decimal.Decimal `json:"discount_value,omitempty"`
	MinimumOrderAmount    *decimal.Decimal `json:"minimum_order_amount,omitempty"`
	MaximumDiscountAmount *decimal.Decimal `json:"maximum_discount_amount,omitempty"`
	ValidFrom             *time.Time       `json:"valid_from,omitempty"`
	ValidUntil            *time.Time       `json:"valid_until,omitempty"`
	UsageLimit            *int             `json:"usage_limit,omitempty"`
	PerUserLimit          *int             `json:"per_user_limit,omitempty"`
	Active                *bool            `json:"active,omitempty"`
	RestaurantID          *int64           `json:"restaurant_id,omitempty"`
}

// CouponFilter represents filter parameters for coupon queries.
type CouponFilter struct {
	RestaurantID *int64
	Active       *bool
	Code         *string
	Page         int `query:"page" validate:"omitempty,min=1"`
	Size         int `query:"size" validate:"omitempty,min=1,max=100"`
}