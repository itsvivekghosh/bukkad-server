package repository

import (
	"context"

	"github.com/bhukkad/admin/internal/model"
	"github.com/bhukkad/platform/database"
	"github.com/google/uuid"
)

// AdminRepository handles admin user operations
type AdminRepository struct {
	db *database.Pool
}

func NewAdminRepository(db *database.Pool) *AdminRepository {
	return &AdminRepository{db: db}
}

func (r *AdminRepository) CreateAdminUser(ctx context.Context, user *model.AdminUser) error {
	query := `INSERT INTO admin_users (id, email, username, password_hash, first_name, last_name, role, permissions, is_active, created_at, updated_at) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)`
	_, err := r.db.Exec(ctx, query, user.ID, user.Email, user.Username, user.PasswordHash, user.FirstName, user.LastName, user.Role, user.Permissions, user.IsActive, user.CreatedAt, user.UpdatedAt)
	return err
}

func (r *AdminRepository) GetAdminUserByID(ctx context.Context, id uuid.UUID) (*model.AdminUser, error) {
	query := `SELECT id, email, username, password_hash, first_name, last_name, role, permissions, is_active, last_login_at, created_at, updated_at FROM admin_users WHERE id = $1`
	
	var user model.AdminUser
	err := r.db.QueryRow(ctx, query, id).Scan(&user.ID, &user.Email, &user.Username, &user.PasswordHash, &user.FirstName, &user.LastName, &user.Role, &user.Permissions, &user.IsActive, &user.LastLoginAt, &user.CreatedAt, &user.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *AdminRepository) UpdateAdminUser(ctx context.Context, user *model.AdminUser) error {
	query := `UPDATE admin_users SET email = COALESCE(NULLIF($2,''), email), username = COALESCE(NULLIF($3,''), username), password_hash = COALESCE(NULLIF($4,''), password_hash), first_name = COALESCE(NULLIF($5,''), first_name), last_name = COALESCE(NULLIF($6,''), last_name), role = COALESCE(NULLIF($7,''), role), permissions = $8, is_active = $9, updated_at = NOW() WHERE id = $1`
	_, err := r.db.Exec(ctx, query, user.ID, user.Email, user.Username, user.PasswordHash, user.FirstName, user.LastName, user.Role, user.Permissions, user.IsActive)
	return err
}

func (r *AdminRepository) DeleteAdminUser(ctx context.Context, id uuid.UUID) error {
	_, err := r.db.Exec(ctx, `DELETE FROM admin_users WHERE id = $1`, id)
	return err
}

func (r *AdminRepository) GetAdminUserByEmail(ctx context.Context, email string) (*model.AdminUser, error) {
	query := `SELECT id, email, username, password_hash, first_name, last_name, role, permissions, is_active, last_login_at, created_at, updated_at FROM admin_users WHERE email = $1`
	
	var user model.AdminUser
	err := r.db.QueryRow(ctx, query, email).Scan(&user.ID, &user.Email, &user.Username, &user.PasswordHash, &user.FirstName, &user.LastName, &user.Role, &user.Permissions, &user.IsActive, &user.LastLoginAt, &user.CreatedAt, &user.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &user, nil
}