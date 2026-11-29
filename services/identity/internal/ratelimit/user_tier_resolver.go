package ratelimit

import (
	"context"
	"time"

	"com.bhukkad/identity/internal/util"
)

// UserTierResolver resolves the current user's membership tier for
// rate limiting and feature gating.
type UserTierResolver struct {
	securityUtils         *util.SecurityUtils
	customerMembershipRepo CustomerMembershipRepository
}

const (
	TierFree  = "free"
	TierSilver = "silver"
	TierGold   = "gold"
	TierPlatinum = "platinum"
)

// NewUserTierResolver creates a new UserTierResolver.
func NewUserTierResolver(securityUtils *util.SecurityUtils, customerMembershipRepo CustomerMembershipRepository) *UserTierResolver {
	return &UserTierResolver{
		securityUtils:         securityUtils,
		customerMembershipRepo: customerMembershipRepo,
	}
}

// ResolveCurrentTier resolves the current user's tier based on their active
// membership. Returns "free" if no active membership or user is not authenticated.
func (r *UserTierResolver) ResolveCurrentTier(ctx context.Context) string {
	userID, err := r.securityUtils.GetCurrentUserID(ctx)
	if err != nil || userID == 0 {
		return TierFree
	}

	membership, err := r.customerMembershipRepo.FindActiveMembership(userID, time.Now())
	if err != nil || membership == nil {
		return TierFree
	}

	tierLevel := membership.TierLevel
	switch tierLevel {
	case 1:
		return TierSilver
	case 2:
		return TierGold
	case 3:
		return TierPlatinum
	default:
		return TierFree
	}
}

// CustomerMembershipRepository is an interface for customer membership access.
type CustomerMembershipRepository interface {
	FindActiveMembership(userID int64, now time.Time) (*CustomerMembership, error)
}

// CustomerMembership represents a customer's membership.
type CustomerMembership struct {
	UserID       int64
	TierLevel    int
	PlanID       int64
	StartedAt    time.Time
	ExpiresAt    time.Time
	IsActive     bool
}
