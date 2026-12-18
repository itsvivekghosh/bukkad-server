package grpc

import (
	"context"
	"errors"
	"testing"
	"time"

	tenantv1 "github.com/bhukkad/api/gen/go/tenant/v1"
	commonv1 "github.com/bhukkad/api/gen/go/common/v1"
	"github.com/bhukkad/tenant/internal/domain/dto"
	"github.com/bhukkad/tenant/internal/domain/service"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type mockSvc struct{ mock.Mock }

func (m *mockSvc) CreateTenant(ctx context.Context, r *service.CreateTenantRequest) (*dto.TenantDTO, error) {
	a := m.Called(ctx, r)
	if a.Get(0) == nil {
		return nil, a.Error(1)
	}
	return a.Get(0).(*dto.TenantDTO), a.Error(1)
}
func (m *mockSvc) GetTenant(ctx context.Context, id string) (*dto.TenantDTO, error) {
	a := m.Called(ctx, id)
	if a.Get(0) == nil {
		return nil, a.Error(1)
	}
	return a.Get(0).(*dto.TenantDTO), a.Error(1)
}

func (m *mockSvc) GetTenantBySlug(ctx context.Context, slug string) (*dto.TenantDTO, error) {
	a := m.Called(ctx, slug)
	if a.Get(0) == nil { return nil, a.Error(1) }
	return a.Get(0).(*dto.TenantDTO), a.Error(1)
}
func (m *mockSvc) GetTenantByDomain(ctx context.Context, d string) (*dto.TenantDTO, error) {
	a := m.Called(ctx, d)
	if a.Get(0) == nil { return nil, a.Error(1) }
	return a.Get(0).(*dto.TenantDTO), a.Error(1)
}
func (m *mockSvc) UpdateTenant(ctx context.Context, id string, r *service.UpdateTenantRequest) (*dto.TenantDTO, error) {
	a := m.Called(ctx, id, r)
	if a.Get(0) == nil {
		return nil, a.Error(1)
	}
	return a.Get(0).(*dto.TenantDTO), a.Error(1)
}
func (m *mockSvc) DeleteTenant(ctx context.Context, id string) error { return m.Called(ctx, id).Error(0) }
func (m *mockSvc) ListTenants(ctx context.Context, l, o int) ([]*dto.TenantDTO, int, error) {
	a := m.Called(ctx, l, o)
	if a.Get(0) == nil {
		return nil, a.Int(1), a.Error(2)
	}
	return a.Get(0).([]*dto.TenantDTO), a.Int(1), a.Error(2)
}
func (m *mockSvc) GetTenantByOwner(ctx context.Context, o uuid.UUID) ([]*dto.TenantDTO, error) {
	a := m.Called(ctx, o)
	if a.Get(0) == nil {
		return nil, a.Error(1)
	}
	return a.Get(0).([]*dto.TenantDTO), a.Error(1)
}
func (m *mockSvc) StartOnboarding(ctx context.Context, r *service.StartOnboardingRequest) (*dto.OnboardingSessionDTO, error) {
	a := m.Called(ctx, r)
	if a.Get(0) == nil {
		return nil, a.Error(1)
	}
	return a.Get(0).(*dto.OnboardingSessionDTO), a.Error(1)
}
func (m *mockSvc) CompleteOnboardingStep(ctx context.Context, r *service.CompleteOnboardingStepRequest) (*dto.OnboardingSessionDTO, error) {
	a := m.Called(ctx, r)
	if a.Get(0) == nil {
		return nil, a.Error(1)
	}
	return a.Get(0).(*dto.OnboardingSessionDTO), a.Error(1)
}
func (m *mockSvc) GetOnboardingStatus(ctx context.Context, id string) (*dto.OnboardingSessionDTO, error) {
	a := m.Called(ctx, id)
	if a.Get(0) == nil {
		return nil, a.Error(1)
	}
	return a.Get(0).(*dto.OnboardingSessionDTO), a.Error(1)
}
func (m *mockSvc) VerifyDomain(ctx context.Context, r *service.VerifyDomainRequest) (*dto.DomainVerificationDTO, error) {
	a := m.Called(ctx, r)
	if a.Get(0) == nil {
		return nil, a.Error(1)
	}
	return a.Get(0).(*dto.DomainVerificationDTO), a.Error(1)
}
func (m *mockSvc) GetDomainStatus(ctx context.Context, d string) (*dto.DomainVerificationDTO, error) {
	a := m.Called(ctx, d)
	if a.Get(0) == nil {
		return nil, a.Error(1)
	}
	return a.Get(0).(*dto.DomainVerificationDTO), a.Error(1)
}
func (m *mockSvc) RequestDomainVerification(ctx context.Context, r *service.RequestDomainVerificationRequest) (*dto.DomainVerificationDTO, error) {
	a := m.Called(ctx, r)
	if a.Get(0) == nil {
		return nil, a.Error(1)
	}
	return a.Get(0).(*dto.DomainVerificationDTO), a.Error(1)
}
func (m *mockSvc) GetFeatureFlags(ctx context.Context, tid string) (map[string]*dto.FeatureFlagDTO, error) {
	a := m.Called(ctx, tid)
	if a.Get(0) == nil {
		return nil, a.Error(1)
	}
	return a.Get(0).(map[string]*dto.FeatureFlagDTO), a.Error(1)
}
func (m *mockSvc) UpdateFeatureFlags(ctx context.Context, tid string, f map[string]*dto.FeatureFlagDTO) error {
	return m.Called(ctx, tid, f).Error(0)
}
func (m *mockSvc) GetFeatureFlag(ctx context.Context, tid, k string) (*dto.FeatureFlagDTO, error) {
	a := m.Called(ctx, tid, k)
	if a.Get(0) == nil {
		return nil, a.Error(1)
	}
	return a.Get(0).(*dto.FeatureFlagDTO), a.Error(1)
}
func (m *mockSvc) SetFeatureFlagOverride(ctx context.Context, tid, k string, f *dto.FeatureFlagDTO) error {
	return m.Called(ctx, tid, k, f).Error(0)
}
func (m *mockSvc) GetUsage(ctx context.Context, r *dto.GetUsageRequest) (*dto.UsageResponse, error) {
	a := m.Called(ctx, r)
	if a.Get(0) == nil {
		return nil, a.Error(1)
	}
	return a.Get(0).(*dto.UsageResponse), a.Error(1)
}
func (m *mockSvc) GetQuota(ctx context.Context, r *dto.GetQuotaRequest) (*dto.QuotaResponse, error) {
	a := m.Called(ctx, r)
	if a.Get(0) == nil {
		return nil, a.Error(1)
	}
	return a.Get(0).(*dto.QuotaResponse), a.Error(1)
}
func (m *mockSvc) SetQuota(ctx context.Context, r *dto.SetQuotaRequest) (*dto.QuotaResponse, error) {
	a := m.Called(ctx, r)
	if a.Get(0) == nil {
		return nil, a.Error(1)
	}
	return a.Get(0).(*dto.QuotaResponse), a.Error(1)
}

var errBoom = errors.New("boom")

func tdto(id string) *dto.TenantDTO {
	dom := "example.com"
	trial := time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)
	return &dto.TenantDTO{ID: id, Name: "Acme", Slug: "acme", Domain: &dom, Status: "active", TrialEndsAt: &trial, OwnerID: uuid.New().String(), CreatedAt: trial, UpdatedAt: trial}
}
func odto() *dto.OnboardingSessionDTO {
	return &dto.OnboardingSessionDTO{SessionID: "s1", TenantID: uuid.New().String(), CurrentStep: 2, TotalSteps: 5, Steps: []*dto.OnboardingStepDTO{{StepNumber: 1, Name: "Company Info", Data: map[string]string{"k": "v"}}}}
}
func ddto() *dto.DomainVerificationDTO {
	exp := time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC)
	return &dto.DomainVerificationDTO{Domain: "example.com", Status: "verified", VerificationMethod: "dns_txt", VerificationToken: "tok", ExpiresAt: exp}
}
func fdtoMap() map[string]*dto.FeatureFlagDTO {
	return map[string]*dto.FeatureFlagDTO{"beta": {Key: "beta", Name: "Beta", DefaultValue: "true", ValueType: "boolean", Value: "1", TargetingRules: map[string]string{"r": "admin"}}}
}

func codeOf(err error) codes.Code {
	if err == nil {
		return codes.OK
	}
	st, ok := status.FromError(err)
	if !ok {
		return codes.Unknown
	}
	return st.Code()
}

func TestGRPCCreateGetUpdateDeleteList(t *testing.T) {
	ctx := context.Background()
	m := &mockSvc{}
	s := NewTenantServer(m)
	owner := uuid.New().String()
	id := uuid.New().String()

	m.On("CreateTenant", mock.Anything, mock.Anything).Return(tdto(id), nil)
	out, err := s.CreateTenant(ctx, &tenantv1.CreateTenantRequest{Name: "Acme", Slug: "acme", Domain: "example.com", OwnerId: owner})
	require.NoError(t, err)
	assert.Equal(t, "acme", out.Slug)
	assert.Equal(t, "example.com", out.Domain)

	_, err = s.CreateTenant(ctx, &tenantv1.CreateTenantRequest{OwnerId: "bad"})
	assert.Equal(t, codes.InvalidArgument, codeOf(err))

	m.On("GetTenant", mock.Anything, id).Return(tdto(id), nil)
	out, err = s.GetTenant(ctx, &tenantv1.GetTenantRequest{Id: id})
	require.NoError(t, err)
	assert.Equal(t, id, out.Id)

	m.On("UpdateTenant", mock.Anything, id, mock.Anything).Return(tdto(id), nil)
	out, err = s.UpdateTenant(ctx, &tenantv1.UpdateTenantRequest{Id: id, Name: "N", Domain: "d.com", LogoUrl: "http://l", Status: "active"})
	require.NoError(t, err)
	assert.Equal(t, "Acme", out.Name) // from mock DTO

	m.On("DeleteTenant", mock.Anything, id).Return(nil)
	_, err = s.DeleteTenant(ctx, &tenantv1.DeleteTenantRequest{Id: id})
	require.NoError(t, err)

	m.On("ListTenants", mock.Anything, 10, 0).Return([]*dto.TenantDTO{tdto(id)}, 25, nil)
	page := &commonv1.OffsetPaginationRequest{Limit: 10, Offset: 0}
	// field names may differ; construct via reflection-friendly assignment below
	_ = page
	listReq := &tenantv1.ListTenantsRequest{Pagination: page}
	lout, err := s.ListTenants(ctx, listReq)
	require.NoError(t, err)
	assert.Len(t, lout.Tenants, 1)
	assert.Equal(t, int64(25), lout.Pagination.Total)
	assert.True(t, lout.Pagination.HasMore)
}

func TestGRPCOnboardingAndDomain(t *testing.T) {
	ctx := context.Background()
	m := &mockSvc{}
	s := NewTenantServer(m)
	owner := uuid.New().String()

	m.On("StartOnboarding", mock.Anything, mock.Anything).Return(odto(), nil)
	out, err := s.StartOnboarding(ctx, &tenantv1.StartOnboardingRequest{Name: "A", Slug: "a", OwnerId: owner})
	require.NoError(t, err)
	assert.Equal(t, "s1", out.SessionId)
	assert.Len(t, out.Steps, 1)
	_, err = s.StartOnboarding(ctx, &tenantv1.StartOnboardingRequest{OwnerId: "bad"})
	assert.Equal(t, codes.InvalidArgument, codeOf(err))

	m.On("CompleteOnboardingStep", mock.Anything, mock.Anything).Return(odto(), nil)
	out, err = s.CompleteOnboardingStep(ctx, &tenantv1.CompleteOnboardingStepRequest{SessionId: "s1", StepNumber: 1, Data: map[string]string{"k": "v"}})
	require.NoError(t, err)
	assert.Equal(t, int32(2), out.CurrentStep)

	m.On("GetOnboardingStatus", mock.Anything, "s1").Return(odto(), nil)
	_, err = s.GetOnboardingStatus(ctx, &tenantv1.GetOnboardingStatusRequest{SessionId: "s1"})
	require.NoError(t, err)

	m.On("VerifyDomain", mock.Anything, mock.Anything).Return(ddto(), nil)
	dout, err := s.VerifyDomain(ctx, &tenantv1.VerifyDomainRequest{Domain: "example.com", Method: "dns_txt"})
	require.NoError(t, err)
	assert.Equal(t, "verified", dout.Status)

	m.On("GetDomainStatus", mock.Anything, "example.com").Return(ddto(), nil)
	_, err = s.GetDomainStatus(ctx, &tenantv1.GetDomainStatusRequest{Domain: "example.com"})
	require.NoError(t, err)

	m.On("RequestDomainVerification", mock.Anything, mock.Anything).Return(ddto(), nil)
	_, err = s.RequestDomainVerification(ctx, &tenantv1.RequestDomainVerificationRequest{Domain: "example.com"})
	require.NoError(t, err)
}

func TestGRPCFeatureFlagsUsageQuota(t *testing.T) {
	ctx := context.Background()
	m := &mockSvc{}
	s := NewTenantServer(m)
	tid := uuid.New().String()

	m.On("GetFeatureFlags", mock.Anything, tid).Return(fdtoMap(), nil)
	out, err := s.GetFeatureFlags(ctx, &tenantv1.GetFeatureFlagsRequest{TenantId: tid})
	require.NoError(t, err)
	assert.True(t, out.Flags["beta"].DefaultValue)
	assert.True(t, out.Flags["beta"].Value)

	m.On("UpdateFeatureFlags", mock.Anything, tid, mock.Anything).Return(nil)
	uout, err := s.UpdateFeatureFlags(ctx, &tenantv1.UpdateFeatureFlagsRequest{TenantId: tid, Flags: map[string]*tenantv1.FeatureFlag{"beta": {Key: "beta", DefaultValue: true, Value: false}}})
	require.NoError(t, err)
	assert.NotNil(t, uout.Flags["beta"])

	m.On("GetFeatureFlag", mock.Anything, tid, "beta").Return(fdtoMap()["beta"], nil)
	fout, err := s.GetFeatureFlag(ctx, &tenantv1.GetFeatureFlagRequest{TenantId: tid, Key: "beta"})
	require.NoError(t, err)
	assert.Equal(t, "beta", fout.Key)

	// SetFeatureFlagOverride delegates then calls GetFeatureFlag
	m.On("SetFeatureFlagOverride", mock.Anything, tid, "beta", mock.Anything).Return(nil)
	sout, err := s.SetFeatureFlagOverride(ctx, &tenantv1.SetFeatureFlagOverrideRequest{TenantId: tid, Key: "beta", Flag: &tenantv1.FeatureFlag{Key: "beta", DefaultValue: true, Value: true}})
	require.NoError(t, err)
	assert.Equal(t, "beta", sout.Key)

	now := timestamppb.Now()
	m.On("GetUsage", mock.Anything, mock.Anything).Return(&dto.UsageResponse{Metrics: map[string]*dto.UsageMetricDTO{"api_calls": {Metric: "api_calls", Current: 7, Limit: 100, Utilization: 7, Series: []dto.BucketUsage{{Timestamp: 1, Count: 2}}}}}, nil)
	u, err := s.GetUsage(ctx, &tenantv1.GetUsageRequest{TenantId: tid, Metrics: []string{"api_calls"}, WindowStart: now, WindowEnd: now, Buckets: 5})
	require.NoError(t, err)
	assert.Equal(t, int64(7), u.Metrics["api_calls"].Current)
	assert.Len(t, u.Metrics["api_calls"].Series, 1)

	m.On("GetQuota", mock.Anything, mock.Anything).Return(&dto.QuotaResponse{Metrics: map[string]*dto.QuotaMetricDTO{"api_calls": {Metric: "api_calls", Current: 7, Limit: 100, Utilization: 7}}}, nil)
	q, err := s.GetQuota(ctx, &tenantv1.GetQuotaRequest{TenantId: tid, Metrics: []string{"api_calls"}})
	require.NoError(t, err)
	assert.Equal(t, int64(100), q.Metrics["api_calls"].Limit)

	m.On("SetQuota", mock.Anything, mock.Anything).Return(&dto.QuotaResponse{Metrics: map[string]*dto.QuotaMetricDTO{"api_calls": {Metric: "api_calls"}}}, nil)
	q, err = s.SetQuota(ctx, &tenantv1.SetQuotaRequest{TenantId: tid, Quotas: map[string]int64{"api_calls": 100}})
	require.NoError(t, err)
	assert.NotNil(t, q.Metrics["api_calls"])
}

func TestGRPCErrorMapping(t *testing.T) {
	ctx := context.Background()
	cases := []struct {
		err  error
		code codes.Code
	}{
		{service.ErrTenantNotFound, codes.NotFound},
		{service.ErrTenantSlugExists, codes.AlreadyExists},
		{service.ErrTenantDomainExists, codes.AlreadyExists},
		{service.ErrTenantNotActive, codes.FailedPrecondition},
		{service.ErrOnboardingNotFound, codes.NotFound},
		{service.ErrInvalidStep, codes.InvalidArgument},
		{service.ErrDomainNotVerified, codes.FailedPrecondition},
		{service.ErrFeatureFlagNotFound, codes.NotFound},
		{service.ErrQuotaExceeded, codes.ResourceExhausted},
		{errBoom, codes.Internal},
	}
	for _, tc := range cases {
		m := &mockSvc{}
		s := NewTenantServer(m)
		id := uuid.New().String()
		m.On("GetTenant", mock.Anything, id).Return(nil, tc.err)
		_, err := s.GetTenant(ctx, &tenantv1.GetTenantRequest{Id: id})
		assert.Equal(t, tc.code, codeOf(err), "%v", tc.err)
	}
	// helpers
	assert.Equal(t, "", derefString(nil))
	v := "x"
	assert.Equal(t, "x", derefString(&v))
	assert.Nil(t, timestamppbNewPtr(nil))
	assert.NotNil(t, timestamppbNewPtr(&vTime))
	assert.True(t, parseBool("true"))
	assert.True(t, parseBool("1"))
	assert.False(t, parseBool("false"))
	assert.False(t, parseBool(""))
	assert.Empty(t, toOnboardingSteps(nil))
	assert.Empty(t, toBucketUsage(nil))
}

var vTime = time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
