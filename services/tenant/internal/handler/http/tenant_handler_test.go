package http

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"go.uber.org/zap"

	"github.com/bhukkad/tenant/internal/domain/service"
	"github.com/bhukkad/tenant/internal/domain/dto"
)

// MockTenantService mocks TenantService interface
type MockTenantService struct {
	mock.Mock
}

func (m *MockTenantService) CreateTenant(ctx context.Context, req *service.CreateTenantRequest) (*dto.TenantDTO, error) {
	args := m.Called(ctx, req)
	return args.Get(0).(*dto.TenantDTO), args.Error(1)
}

func (m *MockTenantService) GetTenant(ctx context.Context, id string) (*dto.TenantDTO, error) {
	args := m.Called(ctx, id)
	return args.Get(0).(*dto.TenantDTO), args.Error(1)
}

func (m *MockTenantService) GetTenantBySlug(ctx context.Context, slug string) (*dto.TenantDTO, error) {
	args := m.Called(ctx, slug)
	return args.Get(0).(*dto.TenantDTO), args.Error(1)
}

func (m *MockTenantService) GetTenantByDomain(ctx context.Context, domain string) (*dto.TenantDTO, error) {
	args := m.Called(ctx, domain)
	return args.Get(0).(*dto.TenantDTO), args.Error(1)
}

func (m *MockTenantService) UpdateTenant(ctx context.Context, id string, req *service.UpdateTenantRequest) (*dto.TenantDTO, error) {
	args := m.Called(ctx, id, req)
	return args.Get(0).(*dto.TenantDTO), args.Error(1)
}

func (m *MockTenantService) DeleteTenant(ctx context.Context, id string) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockTenantService) ListTenants(ctx context.Context, limit, offset int) ([]*dto.TenantDTO, int, error) {
	args := m.Called(ctx, limit, offset)
	return args.Get(0).([]*dto.TenantDTO), args.Int(1), args.Error(2)
}

func (m *MockTenantService) GetTenantByOwner(ctx context.Context, ownerID uuid.UUID) ([]*dto.TenantDTO, error) {
	args := m.Called(ctx, ownerID)
	return args.Get(0).([]*dto.TenantDTO), args.Error(1)
}

func (m *MockTenantService) StartOnboarding(ctx context.Context, req *service.StartOnboardingRequest) (*dto.OnboardingSessionDTO, error) {
	args := m.Called(ctx, req)
	return args.Get(0).(*dto.OnboardingSessionDTO), args.Error(1)
}

func (m *MockTenantService) CompleteOnboardingStep(ctx context.Context, req *service.CompleteOnboardingStepRequest) (*dto.OnboardingSessionDTO, error) {
	args := m.Called(ctx, req)
	return args.Get(0).(*dto.OnboardingSessionDTO), args.Error(1)
}

func (m *MockTenantService) GetOnboardingStatus(ctx context.Context, sessionID string) (*dto.OnboardingSessionDTO, error) {
	args := m.Called(ctx, sessionID)
	return args.Get(0).(*dto.OnboardingSessionDTO), args.Error(1)
}

func (m *MockTenantService) VerifyDomain(ctx context.Context, req *service.VerifyDomainRequest) (*dto.DomainVerificationDTO, error) {
	args := m.Called(ctx, req)
	return args.Get(0).(*dto.DomainVerificationDTO), args.Error(1)
}

func (m *MockTenantService) GetDomainStatus(ctx context.Context, domain string) (*dto.DomainVerificationDTO, error) {
	args := m.Called(ctx, domain)
	return args.Get(0).(*dto.DomainVerificationDTO), args.Error(1)
}

func (m *MockTenantService) RequestDomainVerification(ctx context.Context, req *service.RequestDomainVerificationRequest) (*dto.DomainVerificationDTO, error) {
	args := m.Called(ctx, req)
	return args.Get(0).(*dto.DomainVerificationDTO), args.Error(1)
}

func (m *MockTenantService) GetFeatureFlags(ctx context.Context, tenantID string) (map[string]*dto.FeatureFlagDTO, error) {
	args := m.Called(ctx, tenantID)
	return args.Get(0).(map[string]*dto.FeatureFlagDTO), args.Error(1)
}

func (m *MockTenantService) UpdateFeatureFlags(ctx context.Context, tenantID string, flags map[string]*dto.FeatureFlagDTO) error {
	args := m.Called(ctx, tenantID, flags)
	return args.Error(0)
}

func (m *MockTenantService) GetFeatureFlag(ctx context.Context, tenantID, key string) (*dto.FeatureFlagDTO, error) {
	args := m.Called(ctx, tenantID, key)
	return args.Get(0).(*dto.FeatureFlagDTO), args.Error(1)
}

func (m *MockTenantService) SetFeatureFlagOverride(ctx context.Context, tenantID, key string, flag *dto.FeatureFlagDTO) error {
	args := m.Called(ctx, tenantID, key, flag)
	return args.Error(0)
}

func (m *MockTenantService) GetUsage(ctx context.Context, req *dto.GetUsageRequest) (*dto.UsageResponse, error) {
	args := m.Called(ctx, req)
	return args.Get(0).(*dto.UsageResponse), args.Error(1)
}

func (m *MockTenantService) GetQuota(ctx context.Context, req *dto.GetQuotaRequest) (*dto.QuotaResponse, error) {
	args := m.Called(ctx, req)
	return args.Get(0).(*dto.QuotaResponse), args.Error(1)
}

func (m *MockTenantService) SetQuota(ctx context.Context, req *dto.SetQuotaRequest) (*dto.QuotaResponse, error) {
	args := m.Called(ctx, req)
	return args.Get(0).(*dto.QuotaResponse), args.Error(1)
}

func setupTenantHandlerTest(t *testing.T) (*TenantHandler, *MockTenantService, *fiber.App) {
	mockSvc := new(MockTenantService)
	logger := zap.NewNop()
	handler := NewTenantHandler(mockSvc, logger)
	app := fiber.New()
	handler.RegisterRoutes(app)
	return handler, mockSvc, app
}

func TestTenantHandler_CreateTenant(t *testing.T) {
	_, mockSvc, app := setupTenantHandlerTest(t)

	tenantDTO := &dto.TenantDTO{
		ID:   uuid.New().String(),
		Name: "Test Tenant",
		Slug: "test-tenant",
	}
	mockSvc.On("CreateTenant", mock.Anything, mock.MatchedBy(func(req *service.CreateTenantRequest) bool {
		return req.Name == "Test Tenant" && req.Slug == "test-tenant" && req.OwnerID != uuid.Nil
	})).Return(tenantDTO, nil)

	body, _ := json.Marshal(map[string]string{
		"name":      "Test Tenant",
		"slug":      "test-tenant",
		"owner_id":  uuid.New().String(),
	})

	req := httptest.NewRequest(http.MethodPost, "/api/v1/tenants", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	resp, _ := app.Test(req, -1)

	assert.Equal(t, http.StatusCreated, resp.StatusCode)
	mockSvc.AssertExpectations(t)
}

func TestTenantHandler_GetTenant(t *testing.T) {
	_, mockSvc, app := setupTenantHandlerTest(t)

	tenantID := uuid.New().String()
	tenantDTO := &dto.TenantDTO{
		ID:   tenantID,
		Name: "Test Tenant",
	}
	mockSvc.On("GetTenant", mock.Anything, tenantID).Return(tenantDTO, nil)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/tenants/"+tenantID, nil)
	resp, _ := app.Test(req, -1)

	assert.Equal(t, http.StatusOK, resp.StatusCode)
	mockSvc.AssertExpectations(t)
}

func TestTenantHandler_UpdateTenant(t *testing.T) {
	_, mockSvc, app := setupTenantHandlerTest(t)

	tenantID := uuid.New().String()
	tenantDTO := &dto.TenantDTO{
		ID:   tenantID,
		Name: "Updated Tenant",
	}
	mockSvc.On("UpdateTenant", mock.Anything, tenantID, mock.MatchedBy(func(req *service.UpdateTenantRequest) bool {
		return req.Name == "Updated Tenant"
	})).Return(tenantDTO, nil)

	body, _ := json.Marshal(map[string]string{
		"name": "Updated Tenant",
	})

	req := httptest.NewRequest(http.MethodPut, "/api/v1/tenants/"+tenantID, bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	resp, _ := app.Test(req, -1)

	assert.Equal(t, http.StatusOK, resp.StatusCode)
	mockSvc.AssertExpectations(t)
}

func TestTenantHandler_DeleteTenant(t *testing.T) {
	_, mockSvc, app := setupTenantHandlerTest(t)

	tenantID := uuid.New().String()
	mockSvc.On("DeleteTenant", mock.Anything, tenantID).Return(nil)

	req := httptest.NewRequest(http.MethodDelete, "/api/v1/tenants/"+tenantID, nil)
	resp, _ := app.Test(req, -1)

	assert.Equal(t, http.StatusNoContent, resp.StatusCode)
	mockSvc.AssertExpectations(t)
}

func TestTenantHandler_VerifyDomain(t *testing.T) {
	_, mockSvc, app := setupTenantHandlerTest(t)

	domainDTO := &dto.DomainVerificationDTO{
		Domain:               "test.example.com",
		Status:               "verified",
		VerificationMethod:   "dns_txt",
	}
	mockSvc.On("VerifyDomain", mock.Anything, mock.MatchedBy(func(req *service.VerifyDomainRequest) bool {
		return req.Domain == "test.example.com" && req.Method == "dns_txt"
	})).Return(domainDTO, nil)

	body, _ := json.Marshal(map[string]string{
		"domain": "test.example.com",
		"method": "dns_txt",
	})

	req := httptest.NewRequest(http.MethodPost, "/api/v1/tenants/domains/verify", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	resp, _ := app.Test(req, -1)

	assert.Equal(t, http.StatusOK, resp.StatusCode)
	mockSvc.AssertExpectations(t)
}

func TestTenantHandler_GetFeatures(t *testing.T) {
	_, mockSvc, app := setupTenantHandlerTest(t)

	tenantID := uuid.New().String()
	flags := map[string]*dto.FeatureFlagDTO{
		"feature1": {Key: "feature1", Overridden: true},
		"feature2": {Key: "feature2", Overridden: false},
	}
	mockSvc.On("GetFeatureFlags", mock.Anything, tenantID).Return(flags, nil)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/tenants/"+tenantID+"/features", nil)
	resp, _ := app.Test(req, -1)

	assert.Equal(t, http.StatusOK, resp.StatusCode)
	mockSvc.AssertExpectations(t)
}