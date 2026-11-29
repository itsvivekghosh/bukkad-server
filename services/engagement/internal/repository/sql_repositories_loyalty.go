package repository

import (
	"context"
	"database/sql"
	"time"

	"com.bhukkad/engagement/internal/entity"
)

// SQLLoyaltyPointBalanceRepository is a PostgreSQL-backed LoyaltyPointBalanceRepository.
type SQLLoyaltyPointBalanceRepository struct{ db *sql.DB }

func NewSQLLoyaltyPointBalanceRepository(db *sql.DB) *SQLLoyaltyPointBalanceRepository {
	return &SQLLoyaltyPointBalanceRepository{db: db}
}

func (r *SQLLoyaltyPointBalanceRepository) Create(ctx context.Context, b *entity.LoyaltyPointBalance) error {
	now := time.Now().UTC()
	if b.UpdatedAt.IsZero() {
		b.UpdatedAt = now
	}
	return r.db.QueryRowContext(ctx, `INSERT INTO loyalty_point_balances (id, customer_id, points, lifetime_points, updated_at) VALUES ($1,$2,$3,$4,$5) RETURNING id`,
		b.ID, b.CustomerID, b.Points, b.LifetimePoints, b.UpdatedAt).Scan(&b.ID)
}

func (r *SQLLoyaltyPointBalanceRepository) FindByCustomerID(ctx context.Context, customerID int64) (*entity.LoyaltyPointBalance, error) {
	var b entity.LoyaltyPointBalance
	err := r.db.QueryRowContext(ctx, `SELECT id, customer_id, points, lifetime_points, updated_at FROM loyalty_point_balances WHERE customer_id=$1`, customerID).
		Scan(&b.ID, &b.CustomerID, &b.Points, &b.LifetimePoints, &b.UpdatedAt)
	if err != nil {
		return nil, notFound(err)
	}
	return &b, nil
}

func (r *SQLLoyaltyPointBalanceRepository) Update(ctx context.Context, b *entity.LoyaltyPointBalance) error {
	_, err := r.db.ExecContext(ctx, `UPDATE loyalty_point_balances SET points=$2, lifetime_points=$3, updated_at=$4 WHERE customer_id=$1`,
		b.CustomerID, b.Points, b.LifetimePoints, time.Now().UTC())
	return err
}

// SQLLoyaltyPointsLedgerRepository is a PostgreSQL-backed LoyaltyPointsLedgerRepository.
type SQLLoyaltyPointsLedgerRepository struct{ db *sql.DB }

func NewSQLLoyaltyPointsLedgerRepository(db *sql.DB) *SQLLoyaltyPointsLedgerRepository {
	return &SQLLoyaltyPointsLedgerRepository{db: db}
}

func (r *SQLLoyaltyPointsLedgerRepository) Create(ctx context.Context, l *entity.LoyaltyPointsLedger) error {
	if l.CreatedAt.IsZero() {
		l.CreatedAt = time.Now().UTC()
	}
	return r.db.QueryRowContext(ctx, `INSERT INTO loyalty_points_ledger (id, customer_id, points, reason, reference_id, created_at) VALUES ($1,$2,$3,$4,$5,$6) RETURNING id`,
		l.ID, l.CustomerID, l.Points, nullStr(l.Reason), nullStr(l.ReferenceID), l.CreatedAt).Scan(&l.ID)
}

// SQLAffiliateCodeRepository is a PostgreSQL-backed AffiliateCodeRepository.
type SQLAffiliateCodeRepository struct{ db *sql.DB }

func NewSQLAffiliateCodeRepository(db *sql.DB) *SQLAffiliateCodeRepository {
	return &SQLAffiliateCodeRepository{db: db}
}

func (r *SQLAffiliateCodeRepository) Create(ctx context.Context, c *entity.AffiliateCode) error {
	now := time.Now().UTC()
	if c.CreatedAt.IsZero() {
		c.CreatedAt = now
	}
	return r.db.QueryRowContext(ctx, `INSERT INTO affiliate_codes (id, code, name, channel, reward_amount, is_active, created_at) VALUES ($1,$2,$3,$4,$5,$6,$7) RETURNING id`,
		c.ID, c.Code, c.Name, c.Channel, c.RewardAmount, c.IsActive, c.CreatedAt).Scan(&c.ID)
}

func (r *SQLAffiliateCodeRepository) FindByCode(ctx context.Context, code string) (*entity.AffiliateCode, error) {
	var c entity.AffiliateCode
	err := r.db.QueryRowContext(ctx, `SELECT id, code, name, channel, reward_amount, is_active, created_at FROM affiliate_codes WHERE code=$1`, code).
		Scan(&c.ID, &c.Code, &c.Name, &c.Channel, &c.RewardAmount, &c.IsActive, &c.CreatedAt)
	if err != nil {
		return nil, notFound(err)
	}
	return &c, nil
}

func (r *SQLAffiliateCodeRepository) List(ctx context.Context, offset, limit int) ([]*entity.AffiliateCode, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id, code, name, channel, reward_amount, is_active, created_at FROM affiliate_codes ORDER BY created_at DESC LIMIT $1 OFFSET $2`, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*entity.AffiliateCode
	for rows.Next() {
		var c entity.AffiliateCode
		if err := rows.Scan(&c.ID, &c.Code, &c.Name, &c.Channel, &c.RewardAmount, &c.IsActive, &c.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, &c)
	}
	return out, rows.Err()
}

// SQLAffiliateReferralRepository is a PostgreSQL-backed AffiliateReferralRepository.
type SQLAffiliateReferralRepository struct{ db *sql.DB }

func NewSQLAffiliateReferralRepository(db *sql.DB) *SQLAffiliateReferralRepository {
	return &SQLAffiliateReferralRepository{db: db}
}

func (r *SQLAffiliateReferralRepository) Create(ctx context.Context, a *entity.AffiliateReferral) error {
	if a.CreatedAt.IsZero() {
		a.CreatedAt = time.Now().UTC()
	}
	return r.db.QueryRowContext(ctx, `INSERT INTO affiliate_referrals (id, affiliate_code, referred_user_id, referred_by_id, reward_amount, created_at) VALUES ($1,$2,$3,$4,$5,$6) RETURNING id`,
		a.ID, a.AffiliateCode, a.ReferredUserID, a.ReferredByID, a.RewardAmount, a.CreatedAt).Scan(&a.ID)
}

func (r *SQLAffiliateReferralRepository) CountByReferrer(ctx context.Context, referrerID int64) (int64, error) {
	var n int64
	err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM affiliate_referrals WHERE referred_by_id=$1`, referrerID).Scan(&n)
	return n, err
}

// SQLReferralRewardLedgerRepository is a PostgreSQL-backed ReferralRewardLedgerRepository.
type SQLReferralRewardLedgerRepository struct{ db *sql.DB }

func NewSQLReferralRewardLedgerRepository(db *sql.DB) *SQLReferralRewardLedgerRepository {
	return &SQLReferralRewardLedgerRepository{db: db}
}

func (r *SQLReferralRewardLedgerRepository) Create(ctx context.Context, l *entity.ReferralRewardLedger) error {
	if l.CreatedAt.IsZero() {
		l.CreatedAt = time.Now().UTC()
	}
	return r.db.QueryRowContext(ctx, `INSERT INTO referral_reward_ledger (id, customer_id, referral_code, reward_amount, status, created_at) VALUES ($1,$2,$3,$4,$5,$6) RETURNING id`,
		l.ID, l.CustomerID, nullStr(l.ReferralCode), l.RewardAmount, l.Status, l.CreatedAt).Scan(&l.ID)
}

// SQLUserReferralCodeRepository is a PostgreSQL-backed UserReferralCodeRepository.
type SQLUserReferralCodeRepository struct{ db *sql.DB }

func NewSQLUserReferralCodeRepository(db *sql.DB) *SQLUserReferralCodeRepository {
	return &SQLUserReferralCodeRepository{db: db}
}

func (r *SQLUserReferralCodeRepository) Create(ctx context.Context, c *entity.UserReferralCode) error {
	if c.CreatedAt.IsZero() {
		c.CreatedAt = time.Now().UTC()
	}
	return r.db.QueryRowContext(ctx, `INSERT INTO user_referral_codes (id, user_id, code, is_active, created_at) VALUES ($1,$2,$3,$4,$5) RETURNING id`,
		c.ID, c.UserID, c.Code, c.IsActive, c.CreatedAt).Scan(&c.ID)
}

func (r *SQLUserReferralCodeRepository) FindByUserID(ctx context.Context, userID string) (*entity.UserReferralCode, error) {
	var c entity.UserReferralCode
	err := r.db.QueryRowContext(ctx, `SELECT id, user_id, code, is_active, created_at FROM user_referral_codes WHERE user_id=$1`, userID).
		Scan(&c.ID, &c.UserID, &c.Code, &c.IsActive, &c.CreatedAt)
	if err != nil {
		return nil, notFound(err)
	}
	return &c, nil
}