package consumer

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/bhukkad/notification/internal/domain"
	"github.com/bhukkad/notification/internal/mocks"
	"github.com/bhukkad/notification/internal/service"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNotificationConsumer_Start(t *testing.T) {
	// This would require a real Kafka broker for integration testing
	// Unit test structure
	notificationRepo := mocks.NewNotificationRepository(t)
	templateRepo := mocks.NewTemplateRepository(t)
	svc := service.NewNotificationService(notificationRepo, templateRepo, nil)

	consumer := NewNotificationConsumer([]string{"localhost:9092"}, "notifications", "test-group", svc, 3)
	require.NotNil(t, consumer)

	err := consumer.Close()
	assert.NoError(t, err)
}

func TestNotificationConsumer_Close(t *testing.T) {
	notificationRepo := mocks.NewNotificationRepository(t)
	templateRepo := mocks.NewTemplateRepository(t)
	svc := service.NewNotificationService(notificationRepo, templateRepo, nil)

	consumer := NewNotificationConsumer([]string{"localhost:9092"}, "notifications", "test-group", svc, 3)
	err := consumer.Close()
	assert.NoError(t, err)
}

func TestNotificationConsumer_UnmarshalRequest(t *testing.T) {
	req := domain.SendNotificationRequest{
		Type:      "welcome",
		Channel:   domain.ChannelEmail,
		Subject:   "Welcome!",
		Body:      "Welcome to our service",
		Template:  "welcome-email",
		Data:      map[string]interface{}{"name": "John"},
		Recipient: domain.Recipient{ID: "user-123", Name: "John", Email: "john@example.com"},
	}

	data, err := json.Marshal(req)
	require.NoError(t, err)

	var unmarshaled domain.SendNotificationRequest
	err = json.Unmarshal(data, &unmarshaled)
	require.NoError(t, err)

	assert.Equal(t, req.Type, unmarshaled.Type)
	assert.Equal(t, req.Channel, unmarshaled.Channel)
	assert.Equal(t, req.Subject, unmarshaled.Subject)
	assert.Equal(t, req.Body, unmarshaled.Body)
	assert.Equal(t, req.Template, unmarshaled.Template)
	assert.Equal(t, req.Recipient.ID, unmarshaled.Recipient.ID)
	assert.Equal(t, req.Recipient.Email, unmarshaled.Recipient.Email)
}

func TestNotificationConsumer_ContextCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel() // Cancel immediately

	notificationRepo := mocks.NewNotificationRepository(t)
	templateRepo := mocks.NewTemplateRepository(t)
	svc := service.NewNotificationService(notificationRepo, templateRepo, nil)

	consumer := NewNotificationConsumer([]string{"localhost:9092"}, "notifications", "test-group", svc)

	// Start consumer in a goroutine
	done := make(chan error, 1)
	go func() {
		done <- consumer.Start(ctx)
	}()

	select {
	case err := <-done:
		assert.Error(t, err)
		assert.Equal(t, context.Canceled, err)
	case <-time.After(5 * time.Second):
		t.Fatal("consumer did not stop on context cancellation")
	}

	consumer.Close()
}