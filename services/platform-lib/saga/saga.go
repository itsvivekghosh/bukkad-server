package saga

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// SagaStatus represents the status of a saga.
type SagaStatus string

const (
	SagaStatusStarted       SagaStatus = "STARTED"
	SagaStatusStepCompleted SagaStatus = "STEP_COMPLETED"
	SagaStatusCompleted     SagaStatus = "COMPLETED"
	SagaStatusCompensating  SagaStatus = "COMPENSATING"
	SagaStatusCompensated   SagaStatus = "COMPENSATED"
	SagaStatusFailed        SagaStatus = "FAILED"
)

// SagaStep represents a single step in a saga.
type SagaStep struct {
	Name       string
	Execute    func(ctx context.Context) (string, error) // Returns compensation payload
	Compensate func(ctx context.Context, payload string) error
}

// SagaInstance represents a saga instance.
type SagaInstance struct {
	ID          string       `json:"id"`
	Name        string       `json:"name"`
	Status      SagaStatus   `json:"status"`
	CurrentStep int          `json:"current_step"`
	Steps       []SagaStep   `json:"-"`
	Payloads    []string     `json:"payloads"`
	CreatedAt   time.Time    `json:"created_at"`
	UpdatedAt   time.Time    `json:"updated_at"`
}

// SagaRepository persists saga instances.
type SagaRepository interface {
	Save(ctx context.Context, instance *SagaInstance) error
	FindByID(ctx context.Context, id string) (*SagaInstance, error)
}

// SagaOrchestrator orchestrates saga execution.
type SagaOrchestrator struct {
	repo SagaRepository
	mu   sync.Mutex
}

// NewSagaOrchestrator creates a new saga orchestrator.
func NewSagaOrchestrator(repo SagaRepository) *SagaOrchestrator {
	return &SagaOrchestrator{repo: repo}
}

// Execute runs a saga to completion or compensation.
func (s *SagaOrchestrator) Execute(ctx context.Context, name string, steps []SagaStep) (*SagaInstance, error) {
	instance := &SagaInstance{
		ID:        fmt.Sprintf("saga-%d", time.Now().UnixNano()),
		Name:      name,
		Status:    SagaStatusStarted,
		Steps:     steps,
		Payloads:  make([]string, len(steps)),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if err := s.repo.Save(ctx, instance); err != nil {
		return nil, fmt.Errorf("failed to save saga: %w", err)
	}

	for i, step := range steps {
		instance.CurrentStep = i
		instance.Status = SagaStatusStepCompleted
		instance.UpdatedAt = time.Now()
		if err := s.repo.Save(ctx, instance); err != nil {
			return nil, fmt.Errorf("failed to update saga: %w", err)
		}

		payload, err := step.Execute(ctx)
		if err != nil {
			// Compensate completed steps
			for j := i - 1; j >= 0; j-- {
				if instance.Payloads[j] != "" {
					if err := steps[j].Compensate(ctx, instance.Payloads[j]); err != nil {
						// Log compensation error but continue
					}
				}
			}
			instance.Status = SagaStatusFailed
			instance.UpdatedAt = time.Now()
			s.repo.Save(ctx, instance)
			return instance, fmt.Errorf("step %d failed: %w", i, err)
		}

		instance.Payloads[i] = payload
		instance.UpdatedAt = time.Now()
		if err := s.repo.Save(ctx, instance); err != nil {
			return nil, fmt.Errorf("failed to save saga: %w", err)
		}
	}

	instance.Status = SagaStatusCompleted
	instance.UpdatedAt = time.Now()
	if err := s.repo.Save(ctx, instance); err != nil {
		return nil, fmt.Errorf("failed to save saga: %w", err)
	}

	return instance, nil
}

// SagaStatus returns the status of a saga instance.
func (s *SagaOrchestrator) Status(ctx context.Context, id string) (SagaStatus, error) {
	instance, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return "", err
	}
	return instance.Status, nil
}

// SagaRepository is the interface for saga persistence.
// (Defined above as SagaRepository interface)