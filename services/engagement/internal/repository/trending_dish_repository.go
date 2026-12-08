package repository

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

type TrendingDishRepository struct {
	db *pgxpool.Pool
}

func NewTrendingDishRepository(db *pgxpool.Pool) *TrendingDishRepository {
	return &TrendingDishRepository{db: db}
}

func (r *TrendingDishRepository) Create(ctx context.Context, t *TrendingDish) error {
	_, err := r.db.Exec(ctx, `
		INSERT INTO trending_dishes (id, restaurant_id, menu_item_id, dish_name, score, order_count, view_count, period_start, period_end, created_at, updated_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)
		ON CONFLICT (id) DO UPDATE SET score = $4, order_count = $5, view_count = $6, updated_at = $11`,
		t.ID, t.RestaurantID, t.MenuItemID, t.DishName, t.Score, t.OrderCount, t.ViewCount, t.PeriodStart, t.PeriodEnd, t.CreatedAt, t.UpdatedAt)
	return err
}

func (r *TrendingDishRepository) GetByRestaurantID(ctx context.Context, restaurantID string, limit int) ([]*TrendingDish, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, restaurant_id, menu_item_id, dish_name, score, order_count, view_count, period_start, period_end, created_at, updated_at
		FROM trending_dishes WHERE restaurant_id = $1 ORDER BY score DESC LIMIT $2`, restaurantID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var dishes []*TrendingDish
	for rows.Next() {
		var t TrendingDish
		if err := rows.Scan(&t.ID, &t.RestaurantID, &t.MenuItemID, &t.DishName, &t.Score, &t.OrderCount, &t.ViewCount, &t.PeriodStart, &t.PeriodEnd, &t.CreatedAt, &t.UpdatedAt); err != nil {
			return nil, err
		}
		dishes = append(dishes, &t)
	}
	return dishes, nil
}

func (r *TrendingDishRepository) GetTopTrending(ctx context.Context, limit int) ([]*TrendingDish, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, restaurant_id, menu_item_id, dish_name, score, order_count, view_count, period_start, period_end, created_at, updated_at
		FROM trending_dishes ORDER BY score DESC LIMIT $1`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var dishes []*TrendingDish
	for rows.Next() {
		var t TrendingDish
		if err := rows.Scan(&t.ID, &t.RestaurantID, &t.MenuItemID, &t.DishName, &t.Score, &t.OrderCount, &t.ViewCount, &t.PeriodStart, &t.PeriodEnd, &t.CreatedAt, &t.UpdatedAt); err != nil {
			return nil, err
		}
		dishes = append(dishes, &t)
	}
	return dishes, nil
}

func (r *TrendingDishRepository) UpdateScore(ctx context.Context, id string, score float64, orderCount, viewCount int) error {
	_, err := r.db.Exec(ctx, `
		UPDATE trending_dishes SET score = $2, order_count = $3, view_count = $4, updated_at = NOW() WHERE id = $1`,
		id, score, orderCount, viewCount)
	return err
}