package dto

import (
	"time"

	"github.com/shopspring/decimal"
)

// GiftCardCreateRequest represents the request to create a gift card.
type GiftCardCreateRequest struct {
	Amount         decimal.Decimal `json:"amount" validate:"required"`
	RecipientEmail string          `json:"recipient_email" validate:"required,email"`
	RecipientName  string          `json:"recipient_name" validate:"required,max=100"`
	Message        string          `json:"message" validate:"max=500"`
	ExpiresAt      *time.Time      `json:"expires_at,omitempty"`
}

// GiftCardUpdateRequest represents the request to update a gift card.
type GiftCardUpdateRequest struct {
	Balance    *decimal.Decimal `json:"balance,omitempty"`
	Status     *string          `json:"status,omitempty" validate:"omitempty,oneof=ACTIVE REDEEMED EXPIRED"`
	ExpiresAt  *time.Time       `json:"expires_at,omitempty"`
}

// GiftCardResponse represents a gift card response.
type GiftCardResponse struct {
	ID              int64           `json:"id"`
	Code            string          `json:"code"`
	Balance         decimal.Decimal `json:"balance"`
	Status          string          `json:"status"`
	Amount          decimal.Decimal `json:"amount"`
	PurchasedBy     *int64          `json:"purchased_by,omitempty"`
	RecipientEmail  string          `json:"recipient_email"`
	RecipientName   string          `json:"recipient_name"`
	Message         string          `json:"message"`
	RedeemedBy      *int64          `json:"redeemed_by,omitempty"`
	RedeemedAt      *time.Time      `json:"redeemed_at,omitempty"`
	ExpiresAt       *time.Time      `json:"expires_at,omitempty"`
	CreatedAt       time.Time       `json:"created_at"`
	UpdatedAt       time.Time       `json:"updated_at"`
}

// GiftCardFilter represents filter parameters for gift card queries.
type GiftCardFilter struct {
	Status       *string
	PurchasedBy  *int64
	RecipientEmail *string
	Page         int `query:"page" validate:"omitempty,min=1"`
	Size         int `query:"size" validate:"omitempty,min=1,max=100"`
}

// GiftOrderCreateRequest represents the request to create a gift order.
type GiftOrderCreateRequest struct {
	OrderID              int64   `json:"order_id" validate:"required"`
	SenderUserID         *int64  `json:"sender_user_id,omitempty"`
	RecipientName        string  `json:"recipient_name" validate:"required,max=100"`
	RecipientPhone       string  `json:"recipient_phone" validate:"required,max=20"`
	RecipientAddressID   *int64  `json:"recipient_address_id,omitempty"`
	Message              string  `json:"message" validate:"max=500"`
}

// GiftOrderResponse represents a gift order response.
type GiftOrderResponse struct {
	ID                   int64     `json:"id"`
	OrderID              int64     `json:"order_id"`
	SenderUserID         *int64    `json:"sender_user_id,omitempty"`
	RecipientName        string    `json:"recipient_name"`
	RecipientPhone       string    `json:"recipient_phone"`
	RecipientAddressID   *int64    `json:"recipient_address_id,omitempty"`
	Message              string    `json:"message"`
	CreatedAt            time.Time `json:"created_at"`
	UpdatedAt            time.Time `json:"updated_at"`
}