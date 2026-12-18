//go:build ignore

package service

import (
	"context"
	"errors"
	"testing"

	"github.com/bhukkad/engagement/internal/repository"
	"github.com/bhukkad/engagement/internal/service/testutil"
	"github.com/google/uuid"
	"github.com/jackc/pgconn"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

// MockFraudRepository for testing
type MockFraudRepository struct {
	mock.Mock
}

func (m *MockFraudRepository) Create(ctx context.Context, fc *repository.FraudCase) error {
	args := m.Called(ctx, fc)
	return args.Error(0)
}

func (m *MockFraudRepository) GetByID(ctx context.Context, id string) (*repository.FraudCase, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*repository.FraudCase), args.Error(1)
}

func (m *MockFraudRepository) Update(ctx context.Context, fc *repository.FraudCase) error {
	args := m.Called(ctx, fc)
	return args.Error(0)
}

func (m *MockFraudRepository) ListByUser(ctx context.Context, userID string) ([]*repository.FraudCase, error) {
	args := m.Called(ctx, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*repository.FraudCase), args.Error(1)
}

func (m *MockFraudRepository) ListAll(ctx context.Context, limit int) ([]*repository.FraudCase, error) {
	args := m.Called(ctx, limit)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*repository.FraudCase), args.Error(1)
}

func (m *MockFraudRepository) ListByStatus(ctx context.Context, status string) ([]*repository.FraudCase, error) {
	args := m.Called(ctx, status)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*repository.FraudCase), args.Error(1)
}

// MockDBPool for testing
type MockDBPool struct {
	mock.Mock
}

func (m *MockDBPool) QueryRow(ctx context.Context, query string, args ...interface{}) pgx.Row {
	mockArgs := m.Called(ctx, query, args)
	return mockArgs.Get(0).(pgx.Row)
}

func (m *MockDBPool) Query(ctx context.Context, query string, args ...interface{}) (pgx.Rows, error) {
	mockArgs := m.Called(ctx, query, args)
	if mockArgs.Get(0) == nil {
		return nil, mockArgs.Error(1)
	}
	return mockArgs.Get(0).(pgx.Rows), mockArgs.Error(1)
}

func (m *MockDBPool) Exec(ctx context.Context, query string, args ...interface{}) (pgconn.CommandTag, error) {
	mockArgs := m.Called(ctx, query, args)
	if mockArgs.Get(0) == nil {
		return nil, mockArgs.Error(1)
	}
	return mockArgs.Get(0).(pgconn.CommandTag), mockArgs.Error(1)
}

func TestFraudScoringEngine_New(t *testing.T) {
	mockFraudRepo := new(MockFraudRepository)
	mockDB := new(testutil.MockDBPool)

	engine := NewFraudScoringEngine(mockFraudRepo, mockDB)
	require.NotNil(t, engine)
}

func TestFraudScoringEngine_ScoreOrder_LowRisk(t *testing.T) {
	mockFraudRepo := new(MockFraudRepository)
	mockDB := new(testutil.MockDBPool)

	engine := NewFraudScoringEngine(mockFraudRepo, mockDB)
	ctx := context.Background()

	// Mock all database queries to return low counts
	mockDB.On("QueryRow", ctx, mock.Anything, "user-123").Return(&mockRow{err: pgx.ErrNoRows})
	mockDB.On("QueryRow", ctx, mock.Anything, "user-123").Return(&mockRow{err: pgx.ErrNoRows})
	mockDB.On("QueryRow", ctx, mock.Anything, "user-123").Return(&mockRow{err: pgx.ErrNoRows})
	mockDB.On("QueryRow", ctx, mock.Anything, "user-123").Return(&mockRow{err: pgx.ErrNoRows})
	mockDB.On("QueryRow", ctx, mock.Anything, "user-123").Return(&mockRow{err: pgx.ErrNoRows})
	mockDB.On("QueryRow", ctx, mock.Anything, "user-123").Return(&mockRow{err: pgx.ErrNoRows})

	mockFraudRepo.On("Create", ctx, mock.Anything).Return(nil).Times(0)

	result, err := engine.ScoreOrder(ctx, "user-123", "order-123", 500)
	require.NoError(t, err)
	assert.Equal(t, "ALLOW", result.Action)
	assert.Equal(t, "NONE", result.Severity)
	assert.Equal(t, 0.0, result.Score)

	mockFraudRepo.AssertExpectations(t)
}

func TestFraudScoringEngine_ScoreOrder_HighFrequency(t *testing.T) {
	mockFraudRepo := new(MockFraudRepository)
	mockDB := new(testutil.MockDBPool)

	engine := NewFraudScoringEngine(mockFraudRepo, mockDB)
	ctx := context.Background()

	// Mock high frequency orders (5 orders in last hour)
	mockDB.On("QueryRow", ctx, mock.MatchedBy(func(q string) bool {
		return contains(q, "orders") && contains(q, "1 hour")
	}), "user-123").Return(&mockRow{intVal: 5})
	// Other signals return no rows
	mockDB.On("QueryRow", ctx, mock.Anything, "user-123").Return(&mockRow{err: pgx.ErrNoRows}).Times(5)

	mockFraudRepo.On("Create", ctx, mock.Anything).Return(nil).Times(0) // Score < 0.5

	result, err := engine.ScoreOrder(ctx, "user-123", "order-123", 500)
	require.NoError(t, err)
	// 5 orders = (5-2)*0.15 = 0.45 score
	assert.Equal(t, "ALLOW", result.Action)
	assert.Equal(t, "LOW", result.Severity)
	assert.InDelta(t, 0.45, result.Score, 0.01)

	mockFraudRepo.AssertExpectations(t)
}

func TestFraudScoringEngine_ScoreOrder_CreatesFraudCase(t *testing.T) {
	mockFraudRepo := new(MockFraudRepository)
	mockDB := new(testutil.MockDBPool)

	engine := NewFraudScoringEngine(mockFraudRepo, mockDB)
	ctx := context.Background()

	// Mock high frequency orders (10 orders in last hour) -> score 1.0 (capped)
	mockDB.On("QueryRow", ctx, mock.MatchedBy(func(q string) bool {
		return contains(q, "orders") && contains(q, "1 hour")
	}), "user-123").Return(&mockRow{intVal: 10})
	// Other signals return no rows
	mockDB.On("QueryRow", ctx, mock.Anything, "user-123").Return(&mockRow{err: pgx.ErrNoRows}).Times(5)

	mockFraudRepo.On("Create", ctx, mock.MatchedBy(func(fc *repository.FraudCase) bool {
		return fc.Score >= 0.5
	})).Return(nil)

	result, err := engine.ScoreOrder(ctx, "user-123", "order-123", 500)
	require.NoError(t, err)
	assert.Equal(t, "REVIEW", result.Action) // Score 0.5 -> REVIEW
	assert.Equal(t, "HIGH", result.Severity)

	mockFraudRepo.AssertExpectations(t)
}

func TestFraudScoringEngine_CalculateSeverity(t *testing.T) {
	mockFraudRepo := new(MockFraudRepository)
	mockDB := new(testutil.MockDBPool)

	engine := NewFraudScoringEngine(mockFraudRepo, mockDB)

	tests := []struct {
		score     float64
		expected  string
	}{
		{0.9, "CRITICAL"},
		{0.7, "HIGH"},
		{0.5, "MEDIUM"},
		{0.3, "LOW"},
		{0.1, "NONE"},
	}

	for _, tc := range tests {
		severity := engine.calculateSeverity(tc.score)
		assert.Equal(t, tc.expected, severity, "score: %f", tc.score)
	}
}

func TestFraudScoringEngine_DetermineAction(t *testing.T) {
	mockFraudRepo := new(MockFraudRepository)
	mockDB := new(testutil.MockDBPool)

	engine := NewFraudScoringEngine(mockFraudRepo, mockDB)

	tests := []struct {
		score    float64
		severity string
		expected string
	}{
		{0.9, "CRITICAL", "BLOCK"},
		{0.7, "HIGH", "REVIEW"},
		{0.5, "HIGH", "REVIEW"},
		{0.4, "MEDIUM", "ALLOW"},
		{0.1, "LOW", "ALLOW"},
	}

	for _, tc := range tests {
		action := engine.determineAction(tc.score, tc.severity)
		assert.Equal(t, tc.expected, action, "score: %f, severity: %s", tc.score, tc.severity)
	}
}

func TestFraudScoringEngine_GetFraudTrends(t *testing.T) {
	mockFraudRepo := new(MockFraudRepository)
	mockDB := new(testutil.MockDBPool)

	engine := NewFraudScoringEngine(mockFraudRepo, mockDB)
	ctx := context.Background()

	mockDB.On("QueryRow", ctx, mock.Anything, 7).Return(&mockRow{intVal: 10})
	mockDB.On("Query", ctx, mock.Anything, 7).Return(&mockRows{
		data: []map[string]interface{}{
			{"type": "HIGH_FREQUENCY", "count": 5},
			{"type": "DEVICE_SHARING", "count": 3},
		},
	})
	mockDB.On("Query", ctx, mock.Anything, 7).Return(&mockRows{
		data: []map[string]interface{}{
			{"severity": "HIGH", "count": 4},
			{"severity": "MEDIUM", "count": 6},
		},
	})

	trends, err := engine.GetFraudTrends(ctx, 7)
	require.NoError(t, err)
	assert.Equal(t, float64(10), trends["total_cases"])
	assert.Equal(t, 7, trends["period_days"])

	byType := trends["by_type"].(map[string]int)
	assert.Equal(t, 5, byType["HIGH_FREQUENCY"])
	assert.Equal(t, 3, byType["DEVICE_SHARING"])

	bySeverity := trends["by_severity"].(map[string]int)
	assert.Equal(t, 4, bySeverity["HIGH"])
	assert.Equal(t, 6, bySeverity["MEDIUM"])
}

type mockRow struct {
	intVal int
	err    error
}

func (m *mockRow) Scan(dest ...interface{}) error {
	if m.err != nil {
		return m.err
	}
	if len(dest) > 0 {
		if intPtr, ok := dest[0].(*int); ok {
			*intPtr = m.intVal
		}
	}
	return nil
}

type mockRows struct {
	data []map[string]interface{}
	idx  int
	err  error
}

func (m *mockRows) Next() bool {
	if m.idx < len(m.data) {
		m.idx++
		return true
	}
	return false
}

func (m *mockRows) Scan(dest ...interface{}) error {
	if m.err != nil {
		return m.err
	}
	if m.idx > 0 && m.idx <= len(m.data) {
		row := m.data[m.idx-1]
		for i, d := range dest {
			if strPtr, ok := d.(*string); ok {
				if val, ok := row[i].(string); ok {
					*strPtr = val
				}
			} else if intPtr, ok := d.(*int); ok {
				if val, ok := row[i].(int); ok {
					*intPtr = val
				}
			}
		}
	}
	return nil
}

func (m *mockRows) Close() error { return nil }
func (m *mockRows) Err() error   { return m.err }

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > len(substr) && (s[:len(substr)] == substr || s[len(s)-len(substr):] == substr || containsInternal(s, substr)))
}

func containsInternal(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}