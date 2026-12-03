package grpc

import (
	"context"

	"github.com/bhukkad/api/gen/go/tenant/v1"
	"github.com/bhukkad/api/gen/go/common/v1"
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
		TrialEndsAt:  timestamppb.New(*resp.TrialEndsAt),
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
		TrialEndsAt:  timestamppb.New(*resp.TrialEndsAt),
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
		TrialEndsAt:  timestamppb.New(*resp.TrialEndsAt),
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
			TrialEndsAt:  timestamppb.New(*dto.TrialEndsAt),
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

func derefString(s *string) string {
	if s == nil {
		return ""
	}
	return *s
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