package events

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	"github.com/bhukkad/notification/internal/domain"
	"github.com/segmentio/kafka-go"
)

type EventPublisher struct {
	writer *kafka.Writer
	topic  string
}

func NewEventPublisher(brokers []string, topic string) *EventPublisher {
	writer := &kafka.Writer{
		Addr:         kafka.TCP(brokers...),
		Topic:        topic,
		Balancer:     &kafka.LeastBytes{},
		BatchSize:    100,
		BatchTimeout: 10,
		Async:        false,
	}

	return &EventPublisher{
		writer: writer,
		topic:  topic,
	}
}

func (p *EventPublisher) PublishNotificationSent(ctx context.Context, notification *domain.Notification) error {
	event := NotificationSentEvent{
		EventType:    "notification.sent",
		NotificationID: notification.ID.String(),
		Type:         notification.Type,
		Channel:      string(notification.Channel),
		RecipientID:  notification.Recipient.ID,
		Timestamp:    notification.UpdatedAt.Format(time.RFC3339),
	}

	return p.publish(ctx, event)
}

func (p *EventPublisher) PublishNotificationFailed(ctx context.Context, notification *domain.Notification, errorMsg string) error {
	event := NotificationFailedEvent{
		EventType:      "notification.failed",
		NotificationID: notification.ID.String(),
		Type:           notification.Type,
		Channel:        string(notification.Channel),
		RecipientID:    notification.Recipient.ID,
		ErrorMessage:   errorMsg,
		Timestamp:      notification.UpdatedAt.Format(time.RFC3339),
	}

	return p.publish(ctx, event)
}

func (p *EventPublisher) PublishNotificationDelivered(ctx context.Context, notification *domain.Notification) error {
	event := NotificationDeliveredEvent{
		EventType:       "notification.delivered",
		NotificationID:  notification.ID.String(),
		Type:            notification.Type,
		Channel:         string(notification.Channel),
		RecipientID:     notification.Recipient.ID,
		Timestamp:       notification.UpdatedAt.Format(time.RFC3339),
	}

	return p.publish(ctx, event)
}

func (p *EventPublisher) publish(ctx context.Context, event interface{}) error {
	data, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("failed to marshal event: %w", err)
	}

	msg := kafka.Message{
		Value: data,
	}

	if err := p.writer.WriteMessages(ctx, msg); err != nil {
		slog.Error("failed to publish event", "error", err, "topic", p.topic)
		return fmt.Errorf("failed to publish event: %w", err)
	}

	return nil
}

func (p *EventPublisher) Close() error {
	return p.writer.Close()
}

type NotificationSentEvent struct {
	EventType       string `json:"event_type"`
	NotificationID  string `json:"notification_id"`
	Type            string `json:"type"`
	Channel         string `json:"channel"`
	RecipientID     string `json:"recipient_id"`
	Timestamp       string `json:"timestamp"`
}

type NotificationFailedEvent struct {
	EventType       string `json:"event_type"`
	NotificationID  string `json:"notification_id"`
	Type            string `json:"type"`
	Channel         string `json:"channel"`
	RecipientID     string `json:"recipient_id"`
	ErrorMessage    string `json:"error_message"`
	Timestamp       string `json:"timestamp"`
}

type NotificationDeliveredEvent struct {
	EventType       string `json:"event_type"`
	NotificationID  string `json:"notification_id"`
	Type            string `json:"type"`
	Channel         string `json:"channel"`
	RecipientID     string `json:"recipient_id"`
	Timestamp       string `json:"timestamp"`
}