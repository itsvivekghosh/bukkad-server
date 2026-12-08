package entity

import (
	"time"

	"github.com/shopspring/decimal"
)

// Cart represents a shopping cart entity.
type Cart struct {
	ID           int64           `gorm:"primaryKey" json:"id"`
	CustomerID   int64           `gorm:"index;not null" json:"customer_id"`
	RestaurantID *int64          `json:"restaurant_id,omitempty"`
	Status       string          `gorm:"size:50;not null;default:'ACTIVE'" json:"status"`
	CouponCode   string          `gorm:"size:50" json:"coupon_code"`
	CreatedAt    time.Time       `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt    time.Time       `gorm:"autoUpdateTime" json:"updated_at"`
}

// TableName returns the table name for Cart.
func (Cart) TableName() string {
	return "carts"
}

// CartItem represents a cart item entity.
type CartItem struct {
	ID                   int64                      `gorm:"primaryKey" json:"id"`
	CartID               int64                      `gorm:"index;not null" json:"cart_id"`
	MenuItemID           int64                      `gorm:"not null" json:"menu_item_id"`
	ItemName             string                     `gorm:"size:200;not null" json:"item_name"`
	UnitPrice            decimal.Decimal            `gorm:"type:decimal(12,2);not null" json:"unit_price"`
	Quantity             int                        `gorm:"not null" json:"quantity"`
	SpecialInstructions  string                     `gorm:"type:text" json:"special_instructions"`
	CreatedAt            time.Time                  `gorm:"autoCreateTime" json:"created_at"`
}

// TableName returns the table name for CartItem.
func (CartItem) TableName() string {
	return "cart_items"
}

// CartItemCustomization represents a cart item customization entity.
type CartItemCustomization struct {
	ID                    int64           `gorm:"primaryKey" json:"id"`
	CartItemID            int64           `gorm:"index;not null" json:"cart_item_id"`
	CustomizationChoiceID int64           `gorm:"not null" json:"customization_choice_id"`
	AdditionalPrice       decimal.Decimal `gorm:"type:decimal(12,2);not null" json:"additional_price"`
}

// TableName returns the table name for CartItemCustomization.
func (CartItemCustomization) TableName() string {
	return "cart_item_customizations"
}