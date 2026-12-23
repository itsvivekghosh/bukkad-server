package repository

import (
	"context"
	"database/sql"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type User struct {
	ID           string
	Email        string
	PasswordHash string
	FullName     string
	Phone        sql.NullString
	Role         string
	IsActive     bool
	IsVerified   bool
	TOTPEnabled  bool
	TOTPSecret   sql.NullString
	CreatedAt    time.Time
	LastLoginAt  sql.NullTime
}

type UserRepository struct {
	db       *pgxpool.Pool
	readPool *pgxpool.Pool
}

func NewUserRepository(db, readPool *pgxpool.Pool) *UserRepository {
	return &UserRepository{db: db, readPool: readPool}
}

func (r *UserRepository) getReadDB() *pgxpool.Pool {
	if r.readPool != nil {
		return r.readPool
	}
	return r.db
}

func (r *UserRepository) Create(ctx context.Context, u *User) error {
	_, err := r.db.Exec(ctx, `
		INSERT INTO users (id, email, password_hash, full_name, phone, role, is_active, is_verified, totp_enabled, totp_secret, created_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)
		ON CONFLICT (email) DO NOTHING`,
		u.ID, u.Email, u.PasswordHash, u.FullName, u.Phone, u.Role, u.IsActive, u.IsVerified, u.TOTPEnabled, u.TOTPSecret, u.CreatedAt)
	return err
}

func (r *UserRepository) GetByEmail(ctx context.Context, email string) (*User, error) {
	var u User
	err := r.getReadDB().QueryRow(ctx, `
		SELECT id, email, password_hash, full_name, phone, role, is_active, is_verified, totp_enabled, totp_secret, created_at, last_login_at
		FROM users WHERE email = $1`, email).
		Scan(&u.ID, &u.Email, &u.PasswordHash, &u.FullName, &u.Phone, &u.Role, &u.IsActive, &u.IsVerified, &u.TOTPEnabled, &u.TOTPSecret, &u.CreatedAt, &u.LastLoginAt)
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *UserRepository) GetByID(ctx context.Context, id string) (*User, error) {
	var u User
	err := r.getReadDB().QueryRow(ctx, `
		SELECT id, email, password_hash, full_name, phone, role, is_active, is_verified, totp_enabled, totp_secret, created_at, last_login_at
		FROM users WHERE id = $1`, id).
		Scan(&u.ID, &u.Email, &u.PasswordHash, &u.FullName, &u.Phone, &u.Role, &u.IsActive, &u.IsVerified, &u.TOTPEnabled, &u.TOTPSecret, &u.CreatedAt, &u.LastLoginAt)
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *UserRepository) GetByPhone(ctx context.Context, phone string) (*User, error) {
	var u User
	err := r.db.QueryRow(ctx, `
		SELECT id, email, password_hash, full_name, phone, role, is_active, is_verified, totp_enabled, totp_secret, created_at, last_login_at
		FROM users WHERE phone = $1`, phone).
		Scan(&u.ID, &u.Email, &u.PasswordHash, &u.FullName, &u.Phone, &u.Role, &u.IsActive, &u.IsVerified, &u.TOTPEnabled, &u.TOTPSecret, &u.CreatedAt, &u.LastLoginAt)
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *UserRepository) Update(ctx context.Context, u *User) error {
	_, err := r.db.Exec(ctx, `
		UPDATE users SET
			email = $2, password_hash = $3, full_name = $4, phone = $5,
			role = $6, is_active = $7, is_verified = $8, totp_enabled = $9, totp_secret = $10,
			last_login_at = $11
		WHERE id = $1`,
		u.ID, u.Email, u.PasswordHash, u.FullName, u.Phone, u.Role, u.IsActive, u.IsVerified, u.TOTPEnabled, u.TOTPSecret, u.LastLoginAt)
	return err
}

func (r *UserRepository) UpdateLastLogin(ctx context.Context, userID string) error {
	_, err := r.db.Exec(ctx, `
		UPDATE users SET last_login_at = NOW() WHERE id = $1`, userID)
	return err
}

func (r *UserRepository) ExistsByEmail(ctx context.Context, email string, excludeID *string) (bool, error) {
	var exists bool
	query := `SELECT EXISTS(SELECT 1 FROM users WHERE email = $1`
	args := []interface{}{email}
	if excludeID != nil {
		query += ` AND id != $2`
		args = append(args, *excludeID)
	}
	query += `)`
	err := r.db.QueryRow(ctx, query, args...).Scan(&exists)
	return exists, err
}

func (r *UserRepository) ExistsByPhone(ctx context.Context, phone string) (bool, error) {
	var exists bool
	err := r.db.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM users WHERE phone = $1)`, phone).Scan(&exists)
	return exists, err
}

func (r *UserRepository) SetTOTPSecret(ctx context.Context, userID, secret string) error {
	_, err := r.db.Exec(ctx, `
		UPDATE users SET totp_secret = $1, totp_enabled = true WHERE id = $2`,
		secret, userID)
	return err
}

func (r *UserRepository) DisableTOTP(ctx context.Context, userID string) error {
	_, err := r.db.Exec(ctx, `
		UPDATE users SET totp_secret = NULL, totp_enabled = false WHERE id = $1`,
		userID)
	return err
}

func (r *UserRepository) GetTOTPSecret(ctx context.Context, userID string) (string, error) {
	var secret sql.NullString
	err := r.db.QueryRow(ctx, `
		SELECT totp_secret FROM users WHERE id = $1`, userID).
		Scan(&secret)
	if err != nil {
		return "", err
	}
	if secret.Valid {
		return secret.String, nil
	}
	return "", nil
}

func (r *UserRepository) GetUserForAuth(ctx context.Context, email string) (*User, error) {
	var u User
	err := r.db.QueryRow(ctx, `
		SELECT id, email, password_hash, full_name, phone, role, is_active, is_verified, totp_enabled, totp_secret, created_at, last_login_at
		FROM users WHERE email = $1`, email).
		Scan(&u.ID, &u.Email, &u.PasswordHash, &u.FullName, &u.Phone, &u.Role, &u.IsActive, &u.IsVerified, &u.TOTPEnabled, &u.TOTPSecret, &u.CreatedAt, &u.LastLoginAt)
	if err != nil {
		return nil, err
	}
	return &u, nil
}