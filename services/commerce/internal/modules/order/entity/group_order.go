package entity

import (
	"time"

	"github.com/shopspring/decimal"
)

// GroupOrder represents a group order entity.
type GroupOrder struct {
	ID          int64     `gorm:"primaryKey" json:"id"`
	HostUserID  int64     `gorm:"index;not null" json:"host_user_id"`
	RestaurantID int64    `gorm:"index;not null" json:"restaurant_id"`
	Status      string    `gorm:"size:20;not null;default:'OPEN'" json:"status"`
	Title       string    `gorm:"size:200;not null" json:"title"`
	PlacedAt    *time.Time `json:"placed_at,omitempty"`
	CreatedAt   time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt   time.Time `gorm:"autoUpdateTime" json:"updated_at"`
	DeletedAt   *time.Time `gorm:"index" json:"-"`
}

// TableName returns the table name for GroupOrder.
func (GroupOrder) TableName() string {
	return "group_orders"
}

// GroupOrderMember represents a group order member entity.
type GroupOrderMember struct {
	ID                  int64            `gorm:"primaryKey" json:"id"`
	GroupOrderID        int64            `gorm:"index;not null" json:"group_order_id"`
	CustomerID          int64            `gorm:"index;not null" json:"customer_id"`
	Status              string           `gorm:"size:20;not null;default:'INVITED'" json:"status"`
	InvitePhone         string           `gorm:"size:20" json:"invite_phone"`
	AmountContribution  *decimal.Decimal `gorm:"type:decimal(12,2)" json:"amount_contribution,omitempty"`
	Paid                bool             `gorm:"default:false" json:"paid"`
	JoinedAt            *time.Time       `json:"joined_at,omitempty"`
	CreatedAt           time.Time        `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt           time.Time        `gorm:"autoUpdateTime" json:"updated_at"`
}

// TableName returns the table name for GroupOrderMember.
func (GroupOrderMember) TableName() string {
	return "group_order_members"
}