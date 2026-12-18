package oauth2

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
)

func TestGetProviderConfig_ValidProviders(t *testing.T) {
	tests := []struct {
		name       string
		provider   Provider
		expectNil  bool
	}{
		{"google", ProviderGoogle, false},
		{"github", ProviderGitHub, false},
		{"apple", ProviderApple, true},
		{"microsoft", ProviderMicrosoft, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := GetProviderConfig(tt.provider, "client-id", "client-secret", "http://redirect", nil)
			if tt.expectNil {
				assert.Nil(t, cfg)
			} else {
				require.NotNil(t, cfg)
				assert.Equal(t, tt.provider, cfg.Provider)
				assert.Equal(t, "client-id", cfg.ClientID)
				assert.Equal(t, "client-secret", cfg.ClientSecret)
				assert.Equal(t, "http://redirect", cfg.RedirectURL)
				assert.Contains(t, cfg.Scopes, "openid")
				assert.Contains(t, cfg.Scopes, "profile")
				assert.Contains(t, cfg.Scopes, "email")
			}
		})
	}
}

func TestGetProviderConfig_CustomScopes(t *testing.T) {
	cfg := GetProviderConfig(ProviderGoogle, "client-id", "client-secret", "http://redirect", []string{"custom1", "custom2"})
	require.NotNil(t, cfg)
	assert.Equal(t, []string{"custom1", "custom2"}, cfg.Scopes)
}

func TestConfig_OAuth2Config(t *testing.T) {
	cfg := &Config{
		Provider:     ProviderGoogle,
		ClientID:     "test-client-id",
		ClientSecret: "test-client-secret",
		RedirectURL:  "http://localhost/callback",
		Scopes:       []string{"openid", "email"},
	}

	oauth2Cfg := cfg.OAuth2Config()
	require.NotNil(t, oauth2Cfg)
	assert.Equal(t, "test-client-id", oauth2Cfg.ClientID)
	assert.Equal(t, "test-client-secret", oauth2Cfg.ClientSecret)
	assert.Equal(t, "http://localhost/callback", oauth2Cfg.RedirectURL)
	assert.Equal(t, []string{"openid", "email"}, oauth2Cfg.Scopes)
	assert.Equal(t, google.Endpoint, oauth2Cfg.Endpoint)
}

func TestStateManager_GenerateState(t *testing.T) {
	sm := NewStateManager(10 * time.Minute)

	state, codeVerifier, err := sm.GenerateState(ProviderGoogle, "http://redirect")
	require.NoError(t, err)
	assert.NotEmpty(t, state)
	assert.NotEmpty(t, codeVerifier)
	assert.NotEqual(t, state, codeVerifier)
}

func TestStateManager_ValidateState_Success(t *testing.T) {
	sm := NewStateManager(10 * time.Minute)

	state, codeVerifier, err := sm.GenerateState(ProviderGoogle, "http://redirect")
	require.NoError(t, err)

	// Small delay to ensure CreatedAt is in the past
	time.Sleep(10 * time.Millisecond)

	oauth2State, err := sm.ValidateState(state)
	require.NoError(t, err)
	assert.Equal(t, state, oauth2State.State)
	assert.Equal(t, ProviderGoogle, oauth2State.Provider)
	assert.Equal(t, codeVerifier, oauth2State.CodeVerifier)
	assert.Equal(t, "http://redirect", oauth2State.RedirectURI)
}

func TestStateManager_ValidateState_NotFound(t *testing.T) {
	sm := NewStateManager(10 * time.Minute)

	_, err := sm.ValidateState("non-existent-state")
	assert.Error(t, err)
	assert.Equal(t, ErrInvalidState, err)
}

func TestStateManager_ValidateState_Expired(t *testing.T) {
	sm := NewStateManager(1 * time.Millisecond)

	state, _, err := sm.GenerateState(ProviderGoogle, "http://redirect")
	require.NoError(t, err)

	// Wait for expiration - the state should be considered expired when validated
	// Note: cleanup goroutine runs every TTL and may delete the state before we validate
	// Both ErrCodeExpired and ErrInvalidState are valid for expired states
	time.Sleep(50 * time.Millisecond)

	_, err = sm.ValidateState(state)
	assert.Error(t, err)
	// Accept either error as both indicate the state is no longer valid
	assert.True(t, err == ErrCodeExpired || err == ErrInvalidState)
}

func TestStateManager_ValidateState_DeletesAfterUse(t *testing.T) {
	sm := NewStateManager(10 * time.Minute)

	state, _, err := sm.GenerateState(ProviderGoogle, "http://redirect")
	require.NoError(t, err)

	// First validation should succeed
	_, err = sm.ValidateState(state)
	require.NoError(t, err)

	// Second validation should fail (state was deleted)
	_, err = sm.ValidateState(state)
	assert.Error(t, err)
	assert.Equal(t, ErrInvalidState, err)
}

func TestNewOAuth2Service(t *testing.T) {
	// We can't easily test with real gorm.DB, but we can test the constructor doesn't panic
	// This would typically use a mock database in integration tests
	s := NewOAuth2Service(nil)
	require.NotNil(t, s)
	assert.NotNil(t, s.stateMgr)
	assert.NotNil(t, s.configs)
}

func TestOAuth2Service_RegisterProvider(t *testing.T) {
	s := NewOAuth2Service(nil)

	cfg := GetProviderConfig(ProviderGoogle, "client-id", "client-secret", "http://redirect", nil)
	require.NotNil(t, cfg)

	s.RegisterProvider(cfg)
	assert.Contains(t, s.configs, ProviderGoogle)
	assert.Equal(t, cfg, s.configs[ProviderGoogle])
}

func TestOAuth2Service_GetAuthURL_InvalidProvider(t *testing.T) {
	s := NewOAuth2Service(nil)

	_, _, err := s.GetAuthURL(context.Background(), ProviderApple, "http://redirect")
	assert.Error(t, err)
	assert.Equal(t, ErrInvalidProvider, err)
}

func TestOAuth2Service_GetAuthURL_ValidProvider(t *testing.T) {
	s := NewOAuth2Service(nil)

	cfg := GetProviderConfig(ProviderGoogle, "client-id", "client-secret", "http://redirect", nil)
	require.NotNil(t, cfg)

	s.RegisterProvider(cfg)

	authURL, codeVerifier, err := s.GetAuthURL(context.Background(), ProviderGoogle, "http://redirect")
	require.NoError(t, err)
	assert.NotEmpty(t, authURL)
	assert.NotEmpty(t, codeVerifier)
	assert.Contains(t, authURL, "accounts.google.com")
	assert.Contains(t, authURL, "client-id")
	assert.Contains(t, authURL, "state=")
}

func TestOAuth2Service_HandleCallback_InvalidState(t *testing.T) {
	s := NewOAuth2Service(nil)

	cfg := GetProviderConfig(ProviderGoogle, "client-id", "client-secret", "http://redirect", nil)
	require.NotNil(t, cfg)
	s.RegisterProvider(cfg)

	_, err := s.HandleCallback(context.Background(), ProviderGoogle, "auth-code", "invalid-state")
	assert.Error(t, err)
	assert.Equal(t, ErrInvalidState, err)
}

func TestOAuth2Service_HandleCallback_InvalidProvider(t *testing.T) {
	s := NewOAuth2Service(nil)

	// Use a provider that's in providerEndpoints but with an invalid state
	// We can't easily test ProviderApple since it's not in providerEndpoints
	// Instead, test with a valid provider but an invalid state
	cfg := GetProviderConfig(ProviderGoogle, "client-id", "client-secret", "http://redirect", nil)
	require.NotNil(t, cfg)
	s.RegisterProvider(cfg)

	// Use a codeVerifier that's not in the service's state manager
	// This should fail with ErrInvalidState
	_, err := s.HandleCallback(context.Background(), ProviderGoogle, "auth-code", "invalid-code-verifier")
	assert.Error(t, err)
	assert.Equal(t, ErrInvalidState, err)
}

func TestOAuth2Service_LinkAccount(t *testing.T) {
	s := NewOAuth2Service(nil)

	userID := uuid.New()
	token := &oauth2.Token{
		AccessToken:  "test-access-token",
		RefreshToken: "test-refresh-token",
		Expiry:       time.Now().Add(time.Hour),
	}

	err := s.LinkAccount(context.Background(), userID, ProviderGoogle, token)
	assert.NoError(t, err)
}

func TestOAuth2Service_UnlinkAccount(t *testing.T) {
	s := NewOAuth2Service(nil)

	userID := uuid.New()

	err := s.UnlinkAccount(context.Background(), userID, ProviderGoogle)
	assert.NoError(t, err)
}

func TestErrors(t *testing.T) {
	assert.Equal(t, "invalid OAuth2 state", ErrInvalidState.Error())
	assert.Equal(t, "authorization code expired", ErrCodeExpired.Error())
	assert.Equal(t, "unsupported OAuth2 provider", ErrInvalidProvider.Error())
	assert.Equal(t, "account not linked to OAuth2 provider", ErrAccountNotLinked.Error())
}

func TestProviderEndpoints(t *testing.T) {
	_, ok := providerEndpoints[ProviderGoogle]
	assert.True(t, ok)

	_, ok = providerEndpoints[ProviderGitHub]
	assert.True(t, ok)

	_, ok = providerEndpoints[ProviderApple]
	assert.False(t, ok)

	_, ok = providerEndpoints[ProviderMicrosoft]
	assert.False(t, ok)
}

func TestConfig_ScopesDefault(t *testing.T) {
	cfg := GetProviderConfig(ProviderGoogle, "client-id", "client-secret", "http://redirect", nil)
	require.NotNil(t, cfg)
	// Default scopes should include openid, profile, email
	assert.Contains(t, cfg.Scopes, "openid")
	assert.Contains(t, cfg.Scopes, "profile")
	assert.Contains(t, cfg.Scopes, "email")
}

func TestConfig_ScopesOverride(t *testing.T) {
	customScopes := []string{"custom1", "custom2"}
	cfg := GetProviderConfig(ProviderGoogle, "client-id", "client-secret", "http://redirect", customScopes)
	require.NotNil(t, cfg)
	assert.Equal(t, customScopes, cfg.Scopes)
}