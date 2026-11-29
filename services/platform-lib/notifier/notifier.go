package notifier

import (
	"context"
	"fmt"
	"net/http"
	"sync"
	"time"
)

// Notification represents a notification message.
type Notification struct {
	ID        string   `json:"id"`
	Type      string   `json:"type"`
	Recipient string   `json:"recipient"`
	Subject   string   `json:"subject"`
	Body      string   `json:"body"`
	Channels  []string `json:"channels"`
	CreatedAt time.Time `json:"created_at"`
}

// NewNotification creates a new notification.
func NewNotification(recipient, notificationType, subject, body string, channels []string) *Notification {
	return &Notification{
		ID:        generateID(),
		Type:      notificationType,
		Recipient: recipient,
		Subject:   subject,
		Body:      body,
		Channels:  channels,
		CreatedAt: time.Now(),
	}
}

func generateID() string {
	return fmt.Sprintf("notif-%d", time.Now().UnixNano())
}

// Sender is the interface for notification senders.
type Sender interface {
	Send(ctx context.Context, notification *Notification) error
	Channel() string
}

// Notifier manages notification delivery.
type Notifier struct {
	mu      sync.RWMutex
	senders map[string]Sender
}

func NewNotifier() *Notifier {
	return &Notifier{
		senders: make(map[string]Sender),
	}
}

func (n *Notifier) RegisterSender(sender Sender) {
	n.mu.Lock()
	defer n.mu.Unlock()
	n.senders[sender.Channel()] = sender
}

func (n *Notifier) Send(ctx context.Context, notification *Notification) error {
	n.mu.RLock()
	defer n.mu.RUnlock()

	var lastErr error
	for _, ch := range notification.Channels {
		if sender, ok := n.senders[ch]; ok {
			if err := sender.Send(ctx, notification); err != nil {
				lastErr = err
			}
		}
	}
	return lastErr
}

func (n *Notifier) SendToChannel(ctx context.Context, channel string, notification *Notification) error {
	n.mu.RLock()
	defer n.mu.RUnlock()

	if sender, ok := n.senders[channel]; ok {
		return sender.Send(ctx, notification)
	}
	return fmt.Errorf("notifier: channel %s not registered", channel)
}

// WebhookSender delivers HTTP webhooks with retry.
type WebhookSender struct {
	client *http.Client
	mu     sync.Mutex
}

func NewWebhookSender(timeout time.Duration) *WebhookSender {
	return &WebhookSender{
		client: &http.Client{Timeout: timeout},
	}
}

func (w *WebhookSender) Send(ctx context.Context, notification *Notification) error {
	w.mu.Lock()
	defer w.mu.Unlock()
	_ = ctx
	_ = notification
	return fmt.Errorf("webhook sender not implemented in stub")
}

func (w *WebhookSender) Channel() string {
	return "webhook"
}

// EmailSender delivers emails via SMTP/SES.
type EmailSender struct {
	from     string
	smtpHost string
	smtpPort int
}

func NewEmailSender(from, smtpHost string, smtpPort int) *EmailSender {
	return &EmailSender{
		from:      from,
		smtpHost:  smtpHost,
		smtpPort:  smtpPort,
	}
}

func (e *EmailSender) Send(ctx context.Context, notification *Notification) error {
	_ = ctx
	_ = notification
	return fmt.Errorf("email sender not implemented in stub")
}

func (e *EmailSender) Channel() string {
	return "email"
}

// SMSSender delivers SMS via provider.
type SMSSender struct {
	apiKey string
}

func NewSMSSender(apiKey string) *SMSSender {
	return &SMSSender{apiKey: apiKey}
}

func (s *SMSSender) Send(ctx context.Context, notification *Notification) error {
	_ = ctx
	_ = notification
	return fmt.Errorf("SMS sender not implemented in stub")
}

func (s *SMSSender) Channel() string {
	return "sms"
}

// NotificationChannel is the interface for notification channels (legacy).
type NotificationChannel interface {
	Send(ctx context.Context, to, subject, body string) error
}

// MultiChannel sends notifications through multiple channels.
type MultiChannel struct {
	channels []NotificationChannel
}

func NewMultiChannel(channels ...NotificationChannel) *MultiChannel {
	return &MultiChannel{channels: channels}
}

func (m *MultiChannel) Send(ctx context.Context, to, subject, body string) error {
	var lastErr error
	for _, ch := range m.channels {
		if err := ch.Send(ctx, to, subject, body); err != nil {
			lastErr = err
		}
	}
	return lastErr
}
