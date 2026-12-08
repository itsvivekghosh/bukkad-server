package fulfillment

import (
	"time"

	"github.com/google/uuid"
)

type FulfillmentStatus string

const (
	FulfillmentStatusPending    FulfillmentStatus = "PENDING"
	FulfillmentStatusAssigned   FulfillmentStatus = "ASSIGNED"
	FulfillmentStatusPickedUp   FulfillmentStatus = "PICKED_UP"
	FulfillmentStatusInTransit  FulfillmentStatus = "IN_TRANSIT"
	FulfillmentStatusDelivered  FulfillmentStatus = "DELIVERED"
	FulfillmentStatusFailed     FulfillmentStatus = "FAILED"
	FulfillmentStatusCancelled  FulfillmentStatus = "CANCELLED"
)

type FulfillmentType string

const (
	FulfillmentTypeDelivery FulfillmentType = "DELIVERY"
	FulfillmentTypePickup   FulfillmentType = "PICKUP"
)

type Fulfillment struct {
	ID              int64             `json:"id" db:"id"`
	OrderID         int64             `json:"order_id" db:"order_id"`
	CustomerID      int64             `json:"customer_id" db:"customer_id"`
	RestaurantID    int64             `json:"restaurant_id" db:"restaurant_id"`
	Status          FulfillmentStatus `json:"status" db:"status"`
	Type            FulfillmentType   `json:"type" db:"type"`
	AgentID         *int64            `json:"agent_id,omitempty" db:"agent_id"`
	AssignedAt      *time.Time        `json:"assigned_at,omitempty" db:"assigned_at"`
	PickedUpAt      *time.Time        `json:"picked_up_at,omitempty" db:"picked_up_at"`
	DeliveredAt     *time.Time        `json:"delivered_at,omitempty" db:"delivered_at"`
	CreatedAt       time.Time         `json:"created_at" db:"created_at"`
	UpdatedAt       time.Time         `json:"updated_at" db:"updated_at"`
	DeliveryAddress *DeliveryAddress  `json:"delivery_address,omitempty" db:"-"`
	Tracking        *ShipmentTracking `json:"tracking,omitempty" db:"-"`
}

type DeliveryAddress struct {
	ID            int64   `json:"id" db:"id"`
	CustomerID    int64   `json:"customer_id" db:"customer_id"`
	Label         string  `json:"label" db:"label"`
	AddressLine1  string  `json:"address_line1" db:"address_line1"`
	AddressLine2  string  `json:"address_line2,omitempty" db:"address_line2"`
	City          string  `json:"city" db:"city"`
	State         string  `json:"state" db:"state"`
	PostalCode    string  `json:"postal_code" db:"postal_code"`
	Country       string  `json:"country" db:"country"`
	Latitude      float64 `json:"latitude" db:"latitude"`
	Longitude     float64 `json:"longitude" db:"longitude"`
	IsDefault     bool    `json:"is_default" db:"is_default"`
	CreatedAt     time.Time `json:"created_at" db:"created_at"`
	UpdatedAt     time.Time `json:"updated_at" db:"updated_at"`
}

type ShipmentTracking struct {
	ID             int64      `json:"id" db:"id"`
	FulfillmentID  int64      `json:"fulfillment_id" db:"fulfillment_id"`
	TrackingNumber string     `json:"tracking_number" db:"tracking_number"`
	Carrier        string     `json:"carrier" db:"carrier"`
	Status         string     `json:"status" db:"status"`
	Events         []TrackingEvent `json:"events,omitempty" db:"-"`
	CreatedAt      time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at" db:"updated_at"`
}

type TrackingEvent struct {
	ID             int64     `json:"id" db:"id"`
	TrackingID     int64     `json:"tracking_id" db:"tracking_id"`
	Status         string    `json:"status" db:"status"`
	Location       string    `json:"location,omitempty" db:"location"`
	Description    string    `json:"description" db:"description"`
	Timestamp      time.Time `json:"timestamp" db:"timestamp"`
	CreatedAt      time.Time `json:"created_at" db:"created_at"`
}

type FulfillmentCreateRequest struct {
	OrderID        int64            `json:"order_id" validate:"required"`
	CustomerID     int64            `json:"customer_id" validate:"required"`
	RestaurantID   int64            `json:"restaurant_id" validate:"required"`
	Type           FulfillmentType  `json:"type" validate:"required"`
	DeliveryAddressID *int64        `json:"delivery_address_id,omitempty"`
	AgentID        *int64           `json:"agent_id,omitempty"`
}

type FulfillmentUpdateRequest struct {
	Status     *FulfillmentStatus `json:"status,omitempty"`
	AgentID    *int64             `json:"agent_id,omitempty"`
	TrackingID *int64             `json:"tracking_id,omitempty"`
}

type FulfillmentResponse struct {
	*Fulfillment
	DeliveryAddress *DeliveryAddress  `json:"delivery_address,omitempty"`
	Tracking        *ShipmentTracking `json:"tracking,omitempty"`
}

type ShipmentTrackingCreateRequest struct {
	FulfillmentID  int64  `json:"fulfillment_id" validate:"required"`
	TrackingNumber string `json:"tracking_number" validate:"required"`
	Carrier        string `json:"carrier" validate:"required"`
}

type ShipmentTrackingUpdateRequest struct {
	Status  string `json:"status"`
	Event   TrackingEventRequest `json:"event,omitempty"`
}

type TrackingEventRequest struct {
	Status      string  `json:"status" validate:"required"`
	Location    string  `json:"location,omitempty"`
	Description string  `json:"description" validate:"required"`
}

func NewFulfillmentID() string {
	return uuid.New().String()
}

func (f *Fulfillment) CanAssign() bool {
	return f.Status == FulfillmentStatusPending
}

func (f *Fulfillment) CanPickup() bool {
	return f.Status == FulfillmentStatusAssigned
}

func (f *Fulfillment) CanDeliver() bool {
	return f.Status == FulfillmentStatusPickedUp || f.Status == FulfillmentStatusInTransit
}

func (f *Fulfillment) CanCancel() bool {
	return f.Status == FulfillmentStatusPending || f.Status == FulfillmentStatusAssigned
}