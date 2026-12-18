package service

import (
	"context"
	"time"

	"github.com/bhukkad/admin/internal/model"
	"github.com/bhukkad/admin/internal/repository"
	"github.com/bhukkad/platform/database"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type FraudRiskScoringService struct {
	db            *database.Pool
	analyticsRepo *repository.AnalyticsRepository
	logger        *zap.Logger
}

func NewFraudRiskScoringService(
	db *database.Pool,
	analyticsRepo *repository.AnalyticsRepository,
	logger *zap.Logger,
) *FraudRiskScoringService {
	return &FraudRiskScoringService{
		db:            db,
		analyticsRepo: analyticsRepo,
		logger:        logger,
	}
}

func (s *FraudRiskScoringService) CalculateFraudScore(ctx context.Context, userID uuid.UUID) (*model.FraudScore, error) {
	var factors []string
	score := 0.0

	orderStats, err := s.getUserOrderStats(ctx, userID)
	if err != nil {
		return nil, err
	}

	if orderStats.TotalOrders == 0 {
		score += 0.3
		factors = append(factors, "no_order_history")
	} else if orderStats.TotalOrders < 3 {
		score += 0.1
		factors = append(factors, "low_order_count")
	}

	if orderStats.AvgOrderValue > 200 {
		score += 0.15
		factors = append(factors, "high_avg_order_value")
	}

	if orderStats.RefundRate > 0.3 {
		score += 0.25
		factors = append(factors, "high_refund_rate")
	} else if orderStats.RefundRate > 0.15 {
		score += 0.1
		factors = append(factors, "elevated_refund_rate")
	}

	if orderStats.ChargebackCount > 0 {
		score += 0.3
		factors = append(factors, "has_chargebacks")
	}

	if orderStats.FailedPaymentCount > 2 {
		score += 0.2
		factors = append(factors, "multiple_failed_payments")
	}

	if orderStats.DaysSinceLastOrder > 60 && orderStats.TotalOrders > 0 {
		score += 0.1
		factors = append(factors, "inactive_user")
	}

	if orderStats.DistinctPaymentMethods > 3 {
		score += 0.1
		factors = append(factors, "many_payment_methods")
	}

	if orderStats.DistinctDeliveryAddresses > 5 {
		score += 0.1
		factors = append(factors, "many_delivery_addresses")
	}

	if score > 1.0 {
		score = 1.0
	}

	riskLevel := "low"
	switch {
	case score >= 0.7:
		riskLevel = "critical"
	case score >= 0.5:
		riskLevel = "high"
	case score >= 0.3:
		riskLevel = "medium"
	}

	fraudScore := &model.FraudScore{
		UserID:       userID,
		Score:        score,
		RiskLevel:    riskLevel,
		Factors:      factors,
		CalculatedAt: time.Now(),
	}

	if err := s.saveFraudScore(ctx, fraudScore); err != nil {
		s.logger.Warn("failed to save fraud score", zap.Error(err), zap.String("user_id", userID.String()))
	}

	return fraudScore, nil
}

func (s *FraudRiskScoringService) GetFraudScore(ctx context.Context, userID uuid.UUID) (*model.FraudScore, error) {
	query := `
		SELECT user_id, score, risk_level, factors, calculated_at
		FROM fraud_scores
		WHERE user_id = $1
		ORDER BY calculated_at DESC
		LIMIT 1
	`

	var fs model.FraudScore
	var factorsJSON string
	err := s.db.QueryRow(ctx, query, userID).Scan(&fs.UserID, &fs.Score, &fs.RiskLevel, &factorsJSON, &fs.CalculatedAt)
	if err != nil {
		return nil, err
	}

	return &fs, nil
}

func (s *FraudRiskScoringService) GetHighRiskUsers(ctx context.Context, threshold float64, limit int) ([]*model.FraudScore, error) {
	query := `
		SELECT DISTINCT ON (user_id) user_id, score, risk_level, factors, calculated_at
		FROM fraud_scores
		WHERE score >= $1
		ORDER BY user_id, calculated_at DESC
		LIMIT $2
	`

	rows, err := s.db.Query(ctx, query, threshold, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var scores []*model.FraudScore
	for rows.Next() {
		var fs model.FraudScore
		var factorsJSON string
		if err := rows.Scan(&fs.UserID, &fs.Score, &fs.RiskLevel, &factorsJSON, &fs.CalculatedAt); err != nil {
			return nil, err
		}
		scores = append(scores, &fs)
	}
	return scores, rows.Err()
}

func (s *FraudRiskScoringService) BatchCalculateScores(ctx context.Context, userIDs []uuid.UUID) (map[uuid.UUID]*model.FraudScore, error) {
	results := make(map[uuid.UUID]*model.FraudScore)
	for _, userID := range userIDs {
		score, err := s.CalculateFraudScore(ctx, userID)
		if err != nil {
			s.logger.Warn("failed to calculate fraud score", zap.Error(err), zap.String("user_id", userID.String()))
			continue
		}
		results[userID] = score
	}
	return results, nil
}

type userOrderStats struct {
	TotalOrders               int64
	AvgOrderValue             float64
	RefundRate                float64
	ChargebackCount           int64
	FailedPaymentCount        int64
	DaysSinceLastOrder        int
	DistinctPaymentMethods    int
	DistinctDeliveryAddresses int
}

// resolveCustomerBigInt maps an identity UUID to the legacy BIGINT user
// id used by commerce orders/payments tables.
func (s *FraudRiskScoringService) resolveCustomerBigInt(ctx context.Context, userID uuid.UUID) (int64, error) {
	var id int64
	err := s.db.QueryRow(ctx, `SELECT id FROM users WHERE id_uuid = $1`, userID).Scan(&id)
	return id, err
}

func (s *FraudRiskScoringService) getUserOrderStats(ctx context.Context, userID uuid.UUID) (*userOrderStats, error) {
	customerBigInt, err := s.resolveCustomerBigInt(ctx, userID)
	if err != nil {
		return &userOrderStats{}, nil
	}
	query := `
		SELECT 
			COUNT(*) as total_orders,
			COALESCE(AVG(total_amount), 0) as avg_order_value,
			COALESCE(SUM(CASE WHEN status = 'REFUNDED' THEN 1 ELSE 0 END)::float / NULLIF(COUNT(*), 0), 0) as refund_rate,
			COALESCE(SUM(CASE WHEN status = 'FAILED' THEN 1 ELSE 0 END), 0) as chargeback_count,
			COALESCE(SUM(CASE WHEN status = 'FAILED' THEN 1 ELSE 0 END), 0) as failed_payment_count,
			COALESCE(EXTRACT(DAY FROM NOW() - MAX(created_at)), 0) as days_since_last_order,
			COALESCE(COUNT(DISTINCT fulfillment_type), 0) as distinct_payment_methods,
			COUNT(DISTINCT delivery_address_id) as distinct_delivery_addresses
		FROM orders
		WHERE customer_id = $1
	`
	var stats userOrderStats
	err = s.db.QueryRow(ctx, query, customerBigInt).Scan(
		&stats.TotalOrders,
		&stats.AvgOrderValue,
		&stats.RefundRate,
		&stats.ChargebackCount,
		&stats.FailedPaymentCount,
		&stats.DaysSinceLastOrder,
		&stats.DistinctPaymentMethods,
		&stats.DistinctDeliveryAddresses,
	)
	if err != nil {
		return &userOrderStats{}, err
	}

	return &stats, nil
}

func (s *FraudRiskScoringService) saveFraudScore(ctx context.Context, fs *model.FraudScore) error {
	query := `
		INSERT INTO fraud_scores (id, user_id, score, risk_level, factors, calculated_at)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (user_id) DO UPDATE SET
			score = EXCLUDED.score,
			risk_level = EXCLUDED.risk_level,
			factors = EXCLUDED.factors,
			calculated_at = EXCLUDED.calculated_at
	`
	_, err := s.db.Exec(ctx, query,
		uuid.New(), fs.UserID, fs.Score, fs.RiskLevel, fs.Factors, fs.CalculatedAt,
	)
	return err
}

type FraudAnalyticsService struct {
	db            *database.Pool
	analyticsRepo *repository.AnalyticsRepository
	logger        *zap.Logger
}

func NewFraudAnalyticsService(
	db *database.Pool,
	analyticsRepo *repository.AnalyticsRepository,
	logger *zap.Logger,
) *FraudAnalyticsService {
	return &FraudAnalyticsService{
		db:            db,
		analyticsRepo: analyticsRepo,
		logger:        logger,
	}
}

func (s *FraudAnalyticsService) GetFraudTrends(ctx context.Context, days int) (*model.FraudTrends, error) {
	query := `
		SELECT 
			DATE(created_at) as date,
			COUNT(*) as total_events,
			SUM(CASE WHEN status = 'pending' THEN 1 ELSE 0 END) as pending,
			SUM(CASE WHEN status = 'resolved' THEN 1 ELSE 0 END) as resolved,
			SUM(CASE WHEN status = 'rejected' THEN 1 ELSE 0 END) as rejected,
			SUM(amount) as total_amount
		FROM fraud_events
		WHERE created_at >= NOW() - INTERVAL '$1 days'
		GROUP BY DATE(created_at)
		ORDER BY date DESC
	`

	rows, err := s.db.Query(ctx, query, days)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var trends model.FraudTrends
	for rows.Next() {
		var dateStr string
		var point model.FraudTrendPoint
		if err := rows.Scan(&dateStr, &point.TotalEvents, &point.Pending, &point.Resolved, &point.Rejected, &point.TotalAmount); err != nil {
			return nil, err
		}
		point.Date = dateStr
		trends.Points = append(trends.Points, point)
	}
	return &trends, rows.Err()
}

func (s *FraudAnalyticsService) GetFraudByType(ctx context.Context) ([]*model.FraudTypeCount, error) {
	query := `
		SELECT reason, COUNT(*) as count
		FROM fraud_events
		GROUP BY reason
		ORDER BY count DESC
	`

	rows, err := s.db.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var counts []*model.FraudTypeCount
	for rows.Next() {
		var fc model.FraudTypeCount
		if err := rows.Scan(&fc.Type, &fc.Count); err != nil {
			return nil, err
		}
		counts = append(counts, &fc)
	}
	return counts, rows.Err()
}

func (s *FraudAnalyticsService) GetFraudByCustomer(ctx context.Context, limit int) ([]*model.CustomerFraudSummary, error) {
	query := `
		SELECT 
			customer_id,
			COUNT(*) as total_events,
			SUM(CASE WHEN status = 'pending' THEN 1 ELSE 0 END) as pending,
			SUM(CASE WHEN status = 'resolved' THEN 1 ELSE 0 END) as resolved,
			SUM(amount) as total_amount,
			MAX(created_at) as last_event
		FROM fraud_events
		GROUP BY customer_id
		ORDER BY total_events DESC
		LIMIT $1
	`

	rows, err := s.db.Query(ctx, query, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var summaries []*model.CustomerFraudSummary
	for rows.Next() {
		var cs model.CustomerFraudSummary
		if err := rows.Scan(&cs.CustomerID, &cs.TotalEvents, &cs.Pending, &cs.Resolved, &cs.TotalAmount, &cs.LastEvent); err != nil {
			return nil, err
		}
		summaries = append(summaries, &cs)
	}
	return summaries, rows.Err()
}

func (s *FraudAnalyticsService) GetFraudHeatmap(ctx context.Context, days int) (*model.FraudHeatmap, error) {
	query := `
		SELECT 
			EXTRACT(HOUR FROM created_at) as hour,
			EXTRACT(DOW FROM created_at) as day_of_week,
			COUNT(*) as count
		FROM fraud_events
		WHERE created_at >= NOW() - INTERVAL '$1 days'
		GROUP BY EXTRACT(HOUR FROM created_at), EXTRACT(DOW FROM created_at)
	`

	rows, err := s.db.Query(ctx, query, days)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	heatmap := &model.FraudHeatmap{
		Data: make(map[string]map[int]int64),
	}

	for rows.Next() {
		var hour, dayOfWeek int
		var count int64
		if err := rows.Scan(&hour, &dayOfWeek, &count); err != nil {
			return nil, err
		}

		dayName := []string{"Sunday", "Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday"}[dayOfWeek]
		if heatmap.Data[dayName] == nil {
			heatmap.Data[dayName] = make(map[int]int64)
		}
		heatmap.Data[dayName][hour] = count
	}
	return heatmap, rows.Err()
}
