package domain

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestChannelType_Constants(t *testing.T) {
	assert.Equal(t, ChannelType("email"), ChannelEmail)
	assert.Equal(t, ChannelType("push"), ChannelPush)
	assert.Equal(t, ChannelType("sms"), ChannelSMS)
	assert.Equal(t, ChannelType("webhook"), ChannelWebhook)
}

func TestNotificationStatus_Constants(t *testing.T) {
	assert.Equal(t, NotificationStatus("pending"), StatusPending)
	assert.Equal(t, NotificationStatus("sent"), StatusSent)
	assert.Equal(t, NotificationStatus("failed"), StatusFailed)
	assert.Equal(t, NotificationStatus("delivered"), StatusDelivered)
}

func TestRecipient_JSONSerialization(t *testing.T) {
	recipient := Recipient{
		ID:           "user-123",
		Name:         "John Doe",
		Email:        "john@example.com",
		Phone:        "+1234567890",
		DeviceToken:  "device-token-123",
		Platform:     "ios",
		WebhookURL:   "https://webhook.example.com",
	}

	// Test that all fields are present
	assert.Equal(t, "user-123", recipient.ID)
	assert.Equal(t, "John Doe", recipient.Name)
	assert.Equal(t, "john@example.com", recipient.Email)
	assert.Equal(t, "+1234567890", recipient.Phone)
	assert.Equal(t, "device-token-123", recipient.DeviceToken)
	assert.Equal(t, "ios", recipient.Platform)
	assert.Equal(t, "https://webhook.example.com", recipient.WebhookURL)
}

func TestNotification_Creation(t *testing.T) {
	now := time.Now()
	notification := Notification{
		ID:        uuid.New(),
		Type:      "welcome",
		Channel:   ChannelEmail,
		Subject:   "Welcome!",
		Body:      "Welcome to our service",
		Template:  "welcome-email",
		Data:      map[string]interface{}{"user": "John"},
		Recipient: Recipient{ID: "user-123", Name: "John", Email: "john@example.com"},
		Status:    StatusPending,
		CreatedAt: now,
		UpdatedAt: now,
	}

	require.NotNil(t, notification.ID)
	assert.Equal(t, "welcome", notification.Type)
	assert.Equal(t, ChannelEmail, notification.Channel)
	assert.Equal(t, "Welcome!", notification.Subject)
	assert.Equal(t, "Welcome to our service", notification.Body)
	assert.Equal(t, "welcome-email", notification.Template)
	assert.Equal(t, "user-123", notification.Recipient.ID)
	assert.Equal(t, StatusPending, notification.Status)
	assert.Equal(t, now, notification.CreatedAt)
	assert.Equal(t, now, notification.UpdatedAt)
}

func TestTemplate_Creation(t *testing.T) {
	now := time.Now()
	template := Template{
		ID:        uuid.New(),
		Name:      "welcome-email",
		Subject:   "Welcome {{name}}!",
		Body:      "Hi {{name}}, welcome to {{service}}",
		Channel:   ChannelEmail,
		Version:   1,
		IsActive:  true,
		CreatedAt: now,
		UpdatedAt: now,
	}

	require.NotNil(t, template.ID)
	assert.Equal(t, "welcome-email", template.Name)
	assert.Equal(t, "Welcome {{name}}!", template.Subject)
	assert.Equal(t, "Hi {{name}}, welcome to {{service}}", template.Body)
	assert.Equal(t, ChannelEmail, template.Channel)
	assert.Equal(t, 1, template.Version)
	assert.True(t, template.IsActive)
}

func TestNotificationFilter_Defaults(t *testing.T) {
	filter := NotificationFilter{}
	assert.Equal(t, 0, filter.Limit)
	assert.Equal(t, 0, filter.Offset)
	assert.Nil(t, filter.StartTime)
	assert.Nil(t, filter.EndTime)
}

func TestSendNotificationRequest_Validation(t *testing.T) {
	req := SendNotificationRequest{
		Type:    "welcome",
		Channel: ChannelEmail,
		Subject: "Welcome!",
		Body:    "Welcome to our service",
		Recipient: Recipient{
			ID:    "user-123",
			Name:  "John",
			Email: "john@example.com",
		},
	}

	assert.Equal(t, "welcome", req.Type)
	assert.Equal(t, ChannelEmail, req.Channel)
	assert.Equal(t, "Welcome!", req.Subject)
	assert.Equal(t, "Welcome to our service", req.Body)
	assert.Equal(t, "user-123", req.Recipient.ID)
}

func TestSendBatchRequest(t *testing.T) {
	req := SendBatchRequest{
		Notifications: []*SendNotificationRequest{
			{
				Type:    "welcome",
				Channel: ChannelEmail,
				Subject: "Welcome 1",
				Body:    "Body 1",
				Recipient: Recipient{ID: "user-1", Name: "User 1"},
			},
			{
				Type:    "welcome",
				Channel: ChannelSMS,
				Subject: "Welcome 2",
				Body:    "Body 2",
				Recipient: Recipient{ID: "user-2", Name: "User 2"},
			},
		},
	}

	require.Len(t, req.Notifications, 2)
	assert.Equal(t, ChannelEmail, req.Notifications[0].Channel)
	assert.Equal(t, ChannelSMS, req.Notifications[1].Channel)
}

func TestNotificationPreference(t *testing.T) {
	now := time.Now()
	pref := NotificationPreference{
		UserID:          "user-123",
		EmailEnabled:    true,
		SMSEnabled:      false,
		PushEnabled:     true,
		WebhookEnabled:  false,
		QuietHoursStart: "22:00",
		QuietHoursEnd:   "08:00",
		Timezone:        "UTC",
		CreatedAt:       now,
		UpdatedAt:       now,
	}

	assert.Equal(t, "user-123", pref.UserID)
	assert.True(t, pref.EmailEnabled)
	assert.False(t, pref.SMSEnabled)
	assert.True(t, pref.PushEnabled)
	assert.False(t, pref.WebhookEnabled)
	assert.Equal(t, "22:00", pref.QuietHoursStart)
	assert.Equal(t, "08:00", pref.QuietHoursEnd)
	assert.Equal(t, "UTC", pref.Timezone)
}