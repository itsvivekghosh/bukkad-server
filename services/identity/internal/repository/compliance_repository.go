package repository

import (
	"context"
	"time"

	"github.com/bhukkad/identity/internal/model"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ComplianceRepository struct {
	db *pgxpool.Pool
}

func NewComplianceRepository(db *pgxpool.Pool) *ComplianceRepository {
	return &ComplianceRepository{db: db}
}

func (r *ComplianceRepository) ListConsents(ctx context.Context, userID string) ([]*model.UserConsent, error) {
	var rows pgx.Rows
	var queryErr error
	if userID != "" {
		rows, queryErr = r.db.Query(ctx,
			`SELECT id, user_id, purpose, consented, consented_at, expires_at, legal_basis, created_at
			 FROM user_consents WHERE user_id = $1 ORDER BY created_at DESC LIMIT 200`, userID)
	} else {
		rows, queryErr = r.db.Query(ctx,
			`SELECT id, user_id, purpose, consented, consented_at, expires_at, legal_basis, created_at
			 FROM user_consents ORDER BY created_at DESC LIMIT 200`)
	}
	if queryErr != nil {
		return nil, queryErr
	}
	defer rows.Close()

	consents := make([]*model.UserConsent, 0)
	for rows.Next() {
		var c model.UserConsent
		if scanErr := rows.Scan(&c.ID, &c.UserID, &c.Purpose, &c.Consented, &c.ConsentedAt, &c.ExpiresAt, &c.LegalBasis, &c.CreatedAt); scanErr != nil {
			continue
		}
		consents = append(consents, &c)
	}
	return consents, nil
}

func (r *ComplianceRepository) UpdateConsent(ctx context.Context, userID, purpose string, consented bool, expiresAt *time.Time, legalBasis string) error {
	_, _ = r.db.Exec(ctx,
		`INSERT INTO user_consents (user_id, purpose, consented, consented_at, expires_at, legal_basis)
		 VALUES ($1, $2, $3, NOW(), $4, $5)
		 ON CONFLICT (user_id, purpose) DO UPDATE SET consented = EXCLUDED.consented,
		 consented_at = EXCLUDED.consented_at, expires_at = EXCLUDED.expires_at,
		 legal_basis = EXCLUDED.legal_basis, updated_at = NOW()`,
		userID, purpose, true, expiresAt, legalBasis)
	return nil
}

func (r *ComplianceRepository) DeleteConsent(ctx context.Context, userID, purpose string) error {
	_, _ = r.db.Exec(ctx,
		`DELETE FROM user_consents WHERE user_id = $1 AND purpose = $2`, userID, purpose)
	return nil
}

func (r *ComplianceRepository) CheckConsentSatisfied(ctx context.Context, userID, purpose string) (bool, error) {
	var consented bool
	queryErr := r.db.QueryRow(ctx,
		`SELECT consented FROM user_consents WHERE user_id = $1 AND purpose = $2
		 AND (expires_at IS NULL OR expires_at > NOW())`, userID, purpose).Scan(&consented)
	if queryErr != nil {
		return false, nil
	}
	return consented, nil
}

func (r *ComplianceRepository) ExportCompliance(ctx context.Context, userID string) ([][]string, error) {
	rows, queryErr := r.db.Query(ctx,
		`SELECT purpose, consented, consented_at, expires_at, legal_basis FROM user_consents WHERE user_id = $1`,
		userID)
	if queryErr != nil {
		return nil, queryErr
	}
	defer rows.Close()

	var records [][]string
	records = append(records, []string{"purpose", "consented", "consented_at", "expires_at", "legal_basis"})
	for rows.Next() {
		var purpose, legalBasis *string
		var consented bool
		var consentedAt time.Time
		var expiresAt *time.Time
		if scanErr := rows.Scan(&purpose, &consented, &consentedAt, &expiresAt, &legalBasis); scanErr != nil {
			continue
		}
	}
	return nil, nil
}