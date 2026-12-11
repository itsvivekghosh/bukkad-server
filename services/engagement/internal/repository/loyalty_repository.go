package repository

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ErrInsufficientPoints is returned when a redemption exceeds the balance.
var ErrInsufficientPoints = errors.New("insufficient loyalty points")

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
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx)

	var newPoints int
	err = tx.QueryRow(ctx, `
		INSERT INTO loyalty_points (user_id, points, updated_at)
		VALUES ($1, $2, NOW())
		ON CONFLICT (user_id) DO UPDATE SET points = loyalty_points.points + $2, updated_at = NOW()
		RETURNING points`, userID, points).Scan(&newPoints)
	if err != nil {
		return 0, err
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO loyalty_transactions (id, user_id, type, points, created_at)
		VALUES ($1, $2, 'EARNED', $3, NOW())`, uuid.NewString(), userID, points); err != nil {
		return 0, err
	}
	if err := tx.Commit(ctx); err != nil {
		return 0, err
	}
	return newPoints, nil
}

// RedeemPoints atomically deducts points when the balance covers the
// redemption and records a REDEEM transaction in the same transaction.
func (r *LoyaltyRepository) RedeemPoints(ctx context.Context, userID string, points int) (int, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx)

	var current int
	err = tx.QueryRow(ctx, `SELECT points FROM loyalty_points WHERE user_id = $1 FOR UPDATE`, userID).Scan(&current)
	if err != nil {
		return 0, err
	}
	if current < points {
		return 0, ErrInsufficientPoints
	}
	newTotal := current - points
	if _, err := tx.Exec(ctx, `UPDATE loyalty_points SET points = $2, updated_at = NOW() WHERE user_id = $1`, userID, newTotal); err != nil {
		return 0, err
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO loyalty_transactions (id, user_id, type, points, created_at)
		VALUES ($1, $2, 'REDEEM', $3, NOW())`, uuid.NewString(), userID, points); err != nil {
		return 0, err
	}
	if err := tx.Commit(ctx); err != nil {
		return 0, err
	}
	return newTotal, nil
}

// GetHistory returns a user's loyalty transactions, newest first.
func (r *LoyaltyRepository) GetHistory(ctx context.Context, userID string, limit int) ([]*LoyaltyTransaction, error) {
	if limit <= 0 {
		limit = 100
	}
	rows, err := r.db.Query(ctx, `
		SELECT id, user_id, type, points, reference_id, created_at
		FROM loyalty_transactions WHERE user_id = $1 ORDER BY created_at DESC LIMIT $2`, userID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	history := make([]*LoyaltyTransaction, 0)
	for rows.Next() {
		var t LoyaltyTransaction
		if err := rows.Scan(&t.ID, &t.UserID, &t.Type, &t.Points, &t.ReferenceID, &t.CreatedAt); err != nil {
			return nil, err
		}
		history = append(history, &t)
	}
	return history, rows.Err()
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

func (r *LoyaltyRepository) ListReferralCodes(ctx context.Context, limit int) ([]*ReferralCode, error) {
	if limit <= 0 {
		limit = 100
	}
	rows, err := r.db.Query(ctx, `SELECT user_id, code, referrals_count, bonus_earned, created_at, updated_at FROM referral_codes ORDER BY created_at DESC LIMIT $1`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	codes := make([]*ReferralCode, 0)
	for rows.Next() {
		var rc ReferralCode
		if err := rows.Scan(&rc.UserID, &rc.Code, &rc.ReferralsCount, &rc.BonusEarned, &rc.CreatedAt, &rc.UpdatedAt); err != nil {
			return nil, err
		}
		codes = append(codes, &rc)
	}
	return codes, rows.Err()
}

func (r *LoyaltyRepository) UpdateReferralCode(ctx context.Context, userID, code string) error {
	_, err := r.db.Exec(ctx, `UPDATE referral_codes SET code = $2, updated_at = NOW() WHERE user_id = $1`, userID, code)
	return err
}

func (r *LoyaltyRepository) DeleteReferralCode(ctx context.Context, userID string) error {
	_, err := r.db.Exec(ctx, `DELETE FROM referral_codes WHERE user_id = $1`, userID)
	return err
}

func (r *LoyaltyRepository) GrowthMetrics(ctx context.Context) (totalUsers, activeUsers, newToday int64, err error) {
	err = r.db.QueryRow(ctx, `
		SELECT COUNT(*),
		       COUNT(*) FILTER (WHERE points > 0),
		       COUNT(*) FILTER (WHERE created_at >= CURRENT_DATE)
		FROM loyalty_accounts`).Scan(&totalUsers, &activeUsers, &newToday)
	return totalUsers, activeUsers, newToday, err
}

func (r *LoyaltyRepository) AcquisitionMetrics(ctx context.Context) (totalReferrals, totalBonus, newToday int64, err error) {
	err = r.db.QueryRow(ctx, `
		SELECT COALESCE(SUM(referrals_count),0), COALESCE(SUM(bonus_earned),0),
		       COUNT(*) FILTER (WHERE created_at >= CURRENT_DATE)
		FROM referral_codes`).Scan(&totalReferrals, &totalBonus, &newToday)
	return totalReferrals, totalBonus, newToday, err
}

func (r *LoyaltyRepository) IncrementReferral(ctx context.Context, code string) error {
	_, err := r.db.Exec(ctx, `
		UPDATE referral_codes SET referrals_count = referrals_count + 1, bonus_earned = bonus_earned + 100, updated_at = NOW()
		WHERE code = $1`, code)
	return err
}
