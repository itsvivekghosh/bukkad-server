package authz

import "errors"

// DenialListener is invoked whenever an authorization decision is denied.
// Implementations may record audit events, emit metrics, or raise security
// alerts. It must not mutate the principal.
type DenialListener func(p *Principal, resource Resource, action Action, reason error)

// ResourceOwnershipPolicy authorizes access based on resource ownership in
// addition to role-based permissions. A principal may act on a resource only if
// it owns the resource (principal.UserID == ownerID) or holds an override role
// (by default ADMIN). It is intended to be composed with an Authorizer: check
// role permissions first, then ownership for self-service resources.
type ResourceOwnershipPolicy struct {
	overrideRole Role
	listener     DenialListener
}

// NewResourceOwnershipPolicy creates an ownership policy. overrideRole may be
// empty to disable the override (e.g. only ownership is honored). listener may
// be nil.
func NewResourceOwnershipPolicy(overrideRole Role, listener DenialListener) *ResourceOwnershipPolicy {
	return &ResourceOwnershipPolicy{overrideRole: overrideRole, listener: listener}
}

// Authorize returns true when the principal owns the resource or holds the
// override role; otherwise it returns false and notifies the
// DenialListener (when configured).
func (p *ResourceOwnershipPolicy) Authorize(principal *Principal, resource Resource, action Action, ownerID int64) bool {
	if principal == nil {
		p.deny(nil, resource, action, errors.New("principal is nil"))
		return false
	}
	if p.overrideRole != "" && hasRole(principal, p.overrideRole) {
		return true
	}
	if principal.UserID == ownerID {
		return true
	}
	p.deny(principal, resource, action, ErrUnauthorized)
	return false
}

func (p *ResourceOwnershipPolicy) deny(principal *Principal, resource Resource, action Action, reason error) {
	if p.listener != nil {
		p.listener(principal, resource, action, reason)
	}
}

func hasRole(p *Principal, role Role) bool {
	for _, r := range p.Roles {
		if r == role {
			return true
		}
	}
	return false
}
