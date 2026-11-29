package service

import (
	"context"
	"testing"
	"time"

	"com.bhukkad/identity/internal/entity"
	"com.bhukkad/identity/internal/repository"
)

// MockFraudEventRepository for testing
type MockFraudEventRepository struct {
	events map[int64]*entity.FraudEvent
	nextID int64
}

func NewMockFraudEventRepository() *MockFraudEventRepository {
	return &MockFraudEventRepository{
		events: make(map[int64]*entity.FraudEvent),
	}
}

func (r *MockFraudEventRepository) Create(ctx context.Context, event *entity.FraudEvent) error {
	r.nextID++
	event.ID = r.nextID
	event.CreatedAt = time.Now().UTC()
	r.events[event.ID] = event
	return nil
}

func (r *MockFraudEventRepository) FindByID(ctx context.Context, id int64) (*entity.FraudEvent, error) {
	if event, ok := r.events[id]; ok {
		return event, nil
	}
	return nil, repository.ErrNotFound
}

func (r *MockFraudEventRepository) FindWithFilter(ctx context.Context, filter interface{}) ([]*entity.FraudEvent, error) {
	var result []*entity.FraudEvent
	for _, event := range r.events {
		result = append(result, event)
	}
	if len(result) == 0 {
		return nil, nil
	}
	return result, nil
}

func TestFraudService_EvaluateRisk(t *testing.T) {
	repo := NewMockFraudEventRepository()
	customerRepo := NewMockCustomerRepository()
	svc := NewFraudService(repo, customerRepo)

	// Test low risk
	result, err := svc.EvaluateRisk(context.Background(), RiskEvaluationRequest{
		CustomerID: 123,
		ActorID:    "user-123",
		Action:     "login",
		IPAddress:  "192.168.1.1",
		UserAgent:  "Mozilla/5.0",
	})
	if err != nil {
		t.Fatalf("failed to evaluate risk: %v", err)
	}
	if result.RiskScore > 30 {
		t.Fatalf("expected low risk score, got %f", result.RiskScore)
	}
	if result.RiskLevel != "low" {
		t.Fatalf("expected risk level low, got %s", result.RiskLevel)
	}
	if !result.ActionAllowed {
		t.Fatal("expected action to be allowed")
	}

	// Test with customer that doesn't exist - should still work
	result, err = svc.EvaluateRisk(context.Background(), RiskEvaluationRequest{
		CustomerID: 999,
		ActorID:    "user-999",
		Action:     "login",
	})
	if err != nil {
		t.Fatalf("failed to evaluate risk for non-existent customer: %v", err)
	}
}

func TestFraudService_RecordAndGet(t *testing.T) {
	repo := NewMockFraudEventRepository()
	customerRepo := NewMockCustomerRepository()
	svc := NewFraudService(repo, customerRepo)

	// Test RecordFraudEvent directly
	event, err := svc.RecordFraudEvent(context.Background(), RecordFraudRequest{
		CustomerID:     123,
		ActorID:        "user-123",
		Action:         "suspicious_login",
		RiskScore:      85.0,
		RiskLevel:      "critical",
		TriggeredRules: []string{"new_device", "unusual_location"},
		IPAddress:      "10.0.0.1",
		UserAgent:      "Mozilla/5.0",
	})
	if err != nil {
		t.Fatalf("failed to record fraud event: %v", err)
	}
	if event.CustomerID != 123 {
		t.Fatalf("expected customer ID 123, got %d", event.CustomerID)
	}
	if event.RiskScore != 85.0 {
		t.Fatalf("expected risk score 85.0, got %f", event.RiskScore)
	}

	// Test GetFraudEventByID
	found, err := svc.GetFraudEventByID(context.Background(), event.ID)
	if err != nil {
		t.Fatalf("failed to get fraud event: %v", err)
	}
	if found.ID != event.ID {
		t.Fatalf("expected event ID %d, got %d", event.ID, found.ID)
	}

	// Test GetFraudEvents
	events, err := svc.GetFraudEvents(context.Background(), FraudFilter{
		CustomerID: 123,
		Limit:      10,
		Offset:     0,
	})
	if err != nil {
		t.Fatalf("failed to get fraud events: %v", err)
	}
	if len(events) != 1 {
		t.Fatalf("expected 1 fraud event, got %d", len(events))
	}
}

func TestTenantService(t *testing.T) {
	repo := NewMockTenantRepository()
	svc := NewTenantService(repo)

	// Test CreateTenant
	tenant, err := svc.CreateTenant(context.Background(), CreateTenantRequest{
		Name:       "Test Tenant",
		Domain:     "test.example.com",
		BrandName:  "Test Brand",
		Currency:   "USD",
	})
	if err != nil {
		t.Fatalf("failed to create tenant: %v", err)
	}
	if tenant.Name != "Test Tenant" {
		t.Fatalf("expected name Test Tenant, got %s", tenant.Name)
	}
	if tenant.Domain != "test.example.com" {
		t.Fatalf("expected domain test.example.com, got %s", tenant.Domain)
	}
	if tenant.Currency != "USD" {
		t.Fatalf("expected currency USD, got %s", tenant.Currency)
	}
	if !tenant.IsActive {
		t.Fatal("expected tenant to be active")
	}

	// Test duplicate domain
	_, err = svc.CreateTenant(context.Background(), CreateTenantRequest{
		Name:   "Test Tenant 2",
		Domain: "test.example.com",
	})
	if err == nil {
		t.Fatal("expected error for duplicate domain")
	}

	// Test GetTenant
	found, err := svc.GetTenant(context.Background(), tenant.ID)
	if err != nil {
		t.Fatalf("failed to get tenant: %v", err)
	}
	if found.ID != tenant.ID {
		t.Fatalf("expected tenant ID %d, got %d", tenant.ID, found.ID)
	}

	// Test GetTenantByDomain
	found, err = svc.GetTenantByDomain(context.Background(), "test.example.com")
	if err != nil {
		t.Fatalf("failed to get tenant by domain: %v", err)
	}
	if found.ID != tenant.ID {
		t.Fatalf("expected tenant ID %d, got %d", tenant.ID, found.ID)
	}

	// Test ListTenants
	tenants, err := svc.ListTenants(context.Background(), 0, 10)
	if err != nil {
		t.Fatalf("failed to list tenants: %v", err)
	}
	if len(tenants) != 1 {
		t.Fatalf("expected 1 tenant, got %d", len(tenants))
	}

	// Test UpdateTenant
	updated, err := svc.UpdateTenant(context.Background(), tenant.ID, UpdateTenantRequest{
		Name: strPtr("Updated Tenant"),
	})
	if err != nil {
		t.Fatalf("failed to update tenant: %v", err)
	}
	if updated.Name != "Updated Tenant" {
		t.Fatalf("expected name Updated Tenant, got %s", updated.Name)
	}

	// Test DeactivateTenant
	err = svc.DeactivateTenant(context.Background(), tenant.ID)
	if err != nil {
		t.Fatalf("failed to deactivate tenant: %v", err)
	}
	deactivated, err := repo.FindByID(context.Background(), tenant.ID)
	if err != nil {
		t.Fatalf("failed to find deactivated tenant: %v", err)
	}
	if deactivated.IsActive {
		t.Fatal("expected tenant to be inactive")
	}
}

func TestMembershipPlanService(t *testing.T) {
	repo := NewMockMembershipPlanRepository()
	svc := NewMembershipPlanService(repo)

	// Test CreatePlan
	plan, err := svc.CreatePlan(context.Background(), CreateMembershipPlanRequest{
		Name:                  "Premium",
		Description:           "Premium membership",
		PricePerMonth:         9.99,
		FreeDelivery:          true,
		DiscountPercent:       10.0,
		TierLevel:             2,
		MaxDiscountPercent:    20.0,
		ReferralBonusPercent:  5.0,
		ReferralMaxPerMonth:   100,
	})
	if err != nil {
		t.Fatalf("failed to create membership plan: %v", err)
	}
	if plan.Name != "Premium" {
		t.Fatalf("expected name Premium, got %s", plan.Name)
	}
	if plan.PricePerMonth != 9.99 {
		t.Fatalf("expected price 9.99, got %f", plan.PricePerMonth)
	}
	if !plan.IsActive {
		t.Fatal("expected plan to be active")
	}

	// Test GetPlan
	found, err := svc.GetPlan(context.Background(), plan.ID)
	if err != nil {
		t.Fatalf("failed to get plan: %v", err)
	}
	if found.ID != plan.ID {
		t.Fatalf("expected plan ID %d, got %d", plan.ID, found.ID)
	}

	// Test ListActivePlans
	plans, err := svc.ListActivePlans(context.Background())
	if err != nil {
		t.Fatalf("failed to list active plans: %v", err)
	}
	if len(plans) != 1 {
		t.Fatalf("expected 1 active plan, got %d", len(plans))
	}

	// Test UpdatePlan
	updated, err := svc.UpdatePlan(context.Background(), plan.ID, UpdateMembershipPlanRequest{
		Name: strPtr("Premium Plus"),
	})
	if err != nil {
		t.Fatalf("failed to update plan: %v", err)
	}
	if updated.Name != "Premium Plus" {
		t.Fatalf("expected name Premium Plus, got %s", updated.Name)
	}

	// Test DeactivatePlan
	err = svc.DeactivatePlan(context.Background(), plan.ID)
	if err != nil {
		t.Fatalf("failed to deactivate plan: %v", err)
	}
	deactivated, err := repo.FindByID(context.Background(), plan.ID)
	if err != nil {
		t.Fatalf("failed to find deactivated plan: %v", err)
	}
	if deactivated.IsActive {
		t.Fatal("expected plan to be inactive")
	}
}
