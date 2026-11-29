package webhook

import (
	"context"
	"testing"
	"time"
)

func TestWebhookService_Publish(t *testing.T) {
	service := NewWebhookService()
	if service == nil {
		t.Fatal("expected non-nil service")
	}

	var handled bool
	handler := WebhookHandlerFunc(func(ctx context.Context, event *WebhookEvent) error {
		handled = true
		if event.Type != "order.created" {
			t.Fatalf("expected order.created, got %s", event.Type)
		}
		return nil
	})
	service.RegisterHandler("order.created", handler)

	if service.GetHandlerCount("order.created") != 1 {
		t.Fatal("expected 1 handler for order.created")
	}
	if service.GetHandlerCount("unknown.event") != 0 {
		t.Fatal("expected 0 handlers for unknown.event")
	}

	ctx := context.Background()
	payload := map[string]interface{}{
		"order_id": 123,
		"status":   "created",
	}
	if err := service.Publish(ctx, "order.created", payload); err != nil {
		t.Fatalf("publish failed: %v", err)
	}
	if !handled {
		t.Fatal("expected handler to be called")
	}
}

func TestWebhookService_Publish_NoHandlers(t *testing.T) {
	service := NewWebhookService()
	ctx := context.Background()
	payload := map[string]interface{}{"test": true}
	if err := service.Publish(ctx, "unknown.event", payload); err != nil {
		t.Fatalf("publish with no handlers should not error: %v", err)
	}
}

func TestWebhookService_SetRetryConfig(t *testing.T) {
	service := NewWebhookService()
	service.SetRetryConfig(10*time.Second, 5)
	// Just verify it doesn't panic
}

func TestWebhookPublisher(t *testing.T) {
	publisher := NewWebhookPublisher()
	if publisher == nil {
		t.Fatal("expected non-nil publisher")
	}
	publisher.RegisterEndpoint("order.created", "https://example.com/webhook")
	if err := publisher.Publish(context.Background(), "unknown.event", []byte("{}")); err == nil {
		t.Fatal("expected error for unregistered event type")
	}
}

func TestWebhookEvent(t *testing.T) {
	event := &WebhookEvent{
		ID:        "wh-123",
		Type:      "order.created",
		Payload:   map[string]interface{}{"order_id": 1},
		CreatedAt: time.Now(),
		Attempts:  1,
	}
	if event.ID != "wh-123" {
		t.Fatalf("expected wh-123, got %s", event.ID)
	}
	if event.Type != "order.created" {
		t.Fatalf("expected order.created, got %s", event.Type)
	}
}
