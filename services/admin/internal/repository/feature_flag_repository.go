package repository

import (
	"context"
	"fmt"

	"github.com/bhukkad/admin/internal/model"
	"github.com/bhukkad/platform/database"
)

type FeatureFlagRepository struct {
	db *database.Pool
}

func NewFeatureFlagRepository(db *database.Pool) *FeatureFlagRepository {
	return &FeatureFlagRepository{db: db}
}

func (r *FeatureFlagRepository) CreateFeatureFlag(ctx context.Context, flag *model.FeatureFlag) error {
	query := `INSERT INTO feature_flags (id, key, name, description, enabled, rules, rollout_pct, created_at, updated_at, created_by) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`
	_, err := r.db.Exec(ctx, query, flag.ID, flag.Key, flag.Name, flag.Description, flag.Enabled, flag.Rules, flag.RolloutPct, flag.CreatedAt, flag.UpdatedAt, flag.CreatedBy)
	return err
}

func (r *FeatureFlagRepository) GetFeatureFlag(ctx context.Context, key string) (*model.FeatureFlag, error) {
	query := `SELECT id, key, name, description, enabled, rules, rollout_pct, created_at, updated_at, created_by FROM feature_flags WHERE key = $1`
	
	var flag model.FeatureFlag
	err := r.db.QueryRow(ctx, query, key).Scan(&flag.ID, &flag.Key, &flag.Name, &flag.Description, &flag.Enabled, &flag.Rules, &flag.RolloutPct, &flag.CreatedAt, &flag.UpdatedAt, &flag.CreatedBy)
	if err != nil {
		return nil, err
	}
	return &flag, nil
}

func (r *FeatureFlagRepository) GetFeatureFlags(ctx context.Context, filter model.AdminSearchFilter) ([]*model.FeatureFlag, int64, error) {
	query := `SELECT id, key, name, description, enabled, rules, rollout_pct, created_at, updated_at, created_by FROM feature_flags WHERE 1=1`
	
	args := []interface{}{}
	argCount := 0

	if filter.Query != "" {
		argCount++
		query += fmt.Sprintf(" AND (key ILIKE $%d OR name ILIKE $%d)", argCount, argCount)
		args = append(args, "%"+filter.Query+"%")
	}

	query += " ORDER BY key ASC"
	
	argCount++
	query += fmt.Sprintf(" LIMIT $%d", argCount)
	args = append(args, filter.PageSize)

	argCount++
	query += fmt.Sprintf(" OFFSET $%d", argCount)
	args = append(args, (filter.Page-1)*filter.PageSize)

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var flags []*model.FeatureFlag
	for rows.Next() {
		var flag model.FeatureFlag
		err := rows.Scan(&flag.ID, &flag.Key, &flag.Name, &flag.Description, &flag.Enabled, &flag.Rules, &flag.RolloutPct, &flag.CreatedAt, &flag.UpdatedAt, &flag.CreatedBy)
		if err != nil {
			return nil, 0, err
		}
		flags = append(flags, &flag)
	}

	var total int64
	r.db.QueryRow(context.Background(), `SELECT COUNT(*) FROM feature_flags`).Scan(&total)

	return flags, total, rows.Err()
}

func (r *FeatureFlagRepository) UpdateFeatureFlag(ctx context.Context, flag *model.FeatureFlag) error {
	query := `UPDATE feature_flags SET name = $2, description = $3, enabled = $4, rules = $5, rollout_pct = $6, updated_at = $7 WHERE key = $1`
	_, err := r.db.Exec(ctx, query, flag.Key, flag.Name, flag.Description, flag.Enabled, flag.Rules, flag.RolloutPct, flag.UpdatedAt)
	return err
}