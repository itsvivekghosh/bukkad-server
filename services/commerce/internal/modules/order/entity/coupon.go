package entity

import (
	"time"

	"github.com/shopspring/decimal"
)

// Coupon represents a coupon entity.
type Coupon struct {
	ID                    int64            `gorm:"primaryKey" json:"id"`
	Code                  string           `gorm:"uniqueIndex;size:50;not null" json:"code"`
	Description           string           `gorm:"type:text" json:"description"`
	DiscountType          string           `gorm:"size:20;not null" json:"discount_type"` // PERCENTAGE, FIXED
	DiscountValue         decimal.Decimal  `gorm:"type:decimal(12,2);not null" json:"discount_value"`
	MinimumOrderAmount    *decimal.Decimal `gorm:"type:decimal(12,2)" json:"minimum_order_amount,omitempty"`
	MaximumDiscountAmount *decimal.Decimal `gorm:"type:decimal(12,2)" json:"maximum_discount_amount,omitempty"`
	ValidFrom             time.Time        `gorm:"not null" json:"valid_from"`
	ValidUntil            time.Time        `gorm:"not null" json:"valid_until"`
	UsageLimit            *int             `json:"usage_limit,omitempty"`
	UsedCount             int              `gorm:"default:0" json:"used_count"`
	PerUserLimit          *int             `json:"per_user_limit,omitempty"`
	Active                bool             `gorm:"default:true" json:"active"`
	RestaurantID          *int64           `json:"restaurant_id,omitempty"`
	CreatedAt             time.Time        `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt             time.Time        `gorm:"autoUpdateTime" json:"updated_at"`
	DeletedAt             *time.Time       `gorm:"index" json:"-"`
}

// TableName returns the table name for Coupon.
func (Coupon) TableName() string {
	return "coupons"
}

// CouponUsage represents a coupon usage entity.
type CouponUsage struct {
	ID        int64     `gorm:"primaryKey" json:"id"`
	CouponID  int64     `gorm:"index;not null" json:"coupon_id"`
	CustomerID int64    `gorm:"index;not null" json:"customer_id"`
	OrderID   *int64    `json:"order_id,omitempty"`
	UsedAt    time.Time `gorm:"autoCreateTime" json:"used_at"`
}

// TableName returns the table name for CouponUsage.
func (CouponUsage) TableName() string {
	return "coupon_usages"
}