package authz

import (
	"testing"
)

func TestResourceOwnershipPolicy_OwnerAllowed(t *testing.T) {
	p := NewResourceOwnershipPolicy(RoleAdmin, nil)
	principal := &Principal{UserID: 42, Roles: []Role{RoleCustomer}}

	if !p.Authorize(principal, ResourceOrder, ActionRead, 42) {
		t.Fatalf("owner should be allowed")
	}
}

func TestResourceOwnershipPolicy_NonOwnerDenied(t *testing.T) {
	var denied int
	p := NewResourceOwnershipPolicy(RoleAdmin, func(_ *Principal, _ Resource, _ Action, _ error) {
		denied++
	})
	principal := &Principal{UserID: 7, Roles: []Role{RoleCustomer}}

	allowed := p.Authorize(principal, ResourceOrder, ActionRead, 42)
	if allowed {
		t.Fatalf("non-owner should be denied")
	}
	if denied != 1 {
		t.Fatalf("denial listener should fire once, fired %d", denied)
	}
}

func TestResourceOwnershipPolicy_OverrideRoleAllowed(t *testing.T) {
	p := NewResourceOwnershipPolicy(RoleAdmin, nil)
	principal := &Principal{UserID: 7, Roles: []Role{RoleAdmin}}

	if !p.Authorize(principal, ResourceOrder, ActionDelete, 42) {
		t.Fatalf("override role should be allowed")
	}
}

func TestResourceOwnershipPolicy_NilPrincipalDenied(t *testing.T) {
	var gotReason error
	p := NewResourceOwnershipPolicy(RoleAdmin, func(_ *Principal, _ Resource, _ Action, reason error) {
		gotReason = reason
	})

	allowed := p.Authorize(nil, ResourceOrder, ActionRead, 42)
	if allowed {
		t.Fatal("nil principal must be denied")
	}
	if gotReason == nil {
		t.Fatal("denial listener should fire for nil principal")
	}
}

func TestResourceOwnershipPolicy_NoOverrideRole(t *testing.T) {
	// Empty override role disables the bypass: even an ADMIN is denied unless owner.
	p := NewResourceOwnershipPolicy("", nil)
	principal := &Principal{UserID: 7, Roles: []Role{RoleAdmin}}

	if p.Authorize(principal, ResourceOrder, ActionRead, 42) {
		t.Fatalf("expected denial without override role")
	}
	if !p.Authorize(principal, ResourceOrder, ActionRead, 7) {
		t.Fatalf("owner should still be allowed")
	}
}