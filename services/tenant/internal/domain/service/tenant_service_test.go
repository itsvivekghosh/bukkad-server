package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/bhukkad/tenant/internal/domain/dto"
	"github.com/bhukkad/tenant/internal/domain/entity"
	"github.com/bhukkad/tenant/internal/domain/repository"
)

var errBoom = errors.New("boom")

type mockTenantRepo struct{ mock.Mock }

func (m *mockTenantRepo) Create(ctx context.Context, t *entity.Tenant) error {
	a := m.Called(ctx, t)
	if t.ID == uuid.Nil {
		t.ID = uuid.New()
	}
	return a.Error(0)
}
func (m *mockTenantRepo) GetByID(ctx context.Context, id uuid.UUID) (*entity.Tenant, error) {
	a := m.Called(ctx, id)
	if a.Get(0) == nil {
		return nil, a.Error(1)
	}
	return a.Get(0).(*entity.Tenant), a.Error(1)
}
func (m *mockTenantRepo) GetBySlug(ctx context.Context, s string) (*entity.Tenant, error) {
	a := m.Called(ctx, s)
	if a.Get(0) == nil {
		return nil, a.Error(1)
	}
	return a.Get(0).(*entity.Tenant), a.Error(1)
}
func (m *mockTenantRepo) GetByDomain(ctx context.Context, d string) (*entity.Tenant, error) {
	a := m.Called(ctx, d)
	if a.Get(0) == nil {
		return nil, a.Error(1)
	}
	return a.Get(0).(*entity.Tenant), a.Error(1)
}
func (m *mockTenantRepo) Update(ctx context.Context, t *entity.Tenant) error { return m.Called(ctx, t).Error(0) }
func (m *mockTenantRepo) Delete(ctx context.Context, id uuid.UUID) error     { return m.Called(ctx, id).Error(0) }
func (m *mockTenantRepo) List(ctx context.Context, l, o int) ([]*entity.Tenant, error) {
	a := m.Called(ctx, l, o)
	if a.Get(0) == nil {
		return nil, a.Error(1)
	}
	return a.Get(0).([]*entity.Tenant), a.Error(1)
}
func (m *mockTenantRepo) GetByOwnerID(ctx context.Context, o uuid.UUID) ([]*entity.Tenant, error) {
	a := m.Called(ctx, o)
	if a.Get(0) == nil {
		return nil, a.Error(1)
	}
	return a.Get(0).([]*entity.Tenant), a.Error(1)
}
func (m *mockTenantRepo) UpdateStatus(ctx context.Context, id uuid.UUID, s string) error {
	return m.Called(ctx, id, s).Error(0)
}
func (m *mockTenantRepo) UpdateSettings(ctx context.Context, id uuid.UUID, s map[string]string) error {
	return m.Called(ctx, id, s).Error(0)
}
func (m *mockTenantRepo) UpdateFeatureFlags(ctx context.Context, id uuid.UUID, f map[string]string) error {
	return m.Called(ctx, id, f).Error(0)
}

type mockOnboardingRepo struct{ mock.Mock }

func (m *mockOnboardingRepo) CreateSession(ctx context.Context, s *entity.OnboardingSession) error {
	return m.Called(ctx, s).Error(0)
}
func (m *mockOnboardingRepo) GetSession(ctx context.Context, id string) (*entity.OnboardingSession, error) {
	a := m.Called(ctx, id)
	if a.Get(0) == nil {
		return nil, a.Error(1)
	}
	return a.Get(0).(*entity.OnboardingSession), a.Error(1)
}
func (m *mockOnboardingRepo) UpdateSession(ctx context.Context, s *entity.OnboardingSession) error {
	return m.Called(ctx, s).Error(0)
}
func (m *mockOnboardingRepo) GetSessionByTenantID(ctx context.Context, id uuid.UUID) (*entity.OnboardingSession, error) {
	a := m.Called(ctx, id)
	if a.Get(0) == nil {
		return nil, a.Error(1)
	}
	return a.Get(0).(*entity.OnboardingSession), a.Error(1)
}

type mockDomainRepo struct{ mock.Mock }

func (m *mockDomainRepo) Create(ctx context.Context, v *entity.DomainVerification) error {
	return m.Called(ctx, v).Error(0)
}
func (m *mockDomainRepo) GetByDomain(ctx context.Context, d string) (*entity.DomainVerification, error) {
	a := m.Called(ctx, d)
	if a.Get(0) == nil {
		return nil, a.Error(1)
	}
	return a.Get(0).(*entity.DomainVerification), a.Error(1)
}
func (m *mockDomainRepo) GetByToken(ctx context.Context, t string) (*entity.DomainVerification, error) {
	a := m.Called(ctx, t)
	if a.Get(0) == nil {
		return nil, a.Error(1)
	}
	return a.Get(0).(*entity.DomainVerification), a.Error(1)
}
func (m *mockDomainRepo) Update(ctx context.Context, v *entity.DomainVerification) error {
	return m.Called(ctx, v).Error(0)
}
func (m *mockDomainRepo) Delete(ctx context.Context, d string) error { return m.Called(ctx, d).Error(0) }
func (m *mockDomainRepo) ListByTenant(ctx context.Context, id uuid.UUID) ([]*entity.DomainVerification, error) {
	a := m.Called(ctx, id)
	if a.Get(0) == nil {
		return nil, a.Error(1)
	}
	return a.Get(0).([]*entity.DomainVerification), a.Error(1)
}

type mockFlagRepo struct{ mock.Mock }

func (m *mockFlagRepo) Create(ctx context.Context, f *entity.FeatureFlag) error {
	return m.Called(ctx, f).Error(0)
}
func (m *mockFlagRepo) GetByID(ctx context.Context, id uuid.UUID) (*entity.FeatureFlag, error) {
	a := m.Called(ctx, id)
	if a.Get(0) == nil {
		return nil, a.Error(1)
	}
	return a.Get(0).(*entity.FeatureFlag), a.Error(1)
}
func (m *mockFlagRepo) GetByKey(ctx context.Context, tid uuid.UUID, k string) (*entity.FeatureFlag, error) {
	a := m.Called(ctx, tid, k)
	if a.Get(0) == nil {
		return nil, a.Error(1)
	}
	return a.Get(0).(*entity.FeatureFlag), a.Error(1)
}
func (m *mockFlagRepo) GetByTenant(ctx context.Context, tid uuid.UUID) ([]*entity.FeatureFlag, error) {
	a := m.Called(ctx, tid)
	if a.Get(0) == nil {
		return nil, a.Error(1)
	}
	return a.Get(0).([]*entity.FeatureFlag), a.Error(1)
}
func (m *mockFlagRepo) Update(ctx context.Context, f *entity.FeatureFlag) error {
	return m.Called(ctx, f).Error(0)
}
func (m *mockFlagRepo) Delete(ctx context.Context, id uuid.UUID) error {
	return m.Called(ctx, id).Error(0)
}
func (m *mockFlagRepo) BulkUpdate(ctx context.Context, tid uuid.UUID, flags map[string]*entity.FeatureFlag) error {
	return m.Called(ctx, tid, flags).Error(0)
}

type mockUsageRepo struct{ mock.Mock }

func (m *mockUsageRepo) Increment(ctx context.Context, tid uuid.UUID, metric string, count int64, w time.Duration) (int64, error) {
	a := m.Called(ctx, tid, metric, count, w)
	return a.Get(0).(int64), a.Error(1)
}
func (m *mockUsageRepo) GetCurrentUsage(ctx context.Context, tid uuid.UUID, metric string, w time.Duration) (int64, error) {
	a := m.Called(ctx, tid, metric, w)
	return a.Get(0).(int64), a.Error(1)
}
func (m *mockUsageRepo) GetUsageSeries(ctx context.Context, tid uuid.UUID, metric string, w time.Duration, b int) ([]repository.BucketUsage, error) {
	a := m.Called(ctx, tid, metric, w, b)
	if a.Get(0) == nil {
		return nil, a.Error(1)
	}
	return a.Get(0).([]repository.BucketUsage), a.Error(1)
}
func (m *mockUsageRepo) CheckQuota(ctx context.Context, tid uuid.UUID, metric string, limit int64, w time.Duration) (bool, int64, error) {
	a := m.Called(ctx, tid, metric, limit, w)
	return a.Bool(0), a.Get(1).(int64), a.Error(2)
}

type fixture struct {
	svc   TenantService
	impl  *tenantService
	tr    *mockTenantRepo
	ob    *mockOnboardingRepo
	dv    *mockDomainRepo
	ff    *mockFlagRepo
	usage *mockUsageRepo
}

func newFixture() *fixture {
	tr, ob, dv, ff, us := &mockTenantRepo{}, &mockOnboardingRepo{}, &mockDomainRepo{}, &mockFlagRepo{}, &mockUsageRepo{}
	impl := &tenantService{tenantRepo: tr, onboardingRepo: ob, domainVerifyRepo: dv, featureFlagRepo: ff, usageRepo: us}
	return &fixture{svc: impl, impl: impl, tr: tr, ob: ob, dv: dv, ff: ff, usage: us}
}

func sampleTenant() *entity.Tenant {
	dom := "example.com"
	return &entity.Tenant{Name: "Acme", Slug: "acme", Domain: &dom, Status: entity.TenantStatusActive, Settings: entity.StringMap{"a": "1"}, OwnerID: uuid.New()}
}

func TestCreateTenantSuccess(t *testing.T) {
	f := newFixture()
	f.tr.On("GetBySlug", mock.Anything, "acme").Return(nil, errBoom)
	f.tr.On("GetByDomain", mock.Anything, "example.com").Return(nil, errBoom)
	f.tr.On("Create", mock.Anything, mock.Anything).Return(nil)
	f.ob.On("CreateSession", mock.Anything, mock.Anything).Return(nil)
	out, err := f.svc.CreateTenant(context.Background(), &CreateTenantRequest{Name: "Acme", Slug: "acme", Domain: "example.com", OwnerID: uuid.New(), Settings: map[string]string{"x": "y"}})
	require.NoError(t, err)
	assert.Equal(t, "acme", out.Slug)
	assert.NotNil(t, out.TrialEndsAt)
}

func TestCreateTenantErrors(t *testing.T) {
	ctx := context.Background()
	f := newFixture()
	_, err := f.svc.CreateTenant(ctx, &CreateTenantRequest{Domain: "bad_domain!"})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "invalid domain format")

	f2 := newFixture()
	existing := sampleTenant()
	f2.tr.On("GetBySlug", mock.Anything, "acme").Return(existing, nil)
	_, err = f2.svc.CreateTenant(ctx, &CreateTenantRequest{Slug: "acme"})
	assert.ErrorIs(t, err, ErrTenantSlugExists)

	f3 := newFixture()
	f3.tr.On("GetBySlug", mock.Anything, mock.Anything).Return(nil, errBoom)
	f3.tr.On("GetByDomain", mock.Anything, "example.com").Return(existing, nil)
	_, err = f3.svc.CreateTenant(ctx, &CreateTenantRequest{Slug: "new", Domain: "example.com"})
	assert.ErrorIs(t, err, ErrTenantDomainExists)

	f4 := newFixture()
	f4.tr.On("GetBySlug", mock.Anything, mock.Anything).Return(nil, errBoom)
	f4.tr.On("GetByDomain", mock.Anything, mock.Anything).Return(nil, errBoom)
	f4.tr.On("Create", mock.Anything, mock.Anything).Return(errBoom)
	_, err = f4.svc.CreateTenant(ctx, &CreateTenantRequest{Slug: "x"})
	assert.ErrorIs(t, err, errBoom)

	// onboarding session creation failure propagates
	f5 := newFixture()
	f5.tr.On("GetBySlug", mock.Anything, mock.Anything).Return(nil, errBoom)
	f5.tr.On("Create", mock.Anything, mock.Anything).Return(nil)
	f5.ob.On("CreateSession", mock.Anything, mock.Anything).Return(errBoom)
	_, err = f5.svc.CreateTenant(ctx, &CreateTenantRequest{Slug: "y"})
	assert.ErrorIs(t, err, errBoom)
}

func TestGetTenantVariants(t *testing.T) {
	ctx := context.Background()
	f := newFixture()
	tn := sampleTenant()
	tn.ID = uuid.New()
	f.tr.On("GetByID", mock.Anything, tn.ID).Return(tn, nil)
	f.tr.On("GetBySlug", mock.Anything, "acme").Return(tn, nil)
	f.tr.On("GetByDomain", mock.Anything, "example.com").Return(tn, nil)
	out, err := f.svc.GetTenant(ctx, tn.ID.String())
	require.NoError(t, err)
	assert.Equal(t, "Acme", out.Name)
	out, err = f.svc.GetTenantBySlug(ctx, "acme")
	require.NoError(t, err)
	assert.Equal(t, tn.ID.String(), out.ID)
	out, err = f.svc.GetTenantByDomain(ctx, "example.com")
	require.NoError(t, err)
	assert.Equal(t, "example.com", *out.Domain)

	_, err = f.svc.GetTenant(ctx, "not-uuid")
	assert.ErrorIs(t, err, ErrTenantNotFound)
	f2 := newFixture()
	f2.tr.On("GetByID", mock.Anything, mock.Anything).Return(nil, errBoom)
	f2.tr.On("GetBySlug", mock.Anything, mock.Anything).Return(nil, errBoom)
	f2.tr.On("GetByDomain", mock.Anything, mock.Anything).Return(nil, errBoom)
	_, err = f2.svc.GetTenant(ctx, uuid.New().String())
	assert.ErrorIs(t, err, ErrTenantNotFound)
	_, err = f2.svc.GetTenantBySlug(ctx, "x")
	assert.ErrorIs(t, err, ErrTenantNotFound)
	_, err = f2.svc.GetTenantByDomain(ctx, "x.com")
	assert.ErrorIs(t, err, ErrTenantNotFound)
}

func TestUpdateAndDeleteTenant(t *testing.T) {
	ctx := context.Background()
	f := newFixture()
	tn := sampleTenant()
	f.tr.On("GetByID", mock.Anything, tn.ID).Return(tn, nil)
	f.tr.On("GetByDomain", mock.Anything, "new.com").Return(nil, errBoom)
	f.tr.On("Update", mock.Anything, mock.Anything).Return(nil)
	logo := "http://x/logo.png"
	out, err := f.svc.UpdateTenant(ctx, tn.ID.String(), &UpdateTenantRequest{Name: "NewName", Domain: "new.com", LogoURL: logo, Status: "suspended", Settings: map[string]string{"b": "2"}, FeatureFlags: map[string]string{"f": "1"}})
	require.NoError(t, err)
	assert.Equal(t, "NewName", out.Name)
	assert.Equal(t, "suspended", out.Status)

	// domain conflict with other tenant
	f2 := newFixture()
	tn2 := sampleTenant()
	other := sampleTenant()
	other.ID = uuid.New()
	f2.tr.On("GetByID", mock.Anything, tn2.ID).Return(tn2, nil)
	f2.tr.On("GetByDomain", mock.Anything, "taken.com").Return(other, nil)
	_, err = f2.svc.UpdateTenant(ctx, tn2.ID.String(), &UpdateTenantRequest{Domain: "taken.com"})
	assert.ErrorIs(t, err, ErrTenantDomainExists)

	_, err = f.svc.UpdateTenant(ctx, "bad", &UpdateTenantRequest{})
	assert.ErrorIs(t, err, ErrTenantNotFound)

	f3 := newFixture()
	f3.tr.On("GetByID", mock.Anything, mock.Anything).Return(nil, errBoom)
	_, err = f3.svc.UpdateTenant(ctx, uuid.New().String(), &UpdateTenantRequest{})
	assert.ErrorIs(t, err, ErrTenantNotFound)

	f4 := newFixture()
	tn4 := sampleTenant()
	f4.tr.On("GetByID", mock.Anything, tn4.ID).Return(tn4, nil)
	f4.tr.On("Update", mock.Anything, mock.Anything).Return(errBoom)
	_, err = f4.svc.UpdateTenant(ctx, tn4.ID.String(), &UpdateTenantRequest{Name: "z"})
	assert.ErrorIs(t, err, errBoom)

	f5 := newFixture()
	f5.tr.On("Delete", mock.Anything, mock.Anything).Return(nil)
	require.NoError(t, f5.svc.DeleteTenant(ctx, uuid.New().String()))
	assert.ErrorIs(t, f5.svc.DeleteTenant(ctx, "bad"), ErrTenantNotFound)
}

func TestListAndByOwner(t *testing.T) {
	ctx := context.Background()
	f := newFixture()
	f.tr.On("List", mock.Anything, 10, 0).Return([]*entity.Tenant{sampleTenant()}, nil)
	f.tr.On("GetByOwnerID", mock.Anything, mock.Anything).Return([]*entity.Tenant{sampleTenant()}, nil)
	out, total, err := f.svc.ListTenants(ctx, 10, 0)
	require.NoError(t, err)
	assert.Equal(t, 1, total)
	assert.Len(t, out, 1)
	out2, err := f.svc.GetTenantByOwner(ctx, uuid.New())
	require.NoError(t, err)
	assert.Len(t, out2, 1)

	f2 := newFixture()
	f2.tr.On("List", mock.Anything, mock.Anything, mock.Anything).Return(nil, errBoom)
	f2.tr.On("GetByOwnerID", mock.Anything, mock.Anything).Return(nil, errBoom)
	_, _, err = f2.svc.ListTenants(ctx, 1, 0)
	assert.ErrorIs(t, err, errBoom)
	_, err = f2.svc.GetTenantByOwner(ctx, uuid.New())
	assert.ErrorIs(t, err, errBoom)
}

func TestOnboardingFlow(t *testing.T) {
	ctx := context.Background()
	f := newFixture()
	f.tr.On("Create", mock.Anything, mock.Anything).Return(nil)
	f.ob.On("CreateSession", mock.Anything, mock.Anything).Return(nil)
	sess, err := f.svc.StartOnboarding(ctx, &StartOnboardingRequest{Name: "A", Slug: "a", OwnerID: uuid.New()})
	require.NoError(t, err)
	assert.Equal(t, 5, sess.TotalSteps)
	assert.Len(t, sess.Steps, 5)

	f2 := newFixture()
	f2.tr.On("Create", mock.Anything, mock.Anything).Return(errBoom)
	_, err = f2.svc.StartOnboarding(ctx, &StartOnboardingRequest{})
	assert.ErrorIs(t, err, errBoom)

	// complete steps
	steps := make([]*entity.OnboardingStep, 5)
	for i := range steps {
		steps[i] = &entity.OnboardingStep{StepNumber: entity.OnboardingStepNumber(i + 1)}
	}
	session := &entity.OnboardingSession{SessionID: "s1", TenantID: uuid.New(), CurrentStep: 1, TotalSteps: 5, Steps: steps}
	f3 := newFixture()
	f3.ob.On("GetSession", mock.Anything, "s1").Return(session, nil)
	f3.ob.On("UpdateSession", mock.Anything, mock.Anything).Return(nil)
	out, err := f3.svc.CompleteOnboardingStep(ctx, &CompleteOnboardingStepRequest{SessionID: "s1", Step: 1, Data: map[string]string{"k": "v"}})
	require.NoError(t, err)
	assert.Equal(t, 2, out.CurrentStep)
	assert.True(t, out.Steps[0].Completed)
	assert.Equal(t, "v", out.Steps[0].Data["k"])

	// invalid steps
	_, err = f3.svc.CompleteOnboardingStep(ctx, &CompleteOnboardingStepRequest{SessionID: "s1", Step: 99})
	assert.ErrorIs(t, err, ErrInvalidStep)
	_, err = f3.svc.CompleteOnboardingStep(ctx, &CompleteOnboardingStepRequest{SessionID: "s1", Step: 3}) // current is now 2
	assert.ErrorIs(t, err, ErrInvalidStep)

	// last step activates tenant
	session.CurrentStep = 5
	f3.tr.On("GetByID", mock.Anything, session.TenantID).Return(sampleTenant(), nil)
	f3.tr.On("Update", mock.Anything, mock.Anything).Return(nil)
	out, err = f3.svc.CompleteOnboardingStep(ctx, &CompleteOnboardingStepRequest{SessionID: "s1", Step: 5})
	require.NoError(t, err)
	assert.NotNil(t, out.CompletedAt)

	// not found + update error
	f4 := newFixture()
	f4.ob.On("GetSession", mock.Anything, mock.Anything).Return(nil, errBoom)
	_, err = f4.svc.CompleteOnboardingStep(ctx, &CompleteOnboardingStepRequest{SessionID: "x", Step: 1})
	assert.ErrorIs(t, err, ErrOnboardingNotFound)
	_, err = f4.svc.GetOnboardingStatus(ctx, "x")
	assert.ErrorIs(t, err, ErrOnboardingNotFound)

	f5 := newFixture()
	s5 := &entity.OnboardingSession{SessionID: "s5", CurrentStep: 1, TotalSteps: 5, Steps: steps}
	f5.ob.On("GetSession", mock.Anything, "s5").Return(s5, nil)
	f5.ob.On("UpdateSession", mock.Anything, mock.Anything).Return(errBoom)
	_, err = f5.svc.CompleteOnboardingStep(ctx, &CompleteOnboardingStepRequest{SessionID: "s5", Step: 1})
	assert.ErrorIs(t, err, errBoom)
	f5.ob.On("GetSession", mock.Anything, "ok").Return(s5, nil)
	out, err = f5.svc.GetOnboardingStatus(ctx, "ok")
	require.NoError(t, err)
	assert.Equal(t, "s5", out.SessionID)
}

func TestDomainVerificationFlow(t *testing.T) {
	ctx := context.Background()
	// verify fails (DNS lookup will fail for .invalid-ish / nonexistent)
	f := newFixture()
	v := &entity.DomainVerification{Domain: "nonexistent-domain-xyz.invalid", VerificationToken: "tok", Status: entity.VerificationStatusPending}
	f.dv.On("GetByDomain", mock.Anything, v.Domain).Return(v, nil)
	f.dv.On("Update", mock.Anything, mock.Anything).Return(nil)
	_, err := f.svc.VerifyDomain(ctx, &VerifyDomainRequest{Domain: v.Domain, Method: "dns_txt"})
	assert.ErrorIs(t, err, ErrDomainNotVerified)
	assert.Equal(t, entity.VerificationStatusFailed, v.Status)

	_, err = f.svc.VerifyDomain(ctx, &VerifyDomainRequest{Domain: v.Domain, Method: "http"})
	assert.ErrorIs(t, err, ErrDomainNotVerified)
	_, err = f.svc.VerifyDomain(ctx, &VerifyDomainRequest{Domain: v.Domain, Method: "dns_cname"})
	assert.ErrorIs(t, err, ErrDomainNotVerified)
	_, err = f.svc.VerifyDomain(ctx, &VerifyDomainRequest{Domain: v.Domain, Method: "unknown"})
	assert.ErrorIs(t, err, ErrDomainNotVerified)

	f2 := newFixture()
	f2.dv.On("GetByDomain", mock.Anything, mock.Anything).Return(nil, errBoom)
	_, err = f2.svc.VerifyDomain(ctx, &VerifyDomainRequest{Domain: "x.com", Method: "http"})
	assert.ErrorIs(t, err, ErrDomainNotVerified)
	_, err = f2.svc.GetDomainStatus(ctx, "x.com")
	assert.ErrorIs(t, err, ErrDomainNotVerified)

	// request: exists
	f3 := newFixture()
	f3.dv.On("GetByDomain", mock.Anything, "example.com").Return(&entity.DomainVerification{Domain: "example.com", VerificationToken: "t1"}, nil)
	out, err := f3.svc.RequestDomainVerification(ctx, &RequestDomainVerificationRequest{Domain: "example.com"})
	require.NoError(t, err)
	assert.Equal(t, "t1", out.VerificationToken)
	out, err = f3.svc.GetDomainStatus(ctx, "example.com")
	require.NoError(t, err)
	assert.Equal(t, "example.com", out.Domain)

	// request: create new + create error
	f4 := newFixture()
	f4.dv.On("GetByDomain", mock.Anything, mock.Anything).Return(nil, errBoom)
	f4.dv.On("Create", mock.Anything, mock.Anything).Return(nil)
	out, err = f4.svc.RequestDomainVerification(ctx, &RequestDomainVerificationRequest{Domain: "new.com"})
	require.NoError(t, err)
	assert.NotEmpty(t, out.VerificationToken)
	assert.Equal(t, string(entity.VerificationStatusPending), out.Status)

	f5 := newFixture()
	f5.dv.On("GetByDomain", mock.Anything, mock.Anything).Return(nil, errBoom)
	f5.dv.On("Create", mock.Anything, mock.Anything).Return(errBoom)
	_, err = f5.svc.RequestDomainVerification(ctx, &RequestDomainVerificationRequest{Domain: "new.com"})
	assert.ErrorIs(t, err, errBoom)
}

func TestFeatureFlagsFlow(t *testing.T) {
	ctx := context.Background()
	tid := uuid.New()
	flagEnt := &entity.FeatureFlag{Key: "beta", Name: "Beta", DefaultValue: "false", ValueType: "boolean", Value: "true"}
	f := newFixture()
	f.ff.On("GetByTenant", mock.Anything, tid).Return([]*entity.FeatureFlag{flagEnt}, nil)
	out, err := f.svc.GetFeatureFlags(ctx, tid.String())
	require.NoError(t, err)
	assert.Equal(t, "true", out["beta"].Value)
	_, err = f.svc.GetFeatureFlags(ctx, "bad")
	assert.ErrorContains(t, err, "invalid tenant ID")

	f2 := newFixture()
	f2.ff.On("GetByTenant", mock.Anything, mock.Anything).Return(nil, errBoom)
	_, err = f2.svc.GetFeatureFlags(ctx, tid.String())
	assert.ErrorIs(t, err, errBoom)

	// update
	f3 := newFixture()
	f3.ff.On("BulkUpdate", mock.Anything, tid, mock.Anything).Return(nil)
	require.NoError(t, f3.svc.UpdateFeatureFlags(ctx, tid.String(), map[string]*dto.FeatureFlagDTO{"beta": {Key: "beta", Value: "true"}}))
	assert.ErrorContains(t, f3.svc.UpdateFeatureFlags(ctx, "bad", nil), "invalid tenant ID")

	// get one
	f4 := newFixture()
	f4.ff.On("GetByKey", mock.Anything, tid, "beta").Return(flagEnt, nil)
	one, err := f4.svc.GetFeatureFlag(ctx, tid.String(), "beta")
	require.NoError(t, err)
	assert.Equal(t, "beta", one.Key)
	_, err = f4.svc.GetFeatureFlag(ctx, "bad", "beta")
	assert.ErrorContains(t, err, "invalid tenant ID")
	f5 := newFixture()
	f5.ff.On("GetByKey", mock.Anything, mock.Anything, mock.Anything).Return(nil, errBoom)
	_, err = f5.svc.GetFeatureFlag(ctx, tid.String(), "x")
	assert.ErrorIs(t, err, ErrFeatureFlagNotFound)

	// override: create path
	f6 := newFixture()
	f6.ff.On("GetByKey", mock.Anything, mock.Anything, mock.Anything).Return(nil, errBoom)
	f6.ff.On("Create", mock.Anything, mock.Anything).Return(nil)
	require.NoError(t, f6.svc.SetFeatureFlagOverride(ctx, tid.String(), "beta", &dto.FeatureFlagDTO{Key: "beta"}))
	// override: update path
	f7 := newFixture()
	existing := *flagEnt
	existing.ID = uuid.New()
	f7.ff.On("GetByKey", mock.Anything, mock.Anything, mock.Anything).Return(&existing, nil)
	f7.ff.On("Update", mock.Anything, mock.Anything).Return(nil)
	require.NoError(t, f7.svc.SetFeatureFlagOverride(ctx, tid.String(), "beta", &dto.FeatureFlagDTO{}))
	assert.ErrorContains(t, f7.svc.SetFeatureFlagOverride(ctx, "bad", "k", &dto.FeatureFlagDTO{}), "invalid tenant ID")
}

func TestUsageQuotaFlow(t *testing.T) {
	ctx := context.Background()
	tid := uuid.New()
	now := time.Now()
	f := newFixture()
	f.usage.On("GetCurrentUsage", mock.Anything, tid, "api_calls", mock.Anything).Return(int64(42), nil)
	f.usage.On("GetUsageSeries", mock.Anything, tid, "api_calls", mock.Anything, 5).Return([]repository.BucketUsage{{Timestamp: 1, Count: 2}}, nil)
	resp, err := f.svc.GetUsage(ctx, &dto.GetUsageRequest{TenantID: tid.String(), Metrics: []string{"api_calls"}, WindowStart: now.Add(-time.Hour), WindowEnd: now, Buckets: 5})
	require.NoError(t, err)
	assert.Equal(t, int64(42), resp.Metrics["api_calls"].Current)

	_, err = f.svc.GetUsage(ctx, &dto.GetUsageRequest{TenantID: "bad"})
	assert.ErrorContains(t, err, "invalid tenant ID")
	_, err = f.svc.GetQuota(ctx, &dto.GetQuotaRequest{TenantID: "bad"})
	assert.ErrorContains(t, err, "invalid tenant ID")

	// default metrics + usage error skipped
	f2 := newFixture()
	f2.usage.On("GetCurrentUsage", mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return(int64(0), errBoom)
	resp2, err := f2.svc.GetUsage(ctx, &dto.GetUsageRequest{TenantID: tid.String(), WindowStart: now, WindowEnd: now})
	require.NoError(t, err)
	assert.Empty(t, resp2.Metrics)

	// quota defaults
	f3 := newFixture()
	f3.usage.On("GetCurrentUsage", mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return(int64(50000), nil)
	q, err := f3.svc.GetQuota(ctx, &dto.GetQuotaRequest{TenantID: tid.String()})
	require.NoError(t, err)
	assert.Equal(t, int64(100000), q.Metrics["api_calls"].Limit)
	assert.Equal(t, int64(10000), q.Metrics["orders"].Limit)
	assert.Equal(t, int64(100*1024*1024*1024), q.Metrics["bandwidth"].Limit)
	q2, err := f3.svc.SetQuota(ctx, &dto.SetQuotaRequest{TenantID: tid.String(), Quotas: map[string]int64{"api_calls": 5}})
	require.NoError(t, err)
	assert.NotNil(t, q2.Metrics["api_calls"])

	assert.Equal(t, int64(10000), f.impl.getQuotaLimit(tid, "unknown_metric"))
	assert.NotEmpty(t, generateToken())
	assert.False(t, f.impl.verifyHTTP("example.com", "tok"))
	assert.False(t, f.impl.verifyDNSTXT("nonexistent-domain-xyz.invalid", "tok"))
	assert.False(t, f.impl.verifyDNSCNAME("nonexistent-domain-xyz.invalid", "tok"))
}
