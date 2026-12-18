package consumer

import (
	"context"
	"encoding/json"
	"log/slog"

	"github.com/bhukkad/notification/internal/domain"
	"github.com/bhukkad/notification/internal/service"
	"github.com/segmentio/kafka-go"
)

type NotificationConsumer struct {
	reader  *kafka.Reader
	service *service.NotificationService
}

func NewNotificationConsumer(brokers []string, topic, groupID string, svc *service.NotificationService) *NotificationConsumer {
	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers:        brokers,
		Topic:          topic,
		GroupID:        groupID,
		MinBytes:       10e3, // 10KB
		MaxBytes:       10e6, // 10MB
		CommitInterval: 0,    // Manual commit
	})

	return &NotificationConsumer{
		reader:  reader,
		service: svc,
	}
}

func (c *NotificationConsumer) Start(ctx context.Context) error {
	slog.Info("starting notification consumer", "topic", c.reader.Config().Topic)

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
			msg, err := c.reader.FetchMessage(ctx)
			if err != nil {
				if ctx.Err() != nil {
					return ctx.Err()
				}
				slog.Error("failed to fetch message", "error", err)
				continue
			}

			var req domain.SendNotificationRequest
			if err := json.Unmarshal(msg.Value, &req); err != nil {
				slog.Error("failed to unmarshal notification", "error", err, "key", string(msg.Key))
				if err := c.reader.CommitMessages(ctx, msg); err != nil {
					slog.Error("failed to commit message", "error", err)
				}
				continue
			}

			_, err = c.service.Send(ctx, &req)
			if err != nil {
				slog.Error("failed to send notification", "error", err)
				// Don't commit - let it retry
				continue
			}

			if err := c.reader.CommitMessages(ctx, msg); err != nil {
				slog.Error("failed to commit message", "error", err)
			}
		}
	}
}

func (c *NotificationConsumer) Close() error {
	return c.reader.Close()
}