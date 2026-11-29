package fraud

import (
	"context"
	"errors"
)

// FraudService handles fraud scoring business logic.
type FraudService struct {
	repo FraudRepository
}

// NewFraudService creates a FraudService.
func NewFraudService(repo FraudRepository) *FraudService {
	return &FraudService{repo: repo}
}

// ScoreEntity calculates a fraud score for an entity.
func (s *FraudService) ScoreEntity(ctx context.Context, entityID, entityType string, score float64, level string) (*FraudScore, error) {
	if score < 0 || score > 1 {
		return nil, errors.New("score must be between 0 and 1")
	}
	fs := &FraudScore{
		EntityID:   entityID,
		EntityType: entityType,
		Score:      score,
		Level:      level,
	}
	if err := s.repo.Create(ctx, fs); err != nil {
		return nil, err
	}
	return fs, nil
}

// GetScore retrieves a fraud score by ID.
func (s *FraudService) GetScore(ctx context.Context, id int64) (*FraudScore, error) {
	return s.repo.GetByID(ctx, id)
}

// GetScoreByEntity retrieves the latest fraud score for an entity.
func (s *FraudService) GetScoreByEntity(ctx context.Context, entityID, entityType string) (*FraudScore, error) {
	return s.repo.GetByEntity(ctx, entityID, entityType)
}

var errInvalidScore = errors.New("score must be between 0 and 1")
