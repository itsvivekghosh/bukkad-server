package repository

import (
	"context"

	"github.com/bhukkad/commerce/internal/modules/user/entity"
)

// Update updates a user.
func (r *UserJDBCRepository) Update(ctx context.Context, user *entity.User) error {
	query := `
		UPDATE users SET email = $2, phone = $3, first_name = $4, last_name = $5, avatar_url = $6, date_of_birth = $7, gender = $8, is_active = $9, is_verified = $10, last_login_at = $11, updated_at = NOW()
		WHERE id = $1
	`
	_, err := r.client.Exec(ctx, query,
		user.ID, user.Email, user.Phone, user.FirstName, user.LastName,
		user.AvatarURL, user.DateOfBirth, user.Gender, user.IsActive, user.IsVerified, user.LastLoginAt,
	)
	return err
}

// Delete soft deletes a user.
func (r *UserJDBCRepository) Delete(ctx context.Context, id uint64) error {
	query := `UPDATE users SET deleted_at = NOW() WHERE id = $1`
	_, err := r.client.Exec(ctx, query, id)
	return err
}

// ExistsByEmail checks if a user exists by email.
func (r *UserJDBCRepository) ExistsByEmail(ctx context.Context, email string) (bool, error) {
	var exists bool
	query := `SELECT EXISTS(SELECT 1 FROM users WHERE email = $1 AND deleted_at IS NULL)`
	err := r.client.QueryRow(ctx, query, email).Scan(&exists)
	return exists, err
}

// ExistsByPhone checks if a user exists by phone.
func (r *UserJDBCRepository) ExistsByPhone(ctx context.Context, phone string) (bool, error) {
	var exists bool
	query := `SELECT EXISTS(SELECT 1 FROM users WHERE phone = $1 AND deleted_at IS NULL)`
	err := r.client.QueryRow(ctx, query, phone).Scan(&exists)
	return exists, err
}