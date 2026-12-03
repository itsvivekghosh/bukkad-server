package entity

import (
	"time"

	"github.com/google/uuid"
)

// SubscriptionPlan represents a subscription plan entity.
type SubscriptionPlan struct {
	ID                  int64     `gorm:"primaryKey" json:"id"`
	UserID              int64     `gorm:"index;not null" json:"user_id"`
	RestaurantID        int64     `gorm:"index;not null" json:"restaurant_id"`
	Title               string    `gorm:"size:200;not null" json:"title"`
	ItemsJSON           string    `gorm:"type:text;not null" json:"items_json"`
	Weekday             string    `gorm:"size:20;not null" json:"weekday"`
	DeliveryTime        string    `gorm:"size:20;not null" json:"delivery_time"`
	DeliveryAddressID   int64     `gorm:"not null" json:"delivery_address_id"`
	PaymentMethod       string    `gorm:"size:50;not null" json:"payment_method"`
	Status              string    `gorm:"size:20;not null;default:'ACTIVE'" json:"status"`
	StartDate           time.Time `gorm:"not null" json:"start_date"`
	NextDeliveryDate    *time.Time `json:"next_delivery_date,omitempty"`
	CreatedAt           time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt           time.Time `gorm:"autoUpdateTime" json:"updated_at"`
	DeletedAt           *time.Time `gorm:"index" json:"-"`
}

// TableName returns the table name for SubscriptionPlan.
func (SubscriptionPlan) TableName() string {
	return "subscription_plans"
}

// SubscriptionDelivery represents a subscription delivery entity.
type SubscriptionDelivery struct {
	ID                 int64     `gorm:"primaryKey" json:"id"`
	SubscriptionPlanID int64     `gorm:"index;not null" json:"subscription_plan_id"`
	OrderID            *int64    `json:"order_id,omitempty"`
	ScheduledDate      time.Time `gorm:"not null" json:"scheduled_date"`
	Status             string    `gorm:"size:20;not null;default:'PENDING'" json:"status"`
	CreatedAt          time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt          time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

// TableName returns the table name for SubscriptionDelivery.
func (SubscriptionDelivery) TableName() string {
	return "subscription_deliveries"
}

// Subscription represents a subscription entity (simplified version).
type Subscription struct {
	ID                uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	CustomerID        int64     `gorm:"index;not null" json:"customer_id"`
	RestaurantID      int64     `gorm:"index;not null" json:"restaurant_id"`
	Status            string    `gorm:"size:20;not null" json:"status"`
	ItemsJSON         string    `gorm:"type:text;not null" json:"items_json"`
	FulfillmentType   string    `gorm:"size:20;not null" json:"fulfillment_type"`
	ScheduledAt       *time.Time `json:"scheduled_at,omitempty"`
	DeliveryAddressID *int64    `json:"delivery_address_id,omitempty"`
	SpecialInstructions string   `gorm:"type:text" json:"special_instructions,omitempty"`
	CreatedAt         time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt         time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

// TableName returns the table name for Subscription.
func (Subscription) TableName() string {
	return "subscriptions"
}