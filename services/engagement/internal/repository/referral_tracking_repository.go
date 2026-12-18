package repository

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type ReferralTrackingRepository struct {
	db *pgxpool.Pool
}

func NewReferralTrackingRepository(db *pgxpool.Pool) *ReferralTrackingRepository {
	return &ReferralTrackingRepository{db: db}
}

func (r *ReferralTrackingRepository) Create(ctx context.Context, t *ReferralTracking) error {
	_, err := r.db.Exec(ctx, `
		INSERT INTO referral_trackings (id, referrer_user_id, referred_user_id, referral_code, status, bonus_awarded, created_at, completed_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8)`,
		t.ID, t.ReferrerUserID, t.ReferredUserID, t.ReferralCode, t.Status, t.BonusAwarded, t.CreatedAt, t.CompletedAt)
	return err
}

func (r *ReferralTrackingRepository) GetByReferrerID(ctx context.Context, referrerID string) ([]*ReferralTracking, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, referrer_user_id, referred_user_id, referral_code, status, bonus_awarded, created_at, completed_at
		FROM referral_trackings WHERE referrer_user_id = $1 ORDER BY created_at DESC`, referrerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var trackings []*ReferralTracking
	for rows.Next() {
		var t ReferralTracking
		if err := rows.Scan(&t.ID, &t.ReferrerUserID, &t.ReferredUserID, &t.ReferralCode, &t.Status, &t.BonusAwarded, &t.CreatedAt, &t.CompletedAt); err != nil {
			return nil, err
		}
		trackings = append(trackings, &t)
	}
	return trackings, nil
}

func (r *ReferralTrackingRepository) GetByReferredID(ctx context.Context, referredID string) (*ReferralTracking, error) {
	var t ReferralTracking
	err := r.db.QueryRow(ctx, `
		SELECT id, referrer_user_id, referred_user_id, referral_code, status, bonus_awarded, created_at, completed_at
		FROM referral_trackings WHERE referred_user_id = $1`, referredID).Scan(
		&t.ID, &t.ReferrerUserID, &t.ReferredUserID, &t.ReferralCode, &t.Status, &t.BonusAwarded, &t.CreatedAt, &t.CompletedAt)
	if err != nil {
		return nil, err
	}
	return &t, nil
}

// GetLeaderboard aggregates referral trackings per referrer, ordered by
// referral count (then bonus awarded) descending.
func (r *ReferralTrackingRepository) GetLeaderboard(ctx context.Context, limit int) ([]*ReferralLeaderboardEntry, error) {
	if limit <= 0 {
		limit = 20
	}
	rows, err := r.db.Query(ctx, `
		SELECT referrer_user_id, referral_code, COUNT(*) AS referrals, COALESCE(SUM(bonus_awarded), 0) AS bonus
		FROM referral_trackings
		GROUP BY referrer_user_id, referral_code
		ORDER BY referrals DESC, bonus DESC
		LIMIT $1`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	entries := make([]*ReferralLeaderboardEntry, 0)
	for rows.Next() {
		var e ReferralLeaderboardEntry
		if err := rows.Scan(&e.ReferrerUserID, &e.ReferralCode, &e.ReferralsCount, &e.BonusAwarded); err != nil {
			return nil, err
		}
		entries = append(entries, &e)
	}
	return entries, rows.Err()
}

func (r *ReferralTrackingRepository) UpdateStatus(ctx context.Context, id, status string, completedAt *time.Time, bonusAwarded int) error {
	_, err := r.db.Exec(ctx, `
		UPDATE referral_trackings SET status = $2, completed_at = $3, bonus_awarded = $4 WHERE id = $1`,
		id, status, completedAt, bonusAwarded)
	return err
}