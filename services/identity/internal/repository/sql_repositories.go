package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/google/uuid"

	"com.bhukkad/identity/internal/entity"
)

// This file provides PostgreSQL-backed implementations of the core identity
// repositories used by the auth request path: Customer, User and Address.
// All repositories in this package are now fully SQL-backed.

// ============================================================================
// SQLCustomerRepository
// ============================================================================

type SQLCustomerRepository struct {
	db *sql.DB
}

// NewSQLCustomerRepository creates a new PostgreSQL-backed CustomerRepository.
func NewSQLCustomerRepository(db *sql.DB) *SQLCustomerRepository {
	return &SQLCustomerRepository{db: db}
}

const (
	createCustomerSQL = `
		INSERT INTO customers (email, password_hash, full_name, phone_number, role, is_active, email_verified, referral_code, referred_by_id, loyalty_points, wallet_balance, profile_image_url, totp_secret, tenant_id, membership_plan, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, NOW(), NOW())
		RETURNING id, created_at, updated_at
	`
	findCustomerByIDSQL = `
		SELECT id, email, password_hash, full_name, phone_number, role, is_active, email_verified, referral_code, referred_by_id, loyalty_points, wallet_balance, profile_image_url, totp_secret, tenant_id, membership_plan, created_at, updated_at
		FROM customers WHERE id = $1
	`
	findCustomerByEmailSQL = `
		SELECT id, email, password_hash, full_name, phone_number, role, is_active, email_verified, referral_code, referred_by_id, loyalty_points, wallet_balance, profile_image_url, totp_secret, tenant_id, membership_plan, created_at, updated_at
		FROM customers WHERE email = $1
	`
	findCustomerByReferralCodeSQL = `
		SELECT id, email, password_hash, full_name, phone_number, role, is_active, email_verified, referral_code, referred_by_id, loyalty_points, wallet_balance, profile_image_url, totp_secret, tenant_id, membership_plan, created_at, updated_at
		FROM customers WHERE referral_code = $1
	`
	updateCustomerSQL = `
		UPDATE customers SET
			email = $2, password_hash = $3, full_name = $4, phone_number = $5, role = $6,
			is_active = $7, email_verified = $8, referral_code = $9, referred_by_id = $10,
			loyalty_points = $11, wallet_balance = $12, profile_image_url = $13,
			totp_secret = $14, tenant_id = $15, membership_plan = $16, updated_at = NOW()
		WHERE id = $1
	`
)

func scanCustomer(row interface{ Scan(dest ...interface{}) error }) (*entity.Customer, error) {
	var c entity.Customer
	var phone, referralCode, profileImg, totpSecret sql.NullString
	var refByID, tenantID, membershipPlan sql.NullInt64

	err := row.Scan(
		&c.ID, &c.Email, &c.PasswordHash, &c.FullName, &phone, &c.Role,
		&c.IsActive, &c.EmailVerified, &referralCode, &refByID,
		&c.LoyaltyPoints, &c.WalletBalance, &profileImg, &totpSecret,
		&tenantID, &membershipPlan, &c.CreatedAt, &c.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	c.PhoneNumber = phone.String
	c.ReferralCode = referralCode.String
	c.ProfileImageURL = profileImg.String
	c.TOTPSecret = totpSecret.String
	if refByID.Valid {
		c.ReferredByID = &refByID.Int64
	}
	if tenantID.Valid {
		c.TenantID = &tenantID.Int64
	}
	if membershipPlan.Valid {
		c.MembershipPlan = membershipPlan.Int64
	}
	return &c, nil
}

func (r *SQLCustomerRepository) Create(ctx context.Context, c *entity.Customer) error {
	now := time.Now().UTC()
	if c.CreatedAt.IsZero() {
		c.CreatedAt = now
	}
	c.UpdatedAt = now

	var phone, referralCode sql.NullString
	if c.PhoneNumber != "" {
		phone = sql.NullString{String: c.PhoneNumber, Valid: true}
	}
	if c.ReferralCode != "" {
		referralCode = sql.NullString{String: c.ReferralCode, Valid: true}
	}
	var refByID, tenantID, membershipPlan sql.NullInt64
	if c.ReferredByID != nil {
		refByID = sql.NullInt64{Int64: *c.ReferredByID, Valid: true}
	}
	if c.TenantID != nil {
		tenantID = sql.NullInt64{Int64: *c.TenantID, Valid: true}
	}
	if c.MembershipPlan != 0 {
		membershipPlan = sql.NullInt64{Int64: c.MembershipPlan, Valid: true}
	}

	return r.db.QueryRowContext(ctx, createCustomerSQL,
		c.Email, c.PasswordHash, c.FullName, phone, c.Role,
		c.IsActive, c.EmailVerified, referralCode, refByID,
		c.LoyaltyPoints, c.WalletBalance,
		sql.NullString{String: c.ProfileImageURL, Valid: c.ProfileImageURL != ""},
		sql.NullString{String: c.TOTPSecret, Valid: c.TOTPSecret != ""},
		tenantID, membershipPlan,
	).Scan(&c.ID, &c.CreatedAt, &c.UpdatedAt)
}

func (r *SQLCustomerRepository) FindByID(ctx context.Context, id int64) (*entity.Customer, error) {
	return scanCustomer(r.db.QueryRowContext(ctx, findCustomerByIDSQL, id))
}

func (r *SQLCustomerRepository) FindByEmail(ctx context.Context, email string) (*entity.Customer, error) {
	return scanCustomer(r.db.QueryRowContext(ctx, findCustomerByEmailSQL, email))
}

func (r *SQLCustomerRepository) FindByEmailAndIsActiveTrue(ctx context.Context, email string) (*entity.Customer, error) {
	return scanCustomer(r.db.QueryRowContext(ctx, findCustomerByEmailSQL+` AND is_active = TRUE`, email))
}

func (r *SQLCustomerRepository) FindByReferralCode(ctx context.Context, code string) (*entity.Customer, error) {
	return scanCustomer(r.db.QueryRowContext(ctx, findCustomerByReferralCodeSQL, code))
}

func (r *SQLCustomerRepository) Update(ctx context.Context, c *entity.Customer) error {
	var phone, referralCode, profileImg, totpSecret sql.NullString
	if c.PhoneNumber != "" {
		phone = sql.NullString{String: c.PhoneNumber, Valid: true}
	}
	if c.ReferralCode != "" {
		referralCode = sql.NullString{String: c.ReferralCode, Valid: true}
	}
	if c.ProfileImageURL != "" {
		profileImg = sql.NullString{String: c.ProfileImageURL, Valid: true}
	}
	if c.TOTPSecret != "" {
		totpSecret = sql.NullString{String: c.TOTPSecret, Valid: true}
	}
	var refByID, tenantID, membershipPlan sql.NullInt64
	if c.ReferredByID != nil {
		refByID = sql.NullInt64{Int64: *c.ReferredByID, Valid: true}
	}
	if c.TenantID != nil {
		tenantID = sql.NullInt64{Int64: *c.TenantID, Valid: true}
	}
	if c.MembershipPlan != 0 {
		membershipPlan = sql.NullInt64{Int64: c.MembershipPlan, Valid: true}
	}

	_, err := r.db.ExecContext(ctx, updateCustomerSQL,
		c.ID, c.Email, c.PasswordHash, c.FullName, phone, c.Role,
		c.IsActive, c.EmailVerified, referralCode, refByID,
		c.LoyaltyPoints, c.WalletBalance, profileImg,
		totpSecret, tenantID, membershipPlan,
	)
	return err
}

func (r *SQLCustomerRepository) ExistsByEmail(ctx context.Context, email string) (bool, error) {
	var exists bool
	err := r.db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM customers WHERE email = $1)`, email).Scan(&exists)
	return exists, err
}

func (r *SQLCustomerRepository) ExistsByID(ctx context.Context, id int64) (bool, error) {
	var exists bool
	err := r.db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM customers WHERE id = $1)`, id).Scan(&exists)
	return exists, err
}

// ============================================================================
// SQLUserRepository
// ============================================================================

type SQLUserRepository struct {
	db *sql.DB
}

// NewSQLUserRepository creates a new PostgreSQL-backed UserRepository.
func NewSQLUserRepository(db *sql.DB) *SQLUserRepository {
	return &SQLUserRepository{db: db}
}

const (
	createUserSQL = `
		INSERT INTO users (email, password_hash, first_name, last_name, phone_number, role, is_active, email_verified, phone_verified, profile_completed, totp_enabled, totp_confirmed_at, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, NOW(), NOW())
		RETURNING id, created_at, updated_at
	`
	findUserByIDSQL = `
		SELECT id, email, password_hash, first_name, last_name, phone_number, role, is_active, email_verified, phone_verified, profile_completed, totp_enabled, totp_confirmed_at, created_at, updated_at
		FROM users WHERE id = $1
	`
	findUserByEmailSQL = `
		SELECT id, email, password_hash, first_name, last_name, phone_number, role, is_active, email_verified, phone_verified, profile_completed, totp_enabled, totp_confirmed_at, created_at, updated_at
		FROM users WHERE email = $1
	`
	updateUserSQL = `
		UPDATE users SET
			email = $2, password_hash = $3, first_name = $4, last_name = $5, phone_number = $6, role = $7,
			is_active = $8, email_verified = $9, phone_verified = $10, profile_completed = $11,
			totp_enabled = $12, totp_confirmed_at = $13, updated_at = NOW()
		WHERE id = $1
	`
)

func scanUser(row interface{ Scan(dest ...interface{}) error }) (*entity.User, error) {
	var u entity.User
	var phone sql.NullString
	var totpConfirmed sql.NullTime

	err := row.Scan(
		&u.ID, &u.Email, &u.PasswordHash, &u.FirstName, &u.LastName, &phone,
		&u.Role, &u.IsActive, &u.EmailVerified, &u.PhoneVerified, &u.ProfileCompleted,
		&u.TOTPEnabled, &totpConfirmed, &u.CreatedAt, &u.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	u.PhoneNumber = phone.String
	if totpConfirmed.Valid {
		u.TOTPConfirmedAt = &totpConfirmed.Time
	}
	return &u, nil
}

func (r *SQLUserRepository) Create(ctx context.Context, u *entity.User) error {
	now := time.Now().UTC()
	if u.CreatedAt.IsZero() {
		u.CreatedAt = now
	}
	u.UpdatedAt = now

	var phone sql.NullString
	if u.PhoneNumber != "" {
		phone = sql.NullString{String: u.PhoneNumber, Valid: true}
	}
	var totpConfirmed sql.NullTime
	if u.TOTPConfirmedAt != nil {
		totpConfirmed = sql.NullTime{Time: *u.TOTPConfirmedAt, Valid: true}
	}

	return r.db.QueryRowContext(ctx, createUserSQL,
		u.Email, u.PasswordHash, u.FirstName, u.LastName, phone, u.Role,
		u.IsActive, u.EmailVerified, u.PhoneVerified, u.ProfileCompleted,
		u.TOTPEnabled, totpConfirmed,
	).Scan(&u.ID, &u.CreatedAt, &u.UpdatedAt)
}

func (r *SQLUserRepository) FindByID(ctx context.Context, id int64) (*entity.User, error) {
	return scanUser(r.db.QueryRowContext(ctx, findUserByIDSQL, id))
}

func (r *SQLUserRepository) FindByEmail(ctx context.Context, email string) (*entity.User, error) {
	return scanUser(r.db.QueryRowContext(ctx, findUserByEmailSQL, email))
}

func (r *SQLUserRepository) Update(ctx context.Context, u *entity.User) error {
	var phone sql.NullString
	if u.PhoneNumber != "" {
		phone = sql.NullString{String: u.PhoneNumber, Valid: true}
	}
	var totpConfirmed sql.NullTime
	if u.TOTPConfirmedAt != nil {
		totpConfirmed = sql.NullTime{Time: *u.TOTPConfirmedAt, Valid: true}
	}

	_, err := r.db.ExecContext(ctx, updateUserSQL,
		u.ID, u.Email, u.PasswordHash, u.FirstName, u.LastName, phone, u.Role,
		u.IsActive, u.EmailVerified, u.PhoneVerified, u.ProfileCompleted,
		u.TOTPEnabled, totpConfirmed,
	)
	return err
}

func (r *SQLUserRepository) ExistsByEmail(ctx context.Context, email string) (bool, error) {
	var exists bool
	err := r.db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM users WHERE email = $1)`, email).Scan(&exists)
	return exists, err
}

func (r *SQLUserRepository) List(ctx context.Context, offset, limit int) ([]*entity.User, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id, email, password_hash, first_name, last_name, phone_number, role, is_active, created_at, updated_at FROM users ORDER BY created_at DESC LIMIT $1 OFFSET $2`, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*entity.User
	for rows.Next() {
		var u entity.User
		if err := rows.Scan(&u.ID, &u.Email, &u.PasswordHash, &u.FirstName, &u.LastName, &u.PhoneNumber, &u.Role, &u.IsActive, &u.CreatedAt, &u.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, &u)
	}
	return out, rows.Err()
}

// ============================================================================
// SQLAddressRepository
// ============================================================================

type SQLAddressRepository struct {
	db *sql.DB
}

// NewSQLAddressRepository creates a new PostgreSQL-backed AddressRepository.
func NewSQLAddressRepository(db *sql.DB) *SQLAddressRepository {
	return &SQLAddressRepository{db: db}
}

const (
	createAddressSQL = `
		INSERT INTO addresses (customer_id, label, line1, line2, city, state, zip_code, country, landmark, type, latitude, longitude, is_default, tenant_id, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, NOW(), NOW())
		RETURNING id, created_at, updated_at
	`
	findAddressByIDSQL = `
		SELECT id, customer_id, label, line1, line2, city, state, zip_code, country, landmark, type, latitude, longitude, is_default, tenant_id, created_at, updated_at
		FROM addresses WHERE id = $1
	`
	findAddressesByCustomerIDSQL = `
		SELECT id, customer_id, label, line1, line2, city, state, zip_code, country, landmark, type, latitude, longitude, is_default, tenant_id, created_at, updated_at
		FROM addresses WHERE customer_id = $1 ORDER BY is_default DESC, created_at DESC
	`
	findDefaultAddressByCustomerIDSQL = `
		SELECT id, customer_id, label, line1, line2, city, state, zip_code, country, landmark, type, latitude, longitude, is_default, tenant_id, created_at, updated_at
		FROM addresses WHERE customer_id = $1 AND is_default = TRUE LIMIT 1
	`
	updateAddressSQL = `
		UPDATE addresses SET
			label = $2, line1 = $3, line2 = $4, city = $5, state = $6, zip_code = $7,
			country = $8, landmark = $9, type = $10, latitude = $11, longitude = $12,
			is_default = $13, tenant_id = $14, updated_at = NOW()
		WHERE id = $1
	`
	deleteAddressSQL = `DELETE FROM addresses WHERE id = $1`
)

func scanAddress(row interface{ Scan(dest ...interface{}) error }) (*entity.Address, error) {
	var a entity.Address
	var line2, state, zipCode, country, landmark sql.NullString
	var latitude, longitude sql.NullFloat64
	var tenantID sql.NullString

	err := row.Scan(
		&a.ID, &a.CustomerID, &a.Label, &a.Line1, &line2, &a.City, &state,
		&zipCode, &country, &landmark, &a.Type, &latitude, &longitude,
		&a.IsDefault, &tenantID, &a.CreatedAt, &a.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	a.Line2 = line2.String
	a.State = state.String
	a.ZipCode = zipCode.String
	a.Country = country.String
	a.Landmark = landmark.String
	if latitude.Valid {
		a.Latitude = latitude.Float64
	}
	if longitude.Valid {
		a.Longitude = longitude.Float64
	}
	if tenantID.Valid {
		if parsed, err := uuid.Parse(tenantID.String); err == nil {
			a.TenantID = parsed
		}
	}
	return &a, nil
}

func (r *SQLAddressRepository) Create(ctx context.Context, a *entity.Address) error {
	now := time.Now().UTC()
	if a.CreatedAt.IsZero() {
		a.CreatedAt = now
	}
	a.UpdatedAt = now

	var line2, state, zipCode, country, landmark sql.NullString
	if a.Line2 != "" {
		line2 = sql.NullString{String: a.Line2, Valid: true}
	}
	if a.State != "" {
		state = sql.NullString{String: a.State, Valid: true}
	}
	if a.ZipCode != "" {
		zipCode = sql.NullString{String: a.ZipCode, Valid: true}
	}
	if a.Country != "" {
		country = sql.NullString{String: a.Country, Valid: true}
	}
	if a.Landmark != "" {
		landmark = sql.NullString{String: a.Landmark, Valid: true}
	}
	var lat, lng sql.NullFloat64
	if a.Latitude != 0 {
		lat = sql.NullFloat64{Float64: a.Latitude, Valid: true}
	}
	if a.Longitude != 0 {
		lng = sql.NullFloat64{Float64: a.Longitude, Valid: true}
	}
	var tenantID sql.NullString
	if a.TenantID != uuid.Nil {
		tenantID = sql.NullString{String: a.TenantID.String(), Valid: true}
	}

	return r.db.QueryRowContext(ctx, createAddressSQL,
		a.CustomerID, a.Label, a.Line1, line2, a.City, state, zipCode,
		country, landmark, a.Type, lat, lng, a.IsDefault, tenantID,
	).Scan(&a.ID, &a.CreatedAt, &a.UpdatedAt)
}

func (r *SQLAddressRepository) FindByID(ctx context.Context, id int64) (*entity.Address, error) {
	return scanAddress(r.db.QueryRowContext(ctx, findAddressByIDSQL, id))
}

func (r *SQLAddressRepository) FindByCustomerID(ctx context.Context, customerID int64) ([]*entity.Address, error) {
	rows, err := r.db.QueryContext(ctx, findAddressesByCustomerIDSQL, customerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var addresses []*entity.Address
	for rows.Next() {
		a, err := scanAddress(rows)
		if err != nil {
			return nil, err
		}
		addresses = append(addresses, a)
	}
	return addresses, rows.Err()
}

func (r *SQLAddressRepository) FindDefaultByCustomerID(ctx context.Context, customerID int64) (*entity.Address, error) {
	a, err := scanAddress(r.db.QueryRowContext(ctx, findDefaultAddressByCustomerIDSQL, customerID))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	return a, err
}

func (r *SQLAddressRepository) Update(ctx context.Context, a *entity.Address) error {
	var line2, state, zipCode, country, landmark sql.NullString
	if a.Line2 != "" {
		line2 = sql.NullString{String: a.Line2, Valid: true}
	}
	if a.State != "" {
		state = sql.NullString{String: a.State, Valid: true}
	}
	if a.ZipCode != "" {
		zipCode = sql.NullString{String: a.ZipCode, Valid: true}
	}
	if a.Country != "" {
		country = sql.NullString{String: a.Country, Valid: true}
	}
	if a.Landmark != "" {
		landmark = sql.NullString{String: a.Landmark, Valid: true}
	}
	var lat, lng sql.NullFloat64
	if a.Latitude != 0 {
		lat = sql.NullFloat64{Float64: a.Latitude, Valid: true}
	}
	if a.Longitude != 0 {
		lng = sql.NullFloat64{Float64: a.Longitude, Valid: true}
	}
	var tenantID sql.NullString
	if a.TenantID != uuid.Nil {
		tenantID = sql.NullString{String: a.TenantID.String(), Valid: true}
	}

	_, err := r.db.ExecContext(ctx, updateAddressSQL,
		a.ID, a.Label, a.Line1, line2, a.City, state, zipCode,
		country, landmark, a.Type, lat, lng, a.IsDefault, tenantID,
	)
	return err
}

func (r *SQLAddressRepository) Delete(ctx context.Context, id int64) error {
	res, err := r.db.ExecContext(ctx, deleteAddressSQL, id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}