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

const tenantMeteringColumns = `id, tenant_id, metric, count, timestamp, created_at`

type TenantMeteringRepository struct {
	db *database.Pool
}

func NewTenantMeteringRepository(db *database.Pool) *TenantMeteringRepository {
	return &TenantMeteringRepository{db: db}
}

func (r *TenantMeteringRepository) CreateMeteringRecord(ctx context.Context, record *model.TenantMeteringRecord) error {
	query := `
		INSERT INTO tenant_metering (id, tenant_id, metric, count, timestamp, created_at)
		VALUES ($1, $2, $3, $4, $5, $6)
	`
	_, err := r.db.Exec(ctx, query,
		record.ID, record.TenantID, record.Metric, record.Count,
		record.Timestamp, record.CreatedAt,
	)
	return err
}

func (r *TenantMeteringRepository) GetMeteringRecord(ctx context.Context, id uuid.UUID) (*model.TenantMeteringRecord, error) {
	query := `SELECT ` + tenantMeteringColumns + ` FROM tenant_metering WHERE id = $1`
	var record model.TenantMeteringRecord
	err := r.db.QueryRow(ctx, query, id).Scan(
		&record.ID, &record.TenantID, &record.Metric, &record.Count,
		&record.Timestamp, &record.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &record, nil
}

func (r *TenantMeteringRepository) ListMeteringRecords(ctx context.Context, filter model.TenantMeteringFilter) ([]*model.TenantMeteringRecord, int64, error) {
	page, pageSize := normalizePagination(filter.Page, filter.PageSize)

	where := []string{"1=1"}
	args := []interface{}{}
	argCount := 0

	if filter.TenantID != nil {
		argCount++
		where = append(where, fmt.Sprintf("tenant_id = $%d", argCount))
		args = append(args, *filter.TenantID)
	}
	if filter.Metric != nil {
		argCount++
		where = append(where, fmt.Sprintf("metric = $%d", argCount))
		args = append(args, *filter.Metric)
	}

	whereClause := strings.Join(where, " AND ")

	var total int64
	countQuery := fmt.Sprintf(`SELECT COUNT(*) FROM tenant_metering WHERE %s`, whereClause)
	err := r.db.QueryRow(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	query := fmt.Sprintf(
		`SELECT `+tenantMeteringColumns+` FROM tenant_metering WHERE %s ORDER BY timestamp DESC LIMIT $%d OFFSET $%d`,
		whereClause, argCount+1, argCount+2,
	)
	args = append(args, pageSize, (page-1)*pageSize)

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var records []*model.TenantMeteringRecord
	for rows.Next() {
		var record model.TenantMeteringRecord
		err := rows.Scan(
			&record.ID, &record.TenantID, &record.Metric, &record.Count,
			&record.Timestamp, &record.CreatedAt,
		)
		if err != nil {
			return nil, 0, err
		}
		records = append(records, &record)
	}

	return records, total, rows.Err()
}

func (r *TenantMeteringRepository) CheckAndConsumeQuota(ctx context.Context, req *model.TenantQuotaCheckRequest) (*model.TenantQuotaCheckResponse, error) {
	return &model.TenantQuotaCheckResponse{
		Allowed:   true,
		Current:   0,
		Limit:     req.Limit,
		Remaining: req.Limit,
		WindowMs:  req.WindowMs,
		ResetAt:   time.Now().Add(time.Duration(req.WindowMs) * time.Millisecond).UnixMilli(),
	}, nil
}