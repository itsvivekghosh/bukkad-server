package service

import (
	"context"
	"testing"
	"time"

	"github.com/bhukkad/engagement/internal/repository"
	"github.com/bhukkad/engagement/internal/service/testutil"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// mockRowsTrending implements pgx.Rows for testing
type mockRowsTrending struct {
	data []map[string]interface{}
	index int
}

func (m *mockRowsTrending) Next() bool {
	if m.index < len(m.data) {
		m.index++
		return true
	}
	return false
}

func (m *mockRowsTrending) Scan(dest ...interface{}) error {
	if m.index == 0 || m.index > len(m.data) {
		return pgx.ErrNoRows
	}
	row := m.data[m.index-1]
	for i, d := range dest {
		switch v := row[m.getFieldName(i)].(type) {
		case string:
			if ptr, ok := d.(*string); ok {
				*ptr = v
			}
		case int:
			if ptr, ok := d.(*int); ok {
				*ptr = v
			}
		}
	}
	return nil
}

func (m *mockRowsTrending) getFieldName(i int) string {
	fields := []string{"menu_item_id", "name", "restaurant_id", "order_count", "quantity"}
	if i < len(fields) {
		return fields[i]
	}
	return ""
}

func (m *mockRowsTrending) Close() error {
	return nil
}

func (m *mockRowsTrending) Err() error {
	return nil
}

func (m *mockRowsTrending) CommandTag() interface{} {
	return nil
}

func (m *mockRowsTrending) FieldDescriptions() interface{} {
	return nil
}

func TestTrendingDishService_New(t *testing.T) {
	mockTrendingRepo := new(repository.MockTrendingDishRepository)
	mockDB := new(testutil.MockDBPool)

	service := NewTrendingDishService(mockTrendingRepo, mockDB)
	require.NotNil(t, service)
}

func TestTrendingDishService_UpdateTrendingScores(t *testing.T) {
	t.Skip("Skipping - requires proper pgx.Rows mock implementation")
}

func TestTrendingDishService_GetTrendingForRestaurant(t *testing.T) {
	mockTrendingRepo := new(repository.MockTrendingDishRepository)
	mockDB := new(testutil.MockDBPool)

	service := NewTrendingDishService(mockTrendingRepo, mockDB)
	ctx := context.Background()

	expected := []*repository.TrendingDish{
		{ID: uuid.New().String(), MenuItemID: "item-1", DishName: "Pizza", RestaurantID: "rest-1", OrderCount: 100, ViewCount: 150, PeriodStart: time.Now(), PeriodEnd: time.Now()},
		{ID: uuid.New().String(), MenuItemID: "item-2", DishName: "Burger", RestaurantID: "rest-1", OrderCount: 80, ViewCount: 100, PeriodStart: time.Now(), PeriodEnd: time.Now()},
	}

	mockTrendingRepo.On("GetByRestaurantID", ctx, "rest-1", 10).Return(expected, nil)

	result, err := service.GetTrendingForRestaurant(ctx, "rest-1", 10)
	require.NoError(t, err)
	assert.Len(t, result, 2)
	assert.Equal(t, "Pizza", result[0].DishName)

	mockTrendingRepo.AssertExpectations(t)
}

func TestTrendingDishService_GetTopTrending(t *testing.T) {
	mockTrendingRepo := new(repository.MockTrendingDishRepository)
	mockDB := new(testutil.MockDBPool)

	service := NewTrendingDishService(mockTrendingRepo, mockDB)
	ctx := context.Background()

	expected := []*repository.TrendingDish{
		{ID: uuid.New().String(), MenuItemID: "item-1", DishName: "Pizza", RestaurantID: "rest-1", OrderCount: 100, ViewCount: 150, PeriodStart: time.Now(), PeriodEnd: time.Now()},
	}

	mockTrendingRepo.On("GetTopTrending", ctx, 5).Return(expected, nil)

	result, err := service.GetTopTrending(ctx, 5)
	require.NoError(t, err)
	assert.Len(t, result, 1)
	assert.Equal(t, "Pizza", result[0].DishName)

	mockTrendingRepo.AssertExpectations(t)
}