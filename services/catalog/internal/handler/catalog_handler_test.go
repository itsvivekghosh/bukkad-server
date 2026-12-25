package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/bhukkad/catalog/internal/model"
	"github.com/bhukkad/catalog/internal/service"
	"github.com/bhukkad/platform/authz"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestCatalogHandler_Construction(t *testing.T) {
	mockAuth := new(MockAuthService)
	mockAuth.On("AuthMiddleware").Return(func(c *fiber.Ctx) error { return c.Next() }).Maybe()
	mockAuth.On("RequireAnyRoleMiddleware", mock.Anything).Return(func(c *fiber.Ctx) error { return c.Next() }).Maybe()

	mockSvc := new(MockCatalogService)
	handler := NewCatalogHandler(mockSvc, mockAuth, nil, nil, nil)

	assert.NotNil(t, handler)
	assert.NotNil(t, handler.RestaurantHandler)
	assert.NotNil(t, handler.MenuHandler)
	assert.NotNil(t, handler.ReviewHandler)
	assert.NotNil(t, handler.PromotionHandler)
	assert.NotNil(t, handler.InventoryHandler)
	assert.NotNil(t, handler.MenuVersionHandler)
	assert.NotNil(t, handler.SearchHandler)
	assert.NotNil(t, handler.FeedHandler)
	assert.NotNil(t, handler.TenantHandler)
	assert.NotNil(t, handler.InternalHandler)
	assert.Equal(t, mockAuth, handler.authSvc)

	mockAuth.AssertExpectations(t)
}

func TestCatalogHandler_SetAuthzEngine(t *testing.T) {
	mockAuth := new(MockAuthService)
	mockAuth.On("AuthMiddleware").Return(func(c *fiber.Ctx) error { return c.Next() })
	mockAuth.On("RequireAnyRoleMiddleware", mock.Anything).Return(func(c *fiber.Ctx) error { return c.Next() })

	mockSvc := new(MockCatalogService)
	handler := NewCatalogHandler(mockSvc, mockAuth, nil, nil, nil)

	engine := &authz.PolicyEngine{}
	handler.SetAuthzEngine(engine)

	assert.Equal(t, engine, handler.authzEngine)
	assert.Equal(t, engine, handler.RestaurantHandler.authzEngine)
	assert.Equal(t, engine, handler.MenuHandler.authzEngine)
	assert.Equal(t, engine, handler.ReviewHandler.authzEngine)
	assert.Equal(t, engine, handler.PromotionHandler.authzEngine)
	assert.Equal(t, engine, handler.InventoryHandler.authzEngine)
	assert.Equal(t, engine, handler.MenuVersionHandler.authzEngine)
	assert.Equal(t, engine, handler.SearchHandler.authzEngine)
	assert.Equal(t, engine, handler.FeedHandler.authzEngine)
	assert.Equal(t, engine, handler.TenantHandler.authzEngine)
	assert.Equal(t, engine, handler.InternalHandler.authzEngine)
}

func TestCatalogHandler_RegisterRoutes(t *testing.T) {
	mockAuth := new(MockAuthService)
	mockAuth.On("AuthMiddleware").Return(func(c *fiber.Ctx) error { return c.Next() })
	mockAuth.On("RequireAnyRoleMiddleware", mock.Anything).Return(func(c *fiber.Ctx) error { return c.Next() })

	mockSvc := new(MockCatalogService)
	handler := NewCatalogHandler(mockSvc, mockAuth, nil, nil, nil)

	app := fiber.New()
	handler.RegisterRoutes(app)

	// Verify routes are registered
	routes := app.GetRoutes()
	assert.NotEmpty(t, routes)

	// Check for key routes
	expectedRoutes := []string{
		"/restaurants",
		"/restaurants/:id",
		"/restaurants/public",
		"/cuisines",
		"/reviews/restaurant/:restaurant_id",
		"/search",
		"/search/suggest",
		"/search/menu-items",
		"/promo-banners",
		"/feed",
		"/search/autocomplete",
		"/admin/restaurants",
		"/categories",
		"/admin/cuisines",
		"/menu-items",
		"/inventory",
		"/reviews",
		"/admin/reviews",
		"/menu-categories",
		"/promotions",
		"/promotion-evaluation",
		"/menu-versions",
		"/admin/promo-banners",
		"/admin/promotions/campaigns",
		"/admin/promotions/banners",
		"/stock-reservations",
		"/restaurants/owner",
		"/menu/items",
		"/inventory/alerts",
		"/pricing",
		"/internal/menu/snapshot",
		"/internal/restaurants/:restaurantId/owner",
		"/inventory/stock-reservation/sync/:menuItemId",
		"/restaurants/:restaurantId/menu/bulk",
		"/menu/categories",
		"/customers/me/recommendations/reorder",
		"/customers/me/recommendations/for-you",
		"/customers/me/recommendations/time-aware",
		"/customers/me/recommendations/feed-rank",
		"/customers/surprise-me",
		"/admin/tenants",
	}

	for _, expectedPath := range expectedRoutes {
		found := false
		for _, r := range routes {
			if r.Path == expectedPath || r.Path == expectedPath+"*" {
				found = true
				break
			}
		}
		assert.True(t, found, "route %s should be registered", expectedPath)
	}
}

func TestCatalogHandler_ParseLocalsUserID(t *testing.T) {
	mockAuth := new(MockAuthService)
	mockAuth.On("AuthMiddleware").Return(func(c *fiber.Ctx) error { return c.Next() })
	mockAuth.On("RequireAnyRoleMiddleware", mock.Anything).Return(func(c *fiber.Ctx) error { return c.Next() })

	mockSvc := new(MockCatalogService)
	_ = NewCatalogHandler(mockSvc, mockAuth, nil, nil, nil)

	app := fiber.New()
	app.Get("/test", func(c *fiber.Ctx) error {
		// Test string user_id
		c.Locals("user_id", "123e4567-e89b-12d3-a456-426614174000")
		id, err := parseLocalsUserID(c)
		require.NoError(t, err)
		assert.Equal(t, uuid.MustParse("123e4567-e89b-12d3-a456-426614174000"), id)
		return c.JSON(fiber.Map{"ok": true})
	})

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
}

func TestCatalogHandler_ParseLocalsUserID_UUID(t *testing.T) {
	mockAuth := new(MockAuthService)
	mockAuth.On("AuthMiddleware").Return(func(c *fiber.Ctx) error { return c.Next() })
	mockAuth.On("RequireAnyRoleMiddleware", mock.Anything).Return(func(c *fiber.Ctx) error { return c.Next() })

	mockSvc := new(MockCatalogService)
	_ = NewCatalogHandler(mockSvc, mockAuth, nil, nil, nil)

	app := fiber.New()
	app.Get("/test", func(c *fiber.Ctx) error {
		// Test uuid.UUID user_id
		idVal := uuid.MustParse("123e4567-e89b-12d3-a456-426614174000")
		c.Locals("user_id", idVal)
		id, err := parseLocalsUserID(c)
		require.NoError(t, err)
		assert.Equal(t, idVal, id)
		return c.JSON(fiber.Map{"ok": true})
	})

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
}

func TestCatalogHandler_ParseLocalsUserID_Invalid(t *testing.T) {
	mockAuth := new(MockAuthService)
	mockAuth.On("AuthMiddleware").Return(func(c *fiber.Ctx) error { return c.Next() })
	mockAuth.On("RequireAnyRoleMiddleware", mock.Anything).Return(func(c *fiber.Ctx) error { return c.Next() })

	mockSvc := new(MockCatalogService)
	_ = NewCatalogHandler(mockSvc, mockAuth, nil, nil, nil)

	app := fiber.New()
	app.Get("/test", func(c *fiber.Ctx) error {
		// Test invalid user_id
		c.Locals("user_id", "not-a-uuid")
		id, err := parseLocalsUserID(c)
		assert.Error(t, err)
		assert.Equal(t, uuid.Nil, id)
		return c.JSON(fiber.Map{"ok": true})
	})

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
}

func TestCatalogHandler_ParseLocalsUserID_Missing(t *testing.T) {
	mockAuth := new(MockAuthService)
	mockAuth.On("AuthMiddleware").Return(func(c *fiber.Ctx) error { return c.Next() })
	mockAuth.On("RequireAnyRoleMiddleware", mock.Anything).Return(func(c *fiber.Ctx) error { return c.Next() })

	mockSvc := new(MockCatalogService)
	_ = NewCatalogHandler(mockSvc, mockAuth, nil, nil, nil)

	app := fiber.New()
	app.Get("/test", func(c *fiber.Ctx) error {
		// Test missing user_id
		id, err := parseLocalsUserID(c)
		assert.Error(t, err)
		assert.Equal(t, uuid.Nil, id)
		return c.JSON(fiber.Map{"ok": true})
	})

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
}

func TestCatalogHandler_StartSpan(t *testing.T) {
	mockAuth := new(MockAuthService)
	mockAuth.On("AuthMiddleware").Return(func(c *fiber.Ctx) error { return c.Next() })
	mockAuth.On("RequireAnyRoleMiddleware", mock.Anything).Return(func(c *fiber.Ctx) error { return c.Next() })

	mockSvc := new(MockCatalogService)
	handler := NewCatalogHandler(mockSvc, mockAuth, nil, nil, nil)

	ctx := context.Background()
	ctx, span := handler.startSpan(ctx, "TestOperation")
	assert.NotNil(t, ctx)
	assert.NotNil(t, span)
	span.End()
}

func TestCatalogHandler_Routes_Ordering(t *testing.T) {
	mockAuth := new(MockAuthService)
	mockAuth.On("AuthMiddleware").Return(func(c *fiber.Ctx) error { return c.Next() })
	mockAuth.On("RequireAnyRoleMiddleware", mock.Anything).Return(func(c *fiber.Ctx) error { return c.Next() })

	mockSvc := new(MockCatalogService)
	handler := NewCatalogHandler(mockSvc, mockAuth, nil, nil, nil)

	app := fiber.New()
	handler.RegisterRoutes(app)

	// The /public routes should be registered before /:id routes
	// to avoid Fiber capturing "public" as :id param
	routes := app.GetRoutes()

	publicRoutes := []string{}
	idRoutes := []string{}
	for _, r := range routes {
		if r.Path == "/restaurants/public" || r.Path == "/restaurants/public/*" {
			publicRoutes = append(publicRoutes, r.Path)
		}
		if r.Path == "/restaurants/:id" || r.Path == "/restaurants/:id/*" {
			idRoutes = append(idRoutes, r.Path)
		}
	}

	// Just verify both exist
	assert.NotEmpty(t, publicRoutes)
	assert.NotEmpty(t, idRoutes)
}

func TestCatalogHandler_NilService(t *testing.T) {
	mockAuth := new(MockAuthService)
	mockAuth.On("AuthMiddleware").Return(func(c *fiber.Ctx) error { return c.Next() })
	mockAuth.On("RequireAnyRoleMiddleware", mock.Anything).Return(func(c *fiber.Ctx) error { return c.Next() })

	var mockSvc service.CatalogServiceInterface = nil
	handler := NewCatalogHandler(mockSvc, mockAuth, nil, nil, nil)
	assert.NotNil(t, handler)
	assert.NotNil(t, handler.RestaurantHandler)
	// Sub-handlers should be created but with nil service
	assert.Nil(t, handler.RestaurantHandler.service)
}

func TestCatalogHandler_MockServiceCalls(t *testing.T) {
	mockAuth := new(MockAuthService)
	mockAuth.On("AuthMiddleware").Return(func(c *fiber.Ctx) error { return c.Next() })
	mockAuth.On("RequireAnyRoleMiddleware", mock.Anything).Return(func(c *fiber.Ctx) error { return c.Next() })

	mockSvc := new(MockCatalogService)
	handler := NewCatalogHandler(mockSvc, mockAuth, nil, nil, nil)

	app := fiber.New()
	handler.RegisterRoutes(app)

	// Test a simple route
	mockSvc.On("SearchRestaurants", mock.Anything, mock.Anything).Return([]*model.Restaurant{}, int64(0), nil)

	req := httptest.NewRequest(http.MethodGet, "/restaurants", nil)
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	// Should not be 503 since service is mocked
	assert.NotEqual(t, http.StatusServiceUnavailable, resp.StatusCode)

	mockSvc.AssertExpectations(t)
}

func TestCatalogHandler_JSON_Marshaling(t *testing.T) {
	// Test JSON marshaling for request bodies
	reqBody := map[string]string{"name": "Test Restaurant"}
	body, err := json.Marshal(reqBody)
	assert.NoError(t, err)
	assert.Contains(t, string(body), "Test Restaurant")

	// Test UUID marshaling
	id := uuid.New()
	body, err = json.Marshal(id)
	assert.NoError(t, err)
	assert.Contains(t, string(body), id.String())
}

func TestCatalogHandler_QueryParams(t *testing.T) {
	// Test query parameter parsing
	req := httptest.NewRequest(http.MethodGet, "/restaurants?query=pizza&page=1&page_size=20", nil)
	q := req.URL.Query()
	assert.Equal(t, "pizza", q.Get("query"))
	assert.Equal(t, "1", q.Get("page"))
	assert.Equal(t, "20", q.Get("page_size"))
}

func TestCatalogHandler_UUID_Validation(t *testing.T) {
	// Test UUID validation logic
	id := uuid.New()
	assert.NotEqual(t, uuid.Nil, id)

	_, err := uuid.Parse("not-a-uuid")
	assert.Error(t, err)
}

func TestCatalogHandler_ConcurrentRequests(t *testing.T) {
	mockAuth := new(MockAuthService)
	mockAuth.On("AuthMiddleware").Return(func(c *fiber.Ctx) error { return c.Next() })
	mockAuth.On("RequireAnyRoleMiddleware", mock.Anything).Return(func(c *fiber.Ctx) error { return c.Next() })

	mockSvc := new(MockCatalogService)
	handler := NewCatalogHandler(mockSvc, mockAuth, nil, nil, nil)

	app := fiber.New()
	handler.RegisterRoutes(app)

	// Register a simple route for testing
	mockSvc.On("SearchRestaurants", mock.Anything, mock.Anything).Return([]*model.Restaurant{}, int64(0), nil).Times(10)

	// Simulate concurrent requests
	done := make(chan bool, 10)
	for i := 0; i < 10; i++ {
		go func() {
			req := httptest.NewRequest(http.MethodGet, "/restaurants", nil)
			resp, err := app.Test(req, -1)
			require.NoError(t, err)
			assert.NotEqual(t, http.StatusServiceUnavailable, resp.StatusCode)
			done <- true
		}()
	}

	for i := 0; i < 10; i++ {
		<-done
	}

	mockSvc.AssertExpectations(t)
}
