package repository

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type LoyaltyReconciliationRepository struct {
	db *pgxpool.Pool
}

func NewLoyaltyReconciliationRepository(db *pgxpool.Pool) *LoyaltyReconciliationRepository {
	return &LoyaltyReconciliationRepository{db: db}
}

func (r *LoyaltyReconciliationRepository) Create(ctx context.Context, l *LoyaltyReconciliation) error {
	_, err := r.db.Exec(ctx, `
		INSERT INTO loyalty_reconciliations (id, user_id, expected_points, actual_points, difference, status, created_at, resolved_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8)`,
		l.ID, l.UserID, l.ExpectedPoints, l.ActualPoints, l.Difference, l.Status, l.CreatedAt, l.ResolvedAt)
	return err
}

func (r *LoyaltyReconciliationRepository) GetByUserID(ctx context.Context, userID string) ([]*LoyaltyReconciliation, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, user_id, expected_points, actual_points, difference, status, created_at, resolved_at
		FROM loyalty_reconciliations WHERE user_id = $1 ORDER BY created_at DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var recs []*LoyaltyReconciliation
	for rows.Next() {
		var l LoyaltyReconciliation
		if err := rows.Scan(&l.ID, &l.UserID, &l.ExpectedPoints, &l.ActualPoints, &l.Difference, &l.Status, &l.CreatedAt, &l.ResolvedAt); err != nil {
			return nil, err
		}
		recs = append(recs, &l)
	}
	return recs, nil
}

func (r *LoyaltyReconciliationRepository) UpdateStatus(ctx context.Context, id, status string, resolvedAt *time.Time) error {
	_, err := r.db.Exec(ctx, `
		UPDATE loyalty_reconciliations SET status = $2, resolved_at = $3 WHERE id = $1`, id, status, resolvedAt)
	return err
}

func (r *LoyaltyReconciliationRepository) GetByID(ctx context.Context, id string) (*LoyaltyReconciliation, error) {
	var l LoyaltyReconciliation
	err := r.db.QueryRow(ctx, `
		SELECT id, user_id, expected_points, actual_points, difference, status, created_at, resolved_at
		FROM loyalty_reconciliations WHERE id = $1`, id).Scan(
		&l.ID, &l.UserID, &l.ExpectedPoints, &l.ActualPoints, &l.Difference, &l.Status, &l.CreatedAt, &l.ResolvedAt)
	if err != nil {
		return nil, err
	}
	return &l, nil
}

func (r *LoyaltyReconciliationRepository) GetByStatus(ctx context.Context, status string, limit int) ([]*LoyaltyReconciliation, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, user_id, expected_points, actual_points, difference, status, created_at, resolved_at
		FROM loyalty_reconciliations WHERE status = $1 ORDER BY created_at DESC LIMIT $2`, status, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var recs []*LoyaltyReconciliation
	for rows.Next() {
		var l LoyaltyReconciliation
		if err := rows.Scan(&l.ID, &l.UserID, &l.ExpectedPoints, &l.ActualPoints, &l.Difference, &l.Status, &l.CreatedAt, &l.ResolvedAt); err != nil {
			return nil, err
		}
		recs = append(recs, &l)
	}
	return recs, nil
}