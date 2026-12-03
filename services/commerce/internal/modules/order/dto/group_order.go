package dto

import (
	"time"

	"github.com/shopspring/decimal"
)

// GroupOrderCreateRequest represents the request to create a group order.
type GroupOrderCreateRequest struct {
	HostUserID  int64   `json:"host_user_id" validate:"required"`
	RestaurantID int64  `json:"restaurant_id" validate:"required"`
	Title       string  `json:"title" validate:"required,max=200"`
}

// GroupOrderUpdateRequest represents the request to update a group order.
type GroupOrderUpdateRequest struct {
	Status   *string `json:"status,omitempty" validate:"omitempty,oneof=OPEN CLOSED PLACED EXPIRED"`
	Title    *string `json:"title,omitempty" validate:"omitempty,max=200"`
	PlacedAt *time.Time `json:"placed_at,omitempty"`
}

// GroupOrderResponse represents a group order response.
type GroupOrderResponse struct {
	ID          int64     `json:"id"`
	HostUserID  int64     `json:"host_user_id"`
	RestaurantID int64    `json:"restaurant_id"`
	Status      string    `json:"status"`
	Title       string    `json:"title"`
	PlacedAt    *time.Time `json:"placed_at,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	Members     []*GroupOrderMemberResponse `json:"members,omitempty"`
}

// GroupOrderMemberResponse represents a group order member response.
type GroupOrderMemberResponse struct {
	ID                  int64            `json:"id"`
	GroupOrderID        int64            `json:"group_order_id"`
	CustomerID          int64            `json:"customer_id"`
	Status              string           `json:"status"`
	InvitePhone         string           `json:"invite_phone,omitempty"`
	AmountContribution  *decimal.Decimal `json:"amount_contribution,omitempty"`
	Paid                bool             `json:"paid"`
	JoinedAt            *time.Time       `json:"joined_at,omitempty"`
	CreatedAt           time.Time        `json:"created_at"`
	UpdatedAt           time.Time        `json:"updated_at"`
}

// GroupOrderMemberCreateRequest represents the request to add a member to a group order.
type GroupOrderMemberCreateRequest struct {
	GroupOrderID       int64            `json:"group_order_id" validate:"required"`
	CustomerID         int64            `json:"customer_id" validate:"required"`
	InvitePhone        string           `json:"invite_phone" validate:"max=20"`
	AmountContribution *decimal.Decimal `json:"amount_contribution,omitempty"`
}

// GroupOrderMemberUpdateRequest represents the request to update a group order member.
type GroupOrderMemberUpdateRequest struct {
	Status             *string            `json:"status,omitempty" validate:"omitempty,oneof=INVITED JOINED LEFT REMOVED"`
	AmountContribution *decimal.Decimal   `json:"amount_contribution,omitempty"`
	Paid               *bool              `json:"paid,omitempty"`
}

// GroupOrderFilter represents filter parameters for group order queries.
type GroupOrderFilter struct {
	HostUserID   *int64
	RestaurantID *int64
	Status       *string
	Page         int `query:"page" validate:"omitempty,min=1"`
	Size         int `query:"size" validate:"omitempty,min=1,max=100"`
}