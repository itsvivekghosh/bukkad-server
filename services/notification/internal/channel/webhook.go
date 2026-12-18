package channel

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/bhukkad/notification/internal/domain"
)

type WebhookChannel struct {
	url        string
	secret     string
	maxRetries int
	retryDelay time.Duration
	client     *http.Client
	channelType domain.ChannelType
}

func NewWebhookChannel(url, secret string, maxRetries int, retryDelay time.Duration) *WebhookChannel {
	return &WebhookChannel{
		url:          url,
		secret:       secret,
		maxRetries:   maxRetries,
		retryDelay:   retryDelay,
		client:       &http.Client{Timeout: 10 * time.Second},
		channelType:  domain.ChannelWebhook,
	}
}

func (c *WebhookChannel) Send(ctx context.Context, notification *domain.Notification) error {
	if notification.Recipient.WebhookURL == "" && c.url == "" {
		return fmt.Errorf("webhook URL is required")
	}

	url := notification.Recipient.WebhookURL
	if url == "" {
		url = c.url
	}

	payload := map[string]interface{}{
		"id":        notification.ID.String(),
		"type":      notification.Type,
		"channel":   notification.Channel,
		"subject":   notification.Subject,
		"body":      notification.Body,
		"data":      notification.Data,
		"recipient": notification.Recipient,
		"timestamp": notification.CreatedAt,
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal webhook payload: %w", err)
	}

	var lastErr error
	for attempt := 0; attempt <= c.maxRetries; attempt++ {
		req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(body))
		if err != nil {
			return fmt.Errorf("failed to create webhook request: %w", err)
		}

		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("User-Agent", "bhukkad-notification-service")

		if c.secret != "" {
			signature := c.signPayload(body)
			req.Header.Set("X-Signature", signature)
		}

		resp, err := c.client.Do(req)
		if err != nil {
			lastErr = fmt.Errorf("failed to send webhook request: %w", err)
		} else {
			resp.Body.Close()
			if resp.StatusCode < http.StatusBadRequest {
				return nil
			}
			lastErr = fmt.Errorf("webhook error: status=%d", resp.StatusCode)
		}

		if attempt < c.maxRetries {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(c.retryDelay):
			}
		}
	}

	return fmt.Errorf("webhook delivery failed after %d retries: %w", c.maxRetries, lastErr)
}

func (c *WebhookChannel) signPayload(payload []byte) string {
	mac := hmac.New(sha256.New, []byte(c.secret))
	mac.Write(payload)
	return hex.EncodeToString(mac.Sum(nil))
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
	return c.channelType
}

func (c *WebhookChannel) HealthCheck(ctx context.Context) error {
	// Simple health check - verify URL is reachable
	req, err := http.NewRequestWithContext(ctx, "HEAD", c.url, nil)
	if err != nil {
		return fmt.Errorf("failed to create health check request: %w", err)
	}
	resp, err := c.client.Do(req)
	if err != nil {
		return fmt.Errorf("webhook health check failed: %w", err)
	}
	resp.Body.Close()
	return nil
}