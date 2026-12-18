package request

import (
	"github.com/bhukkad/notification/internal/domain"
)

type SendNotificationRequest struct {
	Type      string                 `json:"type" validate:"required"`
	Channel   domain.ChannelType     `json:"channel" validate:"required"`
	Subject   string                 `json:"subject" validate:"required"`
	Body      string                 `json:"body" validate:"required"`
	Template  string                 `json:"template,omitempty"`
	Data      map[string]interface{} `json:"data,omitempty"`
	Recipient RecipientRequest       `json:"recipient" validate:"required"`
}

type RecipientRequest struct {
	ID           string `json:"id" validate:"required"`
	Name         string `json:"name" validate:"required"`
	Email        string `json:"email,omitempty"`
	Phone        string `json:"phone,omitempty"`
	DeviceToken  string `json:"device_token,omitempty"`
	Platform     string `json:"platform,omitempty"`
	WebhookURL   string `json:"webhook_url,omitempty"`
}

type SendBatchRequest struct {
	Notifications []*SendNotificationRequest `json:"notifications" validate:"required,min=1"`
}

type CreateTemplateRequest struct {
	Name     string             `json:"name" validate:"required"`
	Subject  string             `json:"subject" validate:"required"`
	Body     string             `json:"body" validate:"required"`
	Channel  domain.ChannelType `json:"channel" validate:"required"`
	Version  int                `json:"version,omitempty"`
	IsActive bool               `json:"is_active,omitempty"`
}

type UpdateTemplateRequest struct {
	Name     string `json:"name,omitempty"`
	Subject  string `json:"subject,omitempty"`
	Body     string `json:"body,omitempty"`
	Channel  domain.ChannelType `json:"channel,omitempty"`
	Version  int    `json:"version,omitempty"`
	IsActive bool   `json:"is_active,omitempty"`
}

type ListNotificationsRequest struct {
	Channel     domain.ChannelType `json:"channel,omitempty" form:"channel"`
	Status      string             `json:"status,omitempty" form:"status"`
	RecipientID string             `json:"recipient_id,omitempty" form:"recipient_id"`
	StartTime   string             `json:"start_time,omitempty" form:"start_time"`
	EndTime     string             `json:"end_time,omitempty" form:"end_time"`
	Limit       int                `json:"limit,omitempty" form:"limit"`
	Offset      int                `json:"offset,omitempty" form:"offset"`
}

type ListTemplatesRequest struct {
	Channel domain.ChannelType `json:"channel,omitempty" form:"channel"`
	Limit   int                `json:"limit,omitempty" form:"limit"`
	Offset  int                `json:"offset,omitempty" form:"offset"`
}

type CreatePreferenceRequest struct {
	UserID          string `json:"user_id" validate:"required"`
	EmailEnabled    bool   `json:"email_enabled"`
	SMSEnabled      bool   `json:"sms_enabled"`
	PushEnabled     bool   `json:"push_enabled"`
	WebhookEnabled  bool   `json:"webhook_enabled"`
	QuietHoursStart string `json:"quiet_hours_start,omitempty"`
	QuietHoursEnd   string `json:"quiet_hours_end,omitempty"`
	Timezone        string `json:"timezone,omitempty"`
}

type UpdatePreferenceRequest struct {
	EmailEnabled    *bool  `json:"email_enabled,omitempty"`
	SMSEnabled      *bool  `json:"sms_enabled,omitempty"`
	PushEnabled     *bool  `json:"push_enabled,omitempty"`
	WebhookEnabled  *bool  `json:"webhook_enabled,omitempty"`
	QuietHoursStart string `json:"quiet_hours_start,omitempty"`
	QuietHoursEnd   string `json:"quiet_hours_end,omitempty"`
	Timezone        string `json:"timezone,omitempty"`
}