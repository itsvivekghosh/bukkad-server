package service

import (
	"context"
	"errors"
	"testing"
)

func TestCQRSConsumer_Consume(t *testing.T) {
	c := NewCQRSConsumer()
	var handled []string
	c.Register("order.created", func(ctx context.Context, payload interface{}) error {
		handled = append(handled, "order.created")
		return nil
	})

	if err := c.Consume(context.Background(), CQRSCommand{Type: "order.created", Payload: "x"}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(handled) != 1 {
		t.Fatalf("expected 1 handled, got %d", len(handled))
	}
	if c.Processed() != 1 {
		t.Fatalf("expected 1 processed, got %d", c.Processed())
	}
}

func TestCQRSConsumer_UnknownCommand(t *testing.T) {
	c := NewCQRSConsumer()
	// no handler registered; should acknowledge (no error)
	if err := c.Consume(context.Background(), CQRSCommand{Type: "unknown"}); err != nil {
		t.Fatalf("unknown command should be acknowledged, got %v", err)
	}
}

func TestCQRSConsumer_HandlerError(t *testing.T) {
	c := NewCQRSConsumer()
	c.Register("fail", func(ctx context.Context, payload interface{}) error {
		return errors.New("boom")
	})
	if err := c.Consume(context.Background(), CQRSCommand{Type: "fail"}); err == nil {
		t.Fatal("expected error")
	}
}