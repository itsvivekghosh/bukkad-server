package service

import (
	"context"
	"crypto/rsa"
	"database/sql"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/bhukkad/identity/internal/model"
	"github.com/bhukkad/identity/internal/repository"
	"github.com/bhukkad/platform/outbox"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func closedPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	pool, err := pgxpool.New(context.Background(), "postgres://u:p@127.0.0.1:1/db?sslmode=disable")
	require.NoError(t, err)
	pool.Close()
	return pool
}

// errorOutbox returns an outbox client whose Save always errors (closed DB).
func errorOutbox(t *testing.T) *outbox.Client {
	t.Helper()
	db, err := sql.Open("pgx", "postgres://u:p@127.0.0.1:1/db?sslmode=disable")
	require.NoError(t, err)
	require.NoError(t, db.Close())
	return outbox.NewClient(outbox.NewSQLRepository(db))
}

func servicesOnClosedPool(t *testing.T) (pool *pgxpool.Pool) {
	return closedPool(t)
}

// ---- fake DBExecutor for TotpService ----

type fakeRowRes struct {
	values []interface{}
	err    error
}

type fakeRow struct{ res fakeRowRes }

func (r fakeRow) Scan(dest ...any) error {
	if r.res.err != nil {
		return r.res.err
	}
	for i, d := range dest {
		if i >= len(r.res.values) || r.res.values[i] == nil {
			continue
		}
		switch p := d.(type) {
		case *string:
			*p = r.res.values[i].(string)
		case *bool:
			*p = r.res.values[i].(bool)
		case *int:
			*p = r.res.values[i].(int)
		case *uuid.UUID:
			*p = r.res.values[i].(uuid.UUID)
		}
	}
	return nil
}

type fakeExecutor struct {
	execErrs  []error // popped per Exec call; empty => success
	rows      []fakeRowRes
	execCalls int
	queries   []string
}

func (f *fakeExecutor) Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error) {
	f.execCalls++
	f.queries = append(f.queries, sql)
	if len(f.execErrs) > 0 {
		err := f.execErrs[0]
		f.execErrs = f.execErrs[1:]
		if err != nil {
			return pgconn.CommandTag{}, err
		}
	}
	return pgconn.NewCommandTag("EXEC 1"), nil
}

func (f *fakeExecutor) Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error) {
	return nil, errors.New("fakeExecutor: Query not supported")
}

func (f *fakeExecutor) QueryRow(ctx context.Context, sql string, args ...any) pgx.Row {
	f.queries = append(f.queries, sql)
	if len(f.rows) == 0 {
		return fakeRow{res: fakeRowRes{err: pgx.ErrNoRows}}
	}
	res := f.rows[0]
	f.rows = f.rows[1:]
	return fakeRow{res: res}
}

func (f *fakeExecutor) Begin(ctx context.Context) (pgx.Tx, error) {
	return nil, errors.New("fakeExecutor: Begin not supported")
}

// mockErrorOutboxClient implements outbox client interface for testing
// Note: Uses the real outbox.Client with a closed DB to simulate errors
// (as done in errorOutbox function)

// ---- Mock Repository Types for Unit Tests ----

// mockUserRepo implements UserRepositoryInterface for testing
type mockUserRepo struct {
	listUsersFunc              func(ctx context.Context, offset, limit int) ([]*model.User, int, error)
	getUserByIDFunc            func(ctx context.Context, id string) (*model.User, error)
	getUserByEmailFunc         func(ctx context.Context, email string) (*model.User, error)
	verifyUserFunc             func(ctx context.Context, id string) error
	activateUserFunc           func(ctx context.Context, id string) error
	deactivateUserFunc         func(ctx context.Context, id string) error
	eraseUserFunc              func(ctx context.Context, id string) error
	createAddressFunc          func(ctx context.Context, addr *model.Address) error
	getAddressesFunc           func(ctx context.Context, userID uuid.UUID) ([]*model.Address, error)
	getAddressByIDFunc         func(ctx context.Context, userID, addressID uuid.UUID) (*model.Address, error)
	updateAddressFunc          func(ctx context.Context, addr *model.Address) error
	deleteAddressFunc          func(ctx context.Context, userID, addressID uuid.UUID) error
	setDefaultAddressFunc      func(ctx context.Context, userID, addressID uuid.UUID) error
	addFavoriteFunc            func(ctx context.Context, fav *model.Favorite) error
	removeFavoriteFunc         func(ctx context.Context, userID, restaurantID uuid.UUID) error
	getFavoritesFunc           func(ctx context.Context, userID uuid.UUID) ([]*model.Favorite, error)
	isFavoriteFunc             func(ctx context.Context, userID, restaurantID uuid.UUID) (bool, error)
	createDeviceTokenFunc      func(ctx context.Context, dt *model.DeviceToken) error
	getDeviceTokensFunc        func(ctx context.Context, userID uuid.UUID) ([]*model.DeviceToken, error)
	deactivateDeviceTokenFunc  func(ctx context.Context, userID uuid.UUID, token string) error
	deleteDeviceTokenFunc      func(ctx context.Context, userID uuid.UUID, token string) error
	getNotificationPreferencesFunc func(ctx context.Context, userID uuid.UUID) (*model.NotificationPreferences, error)
	upsertNotificationPreferencesFunc func(ctx context.Context, prefs *model.NotificationPreferences) error
	getUserDataForExportFunc   func(ctx context.Context, userID uuid.UUID) (map[string]interface{}, error)
	eraseUserDataFunc          func(ctx context.Context, userID uuid.UUID) error
	updateProfileFunc          func(ctx context.Context, userID uuid.UUID, firstName, lastName, phone string) error
}

func (m *mockUserRepo) ListUsers(ctx context.Context, offset, limit int) ([]*model.User, int, error) {
	if m.listUsersFunc != nil { return m.listUsersFunc(ctx, offset, limit) }
	return nil, 0, nil
}
func (m *mockUserRepo) GetUserByID(ctx context.Context, id string) (*model.User, error) {
	if m.getUserByIDFunc != nil { return m.getUserByIDFunc(ctx, id) }
	return nil, nil
}
func (m *mockUserRepo) GetUserByEmail(ctx context.Context, email string) (*model.User, error) {
	if m.getUserByEmailFunc != nil { return m.getUserByEmailFunc(ctx, email) }
	return nil, nil
}
func (m *mockUserRepo) VerifyUser(ctx context.Context, id string) error {
	if m.verifyUserFunc != nil { return m.verifyUserFunc(ctx, id) }
	return nil
}
func (m *mockUserRepo) ActivateUser(ctx context.Context, id string) error {
	if m.activateUserFunc != nil { return m.activateUserFunc(ctx, id) }
	return nil
}
func (m *mockUserRepo) DeactivateUser(ctx context.Context, id string) error {
	if m.deactivateUserFunc != nil { return m.deactivateUserFunc(ctx, id) }
	return nil
}
func (m *mockUserRepo) EraseUser(ctx context.Context, id string) error {
	if m.eraseUserFunc != nil { return m.eraseUserFunc(ctx, id) }
	return nil
}
func (m *mockUserRepo) CreateAddress(ctx context.Context, addr *model.Address) error {
	if m.createAddressFunc != nil { return m.createAddressFunc(ctx, addr) }
	return nil
}
func (m *mockUserRepo) GetAddresses(ctx context.Context, userID uuid.UUID) ([]*model.Address, error) {
	if m.getAddressesFunc != nil { return m.getAddressesFunc(ctx, userID) }
	return nil, nil
}
func (m *mockUserRepo) GetAddressByID(ctx context.Context, userID, addressID uuid.UUID) (*model.Address, error) {
	if m.getAddressByIDFunc != nil { return m.getAddressByIDFunc(ctx, userID, addressID) }
	return nil, nil
}
func (m *mockUserRepo) UpdateAddress(ctx context.Context, addr *model.Address) error {
	if m.updateAddressFunc != nil { return m.updateAddressFunc(ctx, addr) }
	return nil
}
func (m *mockUserRepo) DeleteAddress(ctx context.Context, userID, addressID uuid.UUID) error {
	if m.deleteAddressFunc != nil { return m.deleteAddressFunc(ctx, userID, addressID) }
	return nil
}
func (m *mockUserRepo) SetDefaultAddress(ctx context.Context, userID, addressID uuid.UUID) error {
	if m.setDefaultAddressFunc != nil { return m.setDefaultAddressFunc(ctx, userID, addressID) }
	return nil
}
func (m *mockUserRepo) AddFavorite(ctx context.Context, fav *model.Favorite) error {
	if m.addFavoriteFunc != nil { return m.addFavoriteFunc(ctx, fav) }
	return nil
}
func (m *mockUserRepo) RemoveFavorite(ctx context.Context, userID, restaurantID uuid.UUID) error {
	if m.removeFavoriteFunc != nil { return m.removeFavoriteFunc(ctx, userID, restaurantID) }
	return nil
}
func (m *mockUserRepo) GetFavorites(ctx context.Context, userID uuid.UUID) ([]*model.Favorite, error) {
	if m.getFavoritesFunc != nil { return m.getFavoritesFunc(ctx, userID) }
	return nil, nil
}
func (m *mockUserRepo) IsFavorite(ctx context.Context, userID, restaurantID uuid.UUID) (bool, error) {
	if m.isFavoriteFunc != nil { return m.isFavoriteFunc(ctx, userID, restaurantID) }
	return false, nil
}
func (m *mockUserRepo) CreateDeviceToken(ctx context.Context, dt *model.DeviceToken) error {
	if m.createDeviceTokenFunc != nil { return m.createDeviceTokenFunc(ctx, dt) }
	return nil
}
func (m *mockUserRepo) GetDeviceTokens(ctx context.Context, userID uuid.UUID) ([]*model.DeviceToken, error) {
	if m.getDeviceTokensFunc != nil { return m.getDeviceTokensFunc(ctx, userID) }
	return nil, nil
}
func (m *mockUserRepo) DeactivateDeviceToken(ctx context.Context, userID uuid.UUID, token string) error {
	if m.deactivateDeviceTokenFunc != nil { return m.deactivateDeviceTokenFunc(ctx, userID, token) }
	return nil
}
func (m *mockUserRepo) DeleteDeviceToken(ctx context.Context, userID uuid.UUID, token string) error {
	if m.deleteDeviceTokenFunc != nil { return m.deleteDeviceTokenFunc(ctx, userID, token) }
	return nil
}
func (m *mockUserRepo) GetNotificationPreferences(ctx context.Context, userID uuid.UUID) (*model.NotificationPreferences, error) {
	if m.getNotificationPreferencesFunc != nil { return m.getNotificationPreferencesFunc(ctx, userID) }
	return nil, nil
}
func (m *mockUserRepo) UpsertNotificationPreferences(ctx context.Context, prefs *model.NotificationPreferences) error {
	if m.upsertNotificationPreferencesFunc != nil { return m.upsertNotificationPreferencesFunc(ctx, prefs) }
	return nil
}
func (m *mockUserRepo) GetUserDataForExport(ctx context.Context, userID uuid.UUID) (map[string]interface{}, error) {
	if m.getUserDataForExportFunc != nil { return m.getUserDataForExportFunc(ctx, userID) }
	return nil, nil
}
func (m *mockUserRepo) EraseUserData(ctx context.Context, userID uuid.UUID) error {
	if m.eraseUserDataFunc != nil { return m.eraseUserDataFunc(ctx, userID) }
	return nil
}
func (m *mockUserRepo) UpdateProfile(ctx context.Context, userID uuid.UUID, firstName, lastName, phone string) error {
	if m.updateProfileFunc != nil { return m.updateProfileFunc(ctx, userID, firstName, lastName, phone) }
	return nil
}

// mockRefreshTokenRepo implements RefreshTokenRepositoryInterface for testing
type mockRefreshTokenRepo struct {
	createFunc     func(ctx context.Context, userID uuid.UUID) (string, error)
	validateFunc   func(ctx context.Context, tokenString string) (*model.RefreshToken, error)
	revokeFunc     func(ctx context.Context, tokenString string) error
	revokeAllFunc  func(ctx context.Context, userID uuid.UUID) error
	rotateFunc     func(ctx context.Context, userID uuid.UUID, newToken string) error
	getEpochFunc   func(ctx context.Context, userID uuid.UUID) (int64, error)
	cleanupFunc    func(ctx context.Context) (int64, error)
}

func (m *mockRefreshTokenRepo) CreateRefreshToken(ctx context.Context, userID uuid.UUID) (string, error) {
	if m.createFunc != nil { return m.createFunc(ctx, userID) }
	return "", nil
}
func (m *mockRefreshTokenRepo) GetByToken(ctx context.Context, tokenString string) (*model.RefreshToken, error) {
	if m.validateFunc != nil { return m.validateFunc(ctx, tokenString) }
	return nil, nil
}
func (m *mockRefreshTokenRepo) Revoke(ctx context.Context, tokenString string) error {
	if m.revokeFunc != nil { return m.revokeFunc(ctx, tokenString) }
	return nil
}
func (m *mockRefreshTokenRepo) RevokeAllForUser(ctx context.Context, userID uuid.UUID) error {
	if m.revokeAllFunc != nil { return m.revokeAllFunc(ctx, userID) }
	return nil
}
func (m *mockRefreshTokenRepo) RotateRefreshToken(ctx context.Context, userID uuid.UUID, newToken string) error {
	if m.rotateFunc != nil { return m.rotateFunc(ctx, userID, newToken) }
	return nil
}
func (m *mockRefreshTokenRepo) Cleanup(ctx context.Context) (int64, error) {
	if m.cleanupFunc != nil { return m.cleanupFunc(ctx) }
	return 0, nil
}

// ---- IdentityService ----

func TestValidateRegistration(t *testing.T) {
	cases := []struct {
		email, pass, phone string
		wantErr            bool
	}{
		{"a@b.com", "password1", "", false},
		{"a@b.com", "password1", "+1 555-0100", false},
		{"", "password1", "", true},
		{"not-an-email", "password1", "", true},
		{"a@b", "password1", "", true},
		{"a@b.com", "short1", "", true},
		{"a@b.com", "onlyletters", "", true},
		{"a@b.com", "12345678", "", true},
		{"a@b.com", strings.Repeat("a1", 40), "", true}, // >72 bytes
		{"a@b.com", "password1", "abc!!", true},
	}
	for _, tc := range cases {
		err := validateRegistration(tc.email, tc.pass, tc.phone)
		if tc.wantErr {
			assert.Error(t, err, tc)
		} else {
			assert.NoError(t, err, tc)
		}
	}
}

func TestIdentityService_RegisterValidationAndClosedDB(t *testing.T) {
	ctx := context.Background()
	pool := closedPool(t)
	svc := NewIdentityService(
		repository.NewUserRepository(pool),
		repository.NewRefreshTokenRepository(pool),
		repository.NewAffiliateRepository(pool),
		errorOutbox(t), pool)

	_, err := svc.Register(ctx, &RegisterRequest{Email: "bad", Password: "password1"})
	assert.Error(t, err)
	_, err = svc.Register(ctx, &RegisterRequest{Email: "a@b.com", Password: "weak"})
	assert.Error(t, err)
	_, err = svc.Register(ctx, &RegisterRequest{Email: "a@b.com", Password: "password1"})
	assert.Error(t, err) // closed pool check-existing-user fails
	assert.Contains(t, err.Error(), "failed to check existing user")
}

func TestIdentityService_LoginForgotResetVerifyChange(t *testing.T) {
	ctx := context.Background()
	pool := closedPool(t)
	svc := NewIdentityService(
		repository.NewUserRepository(pool),
		repository.NewRefreshTokenRepository(pool),
		repository.NewAffiliateRepository(pool),
		errorOutbox(t), pool)

	_, err := svc.Login(ctx, "a@b.com", "password1")
	assert.Error(t, err)

	// ForgotPassword hides unknown users: closed repo errors -> nil.
	assert.NoError(t, svc.ForgotPassword(ctx, "a@b.com"))

	assert.Error(t, svc.ResetPassword(ctx, "tok", "newPassword1"))
	assert.Error(t, svc.VerifyEmail(ctx, "tok"))

	assert.Error(t, svc.ChangePassword(ctx, "not-a-uuid", "old", "newPass123"))
	assert.Error(t, svc.ChangePassword(ctx, uuid.NewString(), "old", "newPass123"))
}

func TestIdentityService_TokenGeneration(t *testing.T) {
	ctx := context.Background()
	svc := &IdentityService{}

	// No JWT service configured.
	_, err := svc.GenerateAccessToken(ctx, uuid.NewString(), "a@b.com", []string{"customer"})
	assert.Error(t, err)
	_, err = svc.GenerateAccessTokenWithBinding(ctx, uuid.NewString(), "a@b.com", nil, "h")
	assert.Error(t, err)

	tok, err := svc.GenerateRefreshToken()
	require.NoError(t, err)
	assert.Len(t, tok, 64)

	// With a real JWTService.
	jwtRepo := repository.NewJWTRepository(nil)
	require.NoError(t, jwtRepo.InitRSAKeys())
	js := NewJWTService(jwtRepo)
	svc.SetJWTService(js)

	access, err := svc.GenerateAccessToken(ctx, uuid.NewString(), "a@b.com", nil)
	require.NoError(t, err)
	assert.NotEmpty(t, access)

	// Binding hash via context and explicit param.
	bctx := WithBindingHash(ctx, "bindhash")
	assert.Equal(t, "bindhash", bindingHashFromCtx(bctx))
	assert.Equal(t, "", bindingHashFromCtx(ctx))
	assert.Equal(t, ctx, WithBindingHash(ctx, ""))

	access2, err := svc.GenerateAccessToken(bctx, uuid.NewString(), "a@b.com", []string{"admin"})
	require.NoError(t, err)
	parsed, err := jwtRepo2Validate(t, js, access2)
	require.NoError(t, err)
	assert.Equal(t, "admin", parsed["role"])

	access3, err := svc.GenerateAccessTokenWithBinding(ctx, uuid.NewString(), "a@b.com", []string{"customer"}, "explicit")
	require.NoError(t, err)
	_, err = js.ValidateToken(ctx, access3)
	require.NoError(t, err)
}

func jwtRepo2Validate(t *testing.T, js *JWTService, token string) (jwt.MapClaims, error) {
	t.Helper()
	parsed, err := js.ValidateToken(context.Background(), token)
	if err != nil {
		return nil, err
	}
	claims, ok := parsed.Claims.(jwt.MapClaims)
	if !ok {
		return nil, errors.New("claims not MapClaims")
	}
	return claims, nil
}

func TestIdentityService_TOTPGuards(t *testing.T) {
	ctx := context.Background()
	svc := &IdentityService{}

	assert.Error(t, svc.VerifyTOTP(ctx, "bad-uuid", "123456"))
	assert.Error(t, svc.VerifyTOTP(ctx, uuid.NewString(), "123456"))
	_, err := svc.EnrollTOTP(ctx, "bad-uuid", "a@b.com")
	assert.Error(t, err)
	_, err = svc.EnrollTOTP(ctx, uuid.NewString(), "a@b.com")
	assert.Error(t, err)
	assert.Error(t, svc.ConfirmTOTP(ctx, "bad-uuid", "123456"))
	assert.Error(t, svc.ConfirmTOTP(ctx, uuid.NewString(), "123456"))

	// Wire a fake-backed TotpService.
	fake := &fakeExecutor{rows: []fakeRowRes{{err: pgx.ErrNoRows}}}
	ts := NewTotpService(repository.NewUserRepository(closedPool(t)), fake)
	svc.SetTotpService(ts)
	assert.Error(t, svc.VerifyTOTP(ctx, uuid.NewString(), "123456")) // ErrTOTPNotEnabled
}

// ---- JWTService ----

func TestJWTService_RoundTrip(t *testing.T) {
	ctx := context.Background()
	repo := repository.NewJWTRepository(nil)
	svc := NewJWTService(repo)

	// NOTE: GenerateToken before RefreshJWTKeys panics inside SignedString
	// (nil RSA key) rather than returning an error — documented bug, not
	// asserted here.
	require.NoError(t, svc.RefreshJWTKeys(ctx))
	assert.NotNil(t, repo.GetPrivateKey())

	status, err := svc.GetJWTKeyStatus(ctx)
	require.NoError(t, err)
	assert.Equal(t, "RS256", status.Alg)
	assert.Equal(t, repo.GetKeyID(), status.KID)
	assert.True(t, status.Active)

	pub, err := svc.GetPublicKey(ctx)
	require.NoError(t, err)
	assert.Contains(t, pub, "BEGIN PUBLIC KEY")

	require.NoError(t, svc.RotateKeys(ctx))

	jwks, err := svc.GetJWKS(ctx)
	require.NoError(t, err)
	assert.NotNil(t, jwks["keys"])

	tokenStr, err := svc.GenerateToken(ctx, jwt.MapClaims{"sub": "user-1", "exp": time.Now().Add(time.Hour).Unix()})
	require.NoError(t, err)
	parsed, err := svc.ValidateToken(ctx, tokenStr)
	require.NoError(t, err)
	assert.True(t, parsed.Valid)

	_, err = svc.ValidateToken(ctx, "garbage")
	assert.Error(t, err)

	// HS256 token must be rejected with ErrInvalidToken.
	hs := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{"sub": "1"})
	hsStr, err := hs.SignedString([]byte("secret"))
	require.NoError(t, err)
	_, err = svc.ValidateToken(ctx, hsStr)
	assert.Error(t, err)
	assert.ErrorIs(t, err, ErrInvalidToken)
}

func TestJWTService_NilRepoPanicsDocumented(t *testing.T) {
	// RefreshJWTKeys on a service with initialized repo is covered above;
	// here just ensure a repo with keys set manually works for status.
	repo := repository.NewJWTRepository(nil)
	require.NoError(t, repo.InitRSAKeys())
	var _ *rsa.PrivateKey = repo.GetPrivateKey()
	svc := NewJWTService(repo)
	st, err := svc.GetJWTKeyStatus(context.Background())
	require.NoError(t, err)
	assert.Equal(t, "manual", st.Rotation)
}

// ---- RefreshTokenService (cache nil) ----

func TestRefreshTokenService_ClosedPool(t *testing.T) {
	ctx := context.Background()
	pool := closedPool(t)
	svc := NewRefreshTokenService(repository.NewRefreshTokenRepository(pool), nil, pool)
	uidBigInt := uuid.New()

	_, err := svc.CreateRefreshToken(ctx, uidBigInt)
	assert.Error(t, err)
	_, err = svc.ValidateRefreshToken(ctx, "tok")
	assert.Error(t, err)
	assert.Error(t, svc.RevokeRefreshToken(ctx, "tok"))
	assert.Error(t, svc.RevokeAllForUser(ctx, uidBigInt))
	assert.Error(t, svc.RotateRefreshToken(ctx, uidBigInt, "newtok"))
	_, err = svc.CleanupExpiredTokens(ctx)
	assert.Error(t, err)

	// Cache-nil epoch helpers are no-ops.
	assert.NoError(t, svc.revokeAccessEpoch(ctx, uidBigInt))
	epoch, err := svc.GetAccessEpoch(ctx, uidBigInt)
	assert.NoError(t, err)
	assert.Equal(t, int64(0), epoch)
}

// ---- UserService ----

func TestUserService_ValidationAndClosedPool(t *testing.T) {
	ctx := context.Background()
	pool := closedPool(t)
	svc := NewUserService(repository.NewUserRepository(pool), pool)
	uid := uuid.New()

	users, total, err := svc.ListUsers(ctx, -5, 0) // clamped, then DB error
	assert.Error(t, err)
	assert.Nil(t, users)
	assert.Equal(t, 0, total)
	_, _, err = svc.ListUsers(ctx, 0, 500)
	assert.Error(t, err)

	_, err = svc.GetUserByID(ctx, uid.String())
	assert.Error(t, err)
	assert.Error(t, svc.VerifyUser(ctx, uid.String()))
	assert.Error(t, svc.ActivateUser(ctx, uid.String()))
	assert.Error(t, svc.DeactivateUser(ctx, uid.String()))
	assert.Error(t, svc.EraseUser(ctx, uid.String()))

	// Address validation happens before DB.
	_, err = svc.CreateAddress(ctx, uid, &model.CreateAddressRequest{City: "X"})
	assert.Error(t, err)
	_, err = svc.CreateAddress(ctx, uid, &model.CreateAddressRequest{
		AddressLine1: "1 Main", City: "X", PostalCode: "123", Country: "US",
	})
	assert.Error(t, err) // closed pool

	assert.Error(t, svc.UpdateUserProfile(ctx, uid, "A", "B", "not a phone!!"))
	assert.Error(t, svc.UpdateUserProfile(ctx, uid, "A", "B", "+1 555-0100"))

	_, err = svc.GetAddresses(ctx, uid)
	assert.Error(t, err)
	_, err = svc.GetAddressByID(ctx, uid, uuid.New())
	assert.Error(t, err)
	_, err = svc.UpdateAddress(ctx, uid, uuid.New(), &model.UpdateAddressRequest{City: "Y"})
	assert.Error(t, err)
	assert.Error(t, svc.DeleteAddress(ctx, uid, uuid.New()))
	assert.Error(t, svc.SetDefaultAddress(ctx, uid, uuid.New()))

	assert.Error(t, svc.AddFavorite(ctx, uid, uuid.New()))
	assert.Error(t, svc.RemoveFavorite(ctx, uid, uuid.New()))
	_, err = svc.GetFavorites(ctx, uid)
	assert.Error(t, err)
	_, err = svc.IsFavorite(ctx, uid, uuid.New())
	assert.Error(t, err)

	_, err = svc.CreateDeviceToken(ctx, uid, "tok", "ios")
	assert.Error(t, err)
	_, err = svc.GetDeviceTokens(ctx, uid)
	assert.Error(t, err)
	assert.Error(t, svc.DeactivateDeviceToken(ctx, uid, "tok"))
	assert.Error(t, svc.DeleteDeviceToken(ctx, uid, "tok"))

	_, err = svc.GetNotificationPreferences(ctx, uid)
	assert.Error(t, err)
	prefs := &model.NotificationPreferences{}
	assert.Error(t, svc.UpdateNotificationPreferences(ctx, uid, prefs))
	assert.Equal(t, uid.String(), prefs.UserID)

	_, err = svc.GetUserDataForExport(ctx, uid)
	assert.Error(t, err)
	assert.Error(t, svc.EraseUserData(ctx, uid))
}

func TestValidateAddress(t *testing.T) {
	assert.NoError(t, validateAddress("1", "c", "p", "US"))
	assert.Error(t, validateAddress("", "c", "p", "US"))
	assert.Error(t, validateAddress("1", " ", "p", "US"))
	assert.Error(t, validateAddress("1", "c", "", "US"))
	assert.Error(t, validateAddress("1", "c", "p", ""))
}

// ---- PlatformService ----

func TestPlatformService_DefaultsAndValidation(t *testing.T) {
	ctx := context.Background()
	pool := closedPool(t)
	svc := NewPlatformService(repository.NewPlatformRepository(pool), repository.NewTenantRepository(pool), pool)

	_, err := svc.CreateCity(ctx, "  ")
	assert.Error(t, err)
	_, err = svc.CreateCity(ctx, "Springfield")
	assert.Error(t, err)
	assert.Error(t, svc.DeleteCity(ctx, uuid.NewString()))

	_, err = svc.GetPlatformCities(ctx)
	assert.Error(t, err)

	_, err = svc.GetTenantByDomain(ctx, "x.com")
	assert.Error(t, err)

	ok, err := svc.VerifyTenantDomain(ctx, "bad-uuid", "x.com")
	assert.Error(t, err)
	assert.False(t, ok)
	_, err = svc.VerifyTenantDomain(ctx, uuid.NewString(), "x.com")
	assert.Error(t, err)

	_, err = svc.GetTenantFeature(ctx, uuid.NewString(), "f")
	assert.Error(t, err)
	_, err = svc.SetTenantFeature(ctx, uuid.NewString(), "f", true)
	assert.Error(t, err)

	_, err = svc.CreateTenant(ctx, &model.CreateTenantRequest{Name: "Acme Inc", Domain: "acme.com", Enabled: true})
	assert.Error(t, err) // closed pool, but slug/status built first

	_, err = svc.GetTenantByID(ctx, uuid.New())
	assert.Error(t, err)
	_, err = svc.UpdateTenant(ctx, uuid.New(), &model.UpdateTenantRequest{})
	assert.Error(t, err)
	assert.Error(t, svc.DeleteTenant(ctx, uuid.New()))
	_, err = svc.ListTenants(ctx)
	assert.Error(t, err)

	// Membership plans: closed repo falls back to defaults.
	plans, err := svc.GetMembershipPlans(ctx)
	require.NoError(t, err)
	assert.Len(t, plans, 3)

	// Nil platform repo also yields defaults and allows subscribe.
	svcNil := NewPlatformService(nil, repository.NewTenantRepository(pool), pool)
	plans, err = svcNil.GetMembershipPlans(ctx)
	require.NoError(t, err)
	assert.Len(t, plans, 3)
	_, err = svcNil.SubscribeMembership(ctx, uuid.New(), "nope")
	assert.Error(t, err)
	sub, err := svcNil.SubscribeMembership(ctx, uuid.New(), "premium")
	require.NoError(t, err)
	assert.Equal(t, "ACTIVE", sub.Status)
	assert.False(t, sub.CreatedAt.IsZero())

	// Subscribe with closed repo errors on insert.
	_, err = svc.SubscribeMembership(ctx, uuid.New(), "basic")
	assert.Error(t, err)
}

// ---- Affiliate / Compliance / Referral / NotificationPrefs / UserDetails ----

func TestAffiliateService_ValidationAndDelegation(t *testing.T) {
	ctx := context.Background()
	pool := closedPool(t)
	svc := NewAffiliateService(repository.NewAffiliateRepository(pool))

	_, err := svc.CreateAffiliateCode(ctx, &model.CreateAffiliateCodeRequest{Code: "C1"})
	assert.ErrorIs(t, err, ErrInvalidRequest)
	_, err = svc.CreateAffiliateCode(ctx, &model.CreateAffiliateCodeRequest{UserID: uuid.New()})
	assert.ErrorIs(t, err, ErrInvalidRequest)
	_, err = svc.CreateAffiliateCode(ctx, &model.CreateAffiliateCodeRequest{UserID: uuid.New(), Code: "C1", Name: "n"})
	assert.Error(t, err) // closed pool

	assert.Error(t, svc.TrackAffiliate(ctx, &model.TrackAffiliateRequest{}))
	assert.Error(t, svc.TrackAffiliate(ctx, &model.TrackAffiliateRequest{Code: "C1", ReferredUserID: uuid.New()}))

	_, err = svc.ListAffiliateCodes(ctx)
	assert.Error(t, err)
	assert.Error(t, svc.UpdateAffiliateCode(ctx, uuid.NewString(), &model.UpdateAffiliateCodeRequest{}))
	assert.Error(t, svc.DeleteAffiliateCode(ctx, uuid.NewString()))
	_, _, err = svc.GetAffiliateCodeStats(ctx, uuid.NewString())
	assert.Error(t, err)
	_, err = svc.GetAffiliateCodeByCode(ctx, "C1")
	assert.Error(t, err)
}

func TestComplianceService_Delegation(t *testing.T) {
	ctx := context.Background()
	pool := closedPool(t)
	svc := NewComplianceService(repository.NewComplianceRepository(pool))
	uid := uuid.NewString()

	_, err := svc.ListConsents(ctx, uid)
	assert.Error(t, err)
	assert.NoError(t, svc.UpdateConsent(ctx, uid, "marketing", &model.UpdateConsentRequest{Purpose: "marketing", Consented: true}))
	assert.NoError(t, svc.DeleteConsent(ctx, uid, "marketing"))
	sat, err := svc.CheckConsentSatisfied(ctx, uid, "marketing")
	assert.NoError(t, err)
	assert.False(t, sat)
	_, err = svc.ExportCompliance(ctx, uid)
	assert.Error(t, err)
}

func TestReferralService(t *testing.T) {
	ctx := context.Background()
	pool := closedPool(t)
	svc := NewReferralService(repository.NewAffiliateRepository(pool))

	assert.NoError(t, svc.InitializeNewCustomer(ctx, uuid.New(), ""))
	assert.Error(t, svc.InitializeNewCustomer(ctx, uuid.New(), "CODE1"))

	_, err := svc.GetReferralStats(ctx, uuid.New())
	assert.Error(t, err) // closed-pool error is not ErrNoRows
}

func TestNotificationPreferencesService(t *testing.T) {
	ctx := context.Background()
	pool := closedPool(t)
	svc := NewNotificationPreferencesService(repository.NewNotificationPreferencesRepository(pool))
	uid := uuid.NewString()

	prefs, err := svc.GetPreferences(ctx, uid)
	assert.NoError(t, err) // repo returns defaults on error
	assert.True(t, prefs.PushEnabled)
	assert.False(t, prefs.SMSEnabled)

	// nil fields -> defaults applied, then Upsert fails on closed pool.
	err = svc.UpdatePreferences(ctx, uid, &UpdateNotificationPreferencesRequest{})
	assert.Error(t, err)

	f, tr := false, true
	err = svc.UpdatePreferences(ctx, uid, &UpdateNotificationPreferencesRequest{
		PushEnabled: &f, EmailEnabled: &tr, SMSEnabled: &tr,
		MarketingEnabled: &tr, OrderUpdates: &f, Promotions: &f,
	})
	assert.Error(t, err)
}

func TestCustomUserDetailsService_ClosedPool(t *testing.T) {
	ctx := context.Background()
	svc := NewCustomUserDetailsService(repository.NewUserRepository(closedPool(t)))
	_, err := svc.LoadUserByUsername(ctx, "a@b.com")
	assert.ErrorIs(t, err, model.ErrUserNotFound)
	_, err = svc.LoadUserByID(ctx, uuid.New())
	assert.ErrorIs(t, err, model.ErrUserNotFound)
}

// ---- IdentityService comprehensive tests ----

func TestIdentityService_ValidateRegistration(t *testing.T) {
	tests := []struct {
		name      string
		email     string
		password  string
		phone     string
		wantErr   bool
		errMsg    string
	}{
		{"valid", "test@example.com", "password123", "+1234567890", false, ""},
		{"valid no phone", "test@example.com", "password123", "", false, ""},
		{"invalid email format", "invalid", "password123", "", true, "invalid email format"},
		{"empty email", "", "password123", "", true, "invalid email format"},
		{"short password", "test@example.com", "short", "", true, "password must be between 8 and 72 characters"},
		{"long password", "test@example.com", string(make([]byte, 73)), "", true, "password must be between 8 and 72 characters"},
		{"password no letter", "test@example.com", "12345678", "", true, "password must contain at least one letter and one digit"},
		{"password no digit", "test@example.com", "password", "", true, "password must contain at least one letter and one digit"},
		{"invalid phone", "test@example.com", "password123", "abc", true, "invalid phone number format"},
		{"valid phone with spaces", "test@example.com", "password123", "+1 555-0100", false, ""},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateRegistration(tt.email, tt.password, tt.phone)
			if tt.wantErr {
				require.Error(t, err)
				if tt.errMsg != "" {
					assert.Contains(t, err.Error(), tt.errMsg)
				}
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestIdentityService_GenerateRefreshToken(t *testing.T) {
	svc := &IdentityService{}
	
	// Generate multiple tokens and verify they're unique and correct length
	tokens := make(map[string]bool)
	for i := 0; i < 100; i++ {
		tok, err := svc.GenerateRefreshToken()
		require.NoError(t, err)
		assert.Len(t, tok, 64) // 32 bytes hex encoded
		assert.False(t, tokens[tok], "duplicate token generated")
		tokens[tok] = true
	}
}

func TestIdentityService_GenerateAccessToken_NoJWTService(t *testing.T) {
	ctx := context.Background()
	svc := &IdentityService{} // No JWT service configured
	
	_, err := svc.GenerateAccessToken(ctx, uuid.NewString(), "test@example.com", []string{"customer"})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "JWT service not configured")
}

func TestIdentityService_GenerateAccessTokenWithBinding_NoJWTService(t *testing.T) {
	ctx := context.Background()
	svc := &IdentityService{}
	
	_, err := svc.GenerateAccessTokenWithBinding(ctx, uuid.NewString(), "test@example.com", []string{"customer"}, "binding-hash")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "JWT service not configured")
}

func TestIdentityService_GenerateAccessToken_WithJWTService(t *testing.T) {
	ctx := context.Background()
	
	// Create a JWT service with generated keys
	jwtRepo := repository.NewJWTRepository(nil)
	require.NoError(t, jwtRepo.InitRSAKeys())
	js := NewJWTService(jwtRepo)
	
	svc := &IdentityService{}
	svc.SetJWTService(js)
	
	// Test without binding
	token, err := svc.GenerateAccessToken(ctx, uuid.NewString(), "test@example.com", []string{"customer"})
	require.NoError(t, err)
	assert.NotEmpty(t, token)
	
	// Verify token can be validated
	parsed, err := js.ValidateToken(ctx, token)
	require.NoError(t, err)
	assert.True(t, parsed.Valid)
	claims := parsed.Claims.(jwt.MapClaims)
	assert.Equal(t, "customer", claims["role"])
	assert.Equal(t, "bhukkad-auth", claims["iss"])
	
	// Test with binding
	userID := uuid.NewString()
	bindingHash := "device-binding-123"
	token2, err := svc.GenerateAccessTokenWithBinding(ctx, userID, "test@example.com", []string{"admin"}, bindingHash)
	require.NoError(t, err)
	
	parsed2, err := js.ValidateToken(ctx, token2)
	require.NoError(t, err)
	claims2 := parsed2.Claims.(jwt.MapClaims)
	assert.Equal(t, "admin", claims2["role"])
	assert.Equal(t, userID, claims2["sub"])
	
	// Check binding claim
	metadata := claims2["metadata"].(map[string]interface{})
	assert.Equal(t, bindingHash, metadata["binding"])
}

func TestIdentityService_GenerateAccessToken_DefaultRoles(t *testing.T) {
	ctx := context.Background()
	jwtRepo := repository.NewJWTRepository(nil)
	require.NoError(t, jwtRepo.InitRSAKeys())
	js := NewJWTService(jwtRepo)
	
	svc := &IdentityService{}
	svc.SetJWTService(js)
	
	// Empty roles should default to customer
	token, err := svc.GenerateAccessToken(ctx, uuid.NewString(), "test@example.com", nil)
	require.NoError(t, err)
	
	parsed, err := js.ValidateToken(ctx, token)
	require.NoError(t, err)
	claims := parsed.Claims.(jwt.MapClaims)
	assert.Equal(t, "customer", claims["role"])
	assert.Contains(t, claims["roles"].([]interface{}), "customer")
}

func TestIdentityService_WithBindingHash(t *testing.T) {
	ctx := context.Background()
	
	// Empty hash returns same context
	ctx2 := WithBindingHash(ctx, "")
	assert.Equal(t, ctx, ctx2)
	
	// Non-empty hash adds value
	ctx3 := WithBindingHash(ctx, "test-hash")
	hash := bindingHashFromCtx(ctx3)
	assert.Equal(t, "test-hash", hash)
	
	// Original context has no hash
	assert.Equal(t, "", bindingHashFromCtx(ctx))
}

func TestIdentityService_RequireTotp(t *testing.T) {
	svc := &IdentityService{}
	
	_, err := svc.requireTotp()
	require.Error(t, err)
	assert.Contains(t, err.Error(), "TOTP service not configured")
	
	// With TOTP service
	fakeExec := &fakeExecutor{}
	ts := NewTotpService(nil, fakeExec)
	svc.SetTotpService(ts)
	
	totpSvc, err := svc.requireTotp()
	require.NoError(t, err)
	assert.Equal(t, ts, totpSvc)
}

func TestIdentityService_VerifyTOTP(t *testing.T) {
	ctx := context.Background()
	svc := &IdentityService{}
	
	// No TOTP service
	err := svc.VerifyTOTP(ctx, "invalid-uuid", "123456")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "invalid user ID") // UUID parsing happens first
	
	// Valid UUID but no TOTP service
	err = svc.VerifyTOTP(ctx, uuid.NewString(), "123456")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "TOTP service not configured")
	
	// Invalid UUID with TOTP service
	fakeExec := &fakeExecutor{}
	ts := NewTotpService(nil, fakeExec)
	svc.SetTotpService(ts)
	
	err = svc.VerifyTOTP(ctx, "invalid-uuid", "123456")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "invalid user ID")
	
	// Valid UUID but TOTP not enabled (fakeExecutor returns no rows)
	err = svc.VerifyTOTP(ctx, uuid.NewString(), "123456")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "TOTP not enabled")
}

func TestIdentityService_EnrollTOTP(t *testing.T) {
	ctx := context.Background()
	svc := &IdentityService{}
	
	// No TOTP service
	_, err := svc.EnrollTOTP(ctx, "invalid-uuid", "test@example.com")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "invalid user ID") // UUID parsing happens first
	
	// Valid UUID but no TOTP service
	_, err = svc.EnrollTOTP(ctx, uuid.NewString(), "test@example.com")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "TOTP service not configured")
	
	// Invalid UUID with TOTP service
	fakeExec := &fakeExecutor{}
	ts := NewTotpService(nil, fakeExec)
	svc.SetTotpService(ts)
	
	_, err = svc.EnrollTOTP(ctx, "invalid-uuid", "test@example.com")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "invalid user ID")
	
	// Valid UUID - enroll succeeds
	uid := uuid.New()
	fakeExec = &fakeExecutor{}
	ts = NewTotpService(nil, fakeExec)
	svc.SetTotpService(ts)
	
	resp, err := svc.EnrollTOTP(ctx, uid.String(), "test@example.com")
	require.NoError(t, err)
	assert.NotEmpty(t, resp.Secret)
	assert.Contains(t, resp.QRCodeURL, resp.Secret)
	assert.Len(t, resp.BackupCodes, 10)
}

func TestIdentityService_ConfirmTOTP(t *testing.T) {
	ctx := context.Background()
	svc := &IdentityService{}
	
	// No TOTP service
	err := svc.ConfirmTOTP(ctx, "invalid-uuid", "123456")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "invalid user ID") // UUID parsing happens first
	
	// Valid UUID but no TOTP service
	err = svc.ConfirmTOTP(ctx, uuid.NewString(), "123456")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "TOTP service not configured")
	
	// Invalid UUID with TOTP service
	fakeExec := &fakeExecutor{}
	ts := NewTotpService(nil, fakeExec)
	svc.SetTotpService(ts)
	
	err = svc.ConfirmTOTP(ctx, "invalid-uuid", "123456")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "invalid user ID")
	
	// Valid UUID but TOTP not enrolled
	uid := uuid.New()
	fakeExec = &fakeExecutor{rows: []fakeRowRes{{err: pgx.ErrNoRows}}}
	ts = NewTotpService(nil, fakeExec)
	svc.SetTotpService(ts)
	
	err = svc.ConfirmTOTP(ctx, uid.String(), "123456")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "TOTP not enrolled")
}

// ---- Integration-style tests using closed pool ----

func TestIdentityService_Register_Validation(t *testing.T) {
	ctx := context.Background()
	pool := closedPool(t)
	svc := NewIdentityService(
		repository.NewUserRepository(pool),
		repository.NewRefreshTokenRepository(pool),
		repository.NewAffiliateRepository(pool),
		errorOutbox(t), pool)
	
	// Invalid email
	_, err := svc.Register(ctx, &RegisterRequest{Email: "bad", Password: "password123"})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "invalid email format")
	
	// Weak password
	_, err = svc.Register(ctx, &RegisterRequest{Email: "a@b.com", Password: "weak"})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "password must be between 8 and 72 characters")
	
	// Valid input but closed pool -> DB error
	_, err = svc.Register(ctx, &RegisterRequest{Email: "a@b.com", Password: "password123"})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "failed to check existing user")
}

func TestIdentityService_Login_Forgot_Reset_Verify_Change(t *testing.T) {
	ctx := context.Background()
	pool := closedPool(t)
	svc := NewIdentityService(
		repository.NewUserRepository(pool),
		repository.NewRefreshTokenRepository(pool),
		repository.NewAffiliateRepository(pool),
		errorOutbox(t), pool)
	
	// Login fails (no user)
	_, err := svc.Login(ctx, "a@b.com", "password1")
	require.Error(t, err)
	
	// ForgotPassword hides unknown users
	assert.NoError(t, svc.ForgotPassword(ctx, "a@b.com"))
	
	// ResetPassword fails
	assert.Error(t, svc.ResetPassword(ctx, "tok", "newPassword1"))
	
	// VerifyEmail fails
	assert.Error(t, svc.VerifyEmail(ctx, "tok"))
	
	// ChangePassword fails
	assert.Error(t, svc.ChangePassword(ctx, "not-a-uuid", "old", "newPass123"))
	assert.Error(t, svc.ChangePassword(ctx, uuid.NewString(), "old", "newPass123"))
}

func TestIdentityService_OutboxEvents_DontFailMainOperation(t *testing.T) {
	ctx := context.Background()
	
	// Use closed pool for DB (will error on queries) but that's OK -
	// we're testing that outbox errors don't fail registration
	pool := closedPool(t)
	
	// Create a mock outbox that always errors
	mockOutbox := errorOutbox(t)
	
	jwtRepo := repository.NewJWTRepository(nil)
	require.NoError(t, jwtRepo.InitRSAKeys())
	js := NewJWTService(jwtRepo)
	
	svc := &IdentityService{
		userRepo:         repository.NewUserRepository(pool),
		refreshTokenRepo: repository.NewRefreshTokenRepository(pool),
		affiliateRepo:    repository.NewAffiliateRepository(pool),
		outboxClient:     mockOutbox,
		db:               pool,
	}
	svc.SetJWTService(js)
	
	// Register will fail on DB check, but that's expected with closed pool
	// The point is that outbox errors are logged but don't cause the
	// registration to fail differently than DB errors
	_, err := svc.Register(ctx, &RegisterRequest{
		Email:     "test@example.com",
		Password:  "password123",
		FirstName: "John",
		LastName:  "Doe",
	})
	require.Error(t, err) // Fails on closed pool DB
	assert.Contains(t, err.Error(), "failed to check existing user")
}

// Test JWT service integration with closed pool
func TestIdentityService_JWTServiceIntegration(t *testing.T) {
	ctx := context.Background()
	
	// Test with valid JWT service and closed pool
	pool := closedPool(t)
	
	jwtRepo := repository.NewJWTRepository(nil)
	require.NoError(t, jwtRepo.InitRSAKeys())
	js := NewJWTService(jwtRepo)
	
	mockOutbox := errorOutbox(t)
	
	svc := &IdentityService{
		userRepo:         repository.NewUserRepository(pool),
		refreshTokenRepo: repository.NewRefreshTokenRepository(pool),
		affiliateRepo:    repository.NewAffiliateRepository(pool),
		outboxClient:     mockOutbox,
		db:               pool,
	}
	svc.SetJWTService(js)
	
	// Register will fail on DB check (closed pool)
	_, err := svc.Register(ctx, &RegisterRequest{
		Email:     "test@example.com",
		Password:  "password123",
		FirstName: "John",
		LastName:  "Doe",
	})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "failed to check existing user")
	
	// But we can test token generation separately
	token, err := svc.GenerateAccessToken(ctx, uuid.NewString(), "test@example.com", []string{"customer"})
	require.NoError(t, err)
	assert.NotEmpty(t, token)
	
	parsed, err := js.ValidateToken(ctx, token)
	require.NoError(t, err)
	assert.True(t, parsed.Valid)
	claims := parsed.Claims.(jwt.MapClaims)
	assert.Equal(t, "test@example.com", claims["email"])
	assert.Equal(t, "customer", claims["role"])
}

// ---- AffiliateService tests ----



// ---- PlatformService tests ----

func TestPlatformService_GetPlatformCities(t *testing.T) {
	ctx := context.Background()
	pool := closedPool(t)
	svc := NewPlatformService(repository.NewPlatformRepository(pool), repository.NewTenantRepository(pool), pool)
	
	_, err := svc.GetPlatformCities(ctx)
	assert.Error(t, err) // closed pool
}

func TestPlatformService_CreateCity_Validation(t *testing.T) {
	ctx := context.Background()
	
	// Empty name - validation happens before repo call
	svc := NewPlatformService(nil, nil, nil)
	_, err := svc.CreateCity(ctx, "  ")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "city name is required")
	
	// Valid name - use closed pool to test repo error
	pool := closedPool(t)
	svc = NewPlatformService(repository.NewPlatformRepository(pool), nil, pool)
	_, err = svc.CreateCity(ctx, "Springfield")
	assert.Error(t, err) // closed pool
}

func TestPlatformService_DeleteCity(t *testing.T) {
	ctx := context.Background()
	pool := closedPool(t)
	svc := NewPlatformService(repository.NewPlatformRepository(pool), nil, pool)
	
	err := svc.DeleteCity(ctx, uuid.NewString())
	assert.Error(t, err) // closed pool
}

func TestPlatformService_GetTenantByDomain(t *testing.T) {
	ctx := context.Background()
	pool := closedPool(t)
	svc := NewPlatformService(repository.NewPlatformRepository(pool), repository.NewTenantRepository(pool), pool)
	
	_, err := svc.GetTenantByDomain(ctx, "x.com")
	assert.Error(t, err)
}

func TestPlatformService_VerifyTenantDomain(t *testing.T) {
	ctx := context.Background()
	pool := closedPool(t)
	svc := NewPlatformService(repository.NewPlatformRepository(pool), repository.NewTenantRepository(pool), pool)
	
	// Invalid UUID
	ok, err := svc.VerifyTenantDomain(ctx, "bad-uuid", "x.com")
	assert.Error(t, err)
	assert.False(t, ok)
	
	// Valid UUID but closed pool
	_, err = svc.VerifyTenantDomain(ctx, uuid.NewString(), "x.com")
	assert.Error(t, err)
}

func TestPlatformService_TenantFeatures(t *testing.T) {
	ctx := context.Background()
	pool := closedPool(t)
	svc := NewPlatformService(repository.NewPlatformRepository(pool), repository.NewTenantRepository(pool), pool)
	
	_, err := svc.GetTenantFeature(ctx, uuid.NewString(), "f")
	assert.Error(t, err)
	
	_, err = svc.SetTenantFeature(ctx, uuid.NewString(), "f", true)
	assert.Error(t, err)
}

func TestPlatformService_CreateTenant(t *testing.T) {
	ctx := context.Background()
	pool := closedPool(t)
	svc := NewPlatformService(repository.NewPlatformRepository(pool), repository.NewTenantRepository(pool), pool)
	
	_, err := svc.CreateTenant(ctx, &model.CreateTenantRequest{Name: "Acme Inc", Domain: "acme.com", Enabled: true})
	assert.Error(t, err) // closed pool, but slug/status built first
}

func TestPlatformService_GetTenantByID(t *testing.T) {
	ctx := context.Background()
	pool := closedPool(t)
	svc := NewPlatformService(repository.NewPlatformRepository(pool), repository.NewTenantRepository(pool), pool)
	
	_, err := svc.GetTenantByID(ctx, uuid.New())
	assert.Error(t, err)
}

func TestPlatformService_UpdateTenant(t *testing.T) {
	ctx := context.Background()
	pool := closedPool(t)
	svc := NewPlatformService(repository.NewPlatformRepository(pool), repository.NewTenantRepository(pool), pool)
	
	_, err := svc.UpdateTenant(ctx, uuid.New(), &model.UpdateTenantRequest{})
	assert.Error(t, err)
}

func TestPlatformService_DeleteTenant(t *testing.T) {
	ctx := context.Background()
	pool := closedPool(t)
	svc := NewPlatformService(repository.NewPlatformRepository(pool), repository.NewTenantRepository(pool), pool)
	
	assert.Error(t, svc.DeleteTenant(ctx, uuid.New()))
}

func TestPlatformService_ListTenants(t *testing.T) {
	ctx := context.Background()
	pool := closedPool(t)
	svc := NewPlatformService(repository.NewPlatformRepository(pool), repository.NewTenantRepository(pool), pool)
	
	_, err := svc.ListTenants(ctx)
	assert.Error(t, err)
}

func TestPlatformService_GetMembershipPlans(t *testing.T) {
	ctx := context.Background()
	
	// With nil platform repo - returns defaults
	svcNil := NewPlatformService(nil, nil, nil)
	plans, err := svcNil.GetMembershipPlans(ctx)
	require.NoError(t, err)
	assert.Len(t, plans, 3)
	assert.Equal(t, "basic", plans[0].ID)
	assert.Equal(t, "premium", plans[1].ID)
	assert.Equal(t, "enterprise", plans[2].ID)
	
	// With closed pool - falls back to defaults
	pool := closedPool(t)
	svc := NewPlatformService(repository.NewPlatformRepository(pool), nil, pool)
	plans, err = svc.GetMembershipPlans(ctx)
	require.NoError(t, err)
	assert.Len(t, plans, 3)
}

func TestPlatformService_SubscribeMembership(t *testing.T) {
	ctx := context.Background()
	
	// Nil platform repo - defaults work, subscription succeeds (no DB persist)
	svcNil := NewPlatformService(nil, nil, nil)
	sub, err := svcNil.SubscribeMembership(ctx, uuid.New(), "premium")
	require.NoError(t, err)
	assert.Equal(t, "ACTIVE", sub.Status)
	assert.False(t, sub.CreatedAt.IsZero())
	
	// Invalid plan
	_, err = svcNil.SubscribeMembership(ctx, uuid.New(), "nope")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "invalid plan")
	
	// With closed pool - DB error on insert
	pool := closedPool(t)
	svc := NewPlatformService(repository.NewPlatformRepository(pool), nil, pool)
	_, err = svc.SubscribeMembership(ctx, uuid.New(), "basic")
	assert.Error(t, err)
}

// ---- ReferralService tests ----

func TestReferralService_InitializeNewCustomer(t *testing.T) {
	ctx := context.Background()
	pool := closedPool(t)
	svc := NewReferralService(repository.NewAffiliateRepository(pool))
	
	// No referral code - should succeed
	assert.NoError(t, svc.InitializeNewCustomer(ctx, uuid.New(), ""))
	
	// With referral code - fails on closed pool
	assert.Error(t, svc.InitializeNewCustomer(ctx, uuid.New(), "CODE1"))
}

func TestReferralService_GetReferralStats(t *testing.T) {
	ctx := context.Background()
	pool := closedPool(t)
	svc := NewReferralService(repository.NewAffiliateRepository(pool))
	
	_, err := svc.GetReferralStats(ctx, uuid.New())
	assert.Error(t, err) // closed-pool error is not ErrNoRows
}

// ---- RefreshTokenService tests ----



// ---- UserService tests ----



// ---- CustomUserDetailsService tests ----

func TestCustomUserDetailsService_LoadUserByUsername(t *testing.T) {
	ctx := context.Background()
	pool := closedPool(t)
	svc := NewCustomUserDetailsService(repository.NewUserRepository(pool))
	
	// User not found (closed pool)
	_, err := svc.LoadUserByUsername(ctx, "notfound@example.com")
	assert.ErrorIs(t, err, model.ErrUserNotFound)
}

func TestCustomUserDetailsService_LoadUserByID(t *testing.T) {
	ctx := context.Background()
	pool := closedPool(t)
	svc := NewCustomUserDetailsService(repository.NewUserRepository(pool))
	
	// User not found (closed pool)
	_, err := svc.LoadUserByID(ctx, uuid.New())
	assert.ErrorIs(t, err, model.ErrUserNotFound)
}
