package channel

import (
	"context"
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
		retryConfig: resilience.RetryConfig{
			MaxRetries: 3,
			BaseDelay:  100 * time.Millisecond,
			MaxDelay:   3 * time.Second,
			Jitter:     true,
			Retryable: func(err error) bool {
				if err == nil {
					return false
				}
				return true
			},
		},
	}
}

func (r *ResilientChannel) Send(ctx context.Context, notification *domain.Notification) error {
	return resilience.Retry(ctx, r.retryConfig, func() error {
		_, err := r.circuitBreaker.Execute(func() (interface{}, error) {
			return nil, r.channel.Send(ctx, notification)
		})
		return err
	})
}

func (r *ResilientChannel) SendBatch(ctx context.Context, notifications []*domain.Notification) error {
	return resilience.Retry(ctx, r.retryConfig, func() error {
		_, err := r.circuitBreaker.Execute(func() (interface{}, error) {
			return nil, r.channel.SendBatch(ctx, notifications)
		})
		return err
	})
}

func (r *ResilientChannel) ChannelType() domain.ChannelType {
	return r.channel.ChannelType()
}

func (r *ResilientChannel) HealthCheck(ctx context.Context) error {
	return r.channel.HealthCheck(ctx)
}

// NewResilientEmailChannel creates a resilient email channel
func NewResilientEmailChannel(apiKey, fromEmail, fromName string) domain.Channel {
	base := NewEmailChannel(apiKey, fromEmail, fromName)
	return NewResilientChannel(base, "email-channel")
}

// NewResilientSMSChannel creates a resilient SMS channel
func NewResilientSMSChannel(accountSID, authToken, fromNumber string) domain.Channel {
	base := NewSMSChannel(accountSID, authToken, fromNumber)
	return NewResilientChannel(base, "sms-channel")
}

// NewResilientPushChannel creates a resilient push channel
func NewResilientPushChannel(fcmKey, apnsKeyID, apnsTeamID, apnsPrivateKey, apnsTopic string) domain.Channel {
	base := NewPushChannel(fcmKey, apnsKeyID, apnsTeamID, apnsPrivateKey, apnsTopic)
	return NewResilientChannel(base, "push-channel")
}

// NewResilientWebhookChannel creates a resilient webhook channel
func NewResilientWebhookChannel(url, secret string, maxRetries int, retryDelay time.Duration) domain.Channel {
	base := NewWebhookChannel(url, secret, maxRetries, retryDelay)
	return NewResilientChannel(base, "webhook-channel")
}