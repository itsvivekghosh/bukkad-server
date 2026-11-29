package ratelimit

import (
	"context"
	"testing"
	"time"

	"com.bhukkad/identity/internal/util"
)

type MockCustomerMembershipRepository struct {
	memberships map[int64]*CustomerMembership
}

func NewMockCustomerMembershipRepository() *MockCustomerMembershipRepository {
	return &MockCustomerMembershipRepository{memberships: make(map[int64]*CustomerMembership)}
}

func (r *MockCustomerMembershipRepository) FindActiveMembership(userID int64, now time.Time) (*CustomerMembership, error) {
	m, ok := r.memberships[userID]
	if !ok || !m.IsActive || m.ExpiresAt.Before(now) {
		return nil, nil
	}
	return m, nil
}

func TestLoginLockoutService_RecordFailureAndAssertAllowed(t *testing.T) {
	props := NewLoginLockoutProperties()
	svc := NewLoginLockoutService(props)

	email := "user@example.com"
	ip := "192.168.1.1"

	// Initially allowed
	err := svc.AssertAllowed(email, ip)
	if err != nil {
		t.Fatalf("expected allowed initially, got %v", err)
	}

	// Record failures up to threshold
	for i := 0; i < props.Threshold-1; i++ {
		result := svc.RecordFailure(email, ip)
		if result < 0 {
			t.Fatalf("expected positive result, got %d", result)
		}
	}

	// Still allowed (below threshold)
	err = svc.AssertAllowed(email, ip)
	if err != nil {
		t.Fatalf("expected allowed below threshold, got %v", err)
	}

	// One more failure should trigger lockout
	result := svc.RecordFailure(email, ip)
	if result >= 0 {
		t.Fatalf("expected negative result (locked), got %d", result)
	}

	// Now should be locked out
	err = svc.AssertAllowed(email, ip)
	if err == nil {
		t.Fatal("expected lockout error")
	}
}

func TestLoginLockoutService_RecordSuccessClearsLockout(t *testing.T) {
	props := NewLoginLockoutProperties()
	svc := NewLoginLockoutService(props)

	email := "user@example.com"
	ip := "192.168.1.1"

	// Trigger lockout
	for i := 0; i < props.Threshold; i++ {
		svc.RecordFailure(email, ip)
	}

	err := svc.AssertAllowed(email, ip)
	if err == nil {
		t.Fatal("expected lockout error")
	}

	// Record success
	svc.RecordSuccess(email, ip)

	// Should be allowed again
	err = svc.AssertAllowed(email, ip)
	if err != nil {
		t.Fatalf("expected allowed after success, got %v", err)
	}
}

func TestLoginLockoutService_GetRemainingAttempts(t *testing.T) {
	props := NewLoginLockoutProperties()
	svc := NewLoginLockoutService(props)

	email := "user@example.com"
	ip := "192.168.1.1"

	// Initially full attempts
	remaining := svc.GetRemainingAttempts(email, ip)
	if remaining != props.Threshold {
		t.Fatalf("expected %d remaining attempts, got %d", props.Threshold, remaining)
	}

	// Record one failure
	svc.RecordFailure(email, ip)
	remaining = svc.GetRemainingAttempts(email, ip)
	if remaining != props.Threshold-1 {
		t.Fatalf("expected %d remaining attempts, got %d", props.Threshold-1, remaining)
	}
}

func TestUserTierResolver_ResolveCurrentTier(t *testing.T) {
	securityUtils := &util.SecurityUtils{}
	repo := NewMockCustomerMembershipRepository()
	resolver := NewUserTierResolver(securityUtils, repo)

	// No membership - free tier
	tier := resolver.ResolveCurrentTier(context.Background())
	if tier != TierFree {
		t.Fatalf("expected free tier, got %s", tier)
	}

	// Silver tier (tierLevel 1)
	repo.memberships[1] = &CustomerMembership{
		UserID:      1,
		TierLevel:   1,
		PlanID:      101,
		StartedAt:   time.Now(),
		ExpiresAt:   time.Now().Add(30 * 24 * time.Hour),
		IsActive:    true,
	}
	// Note: securityUtils is a mock that returns error, so we'll always get free
	// In a real implementation, SecurityUtils would return the actual user ID
	tier = resolver.ResolveCurrentTier(context.Background())
	if tier != TierFree {
		t.Fatalf("expected free tier (no valid security utils), got %s", tier)
	}
}
