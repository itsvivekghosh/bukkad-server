package service

import (
	"context"

	"github.com/bhukkad/identity/internal/model"
	"github.com/bhukkad/identity/internal/repository"
)

type PlatformService struct {
	platformRepo *repository.PlatformRepository
	tenantRepo   *repository.TenantRepository
}

func NewPlatformService(platformRepo *repository.PlatformRepository, tenantRepo *repository.TenantRepository) *PlatformService {
	return &PlatformService{
		platformRepo: platformRepo,
		tenantRepo:   tenantRepo,
	}
}

func (s *PlatformService) GetPlatformCities(ctx context.Context) ([]string, error) {
	return s.platformRepo.GetPlatformCities(ctx)
}

func (s *PlatformService) GetTenantByDomain(ctx context.Context, domain string) (*model.Tenant, error) {
	return s.platformRepo.GetTenantByDomain(ctx, domain)
}

func (s *PlatformService) VerifyTenantDomain(ctx context.Context, tenantID string) (*model.Tenant, error) {
	return s.tenantRepo.VerifyTenantDomain(ctx, tenantID)
}

func (s *PlatformService) GetTenantFeature(ctx context.Context, tenantID, flag string) (*model.TenantFeature, error) {
	return s.tenantRepo.GetTenantFeature(ctx, tenantID, flag)
}

func (s *PlatformService) SetTenantFeature(ctx context.Context, tenantID, flag string, enabled bool) (*model.TenantFeature, error) {
	return s.tenantRepo.SetTenantFeature(ctx, tenantID, flag, enabled)
}