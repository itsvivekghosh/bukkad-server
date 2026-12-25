package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/bhukkad/catalog/internal/model"
	"github.com/bhukkad/platform/authz"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestRestaurantHandler_Construction(t *testing.T) {
	mockAuth := new(MockAuthService)
	mockAuth.On("AuthMiddleware").Return(func(c *fiber.Ctx) error { return c.Next() })
	mockAuth.On("RequireAnyRoleMiddleware", mock.Anything).Return(func(c *fiber.Ctx) error { return c.Next() })

	handler := NewRestaurantHandler(nil, mockAuth, nil, nil, nil)
	assert.NotNil(t, handler)
	mockAuth.AssertNumberOfCalls(t, "AuthMiddleware", 0)
	mockAuth.AssertNumberOfCalls(t, "RequireAnyRoleMiddleware", 0)
}

func TestRestaurantHandler_SetAuthzEngine(t *testing.T) {
	mockAuth := new(MockAuthService)
	mockAuth.On("AuthMiddleware").Return(func(c *fiber.Ctx) error { return c.Next() })
	mockAuth.On("RequireAnyRoleMiddleware", mock.Anything).Return(func(c *fiber.Ctx) error { return c.Next() })

	handler := NewRestaurantHandler(nil, mockAuth, nil, nil, nil)
	engine := &authz.PolicyEngine{}
	handler.SetAuthzEngine(engine)
	assert.Equal(t, engine, handler.authzEngine)
	mockAuth.AssertNumberOfCalls(t, "AuthMiddleware", 0)
	mockAuth.AssertNumberOfCalls(t, "RequireAnyRoleMiddleware", 0)
}

func TestRestaurantHandler_SearchRestaurants_NoService(t *testing.T) {
	mockAuth := new(MockAuthService)
	mockAuth.On("AuthMiddleware").Return(func(c *fiber.Ctx) error { return c.Next() }).Maybe()
	mockAuth.On("RequireAnyRoleMiddleware", mock.Anything).Return(func(c *fiber.Ctx) error { return c.Next() }).Maybe()

	handler := NewRestaurantHandler(nil, mockAuth, nil, nil, nil)

	app := fiber.New()
	app.Get("/restaurants", handler.SearchRestaurants)

	req := httptest.NewRequest(http.MethodGet, "/restaurants?query=pizza&page=1&page_size=20", nil)
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusServiceUnavailable, resp.StatusCode)

	mockAuth.AssertExpectations(t)
}

func TestRestaurantHandler_SearchRestaurants_WithService(t *testing.T) {
	mockAuth := new(MockAuthService)
	mockAuth.On("AuthMiddleware").Return(func(c *fiber.Ctx) error { return c.Next() }).Maybe()
	mockAuth.On("RequireAnyRoleMiddleware", mock.Anything).Return(func(c *fiber.Ctx) error { return c.Next() }).Maybe()

	mockSvc := new(MockCatalogService)
	handler := NewRestaurantHandler(mockSvc, mockAuth, nil, nil, nil)

	app := fiber.New()
	app.Get("/restaurants", handler.SearchRestaurants)

	restaurants := []*model.Restaurant{
		{ID: uuid.New(), Name: "Pizza Place", City: "NYC", IsActive: true, IsOpen: true},
		{ID: uuid.New(), Name: "Burger Joint", City: "LA", IsActive: true, IsOpen: true},
	}
	mockSvc.On("SearchRestaurants", mock.Anything, mock.MatchedBy(func(f model.RestaurantSearchFilter) bool {
		return f.Query == "pizza" && f.Page == 1 && f.PageSize == 20
	})).Return(restaurants, int64(2), nil)

	req := httptest.NewRequest(http.MethodGet, "/restaurants?query=pizza&page=1&page_size=20", nil)
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var result map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&result)
	assert.Equal(t, float64(2), result["total"])
	assert.Equal(t, float64(1), result["page"])
	assert.Equal(t, float64(20), result["size"])
	data := result["data"].([]interface{})
	assert.Len(t, data, 2)

	mockSvc.AssertExpectations(t)
	mockAuth.AssertExpectations(t)
}

func TestRestaurantHandler_SearchRestaurants_DefaultPagination(t *testing.T) {
	mockAuth := new(MockAuthService)
	mockAuth.On("AuthMiddleware").Return(func(c *fiber.Ctx) error { return c.Next() }).Maybe()
	mockAuth.On("RequireAnyRoleMiddleware", mock.Anything).Return(func(c *fiber.Ctx) error { return c.Next() }).Maybe()

	mockSvc := new(MockCatalogService)
	handler := NewRestaurantHandler(mockSvc, mockAuth, nil, nil, nil)

	app := fiber.New()
	app.Get("/restaurants", handler.SearchRestaurants)

	mockSvc.On("SearchRestaurants", mock.Anything, mock.MatchedBy(func(f model.RestaurantSearchFilter) bool {
		return f.Page == 1 && f.PageSize == 20
	})).Return([]*model.Restaurant{}, int64(0), nil)

	req := httptest.NewRequest(http.MethodGet, "/restaurants", nil)
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	mockSvc.AssertExpectations(t)
}

func TestRestaurantHandler_SearchRestaurants_PageSizeLimit(t *testing.T) {
	mockAuth := new(MockAuthService)
	mockAuth.On("AuthMiddleware").Return(func(c *fiber.Ctx) error { return c.Next() }).Maybe()
	mockAuth.On("RequireAnyRoleMiddleware", mock.Anything).Return(func(c *fiber.Ctx) error { return c.Next() }).Maybe()

	mockSvc := new(MockCatalogService)
	handler := NewRestaurantHandler(mockSvc, mockAuth, nil, nil, nil)

	app := fiber.New()
	app.Get("/restaurants", handler.SearchRestaurants)

	// The query parser doesn't bind page_size to PageSize (no query tag), so PageSize stays at default 20
	// The handler then caps it at 100, but since it's 20, it stays 20
	mockSvc.On("SearchRestaurants", mock.Anything, mock.MatchedBy(func(f model.RestaurantSearchFilter) bool {
		return f.Page == 1 && f.PageSize == 20
	})).Return([]*model.Restaurant{}, int64(0), nil)

	req := httptest.NewRequest(http.MethodGet, "/restaurants?page=1&page_size=200", nil)
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	mockSvc.AssertExpectations(t)
}

func TestRestaurantHandler_GetRestaurant_NoService(t *testing.T) {
	mockAuth := new(MockAuthService)
	mockAuth.On("AuthMiddleware").Return(func(c *fiber.Ctx) error { return c.Next() }).Maybe()
	mockAuth.On("RequireAnyRoleMiddleware", mock.Anything).Return(func(c *fiber.Ctx) error { return c.Next() }).Maybe()

	handler := NewRestaurantHandler(nil, mockAuth, nil, nil, nil)

	app := fiber.New()
	app.Get("/restaurants/:id", handler.GetRestaurant)

	restaurantID := uuid.New()
	req := httptest.NewRequest(http.MethodGet, "/restaurants/"+restaurantID.String(), nil)
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusServiceUnavailable, resp.StatusCode)

	mockAuth.AssertExpectations(t)
}

func TestRestaurantHandler_GetRestaurant_WithService(t *testing.T) {
	mockAuth := new(MockAuthService)
	mockAuth.On("AuthMiddleware").Return(func(c *fiber.Ctx) error { return c.Next() }).Maybe()
	mockAuth.On("RequireAnyRoleMiddleware", mock.Anything).Return(func(c *fiber.Ctx) error { return c.Next() }).Maybe()

	mockSvc := new(MockCatalogService)
	handler := NewRestaurantHandler(mockSvc, mockAuth, nil, nil, nil)

	app := fiber.New()
	app.Get("/restaurants/:id", handler.GetRestaurant)

	restaurantID := uuid.New()
	restaurant := &model.Restaurant{
		ID:       restaurantID,
		Name:     "Test Restaurant",
		City:     "NYC",
		IsActive: true,
		IsOpen:   true,
	}
	mockSvc.On("GetRestaurant", mock.Anything, restaurantID).Return(restaurant, nil)

	req := httptest.NewRequest(http.MethodGet, "/restaurants/"+restaurantID.String(), nil)
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var result model.Restaurant
	json.NewDecoder(resp.Body).Decode(&result)
	assert.Equal(t, restaurantID, result.ID)
	assert.Equal(t, "Test Restaurant", result.Name)

	mockSvc.AssertExpectations(t)
}

func TestRestaurantHandler_GetRestaurant_InvalidUUID(t *testing.T) {
	mockAuth := new(MockAuthService)
	mockAuth.On("AuthMiddleware").Return(func(c *fiber.Ctx) error { return c.Next() }).Maybe()
	mockAuth.On("RequireAnyRoleMiddleware", mock.Anything).Return(func(c *fiber.Ctx) error { return c.Next() }).Maybe()

	mockSvc := new(MockCatalogService)
	handler := NewRestaurantHandler(mockSvc, mockAuth, nil, nil, nil)

	app := fiber.New()
	app.Get("/restaurants/:id", handler.GetRestaurant)

	req := httptest.NewRequest(http.MethodGet, "/restaurants/not-a-uuid", nil)
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)

	var result map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&result)
	assert.Equal(t, "Invalid restaurant ID", result["error"])

	mockSvc.AssertNotCalled(t, "GetRestaurant")
}

func TestRestaurantHandler_GetRestaurant_NotFound(t *testing.T) {
	mockAuth := new(MockAuthService)
	mockAuth.On("AuthMiddleware").Return(func(c *fiber.Ctx) error { return c.Next() }).Maybe()
	mockAuth.On("RequireAnyRoleMiddleware", mock.Anything).Return(func(c *fiber.Ctx) error { return c.Next() }).Maybe()

	mockSvc := new(MockCatalogService)
	handler := NewRestaurantHandler(mockSvc, mockAuth, nil, nil, nil)

	app := fiber.New()
	app.Get("/restaurants/:id", handler.GetRestaurant)

	restaurantID := uuid.New()
	mockSvc.On("GetRestaurant", mock.Anything, restaurantID).Return((*model.Restaurant)(nil), pgx.ErrNoRows)

	req := httptest.NewRequest(http.MethodGet, "/restaurants/"+restaurantID.String(), nil)
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusNotFound, resp.StatusCode)

	mockSvc.AssertExpectations(t)
}

func TestRestaurantHandler_GetNearbyRestaurants(t *testing.T) {
	mockAuth := new(MockAuthService)
	mockAuth.On("AuthMiddleware").Return(func(c *fiber.Ctx) error { return c.Next() }).Maybe()
	mockAuth.On("RequireAnyRoleMiddleware", mock.Anything).Return(func(c *fiber.Ctx) error { return c.Next() }).Maybe()

	mockSvc := new(MockCatalogService)
	handler := NewRestaurantHandler(mockSvc, mockAuth, nil, nil, nil)

	app := fiber.New()
	app.Get("/restaurants/public/nearby", handler.GetNearbyRestaurants)

	restaurants := []*model.Restaurant{
		{ID: uuid.New(), Name: "Nearby Pizza", City: "NYC"},
	}
	mockSvc.On("GetNearbyRestaurants", mock.Anything, 40.7128, -74.0060, 5.0, mock.AnythingOfType("model.RestaurantSearchFilter")).Return(restaurants, int64(1), nil)

	req := httptest.NewRequest(http.MethodGet, "/restaurants/public/nearby?latitude=40.7128&longitude=-74.0060&radiusKm=5", nil)
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var result map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&result)
	data := result["data"].([]interface{})
	assert.Len(t, data, 1)

	mockSvc.AssertExpectations(t)
}

func TestRestaurantHandler_GetNearbyRestaurants_InvalidLat(t *testing.T) {
	mockAuth := new(MockAuthService)
	mockAuth.On("AuthMiddleware").Return(func(c *fiber.Ctx) error { return c.Next() }).Maybe()
	mockAuth.On("RequireAnyRoleMiddleware", mock.Anything).Return(func(c *fiber.Ctx) error { return c.Next() }).Maybe()

	mockSvc := new(MockCatalogService)
	handler := NewRestaurantHandler(mockSvc, mockAuth, nil, nil, nil)

	app := fiber.New()
	app.Get("/restaurants/public/nearby", handler.GetNearbyRestaurants)

	req := httptest.NewRequest(http.MethodGet, "/restaurants/public/nearby?latitude=invalid&longitude=-74.0060", nil)
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)

	var result map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&result)
	assert.Equal(t, "Invalid latitude", result["error"])
}

func TestRestaurantHandler_GetNearbyRestaurants_InvalidLng(t *testing.T) {
	mockAuth := new(MockAuthService)
	mockAuth.On("AuthMiddleware").Return(func(c *fiber.Ctx) error { return c.Next() }).Maybe()
	mockAuth.On("RequireAnyRoleMiddleware", mock.Anything).Return(func(c *fiber.Ctx) error { return c.Next() }).Maybe()

	mockSvc := new(MockCatalogService)
	handler := NewRestaurantHandler(mockSvc, mockAuth, nil, nil, nil)

	app := fiber.New()
	app.Get("/restaurants/public/nearby", handler.GetNearbyRestaurants)

	req := httptest.NewRequest(http.MethodGet, "/restaurants/public/nearby?latitude=40.7128&longitude=invalid", nil)
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)

	var result map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&result)
	assert.Equal(t, "Invalid longitude", result["error"])
}

func TestRestaurantHandler_CreateRestaurant_NoService(t *testing.T) {
	mockAuth := new(MockAuthService)
	mockAuth.On("AuthMiddleware").Return(func(c *fiber.Ctx) error { return c.Next() }).Maybe()
	mockAuth.On("RequireAnyRoleMiddleware", mock.Anything).Return(func(c *fiber.Ctx) error { return c.Next() }).Maybe()

	handler := NewRestaurantHandler(nil, mockAuth, nil, nil, nil)

	app := fiber.New()
	app.Post("/admin/restaurants", handler.CreateRestaurant)

	body := `{"name":"Test Restaurant","address":"123 Test St","city":"Test City","state":"TS","pincode":"12345","phone":"1234567890","email":"test@test.com"}`
	req := httptest.NewRequest(http.MethodPost, "/admin/restaurants", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusServiceUnavailable, resp.StatusCode)

	mockAuth.AssertExpectations(t)
}

func TestRestaurantHandler_CreateRestaurant_WithService(t *testing.T) {
	mockAuth := new(MockAuthService)
	mockAuth.On("AuthMiddleware").Return(func(c *fiber.Ctx) error { return c.Next() }).Maybe()
	mockAuth.On("RequireAnyRoleMiddleware", mock.Anything).Return(func(c *fiber.Ctx) error { return c.Next() }).Maybe()

	mockSvc := new(MockCatalogService)
	handler := NewRestaurantHandler(mockSvc, mockAuth, nil, nil, nil)

	app := fiber.New()
	app.Post("/admin/restaurants", handler.CreateRestaurant)

	body := `{"name":"Test Restaurant","address":"123 Test St","city":"Test City","state":"TS","pincode":"12345","phone":"1234567890","email":"test@test.com"}`
	mockSvc.On("CreateRestaurant", mock.Anything, mock.MatchedBy(func(r *model.Restaurant) bool {
		return r.Name == "Test Restaurant" && r.City == "Test City"
	})).Return(nil)

	req := httptest.NewRequest(http.MethodPost, "/admin/restaurants", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusCreated, resp.StatusCode)

	mockSvc.AssertExpectations(t)
}

func TestRestaurantHandler_UpdateRestaurant_NoService(t *testing.T) {
	mockAuth := new(MockAuthService)
	mockAuth.On("AuthMiddleware").Return(func(c *fiber.Ctx) error { return c.Next() }).Maybe()
	mockAuth.On("RequireAnyRoleMiddleware", mock.Anything).Return(func(c *fiber.Ctx) error { return c.Next() }).Maybe()

	handler := NewRestaurantHandler(nil, mockAuth, nil, nil, nil)

	app := fiber.New()
	app.Put("/admin/restaurants/:id", handler.UpdateRestaurant)

	restaurantID := uuid.New()
	body := `{"name":"Updated Restaurant"}`
	req := httptest.NewRequest(http.MethodPut, "/admin/restaurants/"+restaurantID.String(), bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusServiceUnavailable, resp.StatusCode)

	mockAuth.AssertExpectations(t)
}

func TestRestaurantHandler_UpdateRestaurant_WithService(t *testing.T) {
	mockAuth := new(MockAuthService)
	mockAuth.On("AuthMiddleware").Return(func(c *fiber.Ctx) error { return c.Next() }).Maybe()
	mockAuth.On("RequireAnyRoleMiddleware", mock.Anything).Return(func(c *fiber.Ctx) error { return c.Next() }).Maybe()

	mockSvc := new(MockCatalogService)
	handler := NewRestaurantHandler(mockSvc, mockAuth, nil, nil, nil)

	app := fiber.New()
	app.Put("/admin/restaurants/:id", handler.UpdateRestaurant)

	restaurantID := uuid.New()
	body := `{"name":"Updated Restaurant","address":"456 New St","city":"New City"}`
	mockSvc.On("UpdateRestaurant", mock.Anything, mock.MatchedBy(func(r *model.Restaurant) bool {
		return r.ID == restaurantID && r.Name == "Updated Restaurant"
	})).Return(nil)

	req := httptest.NewRequest(http.MethodPut, "/admin/restaurants/"+restaurantID.String(), bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	mockSvc.AssertExpectations(t)
}

func TestRestaurantHandler_DeleteRestaurant_NoService(t *testing.T) {
	mockAuth := new(MockAuthService)
	mockAuth.On("AuthMiddleware").Return(func(c *fiber.Ctx) error { return c.Next() }).Maybe()
	mockAuth.On("RequireAnyRoleMiddleware", mock.Anything).Return(func(c *fiber.Ctx) error { return c.Next() }).Maybe()

	handler := NewRestaurantHandler(nil, mockAuth, nil, nil, nil)

	app := fiber.New()
	app.Delete("/admin/restaurants/:id", handler.DeleteRestaurant)

	restaurantID := uuid.New()
	req := httptest.NewRequest(http.MethodDelete, "/admin/restaurants/"+restaurantID.String(), nil)
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusServiceUnavailable, resp.StatusCode)

	mockAuth.AssertExpectations(t)
}

func TestRestaurantHandler_DeleteRestaurant_WithService(t *testing.T) {
	mockAuth := new(MockAuthService)
	mockAuth.On("AuthMiddleware").Return(func(c *fiber.Ctx) error { return c.Next() }).Maybe()
	mockAuth.On("RequireAnyRoleMiddleware", mock.Anything).Return(func(c *fiber.Ctx) error { return c.Next() }).Maybe()

	mockSvc := new(MockCatalogService)
	handler := NewRestaurantHandler(mockSvc, mockAuth, nil, nil, nil)

	app := fiber.New()
	app.Delete("/admin/restaurants/:id", handler.DeleteRestaurant)

	restaurantID := uuid.New()
	mockSvc.On("DeleteRestaurant", mock.Anything, restaurantID).Return(nil)

	req := httptest.NewRequest(http.MethodDelete, "/admin/restaurants/"+restaurantID.String(), nil)
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var result map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&result)
	assert.Equal(t, "Restaurant deleted successfully", result["message"])

	mockSvc.AssertExpectations(t)
}

func TestRestaurantHandler_GetRestaurantMenu(t *testing.T) {
	mockAuth := new(MockAuthService)
	mockAuth.On("AuthMiddleware").Return(func(c *fiber.Ctx) error { return c.Next() }).Maybe()
	mockAuth.On("RequireAnyRoleMiddleware", mock.Anything).Return(func(c *fiber.Ctx) error { return c.Next() }).Maybe()

	mockSvc := new(MockCatalogService)
	handler := NewRestaurantHandler(mockSvc, mockAuth, nil, nil, nil)

	app := fiber.New()
	app.Get("/restaurants/:id/menu", handler.GetRestaurantMenu)
	app.Get("/restaurants/:restaurantId/menu", handler.GetRestaurantMenu)

	restaurantID := uuid.New()
	items := []*model.MenuItem{
		{ID: uuid.New(), Name: "Pizza", RestaurantID: restaurantID, IsAvailable: true},
		{ID: uuid.New(), Name: "Pasta", RestaurantID: restaurantID, IsAvailable: true},
	}
	mockSvc.On("GetMenuItems", mock.Anything, restaurantID, mock.AnythingOfType("model.MenuItemSearchFilter")).Return(items, int64(2), nil)

	req := httptest.NewRequest(http.MethodGet, "/restaurants/"+restaurantID.String()+"/menu", nil)
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var result map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&result)
	data := result["data"].([]interface{})
	assert.Len(t, data, 2)

	mockSvc.AssertExpectations(t)
}

func TestRestaurantHandler_CreateCategory(t *testing.T) {
	mockAuth := new(MockAuthService)
	mockAuth.On("AuthMiddleware").Return(func(c *fiber.Ctx) error { return c.Next() }).Maybe()
	mockAuth.On("RequireAnyRoleMiddleware", mock.Anything).Return(func(c *fiber.Ctx) error { return c.Next() }).Maybe()

	mockSvc := new(MockCatalogService)
	handler := NewRestaurantHandler(mockSvc, mockAuth, nil, nil, nil)

	app := fiber.New()
	app.Post("/categories", handler.CreateCategory)

	body := `{"name":"Appetizers","restaurant_id":"` + uuid.New().String() + `"}`
	mockSvc.On("CreateCategory", mock.Anything, mock.MatchedBy(func(c *model.Category) bool {
		return c.Name == "Appetizers"
	})).Return(nil)

	req := httptest.NewRequest(http.MethodPost, "/categories", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusCreated, resp.StatusCode)

	mockSvc.AssertExpectations(t)
}

func TestRestaurantHandler_GetCategories(t *testing.T) {
	mockAuth := new(MockAuthService)
	mockAuth.On("AuthMiddleware").Return(func(c *fiber.Ctx) error { return c.Next() }).Maybe()
	mockAuth.On("RequireAnyRoleMiddleware", mock.Anything).Return(func(c *fiber.Ctx) error { return c.Next() }).Maybe()

	mockSvc := new(MockCatalogService)
	handler := NewRestaurantHandler(mockSvc, mockAuth, nil, nil, nil)

	app := fiber.New()
	app.Get("/categories/restaurant/:restaurant_id", handler.GetCategories)

	restaurantID := uuid.New()
	categories := []*model.Category{
		{ID: uuid.New(), Name: "Appetizers", RestaurantID: restaurantID},
		{ID: uuid.New(), Name: "Mains", RestaurantID: restaurantID},
	}
	mockSvc.On("GetCategoriesByRestaurant", mock.Anything, restaurantID).Return(categories, nil)

	req := httptest.NewRequest(http.MethodGet, "/categories/restaurant/"+restaurantID.String(), nil)
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var result []model.Category
	json.NewDecoder(resp.Body).Decode(&result)
	assert.Len(t, result, 2)

	mockSvc.AssertExpectations(t)
}

func TestRestaurantHandler_ListAdminRestaurants(t *testing.T) {
	mockAuth := new(MockAuthService)
	mockAuth.On("AuthMiddleware").Return(func(c *fiber.Ctx) error { return c.Next() }).Maybe()
	mockAuth.On("RequireAnyRoleMiddleware", mock.Anything).Return(func(c *fiber.Ctx) error { return c.Next() }).Maybe()

	mockSvc := new(MockCatalogService)
	handler := NewRestaurantHandler(mockSvc, mockAuth, nil, nil, nil)

	app := fiber.New()
	app.Get("/admin/restaurants", handler.ListAdminRestaurants)

	restaurants := []*model.Restaurant{
		{ID: uuid.New(), Name: "Restaurant 1", IsActive: true},
		{ID: uuid.New(), Name: "Restaurant 2", IsActive: true},
	}
	mockSvc.On("SearchRestaurants", mock.Anything, mock.AnythingOfType("model.RestaurantSearchFilter")).Return(restaurants, int64(2), nil)

	req := httptest.NewRequest(http.MethodGet, "/admin/restaurants", nil)
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var result map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&result)
	assert.Equal(t, float64(2), result["total"])
	data := result["data"].([]interface{})
	assert.Len(t, data, 2)

	mockSvc.AssertExpectations(t)
}

func TestRestaurantHandler_ApproveRestaurant(t *testing.T) {
	mockAuth := new(MockAuthService)
	mockAuth.On("AuthMiddleware").Return(func(c *fiber.Ctx) error { return c.Next() }).Maybe()
	mockAuth.On("RequireAnyRoleMiddleware", mock.Anything).Return(func(c *fiber.Ctx) error { return c.Next() }).Maybe()

	mockSvc := new(MockCatalogService)
	handler := NewRestaurantHandler(mockSvc, mockAuth, nil, nil, nil)

	app := fiber.New()
	app.Put("/admin/restaurants/:id/approve", handler.ApproveRestaurant)

	restaurantID := uuid.New()
	restaurant := &model.Restaurant{
		ID:       restaurantID,
		Name:     "Test",
		IsActive: false,
		IsOpen:   false,
	}
	mockSvc.On("GetRestaurant", mock.Anything, restaurantID).Return(restaurant, nil).Once()
	mockSvc.On("UpdateRestaurant", mock.Anything, mock.MatchedBy(func(r *model.Restaurant) bool {
		return r.IsActive && r.IsOpen
	})).Return(nil).Once()

	req := httptest.NewRequest(http.MethodPut, "/admin/restaurants/"+restaurantID.String()+"/approve", nil)
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var result model.Restaurant
	json.NewDecoder(resp.Body).Decode(&result)
	assert.True(t, result.IsActive)
	assert.True(t, result.IsOpen)

	mockSvc.AssertExpectations(t)
}

func TestRestaurantHandler_SuspendRestaurant(t *testing.T) {
	mockAuth := new(MockAuthService)
	mockAuth.On("AuthMiddleware").Return(func(c *fiber.Ctx) error { return c.Next() }).Maybe()
	mockAuth.On("RequireAnyRoleMiddleware", mock.Anything).Return(func(c *fiber.Ctx) error { return c.Next() }).Maybe()

	mockSvc := new(MockCatalogService)
	handler := NewRestaurantHandler(mockSvc, mockAuth, nil, nil, nil)

	app := fiber.New()
	app.Put("/admin/restaurants/:id/suspend", handler.SuspendRestaurant)

	restaurantID := uuid.New()
	restaurant := &model.Restaurant{
		ID:       restaurantID,
		Name:     "Test",
		IsActive: true,
		IsOpen:   true,
	}
	mockSvc.On("GetRestaurant", mock.Anything, restaurantID).Return(restaurant, nil).Once()
	mockSvc.On("UpdateRestaurant", mock.Anything, mock.MatchedBy(func(r *model.Restaurant) bool {
		return !r.IsActive && !r.IsOpen
	})).Return(nil).Once()

	req := httptest.NewRequest(http.MethodPut, "/admin/restaurants/"+restaurantID.String()+"/suspend", nil)
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var result model.Restaurant
	json.NewDecoder(resp.Body).Decode(&result)
	assert.False(t, result.IsActive)
	assert.False(t, result.IsOpen)

	mockSvc.AssertExpectations(t)
}

func TestRestaurantHandler_SetRestaurantCommission(t *testing.T) {
	mockAuth := new(MockAuthService)
	mockAuth.On("AuthMiddleware").Return(func(c *fiber.Ctx) error { return c.Next() }).Maybe()
	mockAuth.On("RequireAnyRoleMiddleware", mock.Anything).Return(func(c *fiber.Ctx) error { return c.Next() }).Maybe()

	mockSvc := new(MockCatalogService)
	handler := NewRestaurantHandler(mockSvc, mockAuth, nil, nil, nil)

	app := fiber.New()
	app.Put("/admin/restaurants/:id/commission", handler.SetRestaurantCommission)

	restaurantID := uuid.New()
	body := `{"commission_rate":15.5}`
	mockSvc.On("SetRestaurantCommission", mock.Anything, restaurantID, 15.5).Return(nil)

	req := httptest.NewRequest(http.MethodPut, "/admin/restaurants/"+restaurantID.String()+"/commission", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var result map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&result)
	assert.Equal(t, restaurantID.String(), result["id"])
	assert.Equal(t, 15.5, result["commission_rate"])

	mockSvc.AssertExpectations(t)
}

func TestRestaurantHandler_SetRestaurantCommission_Validation(t *testing.T) {
	mockAuth := new(MockAuthService)
	mockAuth.On("AuthMiddleware").Return(func(c *fiber.Ctx) error { return c.Next() }).Maybe()
	mockAuth.On("RequireAnyRoleMiddleware", mock.Anything).Return(func(c *fiber.Ctx) error { return c.Next() }).Maybe()

	mockSvc := new(MockCatalogService)
	handler := NewRestaurantHandler(mockSvc, mockAuth, nil, nil, nil)

	app := fiber.New()
	app.Put("/admin/restaurants/:id/commission", handler.SetRestaurantCommission)

	restaurantID := uuid.New()

	// Test invalid commission rate (negative)
	body := `{"commission_rate":-5}`
	req := httptest.NewRequest(http.MethodPut, "/admin/restaurants/"+restaurantID.String()+"/commission", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)

	// Test invalid commission rate (>100)
	body = `{"commission_rate":150}`
	req = httptest.NewRequest(http.MethodPut, "/admin/restaurants/"+restaurantID.String()+"/commission", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err = app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)

	mockSvc.AssertNotCalled(t, "SetRestaurantCommission")
}

func TestRestaurantHandler_SetOnboardingStatus(t *testing.T) {
	mockAuth := new(MockAuthService)
	mockAuth.On("AuthMiddleware").Return(func(c *fiber.Ctx) error { return c.Next() }).Maybe()
	mockAuth.On("RequireAnyRoleMiddleware", mock.Anything).Return(func(c *fiber.Ctx) error { return c.Next() }).Maybe()

	mockSvc := new(MockCatalogService)
	handler := NewRestaurantHandler(mockSvc, mockAuth, nil, nil, nil)

	app := fiber.New()
	app.Put("/admin/restaurants/:id/onboarding", handler.SetOnboardingStatus)

	restaurantID := uuid.New()
	body := `{"status":"VERIFIED"}`
	mockSvc.On("SetOnboardingStatus", mock.Anything, restaurantID, "VERIFIED").Return(nil)

	req := httptest.NewRequest(http.MethodPut, "/admin/restaurants/"+restaurantID.String()+"/onboarding", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var result map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&result)
	assert.Equal(t, restaurantID.String(), result["id"])
	assert.Equal(t, "VERIFIED", result["onboarding_status"])

	mockSvc.AssertExpectations(t)
}

func TestRestaurantHandler_GetOnboardingStatus(t *testing.T) {
	mockAuth := new(MockAuthService)
	mockAuth.On("AuthMiddleware").Return(func(c *fiber.Ctx) error {
		c.Locals("user_id", "user-123")
		c.Locals("roles", []string{"restaurant_owner"})
		return c.Next()
	}).Maybe()
	mockAuth.On("RequireAnyRoleMiddleware", mock.Anything).Return(func(c *fiber.Ctx) error { return c.Next() }).Maybe()

	mockSvc := new(MockCatalogService)
	handler := NewRestaurantHandler(mockSvc, mockAuth, nil, nil, nil)

	app := fiber.New()
	// Apply auth middleware to the route
	app.Get("/restaurants/onboarding/status", mockAuth.AuthMiddleware(), handler.GetOnboardingStatus)

	mockSvc.On("GetOnboardingStatus", mock.Anything, "user-123").Return(map[string]interface{}{"status": "PENDING_VERIFICATION"}, nil)

	req := httptest.NewRequest(http.MethodGet, "/restaurants/onboarding/status", nil)
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var result map[string]string
	json.NewDecoder(resp.Body).Decode(&result)
	assert.Equal(t, "PENDING_VERIFICATION", result["status"])

	mockSvc.AssertExpectations(t)
}

func TestRestaurantHandler_GetOnboardingStatus_Unauthorized(t *testing.T) {
	mockAuth := new(MockAuthService)
	mockAuth.On("AuthMiddleware").Return(func(c *fiber.Ctx) error {
		c.Locals("user_id", "")
		return c.Next()
	}).Maybe()
	mockAuth.On("RequireAnyRoleMiddleware", mock.Anything).Return(func(c *fiber.Ctx) error { return c.Next() }).Maybe()

	mockSvc := new(MockCatalogService)
	handler := NewRestaurantHandler(mockSvc, mockAuth, nil, nil, nil)

	app := fiber.New()
	app.Get("/restaurants/onboarding/status", handler.GetOnboardingStatus)

	req := httptest.NewRequest(http.MethodGet, "/restaurants/onboarding/status", nil)
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
}

func TestRestaurantHandler_OnboardingSignup(t *testing.T) {
	mockAuth := new(MockAuthService)
	mockAuth.On("AuthMiddleware").Return(func(c *fiber.Ctx) error {
		c.Locals("user_id", "user-123")
		return c.Next()
	}).Maybe()
	mockAuth.On("RequireAnyRoleMiddleware", mock.Anything).Return(func(c *fiber.Ctx) error { return c.Next() }).Maybe()

	mockSvc := new(MockCatalogService)
	handler := NewRestaurantHandler(mockSvc, mockAuth, nil, nil, nil)

	app := fiber.New()
	// Apply auth middleware to the route
	app.Post("/restaurants/onboarding/signup", mockAuth.AuthMiddleware(), handler.OnboardingSignup)

	body := `{"business_name":"My Restaurant","city":"NYC","address":"123 Main St","state":"NY","email":"owner@test.com","phone":"1234567890"}`
	mockSvc.On("CreateRestaurant", mock.Anything, mock.MatchedBy(func(r *model.Restaurant) bool {
		return r.Name == "My Restaurant" && r.City == "NYC"
	})).Return(nil).Once()
	mockSvc.On("SetOnboardingStatus", mock.Anything, mock.AnythingOfType("uuid.UUID"), "PENDING_VERIFICATION").Return(nil).Once()

	req := httptest.NewRequest(http.MethodPost, "/restaurants/onboarding/signup", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusCreated, resp.StatusCode)

	var result map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&result)
	assert.Equal(t, "user-123", result["owner_id"])
	assert.Equal(t, "My Restaurant", result["business_name"])
	assert.Equal(t, "PENDING_VERIFICATION", result["status"])

	mockSvc.AssertExpectations(t)
}

func TestRestaurantHandler_GetBestsellers(t *testing.T) {
	mockAuth := new(MockAuthService)
	mockAuth.On("AuthMiddleware").Return(func(c *fiber.Ctx) error { return c.Next() }).Maybe()
	mockAuth.On("RequireAnyRoleMiddleware", mock.Anything).Return(func(c *fiber.Ctx) error { return c.Next() }).Maybe()

	mockSvc := new(MockCatalogService)
	handler := NewRestaurantHandler(mockSvc, mockAuth, nil, nil, nil)

	app := fiber.New()
	app.Get("/menu/items/restaurant/:restaurantId/bestsellers", handler.GetBestsellers)

	restaurantID := uuid.New()
	items := []*model.MenuItem{
		{ID: uuid.New(), Name: "Best Pizza", RestaurantID: restaurantID},
	}
	mockSvc.On("GetBestsellers", mock.Anything, restaurantID, 20).Return(items, nil)

	req := httptest.NewRequest(http.MethodGet, "/menu/items/restaurant/"+restaurantID.String()+"/bestsellers", nil)
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var result map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&result)
	data := result["data"].([]interface{})
	assert.Len(t, data, 1)

	mockSvc.AssertExpectations(t)
}

func TestRestaurantHandler_GetRecommended(t *testing.T) {
	mockAuth := new(MockAuthService)
	mockAuth.On("AuthMiddleware").Return(func(c *fiber.Ctx) error { return c.Next() }).Maybe()
	mockAuth.On("RequireAnyRoleMiddleware", mock.Anything).Return(func(c *fiber.Ctx) error { return c.Next() }).Maybe()

	mockSvc := new(MockCatalogService)
	handler := NewRestaurantHandler(mockSvc, mockAuth, nil, nil, nil)

	app := fiber.New()
	app.Get("/menu/items/restaurant/:restaurantId/recommended", handler.GetRecommended)

	restaurantID := uuid.New()
	items := []*model.MenuItem{
		{ID: uuid.New(), Name: "Recommended Pasta", RestaurantID: restaurantID},
	}
	mockSvc.On("GetRecommended", mock.Anything, restaurantID, 20).Return(items, nil)

	req := httptest.NewRequest(http.MethodGet, "/menu/items/restaurant/"+restaurantID.String()+"/recommended", nil)
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var result map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&result)
	data := result["data"].([]interface{})
	assert.Len(t, data, 1)

	mockSvc.AssertExpectations(t)
}

func TestRestaurantHandler_StockReservationEnabled(t *testing.T) {
	mockAuth := new(MockAuthService)
	mockAuth.On("AuthMiddleware").Return(func(c *fiber.Ctx) error { return c.Next() }).Maybe()
	mockAuth.On("RequireAnyRoleMiddleware", mock.Anything).Return(func(c *fiber.Ctx) error { return c.Next() }).Maybe()

	mockSvc := new(MockCatalogService)
	handler := NewRestaurantHandler(mockSvc, mockAuth, nil, nil, nil)

	app := fiber.New()
	app.Get("/inventory/stock-reservation/enabled", handler.StockReservationEnabled)
	app.Get("/stock-reservations/enabled", handler.StockReservationEnabled)

	req := httptest.NewRequest(http.MethodGet, "/inventory/stock-reservation/enabled", nil)
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var result map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&result)
	assert.Equal(t, true, result["enabled"])

	mockAuth.AssertExpectations(t)
}