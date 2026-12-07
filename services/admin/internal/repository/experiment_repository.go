package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/bhukkad/admin/internal/model"
	"github.com/bhukkad/platform/database"
	"github.com/google/uuid"
)

const experimentColumns = `id, key, name, description, status, variants, start_date, end_date, created_at, updated_at`

type ExperimentRepository struct {
	db *database.Pool
}

func NewExperimentRepository(db *database.Pool) *ExperimentRepository {
	return &ExperimentRepository{db: db}
}

func (r *ExperimentRepository) CreateExperiment(ctx context.Context, exp *model.Experiment) error {
	query := `
		INSERT INTO experiments (id, key, name, description, status, variants, start_date, end_date, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
	`
	variantsJSON, _ := json.Marshal(exp.Variants)
	_, err := r.db.Exec(ctx, query,
		exp.ID, exp.Key, exp.Name, exp.Description, exp.Status,
		variantsJSON, exp.StartDate, exp.EndDate, exp.CreatedAt, exp.UpdatedAt,
	)
	return err
}

func (r *ExperimentRepository) GetExperimentByKey(ctx context.Context, key string) (*model.Experiment, error) {
	query := `SELECT ` + experimentColumns + ` FROM experiments WHERE key = $1`
	var exp model.Experiment
	var variantsJSON []byte
	err := r.db.QueryRow(ctx, query, key).Scan(
		&exp.ID, &exp.Key, &exp.Name, &exp.Description, &exp.Status,
		&variantsJSON, &exp.StartDate, &exp.EndDate, &exp.CreatedAt, &exp.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	json.Unmarshal(variantsJSON, &exp.Variants)
	return &exp, nil
}

func (r *ExperimentRepository) GetExperimentByID(ctx context.Context, id uuid.UUID) (*model.Experiment, error) {
	query := `SELECT ` + experimentColumns + ` FROM experiments WHERE id = $1`
	var exp model.Experiment
	var variantsJSON []byte
	err := r.db.QueryRow(ctx, query, id).Scan(
		&exp.ID, &exp.Key, &exp.Name, &exp.Description, &exp.Status,
		&variantsJSON, &exp.StartDate, &exp.EndDate, &exp.CreatedAt, &exp.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	json.Unmarshal(variantsJSON, &exp.Variants)
	return &exp, nil
}

func (r *ExperimentRepository) ListExperiments(ctx context.Context, filter model.ExperimentFilter) ([]*model.Experiment, int64, error) {
	page, pageSize := normalizePagination(filter.Page, filter.PageSize)

	where := []string{"1=1"}
	args := []interface{}{}
	argCount := 0

	if filter.Status != nil {
		argCount++
		where = append(where, fmt.Sprintf("status = $%d", argCount))
		args = append(args, *filter.Status)
	}

	whereClause := strings.Join(where, " AND ")

	var total int64
	countQuery := fmt.Sprintf(`SELECT COUNT(*) FROM experiments WHERE %s`, whereClause)
	err := r.db.QueryRow(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	query := fmt.Sprintf(
		`SELECT `+experimentColumns+` FROM experiments WHERE %s ORDER BY created_at DESC LIMIT $%d OFFSET $%d`,
		whereClause, argCount+1, argCount+2,
	)
	args = append(args, pageSize, (page-1)*pageSize)

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var experiments []*model.Experiment
	for rows.Next() {
		var exp model.Experiment
		var variantsJSON []byte
		err := rows.Scan(
			&exp.ID, &exp.Key, &exp.Name, &exp.Description, &exp.Status,
			&variantsJSON, &exp.StartDate, &exp.EndDate, &exp.CreatedAt, &exp.UpdatedAt,
		)
		if err != nil {
			return nil, 0, err
		}
		json.Unmarshal(variantsJSON, &exp.Variants)
		experiments = append(experiments, &exp)
	}

	return experiments, total, rows.Err()
}

func (r *ExperimentRepository) UpdateExperiment(ctx context.Context, exp *model.Experiment) error {
	query := `
		UPDATE experiments SET 
			name = $2, description = $3, status = $4, 
			variants = $5, start_date = $6, end_date = $7, updated_at = $8
		WHERE id = $1
	`
	variantsJSON, _ := json.Marshal(exp.Variants)
	_, err := r.db.Exec(ctx, query,
		exp.ID, exp.Name, exp.Description, exp.Status,
		variantsJSON, exp.StartDate, exp.EndDate, time.Now(),
	)
	return err
}

func (r *ExperimentRepository) DeleteExperiment(ctx context.Context, id uuid.UUID) error {
	query := `DELETE FROM experiments WHERE id = $1`
	_, err := r.db.Exec(ctx, query, id)
	return err
}

func (r *ExperimentRepository) ListExperimentExposures(ctx context.Context, experimentKey string, limit, offset int) ([]*model.ExperimentExposure, error) {
	query := `SELECT ` + experimentExposureColumns + ` FROM experiment_exposures WHERE experiment_key = $1 ORDER BY created_at DESC LIMIT $2 OFFSET $3`
	rows, err := r.db.Query(ctx, query, experimentKey, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var exposures []*model.ExperimentExposure
	for rows.Next() {
		var exposure model.ExperimentExposure
		err := rows.Scan(&exposure.ID, &exposure.ExperimentKey, &exposure.UserID, &exposure.Variant, &exposure.Bucket, &exposure.CreatedAt)
		if err != nil {
			return nil, err
		}
		exposures = append(exposures, &exposure)
	}
	return exposures, rows.Err()
}

func (r *ExperimentRepository) GetExposureCounts(ctx context.Context, experimentKey string) (map[string]int64, error) {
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