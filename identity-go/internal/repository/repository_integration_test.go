//go:build integration

package repository

import (
	"context"
	"testing"
	"time"

	"github.com/bhukkad/identity-go/internal/model"
	"github.com/bhukkad/platform-go/v2/database"
	"github.com/bhukkad/platform-go/v2/testutil"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// newIntegrationRepos provisions the shared test containers (skipped when
// Docker is unavailable) and returns a database pool backed by PostgreSQL.
func newIntegrationRepos(t *testing.T) (*database.Pool, func()) {
	t.Helper()
	suite := testutil.NewTestSuite(t)
	pool := database.NewPool(suite.Pool.Pool)
	return pool, func() { suite.Cleanup(t) }
}

func TestUserRepositoryIntegration(t *testing.T) {
	pool, cleanup := newIntegrationRepos(t)
	defer cleanup()

	ctx := context.Background()
	repo := NewUserRepository(pool)

	uid := uuid.New()
	tenantID := uuid.New()
	now := time.Now().UTC()
	user := &model.User{
		ID:           uid,
		Email:        "integration@example.com",
		Phone:        "+15550001111",
		PasswordHash: "hashed",
		FirstName:    "Integ",
		LastName:     "Test",
		Roles:        []string{"user"},
		Scopes:       []string{},
		TenantID:     tenantID,
		IsActive:     true,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	require.NoError(t, repo.CreateUser(ctx, user))

	got, err := repo.GetUserByID(ctx, uid)
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, "integration@example.com", got.Email)
	assert.Equal(t, []string{"user"}, got.Roles)
	assert.True(t, got.IsActive)

	byEmail, err := repo.GetUserByEmail(ctx, "integration@example.com")
	require.NoError(t, err)
	require.NotNil(t, byEmail)
	assert.Equal(t, uid, byEmail.ID)

	byPhone, err := repo.GetUserByPhone(ctx, "+15550001111")
	require.NoError(t, err)
	require.NotNil(t, byPhone)

	// Not found returns (nil, nil).
	missing, err := repo.GetUserByID(ctx, uuid.New())
	require.NoError(t, err)
	assert.Nil(t, missing)

	// Update round-trip.
	got.FirstName = "Updated"
	require.NoError(t, repo.UpdateUser(ctx, got))
	got2, err := repo.GetUserByID(ctx, uid)
	require.NoError(t, err)
	assert.Equal(t, "Updated", got2.FirstName)

	// Flag updates.
	require.NoError(t, repo.UpdateEmailVerified(ctx, uid, true))
	require.NoError(t, repo.UpdatePhoneVerified(ctx, uid, true))
	require.NoError(t, repo.UpdateMFA(ctx, uid, true, "mfasecret"))
	require.NoError(t, repo.UpdateLastLogin(ctx, uid))
	got3, err := repo.GetUserByID(ctx, uid)
	require.NoError(t, err)
	assert.True(t, got3.EmailVerified)
	assert.True(t, got3.PhoneVerified)
	assert.True(t, got3.MFAEnabled)

	// List returns the created user.
	users, total, err := repo.ListUsers(ctx, model.UserFilter{Page: 1, PageSize: 10})
	require.NoError(t, err)
	assert.GreaterOrEqual(t, total, int64(1))
	assert.NotEmpty(t, users)

	// Soft delete.
	require.NoError(t, repo.DeleteUser(ctx, uid))
	deleted, err := repo.GetUserByID(ctx, uid)
	require.NoError(t, err)
	assert.Nil(t, deleted)
}

func TestSessionRepositoryIntegration(t *testing.T) {
	pool, cleanup := newIntegrationRepos(t)
	defer cleanup()

	ctx := context.Background()
	userRepo := NewUserRepository(pool)
	sessRepo := NewSessionRepository(pool)

	uid := uuid.New()
	require.NoError(t, userRepo.CreateUser(ctx, &model.User{
		ID: uid, Email: "sess@example.com", PasswordHash: "h",
		Roles: []string{"user"}, Scopes: []string{}, TenantID: uuid.New(),
		IsActive: true, CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC(),
	}))

	sess := &model.Session{
		ID:           uuid.New(),
		UserID:       uid,
		RefreshToken: "refresh-token-xyz",
		UserAgent:    "test",
		IP:           "127.0.0.1",
		ExpiresAt:    time.Now().Add(time.Hour),
		CreatedAt:    time.Now(),
	}
	require.NoError(t, sessRepo.CreateSession(ctx, sess))

	got, err := sessRepo.GetSession(ctx, "refresh-token-xyz")
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, uid, got.UserID)

	sessions, err := sessRepo.GetUserSessions(ctx, uid)
	require.NoError(t, err)
	assert.Len(t, sessions, 1)

	require.NoError(t, sessRepo.RevokeSession(ctx, "refresh-token-xyz"))
	revoked, err := sessRepo.GetSession(ctx, "refresh-token-xyz")
	require.NoError(t, err)
	assert.Nil(t, revoked)

	// RevokeUserSessions on a fresh token.
	sess2 := &model.Session{ID: uuid.New(), UserID: uid, RefreshToken: "r2", ExpiresAt: time.Now().Add(time.Hour)}
	require.NoError(t, sessRepo.CreateSession(ctx, sess2))
	require.NoError(t, sessRepo.RevokeUserSessions(ctx, uid))
}

func TestOAuth2ClientRepositoryIntegration(t *testing.T) {
	pool, cleanup := newIntegrationRepos(t)
	defer cleanup()

	ctx := context.Background()
	repo := NewOAuth2ClientRepository(pool)

	id := uuid.New()
	client := &model.OAuth2Client{
		ID:           id,
		Name:         "integration-client",
		Secret:       "super-secret",
		RedirectURIs: []string{"https://app/cb"},
		Scopes:       []string{"openid"},
		GrantTypes:   []string{"authorization_code"},
		IsActive:     true,
		CreatedAt:    time.Now().UTC(),
		UpdatedAt:    time.Now().UTC(),
	}
	require.NoError(t, repo.CreateClient(ctx, client))

	got, err := repo.GetClient(ctx, id)
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, "super-secret", got.Secret)

	bySecret, err := repo.GetClientBySecret(ctx, "super-secret")
	require.NoError(t, err)
	require.NotNil(t, bySecret)

	missing, err := repo.GetClientBySecret(ctx, "nope")
	require.NoError(t, err)
	assert.Nil(t, missing)

	got.Name = "renamed"
	require.NoError(t, repo.UpdateClient(ctx, got))
}

func TestDeviceAndConsentRepositoryIntegration(t *testing.T) {
	pool, cleanup := newIntegrationRepos(t)
	defer cleanup()

	ctx := context.Background()
	userRepo := NewUserRepository(pool)
	uid := uuid.New()
	require.NoError(t, userRepo.CreateUser(ctx, &model.User{
		ID: uid, Email: "dev@example.com", PasswordHash: "h",
		Roles: []string{"user"}, Scopes: []string{}, TenantID: uuid.New(),
		IsActive: true, CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC(),
	}))

	// Devices
	devRepo := NewDeviceRepository(pool)
	dev := &model.Device{
		ID: uuid.New(), UserID: uid, DeviceID: "device-1",
		Name: "Phone", Platform: "ios", IsTrusted: true,
		LastActiveAt: time.Now().UTC(), CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC(),
	}
	require.NoError(t, devRepo.CreateDevice(ctx, dev))

	gotDev, err := devRepo.GetDevice(ctx, uid, "device-1")
	require.NoError(t, err)
	require.NotNil(t, gotDev)
	assert.Equal(t, "ios", gotDev.Platform)

	devices, err := devRepo.GetUserDevices(ctx, uid)
	require.NoError(t, err)
	assert.Len(t, devices, 1)

	require.NoError(t, devRepo.UpdateDevice(ctx, gotDev))
	require.NoError(t, devRepo.DeleteDevice(ctx, uid, "device-1"))

	// Consents
	consentRepo := NewConsentRepository(pool)
	c := &model.Consent{
		ID: uuid.New(), UserID: uid, Type: "marketing", Granted: true,
		Version: "1.0", IPAddress: "127.0.0.1", GrantedAt: time.Now().UTC(),
		CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC(),
	}
	require.NoError(t, consentRepo.CreateConsent(ctx, c))

	gotConsent, err := consentRepo.GetConsent(ctx, uid, "marketing")
	require.NoError(t, err)
	require.NotNil(t, gotConsent)
	assert.True(t, gotConsent.Granted)

	consents, err := consentRepo.GetUserConsents(ctx, uid)
	require.NoError(t, err)
	assert.Len(t, consents, 1)

	gotConsent.Version = "2.0"
	require.NoError(t, consentRepo.UpdateConsent(ctx, gotConsent))
	require.NoError(t, consentRepo.RevokeConsent(ctx, uid, "marketing"))
}

func TestVerificationTokenRepositoriesIntegration(t *testing.T) {
	pool, cleanup := newIntegrationRepos(t)
	defer cleanup()

	ctx := context.Background()
	userRepo := NewUserRepository(pool)
	uid := uuid.New()
	require.NoError(t, userRepo.CreateUser(ctx, &model.User{
		ID: uid, Email: "verify@example.com", PasswordHash: "h",
		Roles: []string{"user"}, Scopes: []string{}, TenantID: uuid.New(),
		IsActive: true, CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC(),
	}))

	emailRepo := NewEmailVerificationRepository(pool)
	emailTok := &model.EmailVerificationToken{
		ID: uuid.New(), UserID: uid, Token: "email-tok", Email: "verify@example.com",
		ExpiresAt: time.Now().Add(time.Hour), CreatedAt: time.Now(),
	}
	require.NoError(t, emailRepo.CreateToken(ctx, emailTok))
	gotEmail, err := emailRepo.GetToken(ctx, "email-tok")
	require.NoError(t, err)
	require.NotNil(t, gotEmail)
	require.NoError(t, emailRepo.DeleteToken(ctx, "email-tok"))

	phoneRepo := NewPhoneVerificationRepository(pool)
	phoneTok := &model.PhoneVerificationToken{
		ID: uuid.New(), UserID: uid, Token: "123456", Phone: "+1",
		ExpiresAt: time.Now().Add(time.Hour), CreatedAt: time.Now(),
	}
	require.NoError(t, phoneRepo.CreateToken(ctx, phoneTok))
	gotPhone, err := phoneRepo.GetToken(ctx, "123456")
	require.NoError(t, err)
	require.NotNil(t, gotPhone)
	require.NoError(t, phoneRepo.DeleteToken(ctx, "123456"))

	pwdRepo := NewPasswordResetRepository(pool)
	pwdTok := &model.PasswordResetToken{
		ID: uuid.New(), UserID: uid, Token: "reset-tok",
		ExpiresAt: time.Now().Add(time.Hour), CreatedAt: time.Now(),
	}
	require.NoError(t, pwdRepo.CreateToken(ctx, pwdTok))
	gotPwd, err := pwdRepo.GetToken(ctx, "reset-tok")
	require.NoError(t, err)
	require.NotNil(t, gotPwd)
	require.NoError(t, pwdRepo.DeleteToken(ctx, "reset-tok"))
}

func TestOAuth2TokenRepositoriesIntegration(t *testing.T) {
	pool, cleanup := newIntegrationRepos(t)
	defer cleanup()

	ctx := context.Background()
	userRepo := NewUserRepository(pool)
	clientRepo := NewOAuth2ClientRepository(pool)
	codeRepo := NewOAuth2AuthorizationCodeRepository(pool)
	accessRepo := NewOAuth2AccessTokenRepository(pool)

	uid := uuid.New()
	clientID := uuid.New()
	require.NoError(t, userRepo.CreateUser(ctx, &model.User{
		ID: uid, Email: "oauth@example.com", PasswordHash: "h",
		Roles: []string{"user"}, Scopes: []string{}, TenantID: uuid.New(),
		IsActive: true, CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC(),
	}))
	require.NoError(t, clientRepo.CreateClient(ctx, &model.OAuth2Client{
		ID: clientID, Name: "c", Secret: "s", RedirectURIs: []string{"https://app/cb"},
		Scopes: []string{"openid"}, GrantTypes: []string{"authorization_code"},
		IsActive: true, CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC(),
	}))

	code := &model.OAuth2AuthorizationCode{
		ID: uuid.New(), ClientID: clientID, UserID: uid, Code: "auth-code",
		RedirectURI: "https://app/cb", Scopes: []string{"openid"},
		ExpiresAt: time.Now().Add(time.Hour), CreatedAt: time.Now(),
	}
	require.NoError(t, codeRepo.CreateCode(ctx, code))
	gotCode, err := codeRepo.GetCode(ctx, "auth-code")
	require.NoError(t, err)
	require.NotNil(t, gotCode)
	require.NoError(t, codeRepo.DeleteCode(ctx, "auth-code"))

	access := &model.OAuth2AccessToken{
		ID: uuid.New(), ClientID: clientID, UserID: uid, Token: "access-token",
		Scopes: []string{"openid"}, ExpiresAt: time.Now().Add(time.Hour), CreatedAt: time.Now(),
	}
	require.NoError(t, accessRepo.CreateToken(ctx, access))
	gotAccess, err := accessRepo.GetToken(ctx, "access-token")
	require.NoError(t, err)
	require.NotNil(t, gotAccess)
	require.NoError(t, accessRepo.DeleteToken(ctx, "access-token"))
}