package repository

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

type FraudRepository struct {
	db *pgxpool.Pool
}

func NewFraudRepository(db *pgxpool.Pool) *FraudRepository {
	return &FraudRepository{db: db}
}

func (r *FraudRepository) Create(ctx context.Context, f *FraudCase) error {
	_, err := r.db.Exec(ctx, `
		INSERT INTO fraud_cases (id, user_id, order_id, type, score, severity, status, evidence, created_at, updated_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)`,
		f.ID, f.UserID, f.OrderID, f.Type, f.Score, f.Severity, f.Status, f.Evidence, f.CreatedAt, f.UpdatedAt)
	return err
}

func (r *FraudRepository) GetByID(ctx context.Context, id string) (*FraudCase, error) {
	var f FraudCase
	err := r.db.QueryRow(ctx, `
		SELECT id, user_id, order_id, type, score, severity, status, evidence, created_at, updated_at
		FROM fraud_cases WHERE id = $1`, id).Scan(
		&f.ID, &f.UserID, &f.OrderID, &f.Type, &f.Score, &f.Severity, &f.Status, &f.Evidence, &f.CreatedAt, &f.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &f, nil
}

func (r *FraudRepository) Update(ctx context.Context, f *FraudCase) error {
	_, err := r.db.Exec(ctx, `
		UPDATE fraud_cases SET order_id = $2, type = $3, score = $4, severity = $5, status = $6, evidence = $7, updated_at = $8
		WHERE id = $1`,
		f.ID, f.OrderID, f.Type, f.Score, f.Severity, f.Status, f.Evidence, f.UpdatedAt)
	return err
}

func (r *FraudRepository) ListByUser(ctx context.Context, userID string) ([]*FraudCase, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, user_id, order_id, type, score, severity, status, evidence, created_at, updated_at
		FROM fraud_cases WHERE user_id = $1 ORDER BY created_at DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var cases []*FraudCase
	for rows.Next() {
		var f FraudCase
		if err := rows.Scan(&f.ID, &f.UserID, &f.OrderID, &f.Type, &f.Score, &f.Severity, &f.Status, &f.Evidence, &f.CreatedAt, &f.UpdatedAt); err != nil {
			return nil, err
		}
		cases = append(cases, &f)
	}
	return cases, nil
}

func (r *FraudRepository) ListByStatus(ctx context.Context, status string) ([]*FraudCase, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, user_id, order_id, type, score, severity, status, evidence, created_at, updated_at
		FROM fraud_cases WHERE status = $1 ORDER BY created_at DESC`, status)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var cases []*FraudCase
	for rows.Next() {
		var f FraudCase
		if err := rows.Scan(&f.ID, &f.UserID, &f.OrderID, &f.Type, &f.Score, &f.Severity, &f.Status, &f.Evidence, &f.CreatedAt, &f.UpdatedAt); err != nil {
			return nil, err
		}
		cases = append(cases, &f)
	}
	return cases, nil
}

func (r *FraudRepository) ListAll(ctx context.Context, limit int) ([]*FraudCase, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, user_id, order_id, type, score, severity, status, evidence, created_at, updated_at
		FROM fraud_cases ORDER BY created_at DESC LIMIT $1`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var cases []*FraudCase
	for rows.Next() {
		var f FraudCase
		if err := rows.Scan(&f.ID, &f.UserID, &f.OrderID, &f.Type, &f.Score, &f.Severity, &f.Status, &f.Evidence, &f.CreatedAt, &f.UpdatedAt); err != nil {
			return nil, err
		}
		cases = append(cases, &f)
	}
	return cases, nil
}
