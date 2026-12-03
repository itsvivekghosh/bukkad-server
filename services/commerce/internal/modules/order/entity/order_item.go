package entity

import (
	"time"

	"github.com/shopspring/decimal"
)

// OrderItem represents an order item entity.
type OrderItem struct {
	ID                   int64           `gorm:"primaryKey" json:"id"`
	OrderID              int64           `gorm:"index;not null" json:"order_id"`
	MenuItemID           int64           `gorm:"not null" json:"menu_item_id"`
	ItemName             string          `gorm:"size:200;not null" json:"item_name"`
	UnitPrice            decimal.Decimal `gorm:"type:decimal(12,2);not null" json:"unit_price"`
	Quantity             int             `gorm:"not null" json:"quantity"`
	SpecialInstructions  string          `gorm:"type:text" json:"special_instructions"`
	CreatedAt            time.Time       `gorm:"autoCreateTime" json:"created_at"`
}

// TableName returns the table name for OrderItem.
func (OrderItem) TableName() string {
	return "order_items"
}

// OrderItemCustomization represents an order item customization entity.
type OrderItemCustomization struct {
	ID                   int64           `gorm:"primaryKey" json:"id"`
	OrderItemID          int64           `gorm:"index;not null" json:"order_item_id"`
	CustomizationChoiceID int64          `gorm:"not null" json:"customization_choice_id"`
	AdditionalPrice      decimal.Decimal `gorm:"type:decimal(12,2);not null" json:"additional_price"`
}

// TableName returns the table name for OrderItemCustomization.
func (OrderItemCustomization) TableName() string {
	return "order_item_customizations"
}