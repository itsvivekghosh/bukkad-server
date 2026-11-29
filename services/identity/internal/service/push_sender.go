package service

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// HTTPPushSender sends push notifications via FCM (HTTP v1) or a generic webhook.
type HTTPPushSender struct {
	endpoint string
	apiKey   string
	client   *http.Client
}

// NewHTTPPushSender creates an HTTPPushSender.
func NewHTTPPushSender(endpoint, apiKey string) *HTTPPushSender {
	return &HTTPPushSender{
		endpoint: endpoint,
		apiKey:   apiKey,
		client:   &http.Client{Timeout: 10 * time.Second},
	}
}

// Send sends a push notification to a device token via HTTP.
func (s *HTTPPushSender) Send(ctx context.Context, token string, payload NotificationPayload) error {
	if s.endpoint == "" {
		return nil // no endpoint configured; skip
	}
	body := map[string]interface{}{
		"to": token,
		"notification": map[string]string{
			"title": payload.Title,
			"body":  payload.Body,
		},
	}
	data, _ := json.Marshal(body)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.endpoint, bytes.NewReader(data))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	if s.apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+s.apiKey)
	}
	resp, err := s.client.Do(req)
	if err != nil {
		return fmt.Errorf("push send failed: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return fmt.Errorf("push provider returned status %d", resp.StatusCode)
	}
	return nil
}