package channel

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/bhukkad/notification/internal/domain"
)

type PushChannel struct {
	fcmServerKey string
	apnsKeyID    string
	apnsTeamID   string
	apnsPrivateKey string
	apnsTopic    string
	client       *http.Client
	channelType  domain.ChannelType
}

func NewPushChannel(fcmServerKey, apnsKeyID, apnsTeamID, apnsPrivateKey, apnsTopic string) *PushChannel {
	return &PushChannel{
		fcmServerKey:   fcmServerKey,
		apnsKeyID:      apnsKeyID,
		apnsTeamID:     apnsTeamID,
		apnsPrivateKey: apnsPrivateKey,
		apnsTopic:      apnsTopic,
		client:         &http.Client{},
		channelType:    domain.ChannelPush,
	}
}

func (c *PushChannel) Send(ctx context.Context, notification *domain.Notification) error {
	if notification.Recipient.DeviceToken == "" {
		return fmt.Errorf("recipient device token is required")
	}

	switch notification.Recipient.Platform {
	case "android", "Android":
		return c.sendFCM(ctx, notification)
	case "ios", "iOS":
		return c.sendAPNS(ctx, notification)
	case "web", "Web":
		return c.sendWebPush(ctx, notification)
	default:
		return c.sendFCM(ctx, notification)
	}
}

func (c *PushChannel) sendFCM(ctx context.Context, notification *domain.Notification) error {
	if c.fcmServerKey == "" {
		return fmt.Errorf("FCM server key not configured")
	}

	payload := map[string]interface{}{
		"to": notification.Recipient.DeviceToken,
		"notification": map[string]string{
			"title": notification.Subject,
			"body":  notification.Body,
		},
		"data": notification.Data,
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal FCM payload: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", "https://fcm.googleapis.com/fcm/send", bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("failed to create FCM request: %w", err)
	}

	req.Header.Set("Authorization", "key="+c.fcmServerKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send FCM request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= http.StatusBadRequest {
		return fmt.Errorf("FCM error: status=%d", resp.StatusCode)
	}

	return nil
}

func (c *PushChannel) sendAPNS(ctx context.Context, notification *domain.Notification) error {
	// APNS implementation would require JWT token generation with the private key
	// This is a simplified version - in production you'd use a proper APNS library
	return fmt.Errorf("APNS not fully implemented")
}

func (c *PushChannel) sendWebPush(ctx context.Context, notification *domain.Notification) error {
	// Web Push implementation would require VAPID keys
	return fmt.Errorf("Web Push not fully implemented")
}

func (c *PushChannel) SendBatch(ctx context.Context, notifications []*domain.Notification) error {
	for _, n := range notifications {
		if err := c.Send(ctx, n); err != nil {
			return err
		}
	}
	return nil
}

func (c *PushChannel) ChannelType() domain.ChannelType {
	return c.channelType
}

func (c *PushChannel) HealthCheck(ctx context.Context) error {
	// Health check for push channels
	return nil
}