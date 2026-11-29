package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"com.bhukkad/identity/internal/entity"
)

// This file provides PostgreSQL-backed implementations for the remaining
// identity repositories. Each type is defined exactly once.

type rowScanner interface {
	Scan(dest ...interface{}) error
}

func notFound(err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	}
	return err
}

// ---- Admin ----

type SQLAdminRepository struct{ db *sql.DB }

func NewSQLAdminRepository(db *sql.DB) *SQLAdminRepository { return &SQLAdminRepository{db: db} }

func (r *SQLAdminRepository) Create(ctx context.Context, a *entity.Admin) error {
	now := time.Now().UTC()
	if a.CreatedAt.IsZero() {
		a.CreatedAt = now
	}
	a.UpdatedAt = now
	return r.db.QueryRowContext(ctx, `INSERT INTO admins (email, password_hash, full_name, role, is_active, created_at, updated_at) VALUES ($1,$2,$3,$4,$5,$6,$7) RETURNING id, created_at, updated_at`,
		a.Email, a.PasswordHash, a.FullName, a.Role, a.IsActive, a.CreatedAt, a.UpdatedAt).Scan(&a.ID, &a.CreatedAt, &a.UpdatedAt)
}

func (r *SQLAdminRepository) FindByID(ctx context.Context, id int64) (*entity.Admin, error) {
	var a entity.Admin
	err := r.db.QueryRowContext(ctx, `SELECT id, email, password_hash, full_name, role, is_active, created_at, updated_at FROM admins WHERE id=$1`, id).
		Scan(&a.ID, &a.Email, &a.PasswordHash, &a.FullName, &a.Role, &a.IsActive, &a.CreatedAt, &a.UpdatedAt)
	return &a, notFound(err)
}

func (r *SQLAdminRepository) FindByEmail(ctx context.Context, email string) (*entity.Admin, error) {
	var a entity.Admin
	err := r.db.QueryRowContext(ctx, `SELECT id, email, password_hash, full_name, role, is_active, created_at, updated_at FROM admins WHERE email=$1`, email).
		Scan(&a.ID, &a.Email, &a.PasswordHash, &a.FullName, &a.Role, &a.IsActive, &a.CreatedAt, &a.UpdatedAt)
	return &a, notFound(err)
}

func (r *SQLAdminRepository) Update(ctx context.Context, a *entity.Admin) error {
	_, err := r.db.ExecContext(ctx, `UPDATE admins SET email=$2, password_hash=$3, full_name=$4, role=$5, is_active=$6, updated_at=$7 WHERE id=$1`,
		a.ID, a.Email, a.PasswordHash, a.FullName, a.Role, a.IsActive, time.Now().UTC())
	return err
}

func (r *SQLAdminRepository) ExistsByEmail(ctx context.Context, email string) (bool, error) {
	var e bool
	err := r.db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM admins WHERE email=$1)`, email).Scan(&e)
	return e, err
}

// ---- RefreshToken ----

type SQLRefreshTokenRepository struct{ db *sql.DB }

func NewSQLRefreshTokenRepository(db *sql.DB) *SQLRefreshTokenRepository {
	return &SQLRefreshTokenRepository{db: db}
}

func (r *SQLRefreshTokenRepository) Create(ctx context.Context, rt *entity.RefreshToken) error {
	if rt.CreatedAt.IsZero() {
		rt.CreatedAt = time.Now().UTC()
	}
	_, err := r.db.ExecContext(ctx, `INSERT INTO refresh_tokens (id, customer_id, token_hash, family_id, user_agent, device_id, revoked_at, expires_at, created_at) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)`,
		rt.ID, rt.CustomerID, rt.TokenHash, rt.FamilyID, nullStr(rt.UserAgent), nullStr(rt.DeviceID), nullTime(rt.RevokedAt), rt.ExpiresAt, rt.CreatedAt)
	return err
}

func scanRefreshToken(row rowScanner) (*entity.RefreshToken, error) {
	var rt entity.RefreshToken
	var ua, dev sql.NullString
	var revoked sql.NullTime
	err := row.Scan(&rt.ID, &rt.CustomerID, &rt.TokenHash, &rt.FamilyID, &ua, &dev, &revoked, &rt.ExpiresAt, &rt.CreatedAt)
	if err != nil {
		return nil, notFound(err)
	}
	rt.UserAgent, rt.DeviceID = ua.String, dev.String
	if revoked.Valid {
		rt.RevokedAt = &revoked.Time
	}
	return &rt, nil
}

func (r *SQLRefreshTokenRepository) FindByTokenHash(ctx context.Context, hash string) (*entity.RefreshToken, error) {
	return scanRefreshToken(r.db.QueryRowContext(ctx, `SELECT id, customer_id, token_hash, family_id, user_agent, device_id, revoked_at, expires_at, created_at FROM refresh_tokens WHERE token_hash=$1`, hash))
}

func (r *SQLRefreshTokenRepository) FindByFamilyID(ctx context.Context, familyID string) ([]*entity.RefreshToken, error) {
	return r.queryTokens(ctx, `SELECT id, customer_id, token_hash, family_id, user_agent, device_id, revoked_at, expires_at, created_at FROM refresh_tokens WHERE family_id=$1`, familyID)
}

func (r *SQLRefreshTokenRepository) FindByCustomerID(ctx context.Context, customerID int64) ([]*entity.RefreshToken, error) {
	return r.queryTokens(ctx, `SELECT id, customer_id, token_hash, family_id, user_agent, device_id, revoked_at, expires_at, created_at FROM refresh_tokens WHERE customer_id=$1`, customerID)
}

func (r *SQLRefreshTokenRepository) queryTokens(ctx context.Context, query string, arg interface{}) ([]*entity.RefreshToken, error) {
	rows, err := r.db.QueryContext(ctx, query, arg)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*entity.RefreshToken
	for rows.Next() {
		rt, err := scanRefreshToken(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, rt)
	}
	return out, rows.Err()
}

func (r *SQLRefreshTokenRepository) RevokeIfLive(ctx context.Context, hash string, now time.Time) (int64, error) {
	res, err := r.db.ExecContext(ctx, `UPDATE refresh_tokens SET revoked_at=$2 WHERE token_hash=$1 AND revoked_at IS NULL`, hash, now)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

func (r *SQLRefreshTokenRepository) RevokeAllByFamily(ctx context.Context, familyID string, now time.Time) (int64, error) {
	res, err := r.db.ExecContext(ctx, `UPDATE refresh_tokens SET revoked_at=$2 WHERE family_id=$1 AND revoked_at IS NULL`, familyID, now)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

func (r *SQLRefreshTokenRepository) RevokeAllByCustomer(ctx context.Context, customerID int64, now time.Time) (int64, error) {
	res, err := r.db.ExecContext(ctx, `UPDATE refresh_tokens SET revoked_at=$2 WHERE customer_id=$1 AND revoked_at IS NULL`, customerID, now)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

// ---- PasswordResetToken ----

type SQLPasswordResetTokenRepository struct{ db *sql.DB }

func NewSQLPasswordResetTokenRepository(db *sql.DB) *SQLPasswordResetTokenRepository {
	return &SQLPasswordResetTokenRepository{db: db}
}

func (r *SQLPasswordResetTokenRepository) Create(ctx context.Context, t *entity.PasswordResetToken) error {
	if t.CreatedAt.IsZero() {
		t.CreatedAt = time.Now().UTC()
	}
	return r.db.QueryRowContext(ctx, `INSERT INTO password_reset_tokens (id, user_id, token_hash, used, expires_at, created_at) VALUES ($1,$2,$3,$4,$5,$6) RETURNING id`,
		t.ID, t.UserID, t.TokenHash, t.Used, t.ExpiresAt, t.CreatedAt).Scan(&t.ID)
}

func scanPrt(row rowScanner) (*entity.PasswordResetToken, error) {
	var t entity.PasswordResetToken
	err := row.Scan(&t.ID, &t.UserID, &t.TokenHash, &t.Used, &t.ExpiresAt, &t.CreatedAt)
	return &t, notFound(err)
}

func (r *SQLPasswordResetTokenRepository) FindByTokenHash(ctx context.Context, hash string) (*entity.PasswordResetToken, error) {
	return scanPrt(r.db.QueryRowContext(ctx, `SELECT id, user_id, token_hash, used, expires_at, created_at FROM password_reset_tokens WHERE token_hash=$1`, hash))
}

func (r *SQLPasswordResetTokenRepository) MarkUsed(ctx context.Context, hash string) error {
	_, err := r.db.ExecContext(ctx, `UPDATE password_reset_tokens SET used=TRUE WHERE token_hash=$1`, hash)
	return err
}

func (r *SQLPasswordResetTokenRepository) FindValidByHash(ctx context.Context, hash string) (*entity.PasswordResetToken, error) {
	return scanPrt(r.db.QueryRowContext(ctx, `SELECT id, user_id, token_hash, used, expires_at, created_at FROM password_reset_tokens WHERE token_hash=$1 AND used=FALSE AND expires_at>NOW()`, hash))
}

// ---- DeviceToken ----

type SQLDeviceTokenRepository struct{ db *sql.DB }

func NewSQLDeviceTokenRepository(db *sql.DB) *SQLDeviceTokenRepository { return &SQLDeviceTokenRepository{db: db} }

func (r *SQLDeviceTokenRepository) Create(ctx context.Context, t *entity.DeviceToken) error {
	now := time.Now().UTC()
	if t.CreatedAt.IsZero() {
		t.CreatedAt = now
	}
	t.UpdatedAt = now
	return r.db.QueryRowContext(ctx, `INSERT INTO device_tokens (id, user_id, token, platform, is_active, created_at, updated_at) VALUES ($1,$2,$3,$4,$5,$6,$7) RETURNING id, created_at, updated_at`,
		t.ID, t.UserID, t.Token, t.Platform, t.IsActive, t.CreatedAt, t.UpdatedAt).Scan(&t.ID, &t.CreatedAt, &t.UpdatedAt)
}

func scanDevice(row rowScanner) (*entity.DeviceToken, error) {
	var t entity.DeviceToken
	err := row.Scan(&t.ID, &t.UserID, &t.Token, &t.Platform, &t.IsActive, &t.CreatedAt, &t.UpdatedAt)
	return &t, notFound(err)
}

func (r *SQLDeviceTokenRepository) FindByID(ctx context.Context, id int64) (*entity.DeviceToken, error) {
	return scanDevice(r.db.QueryRowContext(ctx, `SELECT id, user_id, token, platform, is_active, created_at, updated_at FROM device_tokens WHERE id=$1`, id))
}

func (r *SQLDeviceTokenRepository) FindByUserID(ctx context.Context, userID int64) ([]*entity.DeviceToken, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id, user_id, token, platform, is_active, created_at, updated_at FROM device_tokens WHERE user_id=$1`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*entity.DeviceToken
	for rows.Next() {
		t, err := scanDevice(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

func (r *SQLDeviceTokenRepository) FindByToken(ctx context.Context, token string) (*entity.DeviceToken, error) {
	return scanDevice(r.db.QueryRowContext(ctx, `SELECT id, user_id, token, platform, is_active, created_at, updated_at FROM device_tokens WHERE token=$1`, token))
}

func (r *SQLDeviceTokenRepository) Update(ctx context.Context, t *entity.DeviceToken) error {
	_, err := r.db.ExecContext(ctx, `UPDATE device_tokens SET platform=$2, is_active=$3, updated_at=$4 WHERE id=$1`, t.ID, t.Platform, t.IsActive, time.Now().UTC())
	return err
}

func (r *SQLDeviceTokenRepository) Delete(ctx context.Context, id int64) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM device_tokens WHERE id=$1`, id)
	return err
}

// ---- ApiKey ----

type SQLApiKeyRepository struct{ db *sql.DB }

func NewSQLApiKeyRepository(db *sql.DB) *SQLApiKeyRepository { return &SQLApiKeyRepository{db: db} }

func (r *SQLApiKeyRepository) Create(ctx context.Context, k *entity.ApiKey) error {
	now := time.Now().UTC()
	if k.CreatedAt.IsZero() {
		k.CreatedAt = now
	}
	k.UpdatedAt = now
	return r.db.QueryRowContext(ctx, `INSERT INTO api_keys (id, user_id, key_hash, prefix, name, scopes, is_active, expires_at, revoked_at, created_at, updated_at) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11) RETURNING id, created_at, updated_at`,
		k.ID, k.UserID, k.KeyHash, k.Prefix, k.Name, k.Scopes, k.IsActive, nullTime(k.ExpiresAt), nullTime(k.RevokedAt), k.CreatedAt, k.UpdatedAt).Scan(&k.ID, &k.CreatedAt, &k.UpdatedAt)
}

func scanApiKey(row rowScanner) (*entity.ApiKey, error) {
	var k entity.ApiKey
	var exp, rev sql.NullTime
	err := row.Scan(&k.ID, &k.UserID, &k.KeyHash, &k.Prefix, &k.Name, &k.Scopes, &k.IsActive, &exp, &rev, &k.CreatedAt, &k.UpdatedAt)
	if err != nil {
		return nil, notFound(err)
	}
	if exp.Valid {
		k.ExpiresAt = &exp.Time
	}
	if rev.Valid {
		k.RevokedAt = &rev.Time
	}
	return &k, nil
}

func (r *SQLApiKeyRepository) FindByID(ctx context.Context, id int64) (*entity.ApiKey, error) {
	return scanApiKey(r.db.QueryRowContext(ctx, `SELECT id, user_id, key_hash, prefix, name, scopes, is_active, expires_at, revoked_at, created_at, updated_at FROM api_keys WHERE id=$1`, id))
}

func (r *SQLApiKeyRepository) FindByPrefix(ctx context.Context, prefix string) (*entity.ApiKey, error) {
	return scanApiKey(r.db.QueryRowContext(ctx, `SELECT id, user_id, key_hash, prefix, name, scopes, is_active, expires_at, revoked_at, created_at, updated_at FROM api_keys WHERE prefix=$1`, prefix))
}

func (r *SQLApiKeyRepository) FindByUserID(ctx context.Context, userID int64) ([]*entity.ApiKey, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id, user_id, key_hash, prefix, name, scopes, is_active, expires_at, revoked_at, created_at, updated_at FROM api_keys WHERE user_id=$1`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*entity.ApiKey
	for rows.Next() {
		k, err := scanApiKey(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, k)
	}
	return out, rows.Err()
}

func (r *SQLApiKeyRepository) Update(ctx context.Context, k *entity.ApiKey) error {
	_, err := r.db.ExecContext(ctx, `UPDATE api_keys SET name=$2, scopes=$3, is_active=$4, expires_at=$5, revoked_at=$6, updated_at=$7 WHERE id=$1`,
		k.ID, k.Name, k.Scopes, k.IsActive, nullTime(k.ExpiresAt), nullTime(k.RevokedAt), time.Now().UTC())
	return err
}

func (r *SQLApiKeyRepository) Revoke(ctx context.Context, id int64) error {
	_, err := r.db.ExecContext(ctx, `UPDATE api_keys SET revoked_at=NOW(), is_active=FALSE WHERE id=$1`, id)
	return err
}

// ---- Tenant ----

type SQLTenantRepository struct{ db *sql.DB }

func NewSQLTenantRepository(db *sql.DB) *SQLTenantRepository { return &SQLTenantRepository{db: db} }

func (r *SQLTenantRepository) Create(ctx context.Context, t *entity.Tenant) error {
	now := time.Now().UTC()
	if t.CreatedAt.IsZero() {
		t.CreatedAt = now
	}
	t.UpdatedAt = now
	return r.db.QueryRowContext(ctx, `INSERT INTO tenants (id, name, domain, brand_name, logo_url, theme_color, currency, is_active, created_at, updated_at) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10) RETURNING id, created_at, updated_at`,
		t.ID, t.Name, t.Domain, t.BrandName, nullStr(t.LogoURL), nullStr(t.ThemeColor), t.Currency, t.IsActive, t.CreatedAt, t.UpdatedAt).Scan(&t.ID, &t.CreatedAt, &t.UpdatedAt)
}

func scanTenant(row rowScanner) (*entity.Tenant, error) {
	var t entity.Tenant
	var logo, theme sql.NullString
	err := row.Scan(&t.ID, &t.Name, &t.Domain, &t.BrandName, &logo, &theme, &t.Currency, &t.IsActive, &t.CreatedAt, &t.UpdatedAt)
	if err != nil {
		return nil, notFound(err)
	}
	t.LogoURL, t.ThemeColor = logo.String, theme.String
	return &t, nil
}

func (r *SQLTenantRepository) FindByID(ctx context.Context, id int64) (*entity.Tenant, error) {
	return scanTenant(r.db.QueryRowContext(ctx, `SELECT id, name, domain, brand_name, logo_url, theme_color, currency, is_active, created_at, updated_at FROM tenants WHERE id=$1`, id))
}

func (r *SQLTenantRepository) FindByDomain(ctx context.Context, domain string) (*entity.Tenant, error) {
	return scanTenant(r.db.QueryRowContext(ctx, `SELECT id, name, domain, brand_name, logo_url, theme_color, currency, is_active, created_at, updated_at FROM tenants WHERE domain=$1`, domain))
}

func (r *SQLTenantRepository) List(ctx context.Context, offset, limit int) ([]*entity.Tenant, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id, name, domain, brand_name, logo_url, theme_color, currency, is_active, created_at, updated_at FROM tenants ORDER BY created_at DESC LIMIT $1 OFFSET $2`, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*entity.Tenant
	for rows.Next() {
		t, err := scanTenant(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

func (r *SQLTenantRepository) Update(ctx context.Context, t *entity.Tenant) error {
	_, err := r.db.ExecContext(ctx, `UPDATE tenants SET name=$2, domain=$3, brand_name=$4, logo_url=$5, theme_color=$6, currency=$7, is_active=$8, updated_at=$9 WHERE id=$1`,
		t.ID, t.Name, t.Domain, t.BrandName, nullStr(t.LogoURL), nullStr(t.ThemeColor), t.Currency, t.IsActive, time.Now().UTC())
	return err
}

// ---- MembershipPlan ----

type SQLMembershipPlanRepository struct{ db *sql.DB }

func NewSQLMembershipPlanRepository(db *sql.DB) *SQLMembershipPlanRepository {
	return &SQLMembershipPlanRepository{db: db}
}

func (r *SQLMembershipPlanRepository) Create(ctx context.Context, m *entity.MembershipPlan) error {
	now := time.Now().UTC()
	if m.CreatedAt.IsZero() {
		m.CreatedAt = now
	}
	m.UpdatedAt = now
	return r.db.QueryRowContext(ctx, `INSERT INTO membership_plans (id, name, description, price_per_month, free_delivery, discount_percent, is_active, tier_level, max_discount_percent, referral_bonus_percent, referral_max_per_month, created_at, updated_at) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13) RETURNING id, created_at, updated_at`,
		m.ID, m.Name, nullStr(m.Description), m.PricePerMonth, m.FreeDelivery, m.DiscountPercent, m.IsActive, m.TierLevel, m.MaxDiscountPercent, m.ReferralBonusPercent, m.ReferralMaxPerMonth, m.CreatedAt, m.UpdatedAt).Scan(&m.ID, &m.CreatedAt, &m.UpdatedAt)
}

func scanPlan(row rowScanner) (*entity.MembershipPlan, error) {
	var m entity.MembershipPlan
	var desc sql.NullString
	err := row.Scan(&m.ID, &m.Name, &desc, &m.PricePerMonth, &m.FreeDelivery, &m.DiscountPercent, &m.IsActive, &m.TierLevel, &m.MaxDiscountPercent, &m.ReferralBonusPercent, &m.ReferralMaxPerMonth, &m.CreatedAt, &m.UpdatedAt)
	if err != nil {
		return nil, notFound(err)
	}
	m.Description = desc.String
	return &m, nil
}

func (r *SQLMembershipPlanRepository) FindByID(ctx context.Context, id int64) (*entity.MembershipPlan, error) {
	return scanPlan(r.db.QueryRowContext(ctx, `SELECT id, name, description, price_per_month, free_delivery, discount_percent, is_active, tier_level, max_discount_percent, referral_bonus_percent, referral_max_per_month, created_at, updated_at FROM membership_plans WHERE id=$1`, id))
}

func (r *SQLMembershipPlanRepository) ListActive(ctx context.Context) ([]*entity.MembershipPlan, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id, name, description, price_per_month, free_delivery, discount_percent, is_active, tier_level, max_discount_percent, referral_bonus_percent, referral_max_per_month, created_at, updated_at FROM membership_plans WHERE is_active=TRUE ORDER BY tier_level`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*entity.MembershipPlan
	for rows.Next() {
		m, err := scanPlan(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

func (r *SQLMembershipPlanRepository) Update(ctx context.Context, m *entity.MembershipPlan) error {
	_, err := r.db.ExecContext(ctx, `UPDATE membership_plans SET name=$2, description=$3, price_per_month=$4, free_delivery=$5, discount_percent=$6, is_active=$7, tier_level=$8, max_discount_percent=$9, referral_bonus_percent=$10, referral_max_per_month=$11, updated_at=$12 WHERE id=$1`,
		m.ID, m.Name, nullStr(m.Description), m.PricePerMonth, m.FreeDelivery, m.DiscountPercent, m.IsActive, m.TierLevel, m.MaxDiscountPercent, m.ReferralBonusPercent, m.ReferralMaxPerMonth, time.Now().UTC())
	return err
}

// ---- CustomerMembership ----

type SQLCustomerMembershipRepository struct{ db *sql.DB }

func NewSQLCustomerMembershipRepository(db *sql.DB) *SQLCustomerMembershipRepository {
	return &SQLCustomerMembershipRepository{db: db}
}

func (r *SQLCustomerMembershipRepository) Create(ctx context.Context, m *entity.CustomerMembership) error {
	now := time.Now().UTC()
	if m.CreatedAt.IsZero() {
		m.CreatedAt = now
	}
	m.UpdatedAt = now
	return r.db.QueryRowContext(ctx, `INSERT INTO customer_memberships (id, customer_id, membership_plan, started_at, expires_at, is_active, created_at, updated_at) VALUES ($1,$2,$3,$4,$5,$6,$7,$8) RETURNING id, created_at, updated_at`,
		m.ID, m.CustomerID, m.MembershipPlan, m.StartedAt, m.ExpiresAt, m.IsActive, m.CreatedAt, m.UpdatedAt).Scan(&m.ID, &m.CreatedAt, &m.UpdatedAt)
}

func (r *SQLCustomerMembershipRepository) FindByCustomerID(ctx context.Context, customerID int64) (*entity.CustomerMembership, error) {
	var m entity.CustomerMembership
	err := r.db.QueryRowContext(ctx, `SELECT id, customer_id, membership_plan, started_at, expires_at, is_active, created_at, updated_at FROM customer_memberships WHERE customer_id=$1`, customerID).
		Scan(&m.ID, &m.CustomerID, &m.MembershipPlan, &m.StartedAt, &m.ExpiresAt, &m.IsActive, &m.CreatedAt, &m.UpdatedAt)
	return &m, notFound(err)
}

func (r *SQLCustomerMembershipRepository) Update(ctx context.Context, m *entity.CustomerMembership) error {
	_, err := r.db.ExecContext(ctx, `UPDATE customer_memberships SET membership_plan=$2, started_at=$3, expires_at=$4, is_active=$5, updated_at=$6 WHERE id=$1`,
		m.ID, m.MembershipPlan, m.StartedAt, m.ExpiresAt, m.IsActive, time.Now().UTC())
	return err
}

// ---- AffiliateCode ----

type SQLAffiliateCodeRepository struct{ db *sql.DB }

func NewSQLAffiliateCodeRepository(db *sql.DB) *SQLAffiliateCodeRepository {
	return &SQLAffiliateCodeRepository{db: db}
}

func (r *SQLAffiliateCodeRepository) Create(ctx context.Context, c *entity.AffiliateCode) error {
	now := time.Now().UTC()
	if c.CreatedAt.IsZero() {
		c.CreatedAt = now
	}
	c.UpdatedAt = now
	return r.db.QueryRowContext(ctx, `INSERT INTO affiliate_codes (id, code, name, channel, reward_amount, is_active, expires_at, max_uses, created_at, updated_at) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10) RETURNING id, created_at, updated_at`,
		c.ID, c.Code, c.Name, c.Channel, c.RewardAmount, c.IsActive, nullTime(c.ExpiresAt), c.MaxUses, c.CreatedAt, c.UpdatedAt).Scan(&c.ID, &c.CreatedAt, &c.UpdatedAt)
}

func scanAffCode(row rowScanner) (*entity.AffiliateCode, error) {
	var c entity.AffiliateCode
	var exp sql.NullTime
	err := row.Scan(&c.ID, &c.Code, &c.Name, &c.Channel, &c.RewardAmount, &c.IsActive, &exp, &c.MaxUses, &c.CreatedAt, &c.UpdatedAt)
	if err != nil {
		return nil, notFound(err)
	}
	if exp.Valid {
		c.ExpiresAt = &exp.Time
	}
	return &c, nil
}

func (r *SQLAffiliateCodeRepository) FindByID(ctx context.Context, id int64) (*entity.AffiliateCode, error) {
	return scanAffCode(r.db.QueryRowContext(ctx, `SELECT id, code, name, channel, reward_amount, is_active, expires_at, max_uses, created_at, updated_at FROM affiliate_codes WHERE id=$1`, id))
}

func (r *SQLAffiliateCodeRepository) FindByCode(ctx context.Context, code string) (*entity.AffiliateCode, error) {
	return scanAffCode(r.db.QueryRowContext(ctx, `SELECT id, code, name, channel, reward_amount, is_active, expires_at, max_uses, created_at, updated_at FROM affiliate_codes WHERE code=$1`, code))
}

func (r *SQLAffiliateCodeRepository) FindByChannel(ctx context.Context, channel string) ([]*entity.AffiliateCode, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id, code, name, channel, reward_amount, is_active, expires_at, max_uses, created_at, updated_at FROM affiliate_codes WHERE channel=$1`, channel)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*entity.AffiliateCode
	for rows.Next() {
		c, err := scanAffCode(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (r *SQLAffiliateCodeRepository) Update(ctx context.Context, c *entity.AffiliateCode) error {
	_, err := r.db.ExecContext(ctx, `UPDATE affiliate_codes SET name=$2, channel=$3, reward_amount=$4, is_active=$5, expires_at=$6, max_uses=$7, updated_at=$8 WHERE id=$1`,
		c.ID, c.Name, c.Channel, c.RewardAmount, c.IsActive, nullTime(c.ExpiresAt), c.MaxUses, time.Now().UTC())
	return err
}

func (r *SQLAffiliateCodeRepository) List(ctx context.Context, offset, limit int) ([]*entity.AffiliateCode, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id, code, name, channel, reward_amount, is_active, expires_at, max_uses, created_at FROM affiliate_codes ORDER BY created_at DESC LIMIT $1 OFFSET $2`, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*entity.AffiliateCode
	for rows.Next() {
		var c entity.AffiliateCode
		var expiresAt sql.NullTime
		if err := rows.Scan(&c.ID, &c.Code, &c.Name, &c.Channel, &c.RewardAmount, &c.IsActive, &expiresAt, &c.MaxUses, &c.CreatedAt); err != nil {
			return nil, err
		}
		if expiresAt.Valid {
			c.ExpiresAt = &expiresAt.Time
		}
		out = append(out, &c)
	}
	return out, rows.Err()
}

func (r *SQLAffiliateCodeRepository) Delete(ctx context.Context, id int64) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM affiliate_codes WHERE id=$1`, id)
	return err
}

// ---- AffiliateReferral ----

type SQLAffiliateReferralRepository struct{ db *sql.DB }

func NewSQLAffiliateReferralRepository(db *sql.DB) *SQLAffiliateReferralRepository {
	return &SQLAffiliateReferralRepository{db: db}
}

func (r *SQLAffiliateReferralRepository) Create(ctx context.Context, a *entity.AffiliateReferral) error {
	if a.CreatedAt.IsZero() {
		a.CreatedAt = time.Now().UTC()
	}
	return r.db.QueryRowContext(ctx, `INSERT INTO affiliate_referrals (id, affiliate_code, referred_by_id, referred_user_id, reward_amount, created_at) VALUES ($1,$2,$3,$4,$5,$6) RETURNING id`,
		a.ID, a.AffiliateCode, a.ReferredByID, a.ReferredUserID, a.RewardAmount, a.CreatedAt).Scan(&a.ID)
}

func (r *SQLAffiliateReferralRepository) FindByReferredUserID(ctx context.Context, userID int64) (*entity.AffiliateReferral, error) {
	var a entity.AffiliateReferral
	err := r.db.QueryRowContext(ctx, `SELECT id, affiliate_code, referred_by_id, referred_user_id, reward_amount, created_at FROM affiliate_referrals WHERE referred_user_id=$1`, userID).
		Scan(&a.ID, &a.AffiliateCode, &a.ReferredByID, &a.ReferredUserID, &a.RewardAmount, &a.CreatedAt)
	return &a, notFound(err)
}

func (r *SQLAffiliateReferralRepository) FindByAffiliateCode(ctx context.Context, code string) ([]*entity.AffiliateReferral, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id, affiliate_code, referred_by_id, referred_user_id, reward_amount, created_at FROM affiliate_referrals WHERE affiliate_code=$1`, code)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*entity.AffiliateReferral
	for rows.Next() {
		var a entity.AffiliateReferral
		if err := rows.Scan(&a.ID, &a.AffiliateCode, &a.ReferredByID, &a.ReferredUserID, &a.RewardAmount, &a.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, &a)
	}
	return out, rows.Err()
}

// ---- ConsentRecord ----

type SQLConsentRecordRepository struct{ db *sql.DB }

func NewSQLConsentRecordRepository(db *sql.DB) *SQLConsentRecordRepository {
	return &SQLConsentRecordRepository{db: db}
}

func (r *SQLConsentRecordRepository) Create(ctx context.Context, c *entity.ConsentRecord) error {
	now := time.Now().UTC()
	if c.CreatedAt.IsZero() {
		c.CreatedAt = now
	}
	c.UpdatedAt = now
	return r.db.QueryRowContext(ctx, `INSERT INTO consent_records (id, user_id, consent_type, granted, created_at, updated_at) VALUES ($1,$2,$3,$4,$5,$6) RETURNING id, created_at, updated_at`,
		c.ID, c.UserID, c.ConsentType, c.Granted, c.CreatedAt, c.UpdatedAt).Scan(&c.ID, &c.CreatedAt, &c.UpdatedAt)
}

func (r *SQLConsentRecordRepository) FindByUserIDAndType(ctx context.Context, userID int64, consentType string) (*entity.ConsentRecord, error) {
	var c entity.ConsentRecord
	err := r.db.QueryRowContext(ctx, `SELECT id, user_id, consent_type, granted, created_at, updated_at FROM consent_records WHERE user_id=$1 AND consent_type=$2`, userID, consentType).
		Scan(&c.ID, &c.UserID, &c.ConsentType, &c.Granted, &c.CreatedAt, &c.UpdatedAt)
	return &c, notFound(err)
}

func (r *SQLConsentRecordRepository) Update(ctx context.Context, c *entity.ConsentRecord) error {
	_, err := r.db.ExecContext(ctx, `UPDATE consent_records SET granted=$3, updated_at=$4 WHERE user_id=$1 AND consent_type=$2`,
		c.UserID, c.ConsentType, c.Granted, time.Now().UTC())
	return err
}

func (r *SQLConsentRecordRepository) FindByUserID(ctx context.Context, userID int64) ([]*entity.ConsentRecord, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id, user_id, consent_type, granted, created_at, updated_at FROM consent_records WHERE user_id=$1`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var consents []*entity.ConsentRecord
	for rows.Next() {
		var c entity.ConsentRecord
		if err := rows.Scan(&c.ID, &c.UserID, &c.ConsentType, &c.Granted, &c.CreatedAt, &c.UpdatedAt); err != nil {
			return nil, err
		}
		consents = append(consents, &c)
	}
	return consents, rows.Err()
}

func (r *SQLConsentRecordRepository) FindByID(ctx context.Context, id int64) (*entity.ConsentRecord, error) {
	var c entity.ConsentRecord
	err := r.db.QueryRowContext(ctx, `SELECT id, user_id, consent_type, granted, created_at, updated_at FROM consent_records WHERE id=$1`, id).
		Scan(&c.ID, &c.UserID, &c.ConsentType, &c.Granted, &c.CreatedAt, &c.UpdatedAt)
	return &c, notFound(err)
}

func (r *SQLConsentRecordRepository) Delete(ctx context.Context, id int64) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM consent_records WHERE id=$1`, id)
	return err
}

func (r *SQLConsentRecordRepository) DeleteByUserID(ctx context.Context, userID int64) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM consent_records WHERE user_id=$1`, userID)
	return err
}

// ---- FavoriteRestaurant ----

type SQLFavoriteRestaurantRepository struct{ db *sql.DB }

func NewSQLFavoriteRestaurantRepository(db *sql.DB) *SQLFavoriteRestaurantRepository {
	return &SQLFavoriteRestaurantRepository{db: db}
}

func (r *SQLFavoriteRestaurantRepository) Create(ctx context.Context, f *entity.FavoriteRestaurant) error {
	if f.CreatedAt.IsZero() {
		f.CreatedAt = time.Now().UTC()
	}
	return r.db.QueryRowContext(ctx, `INSERT INTO favorite_restaurants (id, customer_id, restaurant_id, created_at) VALUES ($1,$2,$3,$4) RETURNING id`,
		f.ID, f.CustomerID, f.RestaurantID, f.CreatedAt).Scan(&f.ID)
}

func (r *SQLFavoriteRestaurantRepository) FindByCustomerID(ctx context.Context, customerID int64) ([]*entity.FavoriteRestaurant, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id, customer_id, restaurant_id, created_at FROM favorite_restaurants WHERE customer_id=$1`, customerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*entity.FavoriteRestaurant
	for rows.Next() {
		var f entity.FavoriteRestaurant
		if err := rows.Scan(&f.ID, &f.CustomerID, &f.RestaurantID, &f.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, &f)
	}
	return out, rows.Err()
}

func (r *SQLFavoriteRestaurantRepository) Delete(ctx context.Context, customerID, restaurantID int64) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM favorite_restaurants WHERE customer_id=$1 AND restaurant_id=$2`, customerID, restaurantID)
	return err
}

func (r *SQLFavoriteRestaurantRepository) Exists(ctx context.Context, customerID, restaurantID int64) (bool, error) {
	var e bool
	err := r.db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM favorite_restaurants WHERE customer_id=$1 AND restaurant_id=$2)`, customerID, restaurantID).Scan(&e)
	return e, err
}

// ---- RestaurantOwner ----

type SQLRestaurantOwnerRepository struct{ db *sql.DB }

func NewSQLRestaurantOwnerRepository(db *sql.DB) *SQLRestaurantOwnerRepository {
	return &SQLRestaurantOwnerRepository{db: db}
}

func (r *SQLRestaurantOwnerRepository) Create(ctx context.Context, o *entity.RestaurantOwner) error {
	now := time.Now().UTC()
	if o.CreatedAt.IsZero() {
		o.CreatedAt = now
	}
	o.UpdatedAt = now
	return r.db.QueryRowContext(ctx, `INSERT INTO restaurant_owners (id, user_id, restaurant_id, created_at, updated_at) VALUES ($1,$2,$3,$4,$5) RETURNING id, created_at, updated_at`,
		o.ID, o.UserID, o.RestaurantID, o.CreatedAt, o.UpdatedAt).Scan(&o.ID, &o.CreatedAt, &o.UpdatedAt)
}

func (r *SQLRestaurantOwnerRepository) FindByUserID(ctx context.Context, userID int64) ([]*entity.RestaurantOwner, error) {
	return r.queryOwners(ctx, `SELECT id, user_id, restaurant_id, created_at, updated_at FROM restaurant_owners WHERE user_id=$1`, userID)
}

func (r *SQLRestaurantOwnerRepository) FindByRestaurantID(ctx context.Context, restaurantID int64) ([]*entity.RestaurantOwner, error) {
	return r.queryOwners(ctx, `SELECT id, user_id, restaurant_id, created_at, updated_at FROM restaurant_owners WHERE restaurant_id=$1`, restaurantID)
}

func (r *SQLRestaurantOwnerRepository) queryOwners(ctx context.Context, q string, arg interface{}) ([]*entity.RestaurantOwner, error) {
	rows, err := r.db.QueryContext(ctx, q, arg)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*entity.RestaurantOwner
	for rows.Next() {
		var o entity.RestaurantOwner
		if err := rows.Scan(&o.ID, &o.UserID, &o.RestaurantID, &o.CreatedAt, &o.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, &o)
	}
	return out, rows.Err()
}

func (r *SQLRestaurantOwnerRepository) ExistsByEmail(ctx context.Context, email string) (bool, error) {
	var e bool
	err := r.db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM restaurant_owners ro JOIN users u ON ro.user_id=u.id WHERE u.email=$1)`, email).Scan(&e)
	return e, err
}

func (r *SQLRestaurantOwnerRepository) Delete(ctx context.Context, userID, restaurantID int64) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM restaurant_owners WHERE user_id=$1 AND restaurant_id=$2`, userID, restaurantID)
	return err
}

// ---- DeliveryAgent ----

type SQLDeliveryAgentRepository struct{ db *sql.DB }

func NewSQLDeliveryAgentRepository(db *sql.DB) *SQLDeliveryAgentRepository {
	return &SQLDeliveryAgentRepository{db: db}
}

func (r *SQLDeliveryAgentRepository) Create(ctx context.Context, a *entity.DeliveryAgent) error {
	now := time.Now().UTC()
	if a.CreatedAt.IsZero() {
		a.CreatedAt = now
	}
	a.UpdatedAt = now
	return r.db.QueryRowContext(ctx, `INSERT INTO delivery_agents (id, user_id, phone_number, vehicle_type, is_active, is_online, current_lat, current_lng, created_at, updated_at) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10) RETURNING id, created_at, updated_at`,
		a.ID, a.UserID, a.PhoneNumber, nullStr(a.VehicleType), a.IsActive, a.IsOnline, a.CurrentLat, a.CurrentLng, a.CreatedAt, a.UpdatedAt).Scan(&a.ID, &a.CreatedAt, &a.UpdatedAt)
}

func scanAgent(row rowScanner) (*entity.DeliveryAgent, error) {
	var a entity.DeliveryAgent
	var v sql.NullString
	err := row.Scan(&a.ID, &a.UserID, &a.PhoneNumber, &v, &a.IsActive, &a.IsOnline, &a.CurrentLat, &a.CurrentLng, &a.CreatedAt, &a.UpdatedAt)
	if err != nil {
		return nil, notFound(err)
	}
	a.VehicleType = v.String
	return &a, nil
}

func (r *SQLDeliveryAgentRepository) FindByID(ctx context.Context, id int64) (*entity.DeliveryAgent, error) {
	return scanAgent(r.db.QueryRowContext(ctx, `SELECT id, user_id, phone_number, vehicle_type, is_active, is_online, current_lat, current_lng, created_at, updated_at FROM delivery_agents WHERE id=$1`, id))
}

func (r *SQLDeliveryAgentRepository) FindByUserID(ctx context.Context, userID int64) (*entity.DeliveryAgent, error) {
	return scanAgent(r.db.QueryRowContext(ctx, `SELECT id, user_id, phone_number, vehicle_type, is_active, is_online, current_lat, current_lng, created_at, updated_at FROM delivery_agents WHERE user_id=$1`, userID))
}

func (r *SQLDeliveryAgentRepository) FindOnline(ctx context.Context) ([]*entity.DeliveryAgent, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id, user_id, phone_number, vehicle_type, is_active, is_online, current_lat, current_lng, created_at, updated_at FROM delivery_agents WHERE is_active=TRUE AND is_online=TRUE`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*entity.DeliveryAgent
	for rows.Next() {
		a, err := scanAgent(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

func (r *SQLDeliveryAgentRepository) Update(ctx context.Context, a *entity.DeliveryAgent) error {
	_, err := r.db.ExecContext(ctx, `UPDATE delivery_agents SET phone_number=$2, vehicle_type=$3, is_active=$4, is_online=$5, current_lat=$6, current_lng=$7, updated_at=$8 WHERE id=$1`,
		a.ID, a.PhoneNumber, nullStr(a.VehicleType), a.IsActive, a.IsOnline, a.CurrentLat, a.CurrentLng, time.Now().UTC())
	return err
}

// ---- CustomerNotificationPreference ----

type SQLCustomerNotificationPreferenceRepository struct{ db *sql.DB }

func NewSQLCustomerNotificationPreferenceRepository(db *sql.DB) *SQLCustomerNotificationPreferenceRepository {
	return &SQLCustomerNotificationPreferenceRepository{db: db}
}

func (r *SQLCustomerNotificationPreferenceRepository) Create(ctx context.Context, p *entity.CustomerNotificationPreference) error {
	now := time.Now().UTC()
	if p.CreatedAt.IsZero() {
		p.CreatedAt = now
	}
	p.UpdatedAt = now
	return r.db.QueryRowContext(ctx, `INSERT INTO customer_notification_preferences (id, customer_id, email_enabled, sms_enabled, push_enabled, created_at, updated_at) VALUES ($1,$2,$3,$4,$5,$6,$7) RETURNING id, created_at, updated_at`,
		p.ID, p.CustomerID, p.EmailEnabled, p.SMSEnabled, p.PushEnabled, p.CreatedAt, p.UpdatedAt).Scan(&p.ID, &p.CreatedAt, &p.UpdatedAt)
}

func (r *SQLCustomerNotificationPreferenceRepository) FindByCustomerID(ctx context.Context, customerID int64) (*entity.CustomerNotificationPreference, error) {
	var p entity.CustomerNotificationPreference
	err := r.db.QueryRowContext(ctx, `SELECT id, customer_id, email_enabled, sms_enabled, push_enabled, created_at, updated_at FROM customer_notification_preferences WHERE customer_id=$1`, customerID).
		Scan(&p.ID, &p.CustomerID, &p.EmailEnabled, &p.SMSEnabled, &p.PushEnabled, &p.CreatedAt, &p.UpdatedAt)
	return &p, notFound(err)
}

func (r *SQLCustomerNotificationPreferenceRepository) Update(ctx context.Context, p *entity.CustomerNotificationPreference) error {
	_, err := r.db.ExecContext(ctx, `UPDATE customer_notification_preferences SET email_enabled=$2, sms_enabled=$3, push_enabled=$4, updated_at=$5 WHERE customer_id=$1`,
		p.CustomerID, p.EmailEnabled, p.SMSEnabled, p.PushEnabled, time.Now().UTC())
	return err
}

// ---- AuditEvent ----

type SQLAuditEventRepository struct{ db *sql.DB }

func NewSQLAuditEventRepository(db *sql.DB) *SQLAuditEventRepository { return &SQLAuditEventRepository{db: db} }

func (r *SQLAuditEventRepository) Create(ctx context.Context, e *entity.AuditEvent) error {
	if e.CreatedAt.IsZero() {
		e.CreatedAt = time.Now().UTC()
	}
	return r.db.QueryRowContext(ctx, `INSERT INTO audit_events (id, actor_id, action, resource, resource_id, details, ip_address, user_agent, created_at) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9) RETURNING id`,
		e.ID, e.ActorID, e.Action, e.Resource, nullStr(e.ResourceID), nullStr(e.Details), nullStr(e.IPAddress), nullStr(e.UserAgent), e.CreatedAt).Scan(&e.ID)
}

func (r *SQLAuditEventRepository) FindByID(ctx context.Context, id int64) (*entity.AuditEvent, error) {
	var e entity.AuditEvent
	var rid, det, ip, ua sql.NullString
	err := r.db.QueryRowContext(ctx, `SELECT id, actor_id, action, resource, resource_id, details, ip_address, user_agent, created_at FROM audit_events WHERE id=$1`, id).
		Scan(&e.ID, &e.ActorID, &e.Action, &e.Resource, &rid, &det, &ip, &ua, &e.CreatedAt)
	if err != nil {
		return nil, notFound(err)
	}
	e.ResourceID, e.Details, e.IPAddress, e.UserAgent = rid.String, det.String, ip.String, ua.String
	return &e, nil
}

func (r *SQLAuditEventRepository) FindWithFilter(ctx context.Context, filter interface{}) ([]*entity.AuditEvent, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id, actor_id, action, resource, resource_id, details, ip_address, user_agent, created_at FROM audit_events ORDER BY created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*entity.AuditEvent
	for rows.Next() {
		var e entity.AuditEvent
		var rid, det, ip, ua sql.NullString
		if err := rows.Scan(&e.ID, &e.ActorID, &e.Action, &e.Resource, &rid, &det, &ip, &ua, &e.CreatedAt); err != nil {
			return nil, err
		}
		e.ResourceID, e.Details, e.IPAddress, e.UserAgent = rid.String, det.String, ip.String, ua.String
		out = append(out, &e)
	}
	return out, rows.Err()
}

// ---- FraudEvent ----

type SQLFraudEventRepository struct{ db *sql.DB }

func NewSQLFraudEventRepository(db *sql.DB) *SQLFraudEventRepository { return &SQLFraudEventRepository{db: db} }

func (r *SQLFraudEventRepository) Create(ctx context.Context, e *entity.FraudEvent) error {
	if e.CreatedAt.IsZero() {
		e.CreatedAt = time.Now().UTC()
	}
	rules := ""
	if len(e.TriggeredRules) > 0 {
		rules = e.TriggeredRules[0]
	}
	return r.db.QueryRowContext(ctx, `INSERT INTO fraud_events (id, customer_id, actor_id, action, risk_score, risk_level, triggered_rules, ip_address, user_agent, device_id, metadata, created_at) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12) RETURNING id`,
		e.ID, e.CustomerID, e.ActorID, e.Action, e.RiskScore, e.RiskLevel, nullStr(rules), nullStr(e.IPAddress), nullStr(e.UserAgent), nullStr(e.DeviceID), nullStr(e.Metadata), e.CreatedAt).Scan(&e.ID)
}

func (r *SQLFraudEventRepository) FindByID(ctx context.Context, id int64) (*entity.FraudEvent, error) {
	var e entity.FraudEvent
	var rules, ip, ua, dev, meta sql.NullString
	err := r.db.QueryRowContext(ctx, `SELECT id, customer_id, actor_id, action, risk_score, risk_level, triggered_rules, ip_address, user_agent, device_id, metadata, created_at FROM fraud_events WHERE id=$1`, id).
		Scan(&e.ID, &e.CustomerID, &e.ActorID, &e.Action, &e.RiskScore, &e.RiskLevel, &rules, &ip, &ua, &dev, &meta, &e.CreatedAt)
	if err != nil {
		return nil, notFound(err)
	}
	if rules.String != "" {
		e.TriggeredRules = []string{rules.String}
	}
	e.IPAddress, e.UserAgent, e.DeviceID, e.Metadata = ip.String, ua.String, dev.String, meta.String
	return &e, nil
}

func (r *SQLFraudEventRepository) FindWithFilter(ctx context.Context, filter interface{}) ([]*entity.FraudEvent, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id, customer_id, actor_id, action, risk_score, risk_level, triggered_rules, ip_address, user_agent, device_id, metadata, created_at FROM fraud_events ORDER BY created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*entity.FraudEvent
	for rows.Next() {
		var e entity.FraudEvent
		var rules, ip, ua, dev, meta sql.NullString
		if err := rows.Scan(&e.ID, &e.CustomerID, &e.ActorID, &e.Action, &e.RiskScore, &e.RiskLevel, &rules, &ip, &ua, &dev, &meta, &e.CreatedAt); err != nil {
			return nil, err
		}
		if rules.String != "" {
			e.TriggeredRules = []string{rules.String}
		}
		e.IPAddress, e.UserAgent, e.DeviceID, e.Metadata = ip.String, ua.String, dev.String, meta.String
		out = append(out, &e)
	}
	return out, rows.Err()
}

// ---- helpers ----

func nullStr(s string) sql.NullString {
	return sql.NullString{String: s, Valid: s != ""}
}

func nullTime(t *time.Time) sql.NullTime {
	if t == nil {
		return sql.NullTime{}
	}
	return sql.NullTime{Time: *t, Valid: true}
}

// ---- RsaSigningKeys ----

type SQLRsaSigningKeysRepository struct{ db *sql.DB }

func NewSQLRsaSigningKeysRepository(db *sql.DB) *SQLRsaSigningKeysRepository {
	return &SQLRsaSigningKeysRepository{db: db}
}

func (r *SQLRsaSigningKeysRepository) Create(ctx context.Context, k *entity.RsaSigningKeys) error {
	_, err := r.db.ExecContext(ctx, `INSERT INTO rsa_signing_keys (id, kid, private_key_pem, public_key_pem, algorithm, is_active, is_current, created_at, expires_at, updated_at) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,now())`,
		k.ID, k.KeyID, k.PrivateKey, k.PublicKey, k.Algorithm, k.IsActive, k.IsCurrent, k.CreatedAt, k.ExpiresAt)
	return err
}

func (r *SQLRsaSigningKeysRepository) FindByID(ctx context.Context, id int64) (*entity.RsaSigningKeys, error) {
	var k entity.RsaSigningKeys
	err := r.db.QueryRowContext(ctx, `SELECT id, kid, private_key_pem, public_key_pem, algorithm, is_active, is_current, created_at, expires_at, updated_at FROM rsa_signing_keys WHERE id=$1`, id).
		Scan(&k.ID, &k.KeyID, &k.PrivateKey, &k.PublicKey, &k.Algorithm, &k.IsActive, &k.IsCurrent, &k.CreatedAt, &k.ExpiresAt, &k.UpdatedAt)
	if err != nil {
		return nil, notFound(err)
	}
	return &k, nil
}

func (r *SQLRsaSigningKeysRepository) FindByKeyID(ctx context.Context, kid string) (*entity.RsaSigningKeys, error) {
	var k entity.RsaSigningKeys
	err := r.db.QueryRowContext(ctx, `SELECT id, kid, private_key_pem, public_key_pem, algorithm, is_active, is_current, created_at, expires_at, updated_at FROM rsa_signing_keys WHERE kid=$1`, kid).
		Scan(&k.ID, &k.KeyID, &k.PrivateKey, &k.PublicKey, &k.Algorithm, &k.IsActive, &k.IsCurrent, &k.CreatedAt, &k.ExpiresAt, &k.UpdatedAt)
	if err != nil {
		return nil, notFound(err)
	}
	return &k, nil
}

func (r *SQLRsaSigningKeysRepository) FindCurrent(ctx context.Context) (*entity.RsaSigningKeys, error) {
	var k entity.RsaSigningKeys
	err := r.db.QueryRowContext(ctx, `SELECT id, kid, private_key_pem, public_key_pem, algorithm, is_active, is_current, created_at, expires_at, updated_at FROM rsa_signing_keys WHERE is_current=true AND is_active=true ORDER BY created_at DESC LIMIT 1`).
		Scan(&k.ID, &k.KeyID, &k.PrivateKey, &k.PublicKey, &k.Algorithm, &k.IsActive, &k.IsCurrent, &k.CreatedAt, &k.ExpiresAt, &k.UpdatedAt)
	if err != nil {
		return nil, notFound(err)
	}
	return &k, nil
}

func (r *SQLRsaSigningKeysRepository) List(ctx context.Context, limit, offset int) ([]*entity.RsaSigningKeys, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id, kid, private_key_pem, public_key_pem, algorithm, is_active, is_current, created_at, expires_at, updated_at FROM rsa_signing_keys ORDER BY created_at DESC LIMIT $1 OFFSET $2`, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*entity.RsaSigningKeys
	for rows.Next() {
		var k entity.RsaSigningKeys
		var expiresAt sql.NullTime
		if err := rows.Scan(&k.ID, &k.KeyID, &k.PrivateKey, &k.PublicKey, &k.Algorithm, &k.IsActive, &k.IsCurrent, &k.CreatedAt, &expiresAt, &k.UpdatedAt); err != nil {
			return nil, err
		}
		if expiresAt.Valid {
			k.ExpiresAt = &expiresAt.Time
		}
		out = append(out, &k)
	}
	return out, rows.Err()
}

func (r *SQLRsaSigningKeysRepository) Update(ctx context.Context, k *entity.RsaSigningKeys) error {
	_, err := r.db.ExecContext(ctx, `UPDATE rsa_signing_keys SET private_key_pem=$2, public_key_pem=$3, algorithm=$4, is_active=$6, is_current=$7, expires_at=$8, updated_at=now() WHERE id=$1`,
		k.ID, k.PrivateKey, k.PublicKey, k.Algorithm, k.IsActive, k.IsCurrent, nullTime(k.ExpiresAt))
	return err
}

func (r *SQLRsaSigningKeysRepository) Deactivate(ctx context.Context, id int64) error {
	_, err := r.db.ExecContext(ctx, `UPDATE rsa_signing_keys SET is_active=false, updated_at=now() WHERE id=$1`, id)
	return err
}