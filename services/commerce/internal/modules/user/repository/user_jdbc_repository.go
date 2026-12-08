package repository

import (
	"context"

	"github.com/bhukkad/commerce/internal/infrastructure/database"
	"github.com/bhukkad/commerce/internal/modules/user/entity"
)

// UserJDBCRepository implements UserRepository using native SQL.
type UserJDBCRepository struct {
	client *database.SQLClient
}

// NewUserJDBCRepository creates a new UserJDBCRepository.
func NewUserJDBCRepository(client *database.SQLClient) *UserJDBCRepository {
	return &UserJDBCRepository{client: client}
}

// Create creates a new user.
func (r *UserJDBCRepository) Create(ctx context.Context, user *entity.User) error {
	query := `
		INSERT INTO users (email, phone, password_hash, first_name, last_name, avatar_url, date_of_birth, gender, is_active, is_verified)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		RETURNING id, created_at, updated_at
	`
	return r.client.QueryRow(ctx, query,
		user.Email, user.Phone, user.PasswordHash, user.FirstName, user.LastName,
		user.AvatarURL, user.DateOfBirth, user.Gender, user.IsActive, user.IsVerified,
	).Scan(&user.ID, &user.CreatedAt, &user.UpdatedAt)
}

// GetByID retrieves a user by ID.
func (r *UserJDBCRepository) GetByID(ctx context.Context, id uint64) (*entity.User, error) {
	query := `SELECT id, email, phone, password_hash, first_name, last_name, avatar_url, date_of_birth, gender, is_active, is_verified, last_login_at, created_at, updated_at FROM users WHERE id = $1 AND deleted_at IS NULL`
	return r.scanUser(r.client.QueryRow(ctx, query, id))
}

// GetByEmail retrieves a user by email.
func (r *UserJDBCRepository) GetByEmail(ctx context.Context, email string) (*entity.User, error) {
	query := `SELECT id, email, phone, password_hash, first_name, last_name, avatar_url, date_of_birth, gender, is_active, is_verified, last_login_at, created_at, updated_at FROM users WHERE email = $1 AND deleted_at IS NULL`
	return r.scanUser(r.client.QueryRow(ctx, query, email))
}

// GetByPhone retrieves a user by phone.
func (r *UserJDBCRepository) GetByPhone(ctx context.Context, phone string) (*entity.User, error) {
	query := `SELECT id, email, phone, password_hash, first_name, last_name, avatar_url, date_of_birth, gender, is_active, is_verified, last_login_at, created_at, updated_at FROM users WHERE phone = $1 AND deleted_at IS NULL`
	return r.scanUser(r.client.QueryRow(ctx, query, phone))
}