package repository

import (
	"context"
	"time"

	"github.com/bhukkad/identity/internal/model"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type AffiliateRepository struct {
	db *pgxpool.Pool
}

func NewAffiliateRepository(db *pgxpool.Pool) *AffiliateRepository {
	return &AffiliateRepository{db: db}
}

func (r *AffiliateRepository) ListAffiliateCodes(ctx context.Context) ([]*model.AffiliateCode, error) {
	rows, err := r.db.Query(ctx,
		`SELECT id, user_id, code, name, commission_rate, is_active, total_referrals, total_earnings, created_at
		 FROM affiliate_codes ORDER BY created_at DESC LIMIT 200`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	codes := make([]*model.AffiliateCode, 0)
	for rows.Next() {
		var c model.AffiliateCode
		if err := rows.Scan(&c.ID, &c.UserID, &c.Code, &c.Name, &c.CommissionRate, &c.IsActive, &c.TotalReferrals, &c.TotalEarnings, &c.CreatedAt); err != nil {
			continue
		}
		codes = append(codes, &c)
	}
	return codes, nil
}

func (r *AffiliateRepository) CreateAffiliateCode(ctx context.Context, code *model.AffiliateCode) (*model.AffiliateCode, error) {
	code.ID = uuid.New()
	code.CreatedAt = time.Now()
	code.UpdatedAt = time.Now()
	code.IsActive = true

	err := r.db.QueryRow(context.Background(),
		`INSERT INTO affiliate_codes (id, user_id, code, name, commission_rate, is_active, created_at, updated_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8) RETURNING id`,
		code.ID, code.UserID, code.Code, code.Name, code.CommissionRate, code.IsActive, code.CreatedAt, code.UpdatedAt).Scan(&code.ID)
	if err != nil {
		return nil, err
	}
	return code, nil
}

func (r *AffiliateRepository) UpdateAffiliateCode(ctx context.Context, id string, name *string, commissionRate *float64, isActive *bool) error {
	idUUID, parseErr := uuid.Parse(id)
	if parseErr != nil {
		return parseErr
	}

	_, execErr := r.db.Exec(ctx,
		`UPDATE affiliate_codes SET name = COALESCE($1, name), commission_rate = COALESCE($2, commission_rate),
		 is_active = COALESCE($3, is_active), updated_at = NOW() WHERE id = $4`,
		name, commissionRate, isActive, idUUID)
	return execErr
}

func (r *AffiliateRepository) DeleteAffiliateCode(ctx context.Context, id string) error {
	idUUID, parseErr := uuid.Parse(id)
	if parseErr != nil {
		return parseErr
	}
	_, execErr := r.db.Exec(ctx, `DELETE FROM affiliate_codes WHERE id = $1`, idUUID)
	return execErr
}

func (r *AffiliateRepository) GetAffiliateCodeStats(ctx context.Context, id string) (int, float64, error) {
	idUUID, parseErr := uuid.Parse(id)
	if parseErr != nil {
		return 0, 0, parseErr
	}

	var totalReferrals int
	var totalEarnings float64
	queryErr := r.db.QueryRow(ctx,
		`SELECT total_referrals, total_earnings FROM affiliate_codes WHERE id = $1`, idUUID).
		Scan(&totalReferrals, &totalEarnings)
	if queryErr != nil {
		return 0, 0, queryErr
	}
	return totalReferrals, totalEarnings, nil
}

func (r *AffiliateRepository) TrackAffiliate(ctx context.Context, code string, referredUserID uuid.UUID) error {
	var affiliateCodeID uuid.UUID
	queryErr := r.db.QueryRow(ctx,
		`SELECT id FROM affiliate_codes WHERE code = $1 AND is_active = true`, code).Scan(&affiliateCodeID)
	if queryErr != nil {
		return queryErr
	}

	_, execErr := r.db.Exec(ctx,
		`INSERT INTO affiliate_referrals (affiliate_code_id, referred_user_id) VALUES ($1, $2)`,
		affiliateCodeID, referredUserID)
	if execErr != nil {
		return execErr
	}

	_, execErr = r.db.Exec(ctx,
		`UPDATE affiliate_codes SET total_referrals = total_referrals + 1 WHERE id = $1`, affiliateCodeID)
	return execErr
}

func (r *AffiliateRepository) GetAffiliateCodeByCode(ctx context.Context, code string) (*model.AffiliateCode, error) {
	var c model.AffiliateCode
	queryErr := r.db.QueryRow(ctx,
		`SELECT id, user_id, code, name, commission_rate, is_active, total_referrals, total_earnings, created_at
		 FROM affiliate_codes WHERE code = $1 AND is_active = true`, code).
		Scan(&c.ID, &c.UserID, &c.Code, &c.Name, &c.CommissionRate, &c.IsActive, &c.TotalReferrals, &c.TotalEarnings, &c.CreatedAt)
	if queryErr != nil {
		return nil, queryErr
	}
	return &c, nil
}

func (r *AffiliateRepository) GetAffiliateCodeByUserID(ctx context.Context, userID uuid.UUID) (*model.AffiliateCode, error) {
	var c model.AffiliateCode
	queryErr := r.db.QueryRow(ctx,
		`SELECT c.id, u.id_uuid, c.code, c.name, c.commission_rate, c.is_active, c.total_referrals, c.total_earnings, c.created_at
		 FROM affiliate_codes c
		 JOIN users u ON u.id = c.user_id
		 WHERE c.user_id = (SELECT id FROM users WHERE id_uuid = $1) AND c.is_active = true`, userID).
		Scan(&c.ID, &c.UserID, &c.Code, &c.Name, &c.CommissionRate, &c.IsActive, &c.TotalReferrals, &c.TotalEarnings, &c.CreatedAt)
	if queryErr != nil {
		return nil, queryErr
	}
	return &c, nil
}
