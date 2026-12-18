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

type mockPlatformServiceForPlatformHandler struct {
	getPlatformCitiesFunc func(ctx context.Context) ([]string, error)
	getTenantByDomainFunc func(ctx context.Context, domain string) (*model.Tenant, error)
	createCityFunc        func(ctx context.Context, name string) (string, error)
	deleteCityFunc        func(ctx context.Context, id string) error
	verifyTenantDomainFunc func(ctx context.Context, tenantID, domain string) (bool, error)
	getTenantFeatureFunc   func(ctx context.Context, tenantID, flag string) (*model.TenantFeature, error)
	setTenantFeatureFunc   func(ctx context.Context, tenantID, flag string, enabled bool) (*model.TenantFeature, error)
	createTenantFunc       func(ctx context.Context, req *model.CreateTenantRequest) (*model.Tenant, error)
	getTenantByIDFunc      func(ctx context.Context, id uuid.UUID) (*model.Tenant, error)
	updateTenantFunc       func(ctx context.Context, id uuid.UUID, req *model.UpdateTenantRequest) (*model.Tenant, error)
	deleteTenantFunc       func(ctx context.Context, id uuid.UUID) error
	listTenantsFunc        func(ctx context.Context) ([]*model.Tenant, error)
	getMembershipPlansFunc func(ctx context.Context) ([]*model.MembershipPlan, error)
	subscribeMembershipFunc func(ctx context.Context, userID uuid.UUID, planID string) (*model.UserSubscription, error)
}

func (m *mockPlatformServiceForPlatformHandler) GetPlatformCities(ctx context.Context) ([]string, error) {
	if m.getPlatformCitiesFunc != nil {
		return m.getPlatformCitiesFunc(ctx)
	}
	return nil, nil
}

func (m *mockPlatformServiceForPlatformHandler) GetTenantByDomain(ctx context.Context, domain string) (*model.Tenant, error) {
	if m.getTenantByDomainFunc != nil {
		return m.getTenantByDomainFunc(ctx, domain)
	}
	return nil, nil
}

func (m *mockPlatformServiceForPlatformHandler) CreateCity(ctx context.Context, name string) (string, error) {
	if m.createCityFunc != nil {
		return m.createCityFunc(ctx, name)
	}
	return "", nil
}

func (m *mockPlatformServiceForPlatformHandler) DeleteCity(ctx context.Context, id string) error {
	if m.deleteCityFunc != nil {
		return m.deleteCityFunc(ctx, id)
	}
	return nil
}

func (m *mockPlatformServiceForPlatformHandler) VerifyTenantDomain(ctx context.Context, tenantID, domain string) (bool, error) {
	if m.verifyTenantDomainFunc != nil {
		return m.verifyTenantDomainFunc(ctx, tenantID, domain)
	}
	return false, nil
}

func (m *mockPlatformServiceForPlatformHandler) GetTenantFeature(ctx context.Context, tenantID, flag string) (*model.TenantFeature, error) {
	if m.getTenantFeatureFunc != nil {
		return m.getTenantFeatureFunc(ctx, tenantID, flag)
	}
	return nil, nil
}

func (m *mockPlatformServiceForPlatformHandler) SetTenantFeature(ctx context.Context, tenantID, flag string, enabled bool) (*model.TenantFeature, error) {
	if m.setTenantFeatureFunc != nil {
		return m.setTenantFeatureFunc(ctx, tenantID, flag, enabled)
	}
	return nil, nil
}

func (m *mockPlatformServiceForPlatformHandler) CreateTenant(ctx context.Context, req *model.CreateTenantRequest) (*model.Tenant, error) {
	if m.createTenantFunc != nil {
		return m.createTenantFunc(ctx, req)
	}
	return nil, nil
}

func (m *mockPlatformServiceForPlatformHandler) GetTenantByID(ctx context.Context, id uuid.UUID) (*model.Tenant, error) {
	if m.getTenantByIDFunc != nil {
		return m.getTenantByIDFunc(ctx, id)
	}
	return nil, nil
}

func (m *mockPlatformServiceForPlatformHandler) UpdateTenant(ctx context.Context, id uuid.UUID, req *model.UpdateTenantRequest) (*model.Tenant, error) {
	if m.updateTenantFunc != nil {
		return m.updateTenantFunc(ctx, id, req)
	}
	return nil, nil
}

func (m *mockPlatformServiceForPlatformHandler) DeleteTenant(ctx context.Context, id uuid.UUID) error {
	if m.deleteTenantFunc != nil {
		return m.deleteTenantFunc(ctx, id)
	}
	return nil
}

func (m *mockPlatformServiceForPlatformHandler) ListTenants(ctx context.Context) ([]*model.Tenant, error) {
	if m.listTenantsFunc != nil {
		return m.listTenantsFunc(ctx)
	}
	return nil, nil
}

func (m *mockPlatformServiceForPlatformHandler) GetMembershipPlans(ctx context.Context) ([]*model.MembershipPlan, error) {
	if m.getMembershipPlansFunc != nil {
		return m.getMembershipPlansFunc(ctx)
	}
	return nil, nil
}

func (m *mockPlatformServiceForPlatformHandler) SubscribeMembership(ctx context.Context, userID uuid.UUID, planID string) (*model.UserSubscription, error) {
	if m.subscribeMembershipFunc != nil {
		return m.subscribeMembershipFunc(ctx, userID, planID)
	}
	return nil, nil
}

func setupPlatformHandlerTest(t *testing.T) (*PlatformHandler, *fiber.App, *mockPlatformServiceForPlatformHandler) {
	mockPlatform := &mockPlatformServiceForPlatformHandler{}
	handler := NewPlatformHandler(mockPlatform)

	app := fiber.New()
	app.Use(func(c *fiber.Ctx) error {
		c.Locals("user_id", "11111111-2222-3333-4444-555555555555")
		c.Locals("roles", []string{"customer"})
		return c.Next()
	})

	platform := app.Group("/platform")
	platform.Get("/status", handler.GetPlatformStatus)
	platform.Get("/cities", handler.GetPlatformCities)
	platform.Get("/tenants/:domain", handler.GetTenantByDomain)
	platform.Post("/cities", handler.CreateCity)
	platform.Delete("/cities/:id", handler.DeleteCity)

	return handler, app, mockPlatform
}

func TestPlatformHandler_GetPlatformStatus(t *testing.T) {
	_, app, _ := setupPlatformHandlerTest(t)

	req := httptest.NewRequest(http.MethodGet, "/platform/status", nil)
	res, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, res.StatusCode)

	var result map[string]interface{}
	err = json.NewDecoder(res.Body).Decode(&result)
	require.NoError(t, err)
	assert.Equal(t, "ok", result["status"])
	assert.Equal(t, "identity", result["service"])
}

func TestPlatformHandler_GetPlatformCities(t *testing.T) {
	_, app, mockPlatform := setupPlatformHandlerTest(t)

	cities := []string{"New York", "Los Angeles", "Chicago"}

	mockPlatform.getPlatformCitiesFunc = func(ctx context.Context) ([]string, error) {
		return cities, nil
	}

	req := httptest.NewRequest(http.MethodGet, "/platform/cities", nil)
	res, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, res.StatusCode)

	var result map[string]interface{}
	err = json.NewDecoder(res.Body).Decode(&result)
	require.NoError(t, err)
	assert.Len(t, result["cities"].([]interface{}), 3)
}

func TestPlatformHandler_GetTenantByDomain(t *testing.T) {
	_, app, mockPlatform := setupPlatformHandlerTest(t)

	domain := "test.example.com"
	tenant := &model.Tenant{ID: uuid.New(), Name: "Test", Domain: domain}

	mockPlatform.getTenantByDomainFunc = func(ctx context.Context, d string) (*model.Tenant, error) {
		assert.Equal(t, domain, d)
		return tenant, nil
	}

	req := httptest.NewRequest(http.MethodGet, "/platform/tenants/"+domain, nil)
	res, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, res.StatusCode)

	var result model.Tenant
	err = json.NewDecoder(res.Body).Decode(&result)
	require.NoError(t, err)
	assert.Equal(t, domain, result.Domain)
}

func TestPlatformHandler_GetTenantByDomain_MissingDomain(t *testing.T) {
	_, app, _ := setupPlatformHandlerTest(t)

	// Route is /platform/tenants/:domain - missing domain gives 404 (route not found)
	req := httptest.NewRequest(http.MethodGet, "/platform/tenants/", nil)
	res, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusNotFound, res.StatusCode)
}

func TestPlatformHandler_CreateCity_Admin(t *testing.T) {
	mockPlatform := &mockPlatformServiceForPlatformHandler{}
	handler := NewPlatformHandler(mockPlatform)

	app := fiber.New()
	app.Use(func(c *fiber.Ctx) error {
		c.Locals("user_id", "11111111-2222-3333-4444-555555555555")
		c.Locals("roles", []string{"admin"})
		return c.Next()
	})

	app.Post("/platform/cities", handler.CreateCity)

	cityID := uuid.New().String()
	mockPlatform.createCityFunc = func(ctx context.Context, name string) (string, error) {
		assert.Equal(t, "Springfield", name)
		return cityID, nil
	}

	reqBody := map[string]interface{}{"name": "Springfield"}
	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/platform/cities", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	res, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusCreated, res.StatusCode)

	var result map[string]interface{}
	err = json.NewDecoder(res.Body).Decode(&result)
	require.NoError(t, err)
	assert.Equal(t, cityID, result["id"])
	assert.Equal(t, "Springfield", result["name"])
}

func TestPlatformHandler_CreateCity_NotAdmin(t *testing.T) {
	mockPlatform := &mockPlatformServiceForPlatformHandler{}
	handler := NewPlatformHandler(mockPlatform)

	app := fiber.New()
	app.Use(func(c *fiber.Ctx) error {
		c.Locals("user_id", "11111111-2222-3333-4444-555555555555")
		c.Locals("roles", []string{"customer"})
		return c.Next()
	})

	app.Post("/platform/cities", handler.CreateCity)

	reqBody := map[string]interface{}{"name": "Springfield"}
	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/platform/cities", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	res, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusForbidden, res.StatusCode)
}

func TestPlatformHandler_CreateCity_InvalidName(t *testing.T) {
	mockPlatform := &mockPlatformServiceForPlatformHandler{}
	handler := NewPlatformHandler(mockPlatform)

	app := fiber.New()
	app.Use(func(c *fiber.Ctx) error {
		c.Locals("user_id", "11111111-2222-3333-4444-555555555555")
		c.Locals("roles", []string{"admin"})
		return c.Next()
	})

	app.Post("/platform/cities", handler.CreateCity)

	reqBody := map[string]interface{}{"name": ""}
	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/platform/cities", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	res, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, res.StatusCode)
}

func TestPlatformHandler_DeleteCity_Admin(t *testing.T) {
	mockPlatform := &mockPlatformServiceForPlatformHandler{}
	handler := NewPlatformHandler(mockPlatform)

	app := fiber.New()
	app.Use(func(c *fiber.Ctx) error {
		c.Locals("user_id", "11111111-2222-3333-4444-555555555555")
		c.Locals("roles", []string{"admin"})
		return c.Next()
	})

	app.Delete("/platform/cities/:id", handler.DeleteCity)

	cityID := uuid.New().String()
	mockPlatform.deleteCityFunc = func(ctx context.Context, id string) error {
		assert.Equal(t, cityID, id)
		return nil
	}

	req := httptest.NewRequest(http.MethodDelete, "/platform/cities/"+cityID, nil)
	res, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, res.StatusCode)

	var result map[string]interface{}
	err = json.NewDecoder(res.Body).Decode(&result)
	require.NoError(t, err)
	assert.Equal(t, "city deleted", result["message"])
}

func TestPlatformHandler_DeleteCity_NotAdmin(t *testing.T) {
	mockPlatform := &mockPlatformServiceForPlatformHandler{}
	handler := NewPlatformHandler(mockPlatform)

	app := fiber.New()
	app.Use(func(c *fiber.Ctx) error {
		c.Locals("user_id", "11111111-2222-3333-4444-555555555555")
		c.Locals("roles", []string{"customer"})
		return c.Next()
	})

	app.Delete("/platform/cities/:id", handler.DeleteCity)

	req := httptest.NewRequest(http.MethodDelete, "/platform/cities/"+uuid.New().String(), nil)
	res, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusForbidden, res.StatusCode)
}

func TestPlatformHandler_DeleteCity_InvalidID(t *testing.T) {
	mockPlatform := &mockPlatformServiceForPlatformHandler{}
	handler := NewPlatformHandler(mockPlatform)

	app := fiber.New()
	app.Use(func(c *fiber.Ctx) error {
		c.Locals("user_id", "11111111-2222-3333-4444-555555555555")
		c.Locals("roles", []string{"admin"})
		return c.Next()
	})

	app.Delete("/platform/cities/:id", handler.DeleteCity)

	req := httptest.NewRequest(http.MethodDelete, "/platform/cities/not-a-uuid", nil)
	res, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, res.StatusCode)
}
