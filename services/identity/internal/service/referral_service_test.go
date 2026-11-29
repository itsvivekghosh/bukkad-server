package service

import (
	"context"
	"sync"
	"testing"
	"time"

	"com.bhukkad/identity/internal/entity"
	"com.bhukkad/identity/internal/repository"
)

// MockAffiliateCodeRepository for testing
type MockAffiliateCodeRepository struct {
	mu     sync.RWMutex
	codes  map[string]*entity.AffiliateCode
	nextID int64
}

func NewMockAffiliateCodeRepository() *MockAffiliateCodeRepository {
	return &MockAffiliateCodeRepository{
		codes: make(map[string]*entity.AffiliateCode),
	}
}

func (r *MockAffiliateCodeRepository) Create(ctx context.Context, ac *entity.AffiliateCode) error {
	r.nextID++
	ac.ID = r.nextID
	now := time.Now().UTC()
	if ac.CreatedAt.IsZero() { ac.CreatedAt = now }
	ac.UpdatedAt = now
	r.codes[ac.Code] = ac
	return nil
}

func (r *MockAffiliateCodeRepository) FindByID(ctx context.Context, id int64) (*entity.AffiliateCode, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	for _, ac := range r.codes {
		if ac.ID == id {
			return ac, nil
		}
	}
	return nil, repository.ErrNotFound
}

func (r *MockAffiliateCodeRepository) FindByCode(ctx context.Context, code string) (*entity.AffiliateCode, error) {
	if ac, ok := r.codes[code]; ok {
		return ac, nil
	}
	return nil, repository.ErrNotFound
}

func (r *MockAffiliateCodeRepository) FindByChannel(ctx context.Context, channel string) ([]*entity.AffiliateCode, error) {
	var result []*entity.AffiliateCode
	for _, ac := range r.codes {
		if ac.Channel == channel {
			result = append(result, ac)
		}
	}
	return result, nil
}

func (r *MockAffiliateCodeRepository) Update(ctx context.Context, ac *entity.AffiliateCode) error {
	if _, ok := r.codes[ac.Code]; !ok {
		return repository.ErrNotFound
	}
	ac.UpdatedAt = time.Now().UTC()
	r.codes[ac.Code] = ac
	return nil
}

func (r *MockAffiliateCodeRepository) List(ctx context.Context, offset, limit int) ([]*entity.AffiliateCode, error) {
	var out []*entity.AffiliateCode
	for _, c := range r.codes {
		out = append(out, c)
	}
	return out, nil
}

func (r *MockAffiliateCodeRepository) Delete(ctx context.Context, id int64) error {
	for code, c := range r.codes {
		if c.ID == id {
			delete(r.codes, code)
			return nil
		}
	}
	return repository.ErrNotFound
}

// MockAffiliateReferralRepository for testing
type MockAffiliateReferralRepository struct {
	referrals map[int64]*entity.AffiliateReferral
	nextID    int64
}

func NewMockAffiliateReferralRepository() *MockAffiliateReferralRepository {
	return &MockAffiliateReferralRepository{
		referrals: make(map[int64]*entity.AffiliateReferral),
	}
}

func (r *MockAffiliateReferralRepository) Create(ctx context.Context, ar *entity.AffiliateReferral) error {
	r.nextID++
	ar.ID = r.nextID
	now := time.Now().UTC()
	if ar.CreatedAt.IsZero() { ar.CreatedAt = now }
	r.referrals[ar.ID] = ar
	return nil
}

func (r *MockAffiliateReferralRepository) FindByReferredUserID(ctx context.Context, userID int64) (*entity.AffiliateReferral, error) {
	for _, ar := range r.referrals {
		if ar.ReferredUserID == userID {
			return ar, nil
		}
	}
	return nil, repository.ErrNotFound
}

func (r *MockAffiliateReferralRepository) FindByAffiliateCode(ctx context.Context, code string) ([]*entity.AffiliateReferral, error) {
	var result []*entity.AffiliateReferral
	for _, ar := range r.referrals {
		if ar.AffiliateCode == code {
			result = append(result, ar)
		}
	}
	return result, nil
}

func TestReferralService_ValidateAndProcess(t *testing.T) {
	customerRepo := NewMockCustomerRepository()
	affiliateCodeRepo := NewMockAffiliateCodeRepository()
	affiliateReferralRepo := NewMockAffiliateReferralRepository()

	svc := NewReferralService(customerRepo, affiliateCodeRepo, affiliateReferralRepo)

	// Create a customer
	customer := &entity.Customer{
		Email:        "referrer@example.com",
		FullName:     "Referrer User",
		Role:         entity.RoleCustomer,
		IsActive:     true,
		ReferralCode: "REF123",
		CreatedAt:    time.Now().UTC(),
		UpdatedAt:    time.Now().UTC(),
	}
	customerRepo.Create(context.Background(), customer)

	// Create an affiliate code matching the customer's referral code
	affiliateCode := &entity.AffiliateCode{
		Code:          customer.ReferralCode,
		Name:          "Test Referral",
		Channel:       "web",
		RewardAmount:  10.0,
		MaxUses:       100,
		IsActive:      true,
		CreatedAt:     time.Now().UTC(),
		UpdatedAt:     time.Now().UTC(),
	}
	affiliateCodeRepo.Create(context.Background(), affiliateCode)

	// Test ValidateReferralCode - valid code
	ac, err := svc.ValidateReferralCode(context.Background(), customer.ReferralCode, 999)
	if err != nil {
		t.Fatalf("failed to validate referral code: %v", err)
	}
	if ac.Code != customer.ReferralCode {
		t.Fatalf("expected code %s, got %s", customer.ReferralCode, ac.Code)
	}

	// Test ValidateReferralCode - invalid code
	_, err = svc.ValidateReferralCode(context.Background(), "INVALID", 999)
	if err == nil {
		t.Fatal("expected error for invalid referral code")
	}

	// Test ProcessReferral - customer refers user 999 using their own code
	err = svc.ProcessReferral(context.Background(), customer.ID, 999, customer.ReferralCode)
	if err != nil {
		t.Fatalf("failed to process referral: %v", err)
	}

	// Verify loyalty points were updated
	updatedCustomer, err := customerRepo.FindByID(context.Background(), customer.ID)
	if err != nil {
		t.Fatalf("failed to get updated customer: %v", err)
	}
	if updatedCustomer.LoyaltyPoints <= 0 {
		t.Fatal("expected loyalty points to be updated")
	}

	// Test ProcessReferral - already used
	err = svc.ProcessReferral(context.Background(), customer.ID, 999, "TESTREF")
	if err == nil {
		t.Fatal("expected error for already used referral")
	}

	// Test GetReferralStats
	stats, err := svc.GetReferralStats(context.Background(), customer.ID)
	if err != nil {
		t.Fatalf("failed to get referral stats: %v", err)
	}
	if stats.ReferralCode != "REF123" {
		t.Fatalf("expected referral code REF123, got %s", stats.ReferralCode)
	}
	if stats.TotalReferrals != 1 {
		t.Fatalf("expected 1 referral, got %d", stats.TotalReferrals)
	}
}

func TestAffiliateCodeManagementService(t *testing.T) {
	repo := NewMockAffiliateCodeRepository()
	svc := NewAffiliateCodeManagementService(repo)

	// Test CreateAffiliateCode
	ac, err := svc.CreateAffiliateCode(context.Background(), CreateAffiliateCodeRequest{
		Name:         "Test Influencer",
		Channel:      "instagram",
		RewardAmount: 25.0,
		MaxUses:      50,
	})
	if err != nil {
		t.Fatalf("failed to create affiliate code: %v", err)
	}
	if ac.Code == "" {
		t.Fatal("expected non-empty affiliate code")
	}
	if ac.Name != "Test Influencer" {
		t.Fatalf("expected name Test Influencer, got %s", ac.Name)
	}
	if ac.RewardAmount != 25.0 {
		t.Fatalf("expected reward amount 25.0, got %f", ac.RewardAmount)
	}

	// Test UpdateAffiliateCode
	updated, err := svc.UpdateAffiliateCode(context.Background(), ac.Code, UpdateAffiliateCodeRequest{
		Name:         strPtr("Updated Influencer"),
		RewardAmount: floatPtr(50.0),
		IsActive:     boolPtr(false),
	})
	if err != nil {
		t.Fatalf("failed to update affiliate code: %v", err)
	}
	if updated.Name != "Updated Influencer" {
		t.Fatalf("expected name Updated Influencer, got %s", updated.Name)
	}
	if updated.RewardAmount != 50.0 {
		t.Fatalf("expected reward amount 50.0, got %f", updated.RewardAmount)
	}
	if updated.IsActive {
		t.Fatal("expected affiliate code to be inactive")
	}

	// Test ListAffiliateCodes
	codes, err := svc.ListAffiliateCodes(context.Background(), "instagram")
	if err != nil {
		t.Fatalf("failed to list affiliate codes: %v", err)
	}
	if len(codes) != 1 {
		t.Fatalf("expected 1 affiliate code, got %d", len(codes))
	}

	// Test DeactivateAffiliateCode
	err = svc.DeactivateAffiliateCode(context.Background(), ac.Code)
	if err != nil {
		t.Fatalf("failed to deactivate affiliate code: %v", err)
	}
	deactivated, err := repo.FindByCode(context.Background(), ac.Code)
	if err != nil {
		t.Fatalf("failed to find deactivated code: %v", err)
	}
	if deactivated.IsActive {
		t.Fatal("expected affiliate code to be inactive")
	}
}

func strPtr(s string) *string { return &s }
func floatPtr(f float64) *float64 { return &f }
func boolPtr(b bool) *bool { return &b }
