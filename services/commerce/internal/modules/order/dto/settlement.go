package dto

import (
	"time"
)

// SettlementCreateRequest represents the request to create a settlement.
type SettlementCreateRequest struct {
	RestaurantID   int64   `json:"restaurant_id" validate:"required"`
	PeriodStart    time.Time `json:"period_start" validate:"required"`
	PeriodEnd      time.Time `json:"period_end" validate:"required"`
	TotalOrders    int       `json:"total_orders" validate:"required,min=0"`
	TotalRevenue   float64   `json:"total_revenue" validate:"required,min=0"`
	CommissionRate float64   `json:"commission_rate" validate:"required,min=0,max=1"`
	CommissionAmt  float64   `json:"commission_amount" validate:"required,min=0"`
	NetAmount      float64   `json:"net_amount" validate:"required,min=0"`
}

// SettlementUpdateRequest represents the request to update a settlement.
type SettlementUpdateRequest struct {
	TotalOrders    *int     `json:"total_orders,omitempty"`
	TotalRevenue   *float64 `json:"total_revenue,omitempty"`
	CommissionRate *float64 `json:"commission_rate,omitempty"`
	CommissionAmt  *float64 `json:"commission_amount,omitempty"`
	NetAmount      *float64 `json:"net_amount,omitempty"`
	Status         *string  `json:"status,omitempty" validate:"omitempty,oneof=PENDING PROCESSING COMPLETED PAID FAILED"`
	PaidAt         *time.Time `json:"paid_at,omitempty"`
}

// SettlementResponse represents a settlement response.
type SettlementResponse struct {
	ID             int64     `json:"id"`
	RestaurantID   int64     `json:"restaurant_id"`
	PeriodStart    time.Time `json:"period_start"`
	PeriodEnd      time.Time `json:"period_end"`
	TotalOrders    int       `json:"total_orders"`
	TotalRevenue   float64   `json:"total_revenue"`
	CommissionRate float64   `json:"commission_rate"`
	CommissionAmt  float64   `json:"commission_amount"`
	NetAmount      float64   `json:"net_amount"`
	Status         string    `json:"status"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
	PaidAt         *time.Time `json:"paid_at,omitempty"`
}

// SettlementFilter represents filter parameters for settlement queries.
type SettlementFilter struct {
	RestaurantID *int64
	Status       *string
	PeriodStart  *time.Time
	PeriodEnd    *time.Time
	Page         int `query:"page" validate:"omitempty,min=1"`
	Size         int `query:"size" validate:"omitempty,min=1,max=100"`
}

// CommissionCreateRequest represents the request to create a commission.
type CommissionCreateRequest struct {
	RestaurantID   int64   `json:"restaurant_id" validate:"required"`
	OrderID        int64   `json:"order_id" validate:"required"`
	CommissionRate float64 `json:"commission_rate" validate:"required,min=0,max=1"`
	CommissionAmt  float64 `json:"commission_amount" validate:"required,min=0"`
}

// CommissionUpdateRequest represents the request to update a commission.
type CommissionUpdateRequest struct {
	CommissionRate *float64 `json:"commission_rate,omitempty"`
	CommissionAmt  *float64 `json:"commission_amount,omitempty"`
	Status         *string  `json:"status,omitempty" validate:"omitempty,oneof=PENDING PAID FAILED"`
}

// CommissionResponse represents a commission response.
type CommissionResponse struct {
	ID             int64     `json:"id"`
	RestaurantID   int64     `json:"restaurant_id"`
	OrderID        int64     `json:"order_id"`
	CommissionRate float64   `json:"commission_rate"`
	CommissionAmt  float64   `json:"commission_amount"`
	Status         string    `json:"status"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

// CommissionFilter represents filter parameters for commission queries.
type CommissionFilter struct {
	RestaurantID *int64
	OrderID      *int64
	Status       *string
	DateFrom     *time.Time
	DateTo       *time.Time
	Page         int `query:"page" validate:"omitempty,min=1"`
	Size         int `query:"size" validate:"omitempty,min=1,max=100"`
}