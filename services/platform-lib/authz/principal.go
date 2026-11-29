package authz

import "errors"

// Principal represents an authenticated actor.
type Principal struct {
	UserID int64   `json:"user_id"`
	Roles  []Role  `json:"roles"`
}

// Resource represents a protected resource.
type Resource struct {
	ID      string `json:"id"`
	Type    string `json:"type"`
	OwnerID int64  `json:"owner_id"`
}

// Action represents an operation on a resource.
type Action string

const (
	ActionRead    Action = "read"
	ActionWrite   Action = "write"
	ActionDelete  Action = "delete"
	ActionManage  Action = "manage"
)

// Role represents a user role.
type Role string

const (
	RoleAdmin       Role = "admin"
	RoleCustomer    Role = "customer"
	RoleRestaurant  Role = "restaurant"
	RoleDelivery    Role = "delivery"
	RoleAgent       Role = "agent"
	RoleSupport     Role = "support"
)

// Standard resource constants.
var (
	ResourceAdmin     = Resource{Type: "admin"}
	ResourceAnalytics = Resource{Type: "analytics"}
	ResourceOrder     = Resource{Type: "order"}
)

// Authorizer performs authorization checks.
type Authorizer struct {
	ownership *ResourceOwnershipPolicy
	policies  map[Role]map[Resource]map[Action]bool
}

// NewAuthorizer creates an authorizer with no ownership policy.
func NewAuthorizer() *Authorizer {
	return &Authorizer{policies: make(map[Role]map[Resource]map[Action]bool)}
}

// NewAuthorizerWithPolicy creates an authorizer with an ownership policy.
func NewAuthorizerWithPolicy(ownership *ResourceOwnershipPolicy) *Authorizer {
	return &Authorizer{
		ownership: ownership,
		policies:  make(map[Role]map[Resource]map[Action]bool),
	}
}

// Authorize checks role-based access (3-arg form used by commerce).
func (a *Authorizer) Authorize(p *Principal, r Resource, action Action) bool {
	if p == nil || len(p.Roles) == 0 {
		return false
	}
	// Admin role can do anything
	for _, role := range p.Roles {
		if role == RoleAdmin {
			return true
		}
	}
	// Check custom policies
	if perms, ok := a.policies[p.Roles[0]]; ok { // simplified: check first role
		if actions, ok := perms[r]; ok {
			if actions[action] {
				return true
			}
		}
	}
	// Delegate to ownership policy if configured
	if a.ownership != nil {
		return a.ownership.Authorize(p, r, action, 0)
	}
	return false
}

// AuthorizeWithOwner checks authorization with explicit owner ID (4-arg form).
func (a *Authorizer) AuthorizeWithOwner(p *Principal, r Resource, action Action, ownerID int64) bool {
	if a.ownership != nil {
		return a.ownership.Authorize(p, r, action, ownerID)
	}
	return a.Authorize(p, r, action)
}

// SetPolicy sets a custom policy for a role.
func (a *Authorizer) SetPolicy(policy *Policy) {
	if a.policies == nil {
		a.policies = make(map[Role]map[Resource]map[Action]bool)
	}
	a.policies[policy.Role] = policy.Permissions
}

// GetPolicy returns the policy for a role.
func (a *Authorizer) GetPolicy(role Role) *Policy {
	if perms, ok := a.policies[role]; ok {
		return &Policy{Role: role, Permissions: perms}
	}
	return nil
}

// Policy defines role-based permissions.
type Policy struct {
	Role        Role                      `json:"role"`
	Permissions map[Resource]map[Action]bool `json:"permissions"`
}

// Package-level Authorize for convenience (uses default authorizer).
var defaultAuthorizer = func() *Authorizer {
	a := NewAuthorizer()
	// Default policies for common roles
	a.SetPolicy(&Policy{
		Role: RoleCustomer,
		Permissions: map[Resource]map[Action]bool{
			ResourceOrder: {ActionRead: true},
		},
	})
	a.SetPolicy(&Policy{
		Role: RoleRestaurant,
		Permissions: map[Resource]map[Action]bool{
			ResourceOrder: {ActionRead: true, ActionWrite: true},
		},
	})
	a.SetPolicy(&Policy{
		Role: RoleDelivery,
		Permissions: map[Resource]map[Action]bool{
			ResourceOrder: {ActionRead: true},
		},
	})
	a.SetPolicy(&Policy{
		Role: RoleSupport,
		Permissions: map[Resource]map[Action]bool{
			ResourceOrder: {ActionRead: true, ActionWrite: true},
		},
	})
	return a
}()

func Authorize(p *Principal, r Resource, action Action) bool {
	return defaultAuthorizer.Authorize(p, r, action)
}

func AuthorizeByRole(role Role, r Resource, action Action) bool {
	if perms, ok := defaultAuthorizer.policies[role]; ok {
		if actions, ok := perms[r]; ok {
			return actions[action]
		}
	}
	return false
}

func AuthorizeRole(role Role, r Resource, action Action) bool {
	return AuthorizeByRole(role, r, action)
}

// ErrUnauthorized is returned when authorization is denied.
var ErrUnauthorized = errors.New("authz: unauthorized")
