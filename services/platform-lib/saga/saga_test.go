package saga

import (
	"context"
	"errors"
	"sync"
	"testing"
)

var errRepoFail = errors.New("repository failure")

// mockSagaRepository is an in-memory SagaRepository for tests.
type mockSagaRepository struct {
	mu         sync.Mutex
	instances  map[string]*SagaInstance
	saveFails  bool
}

func newMockSagaRepository() *mockSagaRepository {
	return &mockSagaRepository{instances: make(map[string]*SagaInstance)}
}

func (m *mockSagaRepository) Save(_ context.Context, instance *SagaInstance) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.saveFails {
		return errRepoFail
	}
	m.instances[instance.ID] = instance
	return nil
}

func (m *mockSagaRepository) FindByID(_ context.Context, id string) (*SagaInstance, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	inst, ok := m.instances[id]
	if !ok {
		return nil, errors.New("not found")
	}
	return inst, nil
}

func TestSagaOrchestrator_Execute_Success(t *testing.T) {
	repo := newMockSagaRepository()
	orch := NewSagaOrchestrator(repo)

	var step1Payload string
	steps := []SagaStep{
		{
			Name: "step1",
			Execute: func(ctx context.Context) (string, error) {
				step1Payload = "payload-1"
				return step1Payload, nil
			},
			Compensate: func(ctx context.Context, payload string) error { return nil },
		},
	}

	instance, err := orch.Execute(context.Background(), "test-saga", steps)
	if err != nil {
		t.Fatalf("execute failed: %v", err)
	}
	if instance.Status != SagaStatusCompleted {
		t.Fatalf("expected status COMPLETED, got %s", instance.Status)
	}
	if step1Payload != "payload-1" {
		t.Fatalf("expected payload-1, got %s", step1Payload)
	}
}

func TestSagaOrchestrator_Execute_CompensatesOnFailure(t *testing.T) {
	repo := newMockSagaRepository()
	orch := NewSagaOrchestrator(repo)

	compensated := false
	steps := []SagaStep{
		{
			Name: "step1",
			Execute: func(ctx context.Context) (string, error) { return "p1", nil },
			Compensate: func(ctx context.Context, payload string) error {
				compensated = true
				return nil
			},
		},
		{
			Name: "step2",
			Execute: func(ctx context.Context) (string, error) {
				return "", errors.New("step failed")
			},
			Compensate: func(ctx context.Context, payload string) error { return nil },
		},
	}

	_, err := orch.Execute(context.Background(), "test-saga", steps)
	if err == nil {
		t.Fatal("expected error when a step fails")
	}
	if !compensated {
		t.Fatal("expected previously completed step to be compensated")
	}
}

func TestSagaOrchestrator_Status(t *testing.T) {
	repo := newMockSagaRepository()
	orch := NewSagaOrchestrator(repo)

	instance, err := orch.Execute(context.Background(), "test-saga", []SagaStep{
		{
			Name: "step",
			Execute: func(ctx context.Context) (string, error) { return "p", nil },
			Compensate: func(ctx context.Context, payload string) error { return nil },
		},
	})
	if err != nil {
		t.Fatalf("execute failed: %v", err)
	}

	status, err := orch.Status(context.Background(), instance.ID)
	if err != nil {
		t.Fatalf("status failed: %v", err)
	}
	if status != SagaStatusCompleted {
		t.Fatalf("expected status COMPLETED, got %s", status)
	}
}

func TestSagaOrchestrator_Execute_RepositorySaveFailure(t *testing.T) {
	repo := newMockSagaRepository()
	repo.saveFails = true
	orch := NewSagaOrchestrator(repo)

	_, err := orch.Execute(context.Background(), "test-saga", []SagaStep{
		{
			Name: "step",
			Execute: func(ctx context.Context) (string, error) { return "p", nil },
			Compensate: func(ctx context.Context, payload string) error { return nil },
		},
	})
	if err == nil {
		t.Fatal("expected error when repository save fails")
	}
}
