package circuitbreaker

import (
	"context"
	"errors"
	"testing"
)

func TestCircuitBreaker_ClosedState(t *testing.T) {
	cb := NewCircuitBreaker(Config{Name: "test-service"})

	if state := cb.State(); state != StateClosed {
		t.Fatalf("expected closed state, got %s", state)
	}

	err := cb.Execute(context.Background(), func(ctx context.Context) error {
		return nil
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestCircuitBreaker_OpenState(t *testing.T) {
	cb := NewCircuitBreaker(Config{Name: "test-service", FailureThreshold: 2})

	// Trip the circuit breaker by causing failures
	for i := 0; i < 2; i++ {
		err := cb.Execute(context.Background(), func(ctx context.Context) error {
			return errors.New("test failure")
		})
		if err == nil {
			t.Fatalf("expected error on call %d", i+1)
		}
	}

	// Circuit should be open now
	state := cb.State()
	if state != StateOpen {
		t.Fatalf("expected OPEN state, got %s", state)
	}

	// Should fail fast
	err := cb.Execute(context.Background(), func(ctx context.Context) error {
		return nil
	})
	if err == nil {
		t.Fatal("expected error for open circuit")
	}
}

func TestCircuitBreaker_Name(t *testing.T) {
	cb := NewCircuitBreaker(Config{Name: "test-service"})
	if cb == nil {
		t.Fatal("expected non-nil circuit breaker")
	}
}
