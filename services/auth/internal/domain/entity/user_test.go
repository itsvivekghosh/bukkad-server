package entity

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/bhukkad/platform/database/gormx"
)

func TestUser_ToDTO(t *testing.T) {
	user := &User{
		BaseModel: gormx.BaseModel{
			ID:        uuid.New(),
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		},
		Email:        "test@example.com",
		PasswordHash: "hash",
		FirstName:    "John",
		LastName:     "Doe",
		Phone:        stringPtr("+1234567890"),
		IsActive:     true,
		IsVerified:   true,
		MFAEnabled:   false,
		Roles:        []string{"user"},
		Scopes:       []string{},
	}

	dto := user.ToDTO()
	require.NotNil(t, dto)
	assert.Equal(t, user.ID.String(), dto.ID)
	assert.Equal(t, user.Email, dto.Email)
	assert.Equal(t, user.FirstName, dto.FirstName)
	assert.Equal(t, user.LastName, dto.LastName)
	assert.Equal(t, *user.Phone, *dto.Phone)
	assert.Equal(t, user.IsActive, dto.IsActive)
	assert.Equal(t, user.IsVerified, dto.IsVerified)
	assert.Equal(t, user.MFAEnabled, dto.MFAEnabled)
	assert.Equal(t, []string(user.Roles), dto.Roles)
	assert.Equal(t, []string(user.Scopes), dto.Permissions)
}

func TestUser_ToDTO_NilPhone(t *testing.T) {
	user := &User{
		BaseModel: gormx.BaseModel{
			ID:        uuid.New(),
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		},
		Email:        "test@example.com",
		PasswordHash: "hash",
		FirstName:    "John",
		LastName:     "Doe",
		Phone:        nil,
		IsActive:     true,
		IsVerified:   true,
		MFAEnabled:   false,
		Roles:        []string{"user"},
		Scopes:       []string{},
	}

	dto := user.ToDTO()
	require.NotNil(t, dto)
	assert.Nil(t, dto.Phone)
}

func TestUser_ToDTO_WithAvatar(t *testing.T) {
	user := &User{
		BaseModel: gormx.BaseModel{
			ID:        uuid.New(),
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		},
		Email:        "test@example.com",
		PasswordHash: "hash",
		FirstName:    "John",
		LastName:     "Doe",
		Phone:        stringPtr("+1234567890"),
		AvatarURL:    stringPtr("https://example.com/avatar.png"),
		IsActive:     true,
		IsVerified:   true,
		MFAEnabled:   false,
		Roles:        []string{"user"},
		Scopes:       []string{},
	}

	dto := user.ToDTO()
	require.NotNil(t, dto)
	assert.Equal(t, *user.AvatarURL, *dto.AvatarURL)
}

func TestUser_GetRoleNames(t *testing.T) {
	user := &User{
		Roles: []string{"user", "admin"},
	}
	roles := user.GetRoleNames()
	assert.Equal(t, []string{"user", "admin"}, roles)
}

func TestUser_GetPermissions(t *testing.T) {
	user := &User{
		Scopes: []string{"read", "write"},
	}
	perms := user.GetPermissions()
	assert.Equal(t, []string{"read", "write"}, perms)
}

func TestTenant_ToDTO(t *testing.T) {
	tenant := &Tenant{
		BaseModel: gormx.BaseModel{
			ID:        uuid.New(),
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		},
		Name:         "Test Tenant",
		Slug:         "test-tenant",
		Domain:       stringPtr("test.example.com"),
		LogoURL:      stringPtr("https://example.com/logo.png"),
		Status:       TenantStatusActive,
		Settings:     StringMap{},
		FeatureFlags: StringMap{},
		OwnerID:      uuid.New(),
	}

	dto := tenant.ToDTO()
	require.NotNil(t, dto)
	assert.Equal(t, tenant.ID.String(), dto.ID)
	assert.Equal(t, tenant.Name, dto.Name)
	assert.Equal(t, tenant.Slug, dto.Slug)
	assert.Equal(t, *tenant.Domain, *dto.Domain)
	assert.Equal(t, *tenant.LogoURL, *dto.LogoURL)
	assert.Equal(t, string(tenant.Status), dto.Status)
}

func stringPtr(s string) *string {
	return &s
}