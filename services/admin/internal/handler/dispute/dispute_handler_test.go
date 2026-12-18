package dispute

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
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestDisputeHandler_ListDisputes_Success(t *testing.T) {
	now := time.Now()
	disputes := []*model.Dispute{
		{ID: uuid.New(), OrderID: "order-1", CustomerID: uuid.New(), Type: "ORDER_NOT_RECEIVED", Status: "OPEN", RefundAmount: decimal.Zero, CreatedAt: now},
		{ID: uuid.New(), OrderID: "order-2", CustomerID: uuid.New(), Type: "LATE_DELIVERY", Status: "UNDER_REVIEW", RefundAmount: decimal.NewFromFloat(25.00), CreatedAt: now},
	}

	mockSvc := new(mocks.AdminServiceInterface)
	mockSvc.On("GetDisputes", mock.Anything, mock.AnythingOfType("model.DisputeFilter")).Return(disputes, int64(2), nil)

	handler := NewDisputeHandler(mockSvc)

	app := fiber.New()
	app.Get("/admin/disputes", handler.ListDisputes)

	req := httptest.NewRequest(http.MethodGet, "/admin/disputes?page=1&page_size=20", nil)
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	mockSvc.AssertExpectations(t)
}

func TestDisputeHandler_ListDisputes_Error(t *testing.T) {
	mockSvc := new(mocks.AdminServiceInterface)
	mockSvc.On("GetDisputes", mock.Anything, mock.AnythingOfType("model.DisputeFilter")).Return(([]*model.Dispute)(nil), int64(0), assert.AnError)

	handler := NewDisputeHandler(mockSvc)

	app := fiber.New()
	app.Get("/admin/disputes", handler.ListDisputes)

	req := httptest.NewRequest(http.MethodGet, "/admin/disputes?page=1&page_size=20", nil)
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
	mockSvc.AssertExpectations(t)
}

func TestDisputeHandler_CreateDispute_Success(t *testing.T) {
	dispute := &model.Dispute{
		ID:         uuid.New(),
		OrderID:    "order-123",
		CustomerID: uuid.New(),
		Type:       "ORDER_NOT_RECEIVED",
		Status:     "OPEN",
	}

	mockSvc := new(mocks.AdminServiceInterface)
	mockSvc.On("CreateDispute", mock.Anything, mock.AnythingOfType("*model.DisputeRequest")).Return(dispute, nil)

	handler := NewDisputeHandler(mockSvc)

	app := fiber.New()
	app.Post("/admin/disputes", handler.CreateDispute)

	body := `{"order_id":"order-123","customer_id":"` + uuid.New().String() + `","type":"ORDER_NOT_RECEIVED","customer_evidence":"Order never arrived"}`
	req := httptest.NewRequest(http.MethodPost, "/admin/disputes", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusCreated, resp.StatusCode)
	mockSvc.AssertExpectations(t)
}

func TestDisputeHandler_GetDispute_Success(t *testing.T) {
	id := uuid.New()
	dispute := &model.Dispute{
		ID:         id,
		OrderID:    "order-123",
		CustomerID: uuid.New(),
		Type:       "ORDER_NOT_RECEIVED",
		Status:     "OPEN",
	}

	mockSvc := new(mocks.AdminServiceInterface)
	mockSvc.On("GetDispute", mock.Anything, id).Return(dispute, nil)

	handler := NewDisputeHandler(mockSvc)

	app := fiber.New()
	app.Get("/admin/disputes/:id", handler.GetDispute)

	req := httptest.NewRequest(http.MethodGet, "/admin/disputes/"+id.String(), nil)
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	mockSvc.AssertExpectations(t)
}

func TestDisputeHandler_GetDispute_NotFound(t *testing.T) {
	id := uuid.New()

	mockSvc := new(mocks.AdminServiceInterface)
	mockSvc.On("GetDispute", mock.Anything, id).Return((*model.Dispute)(nil), nil)

	handler := NewDisputeHandler(mockSvc)

	app := fiber.New()
	app.Get("/admin/disputes/:id", handler.GetDispute)

	req := httptest.NewRequest(http.MethodGet, "/admin/disputes/"+id.String(), nil)
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusNotFound, resp.StatusCode)
	mockSvc.AssertExpectations(t)
}

func TestDisputeHandler_GetDispute_InvalidID(t *testing.T) {
	mockSvc := new(mocks.AdminServiceInterface)
	handler := NewDisputeHandler(mockSvc)

	app := fiber.New()
	app.Get("/admin/disputes/:id", handler.GetDispute)

	req := httptest.NewRequest(http.MethodGet, "/admin/disputes/not-a-uuid", nil)
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

func TestDisputeHandler_ResolveDispute_Success(t *testing.T) {
	id := uuid.New()
	dispute := &model.Dispute{
		ID:           id,
		OrderID:      "order-123",
		CustomerID:   uuid.New(),
		Type:         "ORDER_NOT_RECEIVED",
		Status:       "MANUAL_RESOLVED",
		Resolution:   "FULL_REFUND",
		RefundAmount: decimal.NewFromFloat(50.00),
	}

	mockSvc := new(mocks.AdminServiceInterface)
	mockSvc.On("ResolveDisputeWithID", mock.Anything, id, mock.AnythingOfType("*model.DisputeResolveRequest")).Return(nil)
	mockSvc.On("GetDispute", mock.Anything, id).Return(dispute, nil)

	handler := NewDisputeHandler(mockSvc)

	app := fiber.New()
	app.Put("/admin/disputes/:id/resolve", handler.ResolveDispute)

	body := `{"resolution":"FULL_REFUND","refund_amount":50.00,"notes":"Customer satisfied"}`
	req := httptest.NewRequest(http.MethodPut, "/admin/disputes/"+id.String()+"/resolve", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	mockSvc.AssertExpectations(t)
}

func TestDisputeHandler_ResolveDispute_InvalidID(t *testing.T) {
	mockSvc := new(mocks.AdminServiceInterface)
	handler := NewDisputeHandler(mockSvc)

	app := fiber.New()
	app.Put("/admin/disputes/:id/resolve", handler.ResolveDispute)

	req := httptest.NewRequest(http.MethodPut, "/admin/disputes/not-a-uuid/resolve", strings.NewReader(`{"resolution":"FULL_REFUND"}`))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

func TestDisputeHandler_RegisterRoutes(t *testing.T) {
	mockSvc := new(mocks.AdminServiceInterface)
	handler := NewDisputeHandler(mockSvc)

	app := fiber.New()
	handler.RegisterRoutes(app)

	routes := app.GetRoutes()
	assert.Greater(t, len(routes), 0)

	expectedRoutes := map[string][]string{
		"/admin/disputes":              {"GET", "POST"},
		"/admin/disputes/:id":          {"GET"},
		"/admin/disputes/:id/resolve":  {"PUT"},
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