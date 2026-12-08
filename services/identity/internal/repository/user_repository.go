package repository

import (
	"context"

	"github.com/bhukkad/identity/internal/model"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type UserRepository struct {
	db *pgxpool.Pool
}

func NewUserRepository(db *pgxpool.Pool) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) ListUsers(ctx context.Context, offset, limit int) ([]*model.User, int, error) {
	rows, queryErr := r.db.Query(ctx,
		`SELECT id, email, first_name, last_name, phone, is_verified, created_at
		 FROM users ORDER BY created_at DESC LIMIT $1 OFFSET $2`, limit, offset)
	if queryErr != nil {
		return nil, 0, queryErr
	}
	defer rows.Close()

	users := make([]*model.User, 0)
	for rows.Next() {
		var u model.User
		if scanErr := rows.Scan(&u.ID, &u.Email, &u.FirstName, &u.LastName, &u.Phone, &u.IsVerified, &u.CreatedAt); scanErr != nil {
			continue
		}
		users = append(users, &u)
	}

	var total int
	countErr := r.db.QueryRow(context.Background(), `SELECT COUNT(*) FROM users`).Scan(&total)
	if countErr != nil {
		return nil, 0, countErr
	}

	return users, total, nil
}

func (r *UserRepository) GetUserByID(ctx context.Context, id string) (*model.User, error) {
	userID, parseErr := uuid.Parse(id)
	if parseErr != nil {
		return nil, parseErr
	}

	var u model.User
	queryErr := r.db.QueryRow(context.Background(),
		`SELECT id, email, first_name, last_name, phone, is_verified, created_at
		 FROM users WHERE id = $1`, userID).Scan(&u.ID, &u.Email, &u.FirstName, &u.LastName, &u.Phone, &u.IsVerified, &u.CreatedAt)
	if queryErr != nil {
		return nil, queryErr
	}
	return &u, nil
}

func (r *UserRepository) VerifyUser(ctx context.Context, id string) error {
	userID, parseErr := uuid.Parse(id)
	if parseErr != nil {
		return parseErr
	}
	_, execErr := r.db.Exec(ctx, `UPDATE users SET is_verified = true, updated_at = NOW() WHERE id = $1`, userID)
	return execErr
}

func (r *UserRepository) ActivateUser(ctx context.Context, id string) error {
	userID, parseErr := uuid.Parse(id)
	if parseErr != nil {
		return parseErr
	}
	_, execErr := r.db.Exec(ctx, `UPDATE users SET is_active = true, updated_at = NOW() WHERE id = $1`, userID)
	return execErr
}

func (r *UserRepository) DeactivateUser(ctx context.Context, id string) error {
	userID, parseErr := uuid.Parse(id)
	if parseErr != nil {
		return parseErr
	}
	_, execErr := r.db.Exec(ctx, `UPDATE users SET is_active = false, updated_at = NOW() WHERE id = $1`, userID)
	return execErr
}

func (r *UserRepository) EraseUser(ctx context.Context, id string) error {
	userID, parseErr := uuid.Parse(id)
	if parseErr != nil {
		return parseErr
	}
	_, execErr := r.db.Exec(ctx, `DELETE FROM users WHERE id = $1`, userID)
	return execErr
}

func (r *UserRepository) GetUserByEmail(ctx context.Context, email string) (*model.User, error) {
	var u model.User
	queryErr := r.db.QueryRow(context.Background(),
		`SELECT id, email, first_name, last_name, phone, is_verified, is_active, mfa_enabled, created_at, updated_at
		 FROM users WHERE email = $1`, email).
		Scan(&u.ID, &u.Email, &u.FirstName, &u.LastName, &u.Phone, &u.IsVerified, &u.IsActive, &u.MFAEnabled, &u.CreatedAt, &u.UpdatedAt)
	if queryErr != nil {
		return nil, queryErr
	}
	return &u, nil
}