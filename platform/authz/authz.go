package authz

import (
	"context"
	"fmt"
	"strings"

	"github.com/open-policy-agent/opa/rego"
)

// Principal represents an authenticated principal (user, service, etc.)
type Principal struct {
	ID          string
	Type        string // "user", "service", "system"
	Roles       []string
	Permissions []string
	TenantID    string
	Metadata    map[string]interface{}
}

// ResourceType represents a resource type
type ResourceType string

const (
	ResourceOrder      ResourceType = "order"
	ResourcePayment    ResourceType = "payment"
	ResourceDelivery   ResourceType = "delivery"
	ResourceRestaurant ResourceType = "restaurant"
	ResourceMenu       ResourceType = "menu"
	ResourceUser       ResourceType = "user"
	ResourceTenant     ResourceType = "tenant"
	ResourceAdmin      ResourceType = "admin"
)

// Action represents an action
type Action string

const (
	ActionCreate Action = "create"
	ActionRead   Action = "read"
	ActionUpdate Action = "update"
	ActionDelete Action = "delete"
	ActionManage Action = "manage"
	ActionList   Action = "list"
)

// AuthorizationRequest represents an authorization request
type AuthorizationRequest struct {
	Principal  *Principal
	Resource   ResourceType
	Action     Action
	ResourceID string
	Context    map[string]interface{}
}

// AuthorizationResult represents the result of an authorization check
type AuthorizationResult struct {
	Allowed bool
	Reason  string
}

// Authorizer handles authorization decisions using OPA
type Authorizer struct {
	query rego.PreparedEvalQuery
}

type PolicyConfig struct {
	PolicyPath string
	DataPath   string
}

// NewAuthorizer creates a new authorizer with the given policy
func NewAuthorizer(ctx context.Context, cfg PolicyConfig) (*Authorizer, error) {
	r := rego.New(
		rego.Query("data.authz.allow"),
		rego.Load([]string{cfg.PolicyPath}, nil),
	)

	query, err := r.PrepareForEval(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to prepare OPA query: %w", err)
	}

	return &Authorizer{query: query}, nil
}

// Authorize checks if the principal is authorized to perform the action on the resource
func (a *Authorizer) Authorize(ctx context.Context, req *AuthorizationRequest) (*AuthorizationResult, error) {
	input := map[string]interface{}{
		"principal": map[string]interface{}{
			"id":          req.Principal.ID,
			"type":        req.Principal.Type,
			"roles":       req.Principal.Roles,
			"permissions": req.Principal.Permissions,
			"tenant_id":   req.Principal.TenantID,
			"metadata":    req.Principal.Metadata,
		},
		"resource":    string(req.Resource),
		"action":      string(req.Action),
		"resource_id": req.ResourceID,
		"context":     req.Context,
	}

	results, err := a.query.Eval(ctx, rego.EvalInput(input))
	if err != nil {
		return nil, fmt.Errorf("failed to evaluate policy: %w", err)
	}

	if len(results) == 0 || len(results[0].Expressions) == 0 {
		return &AuthorizationResult{Allowed: false, Reason: "no policy result"}, nil
	}

	allow, ok := results[0].Expressions[0].Value.(bool)
	if !ok {
		return &AuthorizationResult{Allowed: false, Reason: "policy result is not a boolean"}, nil
	}

	if allow {
		return &AuthorizationResult{Allowed: true, Reason: "authorized"}, nil
	}

	return &AuthorizationResult{Allowed: false, Reason: "denied by policy"}, nil
}

// AuthorizeSimple is a convenience method for simple authorization checks
func (a *Authorizer) AuthorizeSimple(ctx context.Context, principal *Principal, resource ResourceType, action Action) (*AuthorizationResult, error) {
	req := &AuthorizationRequest{
		Principal: principal,
		Resource:  resource,
		Action:    action,
	}
	return a.Authorize(ctx, req)
}

// Allow checks if the subject is allowed to perform the action on the resource (legacy method)
func (a *Authorizer) Allow(ctx context.Context, subject, action, resource string, attributes map[string]interface{}) (bool, error) {
	input := map[string]interface{}{
		"subject":    subject,
		"action":     action,
		"resource":   resource,
		"attributes": attributes,
	}

	results, err := a.query.Eval(ctx, rego.EvalInput(input))
	if err != nil {
		return false, fmt.Errorf("failed to evaluate policy: %w", err)
	}

	if len(results) == 0 || len(results[0].Expressions) == 0 {
		return false, nil
	}

	allow, ok := results[0].Expressions[0].Value.(bool)
	if !ok {
		return false, fmt.Errorf("policy result is not a boolean")
	}

	return allow, nil
}

// AllowWithContext checks authorization with additional context
func (a *Authorizer) AllowWithContext(ctx context.Context, input map[string]interface{}) (bool, error) {
	results, err := a.query.Eval(ctx, rego.EvalInput(input))
	if err != nil {
		return false, fmt.Errorf("failed to evaluate policy: %w", err)
	}

	if len(results) == 0 || len(results[0].Expressions) == 0 {
		return false, nil
	}

	allow, ok := results[0].Expressions[0].Value.(bool)
	if !ok {
		return false, fmt.Errorf("policy result is not a boolean")
	}

	return allow, nil
}

// SimpleAuthorizer provides basic RBAC authorization without OPA
type SimpleAuthorizer struct {
	roles map[string][]string // role -> permissions
}

func NewSimpleAuthorizer() *SimpleAuthorizer {
	return &SimpleAuthorizer{
		roles: map[string][]string{
			"admin":   {"*"},
			"manager": {"read", "write", "delete", "manage"},
			"user":    {"read"},
			"viewer":  {"read"},
		},
	}
}

func (a *SimpleAuthorizer) Allow(subject string, roles []string, action, resource string) bool {
	for _, role := range roles {
		perms, ok := a.roles[role]
		if !ok {
			continue
		}
		for _, perm := range perms {
			if perm == "*" || perm == action || matchPermission(perm, action, resource) {
				return true
			}
		}
	}
	return false
}

func (a *SimpleAuthorizer) Authorize(ctx context.Context, req *AuthorizationRequest) (*AuthorizationResult, error) {
	allowed := a.Allow(req.Principal.ID, req.Principal.Roles, string(req.Action), string(req.Resource))
	if allowed {
		return &AuthorizationResult{Allowed: true, Reason: "authorized by RBAC"}, nil
	}
	return &AuthorizationResult{Allowed: false, Reason: "insufficient permissions"}, nil
}

func matchPermission(perm, action, resource string) bool {
	// Simple pattern matching: "orders:read" matches action="read" resource="orders"
	parts := strings.Split(perm, ":")
	if len(parts) != 2 {
		return false
	}
	return parts[0] == resource && parts[1] == action
}
