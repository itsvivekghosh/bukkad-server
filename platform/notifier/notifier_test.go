package notifier

import (
	"context"
	"testing"
	"time"

	"github.com/bhukkad/platform/resilience"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

func TestNotifier_AddRemoveChannel(t *testing.T) {
	logger, _ := zap.NewDevelopment()
	notifier := NewNotifier(logger)

	channel := &mockChannel{channelType: "test"}
	notifier.AddChannel(channel)

	assert.Contains(t, notifier.channels, "test")

	notifier.RemoveChannel("test")
	assert.NotContains(t, notifier.channels, "test")
}

func TestNotifier_Send(t *testing.T) {
	logger, _ := zap.NewDevelopment()
	notifier := NewNotifier(logger)

	channel := &mockChannel{
		channelType: "test",
		sendFunc: func(ctx context.Context, n *Notification) error {
			return nil
		},
	}
	notifier.AddChannel(channel)

	notification := &Notification{
		ID:      "test-1",
		Channel: "test",
		To:      "recipient",
		Body:    "test message",
	}

	result, err := notifier.Send(context.Background(), notification)
	require.NoError(t, err)
	assert.True(t, result.Success)
	assert.Nil(t, result.Error)
}

func TestNotifier_SendMulti(t *testing.T) {
	logger, _ := zap.NewDevelopment()
	notifier := NewNotifier(logger)

	channel1 := &mockChannel{
		channelType: "email",
		sendFunc: func(ctx context.Context, n *Notification) error {
			return nil
		},
	}
	channel2 := &mockChannel{
		channelType: "sms",
		sendFunc: func(ctx context.Context, n *Notification) error {
			return nil
		},
	}
	notifier.AddChannel(channel1)
	notifier.AddChannel(channel2)

	notification := &Notification{
		ID:   "multi-1",
		To:   "recipient",
		Body: "test message",
	}

	results := notifier.SendMulti(context.Background(), notification, []string{"email", "sms"})
	require.Len(t, results, 2)
	assert.True(t, results[0].Success)
	assert.True(t, results[1].Success)
}

func TestTwilioSmsSender(t *testing.T) {
	logger, _ := zap.NewDevelopment()

	// This test would need a mock HTTP server
	// For now, test configuration
	sender := NewTwilioSmsSender(TwilioConfig{
		AccountSID: "test-sid",
		AuthToken:  "test-token",
		FromNumber: "+1234567890",
	}, logger)

	assert.Equal(t, "sms", sender.ChannelType())
	assert.Equal(t, "test-sid", sender.config.AccountSID)
}

func TestEmailSender(t *testing.T) {
	logger, _ := zap.NewDevelopment()

	sender := NewEmailSender(EmailConfig{
		SMTPHost: "smtp.example.com",
		SMTPPort: 587,
		Username: "user",
		Password: "pass",
		FromEmail: "from@example.com",
	}, logger)

	assert.Equal(t, "email", sender.ChannelType())
}

func TestWebhookSender(t *testing.T) {
	logger, _ := zap.NewDevelopment()

	sender := NewWebhookSender(WebhookConfig{
		URL:    "https://webhook.example.com",
		Method: "POST",
		Headers: map[string]string{
			"Authorization": "Bearer token",
		},
	}, logger)

	assert.Equal(t, "webhook", sender.ChannelType())
}

func TestResilientNotificationChannel(t *testing.T) {
	logger, _ := zap.NewDevelopment()

	primary := &mockChannel{
		channelType: "primary",
		sendFunc: func(ctx context.Context, n *Notification) error {
			return assert.AnError
		},
	}

	fallback := &mockChannel{
		channelType: "fallback",
		sendFunc: func(ctx context.Context, n *Notification) error {
			return nil
		},
	}

	resilient := NewResilientNotificationChannel(ResilientNotificationChannelConfig{
		Channel: primary,
		FallbackChannel: fallback,
		CircuitBreakerConfig: resilience.CircuitBreakerConfig{
			Name:         "test",
			MaxRequests:  3,
			Interval:     10 * time.Second,
			Timeout:      30 * time.Second,
			FailureRatio: 0.5,
			MinRequests:  10,
		},
		RetryConfig: resilience.RetryConfig{
			MaxRetries: 1,
			BaseDelay:  10 * time.Millisecond,
			MaxDelay:   100 * time.Millisecond,
		},
		Logger: logger,
	})

	assert.Equal(t, "resilient-primary", resilient.ChannelType())

	notification := &Notification{
		ID:      "resilient-1",
		Channel: "resilient-primary",
		To:      "recipient",
		Body:    "test",
	}

	// Primary fails, fallback succeeds
	err := resilient.Send(context.Background(), notification)
	assert.NoError(t, err)
}

func TestNotificationQueue(t *testing.T) {
	logger, _ := zap.NewDevelopment()
	notifier := NewNotifier(logger)

	channel := &mockChannel{
		channelType: "queue-test",
		sendFunc: func(ctx context.Context, n *Notification) error {
			return nil
		},
	}
	notifier.AddChannel(channel)

	queue := NewNotificationQueue(notifier, 2, 10, logger)
	ctx := context.Background()

	queue.Start(ctx)
	defer queue.Stop()

	// Enqueue notifications
	for i := 0; i < 5; i++ {
		err := queue.Enqueue(&Notification{
			ID:      "queue-test-" + string(rune(i+'0')),
			Channel: "queue-test",
			To:      "recipient",
			Body:    "test",
		})
		require.NoError(t, err)
	}

	// Wait for processing
	time.Sleep(200 * time.Millisecond)
}

type mockChannel struct {
	channelType string
	sendFunc    func(ctx context.Context, n *Notification) error
}

func (m *mockChannel) ChannelType() string {
	return m.channelType
}

func (m *mockChannel) Send(ctx context.Context, n *Notification) error {
	if m.sendFunc != nil {
		return m.sendFunc(ctx, n)
	}
	return nil
}
