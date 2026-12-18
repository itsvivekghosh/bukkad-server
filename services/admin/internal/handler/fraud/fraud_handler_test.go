package fraud

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/bhukkad/admin/internal/mocks"
	"github.com/bhukkad/admin/internal/model"
	"github.com/bhukkad/admin/internal/testutil"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestFraudHandler_GetFraudData_Success(t *testing.T) {
	mockSvc := new(mocks.AdminServiceInterface)
	mockSvc.On("GetFraudSummary", mock.Anything).Return(&model.FraudSummary{
		TotalEvents:   100,
		PendingReview: 10,
		ResolvedToday: 50,
		FraudRate:     0.05,
	}, nil)

	handler := NewFraudHandler(mockSvc, &testutil.MockHandlerTracer{})

	app := fiber.New()
	app.Get("/admin/fraud", handler.GetFraudData)

	req := httptest.NewRequest(http.MethodGet, "/admin/fraud", nil)
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	mockSvc.AssertExpectations(t)
}

func TestFraudHandler_GetFraudData_Error(t *testing.T) {
	mockSvc := new(mocks.AdminServiceInterface)
	mockSvc.On("GetFraudSummary", mock.Anything).Return((*model.FraudSummary)(nil), assert.AnError)

	handler := NewFraudHandler(mockSvc, &testutil.MockHandlerTracer{})

	app := fiber.New()
	app.Get("/admin/fraud", handler.GetFraudData)

	req := httptest.NewRequest(http.MethodGet, "/admin/fraud", nil)
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
	mockSvc.AssertExpectations(t)
}

func TestFraudHandler_CreateFraudAlert_Success(t *testing.T) {
	alert := &model.FraudAlert{
		ID:          uuid.New(),
		OrderID:     "order-123",
		CustomerID:  uuid.New(),
		Reason:      "Suspicious activity",
		Amount:      100.50,
		Description: "Multiple failed payments",
		Status:      "active",
	}

	mockSvc := new(mocks.AdminServiceInterface)
	mockSvc.On("CreateFraudAlert", mock.Anything, mock.AnythingOfType("*model.FraudAlertRequest")).Return(alert, nil)

	handler := NewFraudHandler(mockSvc, &testutil.MockHandlerTracer{})

	app := fiber.New()
	app.Post("/admin/fraud", handler.CreateFraudAlert)

	body := `{"order_id":"order-123","customer_id":"` + uuid.New().String() + `","reason":"Suspicious activity","amount":100.50,"description":"Multiple failed payments"}`
	req := httptest.NewRequest(http.MethodPost, "/admin/fraud",
		strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusCreated, resp.StatusCode)
	mockSvc.AssertExpectations(t)
}

func TestFraudHandler_CreateFraudAlert_InvalidBody(t *testing.T) {
	mockSvc := new(mocks.AdminServiceInterface)
	handler := NewFraudHandler(mockSvc, &testutil.MockHandlerTracer{})

	app := fiber.New()
	app.Post("/admin/fraud", handler.CreateFraudAlert)

	req := httptest.NewRequest(http.MethodPost, "/admin/fraud",
		http.NoBody)
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

func TestFraudHandler_GetGrowthFraudSummary_Success(t *testing.T) {
	mockSvc := new(mocks.AdminServiceInterface)
	mockSvc.On("GetGrowthFraudSummary", mock.Anything).Return(&model.GrowthFraudSummary{
		TotalFraudEvents: 100,
		PendingReview:    10,
		ResolvedToday:    50,
		FraudRate:        0.05,
		TopFraudTypes:    []model.FraudTypeCount{{Type: "payment_fraud", Count: 50}},
	}, nil)

	handler := NewFraudHandler(mockSvc, &testutil.MockHandlerTracer{})

	app := fiber.New()
	app.Get("/admin/fraud/summary", handler.GetGrowthFraudSummary)

	req := httptest.NewRequest(http.MethodGet, "/admin/fraud/summary", nil)
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	mockSvc.AssertExpectations(t)
}

func TestFraudHandler_GetFraudEvents_Success(t *testing.T) {
	now := time.Now()
	events := []*model.FraudEvent{
		{ID: uuid.New(), OrderID: "order-1", CustomerID: uuid.New(), Reason: "test", Status: "pending", Amount: 100, CreatedAt: now},
		{ID: uuid.New(), OrderID: "order-2", CustomerID: uuid.New(), Reason: "test2", Status: "resolved", Amount: 200, CreatedAt: now},
	}

	mockSvc := new(mocks.AdminServiceInterface)
	mockSvc.On("ListFraudEvents", mock.Anything, mock.AnythingOfType("model.AdminFraudEventFilter")).Return(events, int64(2), nil)

	handler := NewFraudHandler(mockSvc, &testutil.MockHandlerTracer{})

	app := fiber.New()
	app.Get("/admin/fraud/events", handler.GetFraudEvents)

	req := httptest.NewRequest(http.MethodGet, "/admin/fraud/events?page=1&page_size=20", nil)
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	mockSvc.AssertExpectations(t)
}

func TestFraudHandler_GetFraudDashboard_Success(t *testing.T) {
	mockSvc := new(mocks.AdminServiceInterface)
	mockSvc.On("GetFraudDashboard", mock.Anything).Return(&model.FraudDashboard{
		TotalEvents:   100,
		OpenCases:     20,
		ResolvedCases: 80,
		TotalAmount:   5000.00,
	}, nil)

	handler := NewFraudHandler(mockSvc, &testutil.MockHandlerTracer{})

	app := fiber.New()
	app.Get("/admin/fraud/dashboard", handler.GetFraudDashboard)

	req := httptest.NewRequest(http.MethodGet, "/admin/fraud/dashboard", nil)
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	mockSvc.AssertExpectations(t)
}

func TestFraudHandler_GetFraudStats_Success(t *testing.T) {
	mockSvc := new(mocks.AdminServiceInterface)
	mockSvc.On("GetFraudStats", mock.Anything).Return(map[string]interface{}{
		"total_events": 100,
		"by_type":      map[string]int{"payment": 50, "refund": 30},
	}, nil)

	handler := NewFraudHandler(mockSvc, &testutil.MockHandlerTracer{})

	app := fiber.New()
	app.Get("/admin/fraud/stats", handler.GetFraudStats)

	req := httptest.NewRequest(http.MethodGet, "/admin/fraud/stats", nil)
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	mockSvc.AssertExpectations(t)
}

func TestFraudHandler_GetReviewQueue_Success(t *testing.T) {
	now := time.Now()
	queue := []*model.FraudReviewQueueItem{
		{ID: uuid.New(), EventID: uuid.New(), OrderID: "order-1", CustomerID: uuid.New(), Reason: "test", Amount: 100, Priority: "high", CreatedAt: now},
	}

	mockSvc := new(mocks.AdminServiceInterface)
	mockSvc.On("GetFraudReviewQueue", mock.Anything, mock.AnythingOfType("model.AdminFraudReviewQueueFilter")).Return(queue, int64(1), nil)

	handler := NewFraudHandler(mockSvc, &testutil.MockHandlerTracer{})

	app := fiber.New()
	app.Get("/admin/fraud/review-queue", handler.GetReviewQueue)

	req := httptest.NewRequest(http.MethodGet, "/admin/fraud/review-queue?page=1&page_size=20", nil)
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	mockSvc.AssertExpectations(t)
}

func TestFraudHandler_ReviewFraudEvent_Success(t *testing.T) {
	eventID := uuid.New()
	adminID := uuid.New()

	mockSvc := new(mocks.AdminServiceInterface)
	mockSvc.On("ReviewFraudEvent", mock.Anything, adminID, eventID, "approve", "Legitimate transaction").Return(nil)

	handler := NewFraudHandler(mockSvc, &testutil.MockHandlerTracer{})

	app := fiber.New()
	// Add user_id to context for admin identification - must be before route registration
	app.Use(func(c *fiber.Ctx) error {
		c.Locals("user_id", adminID.String())
		return c.Next()
	})
	app.Post("/admin/fraud/review-queue/:eventId/action", handler.ReviewFraudEvent)

	body := `{"action":"approve","reason":"Legitimate transaction"}`
	req := httptest.NewRequest(http.MethodPost, "/admin/fraud/review-queue/"+eventID.String()+"/action",
		strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	mockSvc.AssertExpectations(t)
}

func TestFraudHandler_ReviewFraudEvent_InvalidUUID(t *testing.T) {
	mockSvc := new(mocks.AdminServiceInterface)
	handler := NewFraudHandler(mockSvc, &testutil.MockHandlerTracer{})

	app := fiber.New()
	app.Post("/admin/fraud/review-queue/:eventId/action", handler.ReviewFraudEvent)

	req := httptest.NewRequest(http.MethodPost, "/admin/fraud/review-queue/not-a-uuid/action",
		http.NoBody)
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

func TestFraudHandler_RegisterRoutes(t *testing.T) {
	mockSvc := new(mocks.AdminServiceInterface)
	handler := NewFraudHandler(mockSvc, &testutil.MockHandlerTracer{})

	app := fiber.New()
	handler.RegisterRoutes(app)

	routes := app.GetRoutes()
	assert.Greater(t, len(routes), 0)

	expectedRoutes := map[string]string{
		"/admin/fraud/":                         "GET",
		"/admin/fraud/summary":                  "GET",
		"/admin/fraud/events":                   "GET",
		"/admin/fraud/dashboard":                "GET",
		"/admin/fraud/review-queue":             "GET",
		"/admin/fraud/stats":                    "GET",
		"/admin/fraud/review-queue/:eventId/action": "POST",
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
