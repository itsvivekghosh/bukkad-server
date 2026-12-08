package repository

import (
	"context"
	"fmt"
	"strings"

	"github.com/bhukkad/admin/internal/entity"
	"github.com/bhukkad/platform/database"
	"github.com/google/uuid"
)

const fraudReviewActionColumns = `id, event_id, admin_id, action, reason, created_at`

type FraudReviewRepository struct {
	db *database.Pool
}

func NewFraudReviewRepository(db *database.Pool) *FraudReviewRepository {
	return &FraudReviewRepository{db: db}
}

func scanFraudReviewAction(row interface{ Scan(...interface{}) error }) (*entity.FraudReviewAction, error) {
	var fra entity.FraudReviewAction
	err := row.Scan(
		&fra.ID, &fra.EventID, &fra.AdminID, &fra.Action, &fra.Reason, &fra.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &fra, nil
}

func (r *FraudReviewRepository) CreateReviewAction(ctx context.Context, fra *entity.FraudReviewAction) error {
	query := `INSERT INTO fraud_review_actions (` + fraudReviewActionColumns + `) VALUES ($1, $2, $3, $4, $5, $6)`
	_, err := r.db.Exec(ctx, query,
		fra.ID, fra.EventID, fra.AdminID, fra.Action, fra.Reason, fra.CreatedAt,
	)
	return err
}

func (r *FraudReviewRepository) GetReviewActionsByEvent(ctx context.Context, eventID uuid.UUID) ([]*entity.FraudReviewAction, error) {
	query := `SELECT ` + fraudReviewActionColumns + ` FROM fraud_review_actions WHERE event_id = $1 ORDER BY created_at DESC`
	rows, err := r.db.Query(ctx, query, eventID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var actions []*entity.FraudReviewAction
	for rows.Next() {
		fra, err := scanFraudReviewAction(rows)
		if err != nil {
			return nil, err
		}
		actions = append(actions, fra)
	}
	return actions, rows.Err()
}

func (r *FraudReviewRepository) GetReviewActionsByAdmin(ctx context.Context, adminID uuid.UUID, page, pageSize int) ([]*entity.FraudReviewAction, int64, error) {
	page, pageSize = normalizePagination(page, pageSize)

	query := `SELECT ` + fraudReviewActionColumns + ` FROM fraud_review_actions WHERE admin_id = $1 ORDER BY created_at DESC LIMIT $2 OFFSET $3`
	rows, err := r.db.Query(ctx, query, adminID, pageSize, (page-1)*pageSize)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var actions []*entity.FraudReviewAction
	for rows.Next() {
		fra, err := scanFraudReviewAction(rows)
		if err != nil {
			return nil, 0, err
		}
		actions = append(actions, fra)
	}

	var total int64
	r.db.QueryRow(ctx, `SELECT COUNT(*) FROM fraud_review_actions WHERE admin_id = $1`, adminID).Scan(&total)
	return actions, total, rows.Err()
}

func (r *FraudReviewRepository) ListReviewActions(ctx context.Context, eventID *uuid.UUID, adminID *uuid.UUID, page, pageSize int) ([]*entity.FraudReviewAction, int64, error) {
	page, pageSize = normalizePagination(page, pageSize)

	where := []string{"1=1"}
	args := []interface{}{}
	argCount := 0

	if eventID != nil {
		argCount++
		where = append(where, fmt.Sprintf("event_id = $%d", argCount))
		args = append(args, *eventID)
	}
	if adminID != nil {
		argCount++
		where = append(where, fmt.Sprintf("admin_id = $%d", argCount))
		args = append(args, *adminID)
	}

	whereClause := strings.Join(where, " AND ")

	var total int64
	countQuery := fmt.Sprintf(`SELECT COUNT(*) FROM fraud_review_actions WHERE %s`, whereClause)
	if err := r.db.QueryRow(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	query := fmt.Sprintf(
		`SELECT `+fraudReviewActionColumns+` FROM fraud_review_actions WHERE %s ORDER BY created_at DESC LIMIT $%d OFFSET $%d`,
		whereClause, argCount+1, argCount+2,
	)
	args = append(args, pageSize, (page-1)*pageSize)

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var actions []*entity.FraudReviewAction
	for rows.Next() {
		fra, err := scanFraudReviewAction(rows)
		if err != nil {
			return nil, 0, err
		}
		actions = append(actions, fra)
	}
	return actions, total, rows.Err()
}
