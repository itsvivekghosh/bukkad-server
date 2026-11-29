package saga

import (
	"context"
	"testing"
)

func TestCoordinatorExecuteSuccess(t *testing.T) {
	repo := NewMemoryRepository()
	coord := NewCoordinator(repo, 3)
	var order []string
	defs := []StepDefinition{
		{Name: "reserve", Execute: func(_ context.Context) (string, error) { order = append(order, "reserve"); return "p1", nil }, Compensate: func(_ context.Context, _ string) error { order = append(order, "cr"); return nil }},
		{Name: "charge", Execute: func(_ context.Context) (string, error) { order = append(order, "charge"); return "p2", nil }, Compensate: func(_ context.Context, _ string) error { order = append(order, "cc"); return nil }},
	}
	inst, err := coord.Execute(context.Background(), "order-saga", defs)
	if err != nil {
		t.Fatalf("execute: %v", err)
	}
	if inst.Status != SagaStatusCompleted {
		t.Fatalf("expected COMPLETED, got %s", inst.Status)
	}
	if len(order) != 2 {
		t.Fatalf("unexpected order: %v", order)
	}
}

func TestCoordinatorCompensatesOnFailure(t *testing.T) {
	repo := NewMemoryRepository()
	coord := NewCoordinator(repo, 3)
	var events []string
	defs := []StepDefinition{
		{Name: "step1", Execute: func(_ context.Context) (string, error) { events = append(events, "s1"); return "p1", nil }, Compensate: func(_ context.Context, _ string) error { events = append(events, "c1"); return nil }},
		{Name: "step2", Execute: func(_ context.Context) (string, error) { events = append(events, "s2"); return "", context.DeadlineExceeded }, Compensate: func(_ context.Context, _ string) error { return nil }},
	}
	inst, err := coord.Execute(context.Background(), "fail-saga", defs)
	if err == nil {
		t.Fatal("expected error")
	}
	if inst.Status != SagaStatusFailed {
		t.Fatalf("expected FAILED, got %s", inst.Status)
	}
	if len(events) != 3 || events[2] != "c1" {
		t.Fatalf("expected compensation c1, got %v", events)
	}
}