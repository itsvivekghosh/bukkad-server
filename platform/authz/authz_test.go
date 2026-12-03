package authz_test

import (
	"context"
	"testing"

	"github.com/bhukkad/platform/authz"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewSimpleAuthorizer(t *testing.T) {
	a := authz.NewSimpleAuthorizer()
	require.NotNil(t, a)
}

func TestSimpleAuthorizer_Allow_Admin(t *testing.T) {
	a := authz.NewSimpleAuthorizer()
	
	// Admin should have all permissions
	allowed := a.Allow("user1", []string{"admin"}, "read", "orders")
	assert.True(t, allowed)
	
	allowed = a.Allow("user1", []string{"admin"}, "write", "orders")
	assert.True(t, allowed)
	
	allowed = a.Allow("user1", []string{"admin"}, "delete", "orders")
	assert.True(t, allowed)
	
	allowed = a.Allow("user1", []string{"admin"}, "manage", "anything")
	assert.True(t, allowed)
}

func TestSimpleAuthorizer_Allow_Manager(t *testing.T) {
	a := authz.NewSimpleAuthorizer()
	
	// Manager should have read, write, delete, manage
	allowed := a.Allow("user1", []string{"manager"}, "read", "orders")
	assert.True(t, allowed)
	
	allowed = a.Allow("user1", []string{"manager"}, "write", "orders")
	assert.True(t, allowed)
	
	allowed = a.Allow("user1", []string{"manager"}, "delete", "orders")
	assert.True(t, allowed)
	
	allowed = a.Allow("user1", []string{"manager"}, "manage", "orders")
	assert.True(t, allowed)
}

func TestSimpleAuthorizer_Allow_User(t *testing.T) {
	a := authz.NewSimpleAuthorizer()
	
	// User should only have read
	allowed := a.Allow("user1", []string{"user"}, "read", "orders")
	assert.True(t, allowed)
	
	allowed = a.Allow("user1", []string{"user"}, "write", "orders")
	assert.False(t, allowed)
	
	allowed = a.Allow("user1", []string{"user"}, "delete", "orders")
	assert.False(t, allowed)
}

func TestSimpleAuthorizer_Allow_Viewer(t *testing.T) {
	a := authz.NewSimpleAuthorizer()
	
	// Viewer should only have read
	allowed := a.Allow("user1", []string{"viewer"}, "read", "orders")
	assert.True(t, allowed)
	
	allowed = a.Allow("user1", []string{"viewer"}, "write", "orders")
	assert.False(t, allowed)
}

func TestSimpleAuthorizer_Allow_MultipleRoles(t *testing.T) {
	a := authz.NewSimpleAuthorizer()
	
	// User with multiple roles - should get union of permissions
	allowed := a.Allow("user1", []string{"user", "manager"}, "write", "orders")
	assert.True(t, allowed)
}

func TestSimpleAuthorizer_Allow_ResourceActionMatch(t *testing.T) {
	a := authz.NewSimpleAuthorizer()
	
	// Test resource:action pattern matching
	// The simple authorizer uses "resource:action" format
	// But our implementation checks role permissions directly
	
	// Manager has "write" permission which should match action="write" on any resource
	allowed := a.Allow("user1", []string{"manager"}, "write", "payments")
	assert.True(t, allowed)
	
	// Manager has "read" permission
	allowed = a.Allow("user1", []string{"manager"}, "read", "deliveries")
	assert.True(t, allowed)
}

func TestSimpleAuthorizer_Allow_UnknownRole(t *testing.T) {
	a := authz.NewSimpleAuthorizer()
	
	// Unknown role should not grant any permissions
	allowed := a.Allow("user1", []string{"unknown_role"}, "read", "orders")
	assert.False(t, allowed)
}

func TestSimpleAuthorizer_Allow_EmptyRoles(t *testing.T) {
	a := authz.NewSimpleAuthorizer()
	
	// Empty roles should not grant any permissions
	allowed := a.Allow("user1", []string{}, "read", "orders")
	assert.False(t, allowed)
}

func TestSimpleAuthorizer_Authorize(t *testing.T) {
	a := authz.NewSimpleAuthorizer()
	
	ctx := context.Background()
	req := &authz.AuthorizationRequest{
		Principal: &authz.Principal{
			ID:    "user1",
			Roles: []string{"manager"},
		},
		Resource: authz.ResourceOrder,
		Action:   authz.ActionRead,
	}
	
	result, err := a.Authorize(ctx, req)
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.True(t, result.Allowed)
	assert.Equal(t, "authorized by RBAC", result.Reason)
}

func TestSimpleAuthorizer_Authorize_Denied(t *testing.T) {
	a := authz.NewSimpleAuthorizer()
	
	ctx := context.Background()
	req := &authz.AuthorizationRequest{
		Principal: &authz.Principal{
			ID:    "user1",
			Roles: []string{"user"},
		},
		Resource: authz.ResourceOrder,
		Action:   authz.ActionManage,
	}
	
	result, err := a.Authorize(ctx, req)
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.False(t, result.Allowed)
	assert.Equal(t, "insufficient permissions", result.Reason)
}

func TestConstants(t *testing.T) {
	// Verify constants are defined correctly
	assert.Equal(t, authz.ResourceOrder, authz.ResourceType("order"))
	assert.Equal(t, authz.ResourcePayment, authz.ResourceType("payment"))
	assert.Equal(t, authz.ResourceDelivery, authz.ResourceType("delivery"))
	assert.Equal(t, authz.ResourceRestaurant, authz.ResourceType("restaurant"))
	assert.Equal(t, authz.ResourceMenu, authz.ResourceType("menu"))
	assert.Equal(t, authz.ResourceUser, authz.ResourceType("user"))
	assert.Equal(t, authz.ResourceTenant, authz.ResourceType("tenant"))
	assert.Equal(t, authz.ResourceAdmin, authz.ResourceType("admin"))

	assert.Equal(t, authz.ActionCreate, authz.Action("create"))
	assert.Equal(t, authz.ActionRead, authz.Action("read"))
	assert.Equal(t, authz.ActionUpdate, authz.Action("update"))
	assert.Equal(t, authz.ActionDelete, authz.Action("delete"))
	assert.Equal(t, authz.ActionManage, authz.Action("manage"))
	assert.Equal(t, authz.ActionList, authz.Action("list"))
}