package repository

import (
	"context"

	"github.com/bhukkad/admin/internal/model"
	"github.com/bhukkad/platform/database"
	"github.com/google/uuid"
)

const experimentExposureColumns = `id, experiment_key, user_id, variant, bucket, created_at`

type ExperimentAssignmentRepository struct {
	db *database.Pool
}

func NewExperimentAssignmentRepository(db *database.Pool) *ExperimentAssignmentRepository {
	return &ExperimentAssignmentRepository{db: db}
}

func (r *ExperimentAssignmentRepository) CreateExperimentExposure(ctx context.Context, exposure *model.ExperimentExposure) error {
	query := `
		INSERT INTO experiment_exposures (id, experiment_key, user_id, variant, bucket, created_at)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (experiment_key, user_id) DO NOTHING
	`
	_, err := r.db.Exec(ctx, query,
		exposure.ID, exposure.ExperimentKey, exposure.UserID,
		exposure.Variant, exposure.Bucket, exposure.CreatedAt,
	)
	return err
}

func (r *ExperimentAssignmentRepository) GetExperimentExposure(ctx context.Context, experimentKey string, userID uuid.UUID) (*model.ExperimentExposure, error) {
	query := `SELECT ` + experimentExposureColumns + ` FROM experiment_exposures WHERE experiment_key = $1 AND user_id = $2`
	var exposure model.ExperimentExposure
	err := r.db.QueryRow(ctx, query, experimentKey, userID).Scan(
		&exposure.ID, &exposure.ExperimentKey, &exposure.UserID,
		&exposure.Variant, &exposure.Bucket, &exposure.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &exposure, nil
}

func (r *ExperimentAssignmentRepository) GetExposureCounts(ctx context.Context, experimentKey string) (map[string]int64, error) {
	query := `SELECT variant, COUNT(*) FROM experiment_exposures WHERE experiment_key = $1 GROUP BY variant`
	rows, err := r.db.Query(ctx, query, experimentKey)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	counts := make(map[string]int64)
	for rows.Next() {
		var variant string
		var count int64
		if err := rows.Scan(&variant, &count); err != nil {
			return nil, err
		}
		counts[variant] = count
	}
	return counts, rows.Err()
}