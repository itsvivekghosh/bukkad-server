package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"reflect"
	"testing"
	"time"
	"unsafe"

	"github.com/bhukkad/identity-go/internal/model"
	"github.com/bhukkad/platform-go/v2/kafka"
	"github.com/bhukkad/platform-go/v2/observability/logging"
	"github.com/bhukkad/platform-go/v2/redis"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"golang.org/x/crypto/bcrypt"
	kafkaio "github.com/segmentio/kafka-go"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func computeSecretHash(secret string) string {
	h := sha256.Sum256([]byte(secret))
	return hex.EncodeToString(h[:])
}

// --- Kafka producer helper -------------------------------------------------
//
// NewIdentityService dereferences the *kafka.Producer when publishing events,
// and platform-go's NewProducer dials a broker (unavailable in unit tests).
// We therefore build a Producer whose unexported metrics/writer fields are
// populated via reflection so WriteJSON returns an error instead of panicking.
// The service ignores the publish error, so Register still succeeds.

func newTestKafkaProducer(t *testing.T) *kafka.Producer {
	t.Helper()
	p := &kafka.Producer{}
	rv := reflect.ValueOf(p).Elem()

	metricsField := rv.FieldByName("metrics")
	reflect.NewAt(metricsField.Type(), unsafe.Pointer(metricsField.UnsafeAddr())).
		Elem().Set(reflect.ValueOf(&kafka.ProducerMetrics{}))

	writerField := rv.FieldByName("writer")
	writer := &kafkaio.Writer{Addr: kafkaio.TCP("127.0.0.1:1"), Topic: "test"}
	reflect.NewAt(writerField.Type(), unsafe.Pointer(writerField.UnsafeAddr())).
		Elem().Set(reflect.ValueOf(writer))

	return p
}

// --- Fakes -----------------------------------------------------------------

type fakeUserRepo struct {
	createUserFn              func(context.Context, *model.User) error
	getByIDFn                 func(context.Context, uuid.UUID) (*model.User, error)
	getByEmailFn              func(context.Context, string) (*model.User, error)
	getByPhoneFn              func(context.Context, string) (*model.User, error)
	updateUserFn              func(context.Context, *model.User) error
	deleteUserFn              func(context.Context, uuid.UUID) error
	listUsersFn               func(context.Context, model.UserFilter) ([]*model.User, int64, error)
	updateLastLoginFn         func(context.Context, uuid.UUID) error
	updateMFAFn               func(context.Context, uuid.UUID, bool, string) error
	updateEmailVerifiedFn     func(context.Context, uuid.UUID, bool) error
	updatePhoneVerifiedFn     func(context.Context, uuid.UUID, bool) error
	updateMFARecoveryCodesFn  func(context.Context, uuid.UUID, []string) error
	getMFARecoveryCodesFn     func(context.Context, uuid.UUID) ([]string, error)
}

func (f *fakeUserRepo) CreateUser(ctx context.Context, u *model.User) error {
	if f.createUserFn != nil {
		return f.createUserFn(ctx, u)
	}
	return nil
}
func (f *fakeUserRepo) GetUserByID(ctx context.Context, id uuid.UUID) (*model.User, error) {
	if f.getByIDFn != nil {
		return f.getByIDFn(ctx, id)
	}
	return nil, nil
}
func (f *fakeUserRepo) GetUserByEmail(ctx context.Context, email string) (*model.User, error) {
	if f.getByEmailFn != nil {
		return f.getByEmailFn(ctx, email)
	}
	return nil, nil
}
func (f *fakeUserRepo) GetUserByPhone(ctx context.Context, phone string) (*model.User, error) {
	if f.getByPhoneFn != nil {
		return f.getByPhoneFn(ctx, phone)
	}
	return nil, nil
}
func (f *fakeUserRepo) UpdateUser(ctx context.Context, u *model.User) error {
	if f.updateUserFn != nil {
		return f.updateUserFn(ctx, u)
	}
	return nil
}
func (f *fakeUserRepo) DeleteUser(ctx context.Context, id uuid.UUID) error {
	if f.deleteUserFn != nil {
		return f.deleteUserFn(ctx, id)
	}
	return nil
}
func (f *fakeUserRepo) ListUsers(ctx context.Context, filter model.UserFilter) ([]*model.User, int64, error) {
	if f.listUsersFn != nil {
		return f.listUsersFn(ctx, filter)
	}
	return nil, 0, nil
}
func (f *fakeUserRepo) UpdateLastLogin(ctx context.Context, id uuid.UUID) error {
	if f.updateLastLoginFn != nil {
		return f.updateLastLoginFn(ctx, id)
	}
	return nil
}
func (f *fakeUserRepo) UpdateMFA(ctx context.Context, id uuid.UUID, enabled bool, secret string) error {
	if f.updateMFAFn != nil {
		return f.updateMFAFn(ctx, id, enabled, secret)
	}
	return nil
}
func (f *fakeUserRepo) UpdateEmailVerified(ctx context.Context, id uuid.UUID, verified bool) error {
	if f.updateEmailVerifiedFn != nil {
		return f.updateEmailVerifiedFn(ctx, id, verified)
	}
	return nil
}
func (f *fakeUserRepo) UpdatePhoneVerified(ctx context.Context, id uuid.UUID, verified bool) error {
	if f.updatePhoneVerifiedFn != nil {
		return f.updatePhoneVerifiedFn(ctx, id, verified)
	}
	return nil
}
func (f *fakeUserRepo) UpdateMFARecoveryCodes(ctx context.Context, id uuid.UUID, codes []string) error {
	if f.updateMFARecoveryCodesFn != nil {
		return f.updateMFARecoveryCodesFn(ctx, id, codes)
	}
	return nil
}
func (f *fakeUserRepo) GetMFARecoveryCodes(ctx context.Context, id uuid.UUID) ([]string, error) {
	if f.getMFARecoveryCodesFn != nil {
		return f.getMFARecoveryCodesFn(ctx, id)
	}
	return nil, nil
}

type fakeSessionRepo struct {
	createSessionFn      func(context.Context, *model.Session) error
	getSessionFn         func(context.Context, string) (*model.Session, error)
	revokeSessionFn      func(context.Context, string) error
	revokeUserSessionsFn func(context.Context, uuid.UUID) error
	getUserSessionsFn    func(context.Context, uuid.UUID) ([]*model.Session, error)
}

func (f *fakeSessionRepo) CreateSession(ctx context.Context, s *model.Session) error {
	if f.createSessionFn != nil {
		return f.createSessionFn(ctx, s)
	}
	return nil
}
func (f *fakeSessionRepo) GetSession(ctx context.Context, token string) (*model.Session, error) {
	if f.getSessionFn != nil {
		return f.getSessionFn(ctx, token)
	}
	return nil, nil
}
func (f *fakeSessionRepo) RevokeSession(ctx context.Context, token string) error {
	if f.revokeSessionFn != nil {
		return f.revokeSessionFn(ctx, token)
	}
	return nil
}
func (f *fakeSessionRepo) RevokeUserSessions(ctx context.Context, id uuid.UUID) error {
	if f.revokeUserSessionsFn != nil {
		return f.revokeUserSessionsFn(ctx, id)
	}
	return nil
}
func (f *fakeSessionRepo) GetUserSessions(ctx context.Context, id uuid.UUID) ([]*model.Session, error) {
	if f.getUserSessionsFn != nil {
		return f.getUserSessionsFn(ctx, id)
	}
	return nil, nil
}

type fakeClientRepo struct {
	createClientFn      func(context.Context, *model.OAuth2Client) error
	getClientFn         func(context.Context, uuid.UUID) (*model.OAuth2Client, error)
	getBySecretFn       func(context.Context, string) (*model.OAuth2Client, error)
	getBySecretHashFn   func(context.Context, string) (*model.OAuth2Client, error)
	updateClientFn      func(context.Context, *model.OAuth2Client) error
	deleteClientFn      func(context.Context, uuid.UUID) error
	listClientsFn       func(context.Context, int, int) ([]*model.OAuth2Client, int64, error)
}

func (f *fakeClientRepo) CreateClient(ctx context.Context, c *model.OAuth2Client) error {
	if f.createClientFn != nil {
		return f.createClientFn(ctx, c)
	}
	return nil
}
func (f *fakeClientRepo) GetClient(ctx context.Context, id uuid.UUID) (*model.OAuth2Client, error) {
	if f.getClientFn != nil {
		return f.getClientFn(ctx, id)
	}
	return nil, nil
}
func (f *fakeClientRepo) GetClientBySecret(ctx context.Context, secret string) (*model.OAuth2Client, error) {
	if f.getBySecretFn != nil {
		return f.getBySecretFn(ctx, secret)
	}
	return nil, nil
}
func (f *fakeClientRepo) UpdateClient(ctx context.Context, c *model.OAuth2Client) error {
	if f.updateClientFn != nil {
		return f.updateClientFn(ctx, c)
	}
	return nil
}
func (f *fakeClientRepo) DeleteClient(ctx context.Context, id uuid.UUID) error {
	if f.deleteClientFn != nil {
		return f.deleteClientFn(ctx, id)
	}
	return nil
}
func (f *fakeClientRepo) GetClientBySecretHash(ctx context.Context, secretHash string) (*model.OAuth2Client, error) {
	if f.getBySecretHashFn != nil {
		return f.getBySecretHashFn(ctx, secretHash)
	}
	return nil, nil
}
func (f *fakeClientRepo) ListClients(ctx context.Context, limit, offset int) ([]*model.OAuth2Client, int64, error) {
	if f.listClientsFn != nil {
		return f.listClientsFn(ctx, limit, offset)
	}
	return nil, 0, nil
}

type fakeAuthCodeRepo struct {
	createCodeFn      func(context.Context, *model.OAuth2AuthorizationCode) error
	getCodeFn         func(context.Context, string) (*model.OAuth2AuthorizationCode, error)
	getCodeByHashFn   func(context.Context, string) (*model.OAuth2AuthorizationCode, error)
	deleteCodeFn      func(context.Context, string) error
	deleteCodeByHashFn func(context.Context, string) error
}

func (f *fakeAuthCodeRepo) CreateCode(ctx context.Context, c *model.OAuth2AuthorizationCode) error {
	if f.createCodeFn != nil {
		return f.createCodeFn(ctx, c)
	}
	return nil
}
func (f *fakeAuthCodeRepo) GetCode(ctx context.Context, code string) (*model.OAuth2AuthorizationCode, error) {
	if f.getCodeFn != nil {
		return f.getCodeFn(ctx, code)
	}
	return nil, nil
}
func (f *fakeAuthCodeRepo) DeleteCode(ctx context.Context, code string) error {
	if f.deleteCodeFn != nil {
		return f.deleteCodeFn(ctx, code)
	}
	return nil
}
func (f *fakeAuthCodeRepo) GetCodeByHash(ctx context.Context, codeHash string) (*model.OAuth2AuthorizationCode, error) {
	if f.getCodeByHashFn != nil {
		return f.getCodeByHashFn(ctx, codeHash)
	}
	return nil, nil
}
func (f *fakeAuthCodeRepo) DeleteCodeByHash(ctx context.Context, codeHash string) error {
	if f.deleteCodeByHashFn != nil {
		return f.deleteCodeByHashFn(ctx, codeHash)
	}
	return nil
}

type fakeAccessTokenRepo struct {
	createTokenFn      func(context.Context, *model.OAuth2AccessToken) error
	getTokenFn         func(context.Context, string) (*model.OAuth2AccessToken, error)
	deleteTokenFn      func(context.Context, string) error
	deleteUserTokensFn func(context.Context, uuid.UUID) error
	deleteClientTokensFn func(context.Context, uuid.UUID) error
}

func (f *fakeAccessTokenRepo) CreateToken(ctx context.Context, tok *model.OAuth2AccessToken) error {
	if f.createTokenFn != nil {
		return f.createTokenFn(ctx, tok)
	}
	return nil
}
func (f *fakeAccessTokenRepo) GetToken(ctx context.Context, tok string) (*model.OAuth2AccessToken, error) {
	if f.getTokenFn != nil {
		return f.getTokenFn(ctx, tok)
	}
	return nil, nil
}
func (f *fakeAccessTokenRepo) DeleteToken(ctx context.Context, tok string) error {
	if f.deleteTokenFn != nil {
		return f.deleteTokenFn(ctx, tok)
	}
	return nil
}
func (f *fakeAccessTokenRepo) DeleteUserTokens(ctx context.Context, userID uuid.UUID) error {
	if f.deleteUserTokensFn != nil {
		return f.deleteUserTokensFn(ctx, userID)
	}
	return nil
}
func (f *fakeAccessTokenRepo) DeleteClientTokens(ctx context.Context, clientID uuid.UUID) error {
	if f.deleteClientTokensFn != nil {
		return f.deleteClientTokensFn(ctx, clientID)
	}
	return nil
}

type fakeRefreshTokenRepo struct {
	createTokenFn func(context.Context, *model.OAuth2RefreshToken) error
	getTokenFn    func(context.Context, string) (*model.OAuth2RefreshToken, error)
	revokeTokenFn func(context.Context, string) error
	revokeFamilyFn func(context.Context, string) error
	revokeUserTokensFn func(context.Context, uuid.UUID) error
	getFamilyTokensFn func(context.Context, string) ([]*model.OAuth2RefreshToken, error)
}

func (f *fakeRefreshTokenRepo) CreateToken(ctx context.Context, tok *model.OAuth2RefreshToken) error {
	if f.createTokenFn != nil {
		return f.createTokenFn(ctx, tok)
	}
	return nil
}
func (f *fakeRefreshTokenRepo) GetToken(ctx context.Context, tok string) (*model.OAuth2RefreshToken, error) {
	if f.getTokenFn != nil {
		return f.getTokenFn(ctx, tok)
	}
	return nil, nil
}
func (f *fakeRefreshTokenRepo) RevokeToken(ctx context.Context, tok string) error {
	if f.revokeTokenFn != nil {
		return f.revokeTokenFn(ctx, tok)
	}
	return nil
}
func (f *fakeRefreshTokenRepo) RevokeFamily(ctx context.Context, familyID string) error {
	if f.revokeFamilyFn != nil {
		return f.revokeFamilyFn(ctx, familyID)
	}
	return nil
}
func (f *fakeRefreshTokenRepo) RevokeUserTokens(ctx context.Context, userID uuid.UUID) error {
	if f.revokeUserTokensFn != nil {
		return f.revokeUserTokensFn(ctx, userID)
	}
	return nil
}
func (f *fakeRefreshTokenRepo) GetFamilyTokens(ctx context.Context, familyID string) ([]*model.OAuth2RefreshToken, error) {
	if f.getFamilyTokensFn != nil {
		return f.getFamilyTokensFn(ctx, familyID)
	}
	return nil, nil
}

type fakeEmailVerRepo struct {
	createTokenFn func(context.Context, *model.EmailVerificationToken) error
	getTokenFn    func(context.Context, string) (*model.EmailVerificationToken, error)
	deleteTokenFn func(context.Context, string) error
}

func (f *fakeEmailVerRepo) CreateToken(ctx context.Context, tok *model.EmailVerificationToken) error {
	if f.createTokenFn != nil {
		return f.createTokenFn(ctx, tok)
	}
	return nil
}
func (f *fakeEmailVerRepo) GetToken(ctx context.Context, tok string) (*model.EmailVerificationToken, error) {
	if f.getTokenFn != nil {
		return f.getTokenFn(ctx, tok)
	}
	return nil, nil
}
func (f *fakeEmailVerRepo) DeleteToken(ctx context.Context, tok string) error {
	if f.deleteTokenFn != nil {
		return f.deleteTokenFn(ctx, tok)
	}
	return nil
}

type fakePhoneVerRepo struct {
	createTokenFn func(context.Context, *model.PhoneVerificationToken) error
	getTokenFn    func(context.Context, string) (*model.PhoneVerificationToken, error)
	deleteTokenFn func(context.Context, string) error
}

func (f *fakePhoneVerRepo) CreateToken(ctx context.Context, tok *model.PhoneVerificationToken) error {
	if f.createTokenFn != nil {
		return f.createTokenFn(ctx, tok)
	}
	return nil
}
func (f *fakePhoneVerRepo) GetToken(ctx context.Context, tok string) (*model.PhoneVerificationToken, error) {
	if f.getTokenFn != nil {
		return f.getTokenFn(ctx, tok)
	}
	return nil, nil
}
func (f *fakePhoneVerRepo) DeleteToken(ctx context.Context, tok string) error {
	if f.deleteTokenFn != nil {
		return f.deleteTokenFn(ctx, tok)
	}
	return nil
}

type fakePasswordResRepo struct {
	createTokenFn func(context.Context, *model.PasswordResetToken) error
	getTokenFn    func(context.Context, string) (*model.PasswordResetToken, error)
	deleteTokenFn func(context.Context, string) error
	markUsedFn    func(context.Context, string) error
}

func (f *fakePasswordResRepo) CreateToken(ctx context.Context, tok *model.PasswordResetToken) error {
	if f.createTokenFn != nil {
		return f.createTokenFn(ctx, tok)
	}
	return nil
}
func (f *fakePasswordResRepo) GetToken(ctx context.Context, tok string) (*model.PasswordResetToken, error) {
	if f.getTokenFn != nil {
		return f.getTokenFn(ctx, tok)
	}
	return nil, nil
}
func (f *fakePasswordResRepo) DeleteToken(ctx context.Context, tok string) error {
	if f.deleteTokenFn != nil {
		return f.deleteTokenFn(ctx, tok)
	}
	return nil
}
func (f *fakePasswordResRepo) MarkUsed(ctx context.Context, tok string) error {
	if f.markUsedFn != nil {
		return f.markUsedFn(ctx, tok)
	}
	return nil
}

type fakeDeviceRepo struct {
	createDeviceFn        func(context.Context, *model.Device) error
	getDeviceFn           func(context.Context, uuid.UUID, string) (*model.Device, error)
	getDeviceByIDFn       func(context.Context, uuid.UUID) (*model.Device, error)
	getUserDevicesFn      func(context.Context, uuid.UUID) ([]*model.Device, error)
	getTrustedDevicesFn   func(context.Context, uuid.UUID) ([]*model.Device, error)
	listDevicesFn         func(context.Context, model.DeviceFilter) ([]*model.Device, int64, error)
	trustDeviceFn         func(context.Context, uuid.UUID, string) error
	untrustDeviceFn       func(context.Context, uuid.UUID, string) error
	updateDeviceFn        func(context.Context, *model.Device) error
	deleteDeviceFn        func(context.Context, uuid.UUID, string) error
}

func (f *fakeDeviceRepo) CreateDevice(ctx context.Context, d *model.Device) error {
	if f.createDeviceFn != nil {
		return f.createDeviceFn(ctx, d)
	}
	return nil
}
func (f *fakeDeviceRepo) GetDevice(ctx context.Context, id uuid.UUID, deviceID string) (*model.Device, error) {
	if f.getDeviceFn != nil {
		return f.getDeviceFn(ctx, id, deviceID)
	}
	return nil, nil
}
func (f *fakeDeviceRepo) GetDeviceByID(ctx context.Context, id uuid.UUID) (*model.Device, error) {
	if f.getDeviceByIDFn != nil {
		return f.getDeviceByIDFn(ctx, id)
	}
	return nil, nil
}
func (f *fakeDeviceRepo) GetUserDevices(ctx context.Context, id uuid.UUID) ([]*model.Device, error) {
	if f.getUserDevicesFn != nil {
		return f.getUserDevicesFn(ctx, id)
	}
	return nil, nil
}
func (f *fakeDeviceRepo) UpdateDevice(ctx context.Context, d *model.Device) error {
	if f.updateDeviceFn != nil {
		return f.updateDeviceFn(ctx, d)
	}
	return nil
}
func (f *fakeDeviceRepo) DeleteDevice(ctx context.Context, id uuid.UUID, deviceID string) error {
	if f.deleteDeviceFn != nil {
		return f.deleteDeviceFn(ctx, id, deviceID)
	}
	return nil
}
func (f *fakeDeviceRepo) GetTrustedDevices(ctx context.Context, userID uuid.UUID) ([]*model.Device, error) {
	if f.getTrustedDevicesFn != nil {
		return f.getTrustedDevicesFn(ctx, userID)
	}
	return nil, nil
}
func (f *fakeDeviceRepo) ListDevices(ctx context.Context, filter model.DeviceFilter) ([]*model.Device, int64, error) {
	if f.listDevicesFn != nil {
		return f.listDevicesFn(ctx, filter)
	}
	return nil, 0, nil
}
func (f *fakeDeviceRepo) TrustDevice(ctx context.Context, userID uuid.UUID, deviceID string) error {
	if f.trustDeviceFn != nil {
		return f.trustDeviceFn(ctx, userID, deviceID)
	}
	return nil
}
func (f *fakeDeviceRepo) UntrustDevice(ctx context.Context, userID uuid.UUID, deviceID string) error {
	if f.untrustDeviceFn != nil {
		return f.untrustDeviceFn(ctx, userID, deviceID)
	}
	return nil
}

type fakeConsentRepo struct {
	createConsentFn    func(context.Context, *model.Consent) error
	getConsentFn       func(context.Context, uuid.UUID, string) (*model.Consent, error)
	updateConsentFn    func(context.Context, *model.Consent) error
	revokeConsentFn    func(context.Context, uuid.UUID, string) error
	getUserConsentsFn  func(context.Context, uuid.UUID) ([]*model.Consent, error)
}

func (f *fakeConsentRepo) CreateConsent(ctx context.Context, c *model.Consent) error {
	if f.createConsentFn != nil {
		return f.createConsentFn(ctx, c)
	}
	return nil
}
func (f *fakeConsentRepo) GetConsent(ctx context.Context, id uuid.UUID, typ string) (*model.Consent, error) {
	if f.getConsentFn != nil {
		return f.getConsentFn(ctx, id, typ)
	}
	return nil, nil
}
func (f *fakeConsentRepo) UpdateConsent(ctx context.Context, c *model.Consent) error {
	if f.updateConsentFn != nil {
		return f.updateConsentFn(ctx, c)
	}
	return nil
}
func (f *fakeConsentRepo) RevokeConsent(ctx context.Context, id uuid.UUID, typ string) error {
	if f.revokeConsentFn != nil {
		return f.revokeConsentFn(ctx, id, typ)
	}
	return nil
}
func (f *fakeConsentRepo) GetUserConsents(ctx context.Context, id uuid.UUID) ([]*model.Consent, error) {
	if f.getUserConsentsFn != nil {
		return f.getUserConsentsFn(ctx, id)
	}
	return nil, nil
}

type fakeConsentRecordRepo struct {
	createRecordFn func(context.Context, *model.ConsentRecord) error
	listRecordsFn  func(context.Context, model.ConsentFilter) ([]*model.ConsentRecord, int64, error)
}

func (f *fakeConsentRecordRepo) CreateConsentRecord(ctx context.Context, rec *model.ConsentRecord) error {
	if f.createRecordFn != nil {
		return f.createRecordFn(ctx, rec)
	}
	return nil
}
func (f *fakeConsentRecordRepo) ListConsentRecords(ctx context.Context, filter model.ConsentFilter) ([]*model.ConsentRecord, int64, error) {
	if f.listRecordsFn != nil {
		return f.listRecordsFn(ctx, filter)
	}
	return nil, 0, nil
}

type fakeBackupCodeRepo struct {
	createCodesFn func(context.Context, []*model.MFABackupCode) error
	getCodeFn     func(context.Context, uuid.UUID, string) (*model.MFABackupCode, error)
	consumeCodeFn func(context.Context, uuid.UUID) error
	listCodesFn   func(context.Context, uuid.UUID) ([]*model.MFABackupCode, error)
	deleteCodesFn func(context.Context, uuid.UUID) error
}

func (f *fakeBackupCodeRepo) CreateBackupCodes(ctx context.Context, codes []*model.MFABackupCode) error {
	if f.createCodesFn != nil {
		return f.createCodesFn(ctx, codes)
	}
	return nil
}
func (f *fakeBackupCodeRepo) GetBackupCode(ctx context.Context, userID uuid.UUID, codeHash string) (*model.MFABackupCode, error) {
	if f.getCodeFn != nil {
		return f.getCodeFn(ctx, userID, codeHash)
	}
	return nil, nil
}
func (f *fakeBackupCodeRepo) ConsumeBackupCode(ctx context.Context, id uuid.UUID) error {
	if f.consumeCodeFn != nil {
		return f.consumeCodeFn(ctx, id)
	}
	return nil
}
func (f *fakeBackupCodeRepo) ListBackupCodes(ctx context.Context, userID uuid.UUID) ([]*model.MFABackupCode, error) {
	if f.listCodesFn != nil {
		return f.listCodesFn(ctx, userID)
	}
	return nil, nil
}
func (f *fakeBackupCodeRepo) DeleteBackupCodes(ctx context.Context, userID uuid.UUID) error {
	if f.deleteCodesFn != nil {
		return f.deleteCodesFn(ctx, userID)
	}
	return nil
}

type fakeLockoutRepo struct {
	getLockoutFn   func(context.Context, uuid.UUID) (*model.AccountLockout, error)
	upsertLockoutFn func(context.Context, *model.AccountLockout) error
	clearLockoutFn func(context.Context, uuid.UUID) error
	listLockoutsFn func(context.Context, model.LockoutFilter) ([]*model.AccountLockout, int64, error)
}

func (f *fakeLockoutRepo) GetLockout(ctx context.Context, userID uuid.UUID) (*model.AccountLockout, error) {
	if f.getLockoutFn != nil {
		return f.getLockoutFn(ctx, userID)
	}
	return nil, nil
}
func (f *fakeLockoutRepo) UpsertLockout(ctx context.Context, l *model.AccountLockout) error {
	if f.upsertLockoutFn != nil {
		return f.upsertLockoutFn(ctx, l)
	}
	return nil
}
func (f *fakeLockoutRepo) ClearLockout(ctx context.Context, userID uuid.UUID) error {
	if f.clearLockoutFn != nil {
		return f.clearLockoutFn(ctx, userID)
	}
	return nil
}
func (f *fakeLockoutRepo) ListLockouts(ctx context.Context, filter model.LockoutFilter) ([]*model.AccountLockout, int64, error) {
	if f.listLockoutsFn != nil {
		return f.listLockoutsFn(ctx, filter)
	}
	return nil, 0, nil
}

type fakeLoginAuditRepo struct {
	createAuditFn func(context.Context, *model.LoginAudit) error
	listAuditsFn  func(context.Context, model.LoginAuditFilter) ([]*model.LoginAudit, int64, error)
}

func (f *fakeLoginAuditRepo) CreateLoginAudit(ctx context.Context, a *model.LoginAudit) error {
	if f.createAuditFn != nil {
		return f.createAuditFn(ctx, a)
	}
	return nil
}
func (f *fakeLoginAuditRepo) ListLoginAudits(ctx context.Context, filter model.LoginAuditFilter) ([]*model.LoginAudit, int64, error) {
	if f.listAuditsFn != nil {
		return f.listAuditsFn(ctx, filter)
	}
	return nil, 0, nil
}

type fakeApiKeyRepo struct {
	createKeyFn    func(context.Context, *model.ApiKey) error
	getKeyByIDFn   func(context.Context, uuid.UUID) (*model.ApiKey, error)
	getKeyByHashFn func(context.Context, string) (*model.ApiKey, error)
	getKeyByPrefixFn func(context.Context, string) (*model.ApiKey, error)
	listKeysFn     func(context.Context, model.ApiKeyFilter) ([]*model.ApiKey, int64, error)
	revokeKeyFn    func(context.Context, uuid.UUID) error
	touchKeyFn     func(context.Context, uuid.UUID) error
}

func (f *fakeApiKeyRepo) CreateAPIKey(ctx context.Context, k *model.ApiKey) error {
	if f.createKeyFn != nil {
		return f.createKeyFn(ctx, k)
	}
	return nil
}
func (f *fakeApiKeyRepo) GetAPIKeyByID(ctx context.Context, id uuid.UUID) (*model.ApiKey, error) {
	if f.getKeyByIDFn != nil {
		return f.getKeyByIDFn(ctx, id)
	}
	return nil, nil
}
func (f *fakeApiKeyRepo) GetAPIKeyByHash(ctx context.Context, hash string) (*model.ApiKey, error) {
	if f.getKeyByHashFn != nil {
		return f.getKeyByHashFn(ctx, hash)
	}
	return nil, nil
}
func (f *fakeApiKeyRepo) GetAPIKeyByPrefix(ctx context.Context, prefix string) (*model.ApiKey, error) {
	if f.getKeyByPrefixFn != nil {
		return f.getKeyByPrefixFn(ctx, prefix)
	}
	return nil, nil
}
func (f *fakeApiKeyRepo) ListAPIKeys(ctx context.Context, filter model.ApiKeyFilter) ([]*model.ApiKey, int64, error) {
	if f.listKeysFn != nil {
		return f.listKeysFn(ctx, filter)
	}
	return nil, 0, nil
}
func (f *fakeApiKeyRepo) RevokeAPIKey(ctx context.Context, id uuid.UUID) error {
	if f.revokeKeyFn != nil {
		return f.revokeKeyFn(ctx, id)
	}
	return nil
}
func (f *fakeApiKeyRepo) TouchAPIKey(ctx context.Context, id uuid.UUID) error {
	if f.touchKeyFn != nil {
		return f.touchKeyFn(ctx, id)
	}
	return nil
}

type fakeTenantRepo struct {
	createTenantFn func(context.Context, *model.Tenant) error
	getTenantByIDFn func(context.Context, uuid.UUID) (*model.Tenant, error)
	getTenantBySlugFn func(context.Context, string) (*model.Tenant, error)
	getTenantByDomainFn func(context.Context, string) (*model.Tenant, error)
	listTenantsFn func(context.Context) ([]*model.Tenant, error)
	updateTenantFn func(context.Context, *model.Tenant) error
	deleteTenantFn func(context.Context, uuid.UUID) error
}

func (f *fakeTenantRepo) CreateTenant(ctx context.Context, t *model.Tenant) error {
	if f.createTenantFn != nil {
		return f.createTenantFn(ctx, t)
	}
	return nil
}
func (f *fakeTenantRepo) GetTenantByID(ctx context.Context, id uuid.UUID) (*model.Tenant, error) {
	if f.getTenantByIDFn != nil {
		return f.getTenantByIDFn(ctx, id)
	}
	return nil, nil
}
func (f *fakeTenantRepo) GetTenantBySlug(ctx context.Context, slug string) (*model.Tenant, error) {
	if f.getTenantBySlugFn != nil {
		return f.getTenantBySlugFn(ctx, slug)
	}
	return nil, nil
}
func (f *fakeTenantRepo) GetTenantByDomain(ctx context.Context, domain string) (*model.Tenant, error) {
	if f.getTenantByDomainFn != nil {
		return f.getTenantByDomainFn(ctx, domain)
	}
	return nil, nil
}
func (f *fakeTenantRepo) ListTenants(ctx context.Context) ([]*model.Tenant, error) {
	if f.listTenantsFn != nil {
		return f.listTenantsFn(ctx)
	}
	return nil, nil
}
func (f *fakeTenantRepo) UpdateTenant(ctx context.Context, t *model.Tenant) error {
	if f.updateTenantFn != nil {
		return f.updateTenantFn(ctx, t)
	}
	return nil
}
func (f *fakeTenantRepo) DeleteTenant(ctx context.Context, id uuid.UUID) error {
	if f.deleteTenantFn != nil {
		return f.deleteTenantFn(ctx, id)
	}
	return nil
}

type fakeAddressRepo struct {
	createAddressFn func(context.Context, *model.Address) error
	getAddressByIDFn func(context.Context, uuid.UUID) (*model.Address, error)
	listAddressesFn func(context.Context, model.AddressFilter) ([]*model.Address, int64, error)
	updateAddressFn func(context.Context, *model.Address) error
	deleteAddressFn func(context.Context, uuid.UUID) error
	clearDefaultAddressFn func(context.Context, uuid.UUID) error
}

func (f *fakeAddressRepo) CreateAddress(ctx context.Context, a *model.Address) error {
	if f.createAddressFn != nil {
		return f.createAddressFn(ctx, a)
	}
	return nil
}
func (f *fakeAddressRepo) GetAddressByID(ctx context.Context, id uuid.UUID) (*model.Address, error) {
	if f.getAddressByIDFn != nil {
		return f.getAddressByIDFn(ctx, id)
	}
	return nil, nil
}
func (f *fakeAddressRepo) ListAddresses(ctx context.Context, filter model.AddressFilter) ([]*model.Address, int64, error) {
	if f.listAddressesFn != nil {
		return f.listAddressesFn(ctx, filter)
	}
	return nil, 0, nil
}
func (f *fakeAddressRepo) UpdateAddress(ctx context.Context, a *model.Address) error {
	if f.updateAddressFn != nil {
		return f.updateAddressFn(ctx, a)
	}
	return nil
}
func (f *fakeAddressRepo) DeleteAddress(ctx context.Context, id uuid.UUID) error {
	if f.deleteAddressFn != nil {
		return f.deleteAddressFn(ctx, id)
	}
	return nil
}
func (f *fakeAddressRepo) ClearDefaultAddress(ctx context.Context, userID uuid.UUID) error {
	if f.clearDefaultAddressFn != nil {
		return f.clearDefaultAddressFn(ctx, userID)
	}
	return nil
}

type fakeMembershipPlanRepo struct {
	createPlanFn func(context.Context, *model.MembershipPlan) error
	getPlanByIDFn func(context.Context, uuid.UUID) (*model.MembershipPlan, error)
	getPlanByCodeFn func(context.Context, string) (*model.MembershipPlan, error)
	listPlansFn func(context.Context, model.MembershipFilter) ([]*model.MembershipPlan, int64, error)
	updatePlanFn func(context.Context, *model.MembershipPlan) error
	deletePlanFn func(context.Context, uuid.UUID) error
}

func (f *fakeMembershipPlanRepo) CreateMembershipPlan(ctx context.Context, p *model.MembershipPlan) error {
	if f.createPlanFn != nil {
		return f.createPlanFn(ctx, p)
	}
	return nil
}
func (f *fakeMembershipPlanRepo) GetMembershipPlanByID(ctx context.Context, id uuid.UUID) (*model.MembershipPlan, error) {
	if f.getPlanByIDFn != nil {
		return f.getPlanByIDFn(ctx, id)
	}
	return nil, nil
}
func (f *fakeMembershipPlanRepo) GetMembershipPlanByCode(ctx context.Context, code string) (*model.MembershipPlan, error) {
	if f.getPlanByCodeFn != nil {
		return f.getPlanByCodeFn(ctx, code)
	}
	return nil, nil
}
func (f *fakeMembershipPlanRepo) ListMembershipPlans(ctx context.Context, filter model.MembershipFilter) ([]*model.MembershipPlan, int64, error) {
	if f.listPlansFn != nil {
		return f.listPlansFn(ctx, filter)
	}
	return nil, 0, nil
}
func (f *fakeMembershipPlanRepo) UpdateMembershipPlan(ctx context.Context, p *model.MembershipPlan) error {
	if f.updatePlanFn != nil {
		return f.updatePlanFn(ctx, p)
	}
	return nil
}
func (f *fakeMembershipPlanRepo) DeleteMembershipPlan(ctx context.Context, id uuid.UUID) error {
	if f.deletePlanFn != nil {
		return f.deletePlanFn(ctx, id)
	}
	return nil
}

type fakeCustomerMembershipRepo struct {
	createMembershipFn func(context.Context, *model.CustomerMembership) error
	getMembershipByIDFn func(context.Context, uuid.UUID) (*model.CustomerMembership, error)
	getActiveMembershipFn func(context.Context, uuid.UUID) (*model.CustomerMembership, error)
	listMembershipsFn func(context.Context, uuid.UUID) ([]*model.CustomerMembership, error)
	updateMembershipFn func(context.Context, *model.CustomerMembership) error
	deleteMembershipFn func(context.Context, uuid.UUID) error
}

func (f *fakeCustomerMembershipRepo) CreateMembership(ctx context.Context, m *model.CustomerMembership) error {
	if f.createMembershipFn != nil {
		return f.createMembershipFn(ctx, m)
	}
	return nil
}
func (f *fakeCustomerMembershipRepo) GetMembershipByID(ctx context.Context, id uuid.UUID) (*model.CustomerMembership, error) {
	if f.getMembershipByIDFn != nil {
		return f.getMembershipByIDFn(ctx, id)
	}
	return nil, nil
}
func (f *fakeCustomerMembershipRepo) GetActiveMembership(ctx context.Context, customerID uuid.UUID) (*model.CustomerMembership, error) {
	if f.getActiveMembershipFn != nil {
		return f.getActiveMembershipFn(ctx, customerID)
	}
	return nil, nil
}
func (f *fakeCustomerMembershipRepo) ListMemberships(ctx context.Context, customerID uuid.UUID) ([]*model.CustomerMembership, error) {
	if f.listMembershipsFn != nil {
		return f.listMembershipsFn(ctx, customerID)
	}
	return nil, nil
}
func (f *fakeCustomerMembershipRepo) UpdateMembership(ctx context.Context, m *model.CustomerMembership) error {
	if f.updateMembershipFn != nil {
		return f.updateMembershipFn(ctx, m)
	}
	return nil
}
func (f *fakeCustomerMembershipRepo) DeleteMembership(ctx context.Context, id uuid.UUID) error {
	if f.deleteMembershipFn != nil {
		return f.deleteMembershipFn(ctx, id)
	}
	return nil
}

type fakeFavoriteRepo struct {
	addFavoriteFn func(context.Context, *model.FavoriteRestaurant) error
	removeFavoriteFn func(context.Context, uuid.UUID, uuid.UUID) error
	listFavoritesFn func(context.Context, model.FavoriteFilter) ([]*model.FavoriteRestaurant, int64, error)
	isFavoriteFn func(context.Context, uuid.UUID, uuid.UUID) (bool, error)
}

func (f *fakeFavoriteRepo) AddFavorite(ctx context.Context, fav *model.FavoriteRestaurant) error {
	if f.addFavoriteFn != nil {
		return f.addFavoriteFn(ctx, fav)
	}
	return nil
}
func (f *fakeFavoriteRepo) RemoveFavorite(ctx context.Context, userID, restaurantID uuid.UUID) error {
	if f.removeFavoriteFn != nil {
		return f.removeFavoriteFn(ctx, userID, restaurantID)
	}
	return nil
}
func (f *fakeFavoriteRepo) ListFavorites(ctx context.Context, filter model.FavoriteFilter) ([]*model.FavoriteRestaurant, int64, error) {
	if f.listFavoritesFn != nil {
		return f.listFavoritesFn(ctx, filter)
	}
	return nil, 0, nil
}
func (f *fakeFavoriteRepo) IsFavorite(ctx context.Context, userID, restaurantID uuid.UUID) (bool, error) {
	if f.isFavoriteFn != nil {
		return f.isFavoriteFn(ctx, userID, restaurantID)
	}
	return false, nil
}

type fakeAffiliateCodeRepo struct {
	createCodeFn func(context.Context, *model.AffiliateCode) error
	getCodeByCodeFn func(context.Context, string) (*model.AffiliateCode, error)
	getCodeByUserIDFn func(context.Context, uuid.UUID) (*model.AffiliateCode, error)
	listCodesFn func(context.Context, model.AffiliateFilter) ([]*model.AffiliateCode, int64, error)
	updateCodeFn func(context.Context, *model.AffiliateCode) error
	deleteCodeFn func(context.Context, uuid.UUID) error
}

func (f *fakeAffiliateCodeRepo) CreateAffiliateCode(ctx context.Context, c *model.AffiliateCode) error {
	if f.createCodeFn != nil {
		return f.createCodeFn(ctx, c)
	}
	return nil
}
func (f *fakeAffiliateCodeRepo) GetAffiliateCode(ctx context.Context, code string) (*model.AffiliateCode, error) {
	if f.getCodeByCodeFn != nil {
		return f.getCodeByCodeFn(ctx, code)
	}
	return nil, nil
}
func (f *fakeAffiliateCodeRepo) GetAffiliateCodeByUser(ctx context.Context, userID uuid.UUID) (*model.AffiliateCode, error) {
	if f.getCodeByUserIDFn != nil {
		return f.getCodeByUserIDFn(ctx, userID)
	}
	return nil, nil
}
func (f *fakeAffiliateCodeRepo) ListAffiliateCodes(ctx context.Context, filter model.AffiliateFilter) ([]*model.AffiliateCode, int64, error) {
	if f.listCodesFn != nil {
		return f.listCodesFn(ctx, filter)
	}
	return nil, 0, nil
}
func (f *fakeAffiliateCodeRepo) UpdateAffiliateCode(ctx context.Context, c *model.AffiliateCode) error {
	if f.updateCodeFn != nil {
		return f.updateCodeFn(ctx, c)
	}
	return nil
}
func (f *fakeAffiliateCodeRepo) DeleteAffiliateCode(ctx context.Context, id uuid.UUID) error {
	if f.deleteCodeFn != nil {
		return f.deleteCodeFn(ctx, id)
	}
	return nil
}

type fakeAffiliateReferralRepo struct {
	createReferralFn func(context.Context, *model.AffiliateReferral) error
	getReferralByIDFn func(context.Context, uuid.UUID) (*model.AffiliateReferral, error)
	getReferralByReferredUserFn func(context.Context, uuid.UUID) (*model.AffiliateReferral, error)
	listReferralsByReferrerFn func(context.Context, uuid.UUID) ([]*model.AffiliateReferral, error)
	updateReferralFn func(context.Context, *model.AffiliateReferral) error
	countReferralsByReferrerFn func(context.Context, uuid.UUID) (int64, error)
}

func (f *fakeAffiliateReferralRepo) CreateAffiliateReferral(ctx context.Context, r *model.AffiliateReferral) error {
	if f.createReferralFn != nil {
		return f.createReferralFn(ctx, r)
	}
	return nil
}
func (f *fakeAffiliateReferralRepo) GetAffiliateReferral(ctx context.Context, id uuid.UUID) (*model.AffiliateReferral, error) {
	if f.getReferralByIDFn != nil {
		return f.getReferralByIDFn(ctx, id)
	}
	return nil, nil
}
func (f *fakeAffiliateReferralRepo) GetReferralByReferredUser(ctx context.Context, userID uuid.UUID) (*model.AffiliateReferral, error) {
	if f.getReferralByReferredUserFn != nil {
		return f.getReferralByReferredUserFn(ctx, userID)
	}
	return nil, nil
}
func (f *fakeAffiliateReferralRepo) ListReferralsByReferrer(ctx context.Context, referrerID uuid.UUID) ([]*model.AffiliateReferral, error) {
	if f.listReferralsByReferrerFn != nil {
		return f.listReferralsByReferrerFn(ctx, referrerID)
	}
	return nil, nil
}
func (f *fakeAffiliateReferralRepo) UpdateAffiliateReferral(ctx context.Context, r *model.AffiliateReferral) error {
	if f.updateReferralFn != nil {
		return f.updateReferralFn(ctx, r)
	}
	return nil
}
func (f *fakeAffiliateReferralRepo) CountReferralsByReferrer(ctx context.Context, referrerID uuid.UUID) (int64, error) {
	if f.countReferralsByReferrerFn != nil {
		return f.countReferralsByReferrerFn(ctx, referrerID)
	}
	return 0, nil
}

type fakeNotificationPrefRepo struct {
	upsertPreferenceFn func(context.Context, *model.NotificationPreference) error
	listPreferencesFn func(context.Context, uuid.UUID) ([]*model.NotificationPreference, error)
}

func (f *fakeNotificationPrefRepo) UpsertNotificationPreference(ctx context.Context, p *model.NotificationPreference) error {
	if f.upsertPreferenceFn != nil {
		return f.upsertPreferenceFn(ctx, p)
	}
	return nil
}
func (f *fakeNotificationPrefRepo) ListNotificationPreferences(ctx context.Context, userID uuid.UUID) ([]*model.NotificationPreference, error) {
	if f.listPreferencesFn != nil {
		return f.listPreferencesFn(ctx, userID)
	}
	return nil, nil
}

type fakeWalletCreditRepo struct {
	createCreditFn      func(context.Context, *model.WalletCredit) error
	getCreditByIDFn     func(context.Context, uuid.UUID) (*model.WalletCredit, error)
	listCreditsFn       func(context.Context, model.WalletCreditFilter) ([]*model.WalletCredit, int64, error)
	getTotalCreditsFn   func(context.Context, uuid.UUID, model.WalletCreditType) (decimal.Decimal, error)
}

func (f *fakeWalletCreditRepo) CreateWalletCredit(ctx context.Context, c *model.WalletCredit) error {
	if f.createCreditFn != nil {
		return f.createCreditFn(ctx, c)
	}
	return nil
}

func (f *fakeWalletCreditRepo) GetWalletCreditByID(ctx context.Context, id uuid.UUID) (*model.WalletCredit, error) {
	if f.getCreditByIDFn != nil {
		return f.getCreditByIDFn(ctx, id)
	}
	return nil, nil
}

func (f *fakeWalletCreditRepo) ListWalletCredits(ctx context.Context, filter model.WalletCreditFilter) ([]*model.WalletCredit, int64, error) {
	if f.listCreditsFn != nil {
		return f.listCreditsFn(ctx, filter)
	}
	return nil, 0, nil
}

func (f *fakeWalletCreditRepo) GetTotalCredits(ctx context.Context, userID uuid.UUID, creditType model.WalletCreditType) (decimal.Decimal, error) {
	if f.getTotalCreditsFn != nil {
		return f.getTotalCreditsFn(ctx, userID, creditType)
	}
	return decimal.Zero, nil
}

// --- Environment -----------------------------------------------------------

type testEnv struct {
	svc                *IdentityService
	userRepo           *fakeUserRepo
	sessionRepo        *fakeSessionRepo
	clientRepo         *fakeClientRepo
	authCodeRepo       *fakeAuthCodeRepo
	accessTokenRepo    *fakeAccessTokenRepo
	refreshTokenRepo   *fakeRefreshTokenRepo
	emailVerRepo       *fakeEmailVerRepo
	phoneVerRepo       *fakePhoneVerRepo
	passwordResRepo    *fakePasswordResRepo
	deviceRepo         *fakeDeviceRepo
	consentRepo        *fakeConsentRepo
	consentRecordRepo  *fakeConsentRecordRepo
	backupCodeRepo     *fakeBackupCodeRepo
	lockoutRepo        *fakeLockoutRepo
	loginAuditRepo     *fakeLoginAuditRepo
	apiKeyRepo         *fakeApiKeyRepo
	tenantRepo         *fakeTenantRepo
	addressRepo        *fakeAddressRepo
	membershipPlanRepo *fakeMembershipPlanRepo
	customerMembershipRepo *fakeCustomerMembershipRepo
	favoriteRepo       *fakeFavoriteRepo
	affiliateCodeRepo  *fakeAffiliateCodeRepo
	affiliateReferralRepo *fakeAffiliateReferralRepo
	notificationPrefRepo *fakeNotificationPrefRepo
	walletCreditRepo   *fakeWalletCreditRepo
}

func newTestEnv(t *testing.T) *testEnv {
	t.Helper()
	env := &testEnv{
		userRepo:              &fakeUserRepo{},
		sessionRepo:           &fakeSessionRepo{},
		clientRepo:            &fakeClientRepo{},
		authCodeRepo:          &fakeAuthCodeRepo{},
		accessTokenRepo:       &fakeAccessTokenRepo{},
		refreshTokenRepo:      &fakeRefreshTokenRepo{},
		emailVerRepo:          &fakeEmailVerRepo{},
		phoneVerRepo:          &fakePhoneVerRepo{},
		passwordResRepo:       &fakePasswordResRepo{},
		deviceRepo:            &fakeDeviceRepo{},
		consentRepo:           &fakeConsentRepo{},
		consentRecordRepo:     &fakeConsentRecordRepo{},
		backupCodeRepo:        &fakeBackupCodeRepo{},
		lockoutRepo:           &fakeLockoutRepo{},
		loginAuditRepo:        &fakeLoginAuditRepo{},
		apiKeyRepo:            &fakeApiKeyRepo{},
		tenantRepo:            &fakeTenantRepo{},
		addressRepo:           &fakeAddressRepo{},
		membershipPlanRepo:    &fakeMembershipPlanRepo{},
		customerMembershipRepo: &fakeCustomerMembershipRepo{},
		favoriteRepo:          &fakeFavoriteRepo{},
		affiliateCodeRepo:     &fakeAffiliateCodeRepo{},
		affiliateReferralRepo: &fakeAffiliateReferralRepo{},
		notificationPrefRepo:  &fakeNotificationPrefRepo{},
		walletCreditRepo:      &fakeWalletCreditRepo{},
	}
	logger := logging.New(logging.Config{Level: "error", Output: "stdout"})
	env.svc = NewIdentityService(
		env.userRepo,
		env.sessionRepo,
		env.clientRepo,
		env.authCodeRepo,
		env.accessTokenRepo,
		env.refreshTokenRepo,
		env.emailVerRepo,
		env.phoneVerRepo,
		env.passwordResRepo,
		env.deviceRepo,
		env.consentRepo,
		env.consentRecordRepo,
		env.backupCodeRepo,
		env.lockoutRepo,
		env.loginAuditRepo,
		env.apiKeyRepo,
		env.tenantRepo,
		env.addressRepo,
		env.membershipPlanRepo,
		env.customerMembershipRepo,
		env.favoriteRepo,
		env.affiliateCodeRepo,
		env.affiliateReferralRepo,
		env.notificationPrefRepo,
		env.walletCreditRepo,
		newTestKafkaProducer(t),
		&redis.Client{},
		logger,
	)
	return env
}

// --- Tests -----------------------------------------------------------------

func TestRegister(t *testing.T) {
	t.Parallel()

	t.Run("success", func(t *testing.T) {
		t.Parallel()
		env := newTestEnv(t)
		var created *model.User
		env.userRepo.createUserFn = func(_ context.Context, u *model.User) error {
			created = u
			return nil
		}

		u, err := env.svc.Register(context.Background(), "a@example.com", "+123", "password123", "A", "B")
		require.NoError(t, err)
		require.NotNil(t, u)
		assert.Equal(t, "a@example.com", u.Email)
		assert.Equal(t, "+123", u.Phone)
		assert.NotEmpty(t, u.PasswordHash)
		assert.NotEqual(t, "password123", u.PasswordHash)
		assert.True(t, u.IsActive)
		assert.False(t, u.EmailVerified)
		assert.Equal(t, []string{"user"}, u.Roles)
		assert.NotEqual(t, uuid.Nil, u.ID)
		assert.Same(t, u, created)
	})

	t.Run("duplicate_email", func(t *testing.T) {
		t.Parallel()
		env := newTestEnv(t)
		env.userRepo.getByEmailFn = func(_ context.Context, _ string) (*model.User, error) {
			return &model.User{ID: uuid.New()}, nil
		}
		_, err := env.svc.Register(context.Background(), "dup@example.com", "", "password123", "", "")
		require.Error(t, err)
		assert.Contains(t, err.Error(), "already exists")
	})

	t.Run("duplicate_phone", func(t *testing.T) {
		t.Parallel()
		env := newTestEnv(t)
		env.userRepo.getByPhoneFn = func(_ context.Context, _ string) (*model.User, error) {
			return &model.User{ID: uuid.New()}, nil
		}
		_, err := env.svc.Register(context.Background(), "new@example.com", "+999", "password123", "", "")
		require.Error(t, err)
		assert.Contains(t, err.Error(), "already exists")
	})

	t.Run("password_too_long", func(t *testing.T) {
		t.Parallel()
		env := newTestEnv(t)
		long := make([]byte, 100)
		for i := range long {
			long[i] = 'a'
		}
		_, err := env.svc.Register(context.Background(), "x@example.com", "", string(long), "", "")
		require.Error(t, err)
		assert.Contains(t, err.Error(), "hash password")
	})

	t.Run("create_error", func(t *testing.T) {
		t.Parallel()
		env := newTestEnv(t)
		env.userRepo.createUserFn = func(_ context.Context, _ *model.User) error {
			return errors.New("db down")
		}
		_, err := env.svc.Register(context.Background(), "x@example.com", "", "password123", "", "")
		require.Error(t, err)
		assert.Contains(t, err.Error(), "db down")
	})
}

func TestChangePassword(t *testing.T) {
	t.Parallel()

	hashed, err := bcryptHash("oldpassword")
	require.NoError(t, err)

	t.Run("user_not_found", func(t *testing.T) {
		t.Parallel()
		env := newTestEnv(t)
		err := env.svc.ChangePassword(context.Background(), uuid.New(), "old", "newpassword")
		require.Error(t, err)
		assert.Contains(t, err.Error(), "user not found")
	})

	t.Run("get_error", func(t *testing.T) {
		t.Parallel()
		env := newTestEnv(t)
		env.userRepo.getByIDFn = func(_ context.Context, _ uuid.UUID) (*model.User, error) {
			return nil, errors.New("boom")
		}
		err := env.svc.ChangePassword(context.Background(), uuid.New(), "old", "newpassword")
		require.Error(t, err)
	})

	t.Run("wrong_old_password", func(t *testing.T) {
		t.Parallel()
		env := newTestEnv(t)
		env.userRepo.getByIDFn = func(_ context.Context, _ uuid.UUID) (*model.User, error) {
			return &model.User{ID: uuid.New(), PasswordHash: hashed}, nil
		}
		err := env.svc.ChangePassword(context.Background(), uuid.New(), "wrong", "newpassword")
		require.Error(t, err)
		assert.Contains(t, err.Error(), "invalid credentials")
	})

	t.Run("success", func(t *testing.T) {
		t.Parallel()
		env := newTestEnv(t)
		var updated *model.User
		env.userRepo.getByIDFn = func(_ context.Context, _ uuid.UUID) (*model.User, error) {
			return &model.User{ID: uuid.New(), PasswordHash: hashed}, nil
		}
		env.userRepo.updateUserFn = func(_ context.Context, u *model.User) error {
			updated = u
			return nil
		}
		err := env.svc.ChangePassword(context.Background(), uuid.New(), "oldpassword", "newpassword")
		require.NoError(t, err)
		require.NotNil(t, updated)
		assert.NotEqual(t, hashed, updated.PasswordHash)
	})
}

func TestDeactivateUser(t *testing.T) {
	t.Parallel()

	t.Run("user_not_found", func(t *testing.T) {
		t.Parallel()
		env := newTestEnv(t)
		err := env.svc.DeactivateUser(context.Background(), uuid.New())
		require.Error(t, err)
	})

	t.Run("get_error", func(t *testing.T) {
		t.Parallel()
		env := newTestEnv(t)
		env.userRepo.getByIDFn = func(_ context.Context, _ uuid.UUID) (*model.User, error) {
			return nil, errors.New("boom")
		}
		err := env.svc.DeactivateUser(context.Background(), uuid.New())
		require.Error(t, err)
	})

	t.Run("success", func(t *testing.T) {
		t.Parallel()
		env := newTestEnv(t)
		id := uuid.New()
		var deactivated *model.User
		revoked := false
		env.userRepo.getByIDFn = func(_ context.Context, _ uuid.UUID) (*model.User, error) {
			return &model.User{ID: id, IsActive: true}, nil
		}
		env.userRepo.updateUserFn = func(_ context.Context, u *model.User) error {
			deactivated = u
			return nil
		}
		env.sessionRepo.revokeUserSessionsFn = func(_ context.Context, uid uuid.UUID) error {
			revoked = uid == id
			return nil
		}
		err := env.svc.DeactivateUser(context.Background(), id)
		require.NoError(t, err)
		assert.False(t, deactivated.IsActive)
		assert.True(t, revoked)
	})
}

func TestDeleteUser(t *testing.T) {
	t.Parallel()

	t.Run("revoke_error", func(t *testing.T) {
		t.Parallel()
		env := newTestEnv(t)
		env.sessionRepo.revokeUserSessionsFn = func(_ context.Context, _ uuid.UUID) error {
			return errors.New("revoke failed")
		}
		err := env.svc.DeleteUser(context.Background(), uuid.New())
		require.Error(t, err)
	})

	t.Run("success", func(t *testing.T) {
		t.Parallel()
		env := newTestEnv(t)
		id := uuid.New()
		deleted := false
		env.userRepo.deleteUserFn = func(_ context.Context, uid uuid.UUID) error {
			deleted = uid == id
			return nil
		}
		err := env.svc.DeleteUser(context.Background(), id)
		require.NoError(t, err)
		assert.True(t, deleted)
	})
}

func TestMFA(t *testing.T) {
	t.Parallel()

	t.Run("enable_success", func(t *testing.T) {
		t.Parallel()
		env := newTestEnv(t)
		var gotEnabled bool
		var gotSecret string
		env.userRepo.updateMFAFn = func(_ context.Context, _ uuid.UUID, enabled bool, secret string) error {
			gotEnabled = enabled
			gotSecret = secret
			return nil
		}
		secret, backupCodes, err := env.svc.EnableMFA(context.Background(), uuid.New())
		require.NoError(t, err)
		assert.NotEmpty(t, secret)
		assert.NotEmpty(t, backupCodes)
		assert.True(t, gotEnabled)
		assert.Equal(t, secret, gotSecret)
	})

	t.Run("enable_error", func(t *testing.T) {
		t.Parallel()
		env := newTestEnv(t)
		env.userRepo.updateMFAFn = func(_ context.Context, _ uuid.UUID, _ bool, _ string) error {
			return errors.New("mfa failed")
		}
		_, _, err := env.svc.EnableMFA(context.Background(), uuid.New())
		require.Error(t, err)
	})

	t.Run("disable", func(t *testing.T) {
		t.Parallel()
		env := newTestEnv(t)
		var gotEnabled bool
		var gotSecret string
		env.userRepo.updateMFAFn = func(_ context.Context, _ uuid.UUID, enabled bool, secret string) error {
			gotEnabled = enabled
			gotSecret = secret
			return nil
		}
		err := env.svc.DisableMFA(context.Background(), uuid.New())
		require.NoError(t, err)
		assert.False(t, gotEnabled)
		assert.Equal(t, "", gotSecret)
	})
}

func TestVerifyMFA(t *testing.T) {
	t.Parallel()

	t.Run("get_error", func(t *testing.T) {
		t.Parallel()
		env := newTestEnv(t)
		env.userRepo.getByIDFn = func(_ context.Context, _ uuid.UUID) (*model.User, error) {
			return nil, errors.New("boom")
		}
		ok, err := env.svc.VerifyMFA(context.Background(), uuid.New(), "123456")
		assert.False(t, ok)
		require.Error(t, err)
	})

	t.Run("not_enabled", func(t *testing.T) {
		t.Parallel()
		env := newTestEnv(t)
		ok, err := env.svc.VerifyMFA(context.Background(), uuid.New(), "123456")
		assert.False(t, ok)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "MFA not enabled")
	})

	t.Run("valid_six_digits", func(t *testing.T) {
		t.Parallel()
		env := newTestEnv(t)
		env.userRepo.getByIDFn = func(_ context.Context, _ uuid.UUID) (*model.User, error) {
			return &model.User{ID: uuid.New(), MFAEnabled: true}, nil
		}
		ok, err := env.svc.VerifyMFA(context.Background(), uuid.New(), "123456")
		require.NoError(t, err)
		assert.True(t, ok)
	})

	t.Run("wrong_length", func(t *testing.T) {
		t.Parallel()
		env := newTestEnv(t)
		env.userRepo.getByIDFn = func(_ context.Context, _ uuid.UUID) (*model.User, error) {
			return &model.User{ID: uuid.New(), MFAEnabled: true}, nil
		}
		ok, err := env.svc.VerifyMFA(context.Background(), uuid.New(), "123")
		require.NoError(t, err)
		assert.False(t, ok)
	})
}

func TestEmailVerification(t *testing.T) {
	t.Parallel()

	t.Run("create_success", func(t *testing.T) {
		t.Parallel()
		env := newTestEnv(t)
		tok, err := env.svc.CreateEmailVerification(context.Background(), uuid.New(), "a@example.com")
		require.NoError(t, err)
		assert.NotEmpty(t, tok.Token)
		assert.Equal(t, "a@example.com", tok.Email)
	})

	t.Run("create_error", func(t *testing.T) {
		t.Parallel()
		env := newTestEnv(t)
		env.emailVerRepo.createTokenFn = func(_ context.Context, _ *model.EmailVerificationToken) error {
			return errors.New("insert failed")
		}
		_, err := env.svc.CreateEmailVerification(context.Background(), uuid.New(), "a@example.com")
		require.Error(t, err)
	})

	t.Run("verify_invalid_token", func(t *testing.T) {
		t.Parallel()
		env := newTestEnv(t)
		err := env.svc.VerifyEmail(context.Background(), "nope")
		require.Error(t, err)
		assert.Contains(t, err.Error(), "invalid or expired token")
	})

	t.Run("verify_get_error", func(t *testing.T) {
		t.Parallel()
		env := newTestEnv(t)
		env.emailVerRepo.getTokenFn = func(_ context.Context, _ string) (*model.EmailVerificationToken, error) {
			return nil, errors.New("boom")
		}
		err := env.svc.VerifyEmail(context.Background(), "tok")
		require.Error(t, err)
	})

	t.Run("verify_update_error", func(t *testing.T) {
		t.Parallel()
		env := newTestEnv(t)
		env.emailVerRepo.getTokenFn = func(_ context.Context, _ string) (*model.EmailVerificationToken, error) {
			return &model.EmailVerificationToken{UserID: uuid.New()}, nil
		}
		env.userRepo.updateEmailVerifiedFn = func(_ context.Context, _ uuid.UUID, _ bool) error {
			return errors.New("update failed")
		}
		err := env.svc.VerifyEmail(context.Background(), "tok")
		require.Error(t, err)
	})

	t.Run("verify_success", func(t *testing.T) {
		t.Parallel()
		env := newTestEnv(t)
		uid := uuid.New()
		verified := false
		deleted := false
		env.emailVerRepo.getTokenFn = func(_ context.Context, _ string) (*model.EmailVerificationToken, error) {
			return &model.EmailVerificationToken{UserID: uid}, nil
		}
		env.userRepo.updateEmailVerifiedFn = func(_ context.Context, id uuid.UUID, v bool) error {
			verified = id == uid && v
			return nil
		}
		env.emailVerRepo.deleteTokenFn = func(_ context.Context, _ string) error {
			deleted = true
			return nil
		}
		err := env.svc.VerifyEmail(context.Background(), "tok")
		require.NoError(t, err)
		assert.True(t, verified)
		assert.True(t, deleted)
	})
}

func TestPhoneVerification(t *testing.T) {
	t.Parallel()

	t.Run("create_success", func(t *testing.T) {
		t.Parallel()
		env := newTestEnv(t)
		tok, err := env.svc.CreatePhoneVerification(context.Background(), uuid.New(), "+123")
		require.NoError(t, err)
		assert.Len(t, tok.Token, 6)
		assert.Equal(t, "+123", tok.Phone)
	})

	t.Run("create_error", func(t *testing.T) {
		t.Parallel()
		env := newTestEnv(t)
		env.phoneVerRepo.createTokenFn = func(_ context.Context, _ *model.PhoneVerificationToken) error {
			return errors.New("insert failed")
		}
		_, err := env.svc.CreatePhoneVerification(context.Background(), uuid.New(), "+123")
		require.Error(t, err)
	})

	t.Run("verify_invalid_token", func(t *testing.T) {
		t.Parallel()
		env := newTestEnv(t)
		err := env.svc.VerifyPhone(context.Background(), "nope")
		require.Error(t, err)
		assert.Contains(t, err.Error(), "invalid or expired token")
	})

	t.Run("verify_success", func(t *testing.T) {
		t.Parallel()
		env := newTestEnv(t)
		uid := uuid.New()
		verified := false
		env.phoneVerRepo.getTokenFn = func(_ context.Context, _ string) (*model.PhoneVerificationToken, error) {
			return &model.PhoneVerificationToken{UserID: uid}, nil
		}
		env.userRepo.updatePhoneVerifiedFn = func(_ context.Context, id uuid.UUID, v bool) error {
			verified = id == uid && v
			return nil
		}
		env.phoneVerRepo.deleteTokenFn = func(_ context.Context, _ string) error { return nil }
		err := env.svc.VerifyPhone(context.Background(), "tok")
		require.NoError(t, err)
		assert.True(t, verified)
	})
}

func TestPasswordReset(t *testing.T) {
	t.Parallel()

	t.Run("create_success", func(t *testing.T) {
		t.Parallel()
		env := newTestEnv(t)
		tok, err := env.svc.CreatePasswordReset(context.Background(), uuid.New())
		require.NoError(t, err)
		assert.NotEmpty(t, tok.Token)
	})

	t.Run("create_error", func(t *testing.T) {
		t.Parallel()
		env := newTestEnv(t)
		env.passwordResRepo.createTokenFn = func(_ context.Context, _ *model.PasswordResetToken) error {
			return errors.New("insert failed")
		}
		_, err := env.svc.CreatePasswordReset(context.Background(), uuid.New())
		require.Error(t, err)
	})

	t.Run("reset_invalid_token", func(t *testing.T) {
		t.Parallel()
		env := newTestEnv(t)
		err := env.svc.ResetPassword(context.Background(), "nope", "newpassword")
		require.Error(t, err)
	})

	t.Run("reset_get_error", func(t *testing.T) {
		t.Parallel()
		env := newTestEnv(t)
		env.passwordResRepo.getTokenFn = func(_ context.Context, _ string) (*model.PasswordResetToken, error) {
			return nil, errors.New("boom")
		}
		err := env.svc.ResetPassword(context.Background(), "tok", "newpassword")
		require.Error(t, err)
	})

	t.Run("reset_user_not_found", func(t *testing.T) {
		t.Parallel()
		env := newTestEnv(t)
		env.passwordResRepo.getTokenFn = func(_ context.Context, _ string) (*model.PasswordResetToken, error) {
			return &model.PasswordResetToken{UserID: uuid.New()}, nil
		}
		err := env.svc.ResetPassword(context.Background(), "tok", "newpassword")
		require.Error(t, err)
		assert.Contains(t, err.Error(), "user not found")
	})

	t.Run("reset_success", func(t *testing.T) {
		t.Parallel()
		env := newTestEnv(t)
		uid := uuid.New()
		var updated *model.User
		env.passwordResRepo.getTokenFn = func(_ context.Context, _ string) (*model.PasswordResetToken, error) {
			return &model.PasswordResetToken{UserID: uid}, nil
		}
		env.userRepo.getByIDFn = func(_ context.Context, id uuid.UUID) (*model.User, error) {
			return &model.User{ID: id, PasswordHash: "old"}, nil
		}
		env.userRepo.updateUserFn = func(_ context.Context, u *model.User) error {
			updated = u
			return nil
		}
		env.passwordResRepo.deleteTokenFn = func(_ context.Context, _ string) error { return nil }
		err := env.svc.ResetPassword(context.Background(), "tok", "newpassword")
		require.NoError(t, err)
		assert.NotEqual(t, "old", updated.PasswordHash)
	})
}

func TestDevices(t *testing.T) {
	t.Parallel()

	t.Run("register_success", func(t *testing.T) {
		t.Parallel()
		env := newTestEnv(t)
		d := &model.Device{DeviceID: "d1", Platform: "ios"}
		err := env.svc.RegisterDevice(context.Background(), d)
		require.NoError(t, err)
		assert.NotEqual(t, uuid.Nil, d.ID)
		assert.False(t, d.CreatedAt.IsZero())
	})

	t.Run("register_error", func(t *testing.T) {
		t.Parallel()
		env := newTestEnv(t)
		env.deviceRepo.createDeviceFn = func(_ context.Context, _ *model.Device) error {
			return errors.New("insert failed")
		}
		err := env.svc.RegisterDevice(context.Background(), &model.Device{})
		require.Error(t, err)
	})

	t.Run("get_device", func(t *testing.T) {
		t.Parallel()
		env := newTestEnv(t)
		env.deviceRepo.getDeviceFn = func(_ context.Context, _ uuid.UUID, _ string) (*model.Device, error) {
			return &model.Device{DeviceID: "d1"}, nil
		}
		d, err := env.svc.GetDevice(context.Background(), uuid.New(), "d1")
		require.NoError(t, err)
		assert.Equal(t, "d1", d.DeviceID)
	})

	t.Run("user_devices", func(t *testing.T) {
		t.Parallel()
		env := newTestEnv(t)
		env.deviceRepo.getUserDevicesFn = func(_ context.Context, _ uuid.UUID) ([]*model.Device, error) {
			return []*model.Device{{DeviceID: "a"}}, nil
		}
		ds, err := env.svc.GetUserDevices(context.Background(), uuid.New())
		require.NoError(t, err)
		assert.Len(t, ds, 1)
	})

	t.Run("update_device", func(t *testing.T) {
		t.Parallel()
		env := newTestEnv(t)
		called := false
		env.deviceRepo.updateDeviceFn = func(_ context.Context, _ *model.Device) error {
			called = true
			return nil
		}
		err := env.svc.UpdateDevice(context.Background(), &model.Device{})
		require.NoError(t, err)
		assert.True(t, called)
	})

	t.Run("delete_device", func(t *testing.T) {
		t.Parallel()
		env := newTestEnv(t)
		err := env.svc.DeleteDevice(context.Background(), uuid.New(), "d1")
		require.NoError(t, err)
	})
}

func TestConsents(t *testing.T) {
	t.Parallel()

	t.Run("grant_success", func(t *testing.T) {
		t.Parallel()
		env := newTestEnv(t)
		c := &model.Consent{UserID: uuid.New(), Type: "marketing"}
		err := env.svc.GrantConsent(context.Background(), c)
		require.NoError(t, err)
		assert.NotEqual(t, uuid.Nil, c.ID)
		assert.False(t, c.GrantedAt.IsZero())
	})

	t.Run("get_consent", func(t *testing.T) {
		t.Parallel()
		env := newTestEnv(t)
		env.consentRepo.getConsentFn = func(_ context.Context, _ uuid.UUID, _ string) (*model.Consent, error) {
			return &model.Consent{Type: "analytics"}, nil
		}
		c, err := env.svc.GetConsent(context.Background(), uuid.New(), "analytics")
		require.NoError(t, err)
		assert.Equal(t, "analytics", c.Type)
	})

	t.Run("update_consent", func(t *testing.T) {
		t.Parallel()
		env := newTestEnv(t)
		c := &model.Consent{ID: uuid.New(), UserID: uuid.New()}
		err := env.svc.UpdateConsent(context.Background(), c)
		require.NoError(t, err)
		assert.False(t, c.UpdatedAt.IsZero())
	})

	t.Run("revoke_consent", func(t *testing.T) {
		t.Parallel()
		env := newTestEnv(t)
		err := env.svc.RevokeConsent(context.Background(), uuid.New(), "marketing")
		require.NoError(t, err)
	})

	t.Run("user_consents", func(t *testing.T) {
		t.Parallel()
		env := newTestEnv(t)
		env.consentRepo.getUserConsentsFn = func(_ context.Context, _ uuid.UUID) ([]*model.Consent, error) {
			return []*model.Consent{{Type: "necessary"}}, nil
		}
		cs, err := env.svc.GetUserConsents(context.Background(), uuid.New())
		require.NoError(t, err)
		assert.Len(t, cs, 1)
	})
}

func TestOAuth2Flows(t *testing.T) {
	t.Parallel()

	clientID := uuid.New()
	userID := uuid.New()

	t.Run("create_authorization_code", func(t *testing.T) {
		t.Parallel()
		env := newTestEnv(t)
		code, err := env.svc.CreateAuthorizationCode(context.Background(), clientID, userID, "https://app/cb", []string{"openid"})
		require.NoError(t, err)
		assert.NotEmpty(t, code.Code)
		assert.Equal(t, clientID, code.ClientID)
		assert.Equal(t, []string{"openid"}, code.Scopes)
	})

	t.Run("create_authorization_code_error", func(t *testing.T) {
		t.Parallel()
		env := newTestEnv(t)
		env.authCodeRepo.createCodeFn = func(_ context.Context, _ *model.OAuth2AuthorizationCode) error {
			return errors.New("insert failed")
		}
		_, err := env.svc.CreateAuthorizationCode(context.Background(), clientID, userID, "https://app/cb", nil)
		require.Error(t, err)
	})

	t.Run("get_and_delete_authorization_code", func(t *testing.T) {
		t.Parallel()
		env := newTestEnv(t)
		env.authCodeRepo.getCodeFn = func(_ context.Context, _ string) (*model.OAuth2AuthorizationCode, error) {
			return &model.OAuth2AuthorizationCode{Code: "c"}, nil
		}
		code, err := env.svc.GetAuthorizationCode(context.Background(), "c")
		require.NoError(t, err)
		assert.Equal(t, "c", code.Code)

		err = env.svc.DeleteAuthorizationCode(context.Background(), "c")
		require.NoError(t, err)
	})

	t.Run("exchange_invalid_code", func(t *testing.T) {
		t.Parallel()
		env := newTestEnv(t)
		_, _, err := env.svc.ExchangeAuthorizationCode(context.Background(), "bad", "secret", "https://app/cb")
		require.Error(t, err)
	})

	t.Run("exchange_expired_code", func(t *testing.T) {
		t.Parallel()
		env := newTestEnv(t)
		env.authCodeRepo.getCodeFn = func(_ context.Context, _ string) (*model.OAuth2AuthorizationCode, error) {
			return &model.OAuth2AuthorizationCode{
				ClientID:    clientID,
				RedirectURI: "https://app/cb",
				ExpiresAt:   time.Now().Add(-time.Hour),
			}, nil
		}
		_, _, err := env.svc.ExchangeAuthorizationCode(context.Background(), "code", "secret", "https://app/cb")
		require.Error(t, err)
		assert.Contains(t, err.Error(), "expired")
	})

	t.Run("exchange_invalid_client", func(t *testing.T) {
		t.Parallel()
		env := newTestEnv(t)
		env.authCodeRepo.getCodeFn = func(_ context.Context, _ string) (*model.OAuth2AuthorizationCode, error) {
			return &model.OAuth2AuthorizationCode{
				ClientID:    clientID,
				RedirectURI: "https://app/cb",
				ExpiresAt:   time.Now().Add(time.Hour),
			}, nil
		}
		env.clientRepo.getClientFn = func(_ context.Context, _ uuid.UUID) (*model.OAuth2Client, error) {
			return nil, nil
		}
		_, _, err := env.svc.ExchangeAuthorizationCode(context.Background(), "code", "secret", "https://app/cb")
		require.Error(t, err)
	})

	secretHash := computeSecretHash("secret")
	t.Run("exchange_redirect_mismatch", func(t *testing.T) {
		t.Parallel()
		env := newTestEnv(t)
		env.authCodeRepo.getCodeFn = func(_ context.Context, _ string) (*model.OAuth2AuthorizationCode, error) {
			return &model.OAuth2AuthorizationCode{
				ClientID:    clientID,
				RedirectURI: "https://app/cb",
				ExpiresAt:   time.Now().Add(time.Hour),
			}, nil
		}
		env.clientRepo.getClientFn = func(_ context.Context, _ uuid.UUID) (*model.OAuth2Client, error) {
			return &model.OAuth2Client{ID: clientID, SecretHash: secretHash}, nil
		}
		_, _, err := env.svc.ExchangeAuthorizationCode(context.Background(), "code", "secret", "https://other/cb")
		require.Error(t, err)
		assert.Contains(t, err.Error(), "redirect")
	})

	t.Run("exchange_success", func(t *testing.T) {
		t.Parallel()
		env := newTestEnv(t)
		env.authCodeRepo.getCodeFn = func(_ context.Context, _ string) (*model.OAuth2AuthorizationCode, error) {
			return &model.OAuth2AuthorizationCode{
				ClientID:    clientID,
				UserID:      userID,
				RedirectURI: "https://app/cb",
				Scopes:      []string{"openid"},
				ExpiresAt:   time.Now().Add(time.Hour),
			}, nil
		}
		env.clientRepo.getClientFn = func(_ context.Context, id uuid.UUID) (*model.OAuth2Client, error) {
			return &model.OAuth2Client{ID: id, SecretHash: secretHash}, nil
		}
		env.authCodeRepo.deleteCodeFn = func(_ context.Context, _ string) error { return nil }
		env.accessTokenRepo.createTokenFn = func(_ context.Context, _ *model.OAuth2AccessToken) error { return nil }
		env.sessionRepo.createSessionFn = func(_ context.Context, _ *model.Session) error { return nil }

		access, refresh, err := env.svc.ExchangeAuthorizationCode(context.Background(), "code", "secret", "https://app/cb")
		require.NoError(t, err)
		assert.NotEmpty(t, access.Token)
		assert.NotEmpty(t, refresh.Token)
		assert.Equal(t, userID, refresh.UserID)
	})

	t.Run("exchange_delete_error", func(t *testing.T) {
		t.Parallel()
		env := newTestEnv(t)
		env.authCodeRepo.getCodeFn = func(_ context.Context, _ string) (*model.OAuth2AuthorizationCode, error) {
			return &model.OAuth2AuthorizationCode{
				ClientID:    clientID,
				RedirectURI: "https://app/cb",
				ExpiresAt:   time.Now().Add(time.Hour),
			}, nil
		}
		env.clientRepo.getClientFn = func(_ context.Context, id uuid.UUID) (*model.OAuth2Client, error) {
			return &model.OAuth2Client{ID: id, Secret: "secret"}, nil
		}
		env.authCodeRepo.deleteCodeFn = func(_ context.Context, _ string) error {
			return errors.New("delete failed")
		}
		_, _, err := env.svc.ExchangeAuthorizationCode(context.Background(), "code", "secret", "https://app/cb")
		require.Error(t, err)
	})

	t.Run("exchange_create_token_error", func(t *testing.T) {
		t.Parallel()
		env := newTestEnv(t)
		env.authCodeRepo.getCodeFn = func(_ context.Context, _ string) (*model.OAuth2AuthorizationCode, error) {
			return &model.OAuth2AuthorizationCode{
				ClientID:    clientID,
				RedirectURI: "https://app/cb",
				ExpiresAt:   time.Now().Add(time.Hour),
			}, nil
		}
		env.clientRepo.getClientFn = func(_ context.Context, id uuid.UUID) (*model.OAuth2Client, error) {
			return &model.OAuth2Client{ID: id, Secret: "secret"}, nil
		}
		env.authCodeRepo.deleteCodeFn = func(_ context.Context, _ string) error { return nil }
		env.accessTokenRepo.createTokenFn = func(_ context.Context, _ *model.OAuth2AccessToken) error {
			return errors.New("token insert failed")
		}
		_, _, err := env.svc.ExchangeAuthorizationCode(context.Background(), "code", "secret", "https://app/cb")
		require.Error(t, err)
	})
}

func TestRefreshAccessToken(t *testing.T) {
	t.Parallel()

	t.Run("invalid_token", func(t *testing.T) {
		t.Parallel()
		env := newTestEnv(t)
		_, _, err := env.svc.RefreshAccessToken(context.Background(), "nope")
		require.Error(t, err)
	})

	t.Run("expired_token", func(t *testing.T) {
		t.Parallel()
		env := newTestEnv(t)
		env.refreshTokenRepo.getTokenFn = func(_ context.Context, _ string) (*model.OAuth2RefreshToken, error) {
			return &model.OAuth2RefreshToken{ExpiresAt: time.Now().Add(-time.Hour)}, nil
		}
		_, _, err := env.svc.RefreshAccessToken(context.Background(), "tok")
		require.Error(t, err)
		assert.Contains(t, err.Error(), "expired")
	})

	t.Run("success", func(t *testing.T) {
		t.Parallel()
		env := newTestEnv(t)
		env.refreshTokenRepo.getTokenFn = func(_ context.Context, _ string) (*model.OAuth2RefreshToken, error) {
			return &model.OAuth2RefreshToken{
				UserID:    uuid.New(),
				ClientID:  uuid.New(),
				Scopes:    []string{"openid"},
				ExpiresAt: time.Now().Add(time.Hour),
				FamilyID:  uuid.New().String(),
			}, nil
		}
		tok, _, err := env.svc.RefreshAccessToken(context.Background(), "tok")
		require.NoError(t, err)
		assert.NotEmpty(t, tok.Token)
	})

	t.Run("create_token_error", func(t *testing.T) {
		t.Parallel()
		env := newTestEnv(t)
		env.sessionRepo.getSessionFn = func(_ context.Context, _ string) (*model.Session, error) {
			return &model.Session{UserID: uuid.New(), ExpiresAt: time.Now().Add(time.Hour)}, nil
		}
		env.accessTokenRepo.createTokenFn = func(_ context.Context, _ *model.OAuth2AccessToken) error {
			return errors.New("insert failed")
		}
		_, _, err := env.svc.RefreshAccessToken(context.Background(), "tok")
		require.Error(t, err)
	})

	t.Run("revoke_access_token", func(t *testing.T) {
		t.Parallel()
		env := newTestEnv(t)
		err := env.svc.RevokeAccessToken(context.Background(), "tok")
		require.NoError(t, err)
	})
}

func TestPassThroughMethods(t *testing.T) {
	t.Parallel()
	env := newTestEnv(t)
	ctx := context.Background()
	id := uuid.New()

	env.userRepo.getByIDFn = func(_ context.Context, uid uuid.UUID) (*model.User, error) {
		return &model.User{ID: uid}, nil
	}
	u, err := env.svc.GetUserByID(ctx, id)
	require.NoError(t, err)
	assert.Equal(t, id, u.ID)

	env.userRepo.getByEmailFn = func(_ context.Context, _ string) (*model.User, error) {
		return &model.User{Email: "e@x.com"}, nil
	}
	u, err = env.svc.GetUserByEmail(ctx, "e@x.com")
	require.NoError(t, err)
	assert.Equal(t, "e@x.com", u.Email)

	env.userRepo.getByPhoneFn = func(_ context.Context, _ string) (*model.User, error) {
		return &model.User{Phone: "+1"}, nil
	}
	u, err = env.svc.GetUserByPhone(ctx, "+1")
	require.NoError(t, err)
	assert.Equal(t, "+1", u.Phone)

	env.userRepo.updateUserFn = func(_ context.Context, uu *model.User) error { return nil }
	require.NoError(t, env.svc.UpdateUser(ctx, &model.User{ID: id}))

	env.userRepo.listUsersFn = func(_ context.Context, _ model.UserFilter) ([]*model.User, int64, error) {
		return []*model.User{{ID: id}}, 1, nil
	}
	users, total, err := env.svc.ListUsers(ctx, model.UserFilter{Page: 1, PageSize: 10})
	require.NoError(t, err)
	assert.Len(t, users, 1)
	assert.Equal(t, int64(1), total)

	env.sessionRepo.getSessionFn = func(_ context.Context, _ string) (*model.Session, error) {
		return &model.Session{ID: id}, nil
	}
	s, err := env.svc.GetSession(ctx, "tok")
	require.NoError(t, err)
	assert.Equal(t, id, s.ID)

	require.NoError(t, env.svc.RevokeSession(ctx, "tok"))
	require.NoError(t, env.svc.RevokeUserSessions(ctx, id))

	env.sessionRepo.getUserSessionsFn = func(_ context.Context, _ uuid.UUID) ([]*model.Session, error) {
		return []*model.Session{{ID: id}}, nil
	}
	ss, err := env.svc.GetUserSessions(ctx, id)
	require.NoError(t, err)
	assert.Len(t, ss, 1)

	env.clientRepo.createClientFn = func(_ context.Context, _ *model.OAuth2Client) error { return nil }
	cli := &model.OAuth2Client{Name: "app"}
	require.NoError(t, env.svc.CreateOAuth2Client(ctx, cli))
	assert.NotEqual(t, uuid.Nil, cli.ID)

	env.clientRepo.getClientFn = func(_ context.Context, cid uuid.UUID) (*model.OAuth2Client, error) {
		return &model.OAuth2Client{ID: cid}, nil
	}
	got, err := env.svc.GetOAuth2Client(ctx, id)
	require.NoError(t, err)
	assert.Equal(t, id, got.ID)

	env.clientRepo.updateClientFn = func(_ context.Context, _ *model.OAuth2Client) error { return nil }
	require.NoError(t, env.svc.UpdateOAuth2Client(ctx, &model.OAuth2Client{ID: id}))

	env.accessTokenRepo.getTokenFn = func(_ context.Context, _ string) (*model.OAuth2AccessToken, error) {
		return &model.OAuth2AccessToken{}, nil
	}
	env.accessTokenRepo.deleteTokenFn = func(_ context.Context, _ string) error { return nil }
	_, err = env.svc.GetAuthorizationCode(ctx, "x") // authCodeRepo default returns nil,nil
	require.NoError(t, err)
}

func TestGetAuthServiceAndAuthenticate(t *testing.T) {
	t.Parallel()

	hashed, err := bcryptHash("correct-password")
	require.NoError(t, err)

	t.Run("get_auth_service_not_nil", func(t *testing.T) {
		t.Parallel()
		env := newTestEnv(t)
		assert.NotNil(t, env.svc.GetAuthService())
	})

	t.Run("authenticate_success_email", func(t *testing.T) {
		t.Parallel()
		env := newTestEnv(t)
		uid := uuid.New()
		env.userRepo.getByEmailFn = func(_ context.Context, email string) (*model.User, error) {
			return &model.User{ID: uid, Email: email, PasswordHash: hashed, IsActive: true, Roles: []string{"user"}}, nil
		}
		env.userRepo.updateUserFn = func(_ context.Context, _ *model.User) error { return nil }
		env.sessionRepo.createSessionFn = func(_ context.Context, _ *model.Session) error { return nil }

		tokens, user, err := env.svc.GetAuthService().Authenticate(context.Background(), "a@example.com", "correct-password")
		require.NoError(t, err)
		require.NotNil(t, tokens)
		assert.NotEmpty(t, tokens.AccessToken)
		assert.NotEmpty(t, tokens.RefreshToken)
		assert.Equal(t, "Bearer", tokens.TokenType)
		assert.Equal(t, "a@example.com", user.Email)
	})

	t.Run("authenticate_success_phone", func(t *testing.T) {
		t.Parallel()
		env := newTestEnv(t)
		uid := uuid.New()
		env.userRepo.getByPhoneFn = func(_ context.Context, phone string) (*model.User, error) {
			return &model.User{ID: uid, Phone: phone, PasswordHash: hashed, IsActive: true}, nil
		}
		env.userRepo.updateUserFn = func(_ context.Context, _ *model.User) error { return nil }
		env.sessionRepo.createSessionFn = func(_ context.Context, _ *model.Session) error { return nil }

		tokens, _, err := env.svc.GetAuthService().Authenticate(context.Background(), "+123", "correct-password")
		require.NoError(t, err)
		assert.NotEmpty(t, tokens.AccessToken)
	})

	t.Run("authenticate_wrong_password", func(t *testing.T) {
		t.Parallel()
		env := newTestEnv(t)
		env.userRepo.getByEmailFn = func(_ context.Context, _ string) (*model.User, error) {
			return &model.User{ID: uuid.New(), PasswordHash: hashed, IsActive: true}, nil
		}
		_, _, err := env.svc.GetAuthService().Authenticate(context.Background(), "a@example.com", "wrong")
		require.Error(t, err)
	})

	t.Run("authenticate_inactive", func(t *testing.T) {
		t.Parallel()
		env := newTestEnv(t)
		env.userRepo.getByEmailFn = func(_ context.Context, _ string) (*model.User, error) {
			return &model.User{ID: uuid.New(), PasswordHash: hashed, IsActive: false}, nil
		}
		_, _, err := env.svc.GetAuthService().Authenticate(context.Background(), "a@example.com", "correct-password")
		require.Error(t, err)
	})

	t.Run("authenticate_not_found", func(t *testing.T) {
		t.Parallel()
		env := newTestEnv(t)
		_, _, err := env.svc.GetAuthService().Authenticate(context.Background(), "missing@example.com", "x")
		require.Error(t, err)
	})

	t.Run("authenticate_store_refresh_error", func(t *testing.T) {
		t.Parallel()
		env := newTestEnv(t)
		env.userRepo.getByEmailFn = func(_ context.Context, _ string) (*model.User, error) {
			return &model.User{ID: uuid.New(), PasswordHash: hashed, IsActive: true}, nil
		}
		env.sessionRepo.createSessionFn = func(_ context.Context, _ *model.Session) error {
			return errors.New("store failed")
		}
		_, _, err := env.svc.GetAuthService().Authenticate(context.Background(), "a@example.com", "correct-password")
		require.Error(t, err)
	})
}

func TestGetAuthServiceRefreshInvalid(t *testing.T) {
	t.Parallel()
	env := newTestEnv(t)
	_, err := env.svc.GetAuthService().RefreshTokens(context.Background(), "unknown")
	require.Error(t, err)
}

// bcryptHash is a small helper that hashes a password using the same cost the
// production code uses.
func bcryptHash(password string) (string, error) {
	h, err := bcrypt.GenerateFromPassword([]byte(password), 12)
	if err != nil {
		return "", err
	}
	return string(h), nil
}