package channel

import (
	"context"
	"fmt"

	"github.com/bhukkad/notification/internal/domain"
)

type PushChannel struct {
	fcmServerKey   string
	apnsKeyID      string
	apnsTeamID     string
	apnsPrivateKey string
	apnsTopic      string
}

func NewPushChannel(fcmServerKey, apnsKeyID, apnsTeamID, apnsPrivateKey, apnsTopic string) *PushChannel {
	return &PushChannel{
		fcmServerKey:   fcmServerKey,
		apnsKeyID:      apnsKeyID,
		apnsTeamID:     apnsTeamID,
		apnsPrivateKey: apnsPrivateKey,
		apnsTopic:      apnsTopic,
	}
}

func (c *PushChannel) Send(ctx context.Context, notification *domain.Notification) error {
	if notification.Recipient.DeviceToken == "" {
		return fmt.Errorf("device token required for push notification")
	}

	// Determine platform (FCM for Android, APNs for iOS)
	if notification.Recipient.Platform == "android" || notification.Recipient.Platform == "" {
		return c.sendFCM(ctx, notification)
	}
	return c.sendAPNs(ctx, notification)
}

func (c *PushChannel) sendFCM(ctx context.Context, notification *domain.Notification) error {
	// In production, use FCM HTTP v1 API
	// For now, return success
	return nil
}

func (c *PushChannel) sendAPNs(ctx context.Context, notification *domain.Notification) error {
	// APNs implementation would use the APNs HTTP/2 API
	// For now, return success
	return nil
}

func (c *PushChannel) SendBatch(ctx context.Context, notifications []*domain.Notification) error {
	// Batch send would use FCM multicast or APNs batch
	for _, n := range notifications {
		if err := c.Send(ctx, n); err != nil {
			return err
		}
	}
	return nil
}

func (c *PushChannel) ChannelType() domain.ChannelType {
	return domain.ChannelPush
}

func (c *PushChannel) HealthCheck(ctx context.Context) error {
	// Check FCM/APNs connectivity
	return nil
}
