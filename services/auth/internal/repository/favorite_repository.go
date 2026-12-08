package repository

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Favorite struct {
	UserID      string
	RestaurantID string
	CreatedAt   time.Time
}

type FavoriteRepository struct {
	db *pgxpool.Pool
}

func NewFavoriteRepository(db *pgxpool.Pool) *FavoriteRepository {
	return &FavoriteRepository{db: db}
}

func (r *FavoriteRepository) Add(ctx context.Context, userID, restaurantID string) error {
	_, err := r.db.Exec(ctx, `
		INSERT INTO favorites (user_id, restaurant_id, created_at)
		VALUES ($1, $2, $3)
		ON CONFLICT (user_id, restaurant_id) DO NOTHING`,
		userID, restaurantID, time.Now())
	return err
}

func (r *FavoriteRepository) Remove(ctx context.Context, userID, restaurantID string) error {
	_, err := r.db.Exec(ctx, `
		DELETE FROM favorites WHERE user_id = $1 AND restaurant_id = $2`,
		userID, restaurantID)
	return err
}

func (r *FavoriteRepository) GetByUserID(ctx context.Context, userID string) ([]string, error) {
	rows, err := r.db.Query(ctx, `
		SELECT restaurant_id FROM favorites WHERE user_id = $1 ORDER BY created_at DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var favorites []string
	for rows.Next() {
		var restaurantID string
		if err := rows.Scan(&restaurantID); err != nil {
			return nil, err
		}
		favorites = append(favorites, restaurantID)
	}
	return favorites, rows.Err()
}

func (r *FavoriteRepository) Exists(ctx context.Context, userID, restaurantID string) (bool, error) {
	var exists bool
	err := r.db.QueryRow(ctx, `
		SELECT EXISTS(SELECT 1 FROM favorites WHERE user_id = $1 AND restaurant_id = $2)`,
		userID, restaurantID).Scan(&exists)
	return exists, err
}

func (r *FavoriteRepository) Count(ctx context.Context, userID string) (int, error) {
	var count int
	err := r.db.QueryRow(ctx, `
		SELECT COUNT(*) FROM favorites WHERE user_id = $1`, userID).Scan(&count)
	return count, err
}