package authz

import (
	"testing"
)

func TestAuthorizer_Authorize(t *testing.T) {
	a := NewAuthorizer()

	admin := &Principal{UserID: 1, Roles: []Role{RoleAdmin}}
	if !a.Authorize(admin, ResourceAdmin, ActionDelete) {
		t.Fatalf("expected admin to be authorized")
	}

	customer := &Principal{UserID: 2, Roles: []Role{RoleCustomer}}
	if !Authorize(customer, ResourceOrder, ActionRead) {
		t.Fatalf("expected customer to read orders")
	}
	if Authorize(customer, ResourceOrder, ActionDelete) {
		t.Fatal("expected customer to NOT delete orders")
	}
	if !Authorize(admin, ResourceAnalytics, ActionRead) {
		t.Fatal("expected admin to read analytics")
	}
	if AuthorizeRole(RoleDelivery, ResourceAdmin, ActionRead) {
		t.Fatal("expected delivery agent NOT to read admin")
	}
	if !AuthorizeRole(RoleSupport, ResourceOrder, ActionWrite) {
		t.Fatal("expected support to write orders")
	}
}

func TestAuthorizer_Authorize_WithCustomPolicy(t *testing.T) {
	a := NewAuthorizer()
	policy := &Policy{
		Role:        RoleSupport,
		Permissions: map[Resource]map[Action]bool{
			ResourceOrder: {ActionRead: true, ActionWrite: true},
		},
	}
	a.SetPolicy(policy)
	if got := a.GetPolicy(RoleSupport); got == nil {
		t.Fatal("expected non-nil policy for support")
	} else if !got.Permissions[ResourceOrder][ActionWrite] {
		t.Fatal("expected support to write orders after policy update")
	}
}