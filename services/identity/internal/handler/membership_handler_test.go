package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/bhukkad/identity/internal/model"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type mockPlatformServiceForMembershipHandler struct {
	getPlatformCitiesFunc   func(ctx context.Context) ([]string, error)
	getMembershipPlansFunc func(ctx context.Context) ([]*model.MembershipPlan, error)
	subscribeMembershipFunc func(ctx context.Context, userID uuid.UUID, planID string) (*model.UserSubscription, error)
	createCityFunc        func(ctx context.Context, name string) (string, error)
	deleteCityFunc        func(ctx context.Context, id string) error
	getTenantByDomainFunc  func(ctx context.Context, domain string) (*model.Tenant, error)
	verifyTenantDomainFunc func(ctx context.Context, tenantID, domain string) (bool, error)
	getTenantFeatureFunc   func(ctx context.Context, tenantID, flag string) (*model.TenantFeature, error)
	setTenantFeatureFunc   func(ctx context.Context, tenantID, flag string, enabled bool) (*model.TenantFeature, error)
	createTenantFunc       func(ctx context.Context, req *model.CreateTenantRequest) (*model.Tenant, error)
	getTenantByIDFunc      func(ctx context.Context, id uuid.UUID) (*model.Tenant, error)
	updateTenantFunc       func(ctx context.Context, id uuid.UUID, req *model.UpdateTenantRequest) (*model.Tenant, error)
	deleteTenantFunc       func(ctx context.Context, id uuid.UUID) error
	listTenantsFunc        func(ctx context.Context) ([]*model.Tenant, error)
}

func (m *mockPlatformServiceForMembershipHandler) GetPlatformCities(ctx context.Context) ([]string, error) {
	if m.getPlatformCitiesFunc != nil {
		return m.getPlatformCitiesFunc(ctx)
	}
	return nil, nil
}

func (m *mockPlatformServiceForMembershipHandler) GetMembershipPlans(ctx context.Context) ([]*model.MembershipPlan, error) {
	if m.getMembershipPlansFunc != nil {
		return m.getMembershipPlansFunc(ctx)
	}
	return nil, nil
}

func (m *mockPlatformServiceForMembershipHandler) SubscribeMembership(ctx context.Context, userID uuid.UUID, planID string) (*model.UserSubscription, error) {
	if m.subscribeMembershipFunc != nil {
		return m.subscribeMembershipFunc(ctx, userID, planID)
	}
	return nil, nil
}

func (m *mockPlatformServiceForMembershipHandler) CreateCity(ctx context.Context, name string) (string, error) {
	if m.createCityFunc != nil {
		return m.createCityFunc(ctx, name)
	}
	return "", nil
}

func (m *mockPlatformServiceForMembershipHandler) DeleteCity(ctx context.Context, id string) error {
	if m.deleteCityFunc != nil {
		return m.deleteCityFunc(ctx, id)
	}
	return nil
}

func (m *mockPlatformServiceForMembershipHandler) GetTenantByDomain(ctx context.Context, domain string) (*model.Tenant, error) {
	if m.getTenantByDomainFunc != nil {
		return m.getTenantByDomainFunc(ctx, domain)
	}
	return nil, nil
}

func (m *mockPlatformServiceForMembershipHandler) VerifyTenantDomain(ctx context.Context, tenantID, domain string) (bool, error) {
	if m.verifyTenantDomainFunc != nil {
		return m.verifyTenantDomainFunc(ctx, tenantID, domain)
	}
	return false, nil
}

func (m *mockPlatformServiceForMembershipHandler) GetTenantFeature(ctx context.Context, tenantID, flag string) (*model.TenantFeature, error) {
	if m.getTenantFeatureFunc != nil {
		return m.getTenantFeatureFunc(ctx, tenantID, flag)
	}
	return nil, nil
}

func (m *mockPlatformServiceForMembershipHandler) SetTenantFeature(ctx context.Context, tenantID, flag string, enabled bool) (*model.TenantFeature, error) {
	if m.setTenantFeatureFunc != nil {
		return m.setTenantFeatureFunc(ctx, tenantID, flag, enabled)
	}
	return nil, nil
}

func (m *mockPlatformServiceForMembershipHandler) CreateTenant(ctx context.Context, req *model.CreateTenantRequest) (*model.Tenant, error) {
	if m.createTenantFunc != nil {
		return m.createTenantFunc(ctx, req)
	}
	return nil, nil
}

func (m *mockPlatformServiceForMembershipHandler) GetTenantByID(ctx context.Context, id uuid.UUID) (*model.Tenant, error) {
	if m.getTenantByIDFunc != nil {
		return m.getTenantByIDFunc(ctx, id)
	}
	return nil, nil
}

func (m *mockPlatformServiceForMembershipHandler) UpdateTenant(ctx context.Context, id uuid.UUID, req *model.UpdateTenantRequest) (*model.Tenant, error) {
	if m.updateTenantFunc != nil {
		return m.updateTenantFunc(ctx, id, req)
	}
	return nil, nil
}

func (m *mockPlatformServiceForMembershipHandler) DeleteTenant(ctx context.Context, id uuid.UUID) error {
	if m.deleteTenantFunc != nil {
		return m.deleteTenantFunc(ctx, id)
	}
	return nil
}

func (m *mockPlatformServiceForMembershipHandler) ListTenants(ctx context.Context) ([]*model.Tenant, error) {
	if m.listTenantsFunc != nil {
		return m.listTenantsFunc(ctx)
	}
	return nil, nil
}

func setupMembershipHandlerTest(t *testing.T) (*MembershipHandler, *fiber.App, *mockPlatformServiceForMembershipHandler) {
	mockPlatform := &mockPlatformServiceForMembershipHandler{}
	handler := NewMembershipHandler(mockPlatform)

	app := fiber.New()

	membership := app.Group("/membership")
	membership.Get("/plans", handler.GetMembershipPlans)

	home := app.Group("/home")
	home.Get("/membership-plans", handler.GetMembershipPlans)

	customers := app.Group("/customers")
	customers.Use(func(c *fiber.Ctx) error {
		c.Locals("user_id", "11111111-2222-3333-4444-555555555555")
		return c.Next()
	})
	customers.Post("/membership/subscribe", handler.SubscribeMembership)

	return handler, app, mockPlatform
}

func TestMembershipHandler_GetMembershipPlans(t *testing.T) {
	_, app, mockPlatform := setupMembershipHandlerTest(t)

	plans := []*model.MembershipPlan{
		{ID: "basic", Name: "Basic", Price: 999, Features: []string{"feature1"}},
		{ID: "premium", Name: "Premium", Price: 1999, Features: []string{"feature1", "feature2"}},
	}

	mockPlatform.getMembershipPlansFunc = func(ctx context.Context) ([]*model.MembershipPlan, error) {
		return plans, nil
	}

	for _, path := range []string{"/membership/plans", "/home/membership-plans"} {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		res, err := app.Test(req, -1)
		require.NoError(t, err)
		assert.Equal(t, http.StatusOK, res.StatusCode)

		var result map[string]interface{}
		err = json.NewDecoder(res.Body).Decode(&result)
		require.NoError(t, err)
		assert.Len(t, result["plans"].([]interface{}), 2)
	}
}

func TestMembershipHandler_GetMembershipPlans_Error(t *testing.T) {
	_, app, mockPlatform := setupMembershipHandlerTest(t)

	mockPlatform.getMembershipPlansFunc = func(ctx context.Context) ([]*model.MembershipPlan, error) {
		return nil, assert.AnError
	}

	req := httptest.NewRequest(http.MethodGet, "/membership/plans", nil)
	res, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusInternalServerError, res.StatusCode)
}

func TestMembershipHandler_SubscribeMembership(t *testing.T) {
	_, app, mockPlatform := setupMembershipHandlerTest(t)

	userID := uuid.MustParse("11111111-2222-3333-4444-555555555555")
	sub := &model.UserSubscription{
		ID:        uuid.New(),
		UserID:    userID,
		PlanID:    "premium",
		Status:    "ACTIVE",
		CreatedAt: time.Now().UTC(),
	}

	mockPlatform.subscribeMembershipFunc = func(ctx context.Context, uID uuid.UUID, planID string) (*model.UserSubscription, error) {
		assert.Equal(t, userID, uID)
		assert.Equal(t, "premium", planID)
		return sub, nil
	}

	reqBody := map[string]interface{}{"plan_id": "premium"}
	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/customers/membership/subscribe", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	res, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusCreated, res.StatusCode)

	var result model.UserSubscription
	err = json.NewDecoder(res.Body).Decode(&result)
	require.NoError(t, err)
	assert.Equal(t, "premium", result.PlanID)
	assert.Equal(t, "ACTIVE", result.Status)
}

func TestMembershipHandler_SubscribeMembership_Unauthenticated(t *testing.T) {
	mockPlatform := &mockPlatformServiceForMembershipHandler{}
	handler := NewMembershipHandler(mockPlatform)

	app := fiber.New()
	customers := app.Group("/customers")
	customers.Post("/membership/subscribe", handler.SubscribeMembership)

	reqBody := map[string]interface{}{"plan_id": "premium"}
	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/customers/membership/subscribe", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	res, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusUnauthorized, res.StatusCode)
}

func TestMembershipHandler_SubscribeMembership_MissingPlanID(t *testing.T) {
	_, app, _ := setupMembershipHandlerTest(t)

	reqBody := map[string]interface{}{}
	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/customers/membership/subscribe", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	res, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, res.StatusCode)
}

func TestMembershipHandler_SubscribeMembership_InvalidUserID(t *testing.T) {
	mockPlatform := &mockPlatformServiceForMembershipHandler{}
	handler := NewMembershipHandler(mockPlatform)

	app := fiber.New()
	customers := app.Group("/customers")
	customers.Use(func(c *fiber.Ctx) error {
		c.Locals("user_id", "not-a-uuid")
		return c.Next()
	})
	customers.Post("/membership/subscribe", handler.SubscribeMembership)

	reqBody := map[string]interface{}{"plan_id": "premium"}
	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/customers/membership/subscribe", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	res, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, res.StatusCode)
}

func TestMembershipHandler_SubscribeMembership_ServiceError(t *testing.T) {
	_, app, mockPlatform := setupMembershipHandlerTest(t)

	mockPlatform.subscribeMembershipFunc = func(ctx context.Context, userID uuid.UUID, planID string) (*model.UserSubscription, error) {
		return nil, assert.AnError
	}

	reqBody := map[string]interface{}{"plan_id": "premium"}
	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/customers/membership/subscribe", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	res, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, res.StatusCode)
}
