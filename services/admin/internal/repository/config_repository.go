package repository

import (
	"context"
	"fmt"

	"github.com/bhukkad/admin/internal/model"
	"github.com/bhukkad/platform/database"
)

type ConfigRepository struct {
	db *database.Pool
}

func NewConfigRepository(db *database.Pool) *ConfigRepository {
	return &ConfigRepository{db: db}
}

func (r *ConfigRepository) CreateConfig(ctx context.Context, config *model.SystemConfig) error {
	query := `INSERT INTO system_configs (id, key, value, type, category, description, is_public, is_editable, created_at, updated_at) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`
	_, err := r.db.Exec(ctx, query, config.ID, config.Key, config.Value, config.Type, config.Category, config.Description, config.IsPublic, config.IsEditable, config.CreatedAt, config.UpdatedAt)
	return err
}

func (r *ConfigRepository) GetConfig(ctx context.Context, key string) (*model.SystemConfig, error) {
	query := `SELECT id, key, value, type, category, description, is_public, is_editable, created_at, updated_at FROM system_configs WHERE key = $1`
	
	var config model.SystemConfig
	err := r.db.QueryRow(ctx, query, key).Scan(&config.ID, &config.Key, &config.Value, &config.Type, &config.Category, &config.Description, &config.IsPublic, &config.IsEditable, &config.CreatedAt, &config.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &config, nil
}

func (r *ConfigRepository) GetConfigs(ctx context.Context, filter model.AdminSearchFilter) ([]*model.SystemConfig, int64, error) {
	query := `SELECT id, key, value, type, category, description, is_public, is_editable, created_at, updated_at FROM system_configs WHERE 1=1`
	
	args := []interface{}{}
	argCount := 0

	if filter.Query != "" {
		query += fmt.Sprintf(" AND (key ILIKE $%d OR value ILIKE $%d)", argCount+1, argCount+1)
		args = append(args, "%"+filter.Query+"%")
		argCount++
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

	var configs []*model.SystemConfig
	for rows.Next() {
		var config model.SystemConfig
		err := rows.Scan(&config.ID, &config.Key, &config.Value, &config.Type, &config.Category, &config.Description, &config.IsPublic, &config.IsEditable, &config.CreatedAt, &config.UpdatedAt)
		if err != nil {
			return nil, 0, err
		}
		configs = append(configs, &config)
	}

	var total int64
	r.db.QueryRow(context.Background(), `SELECT COUNT(*) FROM system_configs`).Scan(&total)

	return configs, total, rows.Err()
}

func (r *ConfigRepository) UpdateConfig(ctx context.Context, config *model.SystemConfig) error {
	query := `UPDATE system_configs SET value = $2, type = $3, category = $4, description = $5, is_public = $6, is_editable = $7, updated_at = $8 WHERE key = $1`
	_, err := r.db.Exec(ctx, query, config.Key, config.Value, config.Type, config.Category, config.Description, config.IsPublic, config.IsEditable, config.UpdatedAt)
	return err
}