package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/bhukkad/identity/internal/model"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type mockPlatformServiceForTenantHandler struct {
	getPlatformCitiesFunc   func(ctx context.Context) ([]string, error)
	listTenantsFunc        func(ctx context.Context) ([]*model.Tenant, error)
	createTenantFunc       func(ctx context.Context, req *model.CreateTenantRequest) (*model.Tenant, error)
	getTenantByDomainFunc  func(ctx context.Context, domain string) (*model.Tenant, error)
	getTenantByIDFunc      func(ctx context.Context, id uuid.UUID) (*model.Tenant, error)
	updateTenantFunc       func(ctx context.Context, id uuid.UUID, req *model.UpdateTenantRequest) (*model.Tenant, error)
	deleteTenantFunc       func(ctx context.Context, id uuid.UUID) error
	verifyTenantDomainFunc func(ctx context.Context, tenantID, domain string) (bool, error)
	getTenantFeatureFunc   func(ctx context.Context, tenantID, flag string) (*model.TenantFeature, error)
	setTenantFeatureFunc   func(ctx context.Context, tenantID, flag string, enabled bool) (*model.TenantFeature, error)
	getMembershipPlansFunc func(ctx context.Context) ([]*model.MembershipPlan, error)
	subscribeMembershipFunc func(ctx context.Context, userID uuid.UUID, planID string) (*model.UserSubscription, error)
	createCityFunc        func(ctx context.Context, name string) (string, error)
	deleteCityFunc        func(ctx context.Context, id string) error
}

func (m *mockPlatformServiceForTenantHandler) ListTenants(ctx context.Context) ([]*model.Tenant, error) {
	if m.listTenantsFunc != nil {
		return m.listTenantsFunc(ctx)
	}
	return nil, nil
}

func (m *mockPlatformServiceForTenantHandler) CreateTenant(ctx context.Context, req *model.CreateTenantRequest) (*model.Tenant, error) {
	if m.createTenantFunc != nil {
		return m.createTenantFunc(ctx, req)
	}
	return nil, nil
}

func (m *mockPlatformServiceForTenantHandler) GetTenantByDomain(ctx context.Context, domain string) (*model.Tenant, error) {
	if m.getTenantByDomainFunc != nil {
		return m.getTenantByDomainFunc(ctx, domain)
	}
	return nil, nil
}

func (m *mockPlatformServiceForTenantHandler) GetTenantByID(ctx context.Context, id uuid.UUID) (*model.Tenant, error) {
	if m.getTenantByIDFunc != nil {
		return m.getTenantByIDFunc(ctx, id)
	}
	return nil, nil
}

func (m *mockPlatformServiceForTenantHandler) UpdateTenant(ctx context.Context, id uuid.UUID, req *model.UpdateTenantRequest) (*model.Tenant, error) {
	if m.updateTenantFunc != nil {
		return m.updateTenantFunc(ctx, id, req)
	}
	return nil, nil
}

func (m *mockPlatformServiceForTenantHandler) DeleteTenant(ctx context.Context, id uuid.UUID) error {
	if m.deleteTenantFunc != nil {
		return m.deleteTenantFunc(ctx, id)
	}
	return nil
}

func (m *mockPlatformServiceForTenantHandler) GetPlatformCities(ctx context.Context) ([]string, error) {
	if m.getPlatformCitiesFunc != nil {
		return m.getPlatformCitiesFunc(ctx)
	}
	return nil, nil
}

func (m *mockPlatformServiceForTenantHandler) CreateCity(ctx context.Context, name string) (string, error) {
	if m.createCityFunc != nil {
		return m.createCityFunc(ctx, name)
	}
	return "", nil
}

func (m *mockPlatformServiceForTenantHandler) DeleteCity(ctx context.Context, id string) error {
	if m.deleteCityFunc != nil {
		return m.deleteCityFunc(ctx, id)
	}
	return nil
}

func (m *mockPlatformServiceForTenantHandler) VerifyTenantDomain(ctx context.Context, tenantID, domain string) (bool, error) {
	if m.verifyTenantDomainFunc != nil {
		return m.verifyTenantDomainFunc(ctx, tenantID, domain)
	}
	return false, nil
}

func (m *mockPlatformServiceForTenantHandler) GetTenantFeature(ctx context.Context, tenantID, flag string) (*model.TenantFeature, error) {
	if m.getTenantFeatureFunc != nil {
		return m.getTenantFeatureFunc(ctx, tenantID, flag)
	}
	return nil, nil
}

func (m *mockPlatformServiceForTenantHandler) SetTenantFeature(ctx context.Context, tenantID, flag string, enabled bool) (*model.TenantFeature, error) {
	if m.setTenantFeatureFunc != nil {
		return m.setTenantFeatureFunc(ctx, tenantID, flag, enabled)
	}
	return nil, nil
}

func (m *mockPlatformServiceForTenantHandler) GetMembershipPlans(ctx context.Context) ([]*model.MembershipPlan, error) {
	if m.getMembershipPlansFunc != nil {
		return m.getMembershipPlansFunc(ctx)
	}
	return nil, nil
}

func (m *mockPlatformServiceForTenantHandler) SubscribeMembership(ctx context.Context, userID uuid.UUID, planID string) (*model.UserSubscription, error) {
	if m.subscribeMembershipFunc != nil {
		return m.subscribeMembershipFunc(ctx, userID, planID)
	}
	return nil, nil
}

func setupTenantHandlerTest(t *testing.T) (*TenantHandler, *fiber.App, *mockPlatformServiceForTenantHandler) {
	mockPlatform := &mockPlatformServiceForTenantHandler{}
	handler := NewTenantHandler(mockPlatform)

	app := fiber.New()
	app.Use(func(c *fiber.Ctx) error {
		c.Locals("user_id", "11111111-2222-3333-4444-555555555555")
		c.Locals("roles", []string{"admin"})
		return c.Next()
	})

	tenants := app.Group("/tenants")
	tenants.Get("/", handler.ListTenants)
	tenants.Post("/", handler.CreateTenant)
	tenants.Get("/by-domain", handler.GetTenantByDomain)
	tenants.Get("/:tenantId", handler.GetTenantByID)
	tenants.Put("/:tenantId", handler.UpdateTenant)
	tenants.Delete("/:tenantId", handler.DeleteTenant)
	tenants.Get("/:tenantId/verify-domain", handler.VerifyTenantDomain)
	tenants.Get("/:tenantId/features/:flag", handler.GetTenantFeature)
	tenants.Put("/:tenantId/features/:flag", handler.SetTenantFeature)

	return handler, app, mockPlatform
}

func TestTenantHandler_ListTenants(t *testing.T) {
	_, app, mockPlatform := setupTenantHandlerTest(t)

	tenants := []*model.Tenant{
		{ID: uuid.New(), Name: "Tenant 1", Domain: "t1.example.com"},
		{ID: uuid.New(), Name: "Tenant 2", Domain: "t2.example.com"},
	}

	mockPlatform.listTenantsFunc = func(ctx context.Context) ([]*model.Tenant, error) {
		return tenants, nil
	}

	req := httptest.NewRequest(http.MethodGet, "/tenants", nil)
	res, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, res.StatusCode)

	var result map[string]interface{}
	err = json.NewDecoder(res.Body).Decode(&result)
	require.NoError(t, err)
	assert.Len(t, result["data"].([]interface{}), 2)
}

func TestTenantHandler_CreateTenant(t *testing.T) {
	_, app, mockPlatform := setupTenantHandlerTest(t)

	tenant := &model.Tenant{ID: uuid.New(), Name: "New Tenant", Domain: "new.example.com"}

	mockPlatform.createTenantFunc = func(ctx context.Context, req *model.CreateTenantRequest) (*model.Tenant, error) {
		assert.Equal(t, "New Tenant", req.Name)
		assert.Equal(t, "new.example.com", req.Domain)
		return tenant, nil
	}

	reqBody := map[string]interface{}{
		"name":        "New Tenant",
		"domain":      "new.example.com",
		"description": "Test tenant",
		"enabled":     true,
	}
	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/tenants", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	res, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusCreated, res.StatusCode)

	var result map[string]interface{}
	err = json.NewDecoder(res.Body).Decode(&result)
	require.NoError(t, err)
	assert.Equal(t, tenant.ID.String(), result["id"])
}

func TestTenantHandler_CreateTenant_DuplicateDomain(t *testing.T) {
	_, app, mockPlatform := setupTenantHandlerTest(t)

	mockPlatform.createTenantFunc = func(ctx context.Context, req *model.CreateTenantRequest) (*model.Tenant, error) {
		return nil, errors.New("duplicate key value violates unique constraint")
	}

	reqBody := map[string]interface{}{
		"name":   "New Tenant",
		"domain": "existing.example.com",
	}
	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/tenants", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	res, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusConflict, res.StatusCode)
}

func TestTenantHandler_GetTenantByDomain(t *testing.T) {
	_, app, mockPlatform := setupTenantHandlerTest(t)

	tenant := &model.Tenant{ID: uuid.New(), Name: "Test", Domain: "test.example.com"}

	mockPlatform.getTenantByDomainFunc = func(ctx context.Context, domain string) (*model.Tenant, error) {
		assert.Equal(t, "test.example.com", domain)
		return tenant, nil
	}

	req := httptest.NewRequest(http.MethodGet, "/tenants/by-domain?domain=test.example.com", nil)
	res, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, res.StatusCode)

	var result model.Tenant
	err = json.NewDecoder(res.Body).Decode(&result)
	require.NoError(t, err)
	assert.Equal(t, "test.example.com", result.Domain)
}

func TestTenantHandler_GetTenantByDomain_MissingDomain(t *testing.T) {
	_, app, _ := setupTenantHandlerTest(t)

	req := httptest.NewRequest(http.MethodGet, "/tenants/by-domain", nil)
	res, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, res.StatusCode)
}

func TestTenantHandler_GetTenantByID(t *testing.T) {
	_, app, mockPlatform := setupTenantHandlerTest(t)

	uid := uuid.New()
	tenant := &model.Tenant{ID: uid, Name: "Test", Domain: "test.example.com"}

	mockPlatform.getTenantByIDFunc = func(ctx context.Context, id uuid.UUID) (*model.Tenant, error) {
		assert.Equal(t, uid, id)
		return tenant, nil
	}

	req := httptest.NewRequest(http.MethodGet, "/tenants/"+uid.String(), nil)
	res, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, res.StatusCode)

	var result model.Tenant
	err = json.NewDecoder(res.Body).Decode(&result)
	require.NoError(t, err)
	assert.Equal(t, uid.String(), result.ID.String())
}

func TestTenantHandler_GetTenantByID_InvalidID(t *testing.T) {
	_, app, _ := setupTenantHandlerTest(t)

	req := httptest.NewRequest(http.MethodGet, "/tenants/not-a-uuid", nil)
	res, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, res.StatusCode)
}

func TestTenantHandler_UpdateTenant(t *testing.T) {
	_, app, mockPlatform := setupTenantHandlerTest(t)

	uid := uuid.New()
	tenant := &model.Tenant{ID: uid, Name: "Updated Tenant", Domain: "test.example.com"}

	mockPlatform.updateTenantFunc = func(ctx context.Context, id uuid.UUID, req *model.UpdateTenantRequest) (*model.Tenant, error) {
		assert.Equal(t, uid, id)
		require.NotNil(t, req.Name)
		assert.Equal(t, "Updated Tenant", *req.Name)
		return tenant, nil
	}

	reqBody := map[string]interface{}{
		"name":        "Updated Tenant",
		"domain":      "test.example.com",
		"description": "Updated",
		"enabled":     true,
	}
	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPut, "/tenants/"+uid.String(), bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	res, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, res.StatusCode)

	var result map[string]interface{}
	err = json.NewDecoder(res.Body).Decode(&result)
	require.NoError(t, err)
	assert.Equal(t, uid.String(), result["id"])
}

func TestTenantHandler_DeleteTenant(t *testing.T) {
	_, app, mockPlatform := setupTenantHandlerTest(t)

	uid := uuid.New()

	mockPlatform.deleteTenantFunc = func(ctx context.Context, id uuid.UUID) error {
		assert.Equal(t, uid, id)
		return nil
	}

	req := httptest.NewRequest(http.MethodDelete, "/tenants/"+uid.String(), nil)
	res, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, res.StatusCode)

	var result map[string]interface{}
	err = json.NewDecoder(res.Body).Decode(&result)
	require.NoError(t, err)
	assert.Equal(t, "tenant deleted", result["message"])
}

func TestTenantHandler_VerifyTenantDomain(t *testing.T) {
	_, app, mockPlatform := setupTenantHandlerTest(t)

	uid := uuid.New()

	mockPlatform.verifyTenantDomainFunc = func(ctx context.Context, tenantID, domain string) (bool, error) {
		assert.Equal(t, uid.String(), tenantID)
		assert.Equal(t, "test.example.com", domain)
		return true, nil
	}

	req := httptest.NewRequest(http.MethodGet, "/tenants/"+uid.String()+"/verify-domain?domain=test.example.com", nil)
	res, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, res.StatusCode)

	var result map[string]interface{}
	err = json.NewDecoder(res.Body).Decode(&result)
	require.NoError(t, err)
	assert.Equal(t, true, result["verified"])
}

func TestTenantHandler_GetTenantFeature(t *testing.T) {
	_, app, mockPlatform := setupTenantHandlerTest(t)

	uid := uuid.New()
	feature := &model.TenantFeature{TenantID: uid.String(), Flag: "feature_x", Enabled: true}

	mockPlatform.getTenantFeatureFunc = func(ctx context.Context, tenantID, flag string) (*model.TenantFeature, error) {
		assert.Equal(t, uid.String(), tenantID)
		assert.Equal(t, "feature_x", flag)
		return feature, nil
	}

	req := httptest.NewRequest(http.MethodGet, "/tenants/"+uid.String()+"/features/feature_x", nil)
	res, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, res.StatusCode)

	var result model.TenantFeature
	err = json.NewDecoder(res.Body).Decode(&result)
	require.NoError(t, err)
	assert.True(t, result.Enabled)
}

func TestTenantHandler_SetTenantFeature(t *testing.T) {
	_, app, mockPlatform := setupTenantHandlerTest(t)

	uid := uuid.New()
	feature := &model.TenantFeature{TenantID: uid.String(), Flag: "feature_x", Enabled: false}

	mockPlatform.setTenantFeatureFunc = func(ctx context.Context, tenantID, flag string, enabled bool) (*model.TenantFeature, error) {
		assert.Equal(t, uid.String(), tenantID)
		assert.Equal(t, "feature_x", flag)
		assert.False(t, enabled)
		return feature, nil
	}

	reqBody := map[string]interface{}{"enabled": false}
	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPut, "/tenants/"+uid.String()+"/features/feature_x", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	res, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, res.StatusCode)

	var result model.TenantFeature
	err = json.NewDecoder(res.Body).Decode(&result)
	require.NoError(t, err)
	assert.False(t, result.Enabled)
}
