package consumer

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	"github.com/bhukkad/notification/internal/domain"
	"github.com/google/uuid"
	"github.com/segmentio/kafka-go"
)

// NotificationSender interface for sending notifications
type NotificationSender interface {
	Send(ctx context.Context, notification *domain.Notification) error
	SendBatch(ctx context.Context, notifications []*domain.Notification) error
	GetChannel(channelType domain.ChannelType) (domain.Channel, bool)
	Get(ctx context.Context, id uuid.UUID) (*domain.Notification, error)
}

// OutboxRepository interface for outbox operations
type OutboxRepository interface {
	GetPendingEvents(ctx context.Context, limit int) ([]*OutboxEvent, error)
	MarkProcessed(ctx context.Context, id uuid.UUID) error
	MarkFailed(ctx context.Context, id uuid.UUID, errMsg string) error
}

type OutboxEvent struct {
	ID            uuid.UUID
	AggregateID   string
	AggregateType string
	EventType     string
	Payload       []byte
	CreatedAt     time.Time
	ProcessedAt   *time.Time
	RetryCount    int
	LastError     string
}

type NotificationConsumer struct {
	reader       *kafka.Reader
	sender       NotificationSender
	outboxRepo   OutboxRepository
	handlerFuncs map[string]func(context.Context, []byte) error
}

type NotificationEvent struct {
	EventType string                 `json:"event_type"`
	Payload   map[string]interface{} `json:"payload"`
	Timestamp time.Time              `json:"timestamp"`
}

func NewNotificationConsumer(
	brokers []string,
	groupID string,
	topics []string,
	sender NotificationSender,
	outboxRepo OutboxRepository,
) *NotificationConsumer {
	// Use the first topic for the reader; in production, you might want multiple readers
	topic := topics[0]
	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers:  brokers,
		GroupID:  groupID,
		Topic:    topic,
		MinBytes: 1,
		MaxBytes: 10e6,
	})

	c := &NotificationConsumer{
		reader:     reader,
		sender:     sender,
		outboxRepo: outboxRepo,
	}

	c.registerHandlers()
	return c
}

func (c *NotificationConsumer) registerHandlers() {
	c.handlerFuncs = map[string]func(context.Context, []byte) error{
		"notification.send":    c.handleSendNotification,
		"notification.batch":   c.handleBatchNotification,
		"notification.retry":   c.handleRetryNotification,
	}
}

func (c *NotificationConsumer) Start(ctx context.Context) error {
	slog.Info("Starting notification consumer", "topic", c.reader.Config().Topic)

	go func() {
		for {
			select {
			case <-ctx.Done():
				slog.Info("Notification consumer stopping")
				return
			default:
				msg, err := c.reader.FetchMessage(ctx)
				if err != nil {
					if ctx.Err() != nil {
						return
					}
					slog.Error("Failed to fetch message", "error", err)
					continue
				}

				if err := c.processMessage(ctx, msg); err != nil {
					slog.Error("Failed to process message", "error", err)
					// Commit anyway to avoid blocking, or implement retry logic
				}

				if err := c.reader.CommitMessages(ctx, msg); err != nil {
					slog.Error("Failed to commit message", "error", err)
				}
			}
		}
	}()

	return nil
}

func (c *NotificationConsumer) processMessage(ctx context.Context, msg kafka.Message) error {
	var event NotificationEvent
	if err := json.Unmarshal(msg.Value, &event); err != nil {
		return fmt.Errorf("failed to unmarshal event: %w", err)
	}

	handler, ok := c.handlerFuncs[event.EventType]
	if !ok {
		slog.Warn("No handler for event type", "event_type", event.EventType)
		return nil
	}

	return handler(ctx, msg.Value)
}

func (c *NotificationConsumer) handleSendNotification(ctx context.Context, data []byte) error {
	var event struct {
		EventType string                 `json:"event_type"`
		Payload   SendNotificationPayload `json:"payload"`
		Timestamp time.Time              `json:"timestamp"`
	}

	if err := json.Unmarshal(data, &event); err != nil {
		return fmt.Errorf("failed to unmarshal send event: %w", err)
	}

	notification := &domain.Notification{
		ID:        uuid.New(),
		Type:      event.Payload.Type,
		Channel:   domain.ChannelType(event.Payload.Channel),
		Subject:   event.Payload.Subject,
		Body:      event.Payload.Body,
		Template:  event.Payload.Template,
		Data:      event.Payload.Data,
		Recipient: event.Payload.Recipient,
		Status:    domain.StatusPending,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	return c.sender.Send(ctx, notification)
}

func (c *NotificationConsumer) handleBatchNotification(ctx context.Context, data []byte) error {
	var event struct {
		EventType string                     `json:"event_type"`
		Payload   []SendNotificationPayload  `json:"payload"`
		Timestamp time.Time                  `json:"timestamp"`
	}

	if err := json.Unmarshal(data, &event); err != nil {
		return fmt.Errorf("failed to unmarshal batch event: %w", err)
	}

	notifications := make([]*domain.Notification, len(event.Payload))
	for i, p := range event.Payload {
		notifications[i] = &domain.Notification{
			ID:        uuid.New(),
			Type:      p.Type,
			Channel:   domain.ChannelType(p.Channel),
			Subject:   p.Subject,
			Body:      p.Body,
			Template:  p.Template,
			Data:      p.Data,
			Recipient: p.Recipient,
			Status:    domain.StatusPending,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		}
	}

	return c.sender.SendBatch(ctx, notifications)
}

func (c *NotificationConsumer) handleRetryNotification(ctx context.Context, data []byte) error {
	var event struct {
		EventType string `json:"event_type"`
		Payload   struct {
			NotificationID string `json:"notification_id"`
		} `json:"payload"`
		Timestamp time.Time `json:"timestamp"`
	}

	if err := json.Unmarshal(data, &event); err != nil {
		return fmt.Errorf("failed to unmarshal retry event: %w", err)
	}

	id, err := uuid.Parse(event.Payload.NotificationID)
	if err != nil {
		return fmt.Errorf("invalid notification ID: %w", err)
	}

	notification, err := c.sender.Get(ctx, id)
	if err != nil {
		return fmt.Errorf("failed to get notification: %w", err)
	}

	if notification.Status != domain.StatusFailed {
		slog.Info("Notification not in failed state, skipping retry", "id", id)
		return nil
	}

	notification.Status = domain.StatusPending
	notification.ErrorMsg = ""
	notification.UpdatedAt = time.Now()

	// We need to re-send, but the service Send method creates a new record
	// So we just call Send with the same data
	newNotification := &domain.Notification{
		ID:        uuid.New(),
		Type:      notification.Type,
		Channel:   notification.Channel,
		Subject:   notification.Subject,
		Body:      notification.Body,
		Template:  notification.Template,
		Data:      notification.Data,
		Recipient: notification.Recipient,
		Status:    domain.StatusPending,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	return c.sender.Send(ctx, newNotification)
}

type SendNotificationPayload struct {
	Type      string                 `json:"type"`
	Channel   string                 `json:"channel"`
	Subject   string                 `json:"subject"`
	Body      string                 `json:"body"`
	Template  string                 `json:"template,omitempty"`
	Data      map[string]interface{} `json:"data,omitempty"`
	Recipient domain.Recipient       `json:"recipient"`
}

func (c *NotificationConsumer) Close() error {
	return c.reader.Close()
}

// OutboxProcessor processes outbox events for notifications
type OutboxProcessor struct {
	outboxRepo   OutboxRepository
	sender       NotificationSender
	pollInterval time.Duration
}

func NewOutboxProcessor(
	outboxRepo OutboxRepository,
	sender NotificationSender,
	pollInterval time.Duration,
) *OutboxProcessor {
	return &OutboxProcessor{
		outboxRepo:  outboxRepo,
		sender:      sender,
		pollInterval: pollInterval,
	}
}

func (p *OutboxProcessor) Start(ctx context.Context) error {
	slog.Info("Starting outbox processor for notifications")
	ticker := time.NewTicker(p.pollInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			slog.Info("Outbox processor stopping")
			return ctx.Err()
		case <-ticker.C:
			if err := p.processOutbox(ctx); err != nil {
				slog.Error("Failed to process outbox", "error", err)
			}
		}
	}
}

func (p *OutboxProcessor) processOutbox(ctx context.Context) error {
	events, err := p.outboxRepo.GetPendingEvents(ctx, 100)
	if err != nil {
		return fmt.Errorf("failed to get pending events: %w", err)
	}

	for _, event := range events {
		if err := p.processEvent(ctx, event); err != nil {
			slog.Error("Failed to process outbox event", "event_id", event.ID, "error", err)
			p.outboxRepo.MarkFailed(ctx, event.ID, err.Error())
			continue
		}

		if err := p.outboxRepo.MarkProcessed(ctx, event.ID); err != nil {
			slog.Error("Failed to mark event processed", "event_id", event.ID, "error", err)
		}
	}

	return nil
}

func (p *OutboxProcessor) processEvent(ctx context.Context, event *OutboxEvent) error {
	var notificationEvent NotificationEvent
	if err := json.Unmarshal(event.Payload, &notificationEvent); err != nil {
		return fmt.Errorf("failed to unmarshal outbox event: %w", err)
	}

	_, ok := p.sender.GetChannel(domain.ChannelType(notificationEvent.Payload["channel"].(string)))
	if !ok {
		return fmt.Errorf("channel not registered: %s", notificationEvent.Payload["channel"])
	}

	// Process based on event type
	switch notificationEvent.EventType {
	case "notification.send":
		notification := &domain.Notification{
			ID:        uuid.New(),
			Type:      notificationEvent.Payload["type"].(string),
			Channel:   domain.ChannelType(notificationEvent.Payload["channel"].(string)),
			Subject:   notificationEvent.Payload["subject"].(string),
			Body:      notificationEvent.Payload["body"].(string),
			Template:  notificationEvent.Payload["template"].(string),
			Data:      notificationEvent.Payload["data"].(map[string]interface{}),
			Recipient: parseRecipient(notificationEvent.Payload["recipient"]),
			Status:    domain.StatusPending,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		}
		return p.sender.Send(ctx, notification)

	case "notification.batch":
		// Handle batch from outbox
		return nil
	}

	return nil
}

func parseRecipient(data interface{}) domain.Recipient {
	// Parse recipient from map
	m, ok := data.(map[string]interface{})
	if !ok {
		return domain.Recipient{}
	}
	return domain.Recipient{
		ID:        getString(m, "id"),
		Name:      getString(m, "name"),
		Email:     getString(m, "email"),
		Phone:     getString(m, "phone"),
		DeviceToken: getString(m, "device_token"),
		Platform:  getString(m, "platform"),
		WebhookURL: getString(m, "webhook_url"),
	}
}

func getString(m map[string]interface{}, key string) string {
	if v, ok := m[key]; ok {
		if s, ok := v.(string); ok {
			return s
		}
	}
	return ""
}
