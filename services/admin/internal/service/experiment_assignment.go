package service

import (
	"context"
	"fmt"
	"time"

	"github.com/bhukkad/admin/internal/entity"
	"github.com/bhukkad/admin/internal/model"
	"github.com/bhukkad/admin/internal/repository"
	"github.com/bhukkad/platform/database"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type ExperimentAssignmentService struct {
	db                    *database.Pool
	experimentRepo        *repository.ExperimentRepository
	assignmentRepo        *repository.ExperimentAssignmentRepository
	logger                *zap.Logger
}

func NewExperimentAssignmentService(
	db *database.Pool,
	experimentRepo *repository.ExperimentRepository,
	assignmentRepo *repository.ExperimentAssignmentRepository,
	logger *zap.Logger,
) *ExperimentAssignmentService {
	return &ExperimentAssignmentService{
		db:               db,
		experimentRepo:   experimentRepo,
		assignmentRepo:   assignmentRepo,
		logger:           logger,
	}
}

func (s *ExperimentAssignmentService) AssignUser(ctx context.Context, req *model.ExperimentAssignmentRequest) (*model.ExperimentAssignmentResponse, error) {
	exp, err := s.experimentRepo.GetExperimentByKey(ctx, req.ExperimentKey)
	if err != nil {
		return nil, err
	}
	if exp == nil {
		return nil, fmt.Errorf("experiment not found: %s", req.ExperimentKey)
	}

	if exp.Status != "ACTIVE" {
		return &model.ExperimentAssignmentResponse{
			ExperimentKey: req.ExperimentKey,
			UserID:        req.UserID.String(),
			Assigned:      false,
		}, nil
	}

	if exp.StartDate != nil && time.Now().Before(*exp.StartDate) {
		return &model.ExperimentAssignmentResponse{
			ExperimentKey: req.ExperimentKey,
			UserID:        req.UserID.String(),
			Assigned:      false,
		}, nil
	}

	if exp.EndDate != nil && time.Now().After(*exp.EndDate) {
		return &model.ExperimentAssignmentResponse{
			ExperimentKey: req.ExperimentKey,
			UserID:        req.UserID.String(),
			Assigned:      false,
		}, nil
	}

	existingExposure, err := s.assignmentRepo.GetExperimentExposure(ctx, req.ExperimentKey, req.UserID)
	if err == nil && existingExposure != nil {
		return &model.ExperimentAssignmentResponse{
			ExperimentKey: req.ExperimentKey,
			UserID:        req.UserID.String(),
			Variant:       existingExposure.Variant,
			Assigned:      true,
		}, nil
	}

	variant := s.bucketUser(exp, req.UserID.String())

	exposure := &entity.ExperimentExposure{
		ID:            uuid.New(),
		ExperimentKey: req.ExperimentKey,
		UserID:        req.UserID,
		Variant:       variant,
		Bucket:        StableBucket(exp.Key, req.UserID.String()),
		CreatedAt:     time.Now(),
	}

	if err := s.assignmentRepo.CreateExperimentExposure(ctx, exposure); err != nil {
		return nil, err
	}

	return &model.ExperimentAssignmentResponse{
		ExperimentKey: req.ExperimentKey,
		UserID:        req.UserID.String(),
		Variant:       variant,
		Assigned:      true,
	}, nil
}

func (s *ExperimentAssignmentService) GetExposureCounts(ctx context.Context, experimentKey string) (map[string]int64, error) {
	return s.assignmentRepo.GetExposureCounts(ctx, experimentKey)
}

func (s *ExperimentAssignmentService) GetExperimentExposures(ctx context.Context, experimentKey string) (map[string]int, error) {
	counts64, err := s.assignmentRepo.GetExposureCounts(ctx, experimentKey)
	if err != nil {
		return nil, err
	}

	counts := make(map[string]int)
	for k, v := range counts64 {
		counts[k] = int(v)
	}
	return counts, nil
}

func (s *ExperimentAssignmentService) ListExposures(ctx context.Context, experimentKey string, page, pageSize int) ([]*entity.ExperimentExposure, error) {
	return s.assignmentRepo.ListExperimentExposures(ctx, experimentKey, pageSize, (page-1)*pageSize)
}

func (s *ExperimentAssignmentService) GetUserAssignment(ctx context.Context, experimentKey string, userID uuid.UUID) (*entity.ExperimentExposure, error) {
	return s.assignmentRepo.GetExperimentExposure(ctx, experimentKey, userID)
}

// bucketUser deterministically assigns a user to a variant based on the experiment's variant weights.
func (s *ExperimentAssignmentService) bucketUser(exp *model.Experiment, userID string) string {
	if len(exp.Variants) == 0 {
		return "control"
	}

	bucket := StableBucket(exp.Key, userID)

	totalWeight := 0
	for _, v := range exp.Variants {
		totalWeight += v.Weight
	}

	if totalWeight == 0 {
		return exp.Variants[0].Name
	}

	currentWeight := 0
	for _, v := range exp.Variants {
		currentWeight += v.Weight
		if bucket < (currentWeight * 100 / totalWeight) {
			return v.Name
		}
	}

	return exp.Variants[len(exp.Variants)-1].Name
}

func (s *ExperimentAssignmentService) CreateExperiment(ctx context.Context, exp *model.Experiment) error {
	exp.ID = uuid.New()
	exp.CreatedAt = time.Now()
	exp.UpdatedAt = time.Now()
	return s.experimentRepo.CreateExperiment(ctx, exp)
}

func (s *ExperimentAssignmentService) GetExperiments(ctx context.Context, filter model.ExperimentFilter) ([]*model.Experiment, int64, error) {
	return s.experimentRepo.ListExperiments(ctx, filter)
}

func (s *ExperimentAssignmentService) GetExperimentByID(ctx context.Context, id uuid.UUID) (*model.Experiment, error) {
	return s.experimentRepo.GetExperimentByID(ctx, id)
}

func (s *ExperimentAssignmentService) GetExperimentByKey(ctx context.Context, key string) (*model.Experiment, error) {
	return s.experimentRepo.GetExperimentByKey(ctx, key)
}

func (s *ExperimentAssignmentService) UpdateExperiment(ctx context.Context, exp *model.Experiment) error {
	exp.UpdatedAt = time.Now()
	return s.experimentRepo.UpdateExperiment(ctx, exp)
}

func (s *ExperimentAssignmentService) DeleteExperiment(ctx context.Context, id uuid.UUID) error {
	return s.experimentRepo.DeleteExperiment(ctx, id)
}

// ExperimentAssignmentFilter narrows experiment assignment listings.
type ExperimentAssignmentFilter struct {
	ExperimentKey *string
	UserID        *uuid.UUID
	Variant       *string
	Page          int
	PageSize      int
}
