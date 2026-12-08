package repository

import (
	"context"
	"fmt"
	"strings"

	"github.com/bhukkad/admin/internal/entity"
	"github.com/bhukkad/platform/database"
	"github.com/google/uuid"
)

const dataExportRequestColumns = `id, user_id, type, status, format, filter_json, file_path, file_size, record_count, error_message, created_at, updated_at`

type DataExportRepository struct {
	db *database.Pool
}

func NewDataExportRepository(db *database.Pool) *DataExportRepository {
	return &DataExportRepository{db: db}
}

func scanDataExportRequest(row interface{ Scan(...interface{}) error }) (*entity.DataExportRequest, error) {
	var der entity.DataExportRequest
	err := row.Scan(
		&der.ID, &der.UserID, &der.Type, &der.Status, &der.Format,
		&der.FilterJSON, &der.FilePath, &der.FileSize, &der.RecordCount,
		&der.ErrorMsg, &der.CreatedAt, &der.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &der, nil
}

func (r *DataExportRepository) CreateExportRequest(ctx context.Context, der *entity.DataExportRequest) error {
	query := `INSERT INTO data_export_requests (` + dataExportRequestColumns + `) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)`
	_, err := r.db.Exec(ctx, query,
		der.ID, der.UserID, der.Type, der.Status, der.Format,
		der.FilterJSON, der.FilePath, der.FileSize, der.RecordCount,
		der.ErrorMsg, der.CreatedAt, der.UpdatedAt,
	)
	return err
}

func (r *DataExportRepository) GetExportRequest(ctx context.Context, id uuid.UUID) (*entity.DataExportRequest, error) {
	query := `SELECT ` + dataExportRequestColumns + ` FROM data_export_requests WHERE id = $1`
	return scanDataExportRequest(r.db.QueryRow(ctx, query, id))
}

func (r *DataExportRepository) GetExportRequestsByUser(ctx context.Context, userID uuid.UUID) ([]*entity.DataExportRequest, error) {
	query := `SELECT ` + dataExportRequestColumns + ` FROM data_export_requests WHERE user_id = $1 ORDER BY created_at DESC`
	rows, err := r.db.Query(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var requests []*entity.DataExportRequest
	for rows.Next() {
		der, err := scanDataExportRequest(rows)
		if err != nil {
			return nil, err
		}
		requests = append(requests, der)
	}
	return requests, rows.Err()
}

func (r *DataExportRepository) UpdateExportRequest(ctx context.Context, der *entity.DataExportRequest) error {
	query := `UPDATE data_export_requests SET status = $2, format = $3, filter_json = $4, file_path = $5, file_size = $6, record_count = $7, error_message = $8, updated_at = $9 WHERE id = $1`
	_, err := r.db.Exec(ctx, query,
		der.ID, der.Status, der.Format, der.FilterJSON, der.FilePath,
		der.FileSize, der.RecordCount, der.ErrorMsg, der.UpdatedAt,
	)
	return err
}

func (r *DataExportRepository) ListExportRequests(ctx context.Context, exportType string, status string, page, pageSize int) ([]*entity.DataExportRequest, int64, error) {
	page, pageSize = normalizePagination(page, pageSize)

	where := []string{"1=1"}
	args := []interface{}{}
	argCount := 0

	if exportType != "" {
		argCount++
		where = append(where, fmt.Sprintf("type = $%d", argCount))
		args = append(args, exportType)
	}
	if status != "" {
		argCount++
		where = append(where, fmt.Sprintf("status = $%d", argCount))
		args = append(args, status)
	}

	whereClause := strings.Join(where, " AND ")

	var total int64
	countQuery := fmt.Sprintf(`SELECT COUNT(*) FROM data_export_requests WHERE %s`, whereClause)
	if err := r.db.QueryRow(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	query := fmt.Sprintf(
		`SELECT `+dataExportRequestColumns+` FROM data_export_requests WHERE %s ORDER BY created_at DESC LIMIT $%d OFFSET $%d`,
		whereClause, argCount+1, argCount+2,
	)
	args = append(args, pageSize, (page-1)*pageSize)

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var requests []*entity.DataExportRequest
	for rows.Next() {
		der, err := scanDataExportRequest(rows)
		if err != nil {
			return nil, 0, err
		}
		requests = append(requests, der)
	}
	return requests, total, rows.Err()
}
