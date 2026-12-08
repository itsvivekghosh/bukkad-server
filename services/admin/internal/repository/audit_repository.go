package repository

import (
	"context"
	"fmt"

	"github.com/bhukkad/admin/internal/model"
	"github.com/bhukkad/platform/database"
)

type AuditRepository struct {
	db *database.Pool
}

func NewAuditRepository(db *database.Pool) *AuditRepository {
	return &AuditRepository{db: db}
}

func (r *AuditRepository) CreateAuditLog(ctx context.Context, log *model.AuditLog) error {
	query := `INSERT INTO audit_logs (id, user_id, action, entity_type, entity_id, old_values, new_values, ip_address, user_agent, created_at) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`
	_, err := r.db.Exec(ctx, query, log.ID, log.AdminUserID, log.Action, log.EntityType, log.EntityID, log.OldValues, log.NewValues, log.IPAddress, log.UserAgent, log.CreatedAt)
	return err
}

func (r *AuditRepository) GetAuditLogs(ctx context.Context, filter model.AdminSearchFilter) ([]*model.AuditLog, int64, error) {
	query := `SELECT id, user_id, action, entity_type, entity_id, old_values, new_values, ip_address, user_agent, created_at FROM audit_logs WHERE 1=1`
	
	args := []interface{}{}
	argCount := 0

	if filter.Query != "" {
		argCount++
		query += fmt.Sprintf(" AND (action ILIKE $%d OR entity_type ILIKE $%d)", argCount, argCount)
		args = append(args, "%"+filter.Query+"%")
	}

	if filter.UserID != nil {
		argCount++
		query += fmt.Sprintf(" AND user_id = $%d", argCount)
		args = append(args, *filter.UserID)
	}

	if filter.Status != nil {
		argCount++
		query += fmt.Sprintf(" AND action = $%d", argCount)
		args = append(args, *filter.Status)
	}

	query += " ORDER BY created_at DESC"
	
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

	var logs []*model.AuditLog
	for rows.Next() {
		var log model.AuditLog
		err := rows.Scan(&log.ID, &log.AdminUserID, &log.Action, &log.EntityType, &log.EntityID, &log.OldValues, &log.NewValues, &log.IPAddress, &log.UserAgent, &log.CreatedAt)
		if err != nil {
			return nil, 0, err
		}
		logs = append(logs, &log)
	}

	var total int64
	r.db.QueryRow(ctx, `SELECT COUNT(*) FROM audit_logs`).Scan(&total)

	return logs, total, rows.Err()
}