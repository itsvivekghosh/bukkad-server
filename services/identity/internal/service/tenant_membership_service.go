package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"com.bhukkad/identity/internal/entity"
	"com.bhukkad/identity/internal/repository"
)

var (
	ErrTenantNotFound         = errors.New("tenant not found")
	ErrTenantDomainExists     = errors.New("tenant domain already exists")
	ErrTenantInactive         = errors.New("tenant is inactive")
	ErrMembershipPlanNotFound = errors.New("membership plan not found")
	ErrMembershipNotFound     = errors.New("membership not found")
	ErrMembershipExpired      = errors.New("membership has expired")
	ErrMembershipInactive     = errors.New("membership is inactive")
	ErrCustomerNotFound       = errors.New("customer not found")
	ErrInvalidTierLevel       = errors.New("invalid tier level")
)

// TenantService manages B2B tenants.
type TenantService struct {
	repo repository.TenantRepository
}

func NewTenantService(repo repository.TenantRepository) *TenantService {
	return &TenantService{repo: repo}
}

// CreateTenant creates a new tenant.
func (s *TenantService) CreateTenant(ctx context.Context, req CreateTenantRequest) (*entity.Tenant, error) {
	// Check if domain already exists
	existing, err := s.repo.FindByDomain(ctx, req.Domain)
	if err == nil && existing != nil {
		return nil, ErrTenantDomainExists
	}

	tenant := &entity.Tenant{
		Name:       req.Name,
		Domain:     req.Domain,
		BrandName:  req.BrandName,
		LogoURL:    req.LogoURL,
		ThemeColor: req.ThemeColor,
		Currency:   req.Currency,
		IsActive:   true,
		CreatedAt:  time.Now().UTC(),
		UpdatedAt:  time.Now().UTC(),
	}

	if tenant.Currency == "" {
		tenant.Currency = "USD"
	}

	if err := s.repo.Create(ctx, tenant); err != nil {
		return nil, fmt.Errorf("failed to create tenant: %w", err)
	}

	return tenant, nil
}

// GetTenant retrieves a tenant by ID.
func (s *TenantService) GetTenant(ctx context.Context, id int64) (*entity.Tenant, error) {
	tenant, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, ErrTenantNotFound
	}
	return tenant, nil
}

// GetTenantByDomain retrieves a tenant by domain.
func (s *TenantService) GetTenantByDomain(ctx context.Context, domain string) (*entity.Tenant, error) {
	tenant, err := s.repo.FindByDomain(ctx, domain)
	if err != nil {
		return nil, ErrTenantNotFound
	}
	return tenant, nil
}

// ListTenants lists tenants with pagination.
func (s *TenantService) ListTenants(ctx context.Context, offset, limit int) ([]*entity.Tenant, error) {
	return s.repo.List(ctx, offset, limit)
}

// UpdateTenant updates a tenant.
func (s *TenantService) UpdateTenant(ctx context.Context, id int64, req UpdateTenantRequest) (*entity.Tenant, error) {
	tenant, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, ErrTenantNotFound
	}

	if req.Name != nil {
		tenant.Name = *req.Name
	}
	if req.BrandName != nil {
		tenant.BrandName = *req.BrandName
	}
	if req.LogoURL != nil {
		tenant.LogoURL = *req.LogoURL
	}
	if req.ThemeColor != nil {
		tenant.ThemeColor = *req.ThemeColor
	}
	if req.Currency != nil {
		tenant.Currency = *req.Currency
	}
	if req.IsActive != nil {
		tenant.IsActive = *req.IsActive
	}

	tenant.UpdatedAt = time.Now().UTC()

	if err := s.repo.Update(ctx, tenant); err != nil {
		return nil, fmt.Errorf("failed to update tenant: %w", err)
	}

	return tenant, nil
}

// DeactivateTenant deactivates a tenant.
func (s *TenantService) DeactivateTenant(ctx context.Context, id int64) error {
	tenant, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return ErrTenantNotFound
	}
	tenant.IsActive = false
	tenant.UpdatedAt = time.Now().UTC()
	return s.repo.Update(ctx, tenant)
}

// VerifyDomain marks a domain as verified for a tenant.
func (s *TenantService) VerifyDomain(ctx context.Context, id int64, domain string) error {
	tenant, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return ErrTenantNotFound
	}
	if tenant.Domain != domain {
		return errors.New("domain does not match tenant")
	}
	// In a real implementation, this would update a domain_verified field
	// For now, we just verify the domain matches
	tenant.UpdatedAt = time.Now().UTC()
	return s.repo.Update(ctx, tenant)
}

// GetFeatures returns the features enabled for a tenant.
func (s *TenantService) GetFeatures(ctx context.Context, id int64) (map[string]bool, error) {
	_, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, ErrTenantNotFound
	}
	// Return default features; in production this would come from tenant config
	return map[string]bool{
		"multi_branch":      true,
		"loyalty_program":   true,
		"analytics":         true,
		"custom_branding":   true,
		"api_access":        true,
		"white_label":       false,
	}, nil
}

// MembershipPlanService manages membership plans.
type MembershipPlanService struct {
	repo repository.MembershipPlanRepository
}

func NewMembershipPlanService(repo repository.MembershipPlanRepository) *MembershipPlanService {
	return &MembershipPlanService{repo: repo}
}

// CreatePlan creates a new membership plan.
func (s *MembershipPlanService) CreatePlan(ctx context.Context, req CreateMembershipPlanRequest) (*entity.MembershipPlan, error) {
	plan := &entity.MembershipPlan{
		Name:                  req.Name,
		Description:           req.Description,
		PricePerMonth:         req.PricePerMonth,
		FreeDelivery:          req.FreeDelivery,
		DiscountPercent:       req.DiscountPercent,
		IsActive:              true,
		TierLevel:             req.TierLevel,
		MaxDiscountPercent:    req.MaxDiscountPercent,
		ReferralBonusPercent:  req.ReferralBonusPercent,
		ReferralMaxPerMonth:   req.ReferralMaxPerMonth,
		CreatedAt:             time.Now().UTC(),
		UpdatedAt:             time.Now().UTC(),
	}

	if err := s.repo.Create(ctx, plan); err != nil {
		return nil, fmt.Errorf("failed to create membership plan: %w", err)
	}

	return plan, nil
}

// GetPlan retrieves a membership plan by ID.
func (s *MembershipPlanService) GetPlan(ctx context.Context, id int64) (*entity.MembershipPlan, error) {
	plan, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, ErrMembershipPlanNotFound
	}
	return plan, nil
}

// ListActivePlans lists all active membership plans.
func (s *MembershipPlanService) ListActivePlans(ctx context.Context) ([]*entity.MembershipPlan, error) {
	return s.repo.ListActive(ctx)
}

// UpdatePlan updates a membership plan.
func (s *MembershipPlanService) UpdatePlan(ctx context.Context, id int64, req UpdateMembershipPlanRequest) (*entity.MembershipPlan, error) {
	plan, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, ErrMembershipPlanNotFound
	}

	if req.Name != nil {
		plan.Name = *req.Name
	}
	if req.Description != nil {
		plan.Description = *req.Description
	}
	if req.PricePerMonth != nil {
		plan.PricePerMonth = *req.PricePerMonth
	}
	if req.FreeDelivery != nil {
		plan.FreeDelivery = *req.FreeDelivery
	}
	if req.DiscountPercent != nil {
		plan.DiscountPercent = *req.DiscountPercent
	}
	if req.IsActive != nil {
		plan.IsActive = *req.IsActive
	}
	if req.TierLevel != nil {
		if *req.TierLevel > 10 {
			return nil, ErrInvalidTierLevel
		}
		plan.TierLevel = *req.TierLevel
	}
	if req.ReferralBonusPercent != nil {
		plan.ReferralBonusPercent = *req.ReferralBonusPercent
	}
	if req.ReferralMaxPerMonth != nil {
		plan.ReferralMaxPerMonth = *req.ReferralMaxPerMonth
	}

	plan.UpdatedAt = time.Now().UTC()

	if err := s.repo.Update(ctx, plan); err != nil {
		return nil, fmt.Errorf("failed to update membership plan: %w", err)
	}

	return plan, nil
}

// DeactivatePlan deactivates a membership plan.
func (s *MembershipPlanService) DeactivatePlan(ctx context.Context, id int64) error {
	plan, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return ErrMembershipPlanNotFound
	}
	plan.IsActive = false
	plan.UpdatedAt = time.Now().UTC()
	return s.repo.Update(ctx, plan)
}

// CustomerMembershipService manages customer memberships.
type CustomerMembershipService struct {
	repo          repository.CustomerMembershipRepository
	planRepo      repository.MembershipPlanRepository
	customerRepo  repository.CustomerRepository
}

func NewCustomerMembershipService(
	repo repository.CustomerMembershipRepository,
	planRepo repository.MembershipPlanRepository,
	customerRepo repository.CustomerRepository,
) *CustomerMembershipService {
	return &CustomerMembershipService{
		repo:         repo,
		planRepo:     planRepo,
		customerRepo: customerRepo,
	}
}

// SubscribeCustomer subscribes a customer to a membership plan.
func (s *CustomerMembershipService) SubscribeCustomer(ctx context.Context, req SubscribeCustomerRequest) (*entity.CustomerMembership, error) {
	customer, err := s.customerRepo.FindByID(ctx, req.CustomerID)
	if err != nil {
		return nil, ErrCustomerNotFound
	}

	plan, err := s.planRepo.FindByID(ctx, req.PlanID)
	if err != nil {
		return nil, ErrMembershipPlanNotFound
	}

	if !plan.IsActive {
		return nil, fmt.Errorf("membership plan is not active")
	}

	// Check if customer already has an active membership
	existing, err := s.repo.FindByCustomerID(ctx, req.CustomerID)
	if err == nil && existing != nil && existing.IsActive {
		if existing.ExpiresAt.After(time.Now().UTC()) {
			return nil, fmt.Errorf("customer already has an active membership")
		}
	}

	now := time.Now().UTC()
	membership := &entity.CustomerMembership{
		CustomerID:     req.CustomerID,
		MembershipPlan: req.PlanID,
		StartedAt:      now,
		ExpiresAt:      now.AddDate(0, 1, 0), // 1 month default
		IsActive:       true,
		CreatedAt:      now,
		UpdatedAt:      now,
	}

	if req.DurationMonths > 0 {
		membership.ExpiresAt = now.AddDate(0, req.DurationMonths, 0)
	}

	if err := s.repo.Create(ctx, membership); err != nil {
		return nil, fmt.Errorf("failed to create membership: %w", err)
	}

	// Apply benefits to customer
	customer.MembershipPlan = req.PlanID
	customer.UpdatedAt = time.Now().UTC()
	s.customerRepo.Update(ctx, customer)

	return membership, nil
}

// GetMembership retrieves a customer's active membership.
func (s *CustomerMembershipService) GetMembership(ctx context.Context, customerID int64) (*entity.CustomerMembership, error) {
	membership, err := s.repo.FindByCustomerID(ctx, customerID)
	if err != nil {
		return nil, ErrMembershipNotFound
	}
	return membership, nil
}

// CancelMembership cancels a customer's membership.
func (s *CustomerMembershipService) CancelMembership(ctx context.Context, customerID int64) error {
	membership, err := s.repo.FindByCustomerID(ctx, customerID)
	if err != nil {
		return ErrMembershipNotFound
	}

	if !membership.IsActive {
		return ErrMembershipInactive
	}

	membership.IsActive = false
	membership.UpdatedAt = time.Now().UTC()

	if err := s.repo.Update(ctx, membership); err != nil {
		return fmt.Errorf("failed to cancel membership: %w", err)
	}

	// Remove membership from customer
	customer, err := s.customerRepo.FindByID(ctx, customerID)
	if err == nil {
		customer.MembershipPlan = 0
		customer.UpdatedAt = time.Now().UTC()
		s.customerRepo.Update(ctx, customer)
	}

	return nil
}

// RenewMembership renews a customer's membership.
func (s *CustomerMembershipService) RenewMembership(ctx context.Context, customerID int64, durationMonths int) (*entity.CustomerMembership, error) {
	membership, err := s.repo.FindByCustomerID(ctx, customerID)
	if err != nil {
		return nil, ErrMembershipNotFound
	}

	if durationMonths <= 0 {
		durationMonths = 1
	}

	now := time.Now().UTC()
	if membership.ExpiresAt.Before(now) {
		membership.ExpiresAt = now.AddDate(0, durationMonths, 0)
	} else {
		membership.ExpiresAt = membership.ExpiresAt.AddDate(0, durationMonths, 0)
	}

	membership.IsActive = true
	membership.UpdatedAt = now

	if err := s.repo.Update(ctx, membership); err != nil {
		return nil, fmt.Errorf("failed to renew membership: %w", err)
	}

	// Ensure customer has membership plan set
	customer, err := s.customerRepo.FindByID(ctx, customerID)
	if err == nil {
		customer.MembershipPlan = membership.MembershipPlan
		customer.UpdatedAt = now
		s.customerRepo.Update(ctx, customer)
	}

	return membership, nil
}

// GetMembershipBenefits returns the benefits for a customer's membership.
func (s *CustomerMembershipService) GetMembershipBenefits(ctx context.Context, customerID int64) (*MembershipBenefits, error) {
	membership, err := s.repo.FindByCustomerID(ctx, customerID)
	if err != nil {
		return nil, ErrMembershipNotFound
	}

	plan, err := s.planRepo.FindByID(ctx, membership.MembershipPlan)
	if err != nil {
		return nil, ErrMembershipPlanNotFound
	}

	return &MembershipBenefits{
		PlanID:                plan.ID,
		PlanName:              plan.Name,
		FreeDelivery:          plan.FreeDelivery,
		DiscountPercent:       plan.DiscountPercent,
		MaxDiscountPercent:    plan.MaxDiscountPercent,
		ReferralBonusPercent:  plan.ReferralBonusPercent,
		ReferralMaxPerMonth:   plan.ReferralMaxPerMonth,
		ExpiresAt:             membership.ExpiresAt,
		IsActive:              membership.IsActive && membership.ExpiresAt.After(time.Now().UTC()),
	}, nil
}

// Request/Response types
type CreateTenantRequest struct {
	Name       string `json:"name"`
	Domain     string `json:"domain"`
	BrandName  string `json:"brand_name"`
	LogoURL    string `json:"logo_url,omitempty"`
	ThemeColor string `json:"theme_color,omitempty"`
	Currency   string `json:"currency,omitempty"`
}

type UpdateTenantRequest struct {
	Name       *string `json:"name,omitempty"`
	BrandName  *string `json:"brand_name,omitempty"`
	LogoURL    *string `json:"logo_url,omitempty"`
	ThemeColor *string `json:"theme_color,omitempty"`
	Currency   *string `json:"currency,omitempty"`
	IsActive   *bool   `json:"is_active,omitempty"`
}

type CreateMembershipPlanRequest struct {
	Name                  string  `json:"name"`
	Description           string  `json:"description,omitempty"`
	PricePerMonth         float64 `json:"price_per_month"`
	FreeDelivery          bool    `json:"free_delivery"`
	DiscountPercent       float64 `json:"discount_percent"`
	TierLevel             int     `json:"tier_level"`
	MaxDiscountPercent    float64 `json:"max_discount_percent"`
	ReferralBonusPercent  float64 `json:"referral_bonus_percent"`
	ReferralMaxPerMonth   int     `json:"referral_max_per_month"`
}

type UpdateMembershipPlanRequest struct {
	Name                  *string  `json:"name,omitempty"`
	Description           *string  `json:"description,omitempty"`
	PricePerMonth         *float64 `json:"price_per_month,omitempty"`
	FreeDelivery          *bool    `json:"free_delivery,omitempty"`
	DiscountPercent       *float64 `json:"discount_percent,omitempty"`
	IsActive              *bool    `json:"is_active,omitempty"`
	TierLevel             *int     `json:"tier_level,omitempty"`
	MaxDiscountPercent    *float64 `json:"max_discount_percent,omitempty"`
	ReferralBonusPercent  *float64 `json:"referral_bonus_percent,omitempty"`
	ReferralMaxPerMonth   *int     `json:"referral_max_per_month,omitempty"`
}

type SubscribeCustomerRequest struct {
	CustomerID      int64  `json:"customer_id"`
	PlanID          int64  `json:"plan_id"`
	DurationMonths  int    `json:"duration_months,omitempty"`
}

type MembershipBenefits struct {
	PlanID                 int64   `json:"plan_id"`
	PlanName               string  `json:"plan_name"`
	FreeDelivery           bool    `json:"free_delivery"`
	DiscountPercent        float64 `json:"discount_percent"`
	MaxDiscountPercent     float64 `json:"max_discount_percent"`
	ReferralBonusPercent   float64 `json:"referral_bonus_percent"`
	ReferralMaxPerMonth    int     `json:"referral_max_per_month"`
	ExpiresAt              time.Time `json:"expires_at"`
	IsActive               bool    `json:"is_active"`
}