package service

import (
	"context"
	"encoding/json"
	"time"

	"github.com/bhukkad/admin/internal/entity"
	"github.com/bhukkad/admin/internal/model"
	"github.com/bhukkad/admin/internal/repository"
	"github.com/bhukkad/platform/database"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type ChurnService struct {
	db             *database.Pool
	churnRepo      *repository.ChurnScoreRepository
	analyticsRepo  *repository.AnalyticsRepository
	logger         *zap.Logger
}

func NewChurnService(
	db *database.Pool,
	churnRepo *repository.ChurnScoreRepository,
	analyticsRepo *repository.AnalyticsRepository,
	logger *zap.Logger,
) *ChurnService {
	return &ChurnService{
		db:            db,
		churnRepo:     churnRepo,
		analyticsRepo: analyticsRepo,
		logger:        logger,
	}
}

func (s *ChurnService) GetHighRiskChurn(ctx context.Context) ([]*model.ChurnUser, error) {
	scores, err := s.churnRepo.ListHighRiskChurn(ctx, 100)
	if err != nil {
		return nil, err
	}

	var users []*model.ChurnUser
	for _, cs := range scores {
		users = append(users, &model.ChurnUser{
			UserID:      cs.UserID,
			RiskScore:   cs.Score,
			RiskLevel:   cs.RiskLevel,
			TotalOrders: cs.TotalOrders,
			TotalSpent:  cs.TotalSpent,
			LastOrderAt: cs.LastOrderAt,
		})
	}
	return users, nil
}

func (s *ChurnService) RescoreChurn(ctx context.Context, userID uuid.UUID) error {
	// Recompute churn score for a specific user
	query := `
		SELECT 
			customer_id as user_id,
			COUNT(*) as total_orders,
			COALESCE(SUM(total_amount), 0) as total_spent,
			MAX(created_at) as last_order_at
		FROM orders
		WHERE customer_id = $1
		GROUP BY customer_id
	`

	var userIDStr string
	var totalOrders int64
	var totalSpent float64
	var lastOrderAt *time.Time

	err := s.db.QueryRow(ctx, query, userID).Scan(&userIDStr, &totalOrders, &totalSpent, &lastOrderAt)
	if err != nil {
		return err
	}

	parsedUserID, err := uuid.Parse(userIDStr)
	if err != nil {
		return err
	}

	score, riskLevel, factors := s.calculateChurnScore(lastOrderAt, totalOrders, totalSpent)

	factorsJSON, _ := json.Marshal(factors)

	cs := &entity.ChurnScore{
		ID:          uuid.New(),
		UserID:      parsedUserID,
		Score:       score,
		RiskLevel:   riskLevel,
		Factors:     string(factorsJSON),
		LastOrderAt: lastOrderAt,
		TotalOrders: totalOrders,
		TotalSpent:  totalSpent,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	return s.churnRepo.UpsertChurnScore(ctx, cs)
}

func (s *ChurnService) RecomputeAllChurnScores(ctx context.Context) error {
	return s.churnRepo.RecomputeChurnScores(ctx)
}

func (s *ChurnService) GetChurnScore(ctx context.Context, userID uuid.UUID) (*entity.ChurnScore, error) {
	return s.churnRepo.GetChurnScoreByUserID(ctx, userID)
}

func (s *ChurnService) calculateChurnScore(lastOrderAt *time.Time, totalOrders int64, totalSpent float64) (float64, string, []string) {
	var factors []string
	now := time.Now()

	if lastOrderAt == nil {
		factors = append(factors, "no_order_history")
		return 1.0, "critical", factors
	}

	daysSinceLastOrder := now.Sub(*lastOrderAt).Hours() / 24

	if daysSinceLastOrder > 90 {
		factors = append(factors, "inactive_90_plus_days")
		return 0.9, "critical", factors
	}

	if daysSinceLastOrder > 60 {
		factors = append(factors, "inactive_60_plus_days")
		return 0.7, "high", factors
	}

	if daysSinceLastOrder > 30 {
		factors = append(factors, "inactive_30_plus_days")
		return 0.5, "medium", factors
	}

	if totalOrders == 0 {
		factors = append(factors, "no_orders")
		return 0.8, "high", factors
	}

	if totalOrders < 3 {
		factors = append(factors, "low_order_frequency")
		return 0.4, "medium", factors
	}

	if totalSpent < 100 {
		factors = append(factors, "low_lifetime_value")
		return 0.3, "low", factors
	}

	factors = append(factors, "active_customer")
	return 0.1, "low", factors
}

func (s *ChurnService) GetChurnSummary(ctx context.Context) (*model.ChurnSummary, error) {
	query := `
		SELECT 
			COUNT(CASE WHEN risk_level = 'critical' THEN 1 END) as critical_count,
			COUNT(CASE WHEN risk_level = 'high' THEN 1 END) as high_count,
			COUNT(CASE WHEN risk_level = 'medium' THEN 1 END) as medium_count,
			COUNT(CASE WHEN risk_level = 'low' THEN 1 END) as low_count,
			COALESCE(AVG(score), 0) as avg_score
		FROM churn_scores
	`

	var critical, high, medium, low int64
	var avgScore float64
	err := s.db.QueryRow(ctx, query).Scan(&critical, &high, &medium, &low, &avgScore)
	if err != nil {
		return nil, err
	}

	return &model.ChurnSummary{
		CriticalCount: critical,
		HighCount:     high,
		MediumCount:   medium,
		LowCount:      low,
		AvgScore:      avgScore,
		TotalUsers:    critical + high + medium + low,
	}, nil
}

func (s *ChurnService) ListChurnScores(ctx context.Context, page, pageSize int) ([]*entity.ChurnScore, int64, error) {
	return s.churnRepo.ListChurnScores(ctx, page, pageSize)
}
