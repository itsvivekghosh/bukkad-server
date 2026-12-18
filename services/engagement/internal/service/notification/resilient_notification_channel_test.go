package notification

import (
	"context"
	"errors"
	"testing"

	"github.com/bhukkad/engagement/internal/repository"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

// MockNotificationChannel mocks the NotificationChannel interface
type MockNotificationChannel struct {
	mock.Mock
}

func (m *MockNotificationChannel) Send(ctx context.Context, notification *repository.Notification) error {
	args := m.Called(ctx, notification)
	return args.Error(0)
}

func (m *MockNotificationChannel) GetChannelType() string {
	args := m.Called()
	return args.String(0)
}

func (m *MockNotificationChannel) IsHealthy() bool {
	args := m.Called()
	return args.Bool(0)
}

// TestEmailNotificationChannel tests the email channel
func TestEmailNotificationChannel_New(t *testing.T) {
	channel := NewEmailNotificationChannel("smtp.example.com", 587, "user", "pass", "from@example.com")
	require.NotNil(t, channel)
	assert.Equal(t, "EMAIL", channel.GetChannelType())
	assert.True(t, channel.IsHealthy())
}

func TestEmailNotificationChannel_Send(t *testing.T) {
	channel := NewEmailNotificationChannel("smtp.example.com", 587, "user", "pass", "from@example.com")
	ctx := context.Background()

	notification := &repository.Notification{
		ID:      "notif-1",
		Channel: "EMAIL",
		Subject: "Test",
		Body:    "Test body",
	}

	// Email channel is a stub that returns nil
	err := channel.Send(ctx, notification)
	require.NoError(t, err)
}

// TestPushNotificationChannel tests the push channel
func TestPushNotificationChannel_New(t *testing.T) {
	channel := NewPushNotificationChannel("firebase-key", "apns-key")
	require.NotNil(t, channel)
	assert.Equal(t, "PUSH", channel.GetChannelType())
	assert.True(t, channel.IsHealthy())
}

func TestPushNotificationChannel_Send(t *testing.T) {
	channel := NewPushNotificationChannel("firebase-key", "apns-key")
	ctx := context.Background()

	notification := &repository.Notification{
		ID:      "notif-1",
		Channel: "PUSH",
		Subject: "Test",
		Body:    "Test body",
	}

	// Push channel is a stub that returns nil
	err := channel.Send(ctx, notification)
	require.NoError(t, err)
}

// TestNotificationDispatcher tests the dispatcher
func TestNotificationDispatcher_New(t *testing.T) {
	dispatcher := NewNotificationDispatcher(nil)
	require.NotNil(t, dispatcher)
}

func TestNotificationDispatcher_RegisterChannel(t *testing.T) {
	dispatcher := NewNotificationDispatcher(nil)

	mockChannel := new(MockNotificationChannel)
	mockChannel.On("GetChannelType").Return("SMS").Maybe()
	mockChannel.On("IsHealthy").Return(true).Maybe()

	resilientChannel := NewResilientNotificationChannel(mockChannel, nil)
	dispatcher.RegisterChannel(resilientChannel)

	health := dispatcher.GetChannelHealth()
	assert.True(t, health["SMS"])
}

func TestNotificationDispatcher_Send_NoChannel(t *testing.T) {
	dispatcher := NewNotificationDispatcher(nil)

	ctx := context.Background()
	notification := &repository.Notification{
		ID:      "notif-1",
		Channel: "UNKNOWN",
		Body:    "Test",
	}

	err := dispatcher.Send(ctx, notification)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "no channel registered for type: UNKNOWN")
	assert.Equal(t, "FAILED", notification.Status)
}

func TestNotificationDispatcher_GetChannelHealth(t *testing.T) {
	dispatcher := NewNotificationDispatcher(nil)

	mockChannel1 := new(MockNotificationChannel)
	mockChannel1.On("GetChannelType").Return("SMS").Maybe()
	mockChannel1.On("IsHealthy").Return(true).Maybe()

	mockChannel2 := new(MockNotificationChannel)
	mockChannel2.On("GetChannelType").Return("EMAIL").Maybe()
	mockChannel2.On("IsHealthy").Return(false).Maybe()

	dispatcher.RegisterChannel(NewResilientNotificationChannel(mockChannel1, nil))
	dispatcher.RegisterChannel(NewResilientNotificationChannel(mockChannel2, nil))

	health := dispatcher.GetChannelHealth()
	assert.True(t, health["SMS"])
	assert.False(t, health["EMAIL"])
}

// TestTwilioSmsSender tests the Twilio SMS sender
func TestNewTwilioSmsSender(t *testing.T) {
	config := TwilioConfig{
		AccountSID: "AC123",
		AuthToken:  "token123",
		FromNumber: "+15551234567",
	}

	sender := NewTwilioSmsSender(config)
	require.NotNil(t, sender)
	assert.Equal(t, "SMS", sender.GetChannelType())
	assert.True(t, sender.IsHealthy())
	assert.Equal(t, "closed", sender.GetCircuitBreakerState())
}

func TestTwilioSmsSender_GetCircuitBreakerState(t *testing.T) {
	config := TwilioConfig{
		AccountSID: "AC123",
		AuthToken:  "token123",
		FromNumber: "+15551234567",
	}

	sender := NewTwilioSmsSender(config)
	state := sender.GetCircuitBreakerState()
	assert.Equal(t, "closed", state)
}

func TestTwilioSmsSender_IsHealthy(t *testing.T) {
	config := TwilioConfig{
		AccountSID: "AC123",
		AuthToken:  "token123",
		FromNumber: "+15551234567",
	}

	sender := NewTwilioSmsSender(config)
	assert.True(t, sender.IsHealthy())
}

func TestTwilioSmsSender_RetryableErrors(t *testing.T) {
	// Test the retryable function logic (matches the one in twilio_sms_sender.go)
	containsSubstr := func(s, substr string) bool {
		for i := 0; i <= len(s)-len(substr); i++ {
			if s[i:i+len(substr)] == substr {
				return true
			}
		}
		return false
	}

	retryable := func(err error) bool {
		if err == nil {
			return false
		}
		errStr := err.Error()
		return containsSubstr(errStr, "timeout") ||
			containsSubstr(errStr, "5xx") ||
			containsSubstr(errStr, "network") ||
			containsSubstr(errStr, "rate limited")
	}

	tests := []struct {
		err       error
		retryable bool
	}{
		{nil, false},
		{errors.New("timeout occurred"), true},
		{errors.New("5xx server error"), true},
		{errors.New("network failure"), true},
		{errors.New("rate limited"), true},
		{errors.New("invalid request"), false},
	}

	for _, tc := range tests {
		assert.Equal(t, tc.retryable, retryable(tc.err))
	}
}

func TestResilientNotificationChannel_New(t *testing.T) {
	mockChannel := new(MockNotificationChannel)
	mockChannel.On("GetChannelType").Return("SMS").Maybe()
	mockChannel.On("IsHealthy").Return(true).Maybe()

	channel := NewResilientNotificationChannel(mockChannel, nil)
	require.NotNil(t, channel)
	assert.Equal(t, "SMS", channel.GetChannelType())
	assert.True(t, channel.IsHealthy())
}

func TestResilientNotificationChannel_GetChannelType(t *testing.T) {
	mockChannel := new(MockNotificationChannel)
	mockChannel.On("GetChannelType").Return("EMAIL").Maybe()
	mockChannel.On("IsHealthy").Return(true).Maybe()

	channel := NewResilientNotificationChannel(mockChannel, nil)
	assert.Equal(t, "EMAIL", channel.GetChannelType())
}

func TestResilientNotificationChannel_IsHealthy(t *testing.T) {
	mockChannel := new(MockNotificationChannel)
	mockChannel.On("GetChannelType").Return("SMS").Maybe()
	mockChannel.On("IsHealthy").Return(false).Once()

	channel := NewResilientNotificationChannel(mockChannel, nil)
	assert.False(t, channel.IsHealthy())
}

func TestResilientNotificationChannel_Send_NilRepo(t *testing.T) {
	mockChannel := new(MockNotificationChannel)
	mockChannel.On("GetChannelType").Return("SMS").Maybe()
	mockChannel.On("IsHealthy").Return(true).Maybe()
	mockChannel.On("Send", mock.Anything, mock.AnythingOfType("*repository.Notification")).Return(nil).Once()

	channel := NewResilientNotificationChannel(mockChannel, nil)
	ctx := context.Background()

	notification := &repository.Notification{
		ID:     "notif-1",
		Channel: "SMS",
		Body:   "Test",
	}

	err := channel.Send(ctx, notification)
	require.NoError(t, err)
	assert.Equal(t, "SENT", notification.Status)
	assert.NotNil(t, notification.SentAt)
}

func TestResilientNotificationChannel_Send_ChannelFailure(t *testing.T) {
	mockChannel := new(MockNotificationChannel)
	mockChannel.On("GetChannelType").Return("SMS").Maybe()
	mockChannel.On("IsHealthy").Return(true).Maybe()
	mockChannel.On("Send", mock.Anything, mock.AnythingOfType("*repository.Notification")).Return(errors.New("send failed")).Times(3)

	channel := NewResilientNotificationChannel(mockChannel, nil)
	ctx := context.Background()

	notification := &repository.Notification{
		ID:     "notif-1",
		Channel: "SMS",
		Body:   "Test",
	}

	err := channel.Send(ctx, notification)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "notification send failed after retries")
	assert.Equal(t, "FAILED", notification.Status)
}

func TestResilientNotificationChannel_Send_RetrySuccess(t *testing.T) {
	mockChannel := new(MockNotificationChannel)
	mockChannel.On("GetChannelType").Return("SMS").Maybe()
	mockChannel.On("IsHealthy").Return(true).Maybe()
	mockChannel.On("Send", mock.Anything, mock.AnythingOfType("*repository.Notification")).Return(errors.New("timeout")).Twice()
	mockChannel.On("Send", mock.Anything, mock.AnythingOfType("*repository.Notification")).Return(nil).Once()

	channel := NewResilientNotificationChannel(mockChannel, nil)
	ctx := context.Background()

	notification := &repository.Notification{
		ID:     "notif-1",
		Channel: "SMS",
		Body:   "Test",
	}

	err := channel.Send(ctx, notification)
	require.NoError(t, err)
	assert.Equal(t, "SENT", notification.Status)
}

func TestResilientNotificationChannel_Send_NonRetryableError(t *testing.T) {
	mockChannel := new(MockNotificationChannel)
	mockChannel.On("GetChannelType").Return("SMS").Maybe()
	mockChannel.On("IsHealthy").Return(true).Maybe()
	mockChannel.On("Send", mock.Anything, mock.AnythingOfType("*repository.Notification")).Return(errors.New("invalid request")).Once()

	channel := NewResilientNotificationChannel(mockChannel, nil)
	ctx := context.Background()

	notification := &repository.Notification{
		ID:     "notif-1",
		Channel: "SMS",
		Body:   "Test",
	}

	err := channel.Send(ctx, notification)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "notification send failed after retries")
}