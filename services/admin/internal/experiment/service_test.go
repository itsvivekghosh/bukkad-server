package experiment

import (
	"context"
	"errors"
	"testing"
)

type mockExperimentRepository struct {
	experiments map[int64]*Experiment
	nextID      int64
}

func newMockExperimentRepository() *mockExperimentRepository {
	return &mockExperimentRepository{
		experiments: make(map[int64]*Experiment),
		nextID:      1,
	}
}

func (m *mockExperimentRepository) Create(ctx context.Context, e *Experiment) error {
	e.ID = m.nextID
	m.nextID++
	m.experiments[e.ID] = e
	return nil
}

func (m *mockExperimentRepository) GetByID(ctx context.Context, id int64) (*Experiment, error) {
	e, ok := m.experiments[id]
	if !ok {
		return nil, errors.New("experiment not found")
	}
	return e, nil
}

func (m *mockExperimentRepository) List(ctx context.Context, offset, limit int) ([]*Experiment, error) {
	var result []*Experiment
	for _, e := range m.experiments {
		result = append(result, e)
	}
	return result, nil
}

func TestExperimentService_CreateExperiment(t *testing.T) {
	repo := newMockExperimentRepository()
	svc := NewExperimentService(repo)

	exp, err := svc.CreateExperiment(context.Background(), "checkout-flow", "Test checkout flow", "active", "2026-01-01", "2026-02-01")
	if err != nil {
		t.Fatalf("create failed: %v", err)
	}
	if exp.ID == 0 {
		t.Fatal("expected non-zero ID")
	}
	if exp.Name != "checkout-flow" {
		t.Fatalf("expected 'checkout-flow', got %s", exp.Name)
	}
}

func TestExperimentService_CreateEmptyName(t *testing.T) {
	repo := newMockExperimentRepository()
	svc := NewExperimentService(repo)

	_, err := svc.CreateExperiment(context.Background(), "", "desc", "active", "2026-01-01", "2026-02-01")
	if err == nil {
		t.Fatal("expected error for empty name")
	}
}

func TestExperimentService_ListExperiments(t *testing.T) {
	repo := newMockExperimentRepository()
	svc := NewExperimentService(repo)

	for i := 0; i < 3; i++ {
		_, err := svc.CreateExperiment(context.Background(), "exp-"+string(rune('A'+i)), "desc", "active", "2026-01-01", "2026-02-01")
		if err != nil {
			t.Fatalf("create failed: %v", err)
		}
	}

	exps, err := svc.ListExperiments(context.Background(), 0, 10)
	if err != nil {
		t.Fatalf("list failed: %v", err)
	}
	if len(exps) != 3 {
		t.Fatalf("expected 3 experiments, got %d", len(exps))
	}
}
