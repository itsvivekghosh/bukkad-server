package analytics

import (
	"context"
)

// AnalyticsService handles analytics business logic.
type AnalyticsService struct {
	repo AnalyticsRepository
}

// NewAnalyticsService creates an AnalyticsService.
func NewAnalyticsService(repo AnalyticsRepository) *AnalyticsService {
	return &AnalyticsService{repo: repo}
}

// RecordMetric records an analytics metric.
func (s *AnalyticsService) RecordMetric(ctx context.Context, metric string, value float64, date string) (*Analytics, error) {
	a := &Analytics{
		Metric: metric,
		Value:  value,
		Date:   date,
	}
	if err := s.repo.Create(ctx, a); err != nil {
		return nil, err
	}
	return a, nil
}

// GetMetric retrieves an analytics metric by ID.
func (s *AnalyticsService) GetMetric(ctx context.Context, id int64) (*Analytics, error) {
	return s.repo.GetByID(ctx, id)
}

// ListMetrics returns analytics metrics for a given metric name.
func (s *AnalyticsService) ListMetrics(ctx context.Context, metric string, offset, limit int) ([]*Analytics, error) {
	if limit > 100 {
		limit = 100
	}
	return s.repo.ListByMetric(ctx, metric, offset, limit)
}
