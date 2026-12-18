package domain

import (
	"context"
	"time"

	"github.com/google/uuid"
)

type ChannelType string

const (
	ChannelEmail   ChannelType = "email"
	ChannelPush    ChannelType = "push"
	ChannelSMS     ChannelType = "sms"
	ChannelWebhook ChannelType = "webhook"
)

type NotificationStatus string

const (
	StatusPending  NotificationStatus = "pending"
	StatusSent     NotificationStatus = "sent"
	StatusFailed   NotificationStatus = "failed"
	StatusDelivered NotificationStatus = "delivered"
)

type Recipient struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Email     string `json:"email,omitempty"`
	Phone     string `json:"phone,omitempty"`
	DeviceToken string `json:"device_token,omitempty"`
	Platform  string `json:"platform,omitempty"` // "android", "ios", "web"
	WebhookURL string `json:"webhook_url,omitempty"`
}

type Notification struct {
	ID        uuid.UUID              `json:"id"`
	Type      string                 `json:"type"`
	Channel   ChannelType            `json:"channel"`
	Subject   string                 `json:"subject"`
	Body      string                 `json:"body"`
	Template  string                 `json:"template,omitempty"`
	Data      map[string]interface{} `json:"data,omitempty"`
	Recipient Recipient              `json:"recipient"`
	Status    NotificationStatus     `json:"status"`
	ErrorMsg  string                 `json:"error_message,omitempty"`
	CreatedAt time.Time              `json:"created_at"`
	UpdatedAt time.Time              `json:"updated_at"`
}

type Template struct {
	ID        uuid.UUID `json:"id"`
	Name      string    `json:"name"`
	Subject   string    `json:"subject"`
	Body      string    `json:"body"`
	Channel   ChannelType `json:"channel"`
	Version   int       `json:"version"`
	IsActive  bool      `json:"is_active"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type NotificationFilter struct {
	Channel     ChannelType `json:"channel,omitempty"`
	Status      NotificationStatus `json:"status,omitempty"`
	RecipientID string     `json:"recipient_id,omitempty"`
	StartTime   *time.Time `json:"start_time,omitempty"`
	EndTime     *time.Time `json:"end_time,omitempty"`
	Limit       int        `json:"limit,omitempty"`
	Offset      int        `json:"offset,omitempty"`
}

type SendNotificationRequest struct {
	Type      string                 `json:"type" validate:"required"`
	Channel   ChannelType            `json:"channel" validate:"required"`
	Subject   string                 `json:"subject" validate:"required"`
	Body      string                 `json:"body" validate:"required"`
	Template  string                 `json:"template,omitempty"`
	Data      map[string]interface{} `json:"data,omitempty"`
	Recipient Recipient              `json:"recipient" validate:"required"`
}

type SendBatchRequest struct {
	Notifications []*SendNotificationRequest `json:"notifications" validate:"required,min=1"`
}

type Channel interface {
	Send(ctx context.Context, notification *Notification) error
	SendBatch(ctx context.Context, notifications []*Notification) error
	ChannelType() ChannelType
	HealthCheck(ctx context.Context) error
}

type NotificationPreference struct {
	UserID           string    `json:"user_id"`
	EmailEnabled     bool      `json:"email_enabled"`
	SMSEnabled       bool      `json:"sms_enabled"`
	PushEnabled      bool      `json:"push_enabled"`
	WebhookEnabled   bool      `json:"webhook_enabled"`
	QuietHoursStart  string    `json:"quiet_hours_start,omitempty"` // HH:MM format
	QuietHoursEnd    string    `json:"quiet_hours_end,omitempty"`   // HH:MM format
	Timezone         string    `json:"timezone,omitempty"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}
