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

func TestConsentHandler_CreateUserConsent_Success(t *testing.T) {
	userID := uuid.New()
	consent := &model.UserConsent{
		ID:          uuid.New(),
		UserID:      userID,
		Purpose:     "marketing",
		Consented:   true,
		ConsentedAt: time.Now(),
		LegalBasis:  "consent",
	}

	mockSvc := new(mocks.AdminServiceInterface)
	mockSvc.On("CreateUserConsent", mock.Anything, userID, mock.MatchedBy(func(r *model.UserConsentRequest) bool {
		return r.Purpose == "marketing" && r.Consented == true
	})).Return(consent, nil)

	handler := NewConsentHandler(mockSvc, trace.NewNoopTracerProvider().Tracer("test"))

	app := fiber.New()
	app.Post("/consent/:userId", handler.CreateUserConsent)

	body := `{"purpose":"marketing","consented":true,"consented_at":"2024-01-01T00:00:00Z","legal_basis":"consent"}`
	req := httptest.NewRequest(http.MethodPost, "/consent/"+userID.String(), strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusCreated, resp.StatusCode)
	mockSvc.AssertExpectations(t)
}

func TestConsentHandler_CreateUserConsent_InvalidID(t *testing.T) {
	mockSvc := new(mocks.AdminServiceInterface)
	handler := NewConsentHandler(mockSvc, trace.NewNoopTracerProvider().Tracer("test"))

	app := fiber.New()
	app.Post("/consent/:userId", handler.CreateUserConsent)

	req := httptest.NewRequest(http.MethodPost, "/consent/invalid-uuid", strings.NewReader(`{"purpose":"marketing","consented":true}`))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

func TestConsentHandler_DeleteUserConsent_Success(t *testing.T) {
	userID := uuid.New()

	mockSvc := new(mocks.AdminServiceInterface)
	mockSvc.On("DeleteUserConsent", mock.Anything, userID, "marketing").Return(nil)

	handler := NewConsentHandler(mockSvc, trace.NewNoopTracerProvider().Tracer("test"))

	app := fiber.New()
	app.Delete("/consent/:userId/:purpose", handler.DeleteUserConsent)

	req := httptest.NewRequest(http.MethodDelete, "/consent/"+userID.String()+"/marketing", nil)
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	mockSvc.AssertExpectations(t)
}

func TestConsentHandler_DeleteUserConsent_InvalidID(t *testing.T) {
	mockSvc := new(mocks.AdminServiceInterface)
	handler := NewConsentHandler(mockSvc, trace.NewNoopTracerProvider().Tracer("test"))

	app := fiber.New()
	app.Delete("/consent/:userId/:purpose", handler.DeleteUserConsent)

	req := httptest.NewRequest(http.MethodDelete, "/consent/invalid-uuid/marketing", nil)
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

func TestConsentHandler_CheckConsentSatisfied_Success(t *testing.T) {
	userID := uuid.New()

	mockSvc := new(mocks.AdminServiceInterface)
	mockSvc.On("CheckConsentSatisfied", mock.Anything, userID, "marketing").Return(true, nil)

	handler := NewConsentHandler(mockSvc, trace.NewNoopTracerProvider().Tracer("test"))

	app := fiber.New()
	app.Get("/consent/:userId/:purpose/satisfied", handler.CheckConsentSatisfied)

	req := httptest.NewRequest(http.MethodGet, "/consent/"+userID.String()+"/marketing/satisfied", nil)
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	mockSvc.AssertExpectations(t)
}

func TestConsentHandler_CheckConsentSatisfied_NotSatisfied(t *testing.T) {
	userID := uuid.New()

	mockSvc := new(mocks.AdminServiceInterface)
	mockSvc.On("CheckConsentSatisfied", mock.Anything, userID, "analytics").Return(false, nil)

	handler := NewConsentHandler(mockSvc, trace.NewNoopTracerProvider().Tracer("test"))

	app := fiber.New()
	app.Get("/consent/:userId/:purpose/satisfied", handler.CheckConsentSatisfied)

	req := httptest.NewRequest(http.MethodGet, "/consent/"+userID.String()+"/analytics/satisfied", nil)
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	mockSvc.AssertExpectations(t)
}

func TestConsentHandler_RegisterRoutes(t *testing.T) {
	mockSvc := new(mocks.AdminServiceInterface)
	handler := NewConsentHandler(mockSvc, trace.NewNoopTracerProvider().Tracer("test"))

	app := fiber.New()
	handler.RegisterRoutes(app)

	routes := app.GetRoutes()
	assert.Greater(t, len(routes), 0)

	expectedRoutes := map[string]string{
		"/consent/:userId":                      "POST",
		"/consent/:userId/:purpose":             "DELETE",
		"/consent/:userId/:purpose/satisfied":   "GET",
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