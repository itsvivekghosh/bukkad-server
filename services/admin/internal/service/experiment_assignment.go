package service

import (
	"context"
	"errors"
	"hash/fnv"
	"sync"
)

// ExperimentAssignmentService handles experiment variant assignment.
type ExperimentAssignmentService struct {
	mu       sync.RWMutex
	variants map[string][]string
}

// NewExperimentAssignmentService creates a new ExperimentAssignmentService.
func NewExperimentAssignmentService() *ExperimentAssignmentService {
	return &ExperimentAssignmentService{variants: make(map[string][]string)}
}

// Assign deterministically assigns a user to a variant (A/B) by hash.
func (s *ExperimentAssignmentService) Assign(ctx context.Context, experimentKey, userID string) (string, error) {
	s.mu.RLock()
	variants, ok := s.variants[experimentKey]
	s.mu.RUnlock()
	if !ok || len(variants) == 0 {
		variants = []string{"A", "B"}
	}
	h := fnv.New32a()
	_, _ = h.Write([]byte(experimentKey + ":" + userID))
	return variants[h.Sum32()%uint32(len(variants))], nil
}

// DefineExperiment sets the variants for an experiment.
func (s *ExperimentAssignmentService) DefineExperiment(key string, variants []string) error {
	if len(variants) == 0 {
		return errors.New("at least one variant required")
	}
	s.mu.Lock()
	s.variants[key] = variants
	s.mu.Unlock()
	return nil
}