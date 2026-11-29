package experiment

import (
	"context"
	"errors"
)

// ExperimentService handles experiment business logic.
type ExperimentService struct {
	repo ExperimentRepository
}

// NewExperimentService creates an ExperimentService.
func NewExperimentService(repo ExperimentRepository) *ExperimentService {
	return &ExperimentService{repo: repo}
}

// CreateExperiment creates a new experiment.
func (s *ExperimentService) CreateExperiment(ctx context.Context, name, description, status, startDate, endDate string) (*Experiment, error) {
	if name == "" {
		return nil, errors.New("experiment name is required")
	}
	e := &Experiment{
		Name:        name,
		Description: description,
		Status:      status,
		StartDate:   startDate,
		EndDate:     endDate,
	}
	if err := s.repo.Create(ctx, e); err != nil {
		return nil, err
	}
	return e, nil
}

// GetExperiment retrieves an experiment by ID.
func (s *ExperimentService) GetExperiment(ctx context.Context, id int64) (*Experiment, error) {
	return s.repo.GetByID(ctx, id)
}

// ListExperiments returns all experiments.
func (s *ExperimentService) ListExperiments(ctx context.Context, offset, limit int) ([]*Experiment, error) {
	if limit > 100 {
		limit = 100
	}
	return s.repo.List(ctx, offset, limit)
}

var errEmptyName = errors.New("experiment name is required")
