package model

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestError_Error(t *testing.T) {
	e := &Error{Code: "X", Message: "something broke"}
	assert.Equal(t, "something broke", e.Error())
}

func TestGenerateSlug(t *testing.T) {
	cases := []struct{ in, want string }{
		{"Hello World", "hello-world"},
		{"My Restaurant!", "my-restaurant"},
		{"  leading and trailing  ", "leading-and-trailing"},
		{"a--b__c  d", "a-b-c-d"},
		{"UPPER_case-123", "upper-case-123"},
		{"", ""},
		{"!!!", ""},
		{"déjà vu", "dj-vu"},
		{"already-slugged-1", "already-slugged-1"},
		{"Tabs\tAnd\nNewlines", "tabsandnewlines"},
	}
	for _, tc := range cases {
		assert.Equal(t, tc.want, GenerateSlug(tc.in), "input %q", tc.in)
	}
}

func TestGenerateRefreshToken(t *testing.T) {
	a := GenerateRefreshToken()
	b := GenerateRefreshToken()
	assert.Len(t, a, 64)
	assert.Len(t, b, 64)
	assert.NotEqual(t, a, b)
	for _, ch := range a {
		assert.True(t, (ch >= '0' && ch <= '9') || (ch >= 'a' && ch <= 'f'), "non-hex char %q", ch)
	}
}

func TestNowUTC(t *testing.T) {
	before := time.Now().UTC()
	got := NowUTC()
	after := time.Now().UTC()
	assert.Equal(t, time.UTC, got.Location())
	assert.False(t, got.Before(before))
	assert.False(t, got.After(after))
}

func TestSentinelErrors(t *testing.T) {
	// All predeclared errors implement error and carry non-empty messages.
	errs := []error{
		ErrAddressNotFound, ErrApiKeyInactive, ErrApiKeyExpired, ErrInsufficientScopes,
		ErrInvalidRequest, ErrInvalidToken, ErrTokenRevoked, ErrTokenExpired,
		ErrEmailAlreadyRegistered, ErrInvalidTOTPCode, ErrTOTPNotEnrolled,
		ErrTOTPNotEnabled, ErrUserNotFound,
	}
	for _, err := range errs {
		require.Error(t, err)
		assert.NotEmpty(t, err.Error())
	}
}

func TestModelStructsRoundTrip(t *testing.T) {
	now := time.Now()
	assert.Equal(t, uuid.Nil, (&User{}).ID)
	u := &User{ID: uuid.New(), Email: "a@b.c", Roles: []string{"customer"}, Permissions: []string{"p"}, CreatedAt: now, UpdatedAt: now}
	assert.Equal(t, "a@b.c", u.Email)
	assert.Equal(t, []string{"customer"}, u.Roles)

	tenant := &Tenant{ID: uuid.New(), Name: "T", Features: map[string]bool{"x": true}}
	assert.True(t, tenant.Features["x"])

	consent := &UserConsent{ID: uuid.New(), Purpose: "marketing", Consented: true, ExpiresAt: &now}
	assert.NotNil(t, consent.ExpiresAt)

	key := &ApiKey{ID: uuid.New(), KeyPrefix: "abcd1234", Scopes: []string{"read"}}
	assert.Equal(t, "abcd1234", key.KeyPrefix)

	dev := &DeviceToken{ID: uuid.New(), Token: "tok", Platform: "ios", LastUsedAt: &now}
	assert.Equal(t, "ios", dev.Platform)

	sub := &UserSubscription{ID: uuid.New(), PlanID: "premium", Status: "ACTIVE"}
	assert.Equal(t, "premium", sub.PlanID)

	fav := &Favorite{ID: uuid.New(), RestaurantID: uuid.New()}
	assert.NotEqual(t, uuid.Nil, fav.RestaurantID)

	addr := &Address{ID: uuid.New(), City: "X", IsDefault: true}
	assert.True(t, addr.IsDefault)

	prefs := &NotificationPreferences{UserID: "u1", PushEnabled: true}
	assert.True(t, prefs.PushEnabled)

	stats := &ReferralStats{Code: "C1", TotalReferrals: 3, TotalEarnings: 1.5}
	assert.Equal(t, 3, stats.TotalReferrals)

	plan := &MembershipPlan{ID: "basic", Price: 999, Features: []string{"f"}}
	assert.Equal(t, int64(999), plan.Price)

	status := &JWTKeyStatus{KID: "k1", Alg: "RS256", Active: true, Rotation: "manual"}
	assert.Equal(t, "RS256", status.Alg)

	feat := &TenantFeature{TenantID: "t", Flag: "f", Enabled: true}
	assert.True(t, feat.Enabled)

	code := &AffiliateCode{Code: "A1", CommissionRate: 0.1}
	assert.Equal(t, "A1", code.Code)

	acStats := &AffiliateCodeStats{Code: "A1", UsageCount: 2}
	assert.Equal(t, 2, acStats.UsageCount)

	totp := &TotpStatus{Enabled: true, BackupCodesRemaining: 5}
	assert.Equal(t, 5, totp.BackupCodesRemaining)

	rt := &RefreshToken{ID: uuid.New(), Token: "t", ExpiresAt: now}
	assert.Equal(t, "t", rt.Token)

	ud := &UserDetails{User: u, PasswordHash: "h"}
	assert.Equal(t, u, ud.User)

	// Request DTOs construct without issue.
	_ = CreateAffiliateCodeRequest{Code: "x"}
	s := "name"
	_ = UpdateAffiliateCodeRequest{Name: &s}
	_ = TrackAffiliateRequest{Code: "x", ReferredUserID: uuid.New()}
	_ = CreateTenantRequest{Name: "n", Domain: "d"}
	_ = UpdateTenantRequest{Name: &s}
	_ = UpdateConsentRequest{Purpose: "p"}
	_ = CreateApiKeyRequest{Name: "n", Scopes: []string{"s"}}
	_ = CreateAddressRequest{City: "c"}
	_ = UpdateAddressRequest{City: "c"}
}
