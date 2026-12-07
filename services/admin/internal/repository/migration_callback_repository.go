package repository

import (
	"context"
	"fmt"
	"strings"

	"github.com/bhukkad/admin/internal/model"
	"github.com/bhukkad/platform/database"
	"github.com/google/uuid"
)

const migrationCallbackColumns = `id, event, target, migration_count, migration, version, timestamp, created_at`

type MigrationCallbackRepository struct {
	db *database.Pool
}

func NewMigrationCallbackRepository(db *database.Pool) *MigrationCallbackRepository {
	return &MigrationCallbackRepository{db: db}
}

func (r *MigrationCallbackRepository) CreateMigrationCallback(ctx context.Context, callback *model.MigrationCallbackPayload) error {
	query := `
		INSERT INTO migration_callbacks (id, event, target, migration_count, migration, version, timestamp, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`
	_, err := r.db.Exec(ctx, query,
		callback.ID, callback.Event, callback.Target, callback.MigrationCount,
		callback.Migration, callback.Version, callback.Timestamp, callback.CreatedAt,
	)
	return err
}

func (r *MigrationCallbackRepository) GetMigrationCallback(ctx context.Context, id uuid.UUID) (*model.MigrationCallbackPayload, error) {
	query := `SELECT ` + migrationCallbackColumns + ` FROM migration_callbacks WHERE id = $1`
	var callback model.MigrationCallbackPayload
	err := r.db.QueryRow(ctx, query, id).Scan(
		&callback.ID, &callback.Event, &callback.Target, &callback.MigrationCount,
		&callback.Migration, &callback.Version, &callback.Timestamp, &callback.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &callback, nil
}

func (r *MigrationCallbackRepository) ListMigrationCallbacks(ctx context.Context, filter model.MigrationCallbackFilter) ([]*model.MigrationCallbackPayload, int64, error) {
	page, pageSize := normalizePagination(filter.Page, filter.PageSize)

	where := []string{"1=1"}
	args := []interface{}{}
	argCount := 0

	if filter.Event != nil {
		argCount++
		where = append(where, fmt.Sprintf("event = $%d", argCount))
		args = append(args, *filter.Event)
	}

	whereClause := strings.Join(where, " AND ")

	var total int64
	countQuery := fmt.Sprintf(`SELECT COUNT(*) FROM migration_callbacks WHERE %s`, whereClause)
	err := r.db.QueryRow(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	query := fmt.Sprintf(
		`SELECT %s FROM migration_callbacks WHERE %s ORDER BY timestamp DESC LIMIT $%d OFFSET $%d`,
		migrationCallbackColumns, whereClause, argCount+1, argCount+2,
	)
	args = append(args, pageSize, (page-1)*pageSize)

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var callbacks []*model.MigrationCallbackPayload
	for rows.Next() {
		var callback model.MigrationCallbackPayload
		err := rows.Scan(
			&callback.ID, &callback.Event, &callback.Target, &callback.MigrationCount,
			&callback.Migration, &callback.Version, &callback.Timestamp, &callback.CreatedAt,
		)
		if err != nil {
			return nil, 0, err
		}
		callbacks = append(callbacks, &callback)
	}

	return callbacks, total, rows.Err()
}