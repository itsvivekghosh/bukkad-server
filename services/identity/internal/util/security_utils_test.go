package util

import (
	"context"
	"errors"
	"testing"

	"com.bhukkad/identity/internal/entity"
)

// MockCustomerRepository for security utils testing
type MockCustomerRepository struct {
	customers map[int64]*entity.Customer
}

func NewMockCustomerRepository() *MockCustomerRepository {
	return &MockCustomerRepository{customers: make(map[int64]*entity.Customer)}
}

func (r *MockCustomerRepository) Create(ctx context.Context, c *entity.Customer) error {
	r.customers[c.ID] = c
	return nil
}

func (r *MockCustomerRepository) FindByID(ctx context.Context, id int64) (*entity.Customer, error) {
	c, ok := r.customers[id]
	if !ok {
		return nil, errors.New("customer not found")
	}
	return c, nil
}

func (r *MockCustomerRepository) FindByEmail(ctx context.Context, email string) (*entity.Customer, error) {
	for _, c := range r.customers {
		if c.Email == email {
			return c, nil
		}
	}
	return nil, errors.New("customer not found")
}

func (r *MockCustomerRepository) FindByEmailAndIsActiveTrue(ctx context.Context, email string) (*entity.Customer, error) {
	return r.FindByEmail(ctx, email)
}

func (r *MockCustomerRepository) FindByReferralCode(ctx context.Context, code string) (*entity.Customer, error) {
	for _, c := range r.customers {
		if c.ReferralCode == code {
			return c, nil
		}
	}
	return nil, errors.New("customer not found")
}

func (r *MockCustomerRepository) Update(ctx context.Context, c *entity.Customer) error {
	r.customers[c.ID] = c
	return nil
}

func (r *MockCustomerRepository) ExistsByEmail(ctx context.Context, email string) (bool, error) {
	for _, c := range r.customers {
		if c.Email == email {
			return true, nil
		}
	}
	return false, nil
}

func (r *MockCustomerRepository) ExistsByID(ctx context.Context, id int64) (bool, error) {
	_, ok := r.customers[id]
	return ok, nil
}

func TestSecurityUtils_GetCurrentUser(t *testing.T) {
	repo := NewMockCustomerRepository()
	repo.customers[1] = &entity.Customer{
		ID:         1,
		Email:      "test@example.com",
		FullName:   "Test User",
		Role:       "CUSTOMER",
		IsActive:   true,
	}

	su := NewSecurityUtils(repo)

	// getCurrentPrincipal returns nil in this test impl, so GetCurrentUser will fail
	_, err := su.GetCurrentUser(context.Background())
	if err == nil {
		t.Fatal("expected error for nil principal")
	}
}

func TestSecurityUtils_IsCurrentUser(t *testing.T) {
	repo := NewMockCustomerRepository()
	su := NewSecurityUtils(repo)

	// getCurrentPrincipal returns nil, so IsCurrentUser should return false
	if su.IsCurrentUser(context.Background(), 1) {
		t.Fatal("expected false for nil principal")
	}
}
