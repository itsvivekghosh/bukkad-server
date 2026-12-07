package repository

import (
	"context"
	"database/sql"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Address struct {
	ID        string
	UserID    string
	Label     sql.NullString
	Line1     string
	City      string
	State     sql.NullString
	ZipCode   sql.NullString
	IsDefault bool
	CreatedAt time.Time
	UpdatedAt time.Time
}

type AddressRepository struct {
	db *pgxpool.Pool
}

func NewAddressRepository(db *pgxpool.Pool) *AddressRepository {
	return &AddressRepository{db: db}
}

func (r *AddressRepository) Create(ctx context.Context, a *Address) error {
	_, err := r.db.Exec(ctx, `
		INSERT INTO user_addresses (id, user_id, label, line1, city, state, zip_code, is_default, created_at, updated_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)`,
		a.ID, a.UserID, a.Label, a.Line1, a.City, a.State, a.ZipCode, a.IsDefault, a.CreatedAt, a.UpdatedAt)
	return err
}

func (r *AddressRepository) GetByID(ctx context.Context, id string) (*Address, error) {
	var a Address
	err := r.db.QueryRow(ctx, `
		SELECT id, user_id, label, line1, city, state, zip_code, is_default, created_at, updated_at
		FROM user_addresses WHERE id = $1`, id).
		Scan(&a.ID, &a.UserID, &a.Label, &a.Line1, &a.City, &a.State, &a.ZipCode, &a.IsDefault, &a.CreatedAt, &a.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &a, nil
}

func (r *AddressRepository) GetByUserID(ctx context.Context, userID string) ([]*Address, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, user_id, label, line1, city, state, zip_code, is_default, created_at, updated_at
		FROM user_addresses WHERE user_id = $1 ORDER BY is_default DESC, created_at DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var addresses []*Address
	for rows.Next() {
		var a Address
		if err := rows.Scan(&a.ID, &a.UserID, &a.Label, &a.Line1, &a.City, &a.State, &a.ZipCode, &a.IsDefault, &a.CreatedAt, &a.UpdatedAt); err != nil {
			return nil, err
		}
		addresses = append(addresses, &a)
	}
	return addresses, rows.Err()
}

func (r *AddressRepository) Update(ctx context.Context, a *Address) error {
	_, err := r.db.Exec(ctx, `
		UPDATE user_addresses SET
			label = $2, line1 = $3, city = $4, state = $5, zip_code = $6, is_default = $7, updated_at = $8
		WHERE id = $1`,
		a.ID, a.Label, a.Line1, a.City, a.State, a.ZipCode, a.IsDefault, a.UpdatedAt)
	return err
}

func (r *AddressRepository) Delete(ctx context.Context, id string) error {
	_, err := r.db.Exec(ctx, `DELETE FROM user_addresses WHERE id = $1`, id)
	return err
}

func (r *AddressRepository) SetDefault(ctx context.Context, userID, addressID string) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	_, err = tx.Exec(ctx, `UPDATE user_addresses SET is_default = false WHERE user_id = $1`, userID)
	if err != nil {
		return err
	}

	_, err = tx.Exec(ctx, `UPDATE user_addresses SET is_default = true, updated_at = NOW() WHERE id = $1 AND user_id = $2`, addressID, userID)
	if err != nil {
		return err
	}

	return tx.Commit(ctx)
}

func (r *AddressRepository) GetDefault(ctx context.Context, userID string) (*Address, error) {
	var a Address
	err := r.db.QueryRow(ctx, `
		SELECT id, user_id, label, line1, city, state, zip_code, is_default, created_at, updated_at
		FROM user_addresses WHERE user_id = $1 AND is_default = true LIMIT 1`, userID).
		Scan(&a.ID, &a.UserID, &a.Label, &a.Line1, &a.City, &a.State, &a.ZipCode, &a.IsDefault, &a.CreatedAt, &a.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &a, nil
}