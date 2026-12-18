package handler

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
	"go.opentelemetry.io/otel/trace"
)

func TestDLQHandler_ListDLQEntries_Success(t *testing.T) {
	entries := []*model.DLQEntry{
		{ID: uuid.New(), QueueName: "queue1", MessageID: "msg1", Payload: "{}", Status: model.DLQStatusPending, RetryCount: 0, CreatedAt: time.Now()},
		{ID: uuid.New(), QueueName: "queue2", MessageID: "msg2", Payload: "{}", Status: model.DLQStatusRetrying, RetryCount: 1, CreatedAt: time.Now()},
	}

	mockSvc := new(mocks.AdminServiceInterface)
	mockSvc.On("GetOutboxDLQ", mock.Anything, mock.AnythingOfType("model.DLQFilter")).Return(entries, int64(2), nil)

	handler := NewDLQHandler(mockSvc, trace.NewNoopTracerProvider().Tracer("test"))

	app := fiber.New()
	app.Get("/dlq", handler.ListDLQEntries)

	req := httptest.NewRequest(http.MethodGet, "/dlq?page=1&pageSize=20", nil)
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	mockSvc.AssertExpectations(t)
}

func TestDLQHandler_ListDLQEntries_WithFilters(t *testing.T) {
	entries := []*model.DLQEntry{
		{ID: uuid.New(), QueueName: "queue1", MessageID: "msg1", Payload: "{}", Status: model.DLQStatusPending, RetryCount: 0, CreatedAt: time.Now()},
	}

	mockSvc := new(mocks.AdminServiceInterface)
	mockSvc.On("GetOutboxDLQ", mock.Anything, mock.MatchedBy(func(f model.DLQFilter) bool {
		return f.QueueName != nil && *f.QueueName == "queue1"
	})).Return(entries, int64(1), nil)

	handler := NewDLQHandler(mockSvc, trace.NewNoopTracerProvider().Tracer("test"))

	app := fiber.New()
	app.Get("/dlq", handler.ListDLQEntries)

	req := httptest.NewRequest(http.MethodGet, "/dlq?queue=queue1&page=1&pageSize=20", nil)
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	mockSvc.AssertExpectations(t)
}

func TestDLQHandler_GetDLQCount_Success(t *testing.T) {
	mockSvc := new(mocks.AdminServiceInterface)
	mockSvc.On("GetDLQCount", mock.Anything).Return(int64(10), nil)

	handler := NewDLQHandler(mockSvc, trace.NewNoopTracerProvider().Tracer("test"))

	app := fiber.New()
	app.Get("/dlq/count", handler.GetDLQCount)

	req := httptest.NewRequest(http.MethodGet, "/dlq/count", nil)
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	mockSvc.AssertExpectations(t)
}

func TestDLQHandler_ReprocessDLQEntry_Success(t *testing.T) {
	entryID := uuid.New()

	mockSvc := new(mocks.AdminServiceInterface)
	mockSvc.On("ReprocessDLQ", mock.Anything, mock.MatchedBy(func(r *model.DLQReprocessRequest) bool {
		return r.EntryID == entryID
	})).Return(nil)

	handler := NewDLQHandler(mockSvc, trace.NewNoopTracerProvider().Tracer("test"))

	app := fiber.New()
	app.Post("/dlq/reprocess", handler.ReprocessDLQEntry)

	body := `{"entry_id":"` + entryID.String() + `"}`
	req := httptest.NewRequest(http.MethodPost, "/dlq/reprocess", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	mockSvc.AssertExpectations(t)
}

func TestDLQHandler_ReprocessDLQEntry_MissingEntryID(t *testing.T) {
	mockSvc := new(mocks.AdminServiceInterface)
	handler := NewDLQHandler(mockSvc, trace.NewNoopTracerProvider().Tracer("test"))

	app := fiber.New()
	app.Post("/dlq/reprocess", handler.ReprocessDLQEntry)

	body := `{"max_retries":3}`
	req := httptest.NewRequest(http.MethodPost, "/dlq/reprocess", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

func TestDLQHandler_BatchReprocessDLQ_Success(t *testing.T) {
	mockSvc := new(mocks.AdminServiceInterface)
	mockSvc.On("BatchReprocessDLQ", mock.Anything, mock.MatchedBy(func(r *model.DLQBatchReprocessRequest) bool {
		return r.QueueName == "queue1" && r.MaxEntries == 100
	})).Return(nil)

	handler := NewDLQHandler(mockSvc, trace.NewNoopTracerProvider().Tracer("test"))

	app := fiber.New()
	app.Post("/dlq/reprocess/batch", handler.BatchReprocessDLQ)

	body := `{"queue_name":"queue1","max_entries":100}`
	req := httptest.NewRequest(http.MethodPost, "/dlq/reprocess/batch", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	mockSvc.AssertExpectations(t)
}

func TestDLQHandler_SkipDLQEntry_Success(t *testing.T) {
	entryID := uuid.New()

	mockSvc := new(mocks.AdminServiceInterface)
	mockSvc.On("SkipDLQ", mock.Anything, mock.MatchedBy(func(r *model.DLQSkipRequest) bool {
		return r.EntryID == entryID
	})).Return(nil)

	handler := NewDLQHandler(mockSvc, trace.NewNoopTracerProvider().Tracer("test"))

	app := fiber.New()
	app.Delete("/dlq/skip", handler.SkipDLQEntry)

	body := `{"entry_id":"` + entryID.String() + `"}`
	req := httptest.NewRequest(http.MethodDelete, "/dlq/skip", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	mockSvc.AssertExpectations(t)
}

func TestDLQHandler_SkipDLQEntry_MissingEntryID(t *testing.T) {
	mockSvc := new(mocks.AdminServiceInterface)
	handler := NewDLQHandler(mockSvc, trace.NewNoopTracerProvider().Tracer("test"))

	app := fiber.New()
	app.Delete("/dlq/skip", handler.SkipDLQEntry)

	body := `{"reason":"test"}`
	req := httptest.NewRequest(http.MethodDelete, "/dlq/skip", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

func TestDLQHandler_RegisterRoutes(t *testing.T) {
	mockSvc := new(mocks.AdminServiceInterface)
	handler := NewDLQHandler(mockSvc, trace.NewNoopTracerProvider().Tracer("test"))

	app := fiber.New()
	handler.RegisterRoutes(app)

	routes := app.GetRoutes()
	assert.Greater(t, len(routes), 0)

	expectedRoutes := map[string]string{
		"/dlq":                      "GET",
		"/dlq/count":                "GET",
		"/dlq/reprocess":            "POST",
		"/dlq/reprocess/batch":      "POST",
		"/dlq/skip":                 "DELETE",
		"/outbox/dlq":               "GET",
		"/outbox/dlq/pending/count": "GET",
		"/outbox/dlq/reprocess":     "POST",
		"/outbox/dlq/reprocess/batch": "POST",
		"/outbox/dlq/skip":          "DELETE",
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