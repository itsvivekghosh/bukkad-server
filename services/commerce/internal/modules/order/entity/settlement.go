package entity

import (
	"time"
)

// RestaurantSettlement represents a restaurant settlement entity.
type RestaurantSettlement struct {
	ID             int64     `gorm:"primaryKey" json:"id"`
	RestaurantID   int64     `gorm:"index;not null" json:"restaurant_id"`
	PeriodStart    time.Time `gorm:"not null" json:"period_start"`
	PeriodEnd      time.Time `gorm:"not null" json:"period_end"`
	TotalOrders    int       `gorm:"not null" json:"total_orders"`
	TotalRevenue   float64   `gorm:"type:decimal(12,2);not null" json:"total_revenue"`
	CommissionRate float64   `gorm:"type:decimal(5,4);not null" json:"commission_rate"`
	CommissionAmt  float64   `gorm:"type:decimal(12,2);not null" json:"commission_amount"`
	NetAmount      float64   `gorm:"type:decimal(12,2);not null" json:"net_amount"`
	Status         string    `gorm:"size:20;not null;default:'PENDING'" json:"status"`
	CreatedAt      time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt      time.Time `gorm:"autoUpdateTime" json:"updated_at"`
	PaidAt         *time.Time `json:"paid_at,omitempty"`
}

// TableName returns the table name for RestaurantSettlement.
func (RestaurantSettlement) TableName() string {
	return "restaurant_settlements"
}

// RestaurantCommission represents a restaurant commission entity.
type RestaurantCommission struct {
	ID             int64     `gorm:"primaryKey" json:"id"`
	RestaurantID   int64     `gorm:"index;not null" json:"restaurant_id"`
	OrderID        int64     `gorm:"index;not null" json:"order_id"`
	CommissionRate float64   `gorm:"type:decimal(5,4);not null" json:"commission_rate"`
	CommissionAmt  float64   `gorm:"type:decimal(12,2);not null" json:"commission_amount"`
	Status         string    `gorm:"size:20;not null;default:'PENDING'" json:"status"`
	CreatedAt      time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt      time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

// TableName returns the table name for RestaurantCommission.
func (RestaurantCommission) TableName() string {
	return "restaurant_commissions"
}