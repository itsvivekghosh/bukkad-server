package repository

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/bhukkad/admin-go/internal/model"
)

const restaurantPerformanceColumns = `id, restaurant_id, period, period_start, period_end, total_orders, total_revenue, avg_order_value, avg_rating, review_count, prep_time_avg, delivery_time_avg, created_at, updated_at`

// GetRestaurantPerformances returns a paginated list of restaurant performance
// records, newest first.
func (r *AnalyticsRepository) GetRestaurantPerformances(ctx context.Context, filter model.RestaurantPerformanceFilter) ([]*model.RestaurantPerformance, int64, error) {
	page, pageSize := normalizePagination(filter.Page, filter.PageSize)

	where := []string{"1=1"}
	args := []interface{}{}
	argCount := 0

	if filter.RestaurantID != nil {
		argCount++
		where = append(where, fmt.Sprintf("restaurant_id = $%d", argCount))
		args = append(args, *filter.RestaurantID)
	}
	if filter.Period != nil && *filter.Period != "" {
		argCount++
		where = append(where, fmt.Sprintf("period = $%d", argCount))
		args = append(args, *filter.Period)
	}

	whereClause := strings.Join(where, " AND ")

	var total int64
	if err := r.db.QueryRow(ctx, `SELECT COUNT(*) FROM restaurant_performances WHERE `+whereClause, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	query := fmt.Sprintf(
		`SELECT %s FROM restaurant_performances WHERE %s ORDER BY period_start DESC LIMIT $%d OFFSET $%d`,
		restaurantPerformanceColumns, whereClause, argCount+1, argCount+2,
	)
	args = append(args, pageSize, (page-1)*pageSize)

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var performances []*model.RestaurantPerformance
	for rows.Next() {
		var p model.RestaurantPerformance
		if err := rows.Scan(
			&p.ID, &p.RestaurantID, &p.Period, &p.PeriodStart, &p.PeriodEnd, &p.TotalOrders,
			&p.TotalRevenue, &p.AvgOrderValue, &p.AvgRating, &p.ReviewCount, &p.PrepTimeAvg,
			&p.DeliveryTimeAvg, &p.CreatedAt, &p.UpdatedAt,
		); err != nil {
			return nil, 0, err
		}
		performances = append(performances, &p)
	}
	return performances, total, rows.Err()
}

// GetRevenueAggregate sums revenue report metrics within [from, to].
func (r *AnalyticsRepository) GetRevenueAggregate(ctx context.Context, from, to time.Time) (*model.RevenueAggregate, error) {
	query := `SELECT
        COALESCE(SUM(total_revenue), 0) AS total_revenue,
        COALESCE(SUM(total_orders), 0) AS total_orders,
        COALESCE(SUM(new_users), 0) AS new_users,
        COALESCE(SUM(active_users), 0) AS active_users
      FROM revenue_reports
      WHERE period_start >= $1 AND period_start <= $2`

	var agg model.RevenueAggregate
	err := r.db.QueryRow(ctx, query, from, to).Scan(
		&agg.TotalRevenue, &agg.TotalOrders, &agg.NewUsers, &agg.ActiveUsers,
	)
	if err != nil {
		return nil, err
	}
	return &agg, nil
}
