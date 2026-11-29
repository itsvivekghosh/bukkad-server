package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/bhukkad/identity-go/internal/model"
	"github.com/bhukkad/platform-go/v2/database"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/shopspring/decimal"
)

// ExtendedRepositoryInterface covers identity features added on top of the core
// user/session/OAuth2 repositories: tenants, addresses, membership plans and
// customer memberships, favourites, affiliate codes and referrals, API keys,
// consent records, MFA recovery codes, account lockout, login audit and
// notification preferences.
type ExtendedRepositoryInterface interface {
	// Tenants
	CreateTenant(ctx context.Context, t *model.Tenant) error
	GetTenantByID(ctx context.Context, id uuid.UUID) (*model.Tenant, error)
	GetTenantBySlug(ctx context.Context, slug string) (*model.Tenant, error)
	GetTenantByDomain(ctx context.Context, domain string) (*model.Tenant, error)
	ListTenants(ctx context.Context) ([]*model.Tenant, error)
	UpdateTenant(ctx context.Context, t *model.Tenant) error
	DeleteTenant(ctx context.Context, id uuid.UUID) error

	// Addresses
	CreateAddress(ctx context.Context, a *model.Address) error
	GetAddressByID(ctx context.Context, id uuid.UUID) (*model.Address, error)
	ListAddresses(ctx context.Context, filter model.AddressFilter) ([]*model.Address, int64, error)
	UpdateAddress(ctx context.Context, a *model.Address) error
	DeleteAddress(ctx context.Context, id uuid.UUID) error
	ClearDefaultAddress(ctx context.Context, userID uuid.UUID) error

	// Membership plans
	CreateMembershipPlan(ctx context.Context, p *model.MembershipPlan) error
	GetMembershipPlanByID(ctx context.Context, id uuid.UUID) (*model.MembershipPlan, error)
	GetMembershipPlanByCode(ctx context.Context, code string) (*model.MembershipPlan, error)
	ListMembershipPlans(ctx context.Context, filter model.MembershipFilter) ([]*model.MembershipPlan, int64, error)
	UpdateMembershipPlan(ctx context.Context, p *model.MembershipPlan) error
	DeleteMembershipPlan(ctx context.Context, id uuid.UUID) error

	// Customer memberships
	CreateMembership(ctx context.Context, m *model.CustomerMembership) error
	GetMembershipByID(ctx context.Context, id uuid.UUID) (*model.CustomerMembership, error)
	GetActiveMembership(ctx context.Context, customerID uuid.UUID) (*model.CustomerMembership, error)
	ListMemberships(ctx context.Context, customerID uuid.UUID) ([]*model.CustomerMembership, error)
	UpdateMembership(ctx context.Context, m *model.CustomerMembership) error
	DeleteMembership(ctx context.Context, id uuid.UUID) error

	// Favourites
	AddFavorite(ctx context.Context, f *model.FavoriteRestaurant) error
	RemoveFavorite(ctx context.Context, userID, restaurantID uuid.UUID) error
	ListFavorites(ctx context.Context, filter model.FavoriteFilter) ([]*model.FavoriteRestaurant, int64, error)
	IsFavorite(ctx context.Context, userID, restaurantID uuid.UUID) (bool, error)

	// Affiliate codes
	CreateAffiliateCode(ctx context.Context, c *model.AffiliateCode) error
	GetAffiliateCode(ctx context.Context, code string) (*model.AffiliateCode, error)
	GetAffiliateCodeByUser(ctx context.Context, userID uuid.UUID) (*model.AffiliateCode, error)
	ListAffiliateCodes(ctx context.Context, filter model.AffiliateFilter) ([]*model.AffiliateCode, int64, error)
	UpdateAffiliateCode(ctx context.Context, c *model.AffiliateCode) error
	DeleteAffiliateCode(ctx context.Context, id uuid.UUID) error

	// Referrals
	CreateAffiliateReferral(ctx context.Context, r *model.AffiliateReferral) error
	GetAffiliateReferral(ctx context.Context, id uuid.UUID) (*model.AffiliateReferral, error)
	GetReferralByReferredUser(ctx context.Context, userID uuid.UUID) (*model.AffiliateReferral, error)
	ListReferralsByReferrer(ctx context.Context, referrerID uuid.UUID) ([]*model.AffiliateReferral, error)
	UpdateAffiliateReferral(ctx context.Context, r *model.AffiliateReferral) error
	CountReferralsByReferrer(ctx context.Context, referrerID uuid.UUID) (int64, error)

	// API keys
	CreateAPIKey(ctx context.Context, k *model.ApiKey) error
	GetAPIKeyByHash(ctx context.Context, hash string) (*model.ApiKey, error)
	GetAPIKeyByPrefix(ctx context.Context, prefix string) (*model.ApiKey, error)
	GetAPIKeyByID(ctx context.Context, id uuid.UUID) (*model.ApiKey, error)
	ListAPIKeys(ctx context.Context, filter model.ApiKeyFilter) ([]*model.ApiKey, int64, error)
	RevokeAPIKey(ctx context.Context, id uuid.UUID) error
	TouchAPIKey(ctx context.Context, id uuid.UUID) error

	// Consent records
	CreateConsentRecord(ctx context.Context, r *model.ConsentRecord) error
	ListConsentRecords(ctx context.Context, filter model.ConsentFilter) ([]*model.ConsentRecord, int64, error)

	// MFA recovery codes
	CreateBackupCodes(ctx context.Context, codes []*model.MFABackupCode) error
	GetBackupCode(ctx context.Context, userID uuid.UUID, codeHash string) (*model.MFABackupCode, error)
	ConsumeBackupCode(ctx context.Context, id uuid.UUID) error
	ListBackupCodes(ctx context.Context, userID uuid.UUID) ([]*model.MFABackupCode, error)
	DeleteBackupCodes(ctx context.Context, userID uuid.UUID) error

	// Lockout
	GetLockout(ctx context.Context, userID uuid.UUID) (*model.AccountLockout, error)
	UpsertLockout(ctx context.Context, l *model.AccountLockout) error
	ClearLockout(ctx context.Context, userID uuid.UUID) error
	ListLockouts(ctx context.Context, filter model.LockoutFilter) ([]*model.AccountLockout, int64, error)

	// Login audit
	CreateLoginAudit(ctx context.Context, a *model.LoginAudit) error
	ListLoginAudits(ctx context.Context, filter model.LoginAuditFilter) ([]*model.LoginAudit, int64, error)

	// Notification preferences
	UpsertNotificationPreference(ctx context.Context, p *model.NotificationPreference) error
	ListNotificationPreferences(ctx context.Context, userID uuid.UUID) ([]*model.NotificationPreference, error)

	// Devices
	CreateDevice(ctx context.Context, device *model.Device) error
	GetDevice(ctx context.Context, userID uuid.UUID, deviceID string) (*model.Device, error)
	GetDeviceByID(ctx context.Context, id uuid.UUID) (*model.Device, error)
	GetUserDevices(ctx context.Context, userID uuid.UUID) ([]*model.Device, error)
	ListDevices(ctx context.Context, filter model.DeviceFilter) ([]*model.Device, int64, error)
	UpdateDevice(ctx context.Context, device *model.Device) error
	DeleteDevice(ctx context.Context, userID uuid.UUID, deviceID string) error
	TrustDevice(ctx context.Context, userID uuid.UUID, deviceID string) error
	UntrustDevice(ctx context.Context, userID uuid.UUID, deviceID string) error
	GetTrustedDevices(ctx context.Context, userID uuid.UUID) ([]*model.Device, error)
}

// ExtendedRepository is the pgx implementation of ExtendedRepositoryInterface.
type ExtendedRepository struct {
	db *database.Pool
}

var _ ExtendedRepositoryInterface = (*ExtendedRepository)(nil)

func NewExtendedRepository(db *database.Pool) *ExtendedRepository {
	return &ExtendedRepository{db: db}
}

const addressColumns = `id, user_id, label, recipient, phone, line1, line2, landmark,
	city, state, pincode, country, latitude, longitude, is_default, created_at, updated_at`

func scanAddress(row interface{ Scan(...interface{}) error }) (*model.Address, error) {
	var a model.Address
	err := row.Scan(
		&a.ID, &a.UserID, &a.Label, &a.Recipient, &a.Phone, &a.Line1, &a.Line2, &a.Landmark,
		&a.City, &a.State, &a.Pincode, &a.Country, &a.Latitude, &a.Longitude, &a.IsDefault,
		&a.CreatedAt, &a.UpdatedAt,
	)
	return &a, err
}

const deviceColumns = `id, user_id, device_id, name, platform, push_token, last_active_at, is_trusted, trusted_at, created_at, updated_at`

func scanDevice(row interface{ Scan(...interface{}) error }) (*model.Device, error) {
	var d model.Device
	err := row.Scan(
		&d.ID, &d.UserID, &d.DeviceID, &d.Name, &d.Platform, &d.PushToken,
		&d.LastActiveAt, &d.IsTrusted, &d.TrustedAt, &d.CreatedAt, &d.UpdatedAt,
	)
	return &d, err
}

// --- Tenants ---

func (r *ExtendedRepository) CreateTenant(ctx context.Context, t *model.Tenant) error {
	if t.ID == uuid.Nil {
		t.ID = uuid.New()
	}
	if t.Status == "" {
		t.Status = model.TenantStatusActive
	}
	t.CreatedAt = time.Now().UTC()
	t.UpdatedAt = t.CreatedAt

	query := `
		INSERT INTO tenants (id, name, slug, domain, brand_name, status, settings, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
	`
	_, err := r.db.Exec(ctx, query,
		t.ID, t.Name, t.Slug, t.Domain, t.BrandName, t.Status, t.Settings, t.CreatedAt, t.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("create tenant: %w", err)
	}
	return nil
}

func (r *ExtendedRepository) GetTenantByID(ctx context.Context, id uuid.UUID) (*model.Tenant, error) {
	query := `
		SELECT id, name, slug, domain, brand_name, status, settings, created_at, updated_at, deleted_at
		FROM tenants WHERE id = $1 AND deleted_at IS NULL
	`
	var t model.Tenant
	err := r.db.QueryRow(ctx, query, id).Scan(
		&t.ID, &t.Name, &t.Slug, &t.Domain, &t.BrandName, &t.Status, &t.Settings,
		&t.CreatedAt, &t.UpdatedAt, &t.DeletedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func (r *ExtendedRepository) GetTenantBySlug(ctx context.Context, slug string) (*model.Tenant, error) {
	query := `
		SELECT id, name, slug, domain, brand_name, status, settings, created_at, updated_at, deleted_at
		FROM tenants WHERE slug = $1 AND deleted_at IS NULL
	`
	var t model.Tenant
	err := r.db.QueryRow(ctx, query, slug).Scan(
		&t.ID, &t.Name, &t.Slug, &t.Domain, &t.BrandName, &t.Status, &t.Settings,
		&t.CreatedAt, &t.UpdatedAt, &t.DeletedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func (r *ExtendedRepository) GetTenantByDomain(ctx context.Context, domain string) (*model.Tenant, error) {
	query := `
		SELECT id, name, slug, domain, brand_name, status, settings, created_at, updated_at, deleted_at
		FROM tenants WHERE domain = $1 AND deleted_at IS NULL
	`
	var t model.Tenant
	err := r.db.QueryRow(ctx, query, domain).Scan(
		&t.ID, &t.Name, &t.Slug, &t.Domain, &t.BrandName, &t.Status, &t.Settings,
		&t.CreatedAt, &t.UpdatedAt, &t.DeletedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func (r *ExtendedRepository) ListTenants(ctx context.Context) ([]*model.Tenant, error) {
	query := `
		SELECT id, name, slug, domain, brand_name, status, settings, created_at, updated_at, deleted_at
		FROM tenants WHERE deleted_at IS NULL ORDER BY name
	`
	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]*model.Tenant, 0)
	for rows.Next() {
		var t model.Tenant
		if err := rows.Scan(
			&t.ID, &t.Name, &t.Slug, &t.Domain, &t.BrandName, &t.Status, &t.Settings,
			&t.CreatedAt, &t.UpdatedAt, &t.DeletedAt,
		); err != nil {
			return nil, err
		}
		out = append(out, &t)
	}
	return out, rows.Err()
}

func (r *ExtendedRepository) UpdateTenant(ctx context.Context, t *model.Tenant) error {
	t.UpdatedAt = time.Now().UTC()
	query := `
		UPDATE tenants
		SET name = $2, slug = $3, domain = $4, brand_name = $5, status = $6, settings = $7, updated_at = $8
		WHERE id = $1 AND deleted_at IS NULL
	`
	tag, err := r.db.Exec(ctx, query, t.ID, t.Name, t.Slug, t.Domain, t.BrandName, t.Status, t.Settings, t.UpdatedAt)
	if err != nil {
		return fmt.Errorf("update tenant: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("tenant not found: %s", t.ID)
	}
	return nil
}

func (r *ExtendedRepository) DeleteTenant(ctx context.Context, id uuid.UUID) error {
	query := `UPDATE tenants SET deleted_at = NOW(), updated_at = NOW() WHERE id = $1`
	tag, err := r.db.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("delete tenant: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("tenant not found: %s", id)
	}
	return nil
}

// --- Addresses ---

func (r *ExtendedRepository) CreateAddress(ctx context.Context, a *model.Address) error {
	if a.ID == uuid.Nil {
		a.ID = uuid.New()
	}
	if a.Country == "" {
		a.Country = "IN"
	}
	a.CreatedAt = time.Now().UTC()
	a.UpdatedAt = a.CreatedAt

	query := `
		INSERT INTO addresses (
			id, user_id, label, recipient, phone, line1, line2, landmark,
			city, state, pincode, country, latitude, longitude, is_default, created_at, updated_at
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17)
	`
	_, err := r.db.Exec(ctx, query,
		a.ID, a.UserID, a.Label, a.Recipient, a.Phone, a.Line1, a.Line2, a.Landmark,
		a.City, a.State, a.Pincode, a.Country, a.Latitude, a.Longitude, a.IsDefault,
		a.CreatedAt, a.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("create address: %w", err)
	}
	return nil
}

func (r *ExtendedRepository) GetAddressByID(ctx context.Context, id uuid.UUID) (*model.Address, error) {
	a, err := scanAddress(r.db.QueryRow(ctx,
		`SELECT `+addressColumns+` FROM addresses WHERE id = $1`, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return a, nil
}

func (r *ExtendedRepository) ListAddresses(ctx context.Context, filter model.AddressFilter) ([]*model.Address, int64, error) {
	if filter.UserID == nil {
		return nil, 0, errors.New("user id is required")
	}
	if filter.Limit <= 0 {
		filter.Limit = 50
	}
	rows, err := r.db.Query(ctx,
		`SELECT `+addressColumns+` FROM addresses
		 WHERE user_id = $1 ORDER BY is_default DESC, created_at DESC LIMIT $2 OFFSET $3`,
		*filter.UserID, filter.Limit, filter.Offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	out := make([]*model.Address, 0)
	for rows.Next() {
		a, err := scanAddress(rows)
		if err != nil {
			return nil, 0, err
		}
		out = append(out, a)
	}

	var total int64
	err = r.db.QueryRow(ctx, `SELECT COUNT(*) FROM addresses WHERE user_id = $1`, *filter.UserID).Scan(&total)
	if err != nil {
		return out, 0, err
	}

	return out, total, rows.Err()
}

func (r *ExtendedRepository) UpdateAddress(ctx context.Context, a *model.Address) error {
	a.UpdatedAt = time.Now().UTC()
	query := `
		UPDATE addresses SET
			label = $2, recipient = $3, phone = $4, line1 = $5, line2 = $6, landmark = $7,
			city = $8, state = $9, pincode = $10, country = $11, latitude = $12,
			longitude = $13, is_default = $14, updated_at = $15
		WHERE id = $1
	`
	tag, err := r.db.Exec(ctx, query,
		a.ID, a.Label, a.Recipient, a.Phone, a.Line1, a.Line2, a.Landmark,
		a.City, a.State, a.Pincode, a.Country, a.Latitude, a.Longitude, a.IsDefault, a.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("update address: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("address not found: %s", a.ID)
	}
	return nil
}

func (r *ExtendedRepository) DeleteAddress(ctx context.Context, id uuid.UUID) error {
	tag, err := r.db.Exec(ctx, `DELETE FROM addresses WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("delete address: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("address not found: %s", id)
	}
	return nil
}

func (r *ExtendedRepository) ClearDefaultAddress(ctx context.Context, userID uuid.UUID) error {
	_, err := r.db.Exec(ctx,
		`UPDATE addresses SET is_default = FALSE, updated_at = NOW()
		 WHERE user_id = $1 AND is_default = TRUE`,
		userID)
	return err
}

// --- Membership plans ---

const membershipPlanColumns = `id, code, name, description, price, currency, billing_period, benefits, is_active, created_at, updated_at`

func scanPlan(row interface{ Scan(...interface{}) error }) (*model.MembershipPlan, error) {
	var p model.MembershipPlan
	err := row.Scan(
		&p.ID, &p.Code, &p.Name, &p.Description, &p.Price, &p.Currency,
		&p.BillingPeriod, &p.Benefits, &p.IsActive, &p.CreatedAt, &p.UpdatedAt,
	)
	return &p, err
}

func (r *ExtendedRepository) CreateMembershipPlan(ctx context.Context, p *model.MembershipPlan) error {
	if p.ID == uuid.Nil {
		p.ID = uuid.New()
	}
	if p.Currency == "" {
		p.Currency = "INR"
	}
	p.CreatedAt = time.Now().UTC()
	p.UpdatedAt = p.CreatedAt

	query := `
		INSERT INTO membership_plans (
			id, code, name, description, price, currency, billing_period, benefits, is_active, created_at, updated_at
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)
	`
	_, err := r.db.Exec(ctx, query,
		p.ID, p.Code, p.Name, p.Description, p.Price, p.Currency,
		p.BillingPeriod, p.Benefits, p.IsActive, p.CreatedAt, p.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("create membership plan: %w", err)
	}
	return nil
}

func (r *ExtendedRepository) GetMembershipPlanByID(ctx context.Context, id uuid.UUID) (*model.MembershipPlan, error) {
	p, err := scanPlan(r.db.QueryRow(ctx,
		`SELECT `+membershipPlanColumns+` FROM membership_plans WHERE id = $1`, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return p, nil
}

func (r *ExtendedRepository) GetMembershipPlanByCode(ctx context.Context, code string) (*model.MembershipPlan, error) {
	p, err := scanPlan(r.db.QueryRow(ctx,
		`SELECT `+membershipPlanColumns+` FROM membership_plans WHERE code = $1`, code))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return p, nil
}

func (r *ExtendedRepository) ListMembershipPlans(ctx context.Context, filter model.MembershipFilter) ([]*model.MembershipPlan, int64, error) {
	if filter.Limit <= 0 {
		filter.Limit = 50
	}
	query := `
		SELECT ` + membershipPlanColumns + `
		FROM membership_plans
		WHERE ($1::boolean IS NULL OR is_active = $1)
		ORDER BY price ASC LIMIT $2 OFFSET $3
	`
	rows, err := r.db.Query(ctx, query, filter.Active, filter.Limit, filter.Offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	out := make([]*model.MembershipPlan, 0)
	for rows.Next() {
		p, err := scanPlan(rows)
		if err != nil {
			return nil, 0, err
		}
		out = append(out, p)
	}

	var total int64
	err = r.db.QueryRow(ctx, `SELECT COUNT(*) FROM membership_plans WHERE ($1::boolean IS NULL OR is_active = $1)`, filter.Active).Scan(&total)
	if err != nil {
		return out, 0, err
	}

	return out, total, rows.Err()
}

func (r *ExtendedRepository) UpdateMembershipPlan(ctx context.Context, p *model.MembershipPlan) error {
	p.UpdatedAt = time.Now().UTC()
	query := `
		UPDATE membership_plans SET
			name = $2, description = $3, price = $4, currency = $5,
			billing_period = $6, benefits = $7, is_active = $8, updated_at = $9
		WHERE id = $1
	`
	tag, err := r.db.Exec(ctx, query,
		p.ID, p.Name, p.Description, p.Price, p.Currency,
		p.BillingPeriod, p.Benefits, p.IsActive, p.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("update membership plan: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("membership plan not found: %s", p.ID)
	}
	return nil
}

func (r *ExtendedRepository) DeleteMembershipPlan(ctx context.Context, id uuid.UUID) error {
	tag, err := r.db.Exec(ctx, `DELETE FROM membership_plans WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("delete membership plan: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("membership plan not found: %s", id)
	}
	return nil
}

// --- Customer memberships ---

const membershipColumns = `id, customer_id, plan_id, status, started_at, expires_at, cancelled_at, created_at, updated_at`

func scanMembership(row interface{ Scan(...interface{}) error }) (*model.CustomerMembership, error) {
	var m model.CustomerMembership
	err := row.Scan(
		&m.ID, &m.CustomerID, &m.PlanID, &m.Status, &m.StartedAt,
		&m.ExpiresAt, &m.CancelledAt, &m.CreatedAt, &m.UpdatedAt,
	)
	return &m, err
}

func (r *ExtendedRepository) CreateMembership(ctx context.Context, m *model.CustomerMembership) error {
	if m.ID == uuid.Nil {
		m.ID = uuid.New()
	}
	if m.Status == "" {
		m.Status = model.MembershipStatusActive
	}
	if m.StartedAt.IsZero() {
		m.StartedAt = time.Now().UTC()
	}
	m.CreatedAt = time.Now().UTC()
	m.UpdatedAt = m.CreatedAt

	query := `
		INSERT INTO customer_memberships (
			id, customer_id, plan_id, status, started_at, expires_at, cancelled_at, created_at, updated_at
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)
	`
	_, err := r.db.Exec(ctx, query,
		m.ID, m.CustomerID, m.PlanID, m.Status, m.StartedAt,
		m.ExpiresAt, m.CancelledAt, m.CreatedAt, m.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("create membership: %w", err)
	}
	return nil
}

func (r *ExtendedRepository) GetMembershipByID(ctx context.Context, id uuid.UUID) (*model.CustomerMembership, error) {
	m, err := scanMembership(r.db.QueryRow(ctx,
		`SELECT `+membershipColumns+` FROM customer_memberships WHERE id = $1`, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return m, nil
}

func (r *ExtendedRepository) GetActiveMembership(ctx context.Context, customerID uuid.UUID) (*model.CustomerMembership, error) {
	query := `
		SELECT ` + membershipColumns + `
		FROM customer_memberships
		WHERE customer_id = $1 AND status = $2
		  AND (expires_at IS NULL OR expires_at > NOW())
		ORDER BY created_at DESC
		LIMIT 1
	`
	m, err := scanMembership(r.db.QueryRow(ctx, query, customerID, model.MembershipStatusActive))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return m, nil
}

func (r *ExtendedRepository) ListMemberships(ctx context.Context, customerID uuid.UUID) ([]*model.CustomerMembership, error) {
	rows, err := r.db.Query(ctx,
		`SELECT `+membershipColumns+` FROM customer_memberships
		 WHERE customer_id = $1 ORDER BY created_at DESC`, customerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]*model.CustomerMembership, 0)
	for rows.Next() {
		m, err := scanMembership(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

func (r *ExtendedRepository) UpdateMembership(ctx context.Context, m *model.CustomerMembership) error {
	m.UpdatedAt = time.Now().UTC()
	query := `
		UPDATE customer_memberships SET
			status = $2, expires_at = $3, cancelled_at = $4, updated_at = $5
		WHERE id = $1
	`
	tag, err := r.db.Exec(ctx, query, m.ID, m.Status, m.ExpiresAt, m.CancelledAt, m.UpdatedAt)
	if err != nil {
		return fmt.Errorf("update membership: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("membership not found: %s", m.ID)
	}
	return nil
}

func (r *ExtendedRepository) DeleteMembership(ctx context.Context, id uuid.UUID) error {
	tag, err := r.db.Exec(ctx, `DELETE FROM customer_memberships WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("delete membership: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("membership not found: %s", id)
	}
	return nil
}

// --- Favourites ---

func (r *ExtendedRepository) AddFavorite(ctx context.Context, f *model.FavoriteRestaurant) error {
	if f.ID == uuid.Nil {
		f.ID = uuid.New()
	}
	f.CreatedAt = time.Now().UTC()
	query := `
		INSERT INTO favorite_restaurants (id, user_id, restaurant_id, created_at)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (user_id, restaurant_id) DO NOTHING
	`
	if _, err := r.db.Exec(ctx, query, f.ID, f.UserID, f.RestaurantID, f.CreatedAt); err != nil {
		return fmt.Errorf("add favorite: %w", err)
	}
	return nil
}

func (r *ExtendedRepository) RemoveFavorite(ctx context.Context, userID, restaurantID uuid.UUID) error {
	tag, err := r.db.Exec(ctx,
		`DELETE FROM favorite_restaurants WHERE user_id = $1 AND restaurant_id = $2`,
		userID, restaurantID)
	if err != nil {
		return fmt.Errorf("remove favorite: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("favorite not found")
	}
	return nil
}

func (r *ExtendedRepository) ListFavorites(ctx context.Context, filter model.FavoriteFilter) ([]*model.FavoriteRestaurant, int64, error) {
	if filter.UserID == nil {
		return nil, 0, errors.New("user id is required")
	}
	if filter.Limit <= 0 {
		filter.Limit = 50
	}
	rows, err := r.db.Query(ctx,
		`SELECT id, user_id, restaurant_id, created_at FROM favorite_restaurants
		 WHERE user_id = $1 ORDER BY created_at DESC LIMIT $2 OFFSET $3`,
		*filter.UserID, filter.Limit, filter.Offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	out := make([]*model.FavoriteRestaurant, 0)
	for rows.Next() {
		var f model.FavoriteRestaurant
		if err := rows.Scan(&f.ID, &f.UserID, &f.RestaurantID, &f.CreatedAt); err != nil {
			return nil, 0, err
		}
		out = append(out, &f)
	}

	var total int64
	err = r.db.QueryRow(ctx, `SELECT COUNT(*) FROM favorite_restaurants WHERE user_id = $1`, *filter.UserID).Scan(&total)
	if err != nil {
		return out, 0, err
	}

	return out, total, rows.Err()
}

func (r *ExtendedRepository) IsFavorite(ctx context.Context, userID, restaurantID uuid.UUID) (bool, error) {
	var exists bool
	err := r.db.QueryRow(ctx,
		`SELECT EXISTS(SELECT 1 FROM favorite_restaurants WHERE user_id = $1 AND restaurant_id = $2)`,
		userID, restaurantID).Scan(&exists)
	return exists, err
}

// --- Affiliate codes ---

const affiliateColumns = `id, user_id, code, status, expires_at, created_at, updated_at`

func scanAffiliate(row interface{ Scan(...interface{}) error }) (*model.AffiliateCode, error) {
	var c model.AffiliateCode
	err := row.Scan(&c.ID, &c.UserID, &c.Code, &c.Status, &c.ExpiresAt, &c.CreatedAt, &c.UpdatedAt)
	return &c, err
}

func (r *ExtendedRepository) CreateAffiliateCode(ctx context.Context, c *model.AffiliateCode) error {
	if c.ID == uuid.Nil {
		c.ID = uuid.New()
	}
	if c.Status == "" {
		c.Status = model.AffiliateStatusActive
	}
	c.CreatedAt = time.Now().UTC()
	c.UpdatedAt = c.CreatedAt

	query := `
		INSERT INTO affiliate_codes (id, user_id, code, status, expires_at, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`
	_, err := r.db.Exec(ctx, query,
		c.ID, c.UserID, c.Code, c.Status, c.ExpiresAt, c.CreatedAt, c.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("create affiliate code: %w", err)
	}
	return nil
}

func (r *ExtendedRepository) GetAffiliateCode(ctx context.Context, code string) (*model.AffiliateCode, error) {
	c, err := scanAffiliate(r.db.QueryRow(ctx,
		`SELECT `+affiliateColumns+` FROM affiliate_codes WHERE code = $1`, code))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return c, nil
}

func (r *ExtendedRepository) GetAffiliateCodeByUser(ctx context.Context, userID uuid.UUID) (*model.AffiliateCode, error) {
	c, err := scanAffiliate(r.db.QueryRow(ctx,
		`SELECT `+affiliateColumns+` FROM affiliate_codes
		 WHERE user_id = $1 ORDER BY created_at DESC LIMIT 1`, userID))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return c, nil
}

func (r *ExtendedRepository) ListAffiliateCodes(ctx context.Context, filter model.AffiliateFilter) ([]*model.AffiliateCode, int64, error) {
	if filter.Limit <= 0 {
		filter.Limit = 50
	}
	rows, err := r.db.Query(ctx,
		`SELECT `+affiliateColumns+` FROM affiliate_codes
		 WHERE user_id = $1 AND ($2::text IS NULL OR status = $2)
		 ORDER BY created_at DESC LIMIT $3 OFFSET $4`,
		filter.UserID, nullableString(filter.Status), filter.Limit, filter.Offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	out := make([]*model.AffiliateCode, 0)
	for rows.Next() {
		c, err := scanAffiliate(rows)
		if err != nil {
			return nil, 0, err
		}
		out = append(out, c)
	}

	var total int64
	err = r.db.QueryRow(ctx, `SELECT COUNT(*) FROM affiliate_codes WHERE user_id = $1 AND ($2::text IS NULL OR status = $2)`, filter.UserID, nullableString(filter.Status)).Scan(&total)
	if err != nil {
		return out, 0, err
	}

	return out, total, rows.Err()
}

func (r *ExtendedRepository) UpdateAffiliateCode(ctx context.Context, c *model.AffiliateCode) error {
	c.UpdatedAt = time.Now().UTC()
	query := `
		UPDATE affiliate_codes SET status = $2, expires_at = $3, updated_at = $4 WHERE id = $1
	`
	tag, err := r.db.Exec(ctx, query, c.ID, c.Status, c.ExpiresAt, c.UpdatedAt)
	if err != nil {
		return fmt.Errorf("update affiliate code: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("affiliate code not found: %s", c.ID)
	}
	return nil
}

func (r *ExtendedRepository) DeleteAffiliateCode(ctx context.Context, id uuid.UUID) error {
	tag, err := r.db.Exec(ctx, `DELETE FROM affiliate_codes WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("delete affiliate code: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("affiliate code not found: %s", id)
	}
	return nil
}

// --- Referrals ---

const referralColumns = `id, affiliate_code_id, referrer_user_id, referred_user_id, referred_phone, status, converted_at, created_at`

func scanReferral(row interface{ Scan(...interface{}) error }) (*model.AffiliateReferral, error) {
	var r model.AffiliateReferral
	err := row.Scan(
		&r.ID, &r.AffiliateCodeID, &r.ReferrerUserID, &r.ReferredUserID,
		&r.ReferredPhone, &r.Status, &r.ConvertedAt, &r.CreatedAt,
	)
	return &r, err
}

func (r *ExtendedRepository) CreateAffiliateReferral(ctx context.Context, ref *model.AffiliateReferral) error {
	if ref.ID == uuid.Nil {
		ref.ID = uuid.New()
	}
	if ref.Status == "" {
		ref.Status = model.ReferralStatusPending
	}
	ref.CreatedAt = time.Now().UTC()

	query := `
		INSERT INTO affiliate_referrals (
			id, affiliate_code_id, referrer_user_id, referred_user_id,
			referred_phone, status, converted_at, created_at
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8)
	`
	_, err := r.db.Exec(ctx, query,
		ref.ID, ref.AffiliateCodeID, ref.ReferrerUserID, ref.ReferredUserID,
		ref.ReferredPhone, ref.Status, ref.ConvertedAt, ref.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("create affiliate referral: %w", err)
	}
	return nil
}

func (r *ExtendedRepository) GetAffiliateReferral(ctx context.Context, id uuid.UUID) (*model.AffiliateReferral, error) {
	ref, err := scanReferral(r.db.QueryRow(ctx,
		`SELECT `+referralColumns+` FROM affiliate_referrals WHERE id = $1`, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return ref, nil
}

func (r *ExtendedRepository) GetReferralByReferredUser(ctx context.Context, userID uuid.UUID) (*model.AffiliateReferral, error) {
	ref, err := scanReferral(r.db.QueryRow(ctx,
		`SELECT `+referralColumns+` FROM affiliate_referrals
		 WHERE referred_user_id = $1 ORDER BY created_at DESC LIMIT 1`, userID))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return ref, nil
}

func (r *ExtendedRepository) ListReferralsByReferrer(ctx context.Context, referrerID uuid.UUID) ([]*model.AffiliateReferral, error) {
	rows, err := r.db.Query(ctx,
		`SELECT `+referralColumns+` FROM affiliate_referrals
		 WHERE referrer_user_id = $1 ORDER BY created_at DESC`, referrerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]*model.AffiliateReferral, 0)
	for rows.Next() {
		ref, err := scanReferral(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, ref)
	}
	return out, rows.Err()
}

func (r *ExtendedRepository) UpdateAffiliateReferral(ctx context.Context, ref *model.AffiliateReferral) error {
	query := `
		UPDATE affiliate_referrals
		SET referred_user_id = $2, referred_phone = $3, status = $4, converted_at = $5
		WHERE id = $1
	`
	tag, err := r.db.Exec(ctx, query,
		ref.ID, ref.ReferredUserID, ref.ReferredPhone, ref.Status, ref.ConvertedAt)
	if err != nil {
		return fmt.Errorf("update affiliate referral: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("referral not found: %s", ref.ID)
	}
	return nil
}

func (r *ExtendedRepository) CountReferralsByReferrer(ctx context.Context, referrerID uuid.UUID) (int64, error) {
	var count int64
	err := r.db.QueryRow(ctx,
		`SELECT COUNT(*) FROM affiliate_referrals WHERE referrer_user_id = $1`, referrerID).Scan(&count)
	return count, err
}

// --- API keys ---

const apiKeyColumns = `id, user_id, tenant_id, name, key_prefix, key_hash, scopes, is_active, last_used_at, expires_at, created_at, updated_at, revoked_at`

func scanAPIKey(row interface{ Scan(...interface{}) error }) (*model.ApiKey, error) {
	var k model.ApiKey
	err := row.Scan(
		&k.ID, &k.UserID, &k.TenantID, &k.Name, &k.KeyPrefix, &k.KeyHash, &k.Scopes,
		&k.IsActive, &k.LastUsedAt, &k.ExpiresAt, &k.CreatedAt, &k.UpdatedAt, &k.RevokedAt,
	)
	return &k, err
}

func (r *ExtendedRepository) CreateAPIKey(ctx context.Context, k *model.ApiKey) error {
	if k.ID == uuid.Nil {
		k.ID = uuid.New()
	}
	if k.Scopes == nil {
		k.Scopes = model.JSONSlice{}
	}
	k.CreatedAt = time.Now().UTC()
	k.UpdatedAt = k.CreatedAt

	query := `
		INSERT INTO api_keys (
			id, user_id, tenant_id, name, key_prefix, key_hash, scopes,
			is_active, last_used_at, expires_at, created_at, updated_at
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)
	`
	_, err := r.db.Exec(ctx, query,
		k.ID, k.UserID, k.TenantID, k.Name, k.KeyPrefix, k.KeyHash, k.Scopes,
		k.IsActive, k.LastUsedAt, k.ExpiresAt, k.CreatedAt, k.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("create api key: %w", err)
	}
	return nil
}

func (r *ExtendedRepository) GetAPIKeyByHash(ctx context.Context, hash string) (*model.ApiKey, error) {
	k, err := scanAPIKey(r.db.QueryRow(ctx,
		`SELECT `+apiKeyColumns+` FROM api_keys WHERE key_hash = $1`, hash))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return k, nil
}

func (r *ExtendedRepository) GetAPIKeyByPrefix(ctx context.Context, prefix string) (*model.ApiKey, error) {
	k, err := scanAPIKey(r.db.QueryRow(ctx,
		`SELECT `+apiKeyColumns+` FROM api_keys WHERE key_prefix = $1 AND is_active = TRUE`, prefix))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return k, nil
}

func (r *ExtendedRepository) GetAPIKeyByID(ctx context.Context, id uuid.UUID) (*model.ApiKey, error) {
	k, err := scanAPIKey(r.db.QueryRow(ctx,
		`SELECT `+apiKeyColumns+` FROM api_keys WHERE id = $1`, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return k, nil
}

func (r *ExtendedRepository) ListAPIKeys(ctx context.Context, filter model.ApiKeyFilter) ([]*model.ApiKey, int64, error) {
	if filter.Limit <= 0 {
		filter.Limit = 50
	}
	query := `
		SELECT ` + apiKeyColumns + `
		FROM api_keys
		WHERE ($1::uuid IS NULL OR user_id = $1)
		  AND ($2::uuid IS NULL OR tenant_id = $2)
		  AND ($3::boolean IS NULL OR is_active = $3)
		ORDER BY created_at DESC LIMIT $4 OFFSET $5
	`
	rows, err := r.db.Query(ctx, query, filter.UserID, filter.TenantID, filter.IsActive, filter.Limit, filter.Offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	out := make([]*model.ApiKey, 0)
	for rows.Next() {
		k, err := scanAPIKey(rows)
		if err != nil {
			return nil, 0, err
		}
		out = append(out, k)
	}

	var total int64
	err = r.db.QueryRow(ctx, `SELECT COUNT(*) FROM api_keys WHERE ($1::uuid IS NULL OR user_id = $1) AND ($2::uuid IS NULL OR tenant_id = $2) AND ($3::boolean IS NULL OR is_active = $3)`, filter.UserID, filter.TenantID, filter.IsActive).Scan(&total)
	if err != nil {
		return out, 0, err
	}

	return out, total, rows.Err()
}

func (r *ExtendedRepository) RevokeAPIKey(ctx context.Context, id uuid.UUID) error {
	tag, err := r.db.Exec(ctx,
		`UPDATE api_keys SET is_active = FALSE, revoked_at = NOW(), updated_at = NOW() WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("revoke api key: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("api key not found: %s", id)
	}
	return nil
}

func (r *ExtendedRepository) TouchAPIKey(ctx context.Context, id uuid.UUID) error {
	_, err := r.db.Exec(ctx, `UPDATE api_keys SET last_used_at = NOW() WHERE id = $1`, id)
	return err
}

// --- Consent records ---

func (r *ExtendedRepository) CreateConsentRecord(ctx context.Context, rec *model.ConsentRecord) error {
	if rec.ID == uuid.Nil {
		rec.ID = uuid.New()
	}
	if rec.CreatedAt.IsZero() {
		rec.CreatedAt = time.Now().UTC()
	}
	query := `
		INSERT INTO consent_records (
			id, user_id, consent_id, type, action, version, ip_address, user_agent, created_at
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)
	`
	_, err := r.db.Exec(ctx, query,
		rec.ID, rec.UserID, rec.ConsentID, rec.Type, rec.Action, rec.Version,
		rec.IPAddress, rec.UserAgent, rec.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("create consent record: %w", err)
	}
	return nil
}

func (r *ExtendedRepository) ListConsentRecords(ctx context.Context, filter model.ConsentFilter) ([]*model.ConsentRecord, int64, error) {
	if filter.Limit <= 0 {
		filter.Limit = 50
	}
	rows, err := r.db.Query(ctx,
		`SELECT id, user_id, consent_id, type, action, version, ip_address, user_agent, created_at
		 FROM consent_records
		 WHERE user_id = $1 AND ($2::text IS NULL OR type = $2)
		 ORDER BY created_at DESC LIMIT $3 OFFSET $4`,
		filter.UserID, nullableString(filter.Type), filter.Limit, filter.Offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	out := make([]*model.ConsentRecord, 0)
	for rows.Next() {
		var rec model.ConsentRecord
		if err := rows.Scan(
			&rec.ID, &rec.UserID, &rec.ConsentID, &rec.Type, &rec.Action, &rec.Version,
			&rec.IPAddress, &rec.UserAgent, &rec.CreatedAt,
		); err != nil {
			return nil, 0, err
		}
		out = append(out, &rec)
	}

	var total int64
	err = r.db.QueryRow(ctx, `SELECT COUNT(*) FROM consent_records WHERE user_id = $1 AND ($2::text IS NULL OR type = $2)`, filter.UserID, nullableString(filter.Type)).Scan(&total)
	if err != nil {
		return out, 0, err
	}

	return out, total, rows.Err()
}

// --- MFA recovery codes ---

func (r *ExtendedRepository) CreateBackupCodes(ctx context.Context, codes []*model.MFABackupCode) error {
	if len(codes) == 0 {
		return nil
	}
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	query := `
		INSERT INTO mfa_backup_codes (id, user_id, code_hash, used_at, created_at)
		VALUES ($1,$2,$3,$4,$5)
	`
	for _, c := range codes {
		if c.ID == uuid.Nil {
			c.ID = uuid.New()
		}
		if c.CreatedAt.IsZero() {
			c.CreatedAt = time.Now().UTC()
		}
		if _, err := tx.Exec(ctx, query,
			c.ID, c.UserID, c.CodeHash, c.UsedAt, c.CreatedAt); err != nil {
			return fmt.Errorf("create backup code: %w", err)
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit backup codes: %w", err)
	}
	return nil
}

func (r *ExtendedRepository) GetBackupCode(ctx context.Context, userID uuid.UUID, codeHash string) (*model.MFABackupCode, error) {
	var c model.MFABackupCode
	err := r.db.QueryRow(ctx,
		`SELECT id, user_id, code_hash, used_at, created_at
		 FROM mfa_backup_codes WHERE user_id = $1 AND code_hash = $2 AND used_at IS NULL`,
		userID, codeHash).Scan(&c.ID, &c.UserID, &c.CodeHash, &c.UsedAt, &c.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func (r *ExtendedRepository) ConsumeBackupCode(ctx context.Context, id uuid.UUID) error {
	tag, err := r.db.Exec(ctx,
		`UPDATE mfa_backup_codes SET used_at = NOW() WHERE id = $1 AND used_at IS NULL`, id)
	if err != nil {
		return fmt.Errorf("consume backup code: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return errors.New("backup code already used or not found")
	}
	return nil
}

func (r *ExtendedRepository) ListBackupCodes(ctx context.Context, userID uuid.UUID) ([]*model.MFABackupCode, error) {
	rows, err := r.db.Query(ctx,
		`SELECT id, user_id, code_hash, used_at, created_at
		 FROM mfa_backup_codes WHERE user_id = $1 ORDER BY created_at`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]*model.MFABackupCode, 0)
	for rows.Next() {
		var c model.MFABackupCode
		if err := rows.Scan(&c.ID, &c.UserID, &c.CodeHash, &c.UsedAt, &c.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, &c)
	}
	return out, rows.Err()
}

func (r *ExtendedRepository) DeleteBackupCodes(ctx context.Context, userID uuid.UUID) error {
	_, err := r.db.Exec(ctx, `DELETE FROM mfa_backup_codes WHERE user_id = $1`, userID)
	return err
}

// --- Lockout ---

const lockoutColumns = `id, user_id, failed_attempts, first_failed_at, last_failed_at, locked_until, created_at, updated_at`

func scanLockout(row interface{ Scan(...interface{}) error }) (*model.AccountLockout, error) {
	var l model.AccountLockout
	err := row.Scan(
		&l.ID, &l.UserID, &l.FailedAttempts, &l.FirstFailedAt, &l.LastFailedAt,
		&l.LockedUntil, &l.CreatedAt, &l.UpdatedAt,
	)
	return &l, err
}

func (r *ExtendedRepository) GetLockout(ctx context.Context, userID uuid.UUID) (*model.AccountLockout, error) {
	l, err := scanLockout(r.db.QueryRow(ctx,
		`SELECT `+lockoutColumns+` FROM account_lockouts WHERE user_id = $1`, userID))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return l, nil
}

func (r *ExtendedRepository) UpsertLockout(ctx context.Context, l *model.AccountLockout) error {
	if l.ID == uuid.Nil {
		l.ID = uuid.New()
	}
	l.CreatedAt = time.Now().UTC()
	l.UpdatedAt = l.CreatedAt

	query := `
		INSERT INTO account_lockouts (
			id, user_id, failed_attempts, first_failed_at, last_failed_at, locked_until, created_at, updated_at
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8)
		ON CONFLICT (user_id) DO UPDATE SET
			failed_attempts = EXCLUDED.failed_attempts,
			first_failed_at = EXCLUDED.first_failed_at,
			last_failed_at = EXCLUDED.last_failed_at,
			locked_until = EXCLUDED.locked_until,
			updated_at = EXCLUDED.updated_at
	`
	_, err := r.db.Exec(ctx, query,
		l.ID, l.UserID, l.FailedAttempts, l.FirstFailedAt,
		l.LastFailedAt, l.LockedUntil, l.CreatedAt, l.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("upsert lockout: %w", err)
	}
	return nil
}

func (r *ExtendedRepository) ClearLockout(ctx context.Context, userID uuid.UUID) error {
	_, err := r.db.Exec(ctx, `DELETE FROM account_lockouts WHERE user_id = $1`, userID)
	return err
}

func (r *ExtendedRepository) ListLockouts(ctx context.Context, filter model.LockoutFilter) ([]*model.AccountLockout, int64, error) {
	if filter.Limit <= 0 {
		filter.Limit = 50
	}
	query := `
		SELECT ` + lockoutColumns + `
		FROM account_lockouts
		WHERE ($1::uuid IS NULL OR user_id = $1)
		ORDER BY updated_at DESC LIMIT $2 OFFSET $3
	`
	rows, err := r.db.Query(ctx, query, filter.UserID, filter.Limit, filter.Offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	out := make([]*model.AccountLockout, 0)
	for rows.Next() {
		l, err := scanLockout(rows)
		if err != nil {
			return nil, 0, err
		}
		out = append(out, l)
	}

	var total int64
	err = r.db.QueryRow(ctx, `SELECT COUNT(*) FROM account_lockouts WHERE ($1::uuid IS NULL OR user_id = $1)`, filter.UserID).Scan(&total)
	if err != nil {
		return out, 0, err
	}

	return out, total, rows.Err()
}

// --- Login audit ---

func (r *ExtendedRepository) CreateLoginAudit(ctx context.Context, a *model.LoginAudit) error {
	if a.ID == uuid.Nil {
		a.ID = uuid.New()
	}
	if a.CreatedAt.IsZero() {
		a.CreatedAt = time.Now().UTC()
	}
	query := `
		INSERT INTO login_audit (
			id, user_id, identifier, success, reason, ip, user_agent, device_id, created_at
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)
	`
	_, err := r.db.Exec(ctx, query,
		a.ID, a.UserID, a.Identifier, a.Success, a.Reason,
		a.IP, a.UserAgent, a.DeviceID, a.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("create login audit: %w", err)
	}
	return nil
}

func (r *ExtendedRepository) ListLoginAudits(ctx context.Context, filter model.LoginAuditFilter) ([]*model.LoginAudit, int64, error) {
	if filter.Limit <= 0 {
		filter.Limit = 50
	}
	query := `
		SELECT id, user_id, identifier, success, reason, ip, user_agent, device_id, created_at
		FROM login_audit
		WHERE ($1::uuid IS NULL OR user_id = $1)
		  AND ($2::boolean IS NULL OR success = $2)
		ORDER BY created_at DESC LIMIT $3 OFFSET $4
	`
	rows, err := r.db.Query(ctx, query, filter.UserID, filter.Success, filter.Limit, filter.Offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	out := make([]*model.LoginAudit, 0)
	for rows.Next() {
		var a model.LoginAudit
		if err := rows.Scan(
			&a.ID, &a.UserID, &a.Identifier, &a.Success, &a.Reason,
			&a.IP, &a.UserAgent, &a.DeviceID, &a.CreatedAt,
		); err != nil {
			return nil, 0, err
		}
		out = append(out, &a)
	}

	var total int64
	err = r.db.QueryRow(ctx, `SELECT COUNT(*) FROM login_audit WHERE ($1::uuid IS NULL OR user_id = $1) AND ($2::boolean IS NULL OR success = $2)`, filter.UserID, filter.Success).Scan(&total)
	if err != nil {
		return out, 0, err
	}

	return out, total, rows.Err()
}

// --- Notification preferences ---

func (r *ExtendedRepository) UpsertNotificationPreference(ctx context.Context, p *model.NotificationPreference) error {
	if p.ID == uuid.Nil {
		p.ID = uuid.New()
	}
	p.CreatedAt = time.Now().UTC()
	p.UpdatedAt = p.CreatedAt

	query := `
		INSERT INTO notification_preferences (id, user_id, channel, enabled, created_at, updated_at)
		VALUES ($1,$2,$3,$4,$5,$6)
		ON CONFLICT (user_id, channel) DO UPDATE SET
			enabled = EXCLUDED.enabled,
			updated_at = EXCLUDED.updated_at
	`
	_, err := r.db.Exec(ctx, query,
		p.ID, p.UserID, p.Channel, p.Enabled, p.CreatedAt, p.UpdatedAt)
	if err != nil {
		return fmt.Errorf("upsert notification preference: %w", err)
	}
	return nil
}

func (r *ExtendedRepository) ListNotificationPreferences(ctx context.Context, userID uuid.UUID) ([]*model.NotificationPreference, error) {
	rows, err := r.db.Query(ctx,
		`SELECT id, user_id, channel, enabled, created_at, updated_at
		 FROM notification_preferences WHERE user_id = $1 ORDER BY channel`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]*model.NotificationPreference, 0)
	for rows.Next() {
		var p model.NotificationPreference
		if err := rows.Scan(
			&p.ID, &p.UserID, &p.Channel, &p.Enabled, &p.CreatedAt, &p.UpdatedAt,
		); err != nil {
			return nil, err
		}
		out = append(out, &p)
	}
	return out, rows.Err()
}

// --- Devices ---

func (r *ExtendedRepository) CreateDevice(ctx context.Context, device *model.Device) error {
	if device.ID == uuid.Nil {
		device.ID = uuid.New()
	}
	device.CreatedAt = time.Now().UTC()
	device.UpdatedAt = device.CreatedAt

	query := `
		INSERT INTO devices (id, user_id, device_id, name, platform, push_token, last_active_at, is_trusted, trusted_at, created_at, updated_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)
		ON CONFLICT (user_id, device_id) DO UPDATE SET
			name = EXCLUDED.name,
			platform = EXCLUDED.platform,
			push_token = EXCLUDED.push_token,
			last_active_at = EXCLUDED.last_active_at,
			updated_at = EXCLUDED.updated_at
	`
	_, err := r.db.Exec(ctx, query,
		device.ID, device.UserID, device.DeviceID, device.Name, device.Platform,
		device.PushToken, device.LastActiveAt, device.IsTrusted, device.TrustedAt,
		device.CreatedAt, device.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("create device: %w", err)
	}
	return nil
}

func (r *ExtendedRepository) GetDevice(ctx context.Context, userID uuid.UUID, deviceID string) (*model.Device, error) {
	d, err := scanDevice(r.db.QueryRow(ctx,
		`SELECT `+deviceColumns+` FROM devices WHERE user_id = $1 AND device_id = $2`, userID, deviceID))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return d, nil
}

func (r *ExtendedRepository) GetDeviceByID(ctx context.Context, id uuid.UUID) (*model.Device, error) {
	d, err := scanDevice(r.db.QueryRow(ctx,
		`SELECT `+deviceColumns+` FROM devices WHERE id = $1`, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return d, nil
}

func (r *ExtendedRepository) GetUserDevices(ctx context.Context, userID uuid.UUID) ([]*model.Device, error) {
	rows, err := r.db.Query(ctx,
		`SELECT `+deviceColumns+` FROM devices WHERE user_id = $1 ORDER BY last_active_at DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]*model.Device, 0)
	for rows.Next() {
		d, err := scanDevice(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

func (r *ExtendedRepository) ListDevices(ctx context.Context, filter model.DeviceFilter) ([]*model.Device, int64, error) {
	if filter.Limit <= 0 {
		filter.Limit = 50
	}
	query := `
		SELECT ` + deviceColumns + `
		FROM devices
		WHERE ($1::uuid IS NULL OR user_id = $1)
		  AND ($2::boolean IS NULL OR is_trusted = $2)
		ORDER BY last_active_at DESC LIMIT $3 OFFSET $4
	`
	rows, err := r.db.Query(ctx, query, filter.UserID, filter.Trusted, filter.Limit, filter.Offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	out := make([]*model.Device, 0)
	for rows.Next() {
		d, err := scanDevice(rows)
		if err != nil {
			return nil, 0, err
		}
		out = append(out, d)
	}

	var total int64
	err = r.db.QueryRow(ctx, `SELECT COUNT(*) FROM devices WHERE ($1::uuid IS NULL OR user_id = $1) AND ($2::boolean IS NULL OR is_trusted = $2)`, filter.UserID, filter.Trusted).Scan(&total)
	if err != nil {
		return out, 0, err
	}

	return out, total, rows.Err()
}

func (r *ExtendedRepository) UpdateDevice(ctx context.Context, device *model.Device) error {
	device.UpdatedAt = time.Now().UTC()
	query := `
		UPDATE devices SET
			name = $3, platform = $4, push_token = $5, last_active_at = $6,
			is_trusted = $7, trusted_at = $8, updated_at = $9
		WHERE id = $1 AND user_id = $2
	`
	tag, err := r.db.Exec(ctx, query,
		device.ID, device.UserID, device.Name, device.Platform, device.PushToken,
		device.LastActiveAt, device.IsTrusted, device.TrustedAt, device.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("update device: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("device not found")
	}
	return nil
}

func (r *ExtendedRepository) DeleteDevice(ctx context.Context, userID uuid.UUID, deviceID string) error {
	tag, err := r.db.Exec(ctx, `DELETE FROM devices WHERE user_id = $1 AND device_id = $2`, userID, deviceID)
	if err != nil {
		return fmt.Errorf("delete device: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("device not found")
	}
	return nil
}

func (r *ExtendedRepository) TrustDevice(ctx context.Context, userID uuid.UUID, deviceID string) error {
	now := time.Now().UTC()
	tag, err := r.db.Exec(ctx,
		`UPDATE devices SET is_trusted = TRUE, trusted_at = $3, updated_at = $3 WHERE user_id = $1 AND device_id = $2`,
		userID, deviceID, now)
	if err != nil {
		return fmt.Errorf("trust device: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("device not found")
	}
	return nil
}

func (r *ExtendedRepository) UntrustDevice(ctx context.Context, userID uuid.UUID, deviceID string) error {
	tag, err := r.db.Exec(ctx,
		`UPDATE devices SET is_trusted = FALSE, trusted_at = NULL, updated_at = NOW() WHERE user_id = $1 AND device_id = $2`,
		userID, deviceID)
	if err != nil {
		return fmt.Errorf("untrust device: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("device not found")
	}
	return nil
}

func (r *ExtendedRepository) GetTrustedDevices(ctx context.Context, userID uuid.UUID) ([]*model.Device, error) {
	rows, err := r.db.Query(ctx,
		`SELECT `+deviceColumns+` FROM devices WHERE user_id = $1 AND is_trusted = TRUE ORDER BY last_active_at DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]*model.Device, 0)
	for rows.Next() {
		d, err := scanDevice(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

// nullableString converts a string filter value to a nullable interface for
// use with `$n::text IS NULL` predicates.
func nullableString(s string) interface{} {
	if s == "" {
		return nil
	}
	return s
}

const walletCreditColumns = `id, user_id, type, amount, description, reference_id, created_at`

func scanWalletCredit(row interface{ Scan(...interface{}) error }) (*model.WalletCredit, error) {
	var w model.WalletCredit
	err := row.Scan(
		&w.ID, &w.UserID, &w.Type, &w.Amount, &w.Description, &w.ReferenceID, &w.CreatedAt,
	)
	return &w, err
}

func (r *ExtendedRepository) CreateWalletCredit(ctx context.Context, credit *model.WalletCredit) error {
	if credit.ID == uuid.Nil {
		credit.ID = uuid.New()
	}
	credit.CreatedAt = time.Now().UTC()

	query := `
		INSERT INTO wallet_credits (id, user_id, type, amount, description, reference_id, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`
	_, err := r.db.Exec(ctx, query,
		credit.ID, credit.UserID, credit.Type, credit.Amount,
		credit.Description, credit.ReferenceID, credit.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("create wallet credit: %w", err)
	}
	return nil
}

func (r *ExtendedRepository) GetWalletCreditByID(ctx context.Context, id uuid.UUID) (*model.WalletCredit, error) {
	w, err := scanWalletCredit(r.db.QueryRow(ctx,
		`SELECT `+walletCreditColumns+` FROM wallet_credits WHERE id = $1`, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return w, nil
}

func (r *ExtendedRepository) ListWalletCredits(ctx context.Context, filter model.WalletCreditFilter) ([]*model.WalletCredit, int64, error) {
	if filter.Limit <= 0 {
		filter.Limit = 50
	}

	whereClause := `WHERE ($1::uuid IS NULL OR user_id = $1)`
	args := []interface{}{filter.UserID}
	argIndex := 2

	if filter.Type != "" {
		whereClause += fmt.Sprintf(" AND type = $%d", argIndex)
		args = append(args, filter.Type)
		argIndex++
	}

	query := fmt.Sprintf(`
		SELECT `+walletCreditColumns+`
		FROM wallet_credits
		%s
		ORDER BY created_at DESC LIMIT $%d OFFSET $%d
	`, whereClause, argIndex, argIndex+1)
	args = append(args, filter.Limit, filter.Offset)

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	out := make([]*model.WalletCredit, 0)
	for rows.Next() {
		w, err := scanWalletCredit(rows)
		if err != nil {
			return nil, 0, err
		}
		out = append(out, w)
	}

	var total int64
	countQuery := fmt.Sprintf(`SELECT COUNT(*) FROM wallet_credits %s`, whereClause)
	countArgs := args[:len(args)-2] // Remove limit and offset
	err = r.db.QueryRow(ctx, countQuery, countArgs...).Scan(&total)
	if err != nil {
		return out, 0, err
	}

	return out, total, rows.Err()
}

func (r *ExtendedRepository) GetTotalCredits(ctx context.Context, userID uuid.UUID, creditType model.WalletCreditType) (decimal.Decimal, error) {
	query := `SELECT COALESCE(SUM(amount), 0) FROM wallet_credits WHERE user_id = $1`
	args := []interface{}{userID}
	if creditType != "" {
		query += ` AND type = $2`
		args = append(args, creditType)
	}

	var total decimal.Decimal
	err := r.db.QueryRow(ctx, query, args...).Scan(&total)
	if err != nil {
		return decimal.Zero, err
	}
	return total, nil
}