package handler

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/bhukkad/catalog/internal/model"
	"github.com/bhukkad/platform/authz"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

// MockFeedService mocks FeedServiceInterface
type MockFeedService struct {
	mock.Mock
}

func (m *MockFeedService) GetReorderSuggestions(ctx context.Context, customerID uuid.UUID) ([]*model.MenuItem, error) {
	args := m.Called(ctx, customerID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*model.MenuItem), args.Error(1)
}

func (m *MockFeedService) GetForYou(ctx context.Context, customerID uuid.UUID) ([]*model.MenuItem, error) {
	args := m.Called(ctx, customerID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*model.MenuItem), args.Error(1)
}

func (m *MockFeedService) SurpriseMe(ctx context.Context, userID uuid.UUID) (*model.MenuItem, error) {
	args := m.Called(ctx, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.MenuItem), args.Error(1)
}

func (m *MockFeedService) GetMenuItemsByIDs(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]*model.MenuItem, error) {
	args := m.Called(ctx, ids)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(map[uuid.UUID]*model.MenuItem), args.Error(1)
}

// Compile-time check
var _ FeedServiceInterface = (*MockFeedService)(nil)

func makeFeedApp(handler *FeedHandler) *fiber.App {
	app := fiber.New()
	// Add middleware to set user_id for testing
	app.Use(func(c *fiber.Ctx) error {
		if userIDStr := c.Get("X-Test-User-ID"); userIDStr != "" {
			if id, err := uuid.Parse(userIDStr); err == nil {
				c.Locals("user_id", id)
			}
		}
		return c.Next()
	})
	recs := app.Group("/customers/me/recommendations")
	recs.Get("/reorder", handler.ReorderSuggestionsHandler)
	recs.Get("/for-you", handler.ForYouHandler)
	recs.Get("/feed-rank", handler.FeedRankHandler)
	app.Get("/customers/surprise-me", handler.SurpriseMeHandler)
	return app
}

func TestFeedHandler_Construction(t *testing.T) {
	mockAuth := new(MockAuthService)
	mockSvc := new(MockFeedService)
	handler := NewFeedHandler(mockSvc, mockAuth, nil, nil)

	assert.NotNil(t, handler)
	assert.Equal(t, mockAuth, handler.authSvc)
	assert.Equal(t, mockSvc, handler.service)
}

func TestFeedHandler_SetAuthzEngine(t *testing.T) {
	mockAuth := new(MockAuthService)
	mockAuth.On("AuthMiddleware").Return(func(c *fiber.Ctx) error { return c.Next() })
	mockAuth.On("RequireAnyRoleMiddleware", mock.Anything).Return(func(c *fiber.Ctx) error { return c.Next() })

	mockSvc := new(MockFeedService)
	handler := NewFeedHandler(mockSvc, mockAuth, nil, nil)

	engine := &authz.PolicyEngine{}
	handler.SetAuthzEngine(engine)

	assert.Equal(t, engine, handler.authzEngine)
}

func TestFeedHandler_ReorderSuggestions_WithService(t *testing.T) {
	mockAuth := new(MockAuthService)
	mockAuth.On("AuthMiddleware").Return(func(c *fiber.Ctx) error { return c.Next() })
	mockAuth.On("RequireAnyRoleMiddleware", mock.Anything).Return(func(c *fiber.Ctx) error { return c.Next() })

	mockSvc := new(MockFeedService)
	handler := NewFeedHandler(mockSvc, mockAuth, nil, nil)

	app := makeFeedApp(handler)

	userID := uuid.New()
	items := []*model.MenuItem{
		{ID: uuid.New(), Name: "Pizza", Price: decimal.NewFromFloat(10.0)},
		{ID: uuid.New(), Name: "Pasta", Price: decimal.NewFromFloat(12.0)},
	}
	mockSvc.On("GetReorderSuggestions", mock.Anything, userID).Return(items, nil)

	req := httptest.NewRequest(http.MethodGet, "/customers/me/recommendations/reorder", nil)
	req.Header.Set("Authorization", "Bearer test")
	req.Header.Set("X-Test-User-ID", userID.String())
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	mockSvc.AssertExpectations(t)
}

func TestFeedHandler_ReorderSuggestions_Unauthorized(t *testing.T) {
	mockAuth := new(MockAuthService)
	mockAuth.On("AuthMiddleware").Return(func(c *fiber.Ctx) error { return c.Next() })
	mockAuth.On("RequireAnyRoleMiddleware", mock.Anything).Return(func(c *fiber.Ctx) error { return c.Next() })

	mockSvc := new(MockFeedService)
	handler := NewFeedHandler(mockSvc, mockAuth, nil, nil)

	app := makeFeedApp(handler)

	req := httptest.NewRequest(http.MethodGet, "/customers/me/recommendations/reorder", nil)
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
}

func TestFeedHandler_ReorderSuggestions_ServiceError(t *testing.T) {
	mockAuth := new(MockAuthService)
	mockAuth.On("AuthMiddleware").Return(func(c *fiber.Ctx) error { return c.Next() })
	mockAuth.On("RequireAnyRoleMiddleware", mock.Anything).Return(func(c *fiber.Ctx) error { return c.Next() })

	mockSvc := new(MockFeedService)
	handler := NewFeedHandler(mockSvc, mockAuth, nil, nil)

	app := makeFeedApp(handler)

	userID := uuid.New()
	mockSvc.On("GetReorderSuggestions", mock.Anything, userID).Return(nil, assert.AnError)

	req := httptest.NewRequest(http.MethodGet, "/customers/me/recommendations/reorder", nil)
	req.Header.Set("X-Test-User-ID", userID.String())
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)

	mockSvc.AssertExpectations(t)
}

func TestFeedHandler_ForYou_WithService(t *testing.T) {
	mockAuth := new(MockAuthService)
	mockAuth.On("AuthMiddleware").Return(func(c *fiber.Ctx) error { return c.Next() })
	mockAuth.On("RequireAnyRoleMiddleware", mock.Anything).Return(func(c *fiber.Ctx) error { return c.Next() })

	mockSvc := new(MockFeedService)
	handler := NewFeedHandler(mockSvc, mockAuth, nil, nil)

	app := makeFeedApp(handler)

	userID := uuid.New()
	items := []*model.MenuItem{
		{ID: uuid.New(), Name: "Burger", Price: decimal.NewFromFloat(15.0)},
	}
	mockSvc.On("GetForYou", mock.Anything, userID).Return(items, nil)

	req := httptest.NewRequest(http.MethodGet, "/customers/me/recommendations/for-you", nil)
	req.Header.Set("X-Test-User-ID", userID.String())
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	mockSvc.AssertExpectations(t)
}

func TestFeedHandler_ForYou_Unauthorized(t *testing.T) {
	mockAuth := new(MockAuthService)
	mockAuth.On("AuthMiddleware").Return(func(c *fiber.Ctx) error { return c.Next() })
	mockAuth.On("RequireAnyRoleMiddleware", mock.Anything).Return(func(c *fiber.Ctx) error { return c.Next() })

	mockSvc := new(MockFeedService)
	handler := NewFeedHandler(mockSvc, mockAuth, nil, nil)

	app := makeFeedApp(handler)

	req := httptest.NewRequest(http.MethodGet, "/customers/me/recommendations/for-you", nil)
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
}

func TestFeedHandler_ForYou_ServiceError(t *testing.T) {
	mockAuth := new(MockAuthService)
	mockAuth.On("AuthMiddleware").Return(func(c *fiber.Ctx) error { return c.Next() })
	mockAuth.On("RequireAnyRoleMiddleware", mock.Anything).Return(func(c *fiber.Ctx) error { return c.Next() })

	mockSvc := new(MockFeedService)
	handler := NewFeedHandler(mockSvc, mockAuth, nil, nil)

	app := makeFeedApp(handler)

	userID := uuid.New()
	mockSvc.On("GetForYou", mock.Anything, userID).Return(nil, assert.AnError)

	req := httptest.NewRequest(http.MethodGet, "/customers/me/recommendations/for-you", nil)
	req.Header.Set("X-Test-User-ID", userID.String())
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)

	mockSvc.AssertExpectations(t)
}

func TestFeedHandler_FeedRank_WithService(t *testing.T) {
	mockAuth := new(MockAuthService)
	mockAuth.On("AuthMiddleware").Return(func(c *fiber.Ctx) error { return c.Next() })
	mockAuth.On("RequireAnyRoleMiddleware", mock.Anything).Return(func(c *fiber.Ctx) error { return c.Next() })

	mockSvc := new(MockFeedService)
	handler := NewFeedHandler(mockSvc, mockAuth, nil, nil)

	app := makeFeedApp(handler)

	userID := uuid.New()
	itemID := uuid.New()
	recommended := []*model.MenuItem{
		{ID: itemID, Name: "Ranked Item", Price: decimal.NewFromFloat(20.0)},
	}
	mockSvc.On("GetForYou", mock.Anything, userID).Return(recommended, nil)
	mockSvc.On("GetMenuItemsByIDs", mock.Anything, mock.AnythingOfType("[]uuid.UUID")).Return(
		map[uuid.UUID]*model.MenuItem{itemID: {ID: itemID, Name: "Ranked Item", Price: decimal.NewFromFloat(20.0)}}, nil)

	req := httptest.NewRequest(http.MethodGet, "/customers/me/recommendations/feed-rank?restaurantIds="+itemID.String(), nil)
	req.Header.Set("X-Test-User-ID", userID.String())
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	mockSvc.AssertExpectations(t)
}

func TestFeedHandler_FeedRank_Unauthorized(t *testing.T) {
	mockAuth := new(MockAuthService)
	mockAuth.On("AuthMiddleware").Return(func(c *fiber.Ctx) error { return c.Next() })
	mockAuth.On("RequireAnyRoleMiddleware", mock.Anything).Return(func(c *fiber.Ctx) error { return c.Next() })

	mockSvc := new(MockFeedService)
	handler := NewFeedHandler(mockSvc, mockAuth, nil, nil)

	app := makeFeedApp(handler)

	req := httptest.NewRequest(http.MethodGet, "/customers/me/recommendations/feed-rank?restaurantIds=123", nil)
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
}

func TestFeedHandler_FeedRank_InvalidParams(t *testing.T) {
	mockAuth := new(MockAuthService)
	mockAuth.On("AuthMiddleware").Return(func(c *fiber.Ctx) error { return c.Next() })
	mockAuth.On("RequireAnyRoleMiddleware", mock.Anything).Return(func(c *fiber.Ctx) error { return c.Next() })

	mockSvc := new(MockFeedService)
	handler := NewFeedHandler(mockSvc, mockAuth, nil, nil)

	app := makeFeedApp(handler)

	userID := uuid.New()

	// No restaurantIds
	req := httptest.NewRequest(http.MethodGet, "/customers/me/recommendations/feed-rank", nil)
	req.Header.Set("X-Test-User-ID", userID.String())
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)

	// Too many restaurantIds
	manyIDs := ""
	for i := 0; i < 101; i++ {
		manyIDs += uuid.New().String() + ","
	}
	req = httptest.NewRequest(http.MethodGet, "/customers/me/recommendations/feed-rank?restaurantIds="+manyIDs, nil)
	req.Header.Set("X-Test-User-ID", userID.String())
	resp, err = app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

func TestFeedHandler_SurpriseMe_WithService(t *testing.T) {
	mockAuth := new(MockAuthService)
	mockAuth.On("AuthMiddleware").Return(func(c *fiber.Ctx) error { return c.Next() })
	mockAuth.On("RequireAnyRoleMiddleware", mock.Anything).Return(func(c *fiber.Ctx) error { return c.Next() })

	mockSvc := new(MockFeedService)
	handler := NewFeedHandler(mockSvc, mockAuth, nil, nil)

	app := makeFeedApp(handler)

	userID := uuid.New()
	pick := &model.MenuItem{
		ID:           uuid.New(),
		RestaurantID: uuid.New(),
		Name:         "Surprise Item",
		Price:        decimal.NewFromFloat(25.0),
	}
	mockSvc.On("SurpriseMe", mock.Anything, userID).Return(pick, nil)

	req := httptest.NewRequest(http.MethodGet, "/customers/surprise-me?latitude=40.7128&longitude=-74.0060", nil)
	req.Header.Set("X-Test-User-ID", userID.String())
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	mockSvc.AssertExpectations(t)
}

func TestFeedHandler_SurpriseMe_Unauthorized(t *testing.T) {
	mockAuth := new(MockAuthService)
	mockAuth.On("AuthMiddleware").Return(func(c *fiber.Ctx) error { return c.Next() })
	mockAuth.On("RequireAnyRoleMiddleware", mock.Anything).Return(func(c *fiber.Ctx) error { return c.Next() })

	mockSvc := new(MockFeedService)
	handler := NewFeedHandler(mockSvc, mockAuth, nil, nil)

	app := makeFeedApp(handler)

	req := httptest.NewRequest(http.MethodGet, "/customers/surprise-me?latitude=40.7128&longitude=-74.0060", nil)
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
}

func TestFeedHandler_SurpriseMe_MissingCoords(t *testing.T) {
	mockAuth := new(MockAuthService)
	mockAuth.On("AuthMiddleware").Return(func(c *fiber.Ctx) error { return c.Next() })
	mockAuth.On("RequireAnyRoleMiddleware", mock.Anything).Return(func(c *fiber.Ctx) error { return c.Next() })

	mockSvc := new(MockFeedService)
	handler := NewFeedHandler(mockSvc, mockAuth, nil, nil)

	app := makeFeedApp(handler)

	userID := uuid.New()

	// Missing latitude
	req := httptest.NewRequest(http.MethodGet, "/customers/surprise-me?longitude=-74.0060", nil)
	req.Header.Set("X-Test-User-ID", userID.String())
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)

	// Missing longitude
	req = httptest.NewRequest(http.MethodGet, "/customers/surprise-me?latitude=40.7128", nil)
	req.Header.Set("X-Test-User-ID", userID.String())
	resp, err = app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

func TestFeedHandler_SurpriseMe_InvalidCoords(t *testing.T) {
	mockAuth := new(MockAuthService)
	mockAuth.On("AuthMiddleware").Return(func(c *fiber.Ctx) error { return c.Next() })
	mockAuth.On("RequireAnyRoleMiddleware", mock.Anything).Return(func(c *fiber.Ctx) error { return c.Next() })

	mockSvc := new(MockFeedService)
	handler := NewFeedHandler(mockSvc, mockAuth, nil, nil)

	app := makeFeedApp(handler)

	userID := uuid.New()

	// Invalid latitude
	req := httptest.NewRequest(http.MethodGet, "/customers/surprise-me?latitude=invalid&longitude=-74.0060", nil)
	req.Header.Set("X-Test-User-ID", userID.String())
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)

	// Invalid longitude
	req = httptest.NewRequest(http.MethodGet, "/customers/surprise-me?latitude=40.7128&longitude=invalid", nil)
	req.Header.Set("X-Test-User-ID", userID.String())
	resp, err = app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

func TestFeedHandler_SurpriseMe_ServiceError(t *testing.T) {
	mockAuth := new(MockAuthService)
	mockAuth.On("AuthMiddleware").Return(func(c *fiber.Ctx) error { return c.Next() })
	mockAuth.On("RequireAnyRoleMiddleware", mock.Anything).Return(func(c *fiber.Ctx) error { return c.Next() })

	mockSvc := new(MockFeedService)
	handler := NewFeedHandler(mockSvc, mockAuth, nil, nil)

	app := makeFeedApp(handler)

	userID := uuid.New()
	mockSvc.On("SurpriseMe", mock.Anything, userID).Return(nil, assert.AnError)

	req := httptest.NewRequest(http.MethodGet, "/customers/surprise-me?latitude=40.7128&longitude=-74.0060", nil)
	req.Header.Set("X-Test-User-ID", userID.String())
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)

	mockSvc.AssertExpectations(t)
}

func TestFeedHandler_SurpriseMe_NoResult(t *testing.T) {
	mockAuth := new(MockAuthService)
	mockAuth.On("AuthMiddleware").Return(func(c *fiber.Ctx) error { return c.Next() })
	mockAuth.On("RequireAnyRoleMiddleware", mock.Anything).Return(func(c *fiber.Ctx) error { return c.Next() })

	mockSvc := new(MockFeedService)
	handler := NewFeedHandler(mockSvc, mockAuth, nil, nil)

	app := makeFeedApp(handler)

	userID := uuid.New()
	mockSvc.On("SurpriseMe", mock.Anything, userID).Return((*model.MenuItem)(nil), nil)

	req := httptest.NewRequest(http.MethodGet, "/customers/surprise-me?latitude=40.7128&longitude=-74.0060", nil)
	req.Header.Set("X-Test-User-ID", userID.String())
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)

	mockSvc.AssertExpectations(t)
}

func TestFeedHandler_customerIDFromContext(t *testing.T) {
	mockAuth := new(MockAuthService)
	mockAuth.On("AuthMiddleware").Return(func(c *fiber.Ctx) error { return c.Next() })
	mockAuth.On("RequireAnyRoleMiddleware", mock.Anything).Return(func(c *fiber.Ctx) error { return c.Next() })

	mockSvc := new(MockFeedService)
	handler := NewFeedHandler(mockSvc, mockAuth, nil, nil)

	app := makeFeedApp(handler)

	// Test with string user_id
	app.Get("/test", func(c *fiber.Ctx) error {
		id, ok := customerIDFromContext(c)
		assert.True(t, ok)
		assert.NotEqual(t, uuid.Nil, id)
		return c.JSON(fiber.Map{"id": id.String()})
	})

	userID := uuid.New()
	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set("X-Test-User-ID", userID.String())
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	// Test with uuid.UUID user_id (via middleware)
	app.Get("/test2", func(c *fiber.Ctx) error {
		id, ok := customerIDFromContext(c)
		assert.True(t, ok)
		assert.NotEqual(t, uuid.Nil, id)
		return c.JSON(fiber.Map{"id": id.String()})
	})

	req = httptest.NewRequest(http.MethodGet, "/test2", nil)
	req.Header.Set("X-Test-User-ID", userID.String())
	resp, err = app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
}

func TestFeedHandler_customerIDFromContext_Invalid(t *testing.T) {
	mockAuth := new(MockAuthService)
	mockAuth.On("AuthMiddleware").Return(func(c *fiber.Ctx) error { return c.Next() })
	mockAuth.On("RequireAnyRoleMiddleware", mock.Anything).Return(func(c *fiber.Ctx) error { return c.Next() })

	mockSvc := new(MockFeedService)
	handler := NewFeedHandler(mockSvc, mockAuth, nil, nil)

	app := makeFeedApp(handler)

	// Test with invalid user_id
	app.Get("/test", func(c *fiber.Ctx) error {
		id, ok := customerIDFromContext(c)
		assert.False(t, ok)
		assert.Equal(t, uuid.Nil, id)
		return c.JSON(fiber.Map{"ok": true})
	})

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set("X-Test-User-ID", "not-a-uuid")
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
}

func TestFeedHandler_customerIDFromContext_Missing(t *testing.T) {
	mockAuth := new(MockAuthService)
	mockAuth.On("AuthMiddleware").Return(func(c *fiber.Ctx) error { return c.Next() })
	mockAuth.On("RequireAnyRoleMiddleware", mock.Anything).Return(func(c *fiber.Ctx) error { return c.Next() })

	mockSvc := new(MockFeedService)
	handler := NewFeedHandler(mockSvc, mockAuth, nil, nil)

	app := makeFeedApp(handler)

	// Test with missing user_id
	app.Get("/test", func(c *fiber.Ctx) error {
		id, ok := customerIDFromContext(c)
		assert.False(t, ok)
		assert.Equal(t, uuid.Nil, id)
		return c.JSON(fiber.Map{"ok": true})
	})

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
}

func TestFeedHandler_SplitCSV(t *testing.T) {
	tests := []struct {
		input    string
		expected []string
	}{
		{"", nil},
		{"a", []string{"a"}},
		{"a,b", []string{"a", "b"}},
		{"a,b,c", []string{"a", "b", "c"}},
		{"a,", []string{"a"}},
		{",a", []string{"a"}},
		{"a,,b", []string{"a", "b"}},
		{",", []string{}},
	}

	for _, tc := range tests {
		result := splitCSV(tc.input)
		assert.Equal(t, tc.expected, result)
	}
}

func TestFeedHandler_StartSpan(t *testing.T) {
	mockAuth := new(MockAuthService)
	mockAuth.On("AuthMiddleware").Return(func(c *fiber.Ctx) error { return c.Next() })
	mockAuth.On("RequireAnyRoleMiddleware", mock.Anything).Return(func(c *fiber.Ctx) error { return c.Next() })

	mockSvc := new(MockFeedService)
	handler := NewFeedHandler(mockSvc, mockAuth, nil, nil)

	ctx := context.Background()
	ctx, span := handler.startSpan(ctx, "TestOperation")
	assert.NotNil(t, ctx)
	assert.NotNil(t, span)
	span.End()
}

func TestFeedHandler_ConcurrentRequests(t *testing.T) {
	mockAuth := new(MockAuthService)
	mockAuth.On("AuthMiddleware").Return(func(c *fiber.Ctx) error { return c.Next() })
	mockAuth.On("RequireAnyRoleMiddleware", mock.Anything).Return(func(c *fiber.Ctx) error { return c.Next() })

	mockSvc := new(MockFeedService)
	handler := NewFeedHandler(mockSvc, mockAuth, nil, nil)

	app := makeFeedApp(handler)

	userID := uuid.New()
	items := []*model.MenuItem{{ID: uuid.New(), Name: "Item", Price: decimal.NewFromFloat(10.0)}}
	mockSvc.On("GetReorderSuggestions", mock.Anything, userID).Return(items, nil).Times(10)

	done := make(chan bool, 10)
	for i := 0; i < 10; i++ {
		go func() {
			req := httptest.NewRequest(http.MethodGet, "/customers/me/recommendations/reorder", nil)
			req.Header.Set("X-Test-User-ID", userID.String())
			resp, err := app.Test(req, -1)
			require.NoError(t, err)
			assert.Equal(t, http.StatusOK, resp.StatusCode)
			done <- true
		}()
	}

	for i := 0; i < 10; i++ {
		<-done
	}

	mockSvc.AssertExpectations(t)
}
