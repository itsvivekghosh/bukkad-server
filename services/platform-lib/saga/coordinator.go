package saga

import (
	"context"
	"errors"
	"sync"
)

// ErrSagaNotFound is returned when a saga instance is not found.
var ErrSagaNotFound = errors.New("saga not found")

// MemoryRepository is an in-memory SagaRepository.
type MemoryRepository struct {
	mu        sync.RWMutex
	instances map[string]*SagaInstance
}

// NewMemoryRepository creates a new in-memory saga repository.
func NewMemoryRepository() *MemoryRepository {
	return &MemoryRepository{instances: make(map[string]*SagaInstance)}
}

// Save persists a saga instance.
func (r *MemoryRepository) Save(_ context.Context, instance *SagaInstance) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.instances[instance.ID] = instance
	return nil
}

// FindByID returns a saga instance by ID.
func (r *MemoryRepository) FindByID(_ context.Context, id string) (*SagaInstance, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	if inst, ok := r.instances[id]; ok {
		return inst, nil
	}
	return nil, ErrSagaNotFound
}

// StepDefinition defines a saga step with compensation.
type StepDefinition struct {
	Name       string
	Execute    func(ctx context.Context) (string, error)
	Compensate func(ctx context.Context, payload string) error
}

// Coordinator is a high-level saga coordinator with retry.
type Coordinator struct {
	orchestrator *SagaOrchestrator
	maxRetries   int
}

// NewCoordinator creates a new saga coordinator.
func NewCoordinator(repo SagaRepository, maxRetries int) *Coordinator {
	if maxRetries <= 0 {
		maxRetries = 3
	}
	return &Coordinator{orchestrator: NewSagaOrchestrator(repo), maxRetries: maxRetries}
}

// Execute runs a saga defined by steps.
func (c *Coordinator) Execute(ctx context.Context, name string, defs []StepDefinition) (*SagaInstance, error) {
	steps := make([]SagaStep, len(defs))
	for i, d := range defs {
		steps[i] = SagaStep{Name: d.Name, Execute: d.Execute, Compensate: d.Compensate}
	}
	return c.orchestrator.Execute(ctx, name, steps)
}

// Status returns the status of a saga instance.
func (c *Coordinator) Status(ctx context.Context, id string) (SagaStatus, error) {
	return c.orchestrator.Status(ctx, id)
}