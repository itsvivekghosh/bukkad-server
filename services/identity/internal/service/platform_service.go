package service

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/bhukkad/identity/internal/model"
	"github.com/bhukkad/identity/internal/repository"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PlatformService struct {
	platformRepo *repository.PlatformRepository
	tenantRepo   *repository.TenantRepository
	db           *pgxpool.Pool
}

func NewPlatformService(platformRepo *repository.PlatformRepository, tenantRepo *repository.TenantRepository, db *pgxpool.Pool) *PlatformService {
	return &PlatformService{
		platformRepo: platformRepo,
		tenantRepo:   tenantRepo,
		db:           db,
	}
}

func (s *PlatformService) GetPlatformCities(ctx context.Context) ([]string, error) {
	restaurantCities, err := s.platformRepo.GetPlatformCities(ctx)
	if err != nil {
		return nil, err
	}
	managed, err := s.platformRepo.ListManagedCities(ctx)
	if err != nil {
		return nil, err
	}
	seen := make(map[string]bool)
	merged := make([]string, 0, len(restaurantCities)+len(managed))
	for _, c := range append(restaurantCities, managed...) {
		if !seen[c] {
			seen[c] = true
			merged = append(merged, c)
		}
	}
	sort.Strings(merged)
	return merged, nil
}

// CreateCity adds a managed city (admin).
func (s *PlatformService) CreateCity(ctx context.Context, name string) (string, error) {
	if strings.TrimSpace(name) == "" {
		return "", fmt.Errorf("city name is required")
	}
	return s.platformRepo.CreateCity(ctx, strings.TrimSpace(name))
}

// DeleteCity removes a managed city (admin).
func (s *PlatformService) DeleteCity(ctx context.Context, id string) error {
	return s.platformRepo.DeleteCity(ctx, id)
}

func (s *PlatformService) GetTenantByDomain(ctx context.Context, domain string) (*model.Tenant, error) {
	return s.tenantRepo.GetTenantByDomain(ctx, domain)
}

func (s *PlatformService) VerifyTenantDomain(ctx context.Context, tenantID, domain string) (bool, error) {
	id, err := uuid.Parse(tenantID)
	if err != nil {
		return false, err
	}
	tenant, err := s.tenantRepo.GetTenantByDomain(ctx, domain)
	if err != nil {
		return false, err
	}
	return tenant != nil && tenant.ID == id, nil
}

func (s *PlatformService) GetTenantFeature(ctx context.Context, tenantID, flag string) (*model.TenantFeature, error) {
	return s.tenantRepo.GetTenantFeature(ctx, tenantID, flag)
}

func (s *PlatformService) SetTenantFeature(ctx context.Context, tenantID, flag string, enabled bool) (*model.TenantFeature, error) {
	return s.tenantRepo.SetTenantFeature(ctx, tenantID, flag, enabled)
}

func (s *PlatformService) CreateTenant(ctx context.Context, req *model.CreateTenantRequest) (*model.Tenant, error) {
	tenant := &model.Tenant{
		ID:          uuid.New(),
		Name:        req.Name,
		Slug:        model.GenerateSlug(req.Name),
		Domain:      req.Domain,
		Description: req.Description,
		Enabled:     req.Enabled,
		Features:    make(map[string]bool),
		Status:      "active",
		Verified:    false,
		CreatedAt:   model.NowUTC(),
		UpdatedAt:   model.NowUTC(),
	}

	if err := s.tenantRepo.Create(ctx, tenant); err != nil {
		return nil, err
	}

	return tenant, nil
}

// GetTenantByID returns a tenant by ID
func (s *PlatformService) GetTenantByID(ctx context.Context, id uuid.UUID) (*model.Tenant, error) {
	return s.tenantRepo.GetByID(ctx, id)
}

// UpdateTenant updates a tenant
func (s *PlatformService) UpdateTenant(ctx context.Context, id uuid.UUID, req *model.UpdateTenantRequest) (*model.Tenant, error) {
	tenant, err := s.tenantRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if req.Name != nil {
		tenant.Name = *req.Name
	}
	if req.Domain != nil {
		tenant.Domain = *req.Domain
	}
	if req.Description != nil {
		tenant.Description = *req.Description
	}
	if req.Enabled != nil {
		tenant.Enabled = *req.Enabled
	}
	tenant.UpdatedAt = model.NowUTC()

	if err := s.tenantRepo.Update(ctx, tenant); err != nil {
		return nil, err
	}

	return tenant, nil
}

// DeleteTenant deletes a tenant
func (s *PlatformService) DeleteTenant(ctx context.Context, id uuid.UUID) error {
	return s.tenantRepo.Delete(ctx, id)
}

// ListTenants returns all tenants
func (s *PlatformService) ListTenants(ctx context.Context) ([]*model.Tenant, error) {
	return s.tenantRepo.ListTenants(ctx)
}

// GetMembershipPlans returns DB-backed plans, falling back to defaults when
// the membership_plans table is absent or empty (local/dev databases).
func (s *PlatformService) GetMembershipPlans(ctx context.Context) ([]*model.MembershipPlan, error) {
	if s.platformRepo != nil {
		if plans, err := s.platformRepo.GetMembershipPlans(ctx); err == nil && len(plans) > 0 {
			return plans, nil
		}
	}
	return []*model.MembershipPlan{
		{
			ID:          "basic",
			Name:        "Basic",
			Description: "Basic membership with standard features",
			Price:       0,
			Currency:    "USD",
			Features:    []string{"Basic access", "Email support"},
		},
		{
			ID:          "premium",
			Name:        "Premium",
			Description: "Premium membership with advanced features",
			Price:       999,
			Currency:    "USD",
			Features:    []string{"Priority support", "Advanced analytics", "API access", "Custom branding"},
		},
		{
			ID:          "enterprise",
			Name:        "Enterprise",
			Description: "Enterprise membership with full features",
			Price:       4999,
			Currency:    "USD",
			Features:    []string{"Dedicated support", "Custom integrations", "SLA guarantee", "White-label"},
		},
	}, nil
}

// SubscribeMembership validates the plan and records a subscription.
func (s *PlatformService) SubscribeMembership(ctx context.Context, userID uuid.UUID, planID string) (*model.UserSubscription, error) {
	plans, err := s.GetMembershipPlans(ctx)
	if err != nil {
		return nil, err
	}
	found := false
	for _, p := range plans {
		if p.ID == planID {
			found = true
			break
		}
	}
	if !found {
		return nil, fmt.Errorf("invalid plan")
	}
	// Convert UUID to BIGINT if DB is available and platform repo exists
	var userIDBigInt int64 = 1
	if s.platformRepo != nil && s.db != nil {
		if err := s.db.QueryRow(ctx, "SELECT id FROM users WHERE id_uuid = $1", userID).Scan(&userIDBigInt); err != nil {
			return nil, fmt.Errorf("failed to get user bigint id: %w", err)
		}
	}
	sub := &model.UserSubscription{
		ID:     uuid.New(),
		UserID: userIDBigInt,
		PlanID: planID,
		Status: "ACTIVE",
	}
	if s.platformRepo != nil {
		if err := s.platformRepo.SubscribeUser(ctx, sub); err != nil {
			return nil, err
		}
	}
	sub.CreatedAt = time.Now()
	sub.UpdatedAt = sub.CreatedAt
	return sub, nil
}
