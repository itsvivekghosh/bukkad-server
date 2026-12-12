package channel

import (
	"context"
	"log/slog"

	"github.com/bhukkad/notification/internal/domain"
)

// LogChannel is a fallback channel used when no real provider (SendGrid,
// FCM, Twilio, webhook) is configured in the environment. It persists the
// notification via the normal service flow and logs the would-be delivery
// instead of failing with "channel not registered" (500). Production
// deployments must configure a real provider per channel.
type LogChannel struct {
	channelType domain.ChannelType
}

func NewLogChannel(channelType domain.ChannelType) *LogChannel {
	return &LogChannel{channelType: channelType}
}

func (c *LogChannel) Send(ctx context.Context, notification *domain.Notification) error {
	slog.Warn("notification delivered via log fallback channel (no provider configured)",
		"channel", string(c.channelType),
		"notification_id", notification.ID.String(),
		"type", notification.Type,
		"recipient", notification.Recipient.ID,
		"subject", notification.Subject,
	)
	return nil
}

func (c *LogChannel) SendBatch(ctx context.Context, notifications []*domain.Notification) error {
	for _, n := range notifications {
		if err := c.Send(ctx, n); err != nil {
			return err
		}
	}
	return nil
}

func (c *LogChannel) ChannelType() domain.ChannelType {
	return c.channelType
}

func (c *LogChannel) HealthCheck(ctx context.Context) error {
	return nil
}
