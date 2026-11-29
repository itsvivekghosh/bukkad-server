package service

import (
	"context"
	"testing"

	"com.bhukkad/identity/internal/dto/request"
	"com.bhukkad/identity/internal/entity"
)

func TestUpdateProfileChangesFields(t *testing.T) {
	custRepo := NewMockCustomerRepository()
	// Only customerRepo is exercised by UpdateProfile; other deps stay nil.
	svc := NewAccountProfileService(nil, nil, nil, nil, custRepo, nil)
	ctx := context.Background()

	c := &entity.Customer{Email: "a@b.c", FullName: "Old", PhoneNumber: "000"}
	if err := custRepo.Create(ctx, c); err != nil {
		t.Fatalf("seed customer: %v", err)
	}

	updated, err := svc.UpdateProfile(ctx, c.ID, request.UpdateProfileRequest{
		FullName:        "New Name",
		PhoneNumber:     "12345",
		ProfileImageURL: "https://img/x.png",
	})
	if err != nil {
		t.Fatalf("UpdateProfile: %v", err)
	}
	if updated.FullName != "New Name" || updated.PhoneNumber != "12345" || updated.ProfileImageURL != "https://img/x.png" {
		t.Fatalf("fields not updated: %+v", updated)
	}
}

func TestUpdateProfilePartialFields(t *testing.T) {
	custRepo := NewMockCustomerRepository()
	svc := NewAccountProfileService(nil, nil, nil, nil, custRepo, nil)
	ctx := context.Background()

	c := &entity.Customer{Email: "a@b.c", FullName: "Keep", PhoneNumber: "999"}
	_ = custRepo.Create(ctx, c)

	// Empty fields must not overwrite existing values.
	updated, err := svc.UpdateProfile(ctx, c.ID, request.UpdateProfileRequest{FullName: "Changed"})
	if err != nil {
		t.Fatalf("UpdateProfile: %v", err)
	}
	if updated.FullName != "Changed" {
		t.Errorf("FullName should update, got %q", updated.FullName)
	}
	if updated.PhoneNumber != "999" {
		t.Errorf("PhoneNumber should be preserved, got %q", updated.PhoneNumber)
	}
}

func TestUpdateProfileNotFound(t *testing.T) {
	custRepo := NewMockCustomerRepository()
	svc := NewAccountProfileService(nil, nil, nil, nil, custRepo, nil)

	_, err := svc.UpdateProfile(context.Background(), 999, request.UpdateProfileRequest{FullName: "X"})
	if err != ErrCustomerNotFound {
		t.Fatalf("expected ErrCustomerNotFound, got %v", err)
	}
}