package repository

import (
	"context"

	"github.com/bhukkad/catalog/internal/model"
	"github.com/bhukkad/catalog/internal/infrastructure/database"
	"github.com/google/uuid"
)

// ExperimentRepository handles experiment exposure persistence and configuration.
type ExperimentRepository interface {
	// Exposure tracking (legacy)
	RecordExposure(ctx context.Context, exposure *model.RestaurantExperiment) error
	GetExposure(ctx context.Context, experimentKey string, userID uuid.UUID) (*model.RestaurantExperiment, error)
	ListExposuresByKey(ctx context.Context, experimentKey string) ([]*model.RestaurantExperiment, error)
	
	// Experiment configuration
	CreateExperiment(ctx context.Context, exp *model.Experiment) error
	GetExperimentByKey(ctx context.Context, key string) (*model.Experiment, error)
	ListExperiments(ctx context.Context) ([]*model.Experiment, error)
	UpdateExperiment(ctx context.Context, exp *model.Experiment) error
	DeleteExperiment(ctx context.Context, id uuid.UUID) error
	
	// Experiment assignment
	CreateExperimentAssignment(ctx context.Context, assignment *model.ExperimentAssignment) error
	GetExperimentAssignment(ctx context.Context, experimentKey string, userID uuid.UUID) (*model.ExperimentAssignment, error)
	ListExperimentAssignments(ctx context.Context, experimentKey string) ([]*model.ExperimentAssignment, error)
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

// Experiment configuration methods
const experimentColumns = `id, experiment_key, name, description, variants, traffic_split, is_active, start_date, end_date, created_at, updated_at`
const experimentAssignmentColumns = `id, experiment_key, user_id, variant, bucket, assigned_at, created_at`

func scanExperiment(row interface{ Scan(...interface{}) error }) (*model.Experiment, error) {
	var e model.Experiment
	err := row.Scan(&e.ID, &e.Key, &e.Name, &e.Description, &e.Variants, &e.TrafficSplit, &e.IsActive, &e.StartDate, &e.EndDate, &e.CreatedAt, &e.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &e, nil
}

func scanExperimentAssignment(row interface{ Scan(...interface{}) error }) (*model.ExperimentAssignment, error) {
	var a model.ExperimentAssignment
	err := row.Scan(&a.ID, &a.ExperimentKey, &a.UserID, &a.Variant, &a.Bucket, &a.AssignedAt, &a.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &a, nil
}

func (r *experimentRepository) CreateExperiment(ctx context.Context, exp *model.Experiment) error {
	query := `INSERT INTO experiments (id, experiment_key, name, description, variants, traffic_split, is_active, start_date, end_date, created_at, updated_at) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)`
	_, err := r.db.GetPool().Exec(ctx, query, exp.ID, exp.Key, exp.Name, exp.Description, exp.Variants, exp.TrafficSplit, exp.IsActive, exp.StartDate, exp.EndDate, exp.CreatedAt, exp.UpdatedAt)
	return err
}

func (r *experimentRepository) GetExperimentByKey(ctx context.Context, key string) (*model.Experiment, error) {
	query := `SELECT ` + experimentColumns + ` FROM experiments WHERE experiment_key = $1`
	return scanExperiment(r.db.GetPool().QueryRow(ctx, query, key))
}

func (r *experimentRepository) ListExperiments(ctx context.Context) ([]*model.Experiment, error) {
	query := `SELECT ` + experimentColumns + ` FROM experiments ORDER BY created_at DESC`
	rows, err := r.db.GetPool().Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var experiments []*model.Experiment
	for rows.Next() {
		e, err := scanExperiment(rows)
		if err != nil {
			return nil, err
		}
		experiments = append(experiments, e)
	}
	return experiments, rows.Err()
}

func (r *experimentRepository) UpdateExperiment(ctx context.Context, exp *model.Experiment) error {
	query := `UPDATE experiments SET name = $2, description = $3, variants = $4, traffic_split = $5, is_active = $6, start_date = $7, end_date = $8, updated_at = $9 WHERE id = $1`
	_, err := r.db.GetPool().Exec(ctx, query, exp.ID, exp.Name, exp.Description, exp.Variants, exp.TrafficSplit, exp.IsActive, exp.StartDate, exp.EndDate, exp.UpdatedAt)
	return err
}

func (r *experimentRepository) DeleteExperiment(ctx context.Context, id uuid.UUID) error {
	_, err := r.db.GetPool().Exec(ctx, `DELETE FROM experiments WHERE id = $1`, id)
	return err
}

func (r *experimentRepository) CreateExperimentAssignment(ctx context.Context, assignment *model.ExperimentAssignment) error {
	query := `INSERT INTO experiment_assignments (id, experiment_key, user_id, variant, bucket, assigned_at, created_at) VALUES ($1, $2, $3, $4, $5, $6, $7)
		ON CONFLICT (experiment_key, user_id) DO UPDATE SET variant = EXCLUDED.variant, bucket = EXCLUDED.bucket`
	_, err := r.db.GetPool().Exec(ctx, query, assignment.ID, assignment.ExperimentKey, assignment.UserID, assignment.Variant, assignment.Bucket, assignment.AssignedAt, assignment.CreatedAt)
	return err
}

func (r *experimentRepository) GetExperimentAssignment(ctx context.Context, experimentKey string, userID uuid.UUID) (*model.ExperimentAssignment, error) {
	query := `SELECT ` + experimentAssignmentColumns + ` FROM experiment_assignments WHERE experiment_key = $1 AND user_id = $2`
	return scanExperimentAssignment(r.db.GetPool().QueryRow(ctx, query, experimentKey, userID))
}

func (r *experimentRepository) ListExperimentAssignments(ctx context.Context, experimentKey string) ([]*model.ExperimentAssignment, error) {
	query := `SELECT ` + experimentAssignmentColumns + ` FROM experiment_assignments WHERE experiment_key = $1 ORDER BY assigned_at DESC`
	rows, err := r.db.GetPool().Query(ctx, query, experimentKey)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var assignments []*model.ExperimentAssignment
	for rows.Next() {
		a, err := scanExperimentAssignment(rows)
		if err != nil {
			return nil, err
		}
		assignments = append(assignments, a)
	}
	return assignments, rows.Err()
}