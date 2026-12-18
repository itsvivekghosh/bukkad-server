package service

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/bhukkad/identity/internal/model"
	"github.com/bhukkad/identity/internal/repository"
	"github.com/bhukkad/platform/outbox"
	platformconfig "github.com/bhukkad/platform/config"
	"github.com/bhukkad/platform/secrets"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/pquerna/otp/totp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

// ---- TotpService with fake DBExecutor ----

func newTotp(fake *fakeExecutor) *TotpService {
	return NewTotpService(nil, fake)
}

func TestTotp_GenerateBackupCodesAndHash(t *testing.T) {
	svc := newTotp(&fakeExecutor{})
	codes := svc.generateBackupCodes(5)
	require.Len(t, codes, 5)
	for _, c := range codes {
		assert.Len(t, c, 8)
	}
	assert.Empty(t, svc.generateBackupCodes(0))

	h := svc.hashBackupCode("abcd1234")
	assert.True(t, strings.HasPrefix(h, "$2"), h)
}

func TestTotp_EnrollSuccessAndFailures(t *testing.T) {
	ctx := context.Background()
	uid := uuid.New()

	fake := &fakeExecutor{}
	resp, err := newTotp(fake).Enroll(ctx, uid)
	require.NoError(t, err)
	assert.NotEmpty(t, resp.Secret)
	assert.Contains(t, resp.QRCodeURI, resp.Secret)
	assert.Len(t, resp.BackupCodes, 10)

	// First exec fails.
	fake2 := &fakeExecutor{execErrs: []error{errors.New("db down")}}
	_, err = newTotp(fake2).Enroll(ctx, uid)
	assert.Error(t, err)

	// Secret stored, first backup insert fails.
	fake3 := &fakeExecutor{execErrs: []error{nil, errors.New("db down")}}
	_, err = newTotp(fake3).Enroll(ctx, uid)
	assert.Error(t, err)
}

func mustTOTPCode(t *testing.T, secret string) string {
	t.Helper()
	code, err := totp.GenerateCode(secret, time.Now())
	require.NoError(t, err)
	return code
}

func makeSecret(t *testing.T) string {
	t.Helper()
	key, err := totp.Generate(totp.GenerateOpts{Issuer: "Bhukkad", AccountName: "a@b.com", SecretSize: 20})
	require.NoError(t, err)
	return key.Secret()
}

func TestTotp_Confirm(t *testing.T) {
	ctx := context.Background()
	uid := uuid.New()
	secret := makeSecret(t)
	code := mustTOTPCode(t, secret)

	// Bad length.
	err := newTotp(&fakeExecutor{}).Confirm(ctx, uid, "123")
	assert.ErrorIs(t, err, model.ErrInvalidTOTPCode)

	// Not enrolled.
	fake := &fakeExecutor{rows: []fakeRowRes{{err: pgx.ErrNoRows}}}
	err = newTotp(fake).Confirm(ctx, uid, code)
	assert.ErrorIs(t, err, model.ErrTOTPNotEnrolled)

	// Wrong code.
	fake = &fakeExecutor{rows: []fakeRowRes{{values: []interface{}{secret}}}}
	err = newTotp(fake).Confirm(ctx, uid, "000000")
	assert.ErrorIs(t, err, model.ErrInvalidTOTPCode)

	// Valid code, exec success.
	fake = &fakeExecutor{rows: []fakeRowRes{{values: []interface{}{secret}}}}
	require.NoError(t, newTotp(fake).Confirm(ctx, uid, code))

	// Valid code, first update fails.
	fake = &fakeExecutor{rows: []fakeRowRes{{values: []interface{}{secret}}}, execErrs: []error{errors.New("db down")}}
	assert.Error(t, newTotp(fake).Confirm(ctx, uid, code))

	// Valid code, second update fails.
	fake = &fakeExecutor{rows: []fakeRowRes{{values: []interface{}{secret}}}, execErrs: []error{nil, errors.New("db down")}}
	assert.Error(t, newTotp(fake).Confirm(ctx, uid, code))
}

func TestTotp_VerifyAndBackupCodes(t *testing.T) {
	ctx := context.Background()
	uid := uuid.New()
	secret := makeSecret(t)
	code := mustTOTPCode(t, secret)
	svc := newTotp(&fakeExecutor{})
	backup := "backup12"
	hash := svc.hashBackupCode(backup)
	// 6-char backup code for testing fallback from TOTP to backup.
	backup6 := "bck123"
	hash6 := svc.hashBackupCode(backup6)

	// Bad length TOTP code -> tries backup, but no backup codes.
	assert.ErrorIs(t, newTotp(&fakeExecutor{}).Verify(ctx, uid, "12"), model.ErrInvalidTOTPCode)

	// Not enabled (no TOTP secret).
	fake := &fakeExecutor{rows: []fakeRowRes{{err: pgx.ErrNoRows}}}
	assert.ErrorIs(t, newTotp(fake).Verify(ctx, uid, code), model.ErrTOTPNotEnabled)

	// Valid TOTP (6 chars).
	fake = &fakeExecutor{rows: []fakeRowRes{{values: []interface{}{secret}}}}
	require.NoError(t, newTotp(fake).Verify(ctx, uid, code))

	// Invalid TOTP (6 chars but wrong), 6-char backup code matches bcrypt hash.
	// First row: secret for TOTP check, second row: hash for backup check.
	fake = &fakeExecutor{rows: []fakeRowRes{
		{values: []interface{}{secret}},
		{values: []interface{}{hash6}},
	}}
	require.NoError(t, newTotp(fake).Verify(ctx, uid, backup6))

	// Backup code directly (non-6 chars) - only backup query happens.
	fake = &fakeExecutor{rows: []fakeRowRes{{values: []interface{}{hash}}}}
	require.NoError(t, newTotp(fake).Verify(ctx, uid, backup))

	// Legacy bcrypt_-prefixed plaintext backup code (non-6 chars).
	fake = &fakeExecutor{rows: []fakeRowRes{{values: []interface{}{"bcrypt_" + backup}}}}
	require.NoError(t, newTotp(fake).Verify(ctx, uid, backup))

	// Backup code doesn't match (non-6 chars).
	fake = &fakeExecutor{rows: []fakeRowRes{{values: []interface{}{hash}}}}
	assert.ErrorIs(t, newTotp(fake).Verify(ctx, uid, "zzzzzzzz"), model.ErrInvalidTOTPCode)

	// No backup codes found (non-6 chars).
	fake = &fakeExecutor{rows: []fakeRowRes{{err: pgx.ErrNoRows}}}
	assert.ErrorIs(t, newTotp(fake).Verify(ctx, uid, "zzzzzzzz"), model.ErrInvalidTOTPCode)

	// Backup matches but marking used fails -> raw exec error returned (non-6 chars).
	fake = &fakeExecutor{
		rows:     []fakeRowRes{{values: []interface{}{hash}}},
		execErrs: []error{errors.New("db down")},
	}
	assert.Error(t, newTotp(fake).Verify(ctx, uid, backup))

	// Invalid TOTP (6 chars), 6-char backup matches but marking used fails.
	fake = &fakeExecutor{
		rows:     []fakeRowRes{{values: []interface{}{secret}}, {values: []interface{}{hash6}}},
		execErrs: []error{errors.New("db down")},
	}
	assert.Error(t, newTotp(fake).Verify(ctx, uid, backup6))
}

func TestTotp_DisableStatusAdminReset(t *testing.T) {
	ctx := context.Background()
	uid := uuid.New()

	require.NoError(t, newTotp(&fakeExecutor{}).Disable(ctx, uid))
	assert.Error(t, newTotp(&fakeExecutor{execErrs: []error{errors.New("x")}}).Disable(ctx, uid))
	assert.Error(t, newTotp(&fakeExecutor{execErrs: []error{nil, errors.New("x")}}).Disable(ctx, uid))
	assert.Error(t, newTotp(&fakeExecutor{execErrs: []error{nil, nil, errors.New("x")}}).Disable(ctx, uid))

	// GetStatus: not enrolled -> disabled, no error.
	fake := &fakeExecutor{rows: []fakeRowRes{{err: pgx.ErrNoRows}}}
	st, err := newTotp(fake).GetStatus(ctx, uid)
	require.NoError(t, err)
	assert.False(t, st.Enabled)

	// GetStatus: verified with backup count.
	fake = &fakeExecutor{rows: []fakeRowRes{{values: []interface{}{true}}, {values: []interface{}{7}}}}
	st, err = newTotp(fake).GetStatus(ctx, uid)
	require.NoError(t, err)
	assert.True(t, st.Enabled)
	assert.Equal(t, 7, st.BackupCodesRemaining)

	// AdminResetTOTP.
	require.NoError(t, newTotp(&fakeExecutor{}).AdminResetTOTP(ctx, uid))
	assert.Error(t, newTotp(&fakeExecutor{execErrs: []error{errors.New("x")}}).AdminResetTOTP(ctx, uid))
	assert.Error(t, newTotp(&fakeExecutor{execErrs: []error{nil, errors.New("x")}}).AdminResetTOTP(ctx, uid))
	assert.Error(t, newTotp(&fakeExecutor{execErrs: []error{nil, nil, errors.New("x")}}).AdminResetTOTP(ctx, uid))

	// AdminGenerateRecoveryCodes: user lookup fails (closed repo) -> ErrUserNotFound.
	svc := NewTotpService(repository.NewUserRepository(closedPool(t)), &fakeExecutor{})
	_, err = svc.AdminGenerateRecoveryCodes(ctx, uid)
	assert.ErrorIs(t, err, model.ErrUserNotFound)
}

// ---- IdentityEventPublisher ----

func TestIdentityEventPublisher(t *testing.T) {
	ctx := context.Background()
	pub := NewIdentityEventPublisher(errorOutbox(t))
	uid := uuid.New()

	assert.Len(t, pub.EventTypes(), 10)
	assert.Contains(t, pub.EventTypes(), "CustomerRegistered")

	// toRawMessage
	assert.JSONEq(t, `{"a":1}`, string(toRawMessage(map[string]interface{}{"a": 1})))

	// All publish methods surface the outbox error.
	assert.Error(t, pub.PublishCustomerRegistered(ctx, uid, "a@b.com", "A", "B", "123"))
	assert.Error(t, pub.PublishCustomerUpdated(ctx, uid, map[string]interface{}{"x": 1}))
	assert.Error(t, pub.PublishCustomerDeleted(ctx, uid))
	assert.Error(t, pub.PublishCustomerVerified(ctx, uid, "a@b.com"))
	assert.Error(t, pub.PublishPasswordChanged(ctx, uid))
	assert.Error(t, pub.PublishMFAEnabled(ctx, uid, "totp"))
	assert.Error(t, pub.PublishMFADisabled(ctx, uid))
	assert.Error(t, pub.PublishReferralTracked(ctx, uuid.New(), uid))
	assert.Error(t, pub.PublishConsentRecorded(ctx, uid, "marketing", true))
	assert.Error(t, pub.PublishConsentWithdrawn(ctx, uid, "marketing"))
	assert.Error(t, pub.Enqueue(ctx, uid.String(), "customer", "X", map[string]interface{}{}))
	// EnqueueEvent with valid event still returns error due to closed DB
	assert.Error(t, pub.EnqueueEvent(ctx, &outbox.Event{
		AggregateID:   uid.String(),
		AggregateType: "customer",
		EventType:     "TestEvent",
		Payload:       json.RawMessage("{}"),
	}))
}

// ---- DevAdminBootstrap ----

func TestDevAdminBootstrap_NonDev(t *testing.T) {
	ctx := context.Background()
	t.Setenv("DEV_MODE", "")
	t.Setenv("ADMIN_BOOTSTRAP_PASSWORD", "")
	b := NewDevAdminBootstrap(closedPool(t), repository.NewUserRepository(closedPool(t)), repository.NewAffiliateRepository(closedPool(t)))
	assert.False(t, isDevelopmentMode())
	require.NoError(t, b.Initialize(ctx)) // no-op outside dev mode
	assert.Error(t, b.createDefaultAdmin(ctx))

	t.Setenv("DEV_MODE", "true")
	assert.True(t, isDevelopmentMode())
}

func TestDevAdminBootstrap_DevModeClosedDB(t *testing.T) {
	ctx := context.Background()
	t.Setenv("DEV_MODE", "true")
	t.Setenv("ADMIN_BOOTSTRAP_PASSWORD", "")
	pool := closedPool(t)
	b := NewDevAdminBootstrap(pool, repository.NewUserRepository(pool), repository.NewAffiliateRepository(pool))

	// Password generated, user lookup fails (closed), insert fails.
	assert.Error(t, b.createDefaultAdmin(ctx))
	assert.Error(t, b.Initialize(ctx))
	assert.Error(t, b.createDefaultTenant(ctx))
	assert.Error(t, b.createDefaultAffiliateCode(ctx))
}

func TestGenerateSecurePassword(t *testing.T) {
	for _, n := range []int{1, 8, 32} {
		pw, err := generateSecurePassword(n)
		require.NoError(t, err)
		assert.Len(t, pw, n)
	}
	a, _ := generateSecurePassword(16)
	b, _ := generateSecurePassword(16)
	assert.NotEqual(t, a, b)
}

// ---- RsaSigningKeys ----

func TestRsaSigningKeys_GeneratePath(t *testing.T) {
	ctx := context.Background()
	t.Setenv("JWT_PRIVATE_KEY", "")
	mgr := secrets.NewSecretsManager(zap.NewNop())
	keys := NewRsaSigningKeys(mgr, &platformconfig.JWTConfig{})
	assert.Equal(t, "bhukkad-identity-key-1", keys.GetKeyID())
	assert.Equal(t, 1, keys.GetKeyVersion())
	assert.Nil(t, keys.GetPrivateKey())

	_, err := keys.GetPublicKeyPEM()
	assert.Error(t, err)
	_, err = keys.GetJWKS(ctx)
	assert.Error(t, err)
	_, err = keys.privateKeyToPEM()
	assert.Error(t, err)

	require.NoError(t, keys.Initialize(ctx))
	assert.NotNil(t, keys.GetPrivateKey())
	assert.NotNil(t, keys.GetPublicKey())
	assert.Equal(t, 2, keys.GetKeyVersion())

	pemStr, err := keys.GetPublicKeyPEM()
	require.NoError(t, err)
	assert.Contains(t, pemStr, "BEGIN PUBLIC KEY")

	jwks, err := keys.GetJWKS(ctx)
	require.NoError(t, err)
	keysArr, ok := jwks["keys"].([]interface{})
	require.True(t, ok)
	require.Len(t, keysArr, 1)
	jwk := keysArr[0].(map[string]interface{})
	assert.Equal(t, "RSA", jwk["kty"])
	assert.Equal(t, "bhukkad-identity-key-1", jwk["kid"])

	// Rotate: generates new pair, SetSecret errors (no backend) but is logged, keyID updated.
	require.NoError(t, keys.RotateKeys(ctx))
	assert.Equal(t, 3, keys.GetKeyVersion())
	assert.Equal(t, "bhukkad-identity-key-3", keys.GetKeyID())
}

func TestRsaSigningKeys_LoadFromEnvAndConfig(t *testing.T) {
	ctx := context.Background()
	// Clear any JWT_PRIVATE_KEY from the shell environment so tests are deterministic.
	t.Setenv("JWT_PRIVATE_KEY", "")
	// Generate a PKCS1 PEM.
	src := NewRsaSigningKeys(secrets.NewSecretsManager(zap.NewNop()), nil)
	require.NoError(t, src.Initialize(ctx))
	pemStr, err := src.privateKeyToPEM()
	require.NoError(t, err)

	// Verify loadFromPEM handles both actual newlines and literal \n escapes
	keys1 := NewRsaSigningKeys(secrets.NewSecretsManager(zap.NewNop()), nil)
	require.NoError(t, keys1.loadFromPEM(pemStr))
	assert.Equal(t, src.GetPrivateKey().D.Cmp(keys1.GetPrivateKey().D), 0)

	escaped := strings.ReplaceAll(pemStr, "\n", `\n`)
	keys2 := NewRsaSigningKeys(secrets.NewSecretsManager(zap.NewNop()), nil)
	require.NoError(t, keys2.loadFromPEM(escaped))
	assert.Equal(t, src.GetPrivateKey().D.Cmp(keys2.GetPrivateKey().D), 0)

	// Verify Initialize loads from config file (PKCS8).
	pkcs8Bytes, err := x509.MarshalPKCS8PrivateKey(src.GetPrivateKey())
	require.NoError(t, err)
	pkcs8PEM := string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: pkcs8Bytes}))
	keys3 := NewRsaSigningKeys(secrets.NewSecretsManager(zap.NewNop()), &platformconfig.JWTConfig{PrivateKey: pkcs8PEM})
	require.NoError(t, keys3.Initialize(ctx))
	assert.NotNil(t, keys3.GetPrivateKey())

	// Bad PEM from config -> error.
	keys4 := NewRsaSigningKeys(secrets.NewSecretsManager(zap.NewNop()), &platformconfig.JWTConfig{PrivateKey: "not a pem"})
	assert.Error(t, keys4.Initialize(ctx))
}

func TestParseRSAPrivateKeyFromPEM(t *testing.T) {
	_, err := parseRSAPrivateKeyFromPEM([]byte("garbage"))
	assert.Error(t, err)

	// EC key in PKCS8 -> not RSA.
	ecKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	require.NoError(t, err)
	ecBytes, err := x509.MarshalPKCS8PrivateKey(ecKey)
	require.NoError(t, err)
	ecPEM := pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: ecBytes})
	_, err = parseRSAPrivateKeyFromPEM(ecPEM)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "not an RSA")

	// PEM block with garbage DER.
	badPEM := pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: []byte{1, 2, 3}})
	_, err = parseRSAPrivateKeyFromPEM(badPEM)
	assert.Error(t, err)
}
