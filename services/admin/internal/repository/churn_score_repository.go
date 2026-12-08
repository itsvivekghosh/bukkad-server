package repository

import (
	"context"

	"github.com/bhukkad/admin/internal/entity"
	"github.com/bhukkad/platform/database"
	"github.com/google/uuid"
)

const churnScoreColumns = `id, user_id, score, risk_level, factors, last_order_at, total_orders, total_spent, created_at, updated_at`

type ChurnScoreRepository struct {
	db *database.Pool
}

func NewChurnScoreRepository(db *database.Pool) *ChurnScoreRepository {
	return &ChurnScoreRepository{db: db}
}

func scanChurnScore(row interface{ Scan(...interface{}) error }) (*entity.ChurnScore, error) {
	var cs entity.ChurnScore
	err := row.Scan(
		&cs.ID, &cs.UserID, &cs.Score, &cs.RiskLevel, &cs.Factors,
		&cs.LastOrderAt, &cs.TotalOrders, &cs.TotalSpent, &cs.CreatedAt, &cs.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &cs, nil
}

func (r *ChurnScoreRepository) CreateChurnScore(ctx context.Context, cs *entity.ChurnScore) error {
	query := `INSERT INTO churn_scores (` + churnScoreColumns + `) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`
	_, err := r.db.Exec(ctx, query,
		cs.ID, cs.UserID, cs.Score, cs.RiskLevel, cs.Factors,
		cs.LastOrderAt, cs.TotalOrders, cs.TotalSpent, cs.CreatedAt, cs.UpdatedAt,
	)
	return err
}

func (r *ChurnScoreRepository) GetChurnScoreByUserID(ctx context.Context, userID uuid.UUID) (*entity.ChurnScore, error) {
	query := `SELECT ` + churnScoreColumns + ` FROM churn_scores WHERE user_id = $1`
	return scanChurnScore(r.db.QueryRow(ctx, query, userID))
}

func (r *ChurnScoreRepository) UpdateChurnScore(ctx context.Context, cs *entity.ChurnScore) error {
	query := `UPDATE churn_scores SET score = $2, risk_level = $3, factors = $4, last_order_at = $5, total_orders = $6, total_spent = $7, updated_at = $8 WHERE id = $1`
	_, err := r.db.Exec(ctx, query,
		cs.ID, cs.Score, cs.RiskLevel, cs.Factors, cs.LastOrderAt, cs.TotalOrders, cs.TotalSpent, cs.UpdatedAt,
	)
	return err
}

func (r *ChurnScoreRepository) ListHighRiskChurn(ctx context.Context, limit int) ([]*entity.ChurnScore, error) {
	query := `SELECT ` + churnScoreColumns + ` FROM churn_scores WHERE risk_level IN ('high', 'critical') ORDER BY score DESC LIMIT $1`
	rows, err := r.db.Query(ctx, query, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var scores []*entity.ChurnScore
	for rows.Next() {
		cs, err := scanChurnScore(rows)
		if err != nil {
			return nil, err
		}
		scores = append(scores, cs)
	}
	return scores, rows.Err()
}

func (r *ChurnScoreRepository) ListChurnScores(ctx context.Context, page, pageSize int) ([]*entity.ChurnScore, int64, error) {
	page, pageSize = normalizePagination(page, pageSize)
	query := `SELECT ` + churnScoreColumns + ` FROM churn_scores ORDER BY score DESC LIMIT $1 OFFSET $2`
	rows, err := r.db.Query(ctx, query, pageSize, (page-1)*pageSize)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var scores []*entity.ChurnScore
	for rows.Next() {
		cs, err := scanChurnScore(rows)
		if err != nil {
			return nil, 0, err
		}
		scores = append(scores, cs)
	}

	var total int64
	r.db.QueryRow(ctx, `SELECT COUNT(*) FROM churn_scores`).Scan(&total)
	return scores, total, rows.Err()
}

func (r *ChurnScoreRepository) UpsertChurnScore(ctx context.Context, cs *entity.ChurnScore) error {
	query := `
		INSERT INTO churn_scores (` + churnScoreColumns + `)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		ON CONFLICT (user_id) DO UPDATE SET
			score = EXCLUDED.score,
			risk_level = EXCLUDED.risk_level,
			factors = EXCLUDED.factors,
			last_order_at = EXCLUDED.last_order_at,
			total_orders = EXCLUDED.total_orders,
			total_spent = EXCLUDED.total_spent,
			updated_at = EXCLUDED.updated_at
	`
	_, err := r.db.Exec(ctx, query,
		cs.ID, cs.UserID, cs.Score, cs.RiskLevel, cs.Factors,
		cs.LastOrderAt, cs.TotalOrders, cs.TotalSpent, cs.CreatedAt, cs.UpdatedAt,
	)
	return err
}

// RecomputeChurnScores recomputes churn scores for all users based on order history.
// This is a batch operation that should be run periodically.
func (r *ChurnScoreRepository) RecomputeChurnScores(ctx context.Context) error {
	query := `
		WITH user_stats AS (
			SELECT 
				customer_id as user_id,
				COUNT(*) as total_orders,
				COALESCE(SUM(total_amount), 0) as total_spent,
				MAX(created_at) as last_order_at
			FROM orders
			GROUP BY customer_id
		),
		churn_calc AS (
			SELECT
				user_id,
				total_orders,
				total_spent,
				last_order_at,
				CASE
					WHEN last_order_at IS NULL THEN 1.0
					WHEN last_order_at < NOW() - INTERVAL '90 days' THEN 0.9
					WHEN last_order_at < NOW() - INTERVAL '60 days' THEN 0.7
					WHEN last_order_at < NOW() - INTERVAL '30 days' THEN 0.5
					WHEN total_orders = 0 THEN 0.8
					WHEN total_orders < 3 THEN 0.4
					ELSE 0.1
				END as score,
				CASE
					WHEN last_order_at IS NULL THEN 'critical'
					WHEN last_order_at < NOW() - INTERVAL '90 days' THEN 'critical'
					WHEN last_order_at < NOW() - INTERVAL '60 days' THEN 'high'
					WHEN last_order_at < NOW() - INTERVAL '30 days' THEN 'medium'
					WHEN total_orders = 0 THEN 'high'
					WHEN total_orders < 3 THEN 'medium'
					ELSE 'low'
				END as risk_level,
				NOW() as created_at,
				NOW() as updated_at
			FROM user_stats
		)
		INSERT INTO churn_scores (id, user_id, score, risk_level, factors, last_order_at, total_orders, total_spent, created_at, updated_at)
		SELECT 
			gen_random_uuid(),
			user_id,
			score,
			risk_level,
			'[]'::jsonb,
			last_order_at,
			total_orders,
			total_spent,
			created_at,
			updated_at
		FROM churn_calc
		ON CONFLICT (user_id) DO UPDATE SET
			score = EXCLUDED.score,
			risk_level = EXCLUDED.risk_level,
			factors = EXCLUDED.factors,
			last_order_at = EXCLUDED.last_order_at,
			total_orders = EXCLUDED.total_orders,
			total_spent = EXCLUDED.total_spent,
			updated_at = EXCLUDED.updated_at
	`
	_, err := r.db.Exec(ctx, query)
	return err
}
