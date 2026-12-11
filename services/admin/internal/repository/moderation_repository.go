package repository

import (
	"context"
	"fmt"

	"github.com/bhukkad/admin/internal/model"
	"github.com/bhukkad/platform/database"
	"github.com/google/uuid"
)

type ModerationRepository struct {
	db *database.Pool
}

func NewModerationRepository(db *database.Pool) *ModerationRepository {
	return &ModerationRepository{db: db}
}

func (r *ModerationRepository) ListRestaurantModerations(ctx context.Context, filter model.RestaurantModerationFilter) ([]*model.RestaurantModeration, int64, error) {
	page, pageSize := filter.Page, filter.PageSize
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}
	where := "1=1"
	args := []interface{}{}
	if filter.RestaurantID != nil {
		where += " AND restaurant_id = $1"
		args = append(args, *filter.RestaurantID)
	}
	if filter.Status != nil {
		args = append(args, *filter.Status)
		where += fmt.Sprintf(" AND status = $%d", len(args))
	}
	var total int64
	if err := r.db.QueryRow(ctx, `SELECT COUNT(*) FROM restaurant_moderations WHERE `+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	args = append(args, pageSize, (page-1)*pageSize)
	query := fmt.Sprintf(`SELECT id, restaurant_id, status, reason, moderator_id, reviewed_at, notes, created_at, updated_at FROM restaurant_moderations WHERE %s ORDER BY created_at DESC LIMIT $%d OFFSET $%d`, where, len(args)-1, len(args))
	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	mods := make([]*model.RestaurantModeration, 0)
	for rows.Next() {
		var mod model.RestaurantModeration
		if err := rows.Scan(&mod.ID, &mod.RestaurantID, &mod.Status, &mod.Reason, &mod.ModeratorID, &mod.ReviewedAt, &mod.Notes, &mod.CreatedAt, &mod.UpdatedAt); err != nil {
			return nil, 0, err
		}
		mods = append(mods, &mod)
	}
	return mods, total, rows.Err()
}

func (r *ModerationRepository) ListUserModerations(ctx context.Context, filter model.UserModerationFilter) ([]*model.UserModeration, int64, error) {
	page, pageSize := filter.Page, filter.Size
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}
	where := "1=1"
	args := []interface{}{}
	if filter.UserID != nil {
		where += " AND user_id = $1"
		args = append(args, *filter.UserID)
	}
	var total int64
	if err := r.db.QueryRow(ctx, `SELECT COUNT(*) FROM user_moderations WHERE `+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	args = append(args, pageSize, (page-1)*pageSize)
	query := fmt.Sprintf(`SELECT id, user_id, action, reason, moderator_id, expires_at, created_at, updated_at FROM user_moderations WHERE %s ORDER BY created_at DESC LIMIT $%d OFFSET $%d`, where, len(args)-1, len(args))
	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	mods := make([]*model.UserModeration, 0)
	for rows.Next() {
		var mod model.UserModeration
		if err := rows.Scan(&mod.ID, &mod.UserID, &mod.Action, &mod.Reason, &mod.ModeratorID, &mod.ExpiresAt, &mod.CreatedAt, &mod.UpdatedAt); err != nil {
			return nil, 0, err
		}
		mods = append(mods, &mod)
	}
	return mods, total, rows.Err()
}

func (r *ModerationRepository) CreateRestaurantModeration(ctx context.Context, mod *model.RestaurantModeration) error {
	query := `INSERT INTO restaurant_moderations (id, restaurant_id, status, reason, moderator_id, reviewed_at, notes, created_at, updated_at) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`
	_, err := r.db.Exec(ctx, query, mod.ID, mod.RestaurantID, mod.Status, mod.Reason, mod.ModeratorID, mod.ReviewedAt, mod.Notes, mod.CreatedAt, mod.UpdatedAt)
	return err
}

func (r *ModerationRepository) GetRestaurantModeration(ctx context.Context, restaurantID uuid.UUID) (*model.RestaurantModeration, error) {
	query := `SELECT id, restaurant_id, status, reason, moderator_id, reviewed_at, notes, created_at, updated_at FROM restaurant_moderations WHERE restaurant_id = $1`
	
	var mod model.RestaurantModeration
	err := r.db.QueryRow(ctx, query, restaurantID).Scan(&mod.ID, &mod.RestaurantID, &mod.Status, &mod.Reason, &mod.ModeratorID, &mod.ReviewedAt, &mod.Notes, &mod.CreatedAt, &mod.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &mod, nil
}

func (r *ModerationRepository) UpdateRestaurantModeration(ctx context.Context, mod *model.RestaurantModeration) error {
	query := `UPDATE restaurant_moderations SET status = $2, reason = $3, moderator_id = $4, reviewed_at = $5, notes = $6, updated_at = $7 WHERE id = $1`
	_, err := r.db.Exec(ctx, query, mod.ID, mod.Status, mod.Reason, mod.ModeratorID, mod.ReviewedAt, mod.Notes, mod.UpdatedAt)
	return err
}

func (r *ModerationRepository) CreateUserModeration(ctx context.Context, mod *model.UserModeration) error {
	query := `INSERT INTO user_moderations (id, user_id, action, reason, moderator_id, expires_at, created_at, updated_at) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`
	_, err := r.db.Exec(ctx, query, mod.ID, mod.UserID, mod.Action, mod.Reason, mod.ModeratorID, mod.ExpiresAt, mod.CreatedAt, mod.UpdatedAt)
	return err
}

func (r *ModerationRepository) GetUserModeration(ctx context.Context, userID uuid.UUID) ([]*model.UserModeration, error) {
	query := `SELECT id, user_id, action, reason, moderator_id, expires_at, created_at, updated_at FROM user_moderations WHERE user_id = $1 ORDER BY created_at DESC`
	
	rows, err := r.db.Query(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var mods []*model.UserModeration
	for rows.Next() {
		var mod model.UserModeration
		err := rows.Scan(&mod.ID, &mod.UserID, &mod.Action, &mod.Reason, &mod.ModeratorID, &mod.ExpiresAt, &mod.CreatedAt, &mod.UpdatedAt)
		if err != nil {
			return nil, err
		}
		mods = append(mods, &mod)
	}
	return mods, rows.Err()
}