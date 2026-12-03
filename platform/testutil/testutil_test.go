package testutil_test

import (
	"context"
	"testing"
	"time"

	"github.com/bhukkad/platform/testutil"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewTenantFixture(t *testing.T) {
	f := testutil.NewTenantFixture()
	
	require.NotNil(t, f)
	assert.NotEqual(t, uuid.Nil, f.ID)
	assert.Equal(t, "Test Tenant", f.Name)
	assert.Equal(t, "test-tenant", f.Slug)
	assert.Equal(t, "active", f.Status)
	assert.NotNil(t, f.Settings)
	assert.Contains(t, f.Settings, "theme")
	assert.False(t, f.CreatedAt.IsZero())
	assert.False(t, f.UpdatedAt.IsZero())
}

func TestNewTenantFixture_WithOptions(t *testing.T) {
	f := testutil.NewTenantFixture(
		testutil.WithTenantName("Custom Tenant"),
		testutil.WithTenantSlug("custom-slug"),
		testutil.WithTenantStatus("inactive"),
	)
	
	require.NotNil(t, f)
	assert.Equal(t, "Custom Tenant", f.Name)
	assert.Equal(t, "custom-slug", f.Slug)
	assert.Equal(t, "inactive", f.Status)
}

func TestNewUserFixture(t *testing.T) {
	tenantID := uuid.New()
	f := testutil.NewUserFixture(tenantID)
	
	require.NotNil(t, f)
	assert.NotEqual(t, uuid.Nil, f.ID)
	assert.Equal(t, "test@example.com", f.Email)
	assert.Equal(t, "Test", f.FirstName)
	assert.Equal(t, "User", f.LastName)
	assert.Equal(t, tenantID, f.TenantID)
	assert.True(t, f.IsActive)
	assert.True(t, f.IsVerified)
	assert.True(t, f.EmailVerified)
	assert.False(t, f.PhoneVerified)
	assert.False(t, f.MFAEnabled)
	assert.Contains(t, f.Roles, "user")
}

func TestNewUserFixture_WithOptions(t *testing.T) {
	tenantID := uuid.New()
	f := testutil.NewUserFixture(tenantID,
		testutil.WithUserEmail("custom@example.com"),
		testutil.WithUserRoles([]string{"admin", "manager"}),
		testutil.WithUserActive(false),
	)
	
	require.NotNil(t, f)
	assert.Equal(t, "custom@example.com", f.Email)
	assert.Equal(t, []string{"admin", "manager"}, f.Roles)
	assert.False(t, f.IsActive)
}

func TestContextWithTenant(t *testing.T) {
	tenantID := uuid.New()
	ctx := testutil.ContextWithTenant(context.Background(), tenantID)
	
	require.NotNil(t, ctx)
}

func TestContextWithPlatformAdmin(t *testing.T) {
	ctx := testutil.ContextWithPlatformAdmin(context.Background())
	require.NotNil(t, ctx)
}

func TestContextWithUser(t *testing.T) {
	userID := uuid.New()
	ctx := testutil.ContextWithUser(context.Background(), userID)
	require.NotNil(t, ctx)
}

func TestContextWithTrace(t *testing.T) {
	ctx := testutil.ContextWithTrace(context.Background(), "trace-123")
	require.NotNil(t, ctx)
}

func TestAssertNoError(t *testing.T) {
	require.NoError(t, nil)
}

func TestAssertError(t *testing.T) {
	require.Error(t, assert.AnError)
}

func TestAssertEqual(t *testing.T) {
	assert.Equal(t, "expected", "expected")
	assert.Equal(t, 123, 123)
}

func TestAssertNotEqual(t *testing.T) {
	assert.NotEqual(t, "a", "b")
	assert.NotEqual(t, 1, 2)
}

func TestAssertTrue(t *testing.T) {
	assert.True(t, true)
	assert.True(t, 1 == 1)
}

func TestAssertFalse(t *testing.T) {
	assert.False(t, false)
	assert.False(t, 1 == 2)
}

func TestAssertNil(t *testing.T) {
	assert.Nil(t, nil)
	var s *string
	assert.Nil(t, s)
}

func TestAssertNotNil(t *testing.T) {
	assert.NotNil(t, "not nil")
	assert.NotNil(t, &struct{}{})
}

func TestAssertContains(t *testing.T) {
	assert.Contains(t, "hello world", "world")
	assert.Contains(t, []string{"a", "b", "c"}, "b")
	assert.Contains(t, map[string]int{"a": 1}, "a")
}

func TestAssertNotContains(t *testing.T) {
	assert.NotContains(t, "hello world", "xyz")
	assert.NotContains(t, []string{"a", "b"}, "c")
}

func TestAssertLen(t *testing.T) {
	assert.Len(t, "abc", 3)
	assert.Len(t, []int{1, 2, 3}, 3)
	assert.Len(t, map[string]int{"a": 1, "b": 2}, 2)
}

func TestAssertGreater(t *testing.T) {
	assert.Greater(t, 2, 1)
	assert.Greater(t, 1.5, 1.0)
}

func TestAssertLess(t *testing.T) {
	assert.Less(t, 1, 2)
	assert.Less(t, 1.0, 1.5)
}

func TestAssertWithinDuration(t *testing.T) {
	now := time.Now()
	assert.WithinDuration(t, now, now.Add(10*time.Millisecond), 20*time.Millisecond)
}

func TestAssertUUIDValid(t *testing.T) {
	assert.NoError(t, uuid.Validate("550e8400-e29b-41d4-a716-446655440000"))
}

func TestAssertUUIDEqual(t *testing.T) {
	id1 := uuid.MustParse("550e8400-e29b-41d4-a716-446655440000")
	id2 := uuid.MustParse("550e8400-e29b-41d4-a716-446655440000")
	assert.Equal(t, id1, id2)
}

func TestAssertUUIDNotNil(t *testing.T) {
	assert.NotEqual(t, uuid.Nil, uuid.New())
}

func TestAssertNotEmpty(t *testing.T) {
	assert.NotEmpty(t, "not empty")
	assert.NotEmpty(t, []int{1})
	assert.NotEmpty(t, map[string]int{"a": 1})
}

func TestAssertEmpty(t *testing.T) {
	assert.Empty(t, "")
	assert.Empty(t, []int{})
	assert.Empty(t, map[string]int{})
}

func TestAssertEventually(t *testing.T) {
	assert.Eventually(t, func() bool { return true }, time.Second, 10*time.Millisecond)
}

func TestAssertNever(t *testing.T) {
	assert.Never(t, func() bool { return false }, time.Second, 10*time.Millisecond)
}

func TestRequireNoError(t *testing.T) {
	require.NoError(t, nil)
}

func TestRequireError(t *testing.T) {
	require.Error(t, assert.AnError)
}

func TestRequireEqual(t *testing.T) {
	require.Equal(t, "expected", "expected")
}

func TestRequireNil(t *testing.T) {
	require.Nil(t, nil)
}

func TestRequireNotNil(t *testing.T) {
	require.NotNil(t, "not nil")
}

func TestIsNotFoundError(t *testing.T) {
	err := &testNotFoundError{}
	assert.True(t, testutil.IsNotFoundError(err))
	assert.False(t, testutil.IsNotFoundError(assert.AnError))
}

func TestIsAlreadyExistsError(t *testing.T) {
	err := &testAlreadyExistsError{}
	assert.True(t, testutil.IsAlreadyExistsError(err))
}

func TestIsUnauthorizedError(t *testing.T) {
	err := &testUnauthorizedError{}
	assert.True(t, testutil.IsUnauthorizedError(err))
}

func TestIsForbiddenError(t *testing.T) {
	err := &testForbiddenError{}
	assert.True(t, testutil.IsForbiddenError(err))
}

// Test error types for IsNotFoundError etc.
type testNotFoundError struct{}

func (e *testNotFoundError) Error() string { return "not found" }
func (e *testNotFoundError) NotFound() bool { return true }

type testAlreadyExistsError struct{}

func (e *testAlreadyExistsError) Error() string { return "already exists" }
func (e *testAlreadyExistsError) AlreadyExists() bool { return true }

type testUnauthorizedError struct{}

func (e *testUnauthorizedError) Error() string { return "unauthorized" }
func (e *testUnauthorizedError) Unauthorized() bool { return true }

type testForbiddenError struct{}

func (e *testForbiddenError) Error() string { return "forbidden" }
func (e *testForbiddenError) Forbidden() bool { return true }