package review

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/bhukkad/admin/internal/mocks"
	"github.com/bhukkad/admin/internal/model"
	"github.com/bhukkad/admin/internal/testutil"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestReviewHandler_GetReviewQueue_Success(t *testing.T) {
	queue := []*model.FraudReviewQueueItem{
		{ID: uuid.New(), EventID: uuid.New(), OrderID: "order-1", CustomerID: uuid.New(), Reason: "Suspicious activity", Amount: 100, Priority: "high"},
		{ID: uuid.New(), EventID: uuid.New(), OrderID: "order-2", CustomerID: uuid.New(), Reason: "Multiple failed payments", Amount: 250, Priority: "medium"},
	}

	mockSvc := new(mocks.AdminServiceInterface)
	mockSvc.On("GetFraudReviewQueue", mock.Anything, mock.AnythingOfType("model.AdminFraudReviewQueueFilter")).Return(queue, int64(2), nil)

	handler := NewReviewHandler(mockSvc, &testutil.MockHandlerTracer{})

	app := fiber.New()
	app.Get("/admin/fraud/review-queue", handler.GetReviewQueue)

	req := httptest.NewRequest(http.MethodGet, "/admin/fraud/review-queue?page=1&page_size=20", nil)
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	mockSvc.AssertExpectations(t)
}

func TestReviewHandler_GetReviewQueue_Error(t *testing.T) {
	mockSvc := new(mocks.AdminServiceInterface)
	mockSvc.On("GetFraudReviewQueue", mock.Anything, mock.AnythingOfType("model.AdminFraudReviewQueueFilter")).Return(([]*model.FraudReviewQueueItem)(nil), int64(0), assert.AnError)

	handler := NewReviewHandler(mockSvc, &testutil.MockHandlerTracer{})

	app := fiber.New()
	app.Get("/admin/fraud/review-queue", handler.GetReviewQueue)

	req := httptest.NewRequest(http.MethodGet, "/admin/fraud/review-queue?page=1&page_size=20", nil)
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
	mockSvc.AssertExpectations(t)
}

func TestReviewHandler_GetReviewQueue_Empty(t *testing.T) {
	mockSvc := new(mocks.AdminServiceInterface)
	mockSvc.On("GetFraudReviewQueue", mock.Anything, mock.AnythingOfType("model.AdminFraudReviewQueueFilter")).Return([]*model.FraudReviewQueueItem{}, int64(0), nil)

	handler := NewReviewHandler(mockSvc, &testutil.MockHandlerTracer{})

	app := fiber.New()
	app.Get("/admin/fraud/review-queue", handler.GetReviewQueue)

	req := httptest.NewRequest(http.MethodGet, "/admin/fraud/review-queue?page=1&page_size=20", nil)
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	mockSvc.AssertExpectations(t)
}

func TestReviewHandler_ReviewFraudEvent_Success(t *testing.T) {
	eventID := uuid.New()

	mockSvc := new(mocks.AdminServiceInterface)
	mockSvc.On("ReviewFraudEvent", mock.Anything, uuid.Nil, eventID, "approve", "Legitimate transaction").Return(nil)

	handler := NewReviewHandler(mockSvc, &testutil.MockHandlerTracer{})

	app := fiber.New()
	app.Post("/admin/fraud/review-queue/:eventId/action", handler.ReviewFraudEvent)

	body := `{"action":"approve","reason":"Legitimate transaction"}`
	req := httptest.NewRequest(http.MethodPost, "/admin/fraud/review-queue/"+eventID.String()+"/action", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	mockSvc.AssertExpectations(t)
}

func TestReviewHandler_ReviewFraudEvent_InvalidUUID(t *testing.T) {
	mockSvc := new(mocks.AdminServiceInterface)
	handler := NewReviewHandler(mockSvc, &testutil.MockHandlerTracer{})

	app := fiber.New()
	app.Post("/admin/fraud/review-queue/:eventId/action", handler.ReviewFraudEvent)

	req := httptest.NewRequest(http.MethodPost, "/admin/fraud/review-queue/not-a-uuid/action", strings.NewReader(`{"action":"approve"}`))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

func TestReviewHandler_ReviewFraudEvent_InvalidBody(t *testing.T) {
	eventID := uuid.New()

	mockSvc := new(mocks.AdminServiceInterface)
	handler := NewReviewHandler(mockSvc, &testutil.MockHandlerTracer{})

	app := fiber.New()
	app.Post("/admin/fraud/review-queue/:eventId/action", handler.ReviewFraudEvent)

	req := httptest.NewRequest(http.MethodPost, "/admin/fraud/review-queue/"+eventID.String()+"/action", strings.NewReader(`{invalid json`))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

func TestReviewHandler_ReviewFraudEvent_ServiceError(t *testing.T) {
	eventID := uuid.New()

	mockSvc := new(mocks.AdminServiceInterface)
	mockSvc.On("ReviewFraudEvent", mock.Anything, uuid.Nil, eventID, "reject", "Fraud confirmed").Return(assert.AnError)

	handler := NewReviewHandler(mockSvc, &testutil.MockHandlerTracer{})

	app := fiber.New()
	app.Post("/admin/fraud/review-queue/:eventId/action", handler.ReviewFraudEvent)

	body := `{"action":"reject","reason":"Fraud confirmed"}`
	req := httptest.NewRequest(http.MethodPost, "/admin/fraud/review-queue/"+eventID.String()+"/action", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
	mockSvc.AssertExpectations(t)
}

func TestReviewHandler_RegisterRoutes(t *testing.T) {
	mockSvc := new(mocks.AdminServiceInterface)
	handler := NewReviewHandler(mockSvc, &testutil.MockHandlerTracer{})

	app := fiber.New()
	handler.RegisterRoutes(app)

	routes := app.GetRoutes()
	assert.Greater(t, len(routes), 0)

	expectedRoutes := map[string]string{
		"/admin/fraud/review-queue":                 "GET",
		"/admin/fraud/review-queue/:eventId/action": "POST",
		"/admin/reviews/moderation":                 "GET",
	}

	found := make(map[string]bool)
	for _, r := range routes {
		key := r.Path + "|" + r.Method
		found[key] = true
	}

	for path, method := range expectedRoutes {
		key := path + "|" + method
		assert.True(t, found[key], "Route %s %s not found", method, path)
	}
}