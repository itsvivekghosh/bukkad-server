package notifier

import (
	"context"
	"testing"
)

type testSender struct {
	sent []*Notification
}

func (s *testSender) Send(ctx context.Context, notification *Notification) error {
	s.sent = append(s.sent, notification)
	return nil
}

func (s *testSender) Channel() string {
	return "test"
}

func TestNotifier_Send(t *testing.T) {
	sender := &testSender{}
	n := NewNotifier()
	n.RegisterSender(sender)

	notification := NewNotification("user@example.com", "test.type", "Test Subject", "Test Body", []string{"test"})

	if err := n.Send(context.Background(), notification); err != nil {
		t.Fatalf("failed to send notification: %v", err)
	}

	if len(sender.sent) != 1 {
		t.Fatalf("expected 1 notification sent, got %d", len(sender.sent))
	}
	if sender.sent[0].Type != "test.type" {
		t.Fatalf("expected notification type test.type, got %s", sender.sent[0].Type)
	}
}

func TestNotifier_SendToChannel(t *testing.T) {
	sender := &testSender{}
	n := NewNotifier()
	n.RegisterSender(sender)

	notification := NewNotification("user@example.com", "test.type", "Test Subject", "Test Body", []string{"test"})

	if err := n.SendToChannel(context.Background(), "test", notification); err != nil {
		t.Fatalf("failed to send notification: %v", err)
	}

	if len(sender.sent) != 1 {
		t.Fatalf("expected 1 notification sent, got %d", len(sender.sent))
	}
}

func TestNewNotification(t *testing.T) {
	notification := NewNotification("user@example.com", "test.type", "Test Subject", "Test Body", []string{"email"})
	if notification.ID == "" {
		t.Fatal("expected non-empty ID")
	}
	if notification.Type != "test.type" {
		t.Fatalf("expected type test.type, got %s", notification.Type)
	}
	if notification.Recipient != "user@example.com" {
		t.Fatalf("expected recipient user@example.com, got %s", notification.Recipient)
	}
	if notification.Subject != "Test Subject" {
		t.Fatalf("expected subject Test Subject, got %s", notification.Subject)
	}
	if notification.Body != "Test Body" {
		t.Fatalf("expected body Test Body, got %s", notification.Body)
	}
	if len(notification.Channels) != 1 || notification.Channels[0] != "email" {
		t.Fatalf("expected channels [email], got %v", notification.Channels)
	}
}