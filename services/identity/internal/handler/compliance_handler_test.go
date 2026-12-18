package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/bhukkad/identity/internal/model"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type mockComplianceServiceForComplianceHandler struct {
	listConsentsFunc       func(ctx context.Context, userID string) ([]*model.UserConsent, error)
	updateConsentFunc      func(ctx context.Context, userID, purpose string, req *model.UpdateConsentRequest) error
	deleteConsentFunc      func(ctx context.Context, userID, purpose string) error
	checkConsentSatisfiedFunc func(ctx context.Context, userID, purpose string) (bool, error)
	exportComplianceFunc   func(ctx context.Context, userID string) ([][]string, error)
}

func (m *mockComplianceServiceForComplianceHandler) ListConsents(ctx context.Context, userID string) ([]*model.UserConsent, error) {
	if m.listConsentsFunc != nil {
		return m.listConsentsFunc(ctx, userID)
	}
	return nil, nil
}

func (m *mockComplianceServiceForComplianceHandler) UpdateConsent(ctx context.Context, userID, purpose string, req *model.UpdateConsentRequest) error {
	if m.updateConsentFunc != nil {
		return m.updateConsentFunc(ctx, userID, purpose, req)
	}
	return nil
}

func (m *mockComplianceServiceForComplianceHandler) DeleteConsent(ctx context.Context, userID, purpose string) error {
	if m.deleteConsentFunc != nil {
		return m.deleteConsentFunc(ctx, userID, purpose)
	}
	return nil
}

func (m *mockComplianceServiceForComplianceHandler) CheckConsentSatisfied(ctx context.Context, userID, purpose string) (bool, error) {
	if m.checkConsentSatisfiedFunc != nil {
		return m.checkConsentSatisfiedFunc(ctx, userID, purpose)
	}
	return false, nil
}

func (m *mockComplianceServiceForComplianceHandler) ExportCompliance(ctx context.Context, userID string) ([][]string, error) {
	if m.exportComplianceFunc != nil {
		return m.exportComplianceFunc(ctx, userID)
	}
	return nil, nil
}

func setupComplianceHandlerTest(t *testing.T) (*ComplianceHandler, *fiber.App, *mockComplianceServiceForComplianceHandler) {
	mockCompliance := &mockComplianceServiceForComplianceHandler{}
	handler := NewComplianceHandler(mockCompliance)

	app := fiber.New()
	app.Use(func(c *fiber.Ctx) error {
		c.Locals("user_id", "11111111-2222-3333-4444-555555555555")
		c.Locals("roles", []string{"customer"})
		return c.Next()
	})

	compliance := app.Group("/compliance")
	compliance.Get("/consents", handler.ListConsents)
	compliance.Put("/consents/:purpose", handler.UpdateConsent)
	compliance.Delete("/consents/:purpose", handler.DeleteConsent)
	compliance.Get("/consents/:purpose/satisfied", handler.CheckConsentSatisfied)
	compliance.Post("/export", handler.ExportCompliance)

	return handler, app, mockCompliance
}

func TestComplianceHandler_ListConsents(t *testing.T) {
	_, app, mockCompliance := setupComplianceHandlerTest(t)

	userID := uuid.MustParse("11111111-2222-3333-4444-555555555555")
	consents := []*model.UserConsent{
		{ID: uuid.New(), UserID: userID, Purpose: "marketing", Consented: true},
		{ID: uuid.New(), UserID: userID, Purpose: "analytics", Consented: false},
	}

	mockCompliance.listConsentsFunc = func(ctx context.Context, userID string) ([]*model.UserConsent, error) {
		assert.Equal(t, "11111111-2222-3333-4444-555555555555", userID)
		return consents, nil
	}

	req := httptest.NewRequest(http.MethodGet, "/compliance/consents", nil)
	res, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, res.StatusCode)

	var result map[string]interface{}
	err = json.NewDecoder(res.Body).Decode(&result)
	require.NoError(t, err)
	assert.Len(t, result["data"].([]interface{}), 2)
}

func TestComplianceHandler_ListConsents_Forbidden(t *testing.T) {
	mockCompliance := &mockComplianceServiceForComplianceHandler{}
	handler := NewComplianceHandler(mockCompliance)

	app := fiber.New()
	app.Use(func(c *fiber.Ctx) error {
		c.Locals("user_id", "11111111-2222-3333-4444-555555555555")
		c.Locals("roles", []string{"customer"})
		return c.Next()
	})

	app.Get("/compliance/consents", handler.ListConsents)

	// Query user_id doesn't match caller
	req := httptest.NewRequest(http.MethodGet, "/compliance/consents?user_id=different-user", nil)
	res, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusForbidden, res.StatusCode)
}

func TestComplianceHandler_UpdateConsent(t *testing.T) {
	_, app, mockCompliance := setupComplianceHandlerTest(t)

	mockCompliance.updateConsentFunc = func(ctx context.Context, userID, purpose string, req *model.UpdateConsentRequest) error {
		assert.Equal(t, "11111111-2222-3333-4444-555555555555", userID)
		assert.Equal(t, "marketing", purpose)
		assert.True(t, req.Consented)
		return nil
	}

	reqBody := map[string]interface{}{
		"purpose":   "marketing",
		"consented": true,
	}
	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPut, "/compliance/consents/marketing", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	res, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, res.StatusCode)

	var result map[string]interface{}
	err = json.NewDecoder(res.Body).Decode(&result)
	require.NoError(t, err)
	assert.Equal(t, "consent updated", result["message"])
}

func TestComplianceHandler_UpdateConsent_MissingUserID(t *testing.T) {
	mockCompliance := &mockComplianceServiceForComplianceHandler{}
	handler := NewComplianceHandler(mockCompliance)

	app := fiber.New()
	// No auth middleware - no user_id in locals
	app.Put("/compliance/consents/:purpose", handler.UpdateConsent)

	reqBody := map[string]interface{}{"purpose": "marketing", "consented": true}
	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPut, "/compliance/consents/marketing", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	res, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusForbidden, res.StatusCode)
}

func TestComplianceHandler_DeleteConsent(t *testing.T) {
	_, app, mockCompliance := setupComplianceHandlerTest(t)

	mockCompliance.deleteConsentFunc = func(ctx context.Context, userID, purpose string) error {
		assert.Equal(t, "11111111-2222-3333-4444-555555555555", userID)
		assert.Equal(t, "marketing", purpose)
		return nil
	}

	req := httptest.NewRequest(http.MethodDelete, "/compliance/consents/marketing", nil)
	res, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, res.StatusCode)

	var result map[string]interface{}
	err = json.NewDecoder(res.Body).Decode(&result)
	require.NoError(t, err)
	assert.Equal(t, "consent deleted", result["message"])
}

func TestComplianceHandler_CheckConsentSatisfied(t *testing.T) {
	_, app, mockCompliance := setupComplianceHandlerTest(t)

	mockCompliance.checkConsentSatisfiedFunc = func(ctx context.Context, userID, purpose string) (bool, error) {
		assert.Equal(t, "11111111-2222-3333-4444-555555555555", userID)
		assert.Equal(t, "marketing", purpose)
		return true, nil
	}

	req := httptest.NewRequest(http.MethodGet, "/compliance/consents/marketing/satisfied", nil)
	res, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, res.StatusCode)

	var result map[string]interface{}
	err = json.NewDecoder(res.Body).Decode(&result)
	require.NoError(t, err)
	assert.Equal(t, true, result["satisfied"])
}

func TestComplianceHandler_CheckConsentSatisfied_Error(t *testing.T) {
	_, app, mockCompliance := setupComplianceHandlerTest(t)

	mockCompliance.checkConsentSatisfiedFunc = func(ctx context.Context, userID, purpose string) (bool, error) {
		return false, assert.AnError
	}

	req := httptest.NewRequest(http.MethodGet, "/compliance/consents/marketing/satisfied", nil)
	res, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, res.StatusCode)

	var result map[string]interface{}
	err = json.NewDecoder(res.Body).Decode(&result)
	require.NoError(t, err)
	assert.Equal(t, false, result["satisfied"])
}

func TestComplianceHandler_ExportCompliance(t *testing.T) {
	_, app, mockCompliance := setupComplianceHandlerTest(t)

	data := [][]string{
		{"user_id", "purpose", "consented", "consented_at"},
		{"11111111-2222-3333-4444-555555555555", "marketing", "true", "2024-01-01T00:00:00Z"},
	}

	mockCompliance.exportComplianceFunc = func(ctx context.Context, userID string) ([][]string, error) {
		assert.Equal(t, "11111111-2222-3333-4444-555555555555", userID)
		return data, nil
	}

	req := httptest.NewRequest(http.MethodPost, "/compliance/export", nil)
	res, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, res.StatusCode)
	assert.Equal(t, "text/csv", res.Header.Get("Content-Type"))
	assert.Contains(t, res.Header.Get("Content-Disposition"), "consents_export.csv")
}

func TestComplianceHandler_ExportCompliance_Error(t *testing.T) {
	_, app, mockCompliance := setupComplianceHandlerTest(t)

	mockCompliance.exportComplianceFunc = func(ctx context.Context, userID string) ([][]string, error) {
		return nil, assert.AnError
	}

	req := httptest.NewRequest(http.MethodPost, "/compliance/export", nil)
	res, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusInternalServerError, res.StatusCode)
}
