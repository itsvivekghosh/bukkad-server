package entity

import (
	"time"

	"github.com/shopspring/decimal"
)

// GiftCard represents a gift card entity.
type GiftCard struct {
	ID              int64           `gorm:"primaryKey" json:"id"`
	Code            string          `gorm:"uniqueIndex;size:50;not null" json:"code"`
	Balance         decimal.Decimal `gorm:"type:decimal(12,2);not null" json:"balance"`
	Status          string          `gorm:"size:20;not null;default:'ACTIVE'" json:"status"`
	Amount          decimal.Decimal `gorm:"type:decimal(12,2);not null" json:"amount"`
	PurchasedBy     *int64          `json:"purchased_by,omitempty"`
	RecipientEmail  string          `gorm:"size:100" json:"recipient_email"`
	RecipientName   string          `gorm:"size:100" json:"recipient_name"`
	Message         string          `gorm:"type:text" json:"message"`
	RedeemedBy      *int64          `json:"redeemed_by,omitempty"`
	RedeemedAt      *time.Time      `json:"redeemed_at,omitempty"`
	ExpiresAt       *time.Time      `json:"expires_at,omitempty"`
	CreatedAt       time.Time       `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt       time.Time       `gorm:"autoUpdateTime" json:"updated_at"`
	DeletedAt       *time.Time      `gorm:"index" json:"-"`
}

// TableName returns the table name for GiftCard.
func (GiftCard) TableName() string {
	return "gift_cards"
}

// GiftOrder represents a gift order entity.
type GiftOrder struct {
	ID                 int64     `gorm:"primaryKey" json:"id"`
	OrderID            int64     `gorm:"index;not null" json:"order_id"`
	SenderUserID       *int64    `json:"sender_user_id,omitempty"`
	RecipientName      string    `gorm:"size:100;not null" json:"recipient_name"`
	RecipientPhone     string    `gorm:"size:20;not null" json:"recipient_phone"`
	RecipientAddressID *int64    `json:"recipient_address_id,omitempty"`
	Message            string    `gorm:"type:text" json:"message"`
	CreatedAt          time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt          time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

// TableName returns the table name for GiftOrder.
func (GiftOrder) TableName() string {
	return "gift_orders"
}