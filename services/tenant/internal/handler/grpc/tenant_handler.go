package grpc

import (
	"context"
	"strconv"
	"time"

	"github.com/bhukkad/api/gen/go/tenant/v1"
	"github.com/bhukkad/api/gen/go/common/v1"
	"github.com/bhukkad/tenant/internal/domain/dto"
	"github.com/bhukkad/tenant/internal/domain/service"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"
	"github.com/google/uuid"
)

type TenantServer struct {
	tenantv1.UnimplementedTenantServiceServer
	tenantService service.TenantService
}

func NewTenantServer(tenantService service.TenantService) *TenantServer {
	return &TenantServer{tenantService: tenantService}
}

func (s *TenantServer) CreateTenant(ctx context.Context, req *tenantv1.CreateTenantRequest) (*tenantv1.Tenant, error) {
	ownerID, err := uuid.Parse(req.OwnerId)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid owner ID")
	}

	resp, err := s.tenantService.CreateTenant(ctx, &service.CreateTenantRequest{
		Name:        req.Name,
		Slug:        req.Slug,
		Domain:      req.Domain,
		OwnerID:     ownerID,
	})
	if err != nil {
		return nil, s.handleError(err)
	}

	return &tenantv1.Tenant{
		Id:           resp.ID,
		Name:         resp.Name,
		Slug:         resp.Slug,
		Domain:       derefString(resp.Domain),
		LogoUrl:      derefString(resp.LogoURL),
		Status:       resp.Status,
		Settings:     resp.Settings,
		FeatureFlags: resp.FeatureFlags,
		TrialEndsAt:  timestamppbNewPtr(resp.TrialEndsAt),
		SubscriptionId: derefString(resp.SubscriptionID),
		OwnerId:      resp.OwnerID,
		CreatedAt:    timestamppb.New(resp.CreatedAt),
		UpdatedAt:    timestamppb.New(resp.UpdatedAt),
	}, nil
}

func (s *TenantServer) GetTenant(ctx context.Context, req *tenantv1.GetTenantRequest) (*tenantv1.Tenant, error) {
	resp, err := s.tenantService.GetTenant(ctx, req.Id)
	if err != nil {
		return nil, s.handleError(err)
	}

	return &tenantv1.Tenant{
		Id:           resp.ID,
		Name:         resp.Name,
		Slug:         resp.Slug,
		Domain:       derefString(resp.Domain),
		LogoUrl:      derefString(resp.LogoURL),
		Status:       resp.Status,
		Settings:     resp.Settings,
		FeatureFlags: resp.FeatureFlags,
		TrialEndsAt:  timestamppbNewPtr(resp.TrialEndsAt),
		SubscriptionId: derefString(resp.SubscriptionID),
		OwnerId:      resp.OwnerID,
		CreatedAt:    timestamppb.New(resp.CreatedAt),
		UpdatedAt:    timestamppb.New(resp.UpdatedAt),
	}, nil
}

func (s *TenantServer) UpdateTenant(ctx context.Context, req *tenantv1.UpdateTenantRequest) (*tenantv1.Tenant, error) {
	resp, err := s.tenantService.UpdateTenant(ctx, req.Id, &service.UpdateTenantRequest{
		Name:         req.Name,
		Domain:       req.Domain,
		LogoURL:      req.LogoUrl,
		Status:       req.Status,
		Settings:     req.Settings,
		FeatureFlags: req.FeatureFlags,
	})
	if err != nil {
		return nil, s.handleError(err)
	}

	return &tenantv1.Tenant{
		Id:           resp.ID,
		Name:         resp.Name,
		Slug:         resp.Slug,
		Domain:       derefString(resp.Domain),
		LogoUrl:      derefString(resp.LogoURL),
		Status:       resp.Status,
		Settings:     resp.Settings,
		FeatureFlags: resp.FeatureFlags,
		TrialEndsAt:  timestamppbNewPtr(resp.TrialEndsAt),
		SubscriptionId: derefString(resp.SubscriptionID),
		OwnerId:      resp.OwnerID,
		CreatedAt:    timestamppb.New(resp.CreatedAt),
		UpdatedAt:    timestamppb.New(resp.UpdatedAt),
	}, nil
}

func (s *TenantServer) DeleteTenant(ctx context.Context, req *tenantv1.DeleteTenantRequest) (*emptypb.Empty, error) {
	err := s.tenantService.DeleteTenant(ctx, req.Id)
	if err != nil {
		return nil, s.handleError(err)
	}
	return &emptypb.Empty{}, nil
}

func (s *TenantServer) ListTenants(ctx context.Context, req *tenantv1.ListTenantsRequest) (*tenantv1.ListTenantsResponse, error) {
	dtos, total, err := s.tenantService.ListTenants(ctx, int(req.Pagination.Limit), int(req.Pagination.Offset))
	if err != nil {
		return nil, s.handleError(err)
	}

	tenants := make([]*tenantv1.Tenant, len(dtos))
	for i, dto := range dtos {
		tenants[i] = &tenantv1.Tenant{
			Id:           dto.ID,
			Name:         dto.Name,
			Slug:         dto.Slug,
			Domain:       derefString(dto.Domain),
			LogoUrl:      derefString(dto.LogoURL),
			Status:       dto.Status,
			Settings:     dto.Settings,
			FeatureFlags: dto.FeatureFlags,
			TrialEndsAt:  timestamppbNewPtr(dto.TrialEndsAt),
			SubscriptionId: derefString(dto.SubscriptionID),
			OwnerId:      dto.OwnerID,
			CreatedAt:    timestamppb.New(dto.CreatedAt),
			UpdatedAt:    timestamppb.New(dto.UpdatedAt),
		}
	}

	return &tenantv1.ListTenantsResponse{
		Tenants: tenants,
		Pagination: &commonv1.OffsetPaginationResponse{
			Offset:    req.Pagination.Offset,
			Limit:     req.Pagination.Limit,
			Total:     int64(total),
			HasMore:   int64(total) > int64(req.Pagination.Offset) + int64(req.Pagination.Limit),
		},
	}, nil
}

// Onboarding handlers

func (s *TenantServer) StartOnboarding(ctx context.Context, req *tenantv1.StartOnboardingRequest) (*tenantv1.OnboardingSession, error) {
	ownerID, err := uuid.Parse(req.OwnerId)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid owner ID")
	}

	resp, err := s.tenantService.StartOnboarding(ctx, &service.StartOnboardingRequest{
		Name:      req.Name,
		Slug:      req.Slug,
		OwnerID:   ownerID,
	})
	if err != nil {
		return nil, s.handleError(err)
	}

	return &tenantv1.OnboardingSession{
		SessionId:   resp.SessionID,
		TenantId:    resp.TenantID,
		CurrentStep: int32(resp.CurrentStep),
		TotalSteps:  int32(resp.TotalSteps),
		StartedAt:   timestamppb.New(resp.StartedAt),
		CompletedAt: timestamppbNewPtr(resp.CompletedAt),
		Steps:       toOnboardingSteps(resp.Steps),
	}, nil
}

func (s *TenantServer) CompleteOnboardingStep(ctx context.Context, req *tenantv1.CompleteOnboardingStepRequest) (*tenantv1.OnboardingSession, error) {
	resp, err := s.tenantService.CompleteOnboardingStep(ctx, &service.CompleteOnboardingStepRequest{
		SessionID: req.SessionId,
		Step:      int(req.StepNumber),  // Fixed: StepNumber not Step
		Data:      req.Data,
	})
	if err != nil {
		return nil, s.handleError(err)
	}

	return &tenantv1.OnboardingSession{
		SessionId:   resp.SessionID,
		TenantId:    resp.TenantID,
		CurrentStep: int32(resp.CurrentStep),
		TotalSteps:  int32(resp.TotalSteps),
		StartedAt:   timestamppb.New(resp.StartedAt),
		CompletedAt: timestamppbNewPtr(resp.CompletedAt),
		Steps:       toOnboardingSteps(resp.Steps),
	}, nil
}

func (s *TenantServer) GetOnboardingStatus(ctx context.Context, req *tenantv1.GetOnboardingStatusRequest) (*tenantv1.OnboardingSession, error) {
	resp, err := s.tenantService.GetOnboardingStatus(ctx, req.SessionId)
	if err != nil {
		return nil, s.handleError(err)
	}

	return &tenantv1.OnboardingSession{
		SessionId:   resp.SessionID,
		TenantId:    resp.TenantID,
		CurrentStep: int32(resp.CurrentStep),
		TotalSteps:  int32(resp.TotalSteps),
		StartedAt:   timestamppb.New(resp.StartedAt),
		CompletedAt: timestamppbNewPtr(resp.CompletedAt),
		Steps:       toOnboardingSteps(resp.Steps),
	}, nil
}

// Domain verification handlers

func (s *TenantServer) VerifyDomain(ctx context.Context, req *tenantv1.VerifyDomainRequest) (*tenantv1.DomainVerification, error) {
	resp, err := s.tenantService.VerifyDomain(ctx, &service.VerifyDomainRequest{
		Domain: req.Domain,
		Method: req.Method,
	})
	if err != nil {
		return nil, s.handleError(err)
	}

	return &tenantv1.DomainVerification{
		Domain:              resp.Domain,
		Status:              resp.Status,
		VerificationMethod:  resp.VerificationMethod,
		VerificationToken:   resp.VerificationToken,
		VerifiedAt:          timestamppbNewPtr(resp.VerifiedAt),
		ExpiresAt:           timestamppb.New(resp.ExpiresAt),  // Fixed: ExpiresAt is time.Time, not *time.Time
	}, nil
}

func (s *TenantServer) GetDomainStatus(ctx context.Context, req *tenantv1.GetDomainStatusRequest) (*tenantv1.DomainVerification, error) {
	resp, err := s.tenantService.GetDomainStatus(ctx, req.Domain)
	if err != nil {
		return nil, s.handleError(err)
	}

	return &tenantv1.DomainVerification{
		Domain:              resp.Domain,
		Status:              resp.Status,
		VerificationMethod:  resp.VerificationMethod,
		VerificationToken:   resp.VerificationToken,
		VerifiedAt:          timestamppbNewPtr(resp.VerifiedAt),
		ExpiresAt:           timestamppb.New(resp.ExpiresAt),  // Fixed: ExpiresAt is time.Time
	}, nil
}

func (s *TenantServer) RequestDomainVerification(ctx context.Context, req *tenantv1.RequestDomainVerificationRequest) (*tenantv1.DomainVerification, error) {
	resp, err := s.tenantService.RequestDomainVerification(ctx, &service.RequestDomainVerificationRequest{
		Domain: req.Domain,
	})
	if err != nil {
		return nil, s.handleError(err)
	}

	return &tenantv1.DomainVerification{
		Domain:              resp.Domain,
		Status:              resp.Status,
		VerificationMethod:  resp.VerificationMethod,
		VerificationToken:   resp.VerificationToken,
		VerifiedAt:          timestamppbNewPtr(resp.VerifiedAt),
		ExpiresAt:           timestamppb.New(resp.ExpiresAt),  // Fixed: ExpiresAt is time.Time
	}, nil
}

// Feature flag handlers

func (s *TenantServer) GetFeatureFlags(ctx context.Context, req *tenantv1.GetFeatureFlagsRequest) (*tenantv1.FeatureFlags, error) {
	resp, err := s.tenantService.GetFeatureFlags(ctx, req.TenantId)
	if err != nil {
		return nil, s.handleError(err)
	}

	flags := make(map[string]*tenantv1.FeatureFlag, len(resp))
	for k, v := range resp {
		flags[k] = &tenantv1.FeatureFlag{
			Key:             v.Key,
			Name:            v.Name,
			Description:     v.Description,
			DefaultValue:    parseBool(v.DefaultValue),  // Fixed: convert string to bool
			ValueType:       v.ValueType,
			Overridden:      v.Overridden,
			Value:           parseBool(v.Value),  // Fixed: convert string to bool
			TargetingRules:  v.TargetingRules,
		}
	}

	return &tenantv1.FeatureFlags{Flags: flags}, nil
}

func (s *TenantServer) UpdateFeatureFlags(ctx context.Context, req *tenantv1.UpdateFeatureFlagsRequest) (*tenantv1.FeatureFlags, error) {
	flags := make(map[string]*dto.FeatureFlagDTO, len(req.Flags))
	for k, v := range req.Flags {
		flags[k] = &dto.FeatureFlagDTO{
			Key:             v.Key,
			Name:            v.Name,
			Description:     v.Description,
			DefaultValue:    strconv.FormatBool(v.DefaultValue),  // Fixed: convert bool to string
			ValueType:       v.ValueType,
			Overridden:      v.Overridden,
			Value:           strconv.FormatBool(v.Value),  // Fixed: convert bool to string
			TargetingRules:  v.TargetingRules,
		}
	}

	err := s.tenantService.UpdateFeatureFlags(ctx, req.TenantId, flags)
	if err != nil {
		return nil, s.handleError(err)
	}

	// Return updated flags
	return s.GetFeatureFlags(ctx, &tenantv1.GetFeatureFlagsRequest{TenantId: req.TenantId})
}

func (s *TenantServer) GetFeatureFlag(ctx context.Context, req *tenantv1.GetFeatureFlagRequest) (*tenantv1.FeatureFlag, error) {
	resp, err := s.tenantService.GetFeatureFlag(ctx, req.TenantId, req.Key)
	if err != nil {
		return nil, s.handleError(err)
	}

	return &tenantv1.FeatureFlag{
		Key:             resp.Key,
		Name:            resp.Name,
		Description:     resp.Description,
		DefaultValue:    parseBool(resp.DefaultValue),  // Fixed: convert string to bool
		ValueType:       resp.ValueType,
		Overridden:      resp.Overridden,
		Value:           parseBool(resp.Value),  // Fixed: convert string to bool
		TargetingRules:  resp.TargetingRules,
	}, nil
}

func (s *TenantServer) SetFeatureFlagOverride(ctx context.Context, req *tenantv1.SetFeatureFlagOverrideRequest) (*tenantv1.FeatureFlag, error) {
	flag := &dto.FeatureFlagDTO{
		Key:             req.Flag.Key,
		Name:            req.Flag.Name,
		Description:     req.Flag.Description,
		DefaultValue:    strconv.FormatBool(req.Flag.DefaultValue),  // Fixed: convert bool to string
		ValueType:       req.Flag.ValueType,
		Overridden:      req.Flag.Overridden,
		Value:           strconv.FormatBool(req.Flag.Value),  // Fixed: convert bool to string
		TargetingRules:  req.Flag.TargetingRules,
	}

	err := s.tenantService.SetFeatureFlagOverride(ctx, req.TenantId, req.Key, flag)
	if err != nil {
		return nil, s.handleError(err)
	}

	return s.GetFeatureFlag(ctx, &tenantv1.GetFeatureFlagRequest{TenantId: req.TenantId, Key: req.Key})
}

// Metering/Quota handlers

func (s *TenantServer) GetUsage(ctx context.Context, req *tenantv1.GetUsageRequest) (*tenantv1.UsageResponse, error) {
	resp, err := s.tenantService.GetUsage(ctx, &dto.GetUsageRequest{
		TenantID:    req.TenantId,
		Metrics:     req.Metrics,
		WindowStart: req.WindowStart.AsTime(),
		WindowEnd:   req.WindowEnd.AsTime(),
		Buckets:     int(req.Buckets),
	})
	if err != nil {
		return nil, s.handleError(err)
	}

	metrics := make(map[string]*tenantv1.UsageMetric, len(resp.Metrics))
	for k, v := range resp.Metrics {
		metrics[k] = &tenantv1.UsageMetric{
			Metric:     v.Metric,
			Current:    v.Current,
			Limit:      v.Limit,
			Utilization: v.Utilization,
			Series:     toBucketUsage(v.Series),
		}
	}

	return &tenantv1.UsageResponse{Metrics: metrics}, nil
}

func (s *TenantServer) GetQuota(ctx context.Context, req *tenantv1.GetQuotaRequest) (*tenantv1.QuotaResponse, error) {
	resp, err := s.tenantService.GetQuota(ctx, &dto.GetQuotaRequest{
		TenantID: req.TenantId,
		Metrics:  req.Metrics,
	})
	if err != nil {
		return nil, s.handleError(err)
	}

	metrics := make(map[string]*tenantv1.QuotaMetric, len(resp.Metrics))
	for k, v := range resp.Metrics {
		metrics[k] = &tenantv1.QuotaMetric{
			Metric:      v.Metric,
			Current:     v.Current,
			Limit:       v.Limit,
			Utilization: v.Utilization,
		}
	}

	return &tenantv1.QuotaResponse{Metrics: metrics}, nil
}

func (s *TenantServer) SetQuota(ctx context.Context, req *tenantv1.SetQuotaRequest) (*tenantv1.QuotaResponse, error) {
	resp, err := s.tenantService.SetQuota(ctx, &dto.SetQuotaRequest{
		TenantID: req.TenantId,
		Quotas:   req.Quotas,
	})
	if err != nil {
		return nil, s.handleError(err)
	}

	metrics := make(map[string]*tenantv1.QuotaMetric, len(resp.Metrics))
	for k, v := range resp.Metrics {
		metrics[k] = &tenantv1.QuotaMetric{
			Metric:      v.Metric,
			Current:     v.Current,
			Limit:       v.Limit,
			Utilization: v.Utilization,
		}
	}

	return &tenantv1.QuotaResponse{Metrics: metrics}, nil
}

func derefString(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func timestamppbNewPtr(t *time.Time) *timestamppb.Timestamp {
	if t == nil {
		return nil
	}
	return timestamppb.New(*t)
}

func parseBool(s string) bool {
	if s == "true" || s == "1" {
		return true
	}
	return false
}

func toOnboardingSteps(steps []*dto.OnboardingStepDTO) []*tenantv1.OnboardingStep {
	result := make([]*tenantv1.OnboardingStep, len(steps))
	for i, s := range steps {
		result[i] = &tenantv1.OnboardingStep{
			StepNumber:  int32(s.StepNumber),
			Name:        s.Name,
			Description: s.Description,
			Required:    s.Required,
			Completed:   s.Completed,
			Data:        s.Data,
		}
	}
	return result
}

func toBucketUsage(series []dto.BucketUsage) []*tenantv1.BucketUsage {
	result := make([]*tenantv1.BucketUsage, len(series))
	for i, s := range series {
		result[i] = &tenantv1.BucketUsage{
			Timestamp: s.Timestamp,
			Count:     s.Count,
		}
	}
	return result
}

func (s *TenantServer) handleError(err error) error {
	switch err {
	case service.ErrTenantNotFound:
		return status.Error(codes.NotFound, err.Error())
	case service.ErrTenantSlugExists:
		return status.Error(codes.AlreadyExists, err.Error())
	case service.ErrTenantDomainExists:
		return status.Error(codes.AlreadyExists, err.Error())
	case service.ErrTenantNotActive:
		return status.Error(codes.FailedPrecondition, err.Error())
	case service.ErrOnboardingNotFound:
		return status.Error(codes.NotFound, err.Error())
	case service.ErrInvalidStep:
		return status.Error(codes.InvalidArgument, err.Error())
	case service.ErrDomainNotVerified:
		return status.Error(codes.FailedPrecondition, err.Error())
	case service.ErrFeatureFlagNotFound:
		return status.Error(codes.NotFound, err.Error())
	case service.ErrQuotaExceeded:
		return status.Error(codes.ResourceExhausted, err.Error())
	default:
		return status.Error(codes.Internal, err.Error())
	}
}