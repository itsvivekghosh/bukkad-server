package authz

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"
)

// Policy represents an authorization policy
type Policy struct {
	ID         string
	Effect     string // "allow" or "deny"
	Resources  []string
	Actions    []string
	Conditions map[string]interface{} // CEL expressions
	Priority   int
}

// AuthzRequest represents an authorization request
type AuthzRequest struct {
	Subject  string
	Tenant   string
	Resource string
	Action   string
	Context  map[string]interface{}
}

// AuthzDecision represents the authorization decision
type AuthzDecision struct {
	Allowed  bool
	Reason   string
	Policies []string
}

// PolicyEngine evaluates authorization policies
type PolicyEngine struct {
	store PolicyStore
	cache *PermissionCache
	mu    sync.RWMutex
}

// PolicyStore defines the interface for policy storage
type PolicyStore interface {
	GetPolicies(ctx context.Context, subject string) ([]*Policy, error)
}

// PermissionCache caches authorization decisions
type PermissionCache struct {
	mu      sync.RWMutex
	entries map[string]*PermissionEntry
	ttl     time.Duration
}

type PermissionEntry struct {
	decision  *AuthzDecision
	expiresAt time.Time
}

func NewPermissionCache(ttl time.Duration) *PermissionCache {
	c := &PermissionCache{
		entries: make(map[string]*PermissionEntry),
		ttl:     ttl,
	}
	// Start cleanup goroutine
	go c.cleanupLoop()
	return c
}

func (c *PermissionCache) Get(key string) (*AuthzDecision, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	entry, ok := c.entries[key]
	if !ok || time.Now().After(entry.expiresAt) {
		return nil, false
	}
	return entry.decision, true
}

func (c *PermissionCache) Set(key string, decision *AuthzDecision) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if len(c.entries) >= 100000 {
		// Simple eviction: remove random entries
		count := 0
		for k := range c.entries {
			delete(c.entries, k)
			count++
			if count >= 1000 {
				break
			}
		}
	}

	c.entries[key] = &PermissionEntry{
		decision:  decision,
		expiresAt: time.Now().Add(c.ttl),
	}
}

func (c *PermissionCache) cleanupLoop() {
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()

	for range ticker.C {
		c.mu.Lock()
		now := time.Now()
		for k, v := range c.entries {
			if now.After(v.expiresAt) {
				delete(c.entries, k)
			}
		}
		c.mu.Unlock()
	}
}

func NewPolicyEngine(store PolicyStore) *PolicyEngine {
	return &PolicyEngine{
		store: store,
		cache: NewPermissionCache(5 * time.Minute),
	}
}

func (e *PolicyEngine) Evaluate(ctx context.Context, req *AuthzRequest) (*AuthzDecision, error) {
	// Check cache
	cacheKey := fmt.Sprintf("%s:%s:%s:%s", req.Subject, req.Tenant, req.Resource, req.Action)
	if cached, ok := e.cache.Get(cacheKey); ok {
		return cached, nil
	}

	// Load policies
	policies, err := e.store.GetPolicies(ctx, req.Subject)
	if err != nil {
		return nil, fmt.Errorf("failed to load policies: %w", err)
	}

	decision := &AuthzDecision{Allowed: false}

	// Evaluate policies in priority order (higher priority first)
	sortedPolicies := sortPoliciesByPriority(policies)

	for _, policy := range sortedPolicies {
		if e.matches(policy, req) {
			if policy.Effect == "deny" {
				decision = &AuthzDecision{Allowed: false, Reason: "explicit_deny", Policies: []string{policy.ID}}
				break
			}
			if policy.Effect == "allow" {
				decision = &AuthzDecision{Allowed: true, Reason: policy.ID, Policies: []string{policy.ID}}
			}
		}
	}

	// Cache decision
	e.cache.Set(cacheKey, decision)

	return decision, nil
}

func (e *PolicyEngine) matches(policy *Policy, req *AuthzRequest) bool {
	// Check resources
	resourceMatch := false
	for _, res := range policy.Resources {
		if res == "*" || res == req.Resource || strings.HasPrefix(req.Resource, res) {
			resourceMatch = true
			break
		}
	}
	if !resourceMatch {
		return false
	}

	// Check actions
	actionMatch := false
	for _, act := range policy.Actions {
		if act == "*" || act == req.Action {
			actionMatch = true
			break
		}
	}
	if !actionMatch {
		return false
	}

	// Check conditions (simplified - in production use CEL)
	for _, condition := range policy.Conditions {
		if !e.evaluateCondition(condition, req.Context) {
			return false
		}
	}

	return true
}

func (e *PolicyEngine) evaluateCondition(condition interface{}, ctx map[string]interface{}) bool {
	// Simplified condition evaluation
	// In production, use CEL (Common Expression Language)
	if cond, ok := condition.(map[string]interface{}); ok {
		if field, ok := cond["field"].(string); ok {
			if expected, ok := cond["equals"].(string); ok {
				if actual, ok := ctx[field].(string); ok {
					return actual == expected
				}
			}
		}
	}
	return true // Default allow if condition can't be evaluated
}

func sortPoliciesByPriority(policies []*Policy) []*Policy {
	// Simple bubble sort by priority (descending)
	sorted := make([]*Policy, len(policies))
	copy(sorted, policies)

	for i := 0; i < len(sorted); i++ {
		for j := i + 1; j < len(sorted); j++ {
			if sorted[j].Priority > sorted[i].Priority {
				sorted[i], sorted[j] = sorted[j], sorted[i]
			}
		}
	}

	return sorted
}
