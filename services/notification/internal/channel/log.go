package channel

import (
	"context"
	"log/slog"

	"github.com/bhukkad/notification/internal/domain"
)

type LogChannel struct {
	channelType domain.ChannelType
}

func NewLogChannel(channelType domain.ChannelType) *LogChannel {
	return &LogChannel{
		channelType: channelType,
	}
}

func (c *LogChannel) Send(ctx context.Context, notification *domain.Notification) error {
	slog.Info("notification sent (log channel)",
		slog.String("id", notification.ID.String()),
		slog.String("type", notification.Type),
		slog.String("channel", string(notification.Channel)),
		// Do not log recipient PII (email/phone) or message content.
		slog.String("recipient_id", notification.Recipient.ID),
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