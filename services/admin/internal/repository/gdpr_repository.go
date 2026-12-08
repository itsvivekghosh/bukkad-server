package repository

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/bhukkad/admin/internal/model"
	"github.com/bhukkad/platform/database"
	"github.com/google/uuid"
)

const gdprRequestColumns = `id, request_type, customer_id, email, status, requested_at, processed_at, completed_at, data_provided, notes, rejection_reason, created_at, updated_at`

type GDPRRepository struct {
	db *database.Pool
}

func NewGDPRRepository(db *database.Pool) *GDPRRepository {
	return &GDPRRepository{db: db}
}

func (r *GDPRRepository) CreateGDPRRequest(ctx context.Context, req *model.GDPRRequest) error {
	query := `
		INSERT INTO gdpr_requests (id, request_type, customer_id, email, status, requested_at, processed_at, completed_at, data_provided, notes, rejection_reason, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
	`
	_, err := r.db.Exec(ctx, query,
		req.ID, req.RequestType, req.CustomerID, req.Email, req.Status,
		req.RequestedAt, req.ProcessedAt, req.CompletedAt, req.DataProvided,
		req.Notes, req.RejectionReason, req.CreatedAt, req.UpdatedAt,
	)
	return err
}

func (r *GDPRRepository) GetGDPRRequest(ctx context.Context, id uuid.UUID) (*model.GDPRRequest, error) {
	query := `SELECT ` + gdprRequestColumns + ` FROM gdpr_requests WHERE id = $1`
	var req model.GDPRRequest
	err := r.db.QueryRow(ctx, query, id).Scan(
		&req.ID, &req.RequestType, &req.CustomerID, &req.Email, &req.Status,
		&req.RequestedAt, &req.ProcessedAt, &req.CompletedAt, &req.DataProvided,
		&req.Notes, &req.RejectionReason, &req.CreatedAt, &req.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &req, nil
}

func (r *GDPRRepository) ListGDPRRequests(ctx context.Context, filter model.GDPRRequestFilter) ([]*model.GDPRRequest, int64, error) {
	page, pageSize := normalizePagination(filter.Page, filter.PageSize)

	where := []string{"1=1"}
	args := []interface{}{}
	argCount := 0

	if filter.RequestType != nil {
		argCount++
		where = append(where, fmt.Sprintf("request_type = $%d", argCount))
		args = append(args, *filter.RequestType)
	}
	if filter.Status != nil {
		argCount++
		where = append(where, fmt.Sprintf("status = $%d", argCount))
		args = append(args, *filter.Status)
	}
	if filter.CustomerID != nil {
		argCount++
		where = append(where, fmt.Sprintf("customer_id = $%d", argCount))
		args = append(args, *filter.CustomerID)
	}

	whereClause := strings.Join(where, " AND ")

	var total int64
	countQuery := fmt.Sprintf(`SELECT COUNT(*) FROM gdpr_requests WHERE %s`, whereClause)
	err := r.db.QueryRow(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	query := fmt.Sprintf(
		`SELECT %s FROM gdpr_requests WHERE %s ORDER BY requested_at DESC LIMIT $%d OFFSET $%d`,
		gdprRequestColumns, whereClause, argCount+1, argCount+2,
	)
	args = append(args, pageSize, (page-1)*pageSize)

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var requests []*model.GDPRRequest
	for rows.Next() {
		var req model.GDPRRequest
		err := rows.Scan(
			&req.ID, &req.RequestType, &req.CustomerID, &req.Email, &req.Status,
			&req.RequestedAt, &req.ProcessedAt, &req.CompletedAt, &req.DataProvided,
			&req.Notes, &req.RejectionReason, &req.CreatedAt, &req.UpdatedAt,
		)
		if err != nil {
			return nil, 0, err
		}
		requests = append(requests, &req)
	}

	return requests, total, rows.Err()
}

func (r *GDPRRepository) UpdateGDPRRequest(ctx context.Context, req *model.GDPRRequest) error {
	query := `
		UPDATE gdpr_requests SET
			request_type = $2, customer_id = $3, email = $4, status = $5,
			requested_at = $6, processed_at = $7, completed_at = $8,
			data_provided = $9, notes = $10, rejection_reason = $11, updated_at = $12
		WHERE id = $1
	`
	_, err := r.db.Exec(ctx, query,
		req.ID, req.RequestType, req.CustomerID, req.Email, req.Status,
		req.RequestedAt, req.ProcessedAt, req.CompletedAt, req.DataProvided,
		req.Notes, req.RejectionReason, time.Now(),
	)
	return err
}

const gdprRetentionPolicyColumns = `id, entity_type, retention_days, description, is_active, created_by, created_at, updated_at`

func (r *GDPRRepository) CreateRetentionPolicy(ctx context.Context, policy *model.GDPRRetentionPolicy) error {
	query := `
		INSERT INTO gdpr_retention_policies (id, entity_type, retention_days, description, is_active, created_by, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`
	_, err := r.db.Exec(ctx, query,
		policy.ID, policy.EntityType, policy.RetentionDays, policy.Description,
		policy.IsActive, policy.CreatedBy, policy.CreatedAt, policy.UpdatedAt,
	)
	return err
}

func (r *GDPRRepository) GetRetentionPolicy(ctx context.Context, id uuid.UUID) (*model.GDPRRetentionPolicy, error) {
	query := `SELECT ` + gdprRetentionPolicyColumns + ` FROM gdpr_retention_policies WHERE id = $1`
	var policy model.GDPRRetentionPolicy
	err := r.db.QueryRow(ctx, query, id).Scan(
		&policy.ID, &policy.EntityType, &policy.RetentionDays, &policy.Description,
		&policy.IsActive, &policy.CreatedBy, &policy.CreatedAt, &policy.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &policy, nil
}

func (r *GDPRRepository) ListRetentionPolicies(ctx context.Context, filter model.DataRetentionPolicyFilter) ([]*model.GDPRRetentionPolicy, int64, error) {
	page, pageSize := normalizePagination(filter.Page, filter.PageSize)

	where := []string{"1=1"}
	args := []interface{}{}
	argCount := 0

	if filter.EntityType != nil {
		argCount++
		where = append(where, fmt.Sprintf("entity_type = $%d", argCount))
		args = append(args, *filter.EntityType)
	}
	if filter.IsActive != nil {
		argCount++
		where = append(where, fmt.Sprintf("is_active = $%d", argCount))
		args = append(args, *filter.IsActive)
	}

	whereClause := strings.Join(where, " AND ")

	var total int64
	countQuery := fmt.Sprintf(`SELECT COUNT(*) FROM gdpr_retention_policies WHERE %s`, whereClause)
	err := r.db.QueryRow(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	query := fmt.Sprintf(
		`SELECT %s FROM gdpr_retention_policies WHERE %s ORDER BY created_at DESC LIMIT $%d OFFSET $%d`,
		gdprRetentionPolicyColumns, whereClause, argCount+1, argCount+2,
	)
	args = append(args, pageSize, (page-1)*pageSize)

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var policies []*model.GDPRRetentionPolicy
	for rows.Next() {
		var policy model.GDPRRetentionPolicy
		err := rows.Scan(
			&policy.ID, &policy.EntityType, &policy.RetentionDays, &policy.Description,
			&policy.IsActive, &policy.CreatedBy, &policy.CreatedAt, &policy.UpdatedAt,
		)
		if err != nil {
			return nil, 0, err
		}
		policies = append(policies, &policy)
	}

	return policies, total, rows.Err()
}

func (r *GDPRRepository) UpdateRetentionPolicy(ctx context.Context, policy *model.GDPRRetentionPolicy) error {
	query := `
		UPDATE gdpr_retention_policies SET
			entity_type = $2, retention_days = $3, description = $4,
			is_active = $5, updated_at = $6
		WHERE id = $1
	`
	_, err := r.db.Exec(ctx, query,
		policy.ID, policy.EntityType, policy.RetentionDays, policy.Description,
		policy.IsActive, time.Now(),
	)
	return err
}

const dataExportJobColumns = `id, gdpr_request_id, entity_type, format, status, file_path, file_size, record_count, error_message, started_at, completed_at, created_at, updated_at`

func (r *GDPRRepository) CreateDataExportJob(ctx context.Context, job *model.DataExportJob) error {
	query := `
		INSERT INTO data_export_jobs (id, gdpr_request_id, entity_type, format, status, file_path, file_size, record_count, error_message, started_at, completed_at, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
	`
	_, err := r.db.Exec(ctx, query,
		job.ID, job.GDPRRequestID, job.EntityType, job.Format, job.Status,
		job.FilePath, job.FileSize, job.RecordCount, job.ErrorMessage,
		job.StartedAt, job.CompletedAt, job.CreatedAt, job.UpdatedAt,
	)
	return err
}

func (r *GDPRRepository) GetDataExportJob(ctx context.Context, id uuid.UUID) (*model.DataExportJob, error) {
	query := `SELECT ` + dataExportJobColumns + ` FROM data_export_jobs WHERE id = $1`
	var job model.DataExportJob
	err := r.db.QueryRow(ctx, query, id).Scan(
		&job.ID, &job.GDPRRequestID, &job.EntityType, &job.Format, &job.Status,
		&job.FilePath, &job.FileSize, &job.RecordCount, &job.ErrorMessage,
		&job.StartedAt, &job.CompletedAt, &job.CreatedAt, &job.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &job, nil
}

func (r *GDPRRepository) ListDataExportJobs(ctx context.Context, filter model.DataExportJobFilter) ([]*model.DataExportJob, int64, error) {
	page, pageSize := normalizePagination(filter.Page, filter.PageSize)

	where := []string{"1=1"}
	args := []interface{}{}
	argCount := 0

	if filter.EntityType != nil {
		argCount++
		where = append(where, fmt.Sprintf("entity_type = $%d", argCount))
		args = append(args, *filter.EntityType)
	}
	if filter.Status != nil {
		argCount++
		where = append(where, fmt.Sprintf("status = $%d", argCount))
		args = append(args, *filter.Status)
	}

	whereClause := strings.Join(where, " AND ")

	var total int64
	countQuery := fmt.Sprintf(`SELECT COUNT(*) FROM data_export_jobs WHERE %s`, whereClause)
	err := r.db.QueryRow(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	query := fmt.Sprintf(
		`SELECT %s FROM data_export_jobs WHERE %s ORDER BY created_at DESC LIMIT $%d OFFSET $%d`,
		dataExportJobColumns, whereClause, argCount+1, argCount+2,
	)
	args = append(args, pageSize, (page-1)*pageSize)

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var jobs []*model.DataExportJob
	for rows.Next() {
		var job model.DataExportJob
		err := rows.Scan(
			&job.ID, &job.GDPRRequestID, &job.EntityType, &job.Format, &job.Status,
			&job.FilePath, &job.FileSize, &job.RecordCount, &job.ErrorMessage,
			&job.StartedAt, &job.CompletedAt, &job.CreatedAt, &job.UpdatedAt,
		)
		if err != nil {
			return nil, 0, err
		}
		jobs = append(jobs, &job)
	}

	return jobs, total, rows.Err()
}

func (r *GDPRRepository) UpdateDataExportJob(ctx context.Context, job *model.DataExportJob) error {
	query := `
		UPDATE data_export_jobs SET
			entity_type = $2, format = $3, status = $4, file_path = $5,
			file_size = $6, record_count = $7, error_message = $8,
			started_at = $9, completed_at = $10, updated_at = $11
		WHERE id = $1
	`
	_, err := r.db.Exec(ctx, query,
		job.ID, job.EntityType, job.Format, job.Status, job.FilePath,
		job.FileSize, job.RecordCount, job.ErrorMessage,
		job.StartedAt, job.CompletedAt, time.Now(),
	)
	return err
}