package models

import (
	"time"

	"github.com/google/uuid"
)

type Notification struct {
	ID              uuid.UUID `db:"id" json:"id"`
	Type            string    `db:"type" json:"type"`
	Channel         string    `db:"channel" json:"channel"`
	Subject         string    `db:"subject" json:"subject"`
	Body            string    `db:"body" json:"body"`
	Template        string    `db:"template" json:"template,omitempty"`
	Data            []byte    `db:"data" json:"data,omitempty"`
	RecipientID     string    `db:"recipient_id" json:"recipient_id"`
	RecipientName   string    `db:"recipient_name" json:"recipient_name"`
	RecipientEmail  string    `db:"recipient_email" json:"recipient_email,omitempty"`
	RecipientPhone  string    `db:"recipient_phone" json:"recipient_phone,omitempty"`
	RecipientDeviceToken string `db:"recipient_device_token" json:"recipient_device_token,omitempty"`
	RecipientPlatform string   `db:"recipient_platform" json:"recipient_platform,omitempty"`
	RecipientWebhookURL string  `db:"recipient_webhook_url" json:"recipient_webhook_url,omitempty"`
	Status          string    `db:"status" json:"status"`
	ErrorMessage    string    `db:"error_message" json:"error_message,omitempty"`
	CreatedAt       time.Time `db:"created_at" json:"created_at"`
	UpdatedAt       time.Time `db:"updated_at" json:"updated_at"`
}

type Template struct {
	ID        uuid.UUID `db:"id" json:"id"`
	Name      string    `db:"name" json:"name"`
	Subject   string    `db:"subject" json:"subject"`
	Body      string    `db:"body" json:"body"`
	Channel   string    `db:"channel" json:"channel"`
	Version   int       `db:"version" json:"version"`
	IsActive  bool      `db:"is_active" json:"is_active"`
	CreatedAt time.Time `db:"created_at" json:"created_at"`
	UpdatedAt time.Time `db:"updated_at" json:"updated_at"`
}

type NotificationPreference struct {
	UserID          string    `db:"user_id" json:"user_id"`
	EmailEnabled    bool      `db:"email_enabled" json:"email_enabled"`
	SMSEnabled      bool      `db:"sms_enabled" json:"sms_enabled"`
	PushEnabled     bool      `db:"push_enabled" json:"push_enabled"`
	WebhookEnabled  bool      `db:"webhook_enabled" json:"webhook_enabled"`
	QuietHoursStart string    `db:"quiet_hours_start" json:"quiet_hours_start,omitempty"`
	QuietHoursEnd   string    `db:"quiet_hours_end" json:"quiet_hours_end,omitempty"`
	Timezone        string    `db:"timezone" json:"timezone,omitempty"`
	CreatedAt       time.Time `db:"created_at" json:"created_at"`
	UpdatedAt       time.Time `db:"updated_at" json:"updated_at"`
}

type DeliveryTracking struct {
	ID               uuid.UUID `db:"id" json:"id"`
	NotificationID   uuid.UUID `db:"notification_id" json:"notification_id"`
	Status           string    `db:"status" json:"status"`
	ProviderResponse string    `db:"provider_response" json:"provider_response,omitempty"`
	ErrorMessage     string    `db:"error_message" json:"error_message,omitempty"`
	CreatedAt        time.Time `db:"created_at" json:"created_at"`
}