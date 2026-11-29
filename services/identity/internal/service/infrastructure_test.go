package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"com.bhukkad/identity/internal/entity"
)

// MockCustomerRepositoryForWallet implements CustomerRepository for wallet sync tests
type MockCustomerRepositoryForWallet struct {
	customers map[int64]*entity.Customer
}

func NewMockCustomerRepositoryForWallet() *MockCustomerRepositoryForWallet {
	return &MockCustomerRepositoryForWallet{
		customers: make(map[int64]*entity.Customer),
	}
}

func (r *MockCustomerRepositoryForWallet) Create(ctx context.Context, c *entity.Customer) error {
	r.customers[c.ID] = c
	return nil
}

func (r *MockCustomerRepositoryForWallet) FindByID(ctx context.Context, id int64) (*entity.Customer, error) {
	c, ok := r.customers[id]
	if !ok {
		return nil, errors.New("customer not found")
	}
	return c, nil
}

func (r *MockCustomerRepositoryForWallet) FindByEmail(ctx context.Context, email string) (*entity.Customer, error) {
	for _, c := range r.customers {
		if c.Email == email {
			return c, nil
		}
	}
	return nil, errors.New("customer not found")
}

func (r *MockCustomerRepositoryForWallet) FindByEmailAndIsActiveTrue(ctx context.Context, email string) (*entity.Customer, error) {
	return r.FindByEmail(ctx, email)
}

func (r *MockCustomerRepositoryForWallet) FindByReferralCode(ctx context.Context, code string) (*entity.Customer, error) {
	for _, c := range r.customers {
		if c.ReferralCode == code {
			return c, nil
		}
	}
	return nil, errors.New("customer not found")
}

func (r *MockCustomerRepositoryForWallet) Update(ctx context.Context, c *entity.Customer) error {
	r.customers[c.ID] = c
	return nil
}

func (r *MockCustomerRepositoryForWallet) ExistsByEmail(ctx context.Context, email string) (bool, error) {
	for _, c := range r.customers {
		if c.Email == email {
			return true, nil
		}
	}
	return false, nil
}

func (r *MockCustomerRepositoryForWallet) ExistsByID(ctx context.Context, id int64) (bool, error) {
	_, ok := r.customers[id]
	return ok, nil
}

func TestCustomerWalletSyncAdapter_SyncWalletBalance(t *testing.T) {
	repo := NewMockCustomerRepositoryForWallet()
	adapter := NewCustomerWalletSyncAdapter(repo)

	ctx := context.Background()

	// Create a customer
	customer := &entity.Customer{
		ID:           1,
		Email:        "test@example.com",
		FullName:     "Test User",
		Role:         entity.RoleCustomer,
		IsActive:     true,
		WalletBalance: 0.0,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}
	err := repo.Create(ctx, customer)
	if err != nil {
		t.Fatalf("failed to create customer: %v", err)
	}

	// Sync wallet balance
	err = adapter.SyncWalletBalance(ctx, 1, 100.50)
	if err != nil {
		t.Fatalf("failed to sync wallet balance: %v", err)
	}

	// Verify balance was updated
	updated, err := repo.FindByID(ctx, 1)
	if err != nil {
		t.Fatalf("failed to get updated customer: %v", err)
	}
	if updated.WalletBalance != 100.50 {
		t.Fatalf("expected wallet balance 100.50, got %f", updated.WalletBalance)
	}

	// Test negative balance
	err = adapter.SyncWalletBalance(ctx, 1, -10.0)
	if err == nil {
		t.Fatal("expected error for negative balance")
	}

	// Test non-existent customer
	err = adapter.SyncWalletBalance(ctx, 999, 50.0)
	if err == nil {
		t.Fatal("expected error for non-existent customer")
	}
}

func TestDeferredWalletCreditAdapter(t *testing.T) {
	adapter := NewDeferredWalletCreditAdapter()

	ctx := context.Background()

	// Credit (deferred - should not error)
	err := adapter.Credit(ctx, 123, 50.00, "referral_bonus", 456, "Referral bonus for customer")
	if err != nil {
		t.Fatalf("failed to credit wallet: %v", err)
	}

	// ReferralBonusEarned should return 0 (deferred)
	bonus := adapter.ReferralBonusEarned(ctx, 123)
	if bonus != 0.0 {
		t.Fatalf("expected bonus 0, got %f", bonus)
	}
}
