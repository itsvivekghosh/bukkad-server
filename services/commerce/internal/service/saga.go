package service

import (
	"context"
	"errors"
	"fmt"
	"sync"
)

// SagaStep represents a step in the order saga.
type SagaStep struct {
	Name    string
	Execute func(ctx context.Context) error
	Compensate func(ctx context.Context) error
}

// OrderSaga orchestrates a multi-step order workflow with compensation.
type OrderSaga struct {
	mu    sync.Mutex
	steps []SagaStep
	state map[string]string // step name -> status
}

// NewOrderSaga creates an empty OrderSaga.
func NewOrderSaga() *OrderSaga {
	return &OrderSaga{state: make(map[string]string)}
}

// AddStep appends a step to the saga.
func (s *OrderSaga) AddStep(step SagaStep) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.steps = append(s.steps, step)
	s.state[step.Name] = "PENDING"
}

// Run executes all steps in order. On failure, it compensates completed steps in reverse.
func (s *OrderSaga) Run(ctx context.Context) error {
	s.mu.Lock()
	steps := make([]SagaStep, len(s.steps))
	copy(steps, s.steps)
	s.mu.Unlock()

	var completed []SagaStep
	for _, step := range steps {
		if err := step.Execute(ctx); err != nil {
			// compensate in reverse
			for i := len(completed) - 1; i >= 0; i-- {
				if completed[i].Compensate != nil {
					_ = completed[i].Compensate(ctx)
				}
			}
			s.mu.Lock()
			s.state[step.Name] = "FAILED"
			s.mu.Unlock()
			return fmt.Errorf("saga step %q failed: %w", step.Name, err)
		}
		completed = append(completed, step)
		s.mu.Lock()
		s.state[step.Name] = "COMPLETED"
		s.mu.Unlock()
	}
	return nil
}

// State returns a copy of the saga state.
func (s *OrderSaga) State() map[string]string {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make(map[string]string, len(s.state))
	for k, v := range s.state {
		out[k] = v
	}
	return out
}

// ErrSagaAborted is returned when a saga is aborted.
var ErrSagaAborted = errors.New("saga aborted")