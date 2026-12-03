package dto

import (
	"time"

	"github.com/google/uuid"
)

// SubscriptionPlanRequest represents the request to create a subscription plan.
type SubscriptionPlanRequest struct {
	UserID              int64                   `json:"user_id" validate:"required"`
	RestaurantID        int64                   `json:"restaurant_id" validate:"required"`
	Title               string                  `json:"title" validate:"required,max=200"`
	Items               []SubscriptionItemRequest `json:"items" validate:"required,min=1"`
	Weekday             string                  `json:"weekday" validate:"required"`
	DeliveryTime        string                  `json:"delivery_time" validate:"required"`
	DeliveryAddressID   int64                   `json:"delivery_address_id" validate:"required"`
	PaymentMethod       string                  `json:"payment_method" validate:"required"`
	StartDate           time.Time               `json:"start_date" validate:"required"`
}

// SubscriptionItemRequest represents a subscription item request.
type SubscriptionItemRequest struct {
	MenuItemID int64           `json:"menu_item_id" validate:"required"`
	Quantity   int             `json:"quantity" validate:"required,min=1"`
}

// SubscriptionPlanResponse represents a subscription plan response.
type SubscriptionPlanResponse struct {
	ID                  int64     `json:"id"`
	UserID              int64     `json:"user_id"`
	RestaurantID        int64     `json:"restaurant_id"`
	Title               string    `json:"title"`
	ItemsJSON           string    `json:"items_json"`
	Weekday             string    `json:"weekday"`
	DeliveryTime        string    `json:"delivery_time"`
	DeliveryAddressID   int64     `json:"delivery_address_id"`
	PaymentMethod       string    `json:"payment_method"`
	Status              string    `json:"status"`
	StartDate           time.Time `json:"start_date"`
	NextDeliveryDate    *time.Time `json:"next_delivery_date,omitempty"`
	CreatedAt           time.Time `json:"created_at"`
	UpdatedAt           time.Time `json:"updated_at"`
}

// SubscriptionDeliveryResponse represents a subscription delivery response.
type SubscriptionDeliveryResponse struct {
	ID                 int64     `json:"id"`
	SubscriptionPlanID int64     `json:"subscription_plan_id"`
	OrderID            *int64    `json:"order_id,omitempty"`
	ScheduledDate      time.Time `json:"scheduled_date"`
	Status             string    `json:"status"`
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`
}

// SubscriptionRequest represents a subscription request.
type SubscriptionRequest struct {
	CustomerID        int64                   `json:"customer_id" validate:"required"`
	RestaurantID      int64                   `json:"restaurant_id" validate:"required"`
	Status            string                  `json:"status" validate:"required"`
	Items             []SubscriptionItemRequest `json:"items" validate:"required,min=1"`
	FulfillmentType   string                  `json:"fulfillment_type" validate:"required"`
	ScheduledAt       *time.Time              `json:"scheduled_at,omitempty"`
	DeliveryAddressID *int64                  `json:"delivery_address_id,omitempty"`
	SpecialInstructions string                `json:"special_instructions,omitempty"`
}

// SubscriptionResponse represents a subscription response.
type SubscriptionResponse struct {
	ID                uuid.UUID         `json:"id"`
	CustomerID        int64             `json:"customer_id"`
	RestaurantID      int64             `json:"restaurant_id"`
	Status            string            `json:"status"`
	Items             []SubscriptionItemRequest `json:"items"`
	FulfillmentType   string            `json:"fulfillment_type"`
	ScheduledAt       *time.Time        `json:"scheduled_at,omitempty"`
	DeliveryAddressID *int64            `json:"delivery_address_id,omitempty"`
	SpecialInstructions string          `json:"special_instructions,omitempty"`
	CreatedAt         time.Time         `json:"created_at"`
	UpdatedAt         time.Time         `json:"updated_at"`
}

// SubscriptionFilter represents filter parameters for subscription queries.
type SubscriptionFilter struct {
	UserID       *int64
	RestaurantID *int64
	Status       *string
	Page         int `query:"page" validate:"omitempty,min=1"`
	Size         int `query:"size" validate:"omitempty,min=1,max=100"`
}