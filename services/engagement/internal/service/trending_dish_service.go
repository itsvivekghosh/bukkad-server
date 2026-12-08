package service

import (
	"context"
	"time"

	"github.com/bhukkad/engagement/internal/repository"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type TrendingDishService struct {
	trendingRepo *repository.TrendingDishRepository
	db           *pgxpool.Pool
}

func NewTrendingDishService(trendingRepo *repository.TrendingDishRepository, db *pgxpool.Pool) *TrendingDishService {
	return &TrendingDishService{
		trendingRepo: trendingRepo,
		db:           db,
	}
}

func (tds *TrendingDishService) UpdateTrendingScores(ctx context.Context) error {
	// Calculate trending scores for the last 7 days
	periodEnd := time.Now()
	periodStart := periodEnd.AddDate(0, 0, -7)
	
	// Get order counts per menu item
	rows, err := tds.db.Query(ctx, `
		SELECT oi.menu_item_id, mi.name, mi.restaurant_id, 
		       COUNT(*) as order_count,
		       COALESCE(SUM(oi.quantity), 0) as total_quantity
		FROM order_items oi
		JOIN menu_items mi ON oi.menu_item_id = mi.id
		JOIN orders o ON oi.order_id = o.id
		WHERE o.created_at BETWEEN $1 AND $2
		AND o.status IN ('DELIVERED', 'COMPLETED')
		GROUP BY oi.menu_item_id, mi.name, mi.restaurant_id
		HAVING COUNT(*) > 0
		ORDER BY COUNT(*) DESC`, periodStart, periodEnd)
	if err != nil {
		return err
	}
	defer rows.Close()
	
	type dishStats struct {
		menuItemID   string
		name         string
		restaurantID string
		orderCount   int
		quantity     int
	}
	
	var stats []dishStats
	for rows.Next() {
		var s dishStats
		if err := rows.Scan(&s.menuItemID, &s.name, &s.restaurantID, &s.orderCount, &s.quantity); err != nil {
			continue
		}
		stats = append(stats, s)
	}
	
	// Get view counts from menu views (if tracked)
	viewCounts := make(map[string]int)
	viewRows, err := tds.db.Query(ctx, `
		SELECT menu_item_id, COUNT(*) as view_count
		FROM menu_item_views
		WHERE viewed_at BETWEEN $1 AND $2
		GROUP BY menu_item_id`, periodStart, periodEnd)
	if err == nil {
		for viewRows.Next() {
			var menuItemID string
			var count int
			viewRows.Scan(&menuItemID, &count)
			viewCounts[menuItemID] = count
		}
		viewRows.Close()
	}
	
	// Calculate and store trending scores
	for i, s := range stats {
		views := viewCounts[s.menuItemID]
		
		// Trending score formula: weighted combination of orders and views
		// Score = (order_count * 10) + (total_quantity * 2) + (views * 0.1) + recency_bonus
		recencyBonus := float64(len(stats)-i) / float64(len(stats)) * 100
		score := float64(s.orderCount)*10 + float64(s.quantity)*2 + float64(views)*0.1 + recencyBonus
		
		dish := &repository.TrendingDish{
			ID:           uuid.New().String(),
			RestaurantID: s.restaurantID,
			MenuItemID:   s.menuItemID,
			DishName:     s.name,
			Score:        score,
			OrderCount:   s.orderCount,
			ViewCount:    views,
			PeriodStart:  periodStart,
			PeriodEnd:    periodEnd,
			CreatedAt:    time.Now(),
			UpdatedAt:    time.Now(),
		}
		
		err = tds.trendingRepo.Create(ctx, dish)
		if err != nil {
			// Continue with other dishes
			continue
		}
	}
	
	return nil
}

func (tds *TrendingDishService) GetTrendingForRestaurant(ctx context.Context, restaurantID string, limit int) ([]*repository.TrendingDish, error) {
	return tds.trendingRepo.GetByRestaurantID(ctx, restaurantID, limit)
}

func (tds *TrendingDishService) GetTopTrending(ctx context.Context, limit int) ([]*repository.TrendingDish, error) {
	return tds.trendingRepo.GetTopTrending(ctx, limit)
}

func (tds *TrendingDishService) RecordView(ctx context.Context, menuItemID string) error {
	_, err := tds.db.Exec(ctx, `
		INSERT INTO menu_item_views (menu_item_id, viewed_at)
		VALUES ($1, NOW())`, menuItemID)
	return err
}

func (tds *TrendingDishService) GetDishTrend(ctx context.Context, menuItemID string, days int) (map[string]interface{}, error) {
	periodEnd := time.Now()
	periodStart := periodEnd.AddDate(0, 0, -days)
	
	var orderCount, viewCount int
	err := tds.db.QueryRow(ctx, `
		SELECT COUNT(*), COALESCE(SUM(oi.quantity), 0)
		FROM order_items oi
		JOIN orders o ON oi.order_id = o.id
		WHERE oi.menu_item_id = $1 AND o.created_at BETWEEN $2 AND $3
		AND o.status IN ('DELIVERED', 'COMPLETED')`, menuItemID, periodStart, periodEnd).Scan(&orderCount, &viewCount)
	if err != nil {
		return nil, err
	}
	
	err = tds.db.QueryRow(ctx, `
		SELECT COUNT(*) FROM menu_item_views
		WHERE menu_item_id = $1 AND viewed_at BETWEEN $2 AND $3`, menuItemID, periodStart, periodEnd).Scan(&viewCount)
	if err != nil {
		viewCount = 0
	}
	
	return map[string]interface{}{
		"menu_item_id":  menuItemID,
		"period_days":   days,
		"order_count":   orderCount,
		"total_quantity": viewCount,
		"view_count":    viewCount,
	}, nil
}

// Scheduled task to run daily
func (tds *TrendingDishService) RunDailyUpdate(ctx context.Context) error {
	return tds.UpdateTrendingScores(ctx)
}