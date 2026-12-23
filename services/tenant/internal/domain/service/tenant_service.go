package service

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"net"
	"regexp"
	"strings"
	"time"

	"github.com/bhukkad/platform/metering"
	"github.com/bhukkad/tenant/internal/domain/dto"
	"github.com/bhukkad/tenant/internal/domain/entity"
	"github.com/bhukkad/tenant/internal/domain/repository"
	"github.com/google/uuid"
)

type tenantService struct {
	tenantRepo       repository.TenantRepository
	onboardingRepo   repository.OnboardingRepository
	domainVerifyRepo repository.DomainVerificationRepository
	featureFlagRepo  repository.FeatureFlagRepository
	usageRepo        repository.UsageRepository
	meteringSvc      *metering.RollingWindowMetering
}

func NewTenantService(
	tenantRepo repository.TenantRepository,
	onboardingRepo repository.OnboardingRepository,
	domainVerifyRepo repository.DomainVerificationRepository,
	featureFlagRepo repository.FeatureFlagRepository,
	usageRepo repository.UsageRepository,
	meteringSvc *metering.RollingWindowMetering,
) TenantService {
	return &tenantService{
		tenantRepo:       tenantRepo,
		onboardingRepo:   onboardingRepo,
		domainVerifyRepo: domainVerifyRepo,
		featureFlagRepo:  featureFlagRepo,
		usageRepo:        usageRepo,
		meteringSvc:      meteringSvc,
	}
}

var domainRe = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9\-]*(\.[a-zA-Z0-9][a-zA-Z0-9\-]*)+$`)

func (s *tenantService) CreateTenant(ctx context.Context, req *CreateTenantRequest) (*dto.TenantDTO, error) {
	if req.Domain != "" && !domainRe.MatchString(req.Domain) {
		return nil, errors.New("invalid domain format")
	}
	// Check if slug exists
	existing, err := s.tenantRepo.GetBySlug(ctx, req.Slug)
	if err == nil && existing != nil {
		return nil, ErrTenantSlugExists
	}

	// Check if domain exists
	if req.Domain != "" {
		existing, err := s.tenantRepo.GetByDomain(ctx, req.Domain)
		if err == nil && existing != nil {
			return nil, ErrTenantDomainExists
		}
	}

	tenant := &entity.Tenant{
		Name:         req.Name,
		Slug:         req.Slug,
		Domain:       &req.Domain,
		Status:       entity.TenantStatusPending,
		Settings:     entity.StringMap(req.Settings),
		FeatureFlags: entity.StringMap(req.FeatureFlags),
		OwnerID:      req.OwnerID,
		TrialEndsAt:  nil,
	}

	// Set trial end date (14 days)
	trialEndsAt := time.Now().Add(14 * 24 * time.Hour)
	tenant.TrialEndsAt = &trialEndsAt

	if err := s.tenantRepo.Create(ctx, tenant); err != nil {
		return nil, err
	}

	// Start onboarding session for the tenant just created.
	// BUG FIX: previously this called StartOnboarding, which tries to create
	// a SECOND tenant with the same slug -> duplicate-key 500 and an orphan
	// tenant row. Reuse the created tenant instead.
	if _, errStart := s.createOnboardingSession(ctx, tenant); errStart != nil {
		return nil, errStart
	}

	return s.toTenantDTO(tenant), nil
}

// createOnboardingSession creates an onboarding session (with default steps)
// for an already-persisted tenant.
func (s *tenantService) createOnboardingSession(ctx context.Context, tenant *entity.Tenant) (*dto.OnboardingSessionDTO, error) {
	session := &entity.OnboardingSession{
		SessionID:   uuid.New().String(),
		TenantID:    tenant.ID,
		CurrentStep: 1,
		TotalSteps:  5,
		Steps: []*entity.OnboardingStep{
			{StepNumber: 1, Name: "Company Info", Description: "Enter your company information", Required: true},
			{StepNumber: 2, Name: "Domain", Description: "Verify your domain", Required: true},
			{StepNumber: 3, Name: "Plan", Description: "Select your plan", Required: true},
			{StepNumber: 4, Name: "Features", Description: "Configure features", Required: false},
			{StepNumber: 5, Name: "Complete", Description: "Complete onboarding", Required: true},
		},
		StartedAt: time.Now(),
	}

	if err := s.onboardingRepo.CreateSession(ctx, session); err != nil {
		return nil, err
	}

	return s.toOnboardingDTO(session), nil
}

func (s *tenantService) toTenantDTO(t *entity.Tenant) *dto.TenantDTO {
	if t == nil {
		return nil
	}
	return &dto.TenantDTO{
		ID:             t.ID.String(),
		Name:           t.Name,
		Slug:           t.Slug,
		Domain:         t.Domain,
		LogoURL:        t.LogoURL,
		Status:         string(t.Status),
		Settings:       map[string]string(t.Settings),
		FeatureFlags:   map[string]string(t.FeatureFlags),
		BillingEmail:   t.BillingEmail,
		TrialEndsAt:    t.TrialEndsAt,
		SubscriptionID: t.SubscriptionID,
		OwnerID:        t.OwnerID.String(),
		CreatedAt:      t.CreatedAt,
		UpdatedAt:      t.UpdatedAt,
	}
}

func (s *tenantService) toFeatureFlagDTO(f *entity.FeatureFlag) *dto.FeatureFlagDTO {
	return &dto.FeatureFlagDTO{
		Key:            f.Key,
		Name:           f.Name,
		Description:    f.Description,
		DefaultValue:   f.DefaultValue,
		ValueType:      string(f.ValueType),
		Overridden:     f.Overridden,
		Value:          f.Value,
		TargetingRules: f.TargetingRules,
	}
}

func (s *tenantService) GetTenant(ctx context.Context, id string) (*dto.TenantDTO, error) {
	tenantID, err := uuid.Parse(id)
	if err != nil {
		return nil, ErrTenantNotFound
	}

	tenant, err := s.tenantRepo.GetByID(ctx, tenantID)
	if err != nil {
		return nil, ErrTenantNotFound
	}

	return s.toTenantDTO(tenant), nil
}

func (s *tenantService) GetTenantBySlug(ctx context.Context, slug string) (*dto.TenantDTO, error) {
	tenant, err := s.tenantRepo.GetBySlug(ctx, slug)
	if err != nil {
		return nil, ErrTenantNotFound
	}
	return s.toTenantDTO(tenant), nil
}

func (s *tenantService) GetTenantByDomain(ctx context.Context, domain string) (*dto.TenantDTO, error) {
	tenant, err := s.tenantRepo.GetByDomain(ctx, domain)
	if err != nil {
		return nil, ErrTenantNotFound
	}
	return s.toTenantDTO(tenant), nil
}

func (s *tenantService) UpdateTenant(ctx context.Context, id string, req *UpdateTenantRequest) (*dto.TenantDTO, error) {
	tenantID, err := uuid.Parse(id)
	if err != nil {
		return nil, ErrTenantNotFound
	}

	tenant, err := s.tenantRepo.GetByID(ctx, tenantID)
	if err != nil {
		return nil, ErrTenantNotFound
	}

	// Update fields if provided
	if req.Name != "" {
		tenant.Name = req.Name
	}
	if req.Domain != "" {
		// Check if domain is already taken by another tenant
		existing, err := s.tenantRepo.GetByDomain(ctx, req.Domain)
		if err == nil && existing != nil && existing.ID != tenantID {
			return nil, ErrTenantDomainExists
		}
		tenant.Domain = &req.Domain
	}
	if req.LogoURL != "" {
		tenant.LogoURL = &req.LogoURL
	}
	if req.Status != "" {
		tenant.Status = entity.TenantStatus(req.Status)
	}
	if req.Settings != nil {
		tenant.Settings = entity.StringMap(req.Settings)
	}
	if req.FeatureFlags != nil {
		tenant.FeatureFlags = entity.StringMap(req.FeatureFlags)
	}

	if err := s.tenantRepo.Update(ctx, tenant); err != nil {
		return nil, err
	}

	return s.toTenantDTO(tenant), nil
}

func (s *tenantService) DeleteTenant(ctx context.Context, id string) error {
	tenantID, err := uuid.Parse(id)
	if err != nil {
		return ErrTenantNotFound
	}
	return s.tenantRepo.Delete(ctx, tenantID)
}

func (s *tenantService) ListTenants(ctx context.Context, limit, offset int) ([]*dto.TenantDTO, int, error) {
	tenants, err := s.tenantRepo.List(ctx, limit, offset)
	if err != nil {
		return nil, 0, err
	}

	dtos := make([]*dto.TenantDTO, len(tenants))
	for i, t := range tenants {
		dtos[i] = s.toTenantDTO(t)
	}

	// For total count, we'd need a separate count query
	return dtos, len(dtos), nil
}

func (s *tenantService) GetTenantByOwner(ctx context.Context, ownerID uuid.UUID) ([]*dto.TenantDTO, error) {
	tenants, err := s.tenantRepo.GetByOwnerID(ctx, ownerID)
	if err != nil {
		return nil, err
	}

	dtos := make([]*dto.TenantDTO, len(tenants))
	for i, t := range tenants {
		dtos[i] = s.toTenantDTO(t)
	}
	return dtos, nil
}

func (s *tenantService) StartOnboarding(ctx context.Context, req *StartOnboardingRequest) (*dto.OnboardingSessionDTO, error) {
	// Create tenant
	tenant := &entity.Tenant{
		Name:    req.Name,
		Slug:    req.Slug,
		Status:  entity.TenantStatusPending,
		OwnerID: req.OwnerID,
	}

	if err := s.tenantRepo.Create(ctx, tenant); err != nil {
		return nil, err
	}

	return s.createOnboardingSession(ctx, tenant)
}

func (s *tenantService) CompleteOnboardingStep(ctx context.Context, req *CompleteOnboardingStepRequest) (*dto.OnboardingSessionDTO, error) {
	session, err := s.onboardingRepo.GetSession(ctx, req.SessionID)
	if err != nil {
		return nil, ErrOnboardingNotFound
	}

	if req.Step < 1 || req.Step > int(session.TotalSteps) {
		return nil, ErrInvalidStep
	}

	if req.Step != int(session.CurrentStep) {
		return nil, ErrInvalidStep
	}

	// Update step data
	if session.Steps[req.Step-1].Data == nil {
		session.Steps[req.Step-1].Data = entity.StringMap{}
	}
	for k, v := range req.Data {
		session.Steps[req.Step-1].Data[k] = v
	}

	session.Steps[req.Step-1].Completed = true

	// Move to next step if not last
	if req.Step < int(session.TotalSteps) {
		session.CurrentStep = entity.OnboardingStepNumber(req.Step + 1)
	} else {
		// Onboarding complete
		now := time.Now()
		session.CompletedAt = &now
		// Activate tenant
		tenant, err := s.tenantRepo.GetByID(ctx, session.TenantID)
		if err == nil {
			tenant.Status = entity.TenantStatusActive
			s.tenantRepo.Update(ctx, tenant)
		}
	}

	if err := s.onboardingRepo.UpdateSession(ctx, session); err != nil {
		return nil, err
	}

	return s.toOnboardingDTO(session), nil
}

func (s *tenantService) GetOnboardingStatus(ctx context.Context, sessionID string) (*dto.OnboardingSessionDTO, error) {
	session, err := s.onboardingRepo.GetSession(ctx, sessionID)
	if err != nil {
		return nil, ErrOnboardingNotFound
	}
	return s.toOnboardingDTO(session), nil
}

func (s *tenantService) VerifyDomain(ctx context.Context, req *VerifyDomainRequest) (*dto.DomainVerificationDTO, error) {
	verification, err := s.domainVerifyRepo.GetByDomain(ctx, req.Domain)
	if err != nil {
		return nil, ErrDomainNotVerified
	}

	verified := false
	switch req.Method {
	case "dns_txt":
		verified = s.verifyDNSTXT(req.Domain, verification.VerificationToken)
	case "dns_cname":
		verified = s.verifyDNSCNAME(req.Domain, verification.VerificationToken)
	case "http":
		verified = s.verifyHTTP(req.Domain, verification.VerificationToken)
	}

	if !verified {
		verification.Status = entity.VerificationStatusFailed
		s.domainVerifyRepo.Update(ctx, verification)
		return nil, ErrDomainNotVerified
	}

	verification.Status = entity.VerificationStatusVerified
	now := time.Now()
	verification.VerifiedAt = &now
	if err := s.domainVerifyRepo.Update(ctx, verification); err != nil {
		return nil, err
	}

	// Update tenant domain and activate
	tenant, err := s.tenantRepo.GetByDomain(ctx, req.Domain)
	if err == nil {
		tenant.Domain = &req.Domain
		tenant.Status = entity.TenantStatusActive
		s.tenantRepo.Update(ctx, tenant)
	}

	return s.toDomainVerificationDTO(verification), nil
}

func (s *tenantService) GetDomainStatus(ctx context.Context, domain string) (*dto.DomainVerificationDTO, error) {
	verification, err := s.domainVerifyRepo.GetByDomain(ctx, domain)
	if err != nil {
		return nil, ErrDomainNotVerified
	}
	return s.toDomainVerificationDTO(verification), nil
}

func (s *tenantService) RequestDomainVerification(ctx context.Context, req *RequestDomainVerificationRequest) (*dto.DomainVerificationDTO, error) {
	verification, err := s.domainVerifyRepo.GetByDomain(ctx, req.Domain)
	if err != nil {
		// Create new verification
		token := generateToken()
		verification = &entity.DomainVerification{
			Domain:             req.Domain,
			Status:             entity.VerificationStatusPending,
			VerificationMethod: entity.VerificationMethodDNSTXT,
			VerificationToken:  token,
			ExpiresAt:          time.Now().Add(24 * time.Hour),
		}
		if err := s.domainVerifyRepo.Create(ctx, verification); err != nil {
			return nil, err
		}
	}

	return s.toDomainVerificationDTO(verification), nil
}

func (s *tenantService) GetFeatureFlags(ctx context.Context, tenantID string) (map[string]*dto.FeatureFlagDTO, error) {
	tenantUUID, err := uuid.Parse(tenantID)
	if err != nil {
		return nil, errors.New("invalid tenant ID")
	}

	flags, err := s.featureFlagRepo.GetByTenant(ctx, tenantUUID)
	if err != nil {
		return nil, err
	}

	result := make(map[string]*dto.FeatureFlagDTO)
	for _, f := range flags {
		result[f.Key] = s.toFeatureFlagDTO(f)
	}
	return result, nil
}

func (s *tenantService) UpdateFeatureFlags(ctx context.Context, tenantID string, flags map[string]*dto.FeatureFlagDTO) error {
	tenantUUID, err := uuid.Parse(tenantID)
	if err != nil {
		return errors.New("invalid tenant ID")
	}

	entities := make(map[string]*entity.FeatureFlag)
	for k, v := range flags {
		entities[k] = v.ToEntity()
		entities[k].TenantID = tenantUUID
	}

	return s.featureFlagRepo.BulkUpdate(ctx, tenantUUID, entities)
}

func (s *tenantService) GetFeatureFlag(ctx context.Context, tenantID, key string) (*dto.FeatureFlagDTO, error) {
	tenantUUID, err := uuid.Parse(tenantID)
	if err != nil {
		return nil, errors.New("invalid tenant ID")
	}

	flag, err := s.featureFlagRepo.GetByKey(ctx, tenantUUID, key)
	if err != nil {
		return nil, ErrFeatureFlagNotFound
	}
	return s.toFeatureFlagDTO(flag), nil
}

func (s *tenantService) SetFeatureFlagOverride(ctx context.Context, tenantID, key string, flag *dto.FeatureFlagDTO) error {
	tenantUUID, err := uuid.Parse(tenantID)
	if err != nil {
		return errors.New("invalid tenant ID")
	}

	// Upsert semantics: an override for a not-yet-existing flag creates it;
	// otherwise update the existing row preserving its ID. (Previously the
	// GetByKey error was discarded and Update with a zero ID fell through to
	// INSERT, colliding on the (tenant_id,key) unique index.)
	updated := flag.ToEntity()
	updated.TenantID = tenantUUID
	updated.Key = key
	updated.Overridden = true

	existing, getErr := s.featureFlagRepo.GetByKey(ctx, tenantUUID, key)
	if getErr != nil {
		return s.featureFlagRepo.Create(ctx, updated)
	}
	updated.ID = existing.ID
	return s.featureFlagRepo.Update(ctx, updated)
}

func (s *tenantService) GetUsage(ctx context.Context, req *dto.GetUsageRequest) (*dto.UsageResponse, error) {
	tenantUUID, err := uuid.Parse(req.TenantID)
	if err != nil {
		return nil, errors.New("invalid tenant ID")
	}

	metrics := req.Metrics
	if len(metrics) == 0 {
		metrics = []string{"api_calls", "orders", "bandwidth"}
	}

	result := &dto.UsageResponse{
		Metrics: make(map[string]*dto.UsageMetricDTO),
	}

	for _, metric := range metrics {
		current, err := s.usageRepo.GetCurrentUsage(ctx, tenantUUID, metric, req.WindowEnd.Sub(req.WindowStart))
		if err != nil {
			continue
		}

		series, _ := s.usageRepo.GetUsageSeries(ctx, tenantUUID, metric, req.WindowEnd.Sub(req.WindowStart), req.Buckets)

		seriesDTO := make([]dto.BucketUsage, len(series))
		for i, b := range series {
			seriesDTO[i] = dto.BucketUsage{
				Timestamp: b.Timestamp,
				Count:     b.Count,
			}
		}

		result.Metrics[metric] = &dto.UsageMetricDTO{
			Metric:  metric,
			Current: current,
			Series:  seriesDTO,
		}
	}

	return &dto.UsageResponse{Metrics: result.Metrics}, nil
}

func (s *tenantService) GetQuota(ctx context.Context, req *dto.GetQuotaRequest) (*dto.QuotaResponse, error) {
	tenantUUID, err := uuid.Parse(req.TenantID)
	if err != nil {
		return nil, errors.New("invalid tenant ID")
	}

	metrics := req.Metrics
	if len(metrics) == 0 {
		metrics = []string{"api_calls", "orders", "bandwidth"}
	}

	result := &dto.QuotaResponse{
		Metrics: make(map[string]*dto.QuotaMetricDTO),
	}

	for _, metric := range metrics {
		current, _ := s.usageRepo.GetCurrentUsage(ctx, tenantUUID, metric, 30*24*time.Hour)
		limit := s.getQuotaLimit(tenantUUID, metric)

		result.Metrics[metric] = &dto.QuotaMetricDTO{
			Metric:      metric,
			Current:     current,
			Limit:       limit,
			Utilization: float64(current) / float64(limit) * 100,
		}
	}

	return &dto.QuotaResponse{Metrics: result.Metrics}, nil
}

func (s *tenantService) SetQuota(ctx context.Context, req *dto.SetQuotaRequest) (*dto.QuotaResponse, error) {
	// Implementation would store quota limits in tenant settings or a dedicated table
	// For now, return current quotas
	metrics := make([]string, 0, len(req.Quotas))
	for k := range req.Quotas {
		metrics = append(metrics, k)
	}
	return s.GetQuota(ctx, &dto.GetQuotaRequest{TenantID: req.TenantID, Metrics: metrics})
}

func (s *tenantService) toOnboardingDTO(session *entity.OnboardingSession) *dto.OnboardingSessionDTO {
	steps := make([]*dto.OnboardingStepDTO, len(session.Steps))
	for i, s := range session.Steps {
		steps[i] = &dto.OnboardingStepDTO{
			StepNumber:  int(s.StepNumber),
			Name:        s.Name,
			Description: s.Description,
			Required:    s.Required,
			Completed:   s.Completed,
			Data:        map[string]string(s.Data),
		}
	}

	return &dto.OnboardingSessionDTO{
		SessionID:   session.SessionID,
		TenantID:    session.TenantID.String(),
		CurrentStep: int(session.CurrentStep),
		TotalSteps:  int(session.TotalSteps),
		Steps:       steps,
		StartedAt:   session.StartedAt,
		CompletedAt: session.CompletedAt,
	}
}

func (s *tenantService) toDomainVerificationDTO(v *entity.DomainVerification) *dto.DomainVerificationDTO {
	return &dto.DomainVerificationDTO{
		Domain:             v.Domain,
		Status:             string(v.Status),
		VerificationMethod: string(v.VerificationMethod),
		VerificationToken:  v.VerificationToken,
		VerifiedAt:         v.VerifiedAt,
		ExpiresAt:          v.ExpiresAt,
	}
}

func (s *tenantService) verifyDNSTXT(domain, token string) bool {
	txtRecords, err := net.LookupTXT("_bhukkad-verify." + domain)
	if err != nil {
		return false
	}
	for _, record := range txtRecords {
		if strings.Contains(record, token) {
			return true
		}
	}
	return false
}

func (s *tenantService) verifyDNSCNAME(domain, token string) bool {
	cname, err := net.LookupCNAME("_bhukkad-verify." + domain)
	if err != nil {
		return false
	}
	return strings.Contains(cname, token)
}

func (s *tenantService) verifyHTTP(domain, token string) bool {
	// Implementation would make HTTP request to domain/.well-known/bhukkad-verify/token
	return false // Placeholder
}

func (s *tenantService) getQuotaLimit(tenantID uuid.UUID, metric string) int64 {
	// Default limits
	limits := map[string]int64{
		"api_calls": 100000,
		"orders":    10000,
		"bandwidth": 100 * 1024 * 1024 * 1024, // 100GB
	}
	if limit, ok := limits[metric]; ok {
		return limit
	}
	return 10000
}

func generateToken() string {
	bytes := make([]byte, 32)
	rand.Read(bytes)
	return base64.URLEncoding.EncodeToString(bytes)
}
