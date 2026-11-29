package service

import (
	"context"
	"sync"
	"testing"

	"com.bhukkad/identity/internal/dto/request"
	"com.bhukkad/identity/internal/entity"
)

// fakeAddressRepository is an in-memory AddressRepository for DB-free tests.
type fakeAddressRepository struct {
	mu    sync.Mutex
	items map[int64]*entity.Address
	next  int64
}

func newFakeAddressRepository() *fakeAddressRepository {
	return &fakeAddressRepository{items: make(map[int64]*entity.Address), next: 1}
}

func (r *fakeAddressRepository) Create(_ context.Context, a *entity.Address) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	a.ID = r.next
	r.next++
	cp := *a
	r.items[a.ID] = &cp
	return nil
}

func (r *fakeAddressRepository) FindByID(_ context.Context, id int64) (*entity.Address, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	a, ok := r.items[id]
	if !ok {
		return nil, ErrAddressNotFound
	}
	cp := *a
	return &cp, nil
}

func (r *fakeAddressRepository) FindByCustomerID(_ context.Context, customerID int64) ([]*entity.Address, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []*entity.Address
	for _, a := range r.items {
		if a.CustomerID == customerID {
			cp := *a
			out = append(out, &cp)
		}
	}
	return out, nil
}

func (r *fakeAddressRepository) FindDefaultByCustomerID(_ context.Context, customerID int64) (*entity.Address, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, a := range r.items {
		if a.CustomerID == customerID && a.IsDefault {
			cp := *a
			return &cp, nil
		}
	}
	return nil, ErrAddressNotFound
}

func (r *fakeAddressRepository) Update(_ context.Context, a *entity.Address) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.items[a.ID]; !ok {
		return ErrAddressNotFound
	}
	cp := *a
	r.items[a.ID] = &cp
	return nil
}

func (r *fakeAddressRepository) Delete(_ context.Context, id int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.items[id]; !ok {
		return ErrAddressNotFound
	}
	delete(r.items, id)
	return nil
}

func newTestAddressService() (*AddressService, *fakeAddressRepository) {
	repo := newFakeAddressRepository()
	svc := NewAddressService(NewMockCustomerRepository(), repo, nil)
	return svc, repo
}

func seedAddress(t *testing.T, repo *fakeAddressRepository, customerID int64, isDefault bool) *entity.Address {
	t.Helper()
	a := &entity.Address{CustomerID: customerID, Label: "home", Line1: "1 St", City: "X", IsDefault: isDefault}
	if err := repo.Create(context.Background(), a); err != nil {
		t.Fatalf("seed address: %v", err)
	}
	return a
}

func TestUpdateAddressChangesFields(t *testing.T) {
	svc, repo := newTestAddressService()
	ctx := context.Background()
	a := seedAddress(t, repo, 1, false)

	updated, err := svc.UpdateAddress(ctx, 1, a.ID, request.AddressRequest{
		Label: "work", Line1: "2 Ave", City: "Y", IsDefault: false,
	})
	if err != nil {
		t.Fatalf("UpdateAddress: %v", err)
	}
	if updated.Label != "work" || updated.Line1 != "2 Ave" || updated.City != "Y" {
		t.Fatalf("fields not updated: %+v", updated)
	}
}

func TestUpdateAddressToDefaultClearsOthers(t *testing.T) {
	svc, repo := newTestAddressService()
	ctx := context.Background()
	first := seedAddress(t, repo, 1, true)
	second := seedAddress(t, repo, 1, false)

	if _, err := svc.UpdateAddress(ctx, 1, second.ID, request.AddressRequest{
		Label: "work", Line1: "2 Ave", City: "Y", IsDefault: true,
	}); err != nil {
		t.Fatalf("UpdateAddress: %v", err)
	}

	gotFirst, _ := repo.FindByID(ctx, first.ID)
	gotSecond, _ := repo.FindByID(ctx, second.ID)
	if gotFirst.IsDefault {
		t.Error("previous default should have been cleared")
	}
	if !gotSecond.IsDefault {
		t.Error("updated address should be default")
	}
}

func TestUpdateAddressOwnershipEnforced(t *testing.T) {
	svc, repo := newTestAddressService()
	ctx := context.Background()
	a := seedAddress(t, repo, 2, false) // belongs to customer 2

	_, err := svc.UpdateAddress(ctx, 1, a.ID, request.AddressRequest{Label: "x", Line1: "y", City: "z"})
	if err != ErrAddressNotFound {
		t.Fatalf("expected ErrAddressNotFound, got %v", err)
	}
}

func TestSetDefaultAddressClearsOthers(t *testing.T) {
	svc, repo := newTestAddressService()
	ctx := context.Background()
	first := seedAddress(t, repo, 1, true)
	second := seedAddress(t, repo, 1, false)

	if _, err := svc.SetDefaultAddress(ctx, 1, second.ID); err != nil {
		t.Fatalf("SetDefaultAddress: %v", err)
	}

	gotFirst, _ := repo.FindByID(ctx, first.ID)
	gotSecond, _ := repo.FindByID(ctx, second.ID)
	if gotFirst.IsDefault {
		t.Error("previous default should have been cleared")
	}
	if !gotSecond.IsDefault {
		t.Error("second address should be default")
	}
}

func TestSetDefaultAddressNotFound(t *testing.T) {
	svc, _ := newTestAddressService()
	if _, err := svc.SetDefaultAddress(context.Background(), 1, 999); err != ErrAddressNotFound {
		t.Fatalf("expected ErrAddressNotFound, got %v", err)
	}
}

func TestDeleteAddress(t *testing.T) {
	svc, repo := newTestAddressService()
	ctx := context.Background()
	a := seedAddress(t, repo, 1, false)

	if err := svc.DeleteAddress(ctx, 1, a.ID); err != nil {
		t.Fatalf("DeleteAddress: %v", err)
	}
	if _, err := repo.FindByID(ctx, a.ID); err != ErrAddressNotFound {
		t.Fatalf("address should be deleted, got %v", err)
	}
}

func TestDeleteAddressOwnershipEnforced(t *testing.T) {
	svc, repo := newTestAddressService()
	ctx := context.Background()
	a := seedAddress(t, repo, 2, false)

	if err := svc.DeleteAddress(ctx, 1, a.ID); err != ErrAddressNotFound {
		t.Fatalf("expected ErrAddressNotFound, got %v", err)
	}
	if _, err := repo.FindByID(ctx, a.ID); err != nil {
		t.Fatal("address must not be deleted when ownership check fails")
	}
}

func TestGetAddressOwnershipEnforced(t *testing.T) {
	svc, repo := newTestAddressService()
	ctx := context.Background()
	a := seedAddress(t, repo, 2, false)

	if _, err := svc.GetAddress(ctx, 1, a.ID); err != ErrAddressNotFound {
		t.Fatalf("expected ErrAddressNotFound, got %v", err)
	}
	got, err := svc.GetAddress(ctx, 2, a.ID)
	if err != nil || got.ID != a.ID {
		t.Fatalf("owner should fetch address: %v", err)
	}
}