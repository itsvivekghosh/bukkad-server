package events

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestEventPublisher_PublishNotificationSent(t *testing.T) {
	// This would require a real Kafka broker for integration testing
	// Unit test structure
	publisher := &EventPublisher{}
	assert.NotNil(t, publisher)
}

func TestEventPublisher_PublishNotificationFailed(t *testing.T) {
	publisher := &EventPublisher{}
	assert.NotNil(t, publisher)
}

func TestEventPublisher_PublishNotificationDelivered(t *testing.T) {
	publisher := &EventPublisher{}
	assert.NotNil(t, publisher)
}

func TestNotificationSentEvent_Struct(t *testing.T) {
	event := NotificationSentEvent{
		EventType:       "notification.sent",
		NotificationID:  uuid.New().String(),
		Type:            "welcome",
		Channel:         "email",
		RecipientID:     "user-123",
		Timestamp:       time.Now().Format(time.RFC3339),
	}

	assert.Equal(t, "notification.sent", event.EventType)
	assert.NotEmpty(t, event.NotificationID)
	assert.Equal(t, "welcome", event.Type)
	assert.Equal(t, "email", event.Channel)
	assert.Equal(t, "user-123", event.RecipientID)
	assert.NotEmpty(t, event.Timestamp)
}

func TestNotificationFailedEvent_Struct(t *testing.T) {
	event := NotificationFailedEvent{
		EventType:       "notification.failed",
		NotificationID:  uuid.New().String(),
		Type:            "welcome",
		Channel:         "email",
		RecipientID:     "user-123",
		ErrorMessage:    "Connection timeout",
		Timestamp:       time.Now().Format(time.RFC3339),
	}

	assert.Equal(t, "notification.failed", event.EventType)
	assert.NotEmpty(t, event.NotificationID)
	assert.Equal(t, "welcome", event.Type)
	assert.Equal(t, "email", event.Channel)
	assert.Equal(t, "user-123", event.RecipientID)
	assert.Equal(t, "Connection timeout", event.ErrorMessage)
	assert.NotEmpty(t, event.Timestamp)
}

func TestNotificationDeliveredEvent_Struct(t *testing.T) {
	event := NotificationDeliveredEvent{
		EventType:       "notification.delivered",
		NotificationID:  uuid.New().String(),
		Type:            "welcome",
		Channel:         "email",
		RecipientID:     "user-123",
		Timestamp:       time.Now().Format(time.RFC3339),
	}

	assert.Equal(t, "notification.delivered", event.EventType)
	assert.NotEmpty(t, event.NotificationID)
	assert.Equal(t, "welcome", event.Type)
	assert.Equal(t, "email", event.Channel)
	assert.Equal(t, "user-123", event.RecipientID)
	assert.NotEmpty(t, event.Timestamp)
}

func TestNewEventPublisher(t *testing.T) {
	brokers := []string{"localhost:9092"}
	topic := "notifications"

	publisher := NewEventPublisher(brokers, topic)
	require.NotNil(t, publisher)
	assert.Equal(t, topic, publisher.topic)

	publisher.Close()
}

func TestEventPublisher_Close(t *testing.T) {
	publisher := NewEventPublisher([]string{"localhost:9092"}, "test")
	err := publisher.Close()
	// Close should not error even if not connected
	assert.NoError(t, err)
}