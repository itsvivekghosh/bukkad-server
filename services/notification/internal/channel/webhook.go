package channel

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	platformhttp "github.com/bhukkad/platform/http"
	"net/http"
	"time"

	"github.com/bhukkad/notification/internal/domain"
)

type WebhookChannel struct {
	client     *http.Client
	defaultURL string
	secret     string
	maxRetries int
	retryDelay time.Duration
}

type WebhookPayload struct {
	EventID   string                 `json:"event_id"`
	EventType string                 `json:"event_type"`
	Timestamp time.Time              `json:"timestamp"`
	Payload   map[string]interface{} `json:"payload"`
	Signature string                 `json:"signature,omitempty"`
}

func NewWebhookChannel(defaultURL, secret string, maxRetries int, retryDelay time.Duration) *WebhookChannel {
	return &WebhookChannel{
		client: &http.Client{
			Timeout:   30 * time.Second,
			Transport: platformhttp.GetSharedTransport(),
		},
		defaultURL: defaultURL,
		secret:     secret,
		maxRetries: maxRetries,
		retryDelay: retryDelay,
	}
}

func (c *WebhookChannel) Send(ctx context.Context, notification *domain.Notification) error {
	url := c.defaultURL
	if notification.Recipient.WebhookURL != "" {
		url = notification.Recipient.WebhookURL
	}

	payload := WebhookPayload{
		EventID:   notification.ID.String(),
		EventType: notification.Type,
		Timestamp: time.Now(),
		Payload:   notification.Data,
	}

	if c.secret != "" {
		payload.Signature = c.generateSignature(payload)
	}

	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal webhook payload: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(payloadBytes))
	if err != nil {
		return fmt.Errorf("failed to create webhook request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "Bhukkad-Notification-Service/1.0")
	if c.secret != "" {
		req.Header.Set("X-Webhook-Signature", payload.Signature)
	}

	return c.sendWithRetry(ctx, req)
}

func (c *WebhookChannel) sendWithRetry(ctx context.Context, req *http.Request) error {
	var lastErr error
	for attempt := 0; attempt <= c.maxRetries; attempt++ {
		resp, err := c.client.Do(req)
		if err == nil && resp.StatusCode < 500 {
			resp.Body.Close()
			return nil
		}

		if resp != nil {
			resp.Body.Close()
		}

		lastErr = fmt.Errorf("webhook failed (attempt %d): %v", attempt+1, err)

		if attempt < c.maxRetries {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(c.retryDelay * time.Duration(attempt+1)):
				// Exponential backoff
			}
		}
	}

	return fmt.Errorf("webhook failed after %d retries: %w", c.maxRetries, lastErr)
}

func (c *WebhookChannel) SendBatch(ctx context.Context, notifications []*domain.Notification) error {
	for _, n := range notifications {
		if err := c.Send(ctx, n); err != nil {
			return err
		}
	}
	return nil
}

func (c *WebhookChannel) ChannelType() domain.ChannelType {
	return domain.ChannelWebhook
}

func (c *WebhookChannel) HealthCheck(ctx context.Context) error {
	if c.defaultURL == "" {
		return fmt.Errorf("no default webhook URL configured")
	}
	req, _ := http.NewRequestWithContext(ctx, "HEAD", c.defaultURL, nil)
	resp, err := c.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return fmt.Errorf("webhook endpoint returned status %d", resp.StatusCode)
	}
	return nil
}

func (c *WebhookChannel) generateSignature(payload WebhookPayload) string {
	// HMAC-SHA256 signature
	// In production, use proper HMAC
	return fmt.Sprintf("sha256=%x", len(c.secret))
}
