package response

import (
	"github.com/bhukkad/notification/internal/domain"
)

type NotificationResponse struct {
	ID        string                 `json:"id"`
	Type      string                 `json:"type"`
	Channel   domain.ChannelType     `json:"channel"`
	Subject   string                 `json:"subject"`
	Body      string                 `json:"body"`
	Template  string                 `json:"template,omitempty"`
	Data      map[string]interface{} `json:"data,omitempty"`
	Recipient RecipientResponse      `json:"recipient"`
	Status    string                 `json:"status"`
	ErrorMsg  string                 `json:"error_message,omitempty"`
	CreatedAt string                 `json:"created_at"`
	UpdatedAt string                 `json:"updated_at"`
}

type RecipientResponse struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	Email        string `json:"email,omitempty"`
	Phone        string `json:"phone,omitempty"`
	DeviceToken  string `json:"device_token,omitempty"`
	Platform     string `json:"platform,omitempty"`
	WebhookURL   string `json:"webhook_url,omitempty"`
}

type SendNotificationResponse struct {
	ID      string `json:"id"`
	Status  string `json:"status"`
	Message string `json:"message"`
}

type SendBatchResponse struct {
	Count   int    `json:"count"`
	Message string `json:"message"`
}

type TemplateResponse struct {
	ID        string             `json:"id"`
	Name      string             `json:"name"`
	Subject   string             `json:"subject"`
	Body      string             `json:"body"`
	Channel   domain.ChannelType `json:"channel"`
	Version   int                `json:"version"`
	IsActive  bool               `json:"is_active"`
	CreatedAt string             `json:"created_at"`
	UpdatedAt string             `json:"updated_at"`
}

type ListResponse struct {
	Data   interface{} `json:"data"`
	Total  int        `json:"total"`
	Limit  int        `json:"limit"`
	Offset int        `json:"offset"`
}

type PreferenceResponse struct {
	UserID          string `json:"user_id"`
	EmailEnabled    bool   `json:"email_enabled"`
	SMSEnabled      bool   `json:"sms_enabled"`
	PushEnabled     bool   `json:"push_enabled"`
	WebhookEnabled  bool   `json:"webhook_enabled"`
	QuietHoursStart string `json:"quiet_hours_start,omitempty"`
	QuietHoursEnd   string `json:"quiet_hours_end,omitempty"`
	Timezone        string `json:"timezone,omitempty"`
	CreatedAt       string `json:"created_at"`
	UpdatedAt       string `json:"updated_at"`
}

type DeliveryRecordResponse struct {
	ID               string `json:"id"`
	NotificationID   string `json:"notification_id"`
	Status           string `json:"status"`
	ProviderResponse string `json:"provider_response,omitempty"`
	ErrorMessage     string `json:"error_message,omitempty"`
	CreatedAt        string `json:"created_at"`
}

type DeliveryStatsResponse struct {
	Total        int64   `json:"total"`
	Delivered    int64   `json:"delivered"`
	Failed       int64   `json:"failed"`
	Sent         int64   `json:"sent"`
	DeliveryRate float64 `json:"delivery_rate"`
	FailureRate  float64 `json:"failure_rate"`
}

type HealthResponse struct {
	Status   string            `json:"status"`
	Checks   map[string]string `json:"checks,omitempty"`
	Channels map[string]string `json:"channels,omitempty"`
}

type ErrorResponse struct {
	Error      string `json:"error"`
	Code       string `json:"code"`
	Message    string `json:"message"`
	Retryable  bool   `json:"retryable"`
	RequestID  string `json:"request_id,omitempty"`
}