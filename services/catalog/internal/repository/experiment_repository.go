package repository

import (
	"context"

	"github.com/bhukkad/catalog/internal/model"
	"github.com/bhukkad/catalog/internal/infrastructure/database"
	"github.com/google/uuid"
)

// ExperimentRepository handles experiment exposure persistence.
type ExperimentRepository interface {
	RecordExposure(ctx context.Context, exposure *model.RestaurantExperiment) error
	GetExposure(ctx context.Context, experimentKey string, userID uuid.UUID) (*model.RestaurantExperiment, error)
	ListExposuresByKey(ctx context.Context, experimentKey string) ([]*model.RestaurantExperiment, error)
}

type experimentRepository struct {
	db *database.Pool
}

// NewExperimentRepository constructs an ExperimentRepository backed by pgx.
func NewExperimentRepository(db *database.Pool) ExperimentRepository {
	return &experimentRepository{db: db}
}

func (r *experimentRepository) RecordExposure(ctx context.Context, exposure *model.RestaurantExperiment) error {
	query := `INSERT INTO restaurant_experiments (id, experiment_key, user_id, variant, bucket, exposed_at)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (experiment_key, user_id) DO UPDATE SET variant = EXCLUDED.variant, bucket = EXCLUDED.bucket`
	_, err := r.db.GetPool().Exec(ctx, query, exposure.ID, exposure.ExperimentKey, exposure.UserID, exposure.Variant, exposure.Bucket, exposure.ExposedAt)
	return err
}

func (r *experimentRepository) GetExposure(ctx context.Context, experimentKey string, userID uuid.UUID) (*model.RestaurantExperiment, error) {
	query := `SELECT id, experiment_key, user_id, variant, bucket, exposed_at FROM restaurant_experiments WHERE experiment_key = $1 AND user_id = $2`
	var e model.RestaurantExperiment
	err := r.db.GetPool().QueryRow(ctx, query, experimentKey, userID).Scan(&e.ID, &e.ExperimentKey, &e.UserID, &e.Variant, &e.Bucket, &e.ExposedAt)
	if err != nil {
		return nil, err
	}
	return &e, nil
}

func (r *experimentRepository) ListExposuresByKey(ctx context.Context, experimentKey string) ([]*model.RestaurantExperiment, error) {
	query := `SELECT id, experiment_key, user_id, variant, bucket, exposed_at FROM restaurant_experiments WHERE experiment_key = $1 ORDER BY exposed_at DESC`
	rows, err := r.db.GetPool().Query(ctx, query, experimentKey)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var exposures []*model.RestaurantExperiment
	for rows.Next() {
		var e model.RestaurantExperiment
		if err := rows.Scan(&e.ID, &e.ExperimentKey, &e.UserID, &e.Variant, &e.Bucket, &e.ExposedAt); err != nil {
			return nil, err
		}
		exposures = append(exposures, &e)
	}
	return exposures, rows.Err()
}