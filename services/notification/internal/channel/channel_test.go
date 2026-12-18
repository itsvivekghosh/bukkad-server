package channel

import (
	"context"
	"testing"

	"github.com/bhukkad/notification/internal/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/google/uuid"
	"time"
)

func TestLogChannel_Send(t *testing.T) {
	ctx := context.Background()
	channel := NewLogChannel(domain.ChannelEmail)

	notification := &domain.Notification{
		ID:        uuid.New(),
		Type:      "test",
		Channel:   domain.ChannelEmail,
		Subject:   "Test Subject",
		Body:      "Test Body",
		Recipient: domain.Recipient{ID: "user-123", Name: "Test User", Email: "test@example.com"},
		Status:    domain.StatusPending,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	err := channel.Send(ctx, notification)
	require.NoError(t, err)
	assert.Equal(t, domain.ChannelEmail, channel.ChannelType())
}

func TestLogChannel_SendBatch(t *testing.T) {
	ctx := context.Background()
	channel := NewLogChannel(domain.ChannelSMS)

	notifications := []*domain.Notification{
		{
			ID:        uuid.New(),
			Type:      "test",
			Channel:   domain.ChannelSMS,
			Subject:   "Test 1",
			Body:      "Body 1",
			Recipient: domain.Recipient{ID: "user-1", Name: "User 1", Phone: "+1234567890"},
			Status:    domain.StatusPending,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		},
		{
			ID:        uuid.New(),
			Type:      "test",
			Channel:   domain.ChannelSMS,
			Subject:   "Test 2",
			Body:      "Body 2",
			Recipient: domain.Recipient{ID: "user-2", Name: "User 2", Phone: "+1234567891"},
			Status:    domain.StatusPending,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		},
	}

	err := channel.SendBatch(ctx, notifications)
	require.NoError(t, err)
	assert.Equal(t, domain.ChannelSMS, channel.ChannelType())
}

func TestLogChannel_HealthCheck(t *testing.T) {
	ctx := context.Background()
	channel := NewLogChannel(domain.ChannelPush)

	err := channel.HealthCheck(ctx)
	require.NoError(t, err)
}

func TestResilientChannel_Send(t *testing.T) {
	ctx := context.Background()
	baseChannel := NewLogChannel(domain.ChannelEmail)
	resilientChannel := NewResilientChannel(baseChannel, "test-channel")

	notification := &domain.Notification{
		ID:        uuid.New(),
		Type:      "test",
		Channel:   domain.ChannelEmail,
		Subject:   "Test Subject",
		Body:      "Test Body",
		Recipient: domain.Recipient{ID: "user-123", Name: "Test User", Email: "test@example.com"},
		Status:    domain.StatusPending,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	err := resilientChannel.Send(ctx, notification)
	require.NoError(t, err)
	assert.Equal(t, domain.ChannelEmail, resilientChannel.ChannelType())
}

func TestResilientChannel_SendBatch(t *testing.T) {
	ctx := context.Background()
	baseChannel := NewLogChannel(domain.ChannelSMS)
	resilientChannel := NewResilientChannel(baseChannel, "test-channel-batch")

	notifications := []*domain.Notification{
		{
			ID:        uuid.New(),
			Type:      "test",
			Channel:   domain.ChannelSMS,
			Subject:   "Test 1",
			Body:      "Body 1",
			Recipient: domain.Recipient{ID: "user-1", Name: "User 1", Phone: "+1234567890"},
			Status:    domain.StatusPending,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		},
	}

	err := resilientChannel.SendBatch(ctx, notifications)
	require.NoError(t, err)
	assert.Equal(t, domain.ChannelSMS, resilientChannel.ChannelType())
}

func TestResilientChannel_HealthCheck(t *testing.T) {
	ctx := context.Background()
	baseChannel := NewLogChannel(domain.ChannelPush)
	resilientChannel := NewResilientChannel(baseChannel, "test-channel-health")

	err := resilientChannel.HealthCheck(ctx)
	require.NoError(t, err)
}

func TestNewResilientEmailChannel(t *testing.T) {
	channel := NewResilientEmailChannel("test-api-key", "from@example.com", "Test From")
	require.NotNil(t, channel)
	assert.Equal(t, domain.ChannelEmail, channel.ChannelType())
}

func TestNewResilientSMSChannel(t *testing.T) {
	channel := NewResilientSMSChannel("test-sid", "test-token", "+1234567890")
	require.NotNil(t, channel)
	assert.Equal(t, domain.ChannelSMS, channel.ChannelType())
}

func TestNewResilientPushChannel(t *testing.T) {
	channel := NewResilientPushChannel("fcm-key", "apns-key-id", "apns-team-id", "apns-private-key", "apns-topic")
	require.NotNil(t, channel)
	assert.Equal(t, domain.ChannelPush, channel.ChannelType())
}

func TestNewResilientWebhookChannel(t *testing.T) {
	channel := NewResilientWebhookChannel("https://webhook.example.com", "secret", 3, 5*time.Second)
	require.NotNil(t, channel)
	assert.Equal(t, domain.ChannelWebhook, channel.ChannelType())
}

func TestEmailChannel_ChannelType(t *testing.T) {
	channel := NewEmailChannel("test-key", "from@example.com", "Test")
	assert.Equal(t, domain.ChannelEmail, channel.ChannelType())
}

func TestSMSChannel_ChannelType(t *testing.T) {
	channel := NewSMSChannel("test-sid", "test-token", "+1234567890")
	assert.Equal(t, domain.ChannelSMS, channel.ChannelType())
}

func TestPushChannel_ChannelType(t *testing.T) {
	channel := NewPushChannel("fcm-key", "apns-key-id", "apns-team-id", "apns-private-key", "apns-topic")
	assert.Equal(t, domain.ChannelPush, channel.ChannelType())
}

func TestWebhookChannel_ChannelType(t *testing.T) {
	channel := NewWebhookChannel("https://webhook.example.com", "secret", 3, 5*time.Second)
	assert.Equal(t, domain.ChannelWebhook, channel.ChannelType())
}

func TestEmailChannel_Send_EmptyEmail(t *testing.T) {
	channel := NewEmailChannel("test-key", "from@example.com", "Test")
	notification := &domain.Notification{
		Recipient: domain.Recipient{Name: "Test User"},
	}
	err := channel.Send(context.Background(), notification)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "recipient email is required")
}

func TestEmailChannel_HealthCheck(t *testing.T) {
	channel := NewEmailChannel("test-key", "from@example.com", "Test")
	err := channel.HealthCheck(context.Background())
	require.NoError(t, err)
}

func TestSMSChannel_Send_EmptyPhone(t *testing.T) {
	channel := NewSMSChannel("test-sid", "test-token", "+1234567890")
	notification := &domain.Notification{
		Recipient: domain.Recipient{Name: "Test User"},
	}
	err := channel.Send(context.Background(), notification)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "recipient phone is required")
}

func TestPushChannel_Send_EmptyDeviceToken(t *testing.T) {
	channel := NewPushChannel("fcm-key", "apns-key-id", "apns-team-id", "apns-private-key", "apns-topic")
	notification := &domain.Notification{
		Recipient: domain.Recipient{Name: "Test User"},
	}
	err := channel.Send(context.Background(), notification)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "recipient device token is required")
}

func TestPushChannel_SendFCM_EmptyKey(t *testing.T) {
	channel := NewPushChannel("", "apns-key-id", "apns-team-id", "apns-private-key", "apns-topic")
	notification := &domain.Notification{
		Recipient: domain.Recipient{DeviceToken: "token-123"},
	}
	err := channel.sendFCM(context.Background(), notification)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "FCM server key not configured")
}

func TestPushChannel_SendAPNS_NotImplemented(t *testing.T) {
	channel := NewPushChannel("fcm-key", "apns-key-id", "apns-team-id", "apns-private-key", "apns-topic")
	notification := &domain.Notification{
		Recipient: domain.Recipient{DeviceToken: "token-123", Platform: "ios"},
	}
	err := channel.sendAPNS(context.Background(), notification)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "APNS not fully implemented")
}

func TestPushChannel_SendWebPush_NotImplemented(t *testing.T) {
	channel := NewPushChannel("fcm-key", "apns-key-id", "apns-team-id", "apns-private-key", "apns-topic")
	notification := &domain.Notification{
		Recipient: domain.Recipient{DeviceToken: "token-123", Platform: "web"},
	}
	err := channel.sendWebPush(context.Background(), notification)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "Web Push not fully implemented")
}

func TestPushChannel_HealthCheck(t *testing.T) {
	channel := NewPushChannel("fcm-key", "apns-key-id", "apns-team-id", "apns-private-key", "apns-topic")
	err := channel.HealthCheck(context.Background())
	require.NoError(t, err)
}

func TestWebhookChannel_Send_EmptyURL(t *testing.T) {
	channel := NewWebhookChannel("", "secret", 3, 5*time.Second)
	notification := &domain.Notification{
		Recipient: domain.Recipient{},
	}
	err := channel.Send(context.Background(), notification)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "webhook URL is required")
}

func TestWebhookChannel_SignPayload(t *testing.T) {
	channel := NewWebhookChannel("https://webhook.example.com", "my-secret", 3, 5*time.Second)
	payload := []byte(`{"test":"data"}`)
	signature := channel.signPayload(payload)
	assert.NotEmpty(t, signature)
	assert.Equal(t, 64, len(signature)) // SHA256 hex = 64 chars
}

func TestWebhookChannel_HealthCheck(t *testing.T) {
	channel := NewWebhookChannel("https://nonexistent.example.com", "secret", 3, 5*time.Second)
	err := channel.HealthCheck(context.Background())
	require.Error(t, err)
}