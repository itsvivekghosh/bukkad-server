package notifier

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	platformhttp "github.com/bhukkad/platform/http"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/bhukkad/platform/resilience"
	"github.com/sony/gobreaker"
	"go.uber.org/zap"
)

// NotificationChannel defines the interface for sending notifications
type NotificationChannel interface {
	// Send sends a notification
	Send(ctx context.Context, notification *Notification) error

	// ChannelType returns the type of channel (sms, email, push, webhook)
	ChannelType() string
}

// Notification represents a notification to be sent
type Notification struct {
	ID          string
	To          string
	Subject     string
	Body        string
	Channel     string
	Metadata    map[string]string
	Priority    Priority
	ScheduledAt *time.Time
}

// Priority represents notification priority
type Priority int

const (
	PriorityLow Priority = iota
	PriorityNormal
	PriorityHigh
	PriorityCritical
)

// NotificationResult represents the result of a notification send
type NotificationResult struct {
	NotificationID string
	Success        bool
	Error          error
	ProviderID     string
	SentAt         time.Time
}

// Notifier manages multiple notification channels
type Notifier struct {
	channels map[string]NotificationChannel
	logger   *zap.Logger
}

// NewNotifier creates a new notifier
func NewNotifier(logger *zap.Logger) *Notifier {
	if logger == nil {
		logger = zap.L().Named("notifier")
	}
	return &Notifier{
		channels: make(map[string]NotificationChannel),
		logger:   logger,
	}
}

// AddChannel adds a notification channel
func (n *Notifier) AddChannel(channel NotificationChannel) {
	n.channels[channel.ChannelType()] = channel
	n.logger.Info("Notification channel added", zap.String("type", channel.ChannelType()))
}

// RemoveChannel removes a notification channel
func (n *Notifier) RemoveChannel(channelType string) {
	delete(n.channels, channelType)
}

// Send sends a notification using the appropriate channel
func (n *Notifier) Send(ctx context.Context, notification *Notification) (*NotificationResult, error) {
	channel, ok := n.channels[notification.Channel]
	if !ok {
		return nil, fmt.Errorf("no channel found for type: %s", notification.Channel)
	}

	err := channel.Send(ctx, notification)
	result := &NotificationResult{
		NotificationID: notification.ID,
		Success:        err == nil,
		Error:          err,
		SentAt:         time.Now(),
	}

	if err != nil {
		n.logger.Error("Notification send failed",
			zap.String("id", notification.ID),
			zap.String("channel", notification.Channel),
			zap.Error(err),
		)
	} else {
		n.logger.Info("Notification sent",
			zap.String("id", notification.ID),
			zap.String("channel", notification.Channel),
		)
	}

	return result, err
}

// SendMulti sends a notification through multiple channels
func (n *Notifier) SendMulti(ctx context.Context, notification *Notification, channels []string) []*NotificationResult {
	results := make([]*NotificationResult, 0, len(channels))

	for _, chType := range channels {
		// Create a copy for each channel
		notif := *notification
		notif.Channel = chType

		result, _ := n.Send(ctx, &notif)
		results = append(results, result)
	}

	return results
}

// TwilioConfig holds Twilio SMS configuration
type TwilioConfig struct {
	AccountSID          string
	AuthToken           string
	FromNumber          string
	MessagingServiceSID string
	BaseURL             string
}

// TwilioSmsSender sends SMS notifications via Twilio
type TwilioSmsSender struct {
	config TwilioConfig
	client *http.Client
	logger *zap.Logger
}

// NewTwilioSmsSender creates a new Twilio SMS sender
func NewTwilioSmsSender(config TwilioConfig, logger *zap.Logger) *TwilioSmsSender {
	if logger == nil {
		logger = zap.L().Named("notifier.twilio")
	}
	if config.BaseURL == "" {
		config.BaseURL = "https://api.twilio.com/2010-04-01"
	}

	return &TwilioSmsSender{
		config: config,
		client: &http.Client{Timeout: 30 * time.Second, Transport: platformhttp.GetSharedTransport()},
		logger: logger,
	}
}

// ChannelType returns the channel type
func (t *TwilioSmsSender) ChannelType() string {
	return "sms"
}

// Send sends an SMS notification
func (t *TwilioSmsSender) Send(ctx context.Context, notification *Notification) error {
	if notification.To == "" {
		return fmt.Errorf("recipient phone number is required")
	}

	if notification.Body == "" {
		return fmt.Errorf("message body is required")
	}

	// Build form data
	form := url.Values{}
	form.Set("To", notification.To)
	form.Set("Body", notification.Body)

	if t.config.FromNumber != "" {
		form.Set("From", t.config.FromNumber)
	}
	if t.config.MessagingServiceSID != "" {
		form.Set("MessagingServiceSid", t.config.MessagingServiceSID)
	}

	url := fmt.Sprintf("%s/Accounts/%s/Messages.json", t.config.BaseURL, t.config.AccountSID)
	req, err := http.NewRequestWithContext(ctx, "POST", url, strings.NewReader(form.Encode()))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.SetBasicAuth(t.config.AccountSID, t.config.AuthToken)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := t.client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return fmt.Errorf("twilio API error: status %d", resp.StatusCode)
	}

	t.logger.Info("SMS sent via Twilio",
		zap.String("to", notification.To),
		zap.String("notification_id", notification.ID),
	)
	return nil
}

// EmailConfig holds email configuration
type EmailConfig struct {
	SMTPHost  string
	SMTPPort  int
	Username  string
	Password  string
	FromEmail string
	FromName  string
	UseTLS    bool
}

// EmailSender sends email notifications
type EmailSender struct {
	config EmailConfig
	logger *zap.Logger
}

// NewEmailSender creates a new email sender
func NewEmailSender(config EmailConfig, logger *zap.Logger) *EmailSender {
	if logger == nil {
		logger = zap.L().Named("notifier.email")
	}
	return &EmailSender{
		config: config,
		logger: logger,
	}
}

// ChannelType returns the channel type
func (e *EmailSender) ChannelType() string {
	return "email"
}

// Send sends an email notification
func (e *EmailSender) Send(ctx context.Context, notification *Notification) error {
	// This is a simplified implementation
	// In production, use a proper email library like go-mail
	e.logger.Info("Email notification",
		zap.String("to", notification.To),
		zap.String("subject", notification.Subject),
		zap.String("notification_id", notification.ID),
	)
	return nil
}

// WebhookConfig holds webhook configuration
type WebhookConfig struct {
	URL                  string
	Method               string
	Headers              map[string]string
	Timeout              time.Duration
	RetryConfig          resilience.RetryConfig
	CircuitBreakerConfig resilience.CircuitBreakerConfig
}

// WebhookSender sends notifications via webhook
type WebhookSender struct {
	config WebhookConfig
	client *http.Client
	cb     *gobreaker.CircuitBreaker
	logger *zap.Logger
}

// NewWebhookSender creates a new webhook sender
func NewWebhookSender(config WebhookConfig, logger *zap.Logger) *WebhookSender {
	if logger == nil {
		logger = zap.L().Named("notifier.webhook")
	}
	if config.Method == "" {
		config.Method = "POST"
	}
	if config.Timeout == 0 {
		config.Timeout = 30 * time.Second
	}

	cb := resilience.NewCircuitBreaker(resilience.CircuitBreakerConfig{
		Name:         "webhook-" + config.URL,
		MaxRequests:  config.CircuitBreakerConfig.MaxRequests,
		Interval:     config.CircuitBreakerConfig.Interval,
		Timeout:      config.CircuitBreakerConfig.Timeout,
		FailureRatio: config.CircuitBreakerConfig.FailureRatio,
		MinRequests:  config.CircuitBreakerConfig.MinRequests,
	})

	return &WebhookSender{
		config: config,
		client: &http.Client{Timeout: config.Timeout, Transport: platformhttp.GetSharedTransport()},
		cb:     cb,
		logger: logger,
	}
}

// ChannelType returns the channel type
func (w *WebhookSender) ChannelType() string {
	return "webhook"
}

// Send sends a webhook notification
func (w *WebhookSender) Send(ctx context.Context, notification *Notification) error {
	body, err := json.Marshal(map[string]interface{}{
		"id":       notification.ID,
		"to":       notification.To,
		"subject":  notification.Subject,
		"body":     notification.Body,
		"metadata": notification.Metadata,
		"priority": notification.Priority,
	})
	if err != nil {
		return fmt.Errorf("failed to marshal payload: %w", err)
	}

	return resilience.Retry(ctx, w.config.RetryConfig, func() error {
		_, err := resilience.ExecuteWithCircuitBreaker(ctx, w.cb, func() (interface{}, error) {
			req, err := http.NewRequestWithContext(ctx, w.config.Method, w.config.URL, bytes.NewReader(body))
			if err != nil {
				return nil, err
			}

			for k, v := range w.config.Headers {
				req.Header.Set(k, v)
			}
			req.Header.Set("Content-Type", "application/json")

			resp, err := w.client.Do(req)
			if err != nil {
				return nil, err
			}
			defer resp.Body.Close()

			if resp.StatusCode >= 400 {
				return nil, fmt.Errorf("webhook returned status %d", resp.StatusCode)
			}

			w.logger.Info("Webhook notification sent",
				zap.String("url", w.config.URL),
				zap.String("notification_id", notification.ID),
			)
			return nil, nil
		})
		return err
	})
}

// ResilientNotificationChannel wraps a channel with circuit breaker and retry
type ResilientNotificationChannel struct {
	channel         NotificationChannel
	circuitBreaker  *gobreaker.CircuitBreaker
	retryConfig     resilience.RetryConfig
	fallbackChannel NotificationChannel
	logger          *zap.Logger
}

// ResilientNotificationChannelConfig holds configuration for resilient channel
type ResilientNotificationChannelConfig struct {
	Channel              NotificationChannel
	CircuitBreakerConfig resilience.CircuitBreakerConfig
	RetryConfig          resilience.RetryConfig
	FallbackChannel      NotificationChannel
	Logger               *zap.Logger
}

// NewResilientNotificationChannel creates a new resilient notification channel
func NewResilientNotificationChannel(config ResilientNotificationChannelConfig) *ResilientNotificationChannel {
	if config.Logger == nil {
		config.Logger = zap.L().Named("notifier.resilient")
	}

	cb := resilience.NewCircuitBreaker(config.CircuitBreakerConfig)

	return &ResilientNotificationChannel{
		channel:         config.Channel,
		circuitBreaker:  cb,
		retryConfig:     config.RetryConfig,
		fallbackChannel: config.FallbackChannel,
		logger:          config.Logger,
	}
}

// ChannelType returns the channel type
func (r *ResilientNotificationChannel) ChannelType() string {
	return "resilient-" + r.channel.ChannelType()
}

// Send sends a notification with resilience patterns
func (r *ResilientNotificationChannel) Send(ctx context.Context, notification *Notification) error {
	// Try primary channel with circuit breaker and retry
	err := resilience.Retry(ctx, r.retryConfig, func() error {
		_, err := resilience.ExecuteWithCircuitBreaker(ctx, r.circuitBreaker, func() (interface{}, error) {
			return nil, r.channel.Send(ctx, notification)
		})
		return err
	})

	if err == nil {
		return nil
	}

	// Try fallback channel if available
	if r.fallbackChannel != nil {
		r.logger.Warn("Primary channel failed, trying fallback",
			zap.String("primary", r.channel.ChannelType()),
			zap.String("fallback", r.fallbackChannel.ChannelType()),
			zap.Error(err),
		)

		fallbackErr := r.fallbackChannel.Send(ctx, notification)
		if fallbackErr == nil {
			return nil
		}

		r.logger.Error("Fallback channel also failed",
			zap.String("fallback", r.fallbackChannel.ChannelType()),
			zap.Error(fallbackErr),
		)
		return fmt.Errorf("both primary and fallback failed: primary=%w, fallback=%w", err, fallbackErr)
	}

	return err
}

// NotificationQueue provides a queue for notifications
type NotificationQueue struct {
	queue    chan *Notification
	workers  int
	notifier *Notifier
	logger   *zap.Logger
	stopCh   chan struct{}
	wg       sync.WaitGroup
}

// NewNotificationQueue creates a new notification queue
func NewNotificationQueue(notifier *Notifier, workers int, bufferSize int, logger *zap.Logger) *NotificationQueue {
	if logger == nil {
		logger = zap.L().Named("notifier.queue")
	}
	if workers <= 0 {
		workers = 5
	}
	if bufferSize <= 0 {
		bufferSize = 1000
	}

	return &NotificationQueue{
		queue:    make(chan *Notification, bufferSize),
		workers:  workers,
		notifier: notifier,
		logger:   logger,
		stopCh:   make(chan struct{}),
	}
}

// Start starts the queue workers
func (q *NotificationQueue) Start(ctx context.Context) {
	for i := 0; i < q.workers; i++ {
		q.wg.Add(1)
		go q.worker(ctx, i)
	}
	q.logger.Info("Notification queue started", zap.Int("workers", q.workers))
}

// Stop stops the queue workers
func (q *NotificationQueue) Stop() {
	close(q.stopCh)
	q.wg.Wait()
	q.logger.Info("Notification queue stopped")
}

// Enqueue adds a notification to the queue
func (q *NotificationQueue) Enqueue(notification *Notification) error {
	select {
	case q.queue <- notification:
		return nil
	case <-q.stopCh:
		return fmt.Errorf("queue is stopped")
	default:
		return fmt.Errorf("queue is full")
	}
}

func (q *NotificationQueue) worker(ctx context.Context, id int) {
	defer q.wg.Done()

	for {
		select {
		case <-ctx.Done():
			return
		case <-q.stopCh:
			return
		case notification := <-q.queue:
			if notification.ScheduledAt != nil && notification.ScheduledAt.After(time.Now()) {
				// Re-queue for later
				time.AfterFunc(time.Until(*notification.ScheduledAt), func() {
					q.Enqueue(notification)
				})
				continue
			}

			q.notifier.Send(ctx, notification)
		}
	}
}
