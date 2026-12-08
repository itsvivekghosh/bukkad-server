package channel

import (
	"context"
	"fmt"
	"time"

	"github.com/bhukkad/notification/internal/domain"
	"github.com/bhukkad/platform/resilience"
	"github.com/sony/gobreaker"
)

type ResilientChannel struct {
	channel       domain.Channel
	circuitBreaker *gobreaker.CircuitBreaker
	retryConfig    resilience.RetryConfig
}

func NewResilientChannel(ch domain.Channel, cbName string) *ResilientChannel {
	return &ResilientChannel{
		channel: ch,
		circuitBreaker: resilience.NewCircuitBreaker(resilience.CircuitBreakerConfig{
			Name:         cbName,
			MaxRequests:  3,
			Interval:     10 * time.Second,
			Timeout:      30 * time.Second,
			FailureRatio: 0.5,
			MinRequests:  10,
		}),
		retryConfig: resilience.DefaultRetryConfig(),
	}
}

func (c *ResilientChannel) Send(ctx context.Context, notification *domain.Notification) error {
	_, err := resilience.ExecuteWithCircuitBreaker(ctx, c.circuitBreaker, func() (interface{}, error) {
		return nil, resilience.Retry(ctx, c.retryConfig, func() error {
			return c.channel.Send(ctx, notification)
		})
	})
	if err != nil {
		return fmt.Errorf("resilient send failed: %w", err)
	}
	return nil
}

func (c *ResilientChannel) SendBatch(ctx context.Context, notifications []*domain.Notification) error {
	_, err := resilience.ExecuteWithCircuitBreaker(ctx, c.circuitBreaker, func() (interface{}, error) {
		return nil, resilience.Retry(ctx, c.retryConfig, func() error {
			return c.channel.SendBatch(ctx, notifications)
		})
	})
	if err != nil {
		return fmt.Errorf("resilient batch send failed: %w", err)
	}
	return nil
}

func (c *ResilientChannel) ChannelType() domain.ChannelType {
	return c.channel.ChannelType()
}

func (c *ResilientChannel) HealthCheck(ctx context.Context) error {
	return c.channel.HealthCheck(ctx)
}

// NewResilientEmailChannel creates an email channel wrapped with resilience patterns
func NewResilientEmailChannel(apiKey, fromEmail, fromName string) domain.Channel {
	base := NewEmailChannel(apiKey, fromEmail, fromName)
	return NewResilientChannel(base, "email-channel")
}

// NewResilientSMSChannel creates an SMS channel wrapped with resilience patterns
func NewResilientSMSChannel(accountSID, authToken, fromNumber string) domain.Channel {
	base := NewSMSChannel(accountSID, authToken, fromNumber)
	return NewResilientChannel(base, "sms-channel")
}

// NewResilientPushChannel creates a push channel wrapped with resilience patterns
func NewResilientPushChannel(fcmServerKey, apnsKeyID, apnsTeamID, apnsPrivateKey, apnsTopic string) domain.Channel {
	base := NewPushChannel(fcmServerKey, apnsKeyID, apnsTeamID, apnsPrivateKey, apnsTopic)
	return NewResilientChannel(base, "push-channel")
}

// NewResilientWebhookChannel creates a webhook channel wrapped with resilience patterns
func NewResilientWebhookChannel(defaultURL, secret string, maxRetries int, retryDelay time.Duration) domain.Channel {
	base := NewWebhookChannel(defaultURL, secret, maxRetries, retryDelay)
	return NewResilientChannel(base, "webhook-channel")
}
