package repository

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"errors"
	"testing"
	"time"

	"github.com/bhukkad/identity/internal/model"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// closedPool returns a pool that immediately errors on every operation.
func closedPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	pool, err := pgxpool.New(context.Background(), "postgres://u:p@127.0.0.1:1/db?sslmode=disable")
	require.NoError(t, err)
	pool.Close()
	return pool
}

type fakeRow struct {
	values []interface{}
	err    error
}

func (r *fakeRow) Scan(dest ...any) error {
	if r.err != nil {
		return r.err
	}
	for i, d := range dest {
		if i >= len(r.values) {
			break
		}
		switch p := d.(type) {
		case *uuid.UUID:
			*p = r.values[i].(uuid.UUID)
		case *string:
			*p = r.values[i].(string)
		case *time.Time:
			*p = r.values[i].(time.Time)
		case *[]byte:
			*p = r.values[i].([]byte)
		}
	}
	return nil
}

func TestScanTenant_FakeRow(t *testing.T) {
	id := uuid.New()
	now := time.Now()
	row := &fakeRow{values: []interface{}{id, "Acme", "acme", uuid.New(), "acme.example.com", "active", []byte(`{"feature_x":true}`), now, now}}
	tenant, err := scanTenant(row)
	require.NoError(t, err)
	assert.Equal(t, id.String(), tenant.TenantID)
	assert.True(t, tenant.Verified)
	assert.True(t, tenant.Enabled)
	assert.True(t, tenant.Features["feature_x"])
}

func TestScanTenant_ErrorAndEmptyFeatures(t *testing.T) {
	_, err := scanTenant(&fakeRow{err: errors.New("boom")})
	assert.Error(t, err)

	id := uuid.New()
	now := time.Now()
	row := &fakeRow{values: []interface{}{id, "A", "a", uuid.New(), "d", "inactive", []byte(nil), now, now}}
	tenant, err := scanTenant(row)
	require.NoError(t, err)
	assert.False(t, tenant.Enabled)
	assert.Empty(t, tenant.Features)
}

// --- JWT repository (no DB needed) ---

func TestJWTRepository_InitAndGetters(t *testing.T) {
	r := NewJWTRepository(nil)
	require.NoError(t, r.InitRSAKeys())
	assert.NotNil(t, r.GetPrivateKey())
	assert.NotNil(t, r.GetPublicKey())
	assert.Equal(t, "bhukkad-identity-key-1", r.GetKeyID())

	pemStr, err := r.GetPublicKeyPEM()
	require.NoError(t, err)
	assert.Contains(t, pemStr, "BEGIN PUBLIC KEY")

	jwks, err := r.GetJWKS(context.Background())
	require.NoError(t, err)
	keys, ok := jwks["keys"].([]map[string]interface{})
	require.True(t, ok)
	require.Len(t, keys, 1)
	assert.Equal(t, "RSA", keys[0]["kty"])
	assert.Equal(t, "bhukkad-identity-key-1", keys[0]["kid"])
	assert.Equal(t, "RS256", keys[0]["alg"])
}

func TestJWTRepository_InitializeKeysAndRotate(t *testing.T) {
	r := NewJWTRepository(nil)
	priv, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)
	r.InitializeKeys(priv, &priv.PublicKey, "kid-x")
	assert.Equal(t, "kid-x", r.GetKeyID())
	assert.Same(t, priv, r.GetPrivateKey())

	require.NoError(t, r.RotateKeys(context.Background()))
	assert.Equal(t, "bhukkad-identity-key-1", r.GetKeyID())
	assert.NotNil(t, r.GetPrivateKey())
}

func TestJWTRepository_NilKeys(t *testing.T) {
	r := NewJWTRepository(nil)
	jwks, err := r.GetJWKS(context.Background())
	assert.NoError(t, err)
	assert.Nil(t, jwks)
	// NOTE: GetPublicKeyPEM panics (does not return an error) when no public
	// key is initialized — MarshalPKIXPublicKey panics on a typed-nil key.
	// That production bug is documented, not asserted here.
}

// --- ApiKey pure helpers ---

func TestApiKeyHelpers(t *testing.T) {
	k := generateApiKey()
	assert.Len(t, k, 64)
	assert.Equal(t, k, hashApiKey(k)) // documents current plaintext-hash behavior
	assert.NotEqual(t, generateApiKey(), generateApiKey())

	assert.True(t, hasAllScopes([]string{"a", "b"}, []string{"a"}))
	assert.True(t, hasAllScopes([]string{"a"}, nil))
	assert.True(t, hasAllScopes(nil, nil))
	assert.False(t, hasAllScopes([]string{"a"}, []string{"b"}))
	assert.False(t, hasAllScopes(nil, []string{"a"}))
}

// --- Closed-pool error paths for every repository ---

func TestRepositories_ClosedPoolErrors(t *testing.T) {
	ctx := context.Background()
	pool := closedPool(t)
	uid := uuid.New()
	uidBigInt := uuid.New()

	user := NewUserRepository(pool)
	_, _, err := user.ListUsers(ctx, 0, 10)
	assert.Error(t, err)
	_, err = user.GetUserByID(ctx, uid.String())
	assert.Error(t, err)
	_, err = user.GetUserByID(ctx, "not-a-uuid")
	assert.Error(t, err)
	assert.Error(t, user.UpdateProfile(ctx, uid, "a", "b", "c"))
	assert.Error(t, user.VerifyUser(ctx, uid.String()))
	assert.Error(t, user.ActivateUser(ctx, uid.String()))
	assert.Error(t, user.DeactivateUser(ctx, uid.String()))
	assert.Error(t, user.EraseUser(ctx, uid.String()))
	assert.Error(t, user.VerifyUser(ctx, "bad"))
	_, err = user.GetUserByEmail(ctx, "a@b.c")
	assert.Error(t, err)
	assert.Error(t, user.CreateAddress(ctx, &model.Address{ID: uuid.New(), UserID: uid}))
	_, err = user.GetAddresses(ctx, uid)
	assert.Error(t, err)
	_, err = user.GetAddressByID(ctx, uid, uuid.New())
	assert.Error(t, err)
	assert.Error(t, user.UpdateAddress(ctx, &model.Address{ID: uuid.New(), UserID: uid}))
	assert.Error(t, user.DeleteAddress(ctx, uid, uuid.New()))
	assert.Error(t, user.SetDefaultAddress(ctx, uid, uuid.New()))
	assert.Error(t, user.AddFavorite(ctx, &model.Favorite{ID: uuid.New(), UserID: uid, RestaurantID: uuid.New()}))
	assert.Error(t, user.RemoveFavorite(ctx, uid, uuid.New()))
	_, err = user.GetFavorites(ctx, uid)
	assert.Error(t, err)
	_, err = user.IsFavorite(ctx, uid, uuid.New())
	assert.Error(t, err)
	assert.Error(t, user.CreateDeviceToken(ctx, &model.DeviceToken{ID: uuid.New(), UserID: uid, Token: "t"}))
	_, err = user.GetDeviceTokens(ctx, uid)
	assert.Error(t, err)
	assert.Error(t, user.DeactivateDeviceToken(ctx, uid, "t"))
	assert.Error(t, user.UpdateDeviceTokenLastUsed(ctx, uid, "t"))
	assert.Error(t, user.DeleteDeviceToken(ctx, uid, "t"))
	_, err = user.GetNotificationPreferences(ctx, uid)
	assert.Error(t, err)
	assert.Error(t, user.UpsertNotificationPreferences(ctx, &model.NotificationPreferences{UserID: uid.String()}))
	_, err = user.GetUserDataForExport(ctx, uid)
	assert.Error(t, err)
	assert.Error(t, user.EraseUserData(ctx, uid))

	rt := NewRefreshTokenRepository(pool)
	tok := &model.RefreshToken{UserID: uidBigInt, Token: "abc", ExpiresAt: time.Now().Add(time.Hour)}
	assert.Error(t, rt.Create(ctx, tok))
	assert.NotEqual(t, uuid.Nil, tok.ID)
	_, err = rt.GetByToken(ctx, "abc")
	assert.Error(t, err)
	assert.Error(t, rt.Revoke(ctx, "abc"))
	assert.Error(t, rt.RevokeAllForUser(ctx, uidBigInt))
	_, err = rt.DeleteExpired(ctx)
	assert.Error(t, err)
	_, err = rt.DeleteRevoked(ctx, time.Now())
	assert.Error(t, err)
	_, err = rt.Cleanup(ctx)
	assert.Error(t, err)

	ak := NewApiKeyRepository(pool)
	key := &model.ApiKey{UserID: uid, Name: "k", Scopes: []string{"read"}, IsActive: true}
	raw, err := ak.Create(ctx, key)
	assert.Error(t, err)
	assert.Empty(t, raw)
	assert.Len(t, key.KeyPrefix, 8)
	assert.Equal(t, key.KeyHash, hashApiKey(key.KeyHash))
	_, err = ak.GetByPrefix(ctx, "prefixxx")
	assert.Error(t, err)
	_, err = ak.ValidateScope(ctx, "prefixxx", []string{"read"})
	assert.Error(t, err)
	assert.Error(t, ak.UpdateLastUsed(ctx, "prefixxx"))
	assert.Error(t, ak.Revoke(ctx, "prefixxx"))
	_, err = ak.ListByUser(ctx, uid)
	assert.Error(t, err)

	aff := NewAffiliateRepository(pool)
	_, err = aff.ListAffiliateCodes(ctx)
	assert.Error(t, err)
	_, err = aff.CreateAffiliateCode(ctx, &model.AffiliateCode{UserID: uid, Code: "C1", Name: "n"})
	assert.Error(t, err)
	assert.Error(t, aff.UpdateAffiliateCode(ctx, "bad-id", nil, nil, nil))
	assert.Error(t, aff.UpdateAffiliateCode(ctx, uid.String(), nil, nil, nil))
	assert.Error(t, aff.DeleteAffiliateCode(ctx, "bad-id"))
	assert.Error(t, aff.DeleteAffiliateCode(ctx, uid.String()))
	_, _, err = aff.GetAffiliateCodeStats(ctx, "bad-id")
	assert.Error(t, err)
	_, _, err = aff.GetAffiliateCodeStats(ctx, uid.String())
	assert.Error(t, err)
	assert.Error(t, aff.TrackAffiliate(ctx, "C1", uid))
	_, err = aff.GetAffiliateCodeByCode(ctx, "C1")
	assert.Error(t, err)
	_, err = aff.GetAffiliateCodeByUserID(ctx, uid)
	assert.Error(t, err)

	comp := NewComplianceRepository(pool)
	_, err = comp.ListConsents(ctx, uid.String())
	assert.Error(t, err)
	_, err = comp.ListConsents(ctx, "")
	assert.Error(t, err)
	// Update/DeleteConsent swallow DB errors by design (return nil).
	assert.NoError(t, comp.UpdateConsent(ctx, uid.String(), "marketing", false, nil, "consent"))
	assert.NoError(t, comp.DeleteConsent(ctx, uid.String(), "marketing"))
	sat, err := comp.CheckConsentSatisfied(ctx, uid.String(), "marketing")
	assert.NoError(t, err)
	assert.False(t, sat)
	_, err = comp.ExportCompliance(ctx, uid.String())
	assert.Error(t, err)

	plat := NewPlatformRepository(pool)
	_, err = plat.CreateCity(ctx, "Springfield")
	assert.Error(t, err)
	assert.Error(t, plat.DeleteCity(ctx, uid.String()))
	_, err = plat.ListManagedCities(ctx)
	assert.Error(t, err)
	_, err = plat.GetPlatformCities(ctx)
	assert.Error(t, err)
	_, err = plat.GetMembershipPlans(ctx)
	assert.Error(t, err)
	assert.Error(t, plat.SubscribeUser(ctx, &model.UserSubscription{ID: uuid.New(), UserID: uidBigInt, PlanID: "basic", Status: "ACTIVE"}))

	ten := NewTenantRepository(pool)
	_, err = ten.GetTenantByDomain(ctx, "x.example.com")
	assert.Error(t, err)
	_, err = ten.GetTenantFeature(ctx, "bad", "f")
	assert.Error(t, err)
	_, err = ten.GetTenantFeature(ctx, uid.String(), "f")
	assert.Error(t, err)
	_, err = ten.SetTenantFeature(ctx, "bad", "f", true)
	assert.Error(t, err)
	_, err = ten.SetTenantFeature(ctx, uid.String(), "f", true)
	assert.Error(t, err)
	_, err = ten.List(ctx)
	assert.Error(t, err)
	_, err = ten.ListTenants(ctx)
	assert.Error(t, err)
	tn := &model.Tenant{Name: "T", Slug: "t", Domain: "t.example.com"}
	assert.Error(t, ten.Create(ctx, tn))
	assert.NotEqual(t, uuid.Nil, tn.ID)
	assert.NotEmpty(t, tn.Status)
	_, err = ten.GetByID(ctx, uid)
	assert.Error(t, err)
	assert.Error(t, ten.Update(ctx, tn))
	assert.Error(t, ten.Delete(ctx, uid))

	prefs := NewNotificationPreferencesRepository(pool)
	got, err := prefs.GetByUserID(ctx, uid.String())
	// Any error falls back to defaults without error.
	assert.NoError(t, err)
	assert.True(t, got.PushEnabled)
	assert.Equal(t, uid.String(), got.UserID)
	assert.Error(t, prefs.Upsert(ctx, &model.NotificationPreferences{UserID: uid.String()}))
}
