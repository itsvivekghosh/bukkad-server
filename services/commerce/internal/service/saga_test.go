package service

import (
	"context"
	"errors"
	"testing"
)

func TestOrderSaga_Success(t *testing.T) {
	saga := NewOrderSaga()
	var order []string
	saga.AddStep(SagaStep{Name: "create", Execute: func(ctx context.Context) error {
		order = append(order, "create")
		return nil
	}})
	saga.AddStep(SagaStep{Name: "payment", Execute: func(ctx context.Context) error {
		order = append(order, "payment")
		return nil
	}})
	saga.AddStep(SagaStep{Name: "delivery", Execute: func(ctx context.Context) error {
		order = append(order, "delivery")
		return nil
	}})

	if err := saga.Run(context.Background()); err != nil {
		t.Fatalf("expected success, got %v", err)
	}
	if len(order) != 3 {
		t.Fatalf("expected 3 steps, got %v", order)
	}
	state := saga.State()
	for _, s := range []string{"create", "payment", "delivery"} {
		if state[s] != "COMPLETED" {
			t.Fatalf("step %s not completed: %s", s, state[s])
		}
	}
}

func TestOrderSaga_Compensation(t *testing.T) {
	saga := NewOrderSaga()
	var compensated []string
	saga.AddStep(SagaStep{Name: "create", Execute: func(ctx context.Context) error {
		return nil
	}, Compensate: func(ctx context.Context) error {
		compensated = append(compensated, "create")
		return nil
	}})
	saga.AddStep(SagaStep{Name: "payment", Execute: func(ctx context.Context) error {
		return errors.New("payment failed")
	}, Compensate: func(ctx context.Context) error {
		compensated = append(compensated, "payment")
		return nil
	}})

	err := saga.Run(context.Background())
	if err == nil {
		t.Fatal("expected error")
	}
	// create should be compensated (reverse order)
	if len(compensated) != 1 || compensated[0] != "create" {
		t.Fatalf("expected create compensated, got %v", compensated)
	}
	if saga.State()["payment"] != "FAILED" {
		t.Fatalf("payment should be FAILED, got %s", saga.State()["payment"])
	}
}

func TestOrderSaga_Empty(t *testing.T) {
	saga := NewOrderSaga()
	if err := saga.Run(context.Background()); err != nil {
		t.Fatalf("empty saga should succeed, got %v", err)
	}
}