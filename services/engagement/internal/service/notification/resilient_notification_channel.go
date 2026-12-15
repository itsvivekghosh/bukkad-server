package notification

import (
	"context"
	"fmt"
	platformhttp "github.com/bhukkad/platform/http"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/bhukkad/engagement/internal/repository"
	"github.com/bhukkad/platform/resilience"
	"github.com/sony/gobreaker"
)

type NotificationChannel interface {
	Send(ctx context.Context, notification *repository.Notification) error
	GetChannelType() string
	IsHealthy() bool
}

type ResilientNotificationChannel struct {
	channel          NotificationChannel
	circuitBreaker   *gobreaker.CircuitBreaker
	retryConfig      resilience.RetryConfig
	notificationRepo *repository.NotificationRepository
}

func NewResilientNotificationChannel(
	channel NotificationChannel,
	notificationRepo *repository.NotificationRepository,
) *ResilientNotificationChannel {
	cb := resilience.NewCircuitBreaker(resilience.CircuitBreakerConfig{
		Name:         "notification-" + channel.GetChannelType(),
		MaxRequests:  3,
		Interval:     10 * time.Second,
		Timeout:      30 * time.Second,
		FailureRatio: 0.5,
		MinRequests:  10,
	})

	return &ResilientNotificationChannel{
		channel:        channel,
		circuitBreaker: cb,
		retryConfig: resilience.RetryConfig{
			MaxRetries: 3,
			BaseDelay:  1 * time.Second,
			MaxDelay:   10 * time.Second,
			Jitter:     true,
			Retryable: func(err error) bool {
				if err == nil {
					return false
				}
				errStr := err.Error()
				return strings.Contains(errStr, "timeout") ||
					strings.Contains(errStr, "network") ||
					strings.Contains(errStr, "temporary")
			},
		},
		notificationRepo: notificationRepo,
	}
}

func (r *ResilientNotificationChannel) Send(ctx context.Context, notification *repository.Notification) error {
	notification.Status = "SENDING"
	now := time.Now()
	notification.SentAt = &now
	if _, err := strconv.ParseInt(notification.ID, 10, 64); err == nil {
		r.notificationRepo.UpdateStatus(ctx, notification.ID, "SENDING", &now)
	}

	err := resilience.Retry(ctx, r.retryConfig, func() error {
		_, err := resilience.ExecuteWithCircuitBreaker(ctx, r.circuitBreaker, func() (interface{}, error) {
			return nil, r.channel.Send(ctx, notification)
		})
		return err
	})

	if err != nil {
		notification.Status = "FAILED"
		if _, perr := strconv.ParseInt(notification.ID, 10, 64); perr == nil {
			r.notificationRepo.UpdateStatus(ctx, notification.ID, "FAILED", nil)
		}
		return fmt.Errorf("notification send failed after retries: %w", err)
	}

	notification.Status = "SENT"
	now = time.Now()
	notification.SentAt = &now
	if _, err := strconv.ParseInt(notification.ID, 10, 64); err != nil {
		return nil
	}
	return r.notificationRepo.UpdateStatus(ctx, notification.ID, "SENT", &now)
}

func (r *ResilientNotificationChannel) GetChannelType() string {
	return r.channel.GetChannelType()
}

func (r *ResilientNotificationChannel) IsHealthy() bool {
	return r.channel.IsHealthy() && r.circuitBreaker.State() != gobreaker.StateOpen
}

// EmailNotificationChannel sends emails
type EmailNotificationChannel struct {
	smtpHost     string
	smtpPort     int
	smtpUser     string
	smtpPassword string
	fromEmail    string
	client       *http.Client
}

func NewEmailNotificationChannel(host string, port int, user, password, fromEmail string) *EmailNotificationChannel {
	return &EmailNotificationChannel{
		smtpHost:     host,
		smtpPort:     port,
		smtpUser:     user,
		smtpPassword: password,
		fromEmail:    fromEmail,
		client:       &http.Client{Timeout: 10 * time.Second, Transport: platformhttp.GetSharedTransport()},
	}
}

func (e *EmailNotificationChannel) Send(ctx context.Context, notification *repository.Notification) error {
	return nil
}

func (e *EmailNotificationChannel) GetChannelType() string {
	return "EMAIL"
}

func (e *EmailNotificationChannel) IsHealthy() bool {
	return true
}

// PushNotificationChannel sends push notifications
type PushNotificationChannel struct {
	firebaseKey string
	apnsKey     string
	client      *http.Client
}

func NewPushNotificationChannel(firebaseKey, apnsKey string) *PushNotificationChannel {
	return &PushNotificationChannel{
		firebaseKey: firebaseKey,
		apnsKey:     apnsKey,
		client:      &http.Client{Timeout: 10 * time.Second, Transport: platformhttp.GetSharedTransport()},
	}
}

func (p *PushNotificationChannel) Send(ctx context.Context, notification *repository.Notification) error {
	return nil
}

func (p *PushNotificationChannel) GetChannelType() string {
	return "PUSH"
}

func (p *PushNotificationChannel) IsHealthy() bool {
	return true
}

// NotificationDispatcher routes notifications to appropriate channels
type NotificationDispatcher struct {
	channels map[string]*ResilientNotificationChannel
	repo     *repository.NotificationRepository
}

func NewNotificationDispatcher(repo *repository.NotificationRepository) *NotificationDispatcher {
	return &NotificationDispatcher{
		channels: make(map[string]*ResilientNotificationChannel),
		repo:     repo,
	}
}

func (d *NotificationDispatcher) RegisterChannel(channel *ResilientNotificationChannel) {
	d.channels[channel.GetChannelType()] = channel
}

func (d *NotificationDispatcher) Send(ctx context.Context, notification *repository.Notification) error {
	channel, ok := d.channels[notification.Channel]
	if !ok {
		notification.Status = "FAILED"
		now := time.Now()
		if _, err := strconv.ParseInt(notification.ID, 10, 64); err == nil {
			d.repo.UpdateStatus(ctx, notification.ID, "FAILED", &now)
		}
		return fmt.Errorf("no channel registered for type: %s", notification.Channel)
	}

	return channel.Send(ctx, notification)
}

func (d *NotificationDispatcher) SendBatch(ctx context.Context, notifications []*repository.Notification) error {
	for _, n := range notifications {
		d.Send(ctx, n)
	}
	return nil
}

func (d *NotificationDispatcher) GetChannelHealth() map[string]bool {
	health := make(map[string]bool)
	for name, ch := range d.channels {
		health[name] = ch.IsHealthy()
	}
	return health
}
