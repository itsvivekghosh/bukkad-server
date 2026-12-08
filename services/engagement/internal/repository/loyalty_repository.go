package repository

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

type LoyaltyRepository struct {
	db *pgxpool.Pool
}

func NewLoyaltyRepository(db *pgxpool.Pool) *LoyaltyRepository {
	return &LoyaltyRepository{db: db}
}

func (r *LoyaltyRepository) GetPoints(ctx context.Context, userID string) (int, error) {
	var points int
	err := r.db.QueryRow(ctx, `SELECT points FROM loyalty_points WHERE user_id = $1`, userID).Scan(&points)
	if err != nil {
		return 0, err
	}
	return points, nil
}

func (r *LoyaltyRepository) AddPoints(ctx context.Context, userID string, points int) (int, error) {
	var newPoints int
	err := r.db.QueryRow(ctx, `
		INSERT INTO loyalty_points (user_id, points, updated_at)
		VALUES ($1, $2, NOW())
		ON CONFLICT (user_id) DO UPDATE SET points = loyalty_points.points + $2, updated_at = NOW()
		RETURNING points`, userID, points).Scan(&newPoints)
	return newPoints, err
}

func (r *LoyaltyRepository) SetPoints(ctx context.Context, userID string, points int) error {
	_, err := r.db.Exec(ctx, `
		INSERT INTO loyalty_points (user_id, points, updated_at)
		VALUES ($1, $2, NOW())
		ON CONFLICT (user_id) DO UPDATE SET points = $2, updated_at = NOW()`, userID, points)
	return err
}

func (r *LoyaltyRepository) GetReferralCode(ctx context.Context, userID string) (*ReferralCode, error) {
	var rc ReferralCode
	err := r.db.QueryRow(ctx, `
		SELECT user_id, code, referrals_count, bonus_earned, created_at, updated_at
		FROM referral_codes WHERE user_id = $1`, userID).Scan(
		&rc.UserID, &rc.Code, &rc.ReferralsCount, &rc.BonusEarned, &rc.CreatedAt, &rc.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &rc, nil
}

func (r *LoyaltyRepository) GetReferralCodeByCode(ctx context.Context, code string) (*ReferralCode, error) {
	var rc ReferralCode
	err := r.db.QueryRow(ctx, `
		SELECT user_id, code, referrals_count, bonus_earned, created_at, updated_at
		FROM referral_codes WHERE code = $1`, code).Scan(
		&rc.UserID, &rc.Code, &rc.ReferralsCount, &rc.BonusEarned, &rc.CreatedAt, &rc.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &rc, nil
}

func (r *LoyaltyRepository) CreateReferralCode(ctx context.Context, rc *ReferralCode) error {
	_, err := r.db.Exec(ctx, `
		INSERT INTO referral_codes (user_id, code, referrals_count, bonus_earned, created_at, updated_at)
		VALUES ($1,$2,$3,$4,$5,$6)`,
		rc.UserID, rc.Code, rc.ReferralsCount, rc.BonusEarned, rc.CreatedAt, rc.UpdatedAt)
	return err
}

func (r *LoyaltyRepository) IncrementReferral(ctx context.Context, code string) error {
	_, err := r.db.Exec(ctx, `
		UPDATE referral_codes SET referrals_count = referrals_count + 1, bonus_earned = bonus_earned + 100, updated_at = NOW()
		WHERE code = $1`, code)
	return err
}
