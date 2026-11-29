package repository

import (
	"context"
	"errors"
	"net"
	"testing"

	"github.com/bhukkad/identity-go/internal/model"
	"github.com/bhukkad/platform-go/v2/database"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// newFailingPool builds a pgx pool whose dialer always fails. It lets the
// repository tests exercise the error branches of every Exec/Query/QueryRow
// based method without requiring a live database. Query-based methods are also
// covered because the initial Query fails at dial time.
func newFailingPool(t *testing.T) *database.Pool {
	t.Helper()

	cfg, err := pgxpool.ParseConfig("postgres://user:pass@127.0.0.1:5432/db?sslmode=disable")
	require.NoError(t, err)
	cfg.MinConns = 0
	cfg.MaxConns = 1
	cfg.ConnConfig.DialFunc = func(ctx context.Context, network, addr string) (net.Conn, error) {
		return nil, errors.New("test: database unavailable")
	}

	pool, err := pgxpool.NewWithConfig(context.Background(), cfg)
	require.NoError(t, err)
	t.Cleanup(pool.Close)

	return database.NewPool(pool)
}

func TestConstructors(t *testing.T) {
	t.Parallel()

	db := newFailingPool(t)

	assert.NotNil(t, NewUserRepository(db))
	assert.NotNil(t, NewSessionRepository(db))
	assert.NotNil(t, NewOAuth2ClientRepository(db))
	assert.NotNil(t, NewOAuth2AuthorizationCodeRepository(db))
	assert.NotNil(t, NewOAuth2AccessTokenRepository(db))
	assert.NotNil(t, NewEmailVerificationRepository(db))
	assert.NotNil(t, NewPhoneVerificationRepository(db))
	assert.NotNil(t, NewPasswordResetRepository(db))
	assert.NotNil(t, NewDeviceRepository(db))
	assert.NotNil(t, NewConsentRepository(db))
	assert.NotNil(t, NewExtendedRepository(db))
}

func requireError(t *testing.T, err error) {
	t.Helper()
	require.Error(t, err, "expected an error from the failing pool")
}

func TestUserRepositoryErrorPaths(t *testing.T) {
	t.Parallel()
	db := newFailingPool(t)
	ctx := context.Background()
	repo := NewUserRepository(db)
	id := uuid.New()
	user := &model.User{ID: id}

	tests := []struct {
		name string
		call func() error
	}{
		{"CreateUser", func() error { return repo.CreateUser(ctx, user) }},
		{"GetUserByID", func() error { _, err := repo.GetUserByID(ctx, id); return err }},
		{"GetUserByEmail", func() error { _, err := repo.GetUserByEmail(ctx, "e@x.com"); return err }},
		{"GetUserByPhone", func() error { _, err := repo.GetUserByPhone(ctx, "+1"); return err }},
		{"UpdateUser", func() error { return repo.UpdateUser(ctx, user) }},
		{"DeleteUser", func() error { return repo.DeleteUser(ctx, id) }},
		{"ListUsers", func() error { _, _, err := repo.ListUsers(ctx, model.UserFilter{Page: 1, PageSize: 10}); return err }},
		{"UpdateLastLogin", func() error { return repo.UpdateLastLogin(ctx, id) }},
		{"UpdateMFA", func() error { return repo.UpdateMFA(ctx, id, true, "secret") }},
		{"UpdateEmailVerified", func() error { return repo.UpdateEmailVerified(ctx, id, true) }},
		{"UpdatePhoneVerified", func() error { return repo.UpdatePhoneVerified(ctx, id, true) }},
	}
	for _, tc := range tests {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			requireError(t, tc.call())
		})
	}
}

func TestSessionRepositoryErrorPaths(t *testing.T) {
	t.Parallel()
	db := newFailingPool(t)
	ctx := context.Background()
	repo := NewSessionRepository(db)
	id := uuid.New()
	sess := &model.Session{ID: id, UserID: id, RefreshToken: "tok"}

	tests := []struct {
		name string
		call func() error
	}{
		{"CreateSession", func() error { return repo.CreateSession(ctx, sess) }},
		{"GetSession", func() error { _, err := repo.GetSession(ctx, "tok"); return err }},
		{"RevokeSession", func() error { return repo.RevokeSession(ctx, "tok") }},
		{"RevokeUserSessions", func() error { return repo.RevokeUserSessions(ctx, id) }},
		{"GetUserSessions", func() error { _, err := repo.GetUserSessions(ctx, id); return err }},
	}
	for _, tc := range tests {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			requireError(t, tc.call())
		})
	}
}

func TestOAuth2ClientRepositoryErrorPaths(t *testing.T) {
	db := newFailingPool(t)
	ctx := context.Background()
	repo := NewOAuth2ClientRepository(db)
	id := uuid.New()
	client := &model.OAuth2Client{ID: id}

	tests := []struct {
		name string
		call func() error
	}{
		{"CreateClient", func() error { return repo.CreateClient(ctx, client) }},
		{"GetClient", func() error { _, err := repo.GetClient(ctx, id); return err }},
		{"GetClientBySecret", func() error { _, err := repo.GetClientBySecret(ctx, "secret"); return err }},
		{"UpdateClient", func() error { return repo.UpdateClient(ctx, client) }},
	}
	for _, tc := range tests {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			requireError(t, tc.call())
		})
	}
}

func TestVerificationRepositoriesErrorPaths(t *testing.T) {
	t.Parallel()
	db := newFailingPool(t)
	ctx := context.Background()
	id := uuid.New()

	t.Run("EmailVerification", func(t *testing.T) {
		t.Parallel()
		repo := NewEmailVerificationRepository(db)
		tok := &model.EmailVerificationToken{ID: id, UserID: id, TokenHash: "t"}
		requireError(t, repo.CreateToken(ctx, tok))
		_, err := repo.GetToken(ctx, "t")
		requireError(t, err)
		requireError(t, repo.DeleteToken(ctx, "t"))
	})

	t.Run("PhoneVerification", func(t *testing.T) {
		t.Parallel()
		repo := NewPhoneVerificationRepository(db)
		tok := &model.PhoneVerificationToken{ID: id, UserID: id, TokenHash: "t"}
		requireError(t, repo.CreateToken(ctx, tok))
		_, err := repo.GetToken(ctx, "t")
		requireError(t, err)
		requireError(t, repo.DeleteToken(ctx, "t"))
	})

	t.Run("PasswordReset", func(t *testing.T) {
		t.Parallel()
		repo := NewPasswordResetRepository(db)
		tok := &model.PasswordResetToken{ID: id, UserID: id, TokenHash: "t"}
		requireError(t, repo.CreateToken(ctx, tok))
		_, err := repo.GetToken(ctx, "t")
		requireError(t, err)
		requireError(t, repo.DeleteToken(ctx, "t"))
	})
}

func TestDeviceRepositoryErrorPaths(t *testing.T) {
	t.Parallel()
	db := newFailingPool(t)
	ctx := context.Background()
	repo := NewDeviceRepository(db)
	id := uuid.New()
	dev := &model.Device{ID: id, UserID: id, DeviceID: "d1"}

	tests := []struct {
		name string
		call func() error
	}{
		{"CreateDevice", func() error { return repo.CreateDevice(ctx, dev) }},
		{"GetDevice", func() error { _, err := repo.GetDevice(ctx, id, "d1"); return err }},
		{"GetUserDevices", func() error { _, err := repo.GetUserDevices(ctx, id); return err }},
		{"UpdateDevice", func() error { return repo.UpdateDevice(ctx, dev) }},
		{"DeleteDevice", func() error { return repo.DeleteDevice(ctx, id, "d1") }},
	}
	for _, tc := range tests {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			requireError(t, tc.call())
		})
	}
}

func TestConsentRepositoryErrorPaths(t *testing.T) {
	t.Parallel()
	db := newFailingPool(t)
	ctx := context.Background()
	repo := NewConsentRepository(db)
	id := uuid.New()
	c := &model.Consent{ID: id, UserID: id, Type: "marketing"}

	tests := []struct {
		name string
		call func() error
	}{
		{"CreateConsent", func() error { return repo.CreateConsent(ctx, c) }},
		{"GetConsent", func() error { _, err := repo.GetConsent(ctx, id, "marketing"); return err }},
		{"UpdateConsent", func() error { return repo.UpdateConsent(ctx, c) }},
		{"RevokeConsent", func() error { return repo.RevokeConsent(ctx, id, "marketing") }},
		{"GetUserConsents", func() error { _, err := repo.GetUserConsents(ctx, id); return err }},
	}
	for _, tc := range tests {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			requireError(t, tc.call())
		})
	}
}

func TestOAuth2CodeAndTokenRepositoryErrorPaths(t *testing.T) {
	t.Parallel()
	db := newFailingPool(t)
	ctx := context.Background()
	id := uuid.New()

	t.Run("AuthorizationCode", func(t *testing.T) {
		t.Parallel()
		repo := NewOAuth2AuthorizationCodeRepository(db)
		code := &model.OAuth2AuthorizationCode{ID: id, Code: "c"}
		requireError(t, repo.CreateCode(ctx, code))
		_, err := repo.GetCode(ctx, "c")
		requireError(t, err)
		requireError(t, repo.DeleteCode(ctx, "c"))
	})

	t.Run("AccessToken", func(t *testing.T) {
		t.Parallel()
		repo := NewOAuth2AccessTokenRepository(db)
		tok := &model.OAuth2AccessToken{ID: id, TokenHash: "t"}
		requireError(t, repo.CreateToken(ctx, tok))
		_, err := repo.GetToken(ctx, "t")
		requireError(t, err)
		requireError(t, repo.DeleteToken(ctx, "t"))
	})
}

func TestExtendedRepositoryErrorPaths(t *testing.T) {
	t.Parallel()
	db := newFailingPool(t)
	ctx := context.Background()
	repo := NewExtendedRepository(db)
	id := uuid.New()
	userID := id
	truthy := true

	tests := []struct {
		name string
		call func() error
	}{
		// Tenants
		{"CreateTenant", func() error { return repo.CreateTenant(ctx, &model.Tenant{Name: "t"}) }},
		{"GetTenantByID", func() error { _, err := repo.GetTenantByID(ctx, id); return err }},
		{"GetTenantBySlug", func() error { _, err := repo.GetTenantBySlug(ctx, "slug"); return err }},
		{"ListTenants", func() error { _, err := repo.ListTenants(ctx); return err }},
		{"UpdateTenant", func() error { return repo.UpdateTenant(ctx, &model.Tenant{ID: id}) }},

		// Addresses
		{"CreateAddress", func() error { return repo.CreateAddress(ctx, &model.Address{UserID: userID}) }},
		{"GetAddressByID", func() error { _, err := repo.GetAddressByID(ctx, id); return err }},
		{"ListAddresses", func() error {
			_, _, err := repo.ListAddresses(ctx, model.AddressFilter{UserID: &userID})
			return err
		}},
		{"UpdateAddress", func() error { return repo.UpdateAddress(ctx, &model.Address{ID: id, UserID: userID}) }},
		{"DeleteAddress", func() error { return repo.DeleteAddress(ctx, id) }},
		{"ClearDefaultAddress", func() error { return repo.ClearDefaultAddress(ctx, userID) }},

		// Membership plans
		{"CreateMembershipPlan", func() error { return repo.CreateMembershipPlan(ctx, &model.MembershipPlan{Code: "p"}) }},
		{"GetMembershipPlanByID", func() error { _, err := repo.GetMembershipPlanByID(ctx, id); return err }},
		{"GetMembershipPlanByCode", func() error { _, err := repo.GetMembershipPlanByCode(ctx, "p"); return err }},
		{"ListMembershipPlans", func() error { _, _, err := repo.ListMembershipPlans(ctx, model.MembershipFilter{Active: &truthy}); return err }},
		{"UpdateMembershipPlan", func() error { return repo.UpdateMembershipPlan(ctx, &model.MembershipPlan{ID: id}) }},

		// Customer memberships
		{"CreateMembership", func() error { return repo.CreateMembership(ctx, &model.CustomerMembership{CustomerID: id, PlanID: id}) }},
		{"GetMembershipByID", func() error { _, err := repo.GetMembershipByID(ctx, id); return err }},
		{"GetActiveMembership", func() error { _, err := repo.GetActiveMembership(ctx, id); return err }},
		{"ListMemberships", func() error { _, err := repo.ListMemberships(ctx, id); return err }},
		{"UpdateMembership", func() error { return repo.UpdateMembership(ctx, &model.CustomerMembership{ID: id}) }},

		// Favourites
		{"AddFavorite", func() error { return repo.AddFavorite(ctx, &model.FavoriteRestaurant{UserID: id, RestaurantID: id}) }},
		{"RemoveFavorite", func() error { return repo.RemoveFavorite(ctx, id, id) }},
		{"ListFavorites", func() error { _, _, err := repo.ListFavorites(ctx, model.FavoriteFilter{UserID: &userID}); return err }},
		{"IsFavorite", func() error { _, err := repo.IsFavorite(ctx, id, id); return err }},

		// Affiliate codes
		{"CreateAffiliateCode", func() error { return repo.CreateAffiliateCode(ctx, &model.AffiliateCode{UserID: id, Code: "c"}) }},
		{"GetAffiliateCode", func() error { _, err := repo.GetAffiliateCode(ctx, "c"); return err }},
		{"GetAffiliateCodeByUser", func() error { _, err := repo.GetAffiliateCodeByUser(ctx, id); return err }},
		{"ListAffiliateCodes", func() error { _, _, err := repo.ListAffiliateCodes(ctx, model.AffiliateFilter{UserID: &userID, Status: "ACTIVE"}); return err }},
		{"UpdateAffiliateCode", func() error { return repo.UpdateAffiliateCode(ctx, &model.AffiliateCode{ID: id}) }},

		// Referrals
		{"CreateAffiliateReferral", func() error { return repo.CreateAffiliateReferral(ctx, &model.AffiliateReferral{ReferrerUserID: id}) }},
		{"GetAffiliateReferral", func() error { _, err := repo.GetAffiliateReferral(ctx, id); return err }},
		{"GetReferralByReferredUser", func() error { _, err := repo.GetReferralByReferredUser(ctx, id); return err }},
		{"ListReferralsByReferrer", func() error { _, err := repo.ListReferralsByReferrer(ctx, id); return err }},
		{"UpdateAffiliateReferral", func() error { return repo.UpdateAffiliateReferral(ctx, &model.AffiliateReferral{ID: id}) }},
		{"CountReferralsByReferrer", func() error { _, err := repo.CountReferralsByReferrer(ctx, id); return err }},

		// API keys
		{"CreateAPIKey", func() error { return repo.CreateAPIKey(ctx, &model.ApiKey{UserID: &userID, Name: "k"}) }},
		{"GetAPIKeyByHash", func() error { _, err := repo.GetAPIKeyByHash(ctx, "hash"); return err }},
		{"GetAPIKeyByID", func() error { _, err := repo.GetAPIKeyByID(ctx, id); return err }},
		{"ListAPIKeys", func() error { _, _, err := repo.ListAPIKeys(ctx, model.ApiKeyFilter{UserID: &userID, Limit: 10}); return err }},
		{"RevokeAPIKey", func() error { return repo.RevokeAPIKey(ctx, id) }},
		{"TouchAPIKey", func() error { return repo.TouchAPIKey(ctx, id) }},

		// Consent records
		{"CreateConsentRecord", func() error { return repo.CreateConsentRecord(ctx, &model.ConsentRecord{UserID: id, Type: "t"}) }},
		{"ListConsentRecords", func() error { _, _, err := repo.ListConsentRecords(ctx, model.ConsentFilter{UserID: &userID, Type: "t"}); return err }},

		// MFA recovery codes
		{"CreateBackupCodes", func() error {
			return repo.CreateBackupCodes(ctx, []*model.MFABackupCode{{UserID: id, CodeHash: "h"}})
		}},
		{"GetBackupCode", func() error { _, err := repo.GetBackupCode(ctx, id, "h"); return err }},
		{"ConsumeBackupCode", func() error { return repo.ConsumeBackupCode(ctx, id) }},
		{"ListBackupCodes", func() error { _, err := repo.ListBackupCodes(ctx, id); return err }},
		{"DeleteBackupCodes", func() error { return repo.DeleteBackupCodes(ctx, id) }},

		// Lockout
		{"GetLockout", func() error { _, err := repo.GetLockout(ctx, id); return err }},
		{"UpsertLockout", func() error { return repo.UpsertLockout(ctx, &model.AccountLockout{UserID: id}) }},
		{"ClearLockout", func() error { return repo.ClearLockout(ctx, id) }},

		// Login audit
		{"CreateLoginAudit", func() error { return repo.CreateLoginAudit(ctx, &model.LoginAudit{UserID: &userID}) }},
		{"ListLoginAudits", func() error { _, _, err := repo.ListLoginAudits(ctx, model.LoginAuditFilter{UserID: &userID, Limit: 10}); return err }},

		// Notification preferences
		{"UpsertNotificationPreference", func() error {
			return repo.UpsertNotificationPreference(ctx, &model.NotificationPreference{UserID: id, Channel: "email"})
		}},
		{"ListNotificationPreferences", func() error { _, err := repo.ListNotificationPreferences(ctx, id); return err }},
	}

	for _, tc := range tests {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			requireError(t, tc.call())
		})
	}
}

func TestExtendedRepositoryValidationErrors(t *testing.T) {
	t.Parallel()
	db := newFailingPool(t)
	ctx := context.Background()
	repo := NewExtendedRepository(db)

	t.Run("ListAddresses_requires_user", func(t *testing.T) {
		t.Parallel()
		_, _, err := repo.ListAddresses(ctx, model.AddressFilter{})
		require.Error(t, err)
		assert.Contains(t, err.Error(), "user id is required")
	})

	t.Run("ListFavorites_requires_user", func(t *testing.T) {
		t.Parallel()
		_, _, err := repo.ListFavorites(ctx, model.FavoriteFilter{})
		require.Error(t, err)
		assert.Contains(t, err.Error(), "user id is required")
	})

	t.Run("CreateBackupCodes_empty_is_noop", func(t *testing.T) {
		t.Parallel()
		require.NoError(t, repo.CreateBackupCodes(ctx, nil))
	})
}

func TestNullableString(t *testing.T) {
	t.Parallel()
	assert.Nil(t, nullableString(""))
	assert.Equal(t, "x", nullableString("x"))
}