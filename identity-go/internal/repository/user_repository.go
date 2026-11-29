package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/bhukkad/identity-go/internal/model"
	"github.com/bhukkad/platform-go/v2/database"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type UserRepository struct {
	db *database.Pool
}

func NewUserRepository(db *database.Pool) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) CreateUser(ctx context.Context, user *model.User) error {
	query := `
		INSERT INTO users (id, email, phone, password_hash, first_name, last_name, roles, scopes, tenant_id, is_active, email_verified, phone_verified, mfa_enabled, mfa_secret, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16)
	`
	_, err := r.db.Exec(ctx, query,
		user.ID, user.Email, user.Phone, user.PasswordHash,
		user.FirstName, user.LastName, user.Roles, user.Scopes,
		user.TenantID, user.IsActive, user.EmailVerified, user.PhoneVerified,
		user.MFAEnabled, user.MFASecret,
		user.CreatedAt, user.UpdatedAt,
	)
	return err
}

func (r *UserRepository) GetUserByID(ctx context.Context, id uuid.UUID) (*model.User, error) {
	query := `SELECT id, email, phone, password_hash, first_name, last_name, roles, scopes, tenant_id, is_active, email_verified, phone_verified, mfa_enabled, mfa_secret, last_login_at, created_at, updated_at, deleted_at FROM users WHERE id = $1 AND deleted_at IS NULL`
	
	var user model.User
	err := r.db.QueryRow(ctx, query, id).Scan(
		&user.ID, &user.Email, &user.Phone, &user.PasswordHash,
		&user.FirstName, &user.LastName, &user.Roles, &user.Scopes,
		&user.TenantID, &user.IsActive, &user.EmailVerified, &user.PhoneVerified,
		&user.MFAEnabled, &user.MFASecret,
		&user.LastLoginAt, &user.CreatedAt, &user.UpdatedAt, &user.DeletedAt,
	)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *UserRepository) GetUserByEmail(ctx context.Context, email string) (*model.User, error) {
	query := `SELECT id, email, phone, password_hash, first_name, last_name, roles, scopes, tenant_id, is_active, email_verified, phone_verified, mfa_enabled, mfa_secret, last_login_at, created_at, updated_at, deleted_at FROM users WHERE email = $1 AND deleted_at IS NULL`
	
	var user model.User
	err := r.db.QueryRow(ctx, query, email).Scan(
		&user.ID, &user.Email, &user.Phone, &user.PasswordHash,
		&user.FirstName, &user.LastName, &user.Roles, &user.Scopes,
		&user.TenantID, &user.IsActive, &user.EmailVerified, &user.PhoneVerified,
		&user.MFAEnabled, &user.MFASecret,
		&user.LastLoginAt, &user.CreatedAt, &user.UpdatedAt, &user.DeletedAt,
	)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *UserRepository) GetUserByPhone(ctx context.Context, phone string) (*model.User, error) {
	query := `SELECT id, email, phone, password_hash, first_name, last_name, roles, scopes, tenant_id, is_active, email_verified, phone_verified, mfa_enabled, mfa_secret, last_login_at, created_at, updated_at, deleted_at FROM users WHERE phone = $1 AND deleted_at IS NULL`
	
	var user model.User
	err := r.db.QueryRow(ctx, query, phone).Scan(
		&user.ID, &user.Email, &user.Phone, &user.PasswordHash,
		&user.FirstName, &user.LastName, &user.Roles, &user.Scopes,
		&user.TenantID, &user.IsActive, &user.EmailVerified, &user.PhoneVerified,
		&user.MFAEnabled, &user.MFASecret,
		&user.LastLoginAt, &user.CreatedAt, &user.UpdatedAt, &user.DeletedAt,
	)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *UserRepository) UpdateUser(ctx context.Context, user *model.User) error {
	user.UpdatedAt = time.Now()
	query := `
		UPDATE users SET email = $2, phone = $3, password_hash = $4, first_name = $5, last_name = $6,
			roles = $7, scopes = $8, tenant_id = $9, is_active = $10, email_verified = $11, phone_verified = $12,
			mfa_enabled = $13, mfa_secret = $14, last_login_at = $15, updated_at = $16
		WHERE id = $1
	`
	_, err := r.db.Exec(ctx, query,
		user.ID, user.Email, user.Phone, user.PasswordHash,
		user.FirstName, user.LastName, user.Roles, user.Scopes,
		user.TenantID, user.IsActive, user.EmailVerified, user.PhoneVerified,
		user.MFAEnabled, user.MFASecret,
		user.LastLoginAt, user.UpdatedAt,
	)
	return err
}

func (r *UserRepository) DeleteUser(ctx context.Context, id uuid.UUID) error {
	query := `UPDATE users SET deleted_at = NOW(), updated_at = NOW() WHERE id = $1`
	_, err := r.db.Exec(ctx, query, id)
	return err
}

func (r *UserRepository) ListUsers(ctx context.Context, filter model.UserFilter) ([]*model.User, int64, error) {
	query := `SELECT id, email, phone, password_hash, first_name, last_name, roles, scopes, tenant_id, is_active, email_verified, phone_verified, mfa_enabled, mfa_secret, last_login_at, created_at, updated_at, deleted_at FROM users WHERE deleted_at IS NULL`
	
	args := []interface{}{}
	argCount := 0

	if filter.Email != "" {
		argCount++
		query += fmt.Sprintf(" AND email ILIKE $%d", argCount)
		args = append(args, "%"+filter.Email+"%")
	}

	if filter.Phone != "" {
		argCount++
		query += fmt.Sprintf(" AND phone = $%d", argCount)
		args = append(args, filter.Phone)
	}

	if filter.TenantID != nil {
		argCount++
		query += fmt.Sprintf(" AND tenant_id = $%d", argCount)
		args = append(args, *filter.TenantID)
	}

	if filter.IsActive != nil {
		argCount++
		query += fmt.Sprintf(" AND is_active = $%d", argCount)
		args = append(args, *filter.IsActive)
	}

	if len(filter.Roles) > 0 {
		argCount++
		query += fmt.Sprintf(" AND roles && $%d", argCount)
		args = append(args, filter.Roles)
	}

	query += " ORDER BY created_at DESC"
	
	argCount++
	query += fmt.Sprintf(" LIMIT $%d", argCount)
	args = append(args, filter.PageSize)

	argCount++
	query += fmt.Sprintf(" OFFSET $%d", argCount)
	args = append(args, (filter.Page-1)*filter.PageSize)

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var users []*model.User
	for rows.Next() {
		var user model.User
		err := rows.Scan(
			&user.ID, &user.Email, &user.Phone, &user.PasswordHash,
			&user.FirstName, &user.LastName, &user.Roles, &user.Scopes,
			&user.TenantID, &user.IsActive, &user.EmailVerified, &user.PhoneVerified,
			&user.MFAEnabled, &user.MFASecret,
			&user.LastLoginAt, &user.CreatedAt, &user.UpdatedAt, &user.DeletedAt,
		)
		if err != nil {
			return nil, 0, err
		}
		users = append(users, &user)
	}

	var total int64
	r.db.QueryRow(ctx, `SELECT COUNT(*) FROM users WHERE deleted_at IS NULL`).Scan(&total)

	return users, total, rows.Err()
}

func (r *UserRepository) UpdateLastLogin(ctx context.Context, id uuid.UUID) error {
	query := `UPDATE users SET last_login_at = NOW(), updated_at = NOW() WHERE id = $1`
	_, err := r.db.Exec(ctx, query, id)
	return err
}

func (r *UserRepository) UpdateMFA(ctx context.Context, id uuid.UUID, enabled bool, secret string) error {
	query := `UPDATE users SET mfa_enabled = $2, mfa_secret = $3, updated_at = NOW() WHERE id = $1`
	_, err := r.db.Exec(ctx, query, id, enabled, secret)
	return err
}

func (r *UserRepository) UpdateEmailVerified(ctx context.Context, id uuid.UUID, verified bool) error {
	query := `UPDATE users SET email_verified = $2, updated_at = NOW() WHERE id = $1`
	_, err := r.db.Exec(ctx, query, id, verified)
	return err
}

func (r *UserRepository) UpdatePhoneVerified(ctx context.Context, id uuid.UUID, verified bool) error {
	query := `UPDATE users SET phone_verified = $2, updated_at = NOW() WHERE id = $1`
	_, err := r.db.Exec(ctx, query, id, verified)
	return err
}

func (r *UserRepository) UpdateMFARecoveryCodes(ctx context.Context, id uuid.UUID, codes []string) error {
	// Store recovery codes as JSON array
	query := `UPDATE users SET mfa_recovery_codes = $2, updated_at = NOW() WHERE id = $1`
	_, err := r.db.Exec(ctx, query, id, codes)
	return err
}

func (r *UserRepository) GetMFARecoveryCodes(ctx context.Context, id uuid.UUID) ([]string, error) {
	query := `SELECT mfa_recovery_codes FROM users WHERE id = $1 AND deleted_at IS NULL`
	var codes []string
	err := r.db.QueryRow(ctx, query, id).Scan(&codes)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return codes, nil
}

// SessionRepository handles session storage
type SessionRepository struct {
	db *database.Pool
}

func NewSessionRepository(db *database.Pool) *SessionRepository {
	return &SessionRepository{db: db}
}

func (r *SessionRepository) CreateSession(ctx context.Context, session *model.Session) error {
	query := `
		INSERT INTO sessions (id, user_id, refresh_token, user_agent, ip, device_id, expires_at, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`
	_, err := r.db.Exec(ctx, query,
		session.ID, session.UserID, session.RefreshToken,
		session.UserAgent, session.IP, session.DeviceID,
		session.ExpiresAt, session.CreatedAt,
	)
	return err
}

func (r *SessionRepository) GetSession(ctx context.Context, refreshToken string) (*model.Session, error) {
	query := `SELECT id, user_id, refresh_token, user_agent, ip, device_id, expires_at, created_at, revoked_at FROM sessions WHERE refresh_token = $1 AND revoked_at IS NULL AND expires_at > NOW()`
	
	var session model.Session
	err := r.db.QueryRow(ctx, query, refreshToken).Scan(
		&session.ID, &session.UserID, &session.RefreshToken,
		&session.UserAgent, &session.IP, &session.DeviceID,
		&session.ExpiresAt, &session.CreatedAt, &session.RevokedAt,
	)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &session, nil
}

func (r *SessionRepository) RevokeSession(ctx context.Context, refreshToken string) error {
	query := `UPDATE sessions SET revoked_at = NOW() WHERE refresh_token = $1`
	_, err := r.db.Exec(ctx, query, refreshToken)
	return err
}

func (r *SessionRepository) RevokeUserSessions(ctx context.Context, userID uuid.UUID) error {
	query := `UPDATE sessions SET revoked_at = NOW() WHERE user_id = $1 AND revoked_at IS NULL`
	_, err := r.db.Exec(ctx, query, userID)
	return err
}

func (r *SessionRepository) GetUserSessions(ctx context.Context, userID uuid.UUID) ([]*model.Session, error) {
	query := `SELECT id, user_id, refresh_token, user_agent, ip, device_id, expires_at, created_at, revoked_at FROM sessions WHERE user_id = $1 AND revoked_at IS NULL AND expires_at > NOW() ORDER BY created_at DESC`
	
	rows, err := r.db.Query(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var sessions []*model.Session
	for rows.Next() {
		var session model.Session
		err := rows.Scan(
			&session.ID, &session.UserID, &session.RefreshToken,
			&session.UserAgent, &session.IP, &session.DeviceID,
			&session.ExpiresAt, &session.CreatedAt, &session.RevokedAt,
		)
		if err != nil {
			return nil, err
		}
		sessions = append(sessions, &session)
	}
	return sessions, rows.Err()
}

// DeviceRepository handles user devices
type DeviceRepository struct {
	db *database.Pool
}

func NewDeviceRepository(db *database.Pool) *DeviceRepository {
	return &DeviceRepository{db: db}
}

func (r *DeviceRepository) CreateDevice(ctx context.Context, device *model.Device) error {
	query := `INSERT INTO devices (id, user_id, device_id, name, platform, push_token, last_active_at, is_trusted, created_at, updated_at) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`
	_, err := r.db.Exec(ctx, query, device.ID, device.UserID, device.DeviceID, device.Name, device.Platform, device.PushToken, device.LastActiveAt, device.IsTrusted, device.CreatedAt, device.UpdatedAt)
	return err
}

func (r *DeviceRepository) GetDevice(ctx context.Context, userID uuid.UUID, deviceID string) (*model.Device, error) {
	query := `SELECT id, user_id, device_id, name, platform, push_token, last_active_at, is_trusted, created_at, updated_at FROM devices WHERE user_id = $1 AND device_id = $2`
	
	var device model.Device
	err := r.db.QueryRow(ctx, query, deviceID).Scan(&device.ID, &device.UserID, &device.DeviceID, &device.Name, &device.Platform, &device.PushToken, &device.LastActiveAt, &device.IsTrusted, &device.CreatedAt, &device.UpdatedAt)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &device, nil
}

func (r *DeviceRepository) GetDeviceByID(ctx context.Context, id uuid.UUID) (*model.Device, error) {
	query := `SELECT id, user_id, device_id, name, platform, push_token, last_active_at, is_trusted, created_at, updated_at FROM devices WHERE id = $1`
	
	var device model.Device
	err := r.db.QueryRow(ctx, query, id).Scan(&device.ID, &device.UserID, &device.DeviceID, &device.Name, &device.Platform, &device.PushToken, &device.LastActiveAt, &device.IsTrusted, &device.CreatedAt, &device.UpdatedAt)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &device, nil
}

func (r *DeviceRepository) GetUserDevices(ctx context.Context, userID uuid.UUID) ([]*model.Device, error) {
	query := `SELECT id, user_id, device_id, name, platform, push_token, last_active_at, is_trusted, created_at, updated_at FROM devices WHERE user_id = $1 ORDER BY last_active_at DESC`
	
	rows, err := r.db.Query(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var devices []*model.Device
	for rows.Next() {
		var device model.Device
		err := rows.Scan(&device.ID, &device.UserID, &device.DeviceID, &device.Name, &device.Platform, &device.PushToken, &device.LastActiveAt, &device.IsTrusted, &device.CreatedAt, &device.UpdatedAt)
		if err != nil {
			return nil, err
		}
		devices = append(devices, &device)
	}
	return devices, rows.Err()
}

func (r *DeviceRepository) UpdateDevice(ctx context.Context, device *model.Device) error {
	device.UpdatedAt = time.Now()
	query := `UPDATE devices SET name = $3, platform = $4, push_token = $5, last_active_at = $6, is_trusted = $7, updated_at = $8 WHERE id = $1 AND user_id = $2`
	_, err := r.db.Exec(ctx, query, device.ID, device.UserID, device.Name, device.Platform, device.PushToken, device.LastActiveAt, device.IsTrusted, device.UpdatedAt)
	return err
}

func (r *DeviceRepository) DeleteDevice(ctx context.Context, userID uuid.UUID, deviceID string) error {
	query := `DELETE FROM devices WHERE user_id = $1 AND device_id = $2`
	_, err := r.db.Exec(ctx, query, userID, deviceID)
	return err
}

func (r *DeviceRepository) TrustDevice(ctx context.Context, userID uuid.UUID, deviceID string) error {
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

func (r *DeviceRepository) UntrustDevice(ctx context.Context, userID uuid.UUID, deviceID string) error {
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

func (r *DeviceRepository) GetTrustedDevices(ctx context.Context, userID uuid.UUID) ([]*model.Device, error) {
	rows, err := r.db.Query(ctx,
		`SELECT id, user_id, device_id, name, platform, push_token, last_active_at, is_trusted, trusted_at, created_at, updated_at FROM devices WHERE user_id = $1 AND is_trusted = TRUE ORDER BY last_active_at DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]*model.Device, 0)
	for rows.Next() {
		var device model.Device
		err := rows.Scan(&device.ID, &device.UserID, &device.DeviceID, &device.Name, &device.Platform, &device.PushToken, &device.LastActiveAt, &device.IsTrusted, &device.TrustedAt, &device.CreatedAt, &device.UpdatedAt)
		if err != nil {
			return nil, err
		}
		out = append(out, &device)
	}
	return out, rows.Err()
}

func (r *DeviceRepository) ListDevices(ctx context.Context, filter model.DeviceFilter) ([]*model.Device, int64, error) {
	if filter.Limit <= 0 {
		filter.Limit = 50
	}
	query := `
		SELECT id, user_id, device_id, name, platform, push_token, last_active_at, is_trusted, trusted_at, created_at, updated_at FROM devices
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
		var device model.Device
		err := rows.Scan(&device.ID, &device.UserID, &device.DeviceID, &device.Name, &device.Platform, &device.PushToken, &device.LastActiveAt, &device.IsTrusted, &device.TrustedAt, &device.CreatedAt, &device.UpdatedAt)
		if err != nil {
			return nil, 0, err
		}
		out = append(out, &device)
	}

	var total int64
	err = r.db.QueryRow(ctx, `SELECT COUNT(*) FROM devices WHERE ($1::uuid IS NULL OR user_id = $1) AND ($2::boolean IS NULL OR is_trusted = $2)`, filter.UserID, filter.Trusted).Scan(&total)
	if err != nil {
		return out, 0, err
	}

	return out, total, rows.Err()
}

// ConsentRepository handles user consent (GDPR)
type ConsentRepository struct {
	db *database.Pool
}

func NewConsentRepository(db *database.Pool) *ConsentRepository {
	return &ConsentRepository{db: db}
}

func (r *ConsentRepository) CreateConsent(ctx context.Context, consent *model.Consent) error {
	query := `INSERT INTO consents (id, user_id, type, granted, version, ip_address, user_agent, granted_at, created_at, updated_at) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`
	_, err := r.db.Exec(ctx, query, consent.ID, consent.UserID, consent.Type, consent.Granted, consent.Version, consent.IPAddress, consent.UserAgent, consent.GrantedAt, consent.CreatedAt, consent.UpdatedAt)
	return err
}

func (r *ConsentRepository) GetConsent(ctx context.Context, userID uuid.UUID, consentType string) (*model.Consent, error) {
	query := `SELECT id, user_id, type, granted, version, ip_address, user_agent, granted_at, revoked_at, created_at, updated_at FROM consents WHERE user_id = $1 AND type = $2 AND revoked_at IS NULL`
	
	var consent model.Consent
	err := r.db.QueryRow(ctx, query, userID, consentType).Scan(&consent.ID, &consent.UserID, &consent.Type, &consent.Granted, &consent.Version, &consent.IPAddress, &consent.UserAgent, &consent.GrantedAt, &consent.RevokedAt, &consent.CreatedAt, &consent.UpdatedAt)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &consent, nil
}

func (r *ConsentRepository) UpdateConsent(ctx context.Context, consent *model.Consent) error {
	query := `UPDATE consents SET granted = $3, version = $4, ip_address = $5, user_agent = $6, revoked_at = $7, updated_at = $8 WHERE id = $1 AND user_id = $2`
	_, err := r.db.Exec(ctx, query, consent.ID, consent.UserID, consent.Granted, consent.Version, consent.IPAddress, consent.UserAgent, consent.RevokedAt, time.Now())
	return err
}

func (r *ConsentRepository) RevokeConsent(ctx context.Context, userID uuid.UUID, consentType string) error {
	query := `UPDATE consents SET revoked_at = NOW(), updated_at = NOW() WHERE user_id = $1 AND type = $2 AND revoked_at IS NULL`
	_, err := r.db.Exec(ctx, query, userID, consentType)
	return err
}

func (r *ConsentRepository) GetUserConsents(ctx context.Context, userID uuid.UUID) ([]*model.Consent, error) {
	query := `SELECT id, user_id, type, granted, version, ip_address, user_agent, granted_at, revoked_at, created_at, updated_at FROM consents WHERE user_id = $1 AND revoked_at IS NULL`
	
	rows, err := r.db.Query(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var consents []*model.Consent
	for rows.Next() {
		var consent model.Consent
		err := rows.Scan(&consent.ID, &consent.UserID, &consent.Type, &consent.Granted, &consent.Version, &consent.IPAddress, &consent.UserAgent, &consent.GrantedAt, &consent.RevokedAt, &consent.CreatedAt, &consent.UpdatedAt)
		if err != nil {
			return nil, err
		}
		consents = append(consents, &consent)
	}
	return consents, rows.Err()
}