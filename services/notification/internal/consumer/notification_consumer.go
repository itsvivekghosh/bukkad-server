package consumer

import (
	"context"
	"encoding/json"
	"log/slog"
	"sync"

	"github.com/bhukkad/notification/internal/domain"
	"github.com/bhukkad/notification/internal/service"
	"github.com/segmentio/kafka-go"
)

type NotificationConsumer struct {
	readers     []*kafka.Reader
	service     *service.NotificationService
	concurrency int
}

func NewNotificationConsumer(brokers []string, topic, groupID string, svc *service.NotificationService, concurrency int) *NotificationConsumer {
	if concurrency < 1 {
		concurrency = 1
	}
	readers := make([]*kafka.Reader, concurrency)
	for i := 0; i < concurrency; i++ {
		readers[i] = kafka.NewReader(kafka.ReaderConfig{
			Brokers:        brokers,
			Topic:          topic,
			GroupID:        groupID,
			MinBytes:       10e3, // 10KB
			MaxBytes:       10e6, // 10MB
			CommitInterval: 0,    // Manual commit
		})
	}

	return &NotificationConsumer{
		readers:     readers,
		service:     svc,
		concurrency: concurrency,
	}
}

func (c *NotificationConsumer) Start(ctx context.Context) error {
	slog.Info("starting notification consumer", "topic", c.readers[0].Config().Topic, "concurrency", c.concurrency)

	var wg sync.WaitGroup
	for i := 0; i < c.concurrency; i++ {
		wg.Add(1)
		go func(reader *kafka.Reader) {
			defer wg.Done()
			for {
				select {
				case <-ctx.Done():
					return
				default:
					msg, err := reader.FetchMessage(ctx)
					if err != nil {
						if ctx.Err() != nil {
							return
						}
						slog.Error("failed to fetch message", "error", err)
						continue
					}

					var req domain.SendNotificationRequest
					if err := json.Unmarshal(msg.Value, &req); err != nil {
						slog.Error("failed to unmarshal notification", "error", err, "key", string(msg.Key))
						if err := reader.CommitMessages(ctx, msg); err != nil {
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

					if err := reader.CommitMessages(ctx, msg); err != nil {
						slog.Error("failed to commit message", "error", err)
					}
				}
			}
		}(c.readers[i])
	}
	wg.Wait()
	return nil
}

func (c *NotificationConsumer) Close() error {
	var firstErr error
	for _, r := range c.readers {
		if err := r.Close(); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	return firstErr
}
