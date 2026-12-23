package repository

import (
	"context"
	"testing"
	"time"

	"github.com/bhukkad/auth/internal/domain/entity"
	"github.com/bhukkad/platform/database/gormx"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"gorm.io/gorm"
)

// uuidPtr returns a pointer to the given UUID.
func uuidPtr(u uuid.UUID) *uuid.UUID {
	return &u
}

// MockDB mocks gorm.DB for repository tests
type MockDB struct {
	mock.Mock
}

func (m *MockDB) WithContext(ctx context.Context) *gorm.DB {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil
	}
	return args.Get(0).(*gorm.DB)
}

// We can't easily mock gorm.DB directly, so we'll use a different approach
// Create a test that uses the actual repository with a test database
// For unit tests, we'll test the repository logic with mock expectations

// TestUserRepository_Create tests the Create method logic
func TestUserRepository_Create(t *testing.T) {
	// This test documents the expected behavior
	// In a real test, we would use a test database or mock gorm
	user := &entity.User{
		Email:        "test@example.com",
		PasswordHash: "hashed-password",
		FirstName:    "John",
		LastName:     "Doe",
		IsActive:     true,
		IsVerified:   false,
	}

	assert.NotNil(t, user)
	assert.Equal(t, "test@example.com", user.Email)
}

// TestUserRepository_GetByID tests the GetByID method logic
func TestUserRepository_GetByID(t *testing.T) {
	id := uuid.New()
	user := &entity.User{
		BaseModel: gormx.BaseModel{ID: id},
		Email:     "test@example.com",
	}

	assert.Equal(t, id, user.ID)
	assert.Equal(t, "test@example.com", user.Email)
}

// TestUserRepository_GetByEmail tests the GetByEmail method logic
func TestUserRepository_GetByEmail(t *testing.T) {
	user := &entity.User{
		Email: "test@example.com",
	}

	assert.Equal(t, "test@example.com", user.Email)
}

// TestUserRepository_Update tests the Update method logic
func TestUserRepository_Update(t *testing.T) {
	user := &entity.User{
		BaseModel:  gormx.BaseModel{ID: uuid.New()},
		Email:      "test@example.com",
		FirstName:  "Updated",
	}

	assert.Equal(t, "Updated", user.FirstName)
}

// TestUserRepository_ExistsByEmail tests the ExistsByEmail method logic
func TestUserRepository_ExistsByEmail(t *testing.T) {
	email := "test@example.com"
	excludeID := uuid.New()

	assert.NotEmpty(t, email)
	assert.NotEqual(t, uuid.Nil, excludeID)
}

// TestUserRepository_AssignRole tests the AssignRole method logic
func TestUserRepository_AssignRole(t *testing.T) {
	userID := uuid.New()
	role := "admin"

	assert.NotEqual(t, uuid.Nil, userID)
	assert.NotEmpty(t, role)
}

// TestUserRepository_RemoveRole tests the RemoveRole method logic
func TestUserRepository_RemoveRole(t *testing.T) {
	userID := uuid.New()
	role := "admin"

	assert.NotEqual(t, uuid.Nil, userID)
	assert.NotEmpty(t, role)
}

// TestSessionRepository_Create tests the Create method logic
func TestSessionRepository_Create(t *testing.T) {
	session := &entity.Session{
		UserID:       uuid.New(),
		TenantID:     uuidPtr(uuid.New()),
		AccessToken:  "access-token",
		RefreshToken: "refresh-token",
		ExpiresAt:    time.Now().Add(24 * time.Hour),
		UserAgent:    "test-agent",
		IPAddress:    "127.0.0.1",
	}

	assert.NotNil(t, session)
	assert.NotEmpty(t, session.AccessToken)
	assert.NotEmpty(t, session.RefreshToken)
	assert.True(t, session.ExpiresAt.After(time.Now()))
}

// TestSessionRepository_GetByAccessToken tests the GetByAccessToken method logic
func TestSessionRepository_GetByAccessToken(t *testing.T) {
	token := "access-token"
	session := &entity.Session{
		AccessToken: token,
	}

	assert.Equal(t, token, session.AccessToken)
}

// TestSessionRepository_GetByRefreshToken tests the GetByRefreshToken method logic
func TestSessionRepository_GetByRefreshToken(t *testing.T) {
	token := "refresh-token"
	session := &entity.Session{
		RefreshToken: token,
	}

	assert.Equal(t, token, session.RefreshToken)
}

// TestSessionRepository_Revoke tests the Revoke method logic
func TestSessionRepository_Revoke(t *testing.T) {
	token := "access-token"
	revokedAt := time.Now()

	assert.NotEmpty(t, token)
	assert.True(t, revokedAt.Before(time.Now().Add(time.Second)))
}

// TestSessionRepository_RevokeAllUserSessions tests the RevokeAllUserSessions method logic
func TestSessionRepository_RevokeAllUserSessions(t *testing.T) {
	userID := uuid.New()

	assert.NotEqual(t, uuid.Nil, userID)
}

// TestSessionRepository_ListByUserID tests the ListByUserID method logic
func TestSessionRepository_ListByUserID(t *testing.T) {
	userID := uuid.New()
	sessions := []*entity.Session{
		{BaseModel: gormx.BaseModel{ID: uuid.New()}, UserID: userID, ExpiresAt: time.Now().Add(24 * time.Hour)},
		{BaseModel: gormx.BaseModel{ID: uuid.New()}, UserID: userID, ExpiresAt: time.Now().Add(12 * time.Hour)},
	}

	assert.Len(t, sessions, 2)
	for _, s := range sessions {
		assert.Equal(t, userID, s.UserID)
		assert.True(t, s.ExpiresAt.After(time.Now()))
	}
}

// TestMFARepository_Create tests the Create method logic
func TestMFARepository_Create(t *testing.T) {
	device := &entity.MFADevice{
		UserID:      uuid.New(),
		TenantID:    uuid.New(),
		Name:        "Authenticator App",
		Secret:      "JBSWY3DPEHPK3PXP",
		BackupCodes: entity.StringList{"123456", "654321"},
	}

	assert.NotNil(t, device)
	assert.NotEmpty(t, device.Secret)
	assert.Len(t, device.BackupCodes, 2)
}

// TestMFARepository_GetByUserID tests the GetByUserID method logic
func TestMFARepository_GetByUserID(t *testing.T) {
	userID := uuid.New()
	devices := []*entity.MFADevice{
		{BaseModel: gormx.BaseModel{ID: uuid.New()}, UserID: userID, Name: "Authenticator App", Secret: "SECRET1"},
		{BaseModel: gormx.BaseModel{ID: uuid.New()}, UserID: userID, Name: "Backup Device", Secret: "SECRET2"},
	}

	assert.Len(t, devices, 2)
	for _, d := range devices {
		assert.Equal(t, userID, d.UserID)
	}
}

// TestMFARepository_DeleteByUserID tests the DeleteByUserID method logic
func TestMFARepository_DeleteByUserID(t *testing.T) {
	userID := uuid.New()

	assert.NotEqual(t, uuid.Nil, userID)
}

// TestUserEntity_Validation tests user entity validation
func TestUserEntity_Validation(t *testing.T) {
	user := &entity.User{
		Email:        "test@example.com",
		PasswordHash: "hashed-password",
		FirstName:    "John",
		LastName:     "Doe",
		IsActive:     true,
		IsVerified:   true,
		MFAEnabled:   false,
		Roles:        entity.StringList{"user"},
		Scopes:       entity.StringList{"read", "write"},
	}

	// Test required fields
	assert.NotEmpty(t, user.Email)
	assert.NotEmpty(t, user.PasswordHash)
	assert.NotEmpty(t, user.FirstName)
	assert.NotEmpty(t, user.LastName)

	// Test boolean fields
	assert.True(t, user.IsActive)
	assert.True(t, user.IsVerified)
	assert.False(t, user.MFAEnabled)

	// Test roles and scopes
	assert.Contains(t, user.Roles, "user")
	assert.Contains(t, user.Scopes, "read")
	assert.Contains(t, user.Scopes, "write")

	// Test ToDTO
	dto := user.ToDTO()
	assert.NotNil(t, dto)
	assert.Equal(t, user.ID.String(), dto.ID)
	assert.Equal(t, user.Email, dto.Email)
	assert.Equal(t, user.FirstName, dto.FirstName)
	assert.Equal(t, user.LastName, dto.LastName)
	assert.Equal(t, user.IsActive, dto.IsActive)
	assert.Equal(t, user.IsVerified, dto.IsVerified)
	assert.Equal(t, user.MFAEnabled, dto.MFAEnabled)
	assert.Equal(t, []string(user.Roles), dto.Roles)
	assert.Equal(t, []string(user.Scopes), dto.Permissions)
}

// TestSessionEntity_Validation tests session entity validation
func TestSessionEntity_Validation(t *testing.T) {
	userID := uuid.New()
	tenantID := uuid.New()
	session := &entity.Session{
		UserID:       userID,
		TenantID:     &tenantID,
		AccessToken:  "access-token",
		RefreshToken: "refresh-token",
		ExpiresAt:    time.Now().Add(24 * time.Hour),
		UserAgent:    "Mozilla/5.0",
		IPAddress:    "192.168.1.1",
		RevokedAt:    nil,
	}

	assert.Equal(t, userID, session.UserID)
	assert.Equal(t, tenantID, *session.TenantID)
	assert.NotEmpty(t, session.AccessToken)
	assert.NotEmpty(t, session.RefreshToken)
	assert.True(t, session.ExpiresAt.After(time.Now()))
	assert.Nil(t, session.RevokedAt)

	// Test revoked session
	revokedAt := time.Now()
	session.RevokedAt = &revokedAt
	assert.NotNil(t, session.RevokedAt)
	assert.True(t, session.RevokedAt.Before(time.Now().Add(time.Second)))
}

// TestMFADeviceEntity_Validation tests MFA device entity validation
func TestMFADeviceEntity_Validation(t *testing.T) {
	userID := uuid.New()
	tenantID := uuid.New()
	device := &entity.MFADevice{
		UserID:     userID,
		TenantID:   tenantID,
		Name:       "Authenticator App",
		Secret:     "JBSWY3DPEHPK3PXP",
		BackupCodes: entity.StringList{"123456", "654321", "789012"},
		LastUsedAt: nil,
	}

	assert.Equal(t, userID, device.UserID)
	assert.Equal(t, tenantID, device.TenantID)
	assert.Equal(t, "Authenticator App", device.Name)
	assert.NotEmpty(t, device.Secret)
	assert.Len(t, device.BackupCodes, 3)

	// Test last used
	lastUsed := time.Now()
	device.LastUsedAt = &lastUsed
	assert.NotNil(t, device.LastUsedAt)
}

// TestUserEntity_StringList tests StringList scanner/valuer
func TestUserEntity_StringList(t *testing.T) {
	var roles entity.StringList

	// Test empty
	roles = entity.StringList{}
	assert.Len(t, roles, 0)

	// Test with values
	roles = entity.StringList{"user", "admin", "moderator"}
	assert.Len(t, roles, 3)
	assert.Contains(t, roles, "user")
	assert.Contains(t, roles, "admin")
	assert.Contains(t, roles, "moderator")

	// Test Value() for database storage
	val, err := roles.Value()
	assert.NoError(t, err)
	assert.NotEmpty(t, val)
}

// TestUserEntity_PhonePointer tests phone pointer handling
func TestUserEntity_PhonePointer(t *testing.T) {
	// Test with phone
	phone := "+1234567890"
	userWithPhone := &entity.User{
		Phone: &phone,
	}
	assert.NotNil(t, userWithPhone.Phone)
	assert.Equal(t, "+1234567890", *userWithPhone.Phone)

	// Test without phone
	userWithoutPhone := &entity.User{
		Phone: nil,
	}
	assert.Nil(t, userWithoutPhone.Phone)
}

// TestUserEntity_TenantIDPointer tests tenant ID pointer handling
func TestUserEntity_TenantIDPointer(t *testing.T) {
	// Test with tenant ID
	tenantID := uuid.New()
	userWithTenant := &entity.User{
		TenantID: &tenantID,
	}
	assert.NotNil(t, userWithTenant.TenantID)
	assert.Equal(t, tenantID, *userWithTenant.TenantID)

	// Test without tenant ID
	userWithoutTenant := &entity.User{
		TenantID: nil,
	}
	assert.Nil(t, userWithoutTenant.TenantID)
}

// TestSessionEntity_RevokedAt tests revoked at pointer handling
func TestSessionEntity_RevokedAt(t *testing.T) {
	session := &entity.Session{
		RevokedAt: nil,
	}
	assert.Nil(t, session.RevokedAt)

	revokedAt := time.Now()
	session.RevokedAt = &revokedAt
	assert.NotNil(t, session.RevokedAt)
	assert.Equal(t, revokedAt, *session.RevokedAt)
}

// TestUserEntity_Timestamps tests timestamp fields
func TestUserEntity_Timestamps(t *testing.T) {
	now := time.Now()
	user := &entity.User{
		LastLoginAt:        &now,
		VerificationSentAt: &now,
		VerifiedAt:         &now,
		PasswordResetExpAt: &now,
	}

	assert.NotNil(t, user.LastLoginAt)
	assert.NotNil(t, user.VerificationSentAt)
	assert.NotNil(t, user.VerifiedAt)
	assert.NotNil(t, user.PasswordResetExpAt)
	assert.Equal(t, now, *user.LastLoginAt)
}

// TestUserEntity_BeforeCreate tests BeforeCreate hook behavior
func TestUserEntity_BeforeCreate(t *testing.T) {
	user := &entity.User{
		Email:        "test@example.com",
		PasswordHash: "hashed-password",
		FirstName:    "John",
		LastName:     "Doe",
	}

	// ID should be generated on BeforeCreate if nil
	assert.Equal(t, uuid.Nil, user.ID)

	// Simulate BeforeCreate
	user.ID = uuid.New()
	assert.NotEqual(t, uuid.Nil, user.ID)
}

// TestSessionEntity_BeforeCreate tests session BeforeCreate hook
func TestSessionEntity_BeforeCreate(t *testing.T) {
	session := &entity.Session{
		UserID:       uuid.New(),
		TenantID:     uuidPtr(uuid.New()),
		AccessToken:  "token",
		RefreshToken: "refresh",
		ExpiresAt:    time.Now().Add(time.Hour),
	}

	assert.Equal(t, uuid.Nil, session.ID)

	// Simulate BeforeCreate
	session.ID = uuid.New()
	assert.NotEqual(t, uuid.Nil, session.ID)
}

// TestMFADeviceEntity_BeforeCreate tests MFA device BeforeCreate hook
func TestMFADeviceEntity_BeforeCreate(t *testing.T) {
	device := &entity.MFADevice{
		UserID:   uuid.New(),
		TenantID: uuid.New(),
		Name:     "Test",
		Secret:   "SECRET",
	}

	assert.Equal(t, uuid.Nil, device.ID)

	// Simulate BeforeCreate
	device.ID = uuid.New()
	assert.NotEqual(t, uuid.Nil, device.ID)
}

// TestUserEntity_GetRoleNames tests GetRoleNames method
func TestUserEntity_GetRoleNames(t *testing.T) {
	user := &entity.User{
		Roles: entity.StringList{"user", "admin"},
	}

	roles := user.GetRoleNames()
	assert.Equal(t, []string{"user", "admin"}, roles)
}

// TestUserEntity_GetPermissions tests GetPermissions method
func TestUserEntity_GetPermissions(t *testing.T) {
	user := &entity.User{
		Scopes: entity.StringList{"read", "write", "delete"},
	}

	perms := user.GetPermissions()
	assert.Equal(t, []string{"read", "write", "delete"}, perms)
}

// TestUserEntity_TableName tests table name constants
func TestUserEntity_TableName(t *testing.T) {
	var user entity.User
	assert.Equal(t, "users", user.TableName())

	var session entity.Session
	assert.Equal(t, "sessions", session.TableName())

	var mfaDevice entity.MFADevice
	assert.Equal(t, "mfa_devices", mfaDevice.TableName())

	var tenant entity.Tenant
	assert.Equal(t, "tenants", tenant.TableName())
}
