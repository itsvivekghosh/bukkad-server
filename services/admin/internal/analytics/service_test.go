package analytics

import (
	"context"
	"errors"
	"testing"
)

// mockAnalyticsRepository implements AnalyticsRepository for testing.
type mockAnalyticsRepository struct {
	metrics  map[int64]*Analytics
	nextID   int64
}

func newMockAnalyticsRepository() *mockAnalyticsRepository {
	return &mockAnalyticsRepository{
		metrics: make(map[int64]*Analytics),
		nextID:  1,
	}
}

func (m *mockAnalyticsRepository) Create(ctx context.Context, a *Analytics) error {
	a.ID = m.nextID
	m.nextID++
	m.metrics[a.ID] = a
	return nil
}

func (m *mockAnalyticsRepository) GetByID(ctx context.Context, id int64) (*Analytics, error) {
	a, ok := m.metrics[id]
	if !ok {
		return nil, errors.New("analytics not found")
	}
	return a, nil
}

func (m *mockAnalyticsRepository) ListByMetric(ctx context.Context, metric string, offset, limit int) ([]*Analytics, error) {
	var result []*Analytics
	count := 0
	for _, a := range m.metrics {
		if a.Metric == metric {
			if count < offset {
				count++
				continue
			}
			result = append(result, a)
			count++
			if len(result) >= limit {
				break
			}
		}
	}
	return result, nil
}

func TestAnalyticsService_RecordMetric(t *testing.T) {
	repo := newMockAnalyticsRepository()
	svc := NewAnalyticsService(repo)

	m, err := svc.RecordMetric(context.Background(), "daily_orders", 150.0, "2026-01-15")
	if err != nil {
		t.Fatalf("record failed: %v", err)
	}
	if m.ID == 0 {
		t.Fatal("expected non-zero ID")
	}
	if m.Metric != "daily_orders" {
		t.Fatalf("expected 'daily_orders', got %s", m.Metric)
	}
}

func TestAnalyticsService_ListMetrics(t *testing.T) {
	repo := newMockAnalyticsRepository()
	svc := NewAnalyticsService(repo)

	for i := 0; i < 5; i++ {
		_, err := svc.RecordMetric(context.Background(), "daily_orders", float64(i*10), "2026-01-15")
		if err != nil {
			t.Fatalf("record failed: %v", err)
		}
	}

	metrics, err := svc.ListMetrics(context.Background(), "daily_orders", 0, 3)
	if err != nil {
		t.Fatalf("list failed: %v", err)
	}
	if len(metrics) != 3 {
		t.Fatalf("expected 3 metrics, got %d", len(metrics))
	}
}
