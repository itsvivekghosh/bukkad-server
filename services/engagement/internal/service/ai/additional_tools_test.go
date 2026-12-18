package ai

import (
	"context"
	"testing"

	"github.com/bhukkad/engagement/internal/repository"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

// MockCatalogService for testing
type MockCatalogService struct {
	mock.Mock
}

func (m *MockCatalogService) GetMenuItem(ctx context.Context, menuItemID string) (interface{}, error) {
	args := m.Called(ctx, menuItemID)
	return args.Get(0), args.Error(1)
}

func (m *MockCatalogService) SearchMenuItems(ctx context.Context, query string, limit int) (interface{}, error) {
	args := m.Called(ctx, query, limit)
	return args.Get(0), args.Error(1)
}

func (m *MockCatalogService) SearchRestaurants(ctx context.Context, query string) (interface{}, error) {
	args := m.Called(ctx, query)
	return args.Get(0), args.Error(1)
}

func TestMenuLookupTool_New(t *testing.T) {
	mockCatalog := new(MockCatalogService)
	tool := NewMenuLookupTool(mockCatalog)
	require.NotNil(t, tool)
	assert.Equal(t, "menu_lookup", tool.Name())
}

func TestMenuLookupTool_Description(t *testing.T) {
	mockCatalog := new(MockCatalogService)
	tool := NewMenuLookupTool(mockCatalog)
	desc := tool.Description()
	assert.NotEmpty(t, desc)
}

func TestMenuLookupTool_Parameters(t *testing.T) {
	mockCatalog := new(MockCatalogService)
	tool := NewMenuLookupTool(mockCatalog)
	params := tool.Parameters()
	assert.NotNil(t, params)
	assert.Contains(t, params, "properties")
}

func TestMenuLookupTool_Execute_ByID(t *testing.T) {
	mockCatalog := new(MockCatalogService)
	tool := NewMenuLookupTool(mockCatalog)
	ctx := context.Background()

	expectedItem := map[string]interface{}{"id": "item-1", "name": "Pizza", "price": 12.99}
	mockCatalog.On("GetMenuItem", ctx, "item-1").Return(expectedItem, nil)

	result, err := tool.Execute(ctx, map[string]interface{}{"menu_item_id": "item-1"})
	require.NoError(t, err)
	assert.Equal(t, expectedItem, result)

	mockCatalog.AssertExpectations(t)
}

func TestMenuLookupTool_Execute_Search(t *testing.T) {
	mockCatalog := new(MockCatalogService)
	tool := NewMenuLookupTool(mockCatalog)
	ctx := context.Background()

	expectedItems := []map[string]interface{}{
		{"id": "item-1", "name": "Pizza", "price": 12.99},
		{"id": "item-2", "name": "Pasta", "price": 10.99},
	}
	mockCatalog.On("SearchMenuItems", ctx, "pizza", 10).Return(expectedItems, nil)

	result, err := tool.Execute(ctx, map[string]interface{}{"query": "pizza", "limit": 10})
	require.NoError(t, err)
	assert.Equal(t, expectedItems, result)

	mockCatalog.AssertExpectations(t)
}

func TestMenuLookupTool_Execute_MissingParams(t *testing.T) {
	mockCatalog := new(MockCatalogService)
	tool := NewMenuLookupTool(mockCatalog)
	ctx := context.Background()

	_, err := tool.Execute(ctx, map[string]interface{}{})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "menu_item_id or query is required")
}

func TestMenuLookupTool_Execute_NoCatalog(t *testing.T) {
	tool := NewMenuLookupTool(nil)
	ctx := context.Background()

	_, err := tool.Execute(ctx, map[string]interface{}{"menu_item_id": "item-1"})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "catalog service not configured")
}

func TestRestaurantSearchTool_New(t *testing.T) {
	mockCatalog := new(MockCatalogService)
	tool := NewRestaurantSearchTool(mockCatalog)
	require.NotNil(t, tool)
	assert.Equal(t, "restaurant_search", tool.Name())
}

func TestRestaurantSearchTool_Execute(t *testing.T) {
	mockCatalog := new(MockCatalogService)
	tool := NewRestaurantSearchTool(mockCatalog)
	ctx := context.Background()

	expectedRestaurants := []map[string]interface{}{
		{"id": "rest-1", "name": "Pizza Palace", "cuisine": "Italian"},
	}
	mockCatalog.On("SearchRestaurants", ctx, "pizza").Return(expectedRestaurants, nil)

	result, err := tool.Execute(ctx, map[string]interface{}{"query": "pizza"})
	require.NoError(t, err)
	assert.Equal(t, expectedRestaurants, result)

	mockCatalog.AssertExpectations(t)
}

func TestRestaurantSearchTool_Execute_MissingQuery(t *testing.T) {
	mockCatalog := new(MockCatalogService)
	tool := NewRestaurantSearchTool(mockCatalog)
	ctx := context.Background()

	_, err := tool.Execute(ctx, map[string]interface{}{})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "query is required")
}

func TestLoyaltyCheckerTool_New(t *testing.T) {
	mockLoyalty := new(MockLoyaltyService)
	tool := NewLoyaltyCheckerTool(mockLoyalty)
	require.NotNil(t, tool)
	assert.Equal(t, "loyalty_checker", tool.Name())
}

type MockLoyaltyService struct {
	mock.Mock
}

func (m *MockLoyaltyService) GetLoyaltyPoints(ctx context.Context, userID string) (int, error) {
	args := m.Called(ctx, userID)
	return args.Int(0), args.Error(1)
}

func TestLoyaltyCheckerTool_Execute(t *testing.T) {
	mockLoyalty := new(MockLoyaltyService)
	tool := NewLoyaltyCheckerTool(mockLoyalty)
	ctx := context.Background()

	mockLoyalty.On("GetLoyaltyPoints", ctx, "user-123").Return(500, nil)

	result, err := tool.Execute(ctx, map[string]interface{}{"user_id": "user-123"})
	require.NoError(t, err)

	resultMap := result.(map[string]interface{})
	assert.Equal(t, "user-123", resultMap["user_id"])
	assert.Equal(t, 500, resultMap["points"])

	mockLoyalty.AssertExpectations(t)
}

func TestLoyaltyCheckerTool_Execute_MissingUserID(t *testing.T) {
	mockLoyalty := new(MockLoyaltyService)
	tool := NewLoyaltyCheckerTool(mockLoyalty)
	ctx := context.Background()

	_, err := tool.Execute(ctx, map[string]interface{}{})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "user_id is required")
}

func TestFraudCheckerTool_New(t *testing.T) {
	mockFraud := new(MockFraudService)
	tool := NewFraudCheckerTool(mockFraud)
	require.NotNil(t, tool)
	assert.Equal(t, "fraud_checker", tool.Name())
}

type MockFraudService struct {
	mock.Mock
}

func (m *MockFraudService) GetFraudStats(ctx context.Context) (map[string]interface{}, error) {
	args := m.Called(ctx)
	return args.Get(0).(map[string]interface{}), args.Error(1)
}

func (m *MockFraudService) GetFraudCases(ctx context.Context, userID string) ([]*repository.FraudCase, error) {
	args := m.Called(ctx, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*repository.FraudCase), args.Error(1)
}

func TestFraudCheckerTool_Execute_Stats(t *testing.T) {
	mockFraud := new(MockFraudService)
	tool := NewFraudCheckerTool(mockFraud)
	ctx := context.Background()

	expectedStats := map[string]interface{}{"total": 10, "pending": 3}
	mockFraud.On("GetFraudStats", ctx).Return(expectedStats, nil)

	result, err := tool.Execute(ctx, map[string]interface{}{})
	require.NoError(t, err)
	assert.Equal(t, expectedStats, result)

	mockFraud.AssertExpectations(t)
}

func TestFraudCheckerTool_Execute_UserCases(t *testing.T) {
	mockFraud := new(MockFraudService)
	tool := NewFraudCheckerTool(mockFraud)
	ctx := context.Background()

	expectedCases := []*repository.FraudCase{
		{ID: "case-1", UserID: "user-123", Score: 0.8},
	}
	mockFraud.On("GetFraudCases", ctx, "user-123").Return(expectedCases, nil)

	result, err := tool.Execute(ctx, map[string]interface{}{"user_id": "user-123"})
	require.NoError(t, err)

	resultMap := result.(map[string]interface{})
	assert.Equal(t, "user-123", resultMap["user_id"])
	cases := resultMap["cases"].([]*repository.FraudCase)
	assert.Len(t, cases, 1)
	assert.Equal(t, 1, resultMap["count"])

	mockFraud.AssertExpectations(t)
}

func TestDeliveryTrackerTool_New(t *testing.T) {
	mockDelivery := new(MockDeliveryService)
	tool := NewDeliveryTrackerTool(mockDelivery)
	require.NotNil(t, tool)
	assert.Equal(t, "delivery_tracker", tool.Name())
}

type MockDeliveryService struct {
	mock.Mock
}

func (m *MockDeliveryService) GetDeliveryTruth(ctx context.Context, orderID string) (interface{}, error) {
	args := m.Called(ctx, orderID)
	return args.Get(0), args.Error(1)
}

func TestDeliveryTrackerTool_Execute(t *testing.T) {
	mockDelivery := new(MockDeliveryService)
	tool := NewDeliveryTrackerTool(mockDelivery)
	ctx := context.Background()

	expectedStatus := map[string]interface{}{"order_id": "order-1", "status": "DELIVERED"}
	mockDelivery.On("GetDeliveryTruth", ctx, "order-1").Return(expectedStatus, nil)

	result, err := tool.Execute(ctx, map[string]interface{}{"order_id": "order-1"})
	require.NoError(t, err)
	assert.Equal(t, expectedStatus, result)

	mockDelivery.AssertExpectations(t)
}

func TestPromotionValidatorTool_New(t *testing.T) {
	mockPromo := new(MockPromotionService)
	tool := NewPromotionValidatorTool(mockPromo)
	require.NotNil(t, tool)
	assert.Equal(t, "promotion_validator", tool.Name())
}

type MockPromotionService struct {
	mock.Mock
}

func (m *MockPromotionService) ValidateCoupon(ctx context.Context, code string, subtotal float64) (interface{}, error) {
	args := m.Called(ctx, code, subtotal)
	return args.Get(0), args.Error(1)
}

func TestPromotionValidatorTool_Execute(t *testing.T) {
	mockPromo := new(MockPromotionService)
	tool := NewPromotionValidatorTool(mockPromo)
	ctx := context.Background()

	expectedResult := map[string]interface{}{"valid": true, "discount": 10.0}
	mockPromo.On("ValidateCoupon", ctx, "SAVE10", 50.0).Return(expectedResult, nil)

	result, err := tool.Execute(ctx, map[string]interface{}{"code": "SAVE10", "subtotal": 50.0})
	require.NoError(t, err)
	assert.Equal(t, expectedResult, result)

	mockPromo.AssertExpectations(t)
}

func TestSurveyGeneratorTool_New(t *testing.T) {
	tool := NewSurveyGeneratorTool()
	require.NotNil(t, tool)
	assert.Equal(t, "survey_generator", tool.Name())
}

func TestSurveyGeneratorTool_Execute_Default(t *testing.T) {
	tool := NewSurveyGeneratorTool()
	ctx := context.Background()

	result, err := tool.Execute(ctx, map[string]interface{}{})
	require.NoError(t, err)

	resultMap := result.(map[string]interface{})
	assert.Equal(t, "general", resultMap["topic"])
	questions := resultMap["questions"].([]map[string]interface{})
	assert.Len(t, questions, 5)
}

func TestSurveyGeneratorTool_Execute_FoodQuality(t *testing.T) {
	tool := NewSurveyGeneratorTool()
	ctx := context.Background()

	result, err := tool.Execute(ctx, map[string]interface{}{"topic": "food_quality", "questions_count": 3})
	require.NoError(t, err)

	resultMap := result.(map[string]interface{})
	assert.Equal(t, "food_quality", resultMap["topic"])
	questions := resultMap["questions"].([]map[string]interface{})
	assert.Len(t, questions, 3)
}

func TestSurveyGeneratorTool_Execute_Delivery(t *testing.T) {
	tool := NewSurveyGeneratorTool()
	ctx := context.Background()

	result, err := tool.Execute(ctx, map[string]interface{}{"topic": "delivery"})
	require.NoError(t, err)

	resultMap := result.(map[string]interface{})
	assert.Equal(t, "delivery", resultMap["topic"])
	questions := resultMap["questions"].([]map[string]interface{})
	assert.Len(t, questions, 5)
}

func TestSurveyGeneratorTool_Execute_Service(t *testing.T) {
	tool := NewSurveyGeneratorTool()
	ctx := context.Background()

	result, err := tool.Execute(ctx, map[string]interface{}{"topic": "service"})
	require.NoError(t, err)

	resultMap := result.(map[string]interface{})
	assert.Equal(t, "service", resultMap["topic"])
	questions := resultMap["questions"].([]map[string]interface{})
	assert.Len(t, questions, 5)
}

func TestSurveyGeneratorTool_Execute_MaxQuestions(t *testing.T) {
	tool := NewSurveyGeneratorTool()
	ctx := context.Background()

	// Request more questions than available
	result, err := tool.Execute(ctx, map[string]interface{}{"topic": "food_quality", "questions_count": 100})
	require.NoError(t, err)

	resultMap := result.(map[string]interface{})
	// Should be capped at available questions (5 for food_quality)
	questions := resultMap["questions"].([]map[string]interface{})
	assert.LessOrEqual(t, len(questions), 5)
}