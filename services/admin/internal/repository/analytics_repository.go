package repository

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/bhukkad/admin/internal/model"
	"github.com/bhukkad/platform/database"
	"github.com/google/uuid"
)

type AnalyticsRepository struct {
	db *database.Pool
}

func NewAnalyticsRepository(db *database.Pool) *AnalyticsRepository {
	return &AnalyticsRepository{db: db}
}

func (r *AnalyticsRepository) CreateRevenueReport(ctx context.Context, report *model.RevenueReport) error {
	query := `INSERT INTO revenue_reports (id, period, period_start, period_end, total_orders, total_revenue, avg_order_value, new_users, active_users, retention_rate, created_at, updated_at) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)`
	_, err := r.db.Exec(ctx, query, report.ID, report.Period, report.PeriodStart, report.PeriodEnd, report.TotalOrders, report.TotalRevenue, report.AvgOrderValue, report.NewUsers, report.ActiveUsers, report.RetentionRate, report.CreatedAt, report.UpdatedAt)
	return err
}

func (r *AnalyticsRepository) GetRevenueReports(ctx context.Context, filter model.AdminSearchFilter) ([]*model.RevenueReport, int64, error) {
	query := `SELECT id, period, period_start, period_end, total_orders, total_revenue, avg_order_value, new_users, active_users, retention_rate, created_at, updated_at FROM revenue_reports WHERE 1=1 ORDER BY period_start DESC`

	rows, err := r.db.Query(context.Background(), query)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var reports []*model.RevenueReport
	for rows.Next() {
		var report model.RevenueReport
		err := rows.Scan(&report.ID, &report.Period, &report.PeriodStart, &report.PeriodEnd, &report.TotalOrders, &report.TotalRevenue, &report.AvgOrderValue, &report.NewUsers, &report.ActiveUsers, &report.RetentionRate, &report.CreatedAt, &report.UpdatedAt)
		if err != nil {
			return nil, 0, err
		}
		reports = append(reports, &report)
	}

	var total int64
	return reports, total, rows.Err()
}

func (r *AnalyticsRepository) CreateRestaurantPerformance(ctx context.Context, perf *model.RestaurantPerformance) error {
	query := `INSERT INTO restaurant_performances (id, restaurant_id, period, period_start, period_end, total_orders, total_revenue, avg_order_value, avg_rating, review_count, prep_time_avg, delivery_time_avg, created_at, updated_at) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)`
	_, err := r.db.Exec(ctx, query, perf.ID, perf.RestaurantID, perf.Period, perf.PeriodStart, perf.PeriodEnd, perf.TotalOrders, perf.TotalRevenue, perf.AvgOrderValue, perf.AvgRating, perf.ReviewCount, perf.PrepTimeAvg, perf.DeliveryTimeAvg, perf.CreatedAt, perf.UpdatedAt)
	return err
}

func (r *AnalyticsRepository) GetSystemHealth(ctx context.Context) ([]*model.SystemHealth, error) {
	query := `SELECT id, service, status, cpu_usage, memory_usage, disk_usage, response_time_ms, error_rate, timestamp, created_at FROM system_health ORDER BY timestamp DESC LIMIT 100`

	rows, err := r.db.Query(context.Background(), query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var health []*model.SystemHealth
	for rows.Next() {
		var h model.SystemHealth
		err := rows.Scan(&h.ID, &h.Service, &h.Status, &h.CPUUsage, &h.MemoryUsage, &h.DiskUsage, &h.ResponseTimeMs, &h.ErrorRate, &h.Timestamp, &h.CreatedAt)
		if err != nil {
			return nil, err
		}
		health = append(health, &h)
	}
	return health, rows.Err()
}

func (r *AnalyticsRepository) GetTotalOrders(ctx context.Context, total *int64) error {
	query := `SELECT COUNT(*) FROM orders`
	return r.db.QueryRow(ctx, query).Scan(total)
}

func (r *AnalyticsRepository) GetTotalRevenue(ctx context.Context, total *float64) error {
	query := `SELECT COALESCE(SUM(total_amount), 0) FROM orders WHERE status IN ('completed', 'delivered')`
	return r.db.QueryRow(ctx, query).Scan(total)
}

func (r *AnalyticsRepository) GetActiveUsers(ctx context.Context, total *int64) error {
	query := `SELECT COUNT(DISTINCT customer_id) FROM orders WHERE created_at >= NOW() - INTERVAL '30 days'`
	return r.db.QueryRow(ctx, query).Scan(total)
}

func (r *AnalyticsRepository) GetAvgOrderValue(ctx context.Context, avg *float64) error {
	query := `SELECT COALESCE(AVG(total_amount), 0) FROM orders WHERE status IN ('completed', 'delivered')`
	return r.db.QueryRow(ctx, query).Scan(avg)
}

func (r *AnalyticsRepository) GetRetentionRate(ctx context.Context, rate *float64) error {
	query := `SELECT COALESCE(COUNT(DISTINCT o2.customer_id)::float / NULLIF(COUNT(DISTINCT o1.customer_id), 0), 0) 
		FROM (SELECT DISTINCT customer_id FROM orders WHERE created_at >= NOW() - INTERVAL '60 days' AND created_at < NOW() - INTERVAL '30 days') o1
		LEFT JOIN (SELECT DISTINCT customer_id FROM orders WHERE created_at >= NOW() - INTERVAL '30 days') o2 
		ON o1.customer_id = o2.customer_id`
	return r.db.QueryRow(ctx, query).Scan(rate)
}

func (r *AnalyticsRepository) GetFraudSummary(ctx context.Context, summary *model.FraudSummary) error {
	query := `SELECT 
		COALESCE(COUNT(*), 0) as total_events,
		COALESCE(SUM(CASE WHEN status = 'pending' THEN 1 ELSE 0 END), 0) as pending_review,
		COALESCE(SUM(CASE WHEN status = 'resolved' AND resolved_at >= NOW() - INTERVAL '1 day' THEN 1 ELSE 0 END), 0) as resolved_today
		FROM fraud_events`
	return r.db.QueryRow(ctx, query).Scan(&summary.TotalEvents, &summary.PendingReview, &summary.ResolvedToday)
}

func (r *AnalyticsRepository) ListFraudEvents(ctx context.Context, filter model.AdminFraudEventFilter) ([]*model.FraudEvent, int64, error) {
	page, pageSize := normalizePagination(filter.Page, filter.PageSize)
	where := []string{"1=1"}
	args := []interface{}{}
	argCount := 0

	if filter.Status != nil {
		argCount++
		where = append(where, fmt.Sprintf("status = $%d", argCount))
		args = append(args, *filter.Status)
	}

	whereClause := strings.Join(where, " AND ")

	var total int64
	countQuery := fmt.Sprintf(`SELECT COUNT(*) FROM fraud_events WHERE %s`, whereClause)
	if err := r.db.QueryRow(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	query := fmt.Sprintf(
		`SELECT id, order_id, customer_id, reason, status, amount, created_at FROM fraud_events WHERE %s ORDER BY created_at DESC LIMIT $%d OFFSET $%d`,
		whereClause, argCount+1, argCount+2,
	)
	args = append(args, pageSize, (page-1)*pageSize)

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var events []*model.FraudEvent
	for rows.Next() {
		var e model.FraudEvent
		if err := rows.Scan(&e.ID, &e.OrderID, &e.CustomerID, &e.Reason, &e.Status, &e.Amount, &e.CreatedAt); err != nil {
			return nil, 0, err
		}
		events = append(events, &e)
	}
	return events, total, rows.Err()
}

func (r *AnalyticsRepository) GetFraudDashboard(ctx context.Context, dashboard *model.FraudDashboard) error {
	query := `SELECT 
		COALESCE(COUNT(*), 0) as total_events,
		COALESCE(SUM(CASE WHEN status = 'pending' THEN 1 ELSE 0 END), 0) as open_cases,
		COALESCE(SUM(CASE WHEN status = 'resolved' THEN 1 ELSE 0 END), 0) as resolved_cases,
		COALESCE(SUM(amount), 0) as total_amount
		FROM fraud_events`
	return r.db.QueryRow(ctx, query).Scan(&dashboard.TotalEvents, &dashboard.OpenCases, &dashboard.ResolvedCases, &dashboard.TotalAmount)
}

func (r *AnalyticsRepository) GetFraudReviewQueue(ctx context.Context, filter model.AdminFraudReviewQueueFilter) ([]*model.FraudReviewQueueItem, int64, error) {
	page, pageSize := normalizePagination(filter.Page, filter.PageSize)
	where := []string{"1=1"}
	args := []interface{}{}
	argCount := 0

	whereClause := strings.Join(where, " AND ")

	var total int64
	countQuery := fmt.Sprintf(`SELECT COUNT(*) FROM fraud_events WHERE %s`, whereClause)
	if err := r.db.QueryRow(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	query := fmt.Sprintf(
		`SELECT id, id as event_id, order_id, customer_id, reason, amount, 'medium' as priority, created_at FROM fraud_events WHERE %s ORDER BY created_at DESC LIMIT $%d OFFSET $%d`,
		whereClause, argCount+1, argCount+2,
	)
	args = append(args, pageSize, (page-1)*pageSize)

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var queue []*model.FraudReviewQueueItem
	for rows.Next() {
		var q model.FraudReviewQueueItem
		if err := rows.Scan(&q.ID, &q.EventID, &q.OrderID, &q.CustomerID, &q.Reason, &q.Amount, &q.Priority, &q.CreatedAt); err != nil {
			return nil, 0, err
		}
		queue = append(queue, &q)
	}
	return queue, total, rows.Err()
}

func (r *AnalyticsRepository) ReviewFraudEvent(ctx context.Context, eventID uuid.UUID, action string, reason string, adminID uuid.UUID) error {
	status := "resolved"
	if action == "reject" {
		status = "rejected"
	} else if action == "escalate" {
		status = "escalated"
	}
	now := time.Now()
	query := `UPDATE fraud_events SET status = $1, resolved_at = $2, resolved_by = $3, resolution_notes = $4 WHERE id = $5`
	_, err := r.db.Exec(ctx, query, status, &now, &adminID, reason, eventID)
	return err
}

func (r *AnalyticsRepository) GetRevenueData(ctx context.Context, filter model.RevenueFilter) (*model.RevenueData, error) {
	var data model.RevenueData
	query := `SELECT 
		COALESCE(SUM(total_amount), 0) as total_revenue,
		COALESCE(COUNT(*), 0) as total_orders,
		COALESCE(AVG(total_amount), 0) as avg_order_value
		FROM orders WHERE status IN ('completed', 'delivered')`
	err := r.db.QueryRow(ctx, query).Scan(&data.TotalRevenue, &data.TotalOrders, &data.AvgOrderValue)
	return &data, err
}

func (r *AnalyticsRepository) GetGrowthRestaurants(ctx context.Context, filter model.AdminGrowthFilter) ([]*model.RestaurantGrowth, int64, error) {
	_, pageSize := normalizePagination(filter.Page, filter.PageSize)
	query := `
		SELECT r.id, r.name, 
			COUNT(o.id) as order_count,
			COALESCE(SUM(o.total_amount), 0) as revenue,
			0 as growth_rate
		FROM restaurants r
		LEFT JOIN orders o ON r.legacy_id = o.restaurant_id AND o.created_at >= NOW() - INTERVAL '30 days'
		GROUP BY r.id, r.name
		ORDER BY order_count DESC
		LIMIT $1 OFFSET $2`

	rows, err := r.db.Query(ctx, query, pageSize, (filter.Page-1)*pageSize)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var growth []*model.RestaurantGrowth
	for rows.Next() {
		var g model.RestaurantGrowth
		if err := rows.Scan(&g.RestaurantID, &g.Name, &g.OrderCount, &g.Revenue, &g.GrowthRate); err != nil {
			return nil, 0, err
		}
		growth = append(growth, &g)
	}

	var total int64
	r.db.QueryRow(ctx, `SELECT COUNT(*) FROM restaurants`).Scan(&total)
	return growth, total, rows.Err()
}

func (r *AnalyticsRepository) GetTopGrowthRestaurants(ctx context.Context, limit int) ([]*model.RestaurantGrowth, error) {
	query := `
		SELECT r.id, r.name, 
			COUNT(o.id) as order_count,
			COALESCE(SUM(o.total_amount), 0) as revenue,
			0 as growth_rate
		FROM restaurants r
		LEFT JOIN orders o ON r.legacy_id = o.restaurant_id AND o.created_at >= NOW() - INTERVAL '30 days'
		GROUP BY r.id, r.name
		ORDER BY order_count DESC
		LIMIT $1`

	rows, err := r.db.Query(ctx, query, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var growth []*model.RestaurantGrowth
	for rows.Next() {
		var g model.RestaurantGrowth
		if err := rows.Scan(&g.RestaurantID, &g.Name, &g.OrderCount, &g.Revenue, &g.GrowthRate); err != nil {
			return nil, err
		}
		growth = append(growth, &g)
	}
	return growth, rows.Err()
}

func (r *AnalyticsRepository) GetRestaurantStats(ctx context.Context) (*model.RestaurantStats, error) {
	var stats model.RestaurantStats
	query := `SELECT 
		COUNT(*) as total,
		COUNT(CASE WHEN is_active THEN 1 END) as active,
		0 as pending,
		0 as suspended
		FROM restaurants`
	err := r.db.QueryRow(ctx, query).Scan(&stats.TotalRestaurants, &stats.ActiveRestaurants, &stats.PendingModeration, &stats.SuspendedRestaurants)
	return &stats, err
}

func (r *AnalyticsRepository) GetGrowthFraudSummary(ctx context.Context) (*model.GrowthFraudSummary, error) {
	var summary model.GrowthFraudSummary
	query := `SELECT 
		COALESCE(COUNT(*), 0) as total_events,
		COALESCE(SUM(CASE WHEN status = 'pending' THEN 1 ELSE 0 END), 0) as pending_review,
		COALESCE(SUM(CASE WHEN status = 'resolved' AND resolved_at >= NOW() - INTERVAL '1 day' THEN 1 ELSE 0 END), 0) as resolved_today
		FROM fraud_events`
	err := r.db.QueryRow(ctx, query).Scan(&summary.TotalFraudEvents, &summary.PendingReview, &summary.ResolvedToday)
	return &summary, err
}

func (r *AnalyticsRepository) GetDashboard(ctx context.Context) (*model.Dashboard, error) {
	var dash model.Dashboard
	query := `SELECT 
		COALESCE(COUNT(*), 0) as total_orders,
		COALESCE(SUM(total_amount), 0) as total_revenue,
		COALESCE(COUNT(DISTINCT customer_id), 0) as active_users,
		COALESCE(AVG(total_amount), 0) as avg_order_value,
		0 as retention_rate,
		0 as new_users_today,
		0 as orders_today,
		0 as revenue_today
		FROM orders WHERE status IN ('completed', 'delivered')`
	err := r.db.QueryRow(ctx, query).Scan(&dash.TotalOrders, &dash.TotalRevenue, &dash.ActiveUsers, &dash.AvgOrderValue, &dash.RetentionRate, &dash.NewUsersToday, &dash.OrdersToday, &dash.RevenueToday)
	return &dash, err
}

func (r *AnalyticsRepository) GetOperationsDashboard(ctx context.Context) (*model.OperationsDashboard, error) {
	var dash model.OperationsDashboard
	query := `SELECT 
		COALESCE(COUNT(*), 0) as total_orders,
		COALESCE(SUM(total_amount), 0) as total_revenue,
		COALESCE(COUNT(DISTINCT customer_id), 0) as active_users,
		COALESCE(AVG(total_amount), 0) as avg_order_value,
		0 as retention_rate
		FROM orders WHERE status IN ('completed', 'delivered')`
	err := r.db.QueryRow(ctx, query).Scan(&dash.TotalOrders, &dash.TotalRevenue, &dash.ActiveUsers, &dash.AvgOrderValue, &dash.RetentionRate)
	return &dash, err
}

func (r *AnalyticsRepository) GetPendingFraud(ctx context.Context) ([]*model.FraudEvent, error) {
	query := `SELECT id, order_id, customer_id, reason, status, amount, created_at FROM fraud_events WHERE status = 'pending' ORDER BY created_at DESC LIMIT 100`
	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var events []*model.FraudEvent
	for rows.Next() {
		var e model.FraudEvent
		if err := rows.Scan(&e.ID, &e.OrderID, &e.CustomerID, &e.Reason, &e.Status, &e.Amount, &e.CreatedAt); err != nil {
			return nil, err
		}
		events = append(events, &e)
	}
	return events, rows.Err()
}

func (r *AnalyticsRepository) CreateFraudAlert(ctx context.Context, req *model.FraudAlertRequest) (*model.FraudAlert, error) {
	alert := &model.FraudAlert{
		ID:          uuid.New(),
		OrderID:     req.OrderID,
		CustomerID:  req.CustomerID,
		Reason:      req.Reason,
		Amount:      req.Amount,
		Description: req.Description,
		Status:      "pending",
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}
	query := `INSERT INTO fraud_events (id, order_id, customer_id, reason, status, amount, created_at, updated_at) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`
	_, err := r.db.Exec(ctx, query, alert.ID, alert.OrderID, alert.CustomerID, alert.Reason, alert.Status, alert.Amount, alert.CreatedAt, alert.UpdatedAt)
	return alert, err
}

// ListOrders returns a paginated admin view of commerce orders.
func (r *AnalyticsRepository) ListOrders(ctx context.Context, page, pageSize int, status string) ([]*model.AdminOrder, int64, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}
	query := `SELECT id, customer_id, restaurant_id, total_amount, status, created_at FROM orders`
	countQuery := `SELECT COUNT(*) FROM orders`
	args := []interface{}{}
	countArgs := []interface{}{}
	if status != "" {
		query += ` WHERE status = $1`
		countQuery += ` WHERE status = $1`
		args = append(args, status)
		countArgs = append(countArgs, status)
	}
	query += ` ORDER BY created_at DESC LIMIT $` + fmt.Sprint(len(args)+1) + ` OFFSET $` + fmt.Sprint(len(args)+2)
	args = append(args, pageSize, (page-1)*pageSize)

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	orders := make([]*model.AdminOrder, 0)
	for rows.Next() {
		var o model.AdminOrder
		if err := rows.Scan(&o.ID, &o.CustomerID, &o.RestaurantID, &o.TotalAmount, &o.Status, &o.CreatedAt); err != nil {
			return nil, 0, err
		}
		orders = append(orders, &o)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	var total int64
	if err := r.db.QueryRow(ctx, countQuery, countArgs...).Scan(&total); err != nil {
		return nil, 0, err
	}
	return orders, total, nil
}
