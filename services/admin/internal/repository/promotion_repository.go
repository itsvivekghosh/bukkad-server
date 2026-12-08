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

const promotionColumns = `id, name, description, type, value, min_order, max_discount, start_date, end_date, status, created_at, updated_at`

type PromotionRepository struct {
	db *database.Pool
}

func NewPromotionRepository(db *database.Pool) *PromotionRepository {
	return &PromotionRepository{db: db}
}

func scanPromotion(row interface{ Scan(...interface{}) error }) (*model.Promotion, error) {
	var p model.Promotion
	err := row.Scan(
		&p.ID, &p.Name, &p.Description, &p.Type, &p.Value,
		&p.MinOrder, &p.MaxDiscount, &p.StartDate, &p.EndDate, &p.Status,
		&p.CreatedAt, &p.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *PromotionRepository) CreatePromotion(ctx context.Context, p *model.Promotion) error {
	query := `INSERT INTO promotions (` + promotionColumns + `) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)`
	_, err := r.db.Exec(ctx, query,
		p.ID, p.Name, p.Description, p.Type, p.Value,
		p.MinOrder, p.MaxDiscount, p.StartDate, p.EndDate, p.Status,
		p.CreatedAt, p.UpdatedAt,
	)
	return err
}

func (r *PromotionRepository) GetPromotionByID(ctx context.Context, id uuid.UUID) (*model.Promotion, error) {
	query := `SELECT ` + promotionColumns + ` FROM promotions WHERE id = $1`
	return scanPromotion(r.db.QueryRow(ctx, query, id))
}

func (r *PromotionRepository) ListPromotions(ctx context.Context, page, pageSize int, status string) ([]*model.Promotion, int64, error) {
	page, pageSize = normalizePagination(page, pageSize)

	where := []string{"1=1"}
	args := []interface{}{}
	argCount := 0

	if status != "" {
		argCount++
		where = append(where, fmt.Sprintf("status = $%d", argCount))
		args = append(args, status)
	}

	whereClause := strings.Join(where, " AND ")

	var total int64
	countQuery := fmt.Sprintf(`SELECT COUNT(*) FROM promotions WHERE %s`, whereClause)
	if err := r.db.QueryRow(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	query := fmt.Sprintf(
		`SELECT `+promotionColumns+` FROM promotions WHERE %s ORDER BY created_at DESC LIMIT $%d OFFSET $%d`,
		whereClause, argCount+1, argCount+2,
	)
	args = append(args, pageSize, (page-1)*pageSize)

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var promotions []*model.Promotion
	for rows.Next() {
		p, err := scanPromotion(rows)
		if err != nil {
			return nil, 0, err
		}
		promotions = append(promotions, p)
	}
	return promotions, total, rows.Err()
}

func (r *PromotionRepository) UpdatePromotion(ctx context.Context, p *model.Promotion) error {
	query := `UPDATE promotions SET name = $2, description = $3, type = $4, value = $5, min_order = $6, max_discount = $7, start_date = $8, end_date = $9, status = $10, updated_at = $11 WHERE id = $1`
	_, err := r.db.Exec(ctx, query,
		p.ID, p.Name, p.Description, p.Type, p.Value,
		p.MinOrder, p.MaxDiscount, p.StartDate, p.EndDate, p.Status,
		time.Now(),
	)
	return err
}

func (r *PromotionRepository) DeletePromotion(ctx context.Context, id uuid.UUID) error {
	query := `DELETE FROM promotions WHERE id = $1`
	_, err := r.db.Exec(ctx, query, id)
	return err
}

func (r *PromotionRepository) SetPromotionStatus(ctx context.Context, id uuid.UUID, status string) error {
	query := `UPDATE promotions SET status = $2, updated_at = $3 WHERE id = $1`
	_, err := r.db.Exec(ctx, query, id, status, time.Now())
	return err
}
