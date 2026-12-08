package repository

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/bhukkad/admin/internal/entity"
	"github.com/bhukkad/platform/database"
	"github.com/google/uuid"
)

const consentRecordColumns = `id, user_id, purpose, consented, consented_at, expires_at, legal_basis, withdrawn_at, created_at, updated_at`

type ConsentRepository struct {
	db *database.Pool
}

func NewConsentRepository(db *database.Pool) *ConsentRepository {
	return &ConsentRepository{db: db}
}

func scanConsentRecord(row interface{ Scan(...interface{}) error }) (*entity.ConsentRecord, error) {
	var cr entity.ConsentRecord
	err := row.Scan(
		&cr.ID, &cr.UserID, &cr.Purpose, &cr.Consented, &cr.ConsentedAt,
		&cr.ExpiresAt, &cr.LegalBasis, &cr.WithdrawnAt, &cr.CreatedAt, &cr.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &cr, nil
}

func (r *ConsentRepository) CreateConsent(ctx context.Context, cr *entity.ConsentRecord) error {
	query := `INSERT INTO consent_records (` + consentRecordColumns + `) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`
	_, err := r.db.Exec(ctx, query,
		cr.ID, cr.UserID, cr.Purpose, cr.Consented, cr.ConsentedAt,
		cr.ExpiresAt, cr.LegalBasis, cr.WithdrawnAt, cr.CreatedAt, cr.UpdatedAt,
	)
	return err
}

func (r *ConsentRepository) GetConsentByUserAndPurpose(ctx context.Context, userID uuid.UUID, purpose string) (*entity.ConsentRecord, error) {
	query := `SELECT ` + consentRecordColumns + ` FROM consent_records WHERE user_id = $1 AND purpose = $2`
	return scanConsentRecord(r.db.QueryRow(ctx, query, userID, purpose))
}

func (r *ConsentRepository) GetConsentsByUser(ctx context.Context, userID uuid.UUID) ([]*entity.ConsentRecord, error) {
	query := `SELECT ` + consentRecordColumns + ` FROM consent_records WHERE user_id = $1 ORDER BY created_at DESC`
	rows, err := r.db.Query(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var consents []*entity.ConsentRecord
	for rows.Next() {
		cr, err := scanConsentRecord(rows)
		if err != nil {
			return nil, err
		}
		consents = append(consents, cr)
	}
	return consents, rows.Err()
}

func (r *ConsentRepository) UpdateConsent(ctx context.Context, cr *entity.ConsentRecord) error {
	query := `UPDATE consent_records SET consented = $2, consented_at = $3, expires_at = $4, legal_basis = $5, withdrawn_at = $6, updated_at = $7 WHERE id = $1`
	_, err := r.db.Exec(ctx, query,
		cr.ID, cr.Consented, cr.ConsentedAt, cr.ExpiresAt, cr.LegalBasis, cr.WithdrawnAt, cr.UpdatedAt,
	)
	return err
}

func (r *ConsentRepository) WithdrawConsent(ctx context.Context, userID uuid.UUID, purpose string) error {
	query := `UPDATE consent_records SET consented = false, withdrawn_at = $1, updated_at = $1 WHERE user_id = $2 AND purpose = $3`
	now := time.Now()
	_, err := r.db.Exec(ctx, query, now, userID, purpose)
	return err
}

func (r *ConsentRepository) CheckConsentSatisfied(ctx context.Context, userID uuid.UUID, purpose string) (bool, error) {
	query := `SELECT EXISTS(SELECT 1 FROM consent_records WHERE user_id = $1 AND purpose = $2 AND consented = true AND (expires_at IS NULL OR expires_at > NOW()))`
	var satisfied bool
	err := r.db.QueryRow(ctx, query, userID, purpose).Scan(&satisfied)
	return satisfied, err
}

func (r *ConsentRepository) ListConsents(ctx context.Context, userID *uuid.UUID, purpose string, page, pageSize int) ([]*entity.ConsentRecord, int64, error) {
	page, pageSize = normalizePagination(page, pageSize)

	where := []string{"1=1"}
	args := []interface{}{}
	argCount := 0

	if userID != nil {
		argCount++
		where = append(where, fmt.Sprintf("user_id = $%d", argCount))
		args = append(args, *userID)
	}
	if purpose != "" {
		argCount++
		where = append(where, fmt.Sprintf("purpose = $%d", argCount))
		args = append(args, purpose)
	}

	whereClause := strings.Join(where, " AND ")

	var total int64
	countQuery := fmt.Sprintf(`SELECT COUNT(*) FROM consent_records WHERE %s`, whereClause)
	if err := r.db.QueryRow(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	query := fmt.Sprintf(
		`SELECT `+consentRecordColumns+` FROM consent_records WHERE %s ORDER BY created_at DESC LIMIT $%d OFFSET $%d`,
		whereClause, argCount+1, argCount+2,
	)
	args = append(args, pageSize, (page-1)*pageSize)

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var consents []*entity.ConsentRecord
	for rows.Next() {
		cr, err := scanConsentRecord(rows)
		if err != nil {
			return nil, 0, err
		}
		consents = append(consents, cr)
	}
	return consents, total, rows.Err()
}
