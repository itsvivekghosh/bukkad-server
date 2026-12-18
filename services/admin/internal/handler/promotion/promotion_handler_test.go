package promotion

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/bhukkad/admin/internal/mocks"
	"github.com/bhukkad/admin/internal/model"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestPromotionHandler_ListPromotions_Success(t *testing.T) {
	promos := []*model.Promotion{
		{ID: uuid.New(), Name: "Promo 1", Type: "percentage", Value: 10, Status: "active", CreatedAt: time.Now()},
		{ID: uuid.New(), Name: "Promo 2", Type: "flat", Value: 5, Status: "draft", CreatedAt: time.Now()},
	}

	mockSvc := new(mocks.AdminServiceInterface)
	mockSvc.On("ListPromotions", mock.Anything, 1, 20, "").Return(promos, int64(2), nil)

	handler := NewPromotionHandler(mockSvc)

	app := fiber.New()
	app.Get("/admin/promotions", handler.ListPromotions)

	req := httptest.NewRequest(http.MethodGet, "/admin/promotions?page=1&page_size=20", nil)
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	mockSvc.AssertExpectations(t)
}

func TestPromotionHandler_ListPromotions_WithStatus(t *testing.T) {
	promos := []*model.Promotion{
		{ID: uuid.New(), Name: "Active Promo", Type: "percentage", Value: 10, Status: "active", CreatedAt: time.Now()},
	}

	mockSvc := new(mocks.AdminServiceInterface)
	mockSvc.On("ListPromotions", mock.Anything, 1, 20, "active").Return(promos, int64(1), nil)

	handler := NewPromotionHandler(mockSvc)

	app := fiber.New()
	app.Get("/admin/promotions", handler.ListPromotions)

	req := httptest.NewRequest(http.MethodGet, "/admin/promotions?page=1&page_size=20&status=active", nil)
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	mockSvc.AssertExpectations(t)
}

func TestPromotionHandler_CreatePromotion_Success(t *testing.T) {
	mockSvc := new(mocks.AdminServiceInterface)
	mockSvc.On("CreatePromotion", mock.Anything, mock.MatchedBy(func(p *model.Promotion) bool {
		return p.Name == "New Promo" && p.Type == "percentage" && p.Value == 15
	})).Return(nil)

	handler := NewPromotionHandler(mockSvc)

	app := fiber.New()
	app.Post("/admin/promotions", handler.CreatePromotion)

	body := `{"name":"New Promo","description":"Test promotion","type":"percentage","value":15,"min_order":0,"max_discount":0,"start_date":null,"end_date":null}`
	req := httptest.NewRequest(http.MethodPost, "/admin/promotions", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusCreated, resp.StatusCode)
	mockSvc.AssertExpectations(t)
}

func TestPromotionHandler_CreatePromotion_InvalidBody(t *testing.T) {
	mockSvc := new(mocks.AdminServiceInterface)
	handler := NewPromotionHandler(mockSvc)

	app := fiber.New()
	app.Post("/admin/promotions", handler.CreatePromotion)

	req := httptest.NewRequest(http.MethodPost, "/admin/promotions", strings.NewReader(`{invalid json`))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

func TestPromotionHandler_GetPromotion_Success(t *testing.T) {
	id := uuid.New()
	promo := &model.Promotion{
		ID:          id,
		Name:        "Test Promo",
		Description: "Test description",
		Type:        "percentage",
		Value:       10,
		Status:      "active",
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	mockSvc := new(mocks.AdminServiceInterface)
	mockSvc.On("GetPromotion", mock.Anything, id).Return(promo, nil)

	handler := NewPromotionHandler(mockSvc)

	app := fiber.New()
	app.Get("/admin/promotions/:id", handler.GetPromotion)

	req := httptest.NewRequest(http.MethodGet, "/admin/promotions/"+id.String(), nil)
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	mockSvc.AssertExpectations(t)
}

func TestPromotionHandler_GetPromotion_NotFound(t *testing.T) {
	id := uuid.New()

	mockSvc := new(mocks.AdminServiceInterface)
	mockSvc.On("GetPromotion", mock.Anything, id).Return((*model.Promotion)(nil), nil)

	handler := NewPromotionHandler(mockSvc)

	app := fiber.New()
	app.Get("/admin/promotions/:id", handler.GetPromotion)

	req := httptest.NewRequest(http.MethodGet, "/admin/promotions/"+id.String(), nil)
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusNotFound, resp.StatusCode)
	mockSvc.AssertExpectations(t)
}

func TestPromotionHandler_GetPromotion_InvalidID(t *testing.T) {
	mockSvc := new(mocks.AdminServiceInterface)
	handler := NewPromotionHandler(mockSvc)

	app := fiber.New()
	app.Get("/admin/promotions/:id", handler.GetPromotion)

	req := httptest.NewRequest(http.MethodGet, "/admin/promotions/not-a-uuid", nil)
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

func TestPromotionHandler_UpdatePromotion_Success(t *testing.T) {
	id := uuid.New()

	mockSvc := new(mocks.AdminServiceInterface)
	mockSvc.On("UpdatePromotion", mock.Anything, mock.MatchedBy(func(p *model.Promotion) bool {
		return p.ID == id && p.Name == "Updated Promo"
	})).Return(nil)

	handler := NewPromotionHandler(mockSvc)

	app := fiber.New()
	app.Put("/admin/promotions/:id", handler.UpdatePromotion)

	body := `{"name":"Updated Promo","description":"Updated description","type":"flat","value":5,"min_order":10,"max_discount":50,"start_date":null,"end_date":null}`
	req := httptest.NewRequest(http.MethodPut, "/admin/promotions/"+id.String(), strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	mockSvc.AssertExpectations(t)
}

func TestPromotionHandler_DeletePromotion_Success(t *testing.T) {
	id := uuid.New()

	mockSvc := new(mocks.AdminServiceInterface)
	mockSvc.On("DeletePromotion", mock.Anything, id).Return(nil)

	handler := NewPromotionHandler(mockSvc)

	app := fiber.New()
	app.Delete("/admin/promotions/:id", handler.DeletePromotion)

	req := httptest.NewRequest(http.MethodDelete, "/admin/promotions/"+id.String(), nil)
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	mockSvc.AssertExpectations(t)
}

func TestPromotionHandler_SetPromotionStatus_Success(t *testing.T) {
	id := uuid.New()

	mockSvc := new(mocks.AdminServiceInterface)
	mockSvc.On("SetPromotionStatus", mock.Anything, id, "active").Return(nil)

	handler := NewPromotionHandler(mockSvc)

	app := fiber.New()
	app.Put("/admin/promotions/:id/status", handler.SetPromotionStatus)

	body := `{"status":"active"}`
	req := httptest.NewRequest(http.MethodPut, "/admin/promotions/"+id.String()+"/status", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	mockSvc.AssertExpectations(t)
}

func TestPromotionHandler_GetPromotionAnalytics_Success(t *testing.T) {
	id := uuid.New()
	analytics := map[string]interface{}{
		"total_usage":  100,
		"total_discount": 500.00,
		"conversion_rate": 0.15,
	}

	mockSvc := new(mocks.AdminServiceInterface)
	mockSvc.On("GetPromotionAnalytics", mock.Anything, id).Return(analytics, nil)

	handler := NewPromotionHandler(mockSvc)

	app := fiber.New()
	app.Get("/admin/promotions/:id/analytics", handler.GetPromotionAnalytics)

	req := httptest.NewRequest(http.MethodGet, "/admin/promotions/"+id.String()+"/analytics", nil)
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	mockSvc.AssertExpectations(t)
}

func TestPromotionHandler_RegisterRoutes(t *testing.T) {
	mockSvc := new(mocks.AdminServiceInterface)
	handler := NewPromotionHandler(mockSvc)

	app := fiber.New()
	handler.RegisterRoutes(app)

	routes := app.GetRoutes()
	assert.Greater(t, len(routes), 0)

	expectedRoutes := map[string][]string{
		"/admin/promotions":              {"GET", "POST"},
		"/admin/promotions/:id":          {"GET", "PUT", "DELETE"},
		"/admin/promotions/:id/status":   {"PUT"},
		"/admin/promotions/:id/analytics": {"GET"},
	}

	found := make(map[string]bool)
	for _, r := range routes {
		key := r.Path + "|" + r.Method
		found[key] = true
	}

	for path, methods := range expectedRoutes {
		for _, method := range methods {
			key := path + "|" + method
			assert.True(t, found[key], "Route %s %s not found", method, path)
		}
	}
}