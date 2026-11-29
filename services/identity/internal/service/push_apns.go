package service

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// APNsPushSender sends push notifications via Apple Push Notification service (HTTP/2).
type APNsPushSender struct {
	endpoint string
	authKey  string
	topic    string
	client   *http.Client
}

// NewAPNsPushSender creates an APNsPushSender.
func NewAPNsPushSender(endpoint, authKey, topic string) *APNsPushSender {
	tr := &http.Transport{
		TLSClientConfig: &tls.Config{MinVersion: tls.VersionTLS12},
	}
	return &APNsPushSender{
		endpoint: endpoint,
		authKey:  authKey,
		topic:    topic,
		client:   &http.Client{Transport: tr, Timeout: 10 * time.Second},
	}
}

// Send sends a push notification to a device token via APNs.
func (s *APNsPushSender) Send(ctx context.Context, token string, payload NotificationPayload) error {
	if s.endpoint == "" {
		return nil // no endpoint configured; skip
	}
	body := map[string]interface{}{
		"aps": map[string]interface{}{
			"alert": map[string]string{
				"title": payload.Title,
				"body":  payload.Body,
			},
			"sound": "default",
		},
	}
	data, _ := json.Marshal(body)
	url := fmt.Sprintf("%s/3/device/%s", s.endpoint, token)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(data))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	if s.authKey != "" {
		req.Header.Set("Authorization", "Bearer "+s.authKey)
	}
	if s.topic != "" {
		req.Header.Set("apns-topic", s.topic)
	}
	resp, err := s.client.Do(req)
	if err != nil {
		return fmt.Errorf("apns send failed: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return fmt.Errorf("apns returned status %d", resp.StatusCode)
	}
	return nil
}