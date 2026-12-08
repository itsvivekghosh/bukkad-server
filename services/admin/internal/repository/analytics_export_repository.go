package repository

import (
	"context"
	"fmt"
	"strings"

	"github.com/bhukkad/admin/internal/entity"
	"github.com/bhukkad/platform/database"
	"github.com/google/uuid"
)

const analyticsExportTaskColumns = `id, type, status, filter_json, file_path, file_size, record_count, error_message, started_at, completed_at, created_at, updated_at`

type AnalyticsExportRepository struct {
	db *database.Pool
}

func NewAnalyticsExportRepository(db *database.Pool) *AnalyticsExportRepository {
	return &AnalyticsExportRepository{db: db}
}

func scanAnalyticsExportTask(row interface{ Scan(...interface{}) error }) (*entity.AnalyticsExportTask, error) {
	var task entity.AnalyticsExportTask
	err := row.Scan(
		&task.ID, &task.Type, &task.Status, &task.FilterJSON, &task.FilePath,
		&task.FileSize, &task.RecordCount, &task.ErrorMsg, &task.StartedAt,
		&task.CompletedAt, &task.CreatedAt, &task.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &task, nil
}

func (r *AnalyticsExportRepository) CreateExportTask(ctx context.Context, task *entity.AnalyticsExportTask) error {
	query := `INSERT INTO analytics_export_tasks (` + analyticsExportTaskColumns + `) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)`
	_, err := r.db.Exec(ctx, query,
		task.ID, task.Type, task.Status, task.FilterJSON, task.FilePath,
		task.FileSize, task.RecordCount, task.ErrorMsg, task.StartedAt,
		task.CompletedAt, task.CreatedAt, task.UpdatedAt,
	)
	return err
}

func (r *AnalyticsExportRepository) GetExportTask(ctx context.Context, id uuid.UUID) (*entity.AnalyticsExportTask, error) {
	query := `SELECT ` + analyticsExportTaskColumns + ` FROM analytics_export_tasks WHERE id = $1`
	return scanAnalyticsExportTask(r.db.QueryRow(ctx, query, id))
}

func (r *AnalyticsExportRepository) UpdateExportTask(ctx context.Context, task *entity.AnalyticsExportTask) error {
	query := `UPDATE analytics_export_tasks SET status = $2, filter_json = $3, file_path = $4, file_size = $5, record_count = $6, error_message = $7, started_at = $8, completed_at = $9, updated_at = $10 WHERE id = $1`
	_, err := r.db.Exec(ctx, query,
		task.ID, task.Status, task.FilterJSON, task.FilePath, task.FileSize,
		task.RecordCount, task.ErrorMsg, task.StartedAt, task.CompletedAt, task.UpdatedAt,
	)
	return err
}

func (r *AnalyticsExportRepository) ListExportTasks(ctx context.Context, taskType string, page, pageSize int) ([]*entity.AnalyticsExportTask, int64, error) {
	page, pageSize = normalizePagination(page, pageSize)

	where := []string{"1=1"}
	args := []interface{}{}
	argCount := 0

	if taskType != "" {
		argCount++
		where = append(where, fmt.Sprintf("type = $%d", argCount))
		args = append(args, taskType)
	}

	whereClause := strings.Join(where, " AND ")

	var total int64
	countQuery := fmt.Sprintf(`SELECT COUNT(*) FROM analytics_export_tasks WHERE %s`, whereClause)
	if err := r.db.QueryRow(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	query := fmt.Sprintf(
		`SELECT `+analyticsExportTaskColumns+` FROM analytics_export_tasks WHERE %s ORDER BY created_at DESC LIMIT $%d OFFSET $%d`,
		whereClause, argCount+1, argCount+2,
	)
	args = append(args, pageSize, (page-1)*pageSize)

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var tasks []*entity.AnalyticsExportTask
	for rows.Next() {
		task, err := scanAnalyticsExportTask(rows)
		if err != nil {
			return nil, 0, err
		}
		tasks = append(tasks, task)
	}
	return tasks, total, rows.Err()
}
