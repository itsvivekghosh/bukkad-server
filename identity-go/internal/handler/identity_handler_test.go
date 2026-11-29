package handler

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"
	"unsafe"

	"github.com/bhukkad/identity-go/internal/model"
	"github.com/bhukkad/identity-go/internal/service"
	"github.com/bhukkad/platform-go/v2/auth"
	"github.com/bhukkad/platform-go/v2/kafka"
	"github.com/bhukkad/platform-go/v2/observability/logging"
	"github.com/bhukkad/platform-go/v2/observability/metrics"
	"github.com/bhukkad/platform-go/v2/observability/tracing"
	"github.com/bhukkad/platform-go/v2/redis"
	"github.com/gin-gonic/gin"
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

// setUnexported assigns val to an unexported struct field via reflection.
func setUnexported(field reflect.Value, val reflect.Value) {
	reflect.NewAt(field.Type(), unsafe.Pointer(field.UnsafeAddr())).Elem().Set(val)
}

// newTestKafkaProducer builds a *kafka.Producer whose unexported fields are
// populated via reflection so event publishing returns an error instead of
// panicking. See identity_service_test.go for the rationale.
func newTestKafkaProducer(t *testing.T) *kafka.Producer {
	t.Helper()
	p := &kafka.Producer{}
	rv := reflect.ValueOf(p).Elem()

	setUnexported(rv.FieldByName("metrics"), reflect.ValueOf(&kafka.ProducerMetrics{}))
	writer := &kafkaio.Writer{Addr: kafkaio.TCP("127.0.0.1:1"), Topic: "test"}
	setUnexported(rv.FieldByName("writer"), reflect.ValueOf(writer))

	return p
}

func bcryptHashForTest(password string) (string, error) {
	h, err := bcrypt.GenerateFromPassword([]byte(password), 12)
	if err != nil {
		return "", err
	}
	return string(h), nil
}

// --- Fakes (handler-level) -------------------------------------------------

type fakeUserRepo struct {
	createUserFn  func(context.Context, *model.User) error
	getByIDFn     func(context.Context, uuid.UUID) (*model.User, error)
	getByEmailFn  func(context.Context, string) (*model.User, error)
	getByPhoneFn  func(context.Context, string) (*model.User, error)
	updateUserFn  func(context.Context, *model.User) error
	deleteUserFn  func(context.Context, uuid.UUID) error
	listUsersFn   func(context.Context, model.UserFilter) ([]*model.User, int64, error)
	updateMFARecoveryCodesFn func(context.Context, uuid.UUID, []string) error
	getMFARecoveryCodesFn func(context.Context, uuid.UUID) ([]string, error)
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
func (f *fakeUserRepo) UpdateLastLogin(ctx context.Context, id uuid.UUID) error { return nil }
func (f *fakeUserRepo) UpdateMFA(ctx context.Context, id uuid.UUID, enabled bool, secret string) error {
	return nil
}
func (f *fakeUserRepo) UpdateEmailVerified(ctx context.Context, id uuid.UUID, verified bool) error {
	return nil
}
func (f *fakeUserRepo) UpdatePhoneVerified(ctx context.Context, id uuid.UUID, verified bool) error {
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
	createConsentFn   func(context.Context, *model.Consent) error
	getConsentFn      func(context.Context, uuid.UUID, string) (*model.Consent, error)
	updateConsentFn   func(context.Context, *model.Consent) error
	revokeConsentFn   func(context.Context, uuid.UUID, string) error
	getUserConsentsFn func(context.Context, uuid.UUID) ([]*model.Consent, error)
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

// --- Test harness ----------------------------------------------------------

type testHarness struct {
	handler    *IdentityHandler
	service    *service.IdentityService
	userRepo   *fakeUserRepo
	sessionRepo *fakeSessionRepo
	clientRepo *fakeClientRepo
	authCodeRepo *fakeAuthCodeRepo
	refreshTokenRepo *fakeRefreshTokenRepo
	emailVerRepo *fakeEmailVerRepo
	phoneVerRepo *fakePhoneVerRepo
	passwordResRepo *fakePasswordResRepo
	deviceRepo *fakeDeviceRepo
	consentRepo *fakeConsentRepo
	consentRecordRepo *fakeConsentRecordRepo
	backupCodeRepo *fakeBackupCodeRepo
	lockoutRepo *fakeLockoutRepo
	loginAuditRepo *fakeLoginAuditRepo
	apiKeyRepo *fakeApiKeyRepo
	tenantRepo *fakeTenantRepo
	addressRepo *fakeAddressRepo
	membershipPlanRepo *fakeMembershipPlanRepo
	customerMembershipRepo *fakeCustomerMembershipRepo
	favoriteRepo *fakeFavoriteRepo
	affiliateCodeRepo *fakeAffiliateCodeRepo
	affiliateReferralRepo *fakeAffiliateReferralRepo
	notificationPrefRepo *fakeNotificationPrefRepo
	walletCreditRepo *fakeWalletCreditRepo
}

var ginModeOnce sync.Once

func newTestHarness(t *testing.T) *testHarness {
	t.Helper()
	ginModeOnce.Do(func() { gin.SetMode(gin.TestMode) })

	h := &testHarness{
		userRepo:              &fakeUserRepo{},
		sessionRepo:           &fakeSessionRepo{},
		clientRepo:            &fakeClientRepo{},
		authCodeRepo:          &fakeAuthCodeRepo{},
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
	svc := service.NewIdentityService(
		h.userRepo,
		h.sessionRepo,
		h.clientRepo,
		h.authCodeRepo,
		&fakeAccessTokenRepo{},
		h.refreshTokenRepo,
		h.emailVerRepo,
		h.phoneVerRepo,
		h.passwordResRepo,
		h.deviceRepo,
		h.consentRepo,
		h.consentRecordRepo,
		h.backupCodeRepo,
		h.lockoutRepo,
		h.loginAuditRepo,
		h.apiKeyRepo,
		h.tenantRepo,
		h.addressRepo,
		h.membershipPlanRepo,
		h.customerMembershipRepo,
		h.favoriteRepo,
		h.affiliateCodeRepo,
		h.affiliateReferralRepo,
		h.notificationPrefRepo,
		h.walletCreditRepo,
		newTestKafkaProducer(t),
		&redis.Client{},
		logging.New(logging.Config{Level: "error", Output: "stdout"}),
	)
	h.service = svc

	m := metrics.New(metrics.Config{Enabled: true, Namespace: "test", Subsystem: "identity"})
	tracer, err := tracing.New(tracing.Config{Enabled: false})
	require.NoError(t, err)
	h.handler = NewIdentityHandler(svc, svc.GetAuthService(), m, tracer)

	return h
}

func (h *testHarness) router() *gin.Engine {
	r := gin.New()
	api := r.Group("/api/v1")
	h.handler.RegisterRoutes(api)
	return r
}

func doJSON(t *testing.T, r http.Handler, method, path string, body interface{}) *httptest.ResponseRecorder {
	t.Helper()
	var buf bytes.Buffer
	if body != nil {
		require.NoError(t, json.NewEncoder(&buf).Encode(body))
	}
	req := httptest.NewRequest(method, path, &buf)
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

// injectClaims wraps a handler so the supplied claims are present in the gin
// context, bypassing the auth middleware for unit testing protected handlers.
func injectClaims(claims *auth.Claims, next gin.HandlerFunc) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Set("claims", claims)
		next(c)
	}
}

func TestRegisterRoutes(t *testing.T) {
	h := newTestHarness(t)
	r := h.router()

	routes := r.Routes()
	got := make(map[string]bool, len(routes))
	for _, rt := range routes {
		got[rt.Method+" "+rt.Path] = true
	}

	for _, want := range []string{
		"POST /api/v1/auth/register",
		"POST /api/v1/auth/login",
		"POST /api/v1/auth/refresh",
		"POST /api/v1/auth/logout",
		"GET /api/v1/users/me",
		"PUT /api/v1/users/me",
		"POST /api/v1/users/change-password",
		"POST /api/v1/users/deactivate",
		"GET /api/v1/admin/users",
		"GET /api/v1/admin/users/:id",
		"DELETE /api/v1/admin/users/:id",
		"POST /api/v1/oauth2/authorize",
		"POST /api/v1/oauth2/token",
	} {
		assert.True(t, got[want], "missing route %s", want)
	}
}

func TestRegisterHandler(t *testing.T) {
	t.Parallel()

	t.Run("created", func(t *testing.T) {
		t.Parallel()
		h := newTestHarness(t)
		w := doJSON(t, h.router(), http.MethodPost, "/api/v1/auth/register", map[string]string{
			"email": "new@example.com", "password": "password123", "first_name": "New",
		})
		assert.Equal(t, http.StatusCreated, w.Code)
		var resp map[string]interface{}
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
		assert.Equal(t, "new@example.com", resp["email"])
		assert.Contains(t, resp, "id")
	})

	t.Run("bad_json", func(t *testing.T) {
		t.Parallel()
		h := newTestHarness(t)
		req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", strings.NewReader("not-json"))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		h.router().ServeHTTP(w, req)
		assert.Equal(t, http.StatusBadRequest, w.Code)
	})

	t.Run("missing_email", func(t *testing.T) {
		t.Parallel()
		h := newTestHarness(t)
		w := doJSON(t, h.router(), http.MethodPost, "/api/v1/auth/register", map[string]string{
			"password": "password123",
		})
		assert.Equal(t, http.StatusBadRequest, w.Code)
	})

	t.Run("invalid_email_format", func(t *testing.T) {
		t.Parallel()
		h := newTestHarness(t)
		w := doJSON(t, h.router(), http.MethodPost, "/api/v1/auth/register", map[string]string{
			"email": "not-an-email", "password": "password123",
		})
		assert.Equal(t, http.StatusBadRequest, w.Code)
	})

	t.Run("short_password", func(t *testing.T) {
		t.Parallel()
		h := newTestHarness(t)
		w := doJSON(t, h.router(), http.MethodPost, "/api/v1/auth/register", map[string]string{
			"email": "a@example.com", "password": "short",
		})
		assert.Equal(t, http.StatusBadRequest, w.Code)
	})

	t.Run("duplicate_email_service_error", func(t *testing.T) {
		t.Parallel()
		h := newTestHarness(t)
		h.userRepo.getByEmailFn = func(_ context.Context, _ string) (*model.User, error) {
			return &model.User{ID: uuid.New(), Email: "dup@example.com"}, nil
		}
		w := doJSON(t, h.router(), http.MethodPost, "/api/v1/auth/register", map[string]string{
			"email": "dup@example.com", "password": "password123",
		})
		assert.Equal(t, http.StatusBadRequest, w.Code)
	})
}

func TestLoginHandler(t *testing.T) {
	t.Parallel()

	t.Run("bad_json", func(t *testing.T) {
		t.Parallel()
		h := newTestHarness(t)
		w := doJSON(t, h.router(), http.MethodPost, "/api/v1/auth/login", map[string]string{})
		assert.Equal(t, http.StatusBadRequest, w.Code)
	})

	t.Run("unauthorized", func(t *testing.T) {
		t.Parallel()
		h := newTestHarness(t)
		w := doJSON(t, h.router(), http.MethodPost, "/api/v1/auth/login", map[string]string{
			"identifier": "missing@example.com", "password": "whatever",
		})
		assert.Equal(t, http.StatusUnauthorized, w.Code)
	})
}

func TestRefreshTokenHandler(t *testing.T) {
	t.Parallel()

	t.Run("bad_request", func(t *testing.T) {
		t.Parallel()
		h := newTestHarness(t)
		w := doJSON(t, h.router(), http.MethodPost, "/api/v1/auth/refresh", map[string]string{})
		assert.Equal(t, http.StatusBadRequest, w.Code)
	})

	t.Run("unauthorized", func(t *testing.T) {
		t.Parallel()
		h := newTestHarness(t)
		w := doJSON(t, h.router(), http.MethodPost, "/api/v1/auth/refresh", map[string]string{
			"refresh_token": "unknown",
		})
		assert.Equal(t, http.StatusUnauthorized, w.Code)
	})
}

func TestLogoutHandler(t *testing.T) {
	t.Parallel()

	t.Run("bad_request", func(t *testing.T) {
		t.Parallel()
		h := newTestHarness(t)
		w := doJSON(t, h.router(), http.MethodPost, "/api/v1/auth/logout", map[string]string{})
		assert.Equal(t, http.StatusBadRequest, w.Code)
	})

	t.Run("success", func(t *testing.T) {
		t.Parallel()
		h := newTestHarness(t)
		w := doJSON(t, h.router(), http.MethodPost, "/api/v1/auth/logout", map[string]string{
			"refresh_token": "some-token",
		})
		assert.Equal(t, http.StatusOK, w.Code)
		assert.Contains(t, w.Body.String(), "Logged out")
	})
}

// --- Test harness ----------------------------------------------------------

func TestGetProfileHandler(t *testing.T) {
	t.Parallel()

	t.Run("unauthorized_no_claims", func(t *testing.T) {
		t.Parallel()
		h := newTestHarness(t)
		// Build a router without the claim injector.
		r := gin.New()
		r.GET("/api/v1/users/me", h.handler.GetProfile)
		w := doJSON(t, r, http.MethodGet, "/api/v1/users/me", nil)
		assert.Equal(t, http.StatusUnauthorized, w.Code)
	})

	t.Run("invalid_user_id", func(t *testing.T) {
		t.Parallel()
		h := newTestHarness(t)
		r := gin.New()
		r.GET("/api/v1/users/me", injectClaims(&auth.Claims{UserID: "not-a-uuid"}, h.handler.GetProfile))
		w := doJSON(t, r, http.MethodGet, "/api/v1/users/me", nil)
		assert.Equal(t, http.StatusBadRequest, w.Code)
	})

	t.Run("not_found", func(t *testing.T) {
		t.Parallel()
		h := newTestHarness(t)
		r := gin.New()
		r.GET("/api/v1/users/me", injectClaims(&auth.Claims{UserID: uuid.NewString()}, h.handler.GetProfile))
		w := doJSON(t, r, http.MethodGet, "/api/v1/users/me", nil)
		assert.Equal(t, http.StatusNotFound, w.Code)
	})

	t.Run("ok", func(t *testing.T) {
		t.Parallel()
		h := newTestHarness(t)
		uid := uuid.New()
		h.userRepo.getByIDFn = func(_ context.Context, id uuid.UUID) (*model.User, error) {
			return &model.User{ID: id, Email: "me@example.com", IsActive: true}, nil
		}
		r := gin.New()
		r.GET("/api/v1/users/me", injectClaims(&auth.Claims{UserID: uid.String()}, h.handler.GetProfile))
		w := doJSON(t, r, http.MethodGet, "/api/v1/users/me", nil)
		assert.Equal(t, http.StatusOK, w.Code)
		assert.Contains(t, w.Body.String(), "me@example.com")
	})
}

func TestUpdateProfileHandler(t *testing.T) {
	t.Parallel()

	uid := uuid.New()

	t.Run("unauthorized", func(t *testing.T) {
		t.Parallel()
		h := newTestHarness(t)
		r := gin.New()
		r.PUT("/api/v1/users/me", h.handler.UpdateProfile)
		w := doJSON(t, r, http.MethodPut, "/api/v1/users/me", map[string]string{"first_name": "X"})
		assert.Equal(t, http.StatusUnauthorized, w.Code)
	})

	t.Run("invalid_user_id", func(t *testing.T) {
		t.Parallel()
		h := newTestHarness(t)
		r := gin.New()
		r.PUT("/api/v1/users/me", injectClaims(&auth.Claims{UserID: "bad"}, h.handler.UpdateProfile))
		w := doJSON(t, r, http.MethodPut, "/api/v1/users/me", map[string]string{"first_name": "X"})
		assert.Equal(t, http.StatusBadRequest, w.Code)
	})

	t.Run("bad_json", func(t *testing.T) {
		t.Parallel()
		h := newTestHarness(t)
		r := gin.New()
		r.PUT("/api/v1/users/me", injectClaims(&auth.Claims{UserID: uid.String()}, h.handler.UpdateProfile))
		req := httptest.NewRequest(http.MethodPut, "/api/v1/users/me", strings.NewReader("nope"))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		assert.Equal(t, http.StatusBadRequest, w.Code)
	})

	t.Run("not_found", func(t *testing.T) {
		t.Parallel()
		h := newTestHarness(t)
		r := gin.New()
		r.PUT("/api/v1/users/me", injectClaims(&auth.Claims{UserID: uid.String()}, h.handler.UpdateProfile))
		w := doJSON(t, r, http.MethodPut, "/api/v1/users/me", map[string]string{"first_name": "X"})
		assert.Equal(t, http.StatusNotFound, w.Code)
	})

	t.Run("ok", func(t *testing.T) {
		t.Parallel()
		h := newTestHarness(t)
		h.userRepo.getByIDFn = func(_ context.Context, id uuid.UUID) (*model.User, error) {
			return &model.User{ID: id, Email: "me@example.com"}, nil
		}
		h.userRepo.updateUserFn = func(_ context.Context, _ *model.User) error { return nil }
		r := gin.New()
		r.PUT("/api/v1/users/me", injectClaims(&auth.Claims{UserID: uid.String()}, h.handler.UpdateProfile))
		w := doJSON(t, r, http.MethodPut, "/api/v1/users/me", map[string]string{
			"first_name": "New", "last_name": "Name", "phone": "+1",
		})
		assert.Equal(t, http.StatusOK, w.Code)
		assert.Contains(t, w.Body.String(), "New")
	})

	t.Run("update_error", func(t *testing.T) {
		t.Parallel()
		h := newTestHarness(t)
		h.userRepo.getByIDFn = func(_ context.Context, id uuid.UUID) (*model.User, error) {
			return &model.User{ID: id}, nil
		}
		h.userRepo.updateUserFn = func(_ context.Context, _ *model.User) error {
			return errors.New("update failed")
		}
		r := gin.New()
		r.PUT("/api/v1/users/me", injectClaims(&auth.Claims{UserID: uid.String()}, h.handler.UpdateProfile))
		w := doJSON(t, r, http.MethodPut, "/api/v1/users/me", map[string]string{"first_name": "New"})
		assert.Equal(t, http.StatusInternalServerError, w.Code)
	})
}

func TestChangePasswordHandler(t *testing.T) {
	t.Parallel()
	uid := uuid.New()

	t.Run("unauthorized", func(t *testing.T) {
		t.Parallel()
		h := newTestHarness(t)
		r := gin.New()
		r.POST("/api/v1/users/change-password", h.handler.ChangePassword)
		w := doJSON(t, r, http.MethodPost, "/api/v1/users/change-password", map[string]string{})
		assert.Equal(t, http.StatusUnauthorized, w.Code)
	})

	t.Run("invalid_user_id", func(t *testing.T) {
		t.Parallel()
		h := newTestHarness(t)
		r := gin.New()
		r.POST("/api/v1/users/change-password", injectClaims(&auth.Claims{UserID: "bad"}, h.handler.ChangePassword))
		w := doJSON(t, r, http.MethodPost, "/api/v1/users/change-password", map[string]string{
			"old_password": "x", "new_password": "newpassword",
		})
		assert.Equal(t, http.StatusBadRequest, w.Code)
	})

	t.Run("bad_request", func(t *testing.T) {
		t.Parallel()
		h := newTestHarness(t)
		r := gin.New()
		r.POST("/api/v1/users/change-password", injectClaims(&auth.Claims{UserID: uid.String()}, h.handler.ChangePassword))
		w := doJSON(t, r, http.MethodPost, "/api/v1/users/change-password", map[string]string{
			"old_password": "x",
		})
		assert.Equal(t, http.StatusBadRequest, w.Code)
	})

	t.Run("service_error", func(t *testing.T) {
		t.Parallel()
		h := newTestHarness(t)
		r := gin.New()
		r.POST("/api/v1/users/change-password", injectClaims(&auth.Claims{UserID: uid.String()}, h.handler.ChangePassword))
		w := doJSON(t, r, http.MethodPost, "/api/v1/users/change-password", map[string]string{
			"old_password": "x", "new_password": "newpassword",
		})
		assert.Equal(t, http.StatusBadRequest, w.Code)
	})

	t.Run("ok", func(t *testing.T) {
		t.Parallel()
		h := newTestHarness(t)
		hashed, _ := bcryptHashForTest("oldpassword")
		h.userRepo.getByIDFn = func(_ context.Context, id uuid.UUID) (*model.User, error) {
			return &model.User{ID: id, PasswordHash: hashed}, nil
		}
		h.userRepo.updateUserFn = func(_ context.Context, _ *model.User) error { return nil }
		r := gin.New()
		r.POST("/api/v1/users/change-password", injectClaims(&auth.Claims{UserID: uid.String()}, h.handler.ChangePassword))
		w := doJSON(t, r, http.MethodPost, "/api/v1/users/change-password", map[string]string{
			"old_password": "oldpassword", "new_password": "newpassword",
		})
		assert.Equal(t, http.StatusOK, w.Code)
	})
}

func TestDeactivateAccountHandler(t *testing.T) {
	t.Parallel()
	uid := uuid.New()

	t.Run("unauthorized", func(t *testing.T) {
		t.Parallel()
		h := newTestHarness(t)
		r := gin.New()
		r.POST("/api/v1/users/deactivate", h.handler.DeactivateAccount)
		w := doJSON(t, r, http.MethodPost, "/api/v1/users/deactivate", nil)
		assert.Equal(t, http.StatusUnauthorized, w.Code)
	})

	t.Run("invalid_user_id", func(t *testing.T) {
		t.Parallel()
		h := newTestHarness(t)
		r := gin.New()
		r.POST("/api/v1/users/deactivate", injectClaims(&auth.Claims{UserID: "bad"}, h.handler.DeactivateAccount))
		w := doJSON(t, r, http.MethodPost, "/api/v1/users/deactivate", nil)
		assert.Equal(t, http.StatusBadRequest, w.Code)
	})

	t.Run("service_error", func(t *testing.T) {
		t.Parallel()
		h := newTestHarness(t)
		r := gin.New()
		r.POST("/api/v1/users/deactivate", injectClaims(&auth.Claims{UserID: uid.String()}, h.handler.DeactivateAccount))
		w := doJSON(t, r, http.MethodPost, "/api/v1/users/deactivate", nil)
		assert.Equal(t, http.StatusInternalServerError, w.Code)
	})

	t.Run("ok", func(t *testing.T) {
		t.Parallel()
		h := newTestHarness(t)
		h.userRepo.getByIDFn = func(_ context.Context, id uuid.UUID) (*model.User, error) {
			return &model.User{ID: id, IsActive: true}, nil
		}
		h.userRepo.updateUserFn = func(_ context.Context, _ *model.User) error { return nil }
		r := gin.New()
		r.POST("/api/v1/users/deactivate", injectClaims(&auth.Claims{UserID: uid.String()}, h.handler.DeactivateAccount))
		w := doJSON(t, r, http.MethodPost, "/api/v1/users/deactivate", nil)
		assert.Equal(t, http.StatusOK, w.Code)
	})
}

func TestAdminHandlers(t *testing.T) {
	t.Parallel()

	t.Run("list_users", func(t *testing.T) {
		t.Parallel()
		h := newTestHarness(t)
		r := gin.New()
		r.GET("/api/v1/admin/users", h.handler.ListUsers)
		w := doJSON(t, r, http.MethodGet, "/api/v1/admin/users", nil)
		assert.Equal(t, http.StatusOK, w.Code)
	})

	t.Run("get_user_bad_id", func(t *testing.T) {
		t.Parallel()
		h := newTestHarness(t)
		r := gin.New()
		r.GET("/api/v1/admin/users/:id", h.handler.GetUser)
		w := doJSON(t, r, http.MethodGet, "/api/v1/admin/users/not-a-uuid", nil)
		assert.Equal(t, http.StatusBadRequest, w.Code)
	})

	t.Run("get_user_not_found", func(t *testing.T) {
		t.Parallel()
		h := newTestHarness(t)
		r := gin.New()
		r.GET("/api/v1/admin/users/:id", h.handler.GetUser)
		w := doJSON(t, r, http.MethodGet, "/api/v1/admin/users/"+uuid.NewString(), nil)
		assert.Equal(t, http.StatusNotFound, w.Code)
	})

	t.Run("get_user_ok", func(t *testing.T) {
		t.Parallel()
		h := newTestHarness(t)
		id := uuid.New()
		h.userRepo.getByIDFn = func(_ context.Context, uid uuid.UUID) (*model.User, error) {
			return &model.User{ID: uid, Email: "admin@example.com"}, nil
		}
		r := gin.New()
		r.GET("/api/v1/admin/users/:id", h.handler.GetUser)
		w := doJSON(t, r, http.MethodGet, "/api/v1/admin/users/"+id.String(), nil)
		assert.Equal(t, http.StatusOK, w.Code)
		assert.Contains(t, w.Body.String(), "admin@example.com")
	})

	t.Run("delete_user_bad_id", func(t *testing.T) {
		t.Parallel()
		h := newTestHarness(t)
		r := gin.New()
		r.DELETE("/api/v1/admin/users/:id", h.handler.DeleteUser)
		w := doJSON(t, r, http.MethodDelete, "/api/v1/admin/users/nope", nil)
		assert.Equal(t, http.StatusBadRequest, w.Code)
	})

	t.Run("delete_user_ok", func(t *testing.T) {
		t.Parallel()
		h := newTestHarness(t)
		r := gin.New()
		r.DELETE("/api/v1/admin/users/:id", h.handler.DeleteUser)
		w := doJSON(t, r, http.MethodDelete, "/api/v1/admin/users/"+uuid.NewString(), nil)
		assert.Equal(t, http.StatusOK, w.Code)
	})
}

func TestAuthorizeHandler(t *testing.T) {
	t.Parallel()

	t.Run("missing_params", func(t *testing.T) {
		t.Parallel()
		h := newTestHarness(t)
		r := gin.New()
		r.POST("/api/v1/oauth2/authorize", h.handler.Authorize)
		w := doJSON(t, r, http.MethodPost, "/api/v1/oauth2/authorize", nil)
		assert.Equal(t, http.StatusBadRequest, w.Code)
	})

	t.Run("bad_client_id", func(t *testing.T) {
		t.Parallel()
		h := newTestHarness(t)
		r := gin.New()
		r.POST("/api/v1/oauth2/authorize", h.handler.Authorize)
		w := doJSON(t, r, http.MethodPost, "/api/v1/oauth2/authorize?client_id=nope&redirect_uri=https://app/cb&response_type=code", nil)
		assert.Equal(t, http.StatusBadRequest, w.Code)
	})

	t.Run("redirect_to_login_when_unauthenticated", func(t *testing.T) {
		t.Parallel()
		h := newTestHarness(t)
		r := gin.New()
		r.POST("/api/v1/oauth2/authorize", h.handler.Authorize)
		w := doJSON(t, r, http.MethodPost, "/api/v1/oauth2/authorize?client_id="+uuid.NewString()+"&redirect_uri=https://app/cb&response_type=code&scope=openid&state=xyz", nil)
		assert.Equal(t, http.StatusFound, w.Code)
		assert.Contains(t, w.Header().Get("Location"), "/login?")
	})

	t.Run("invalid_user_id", func(t *testing.T) {
		t.Parallel()
		h := newTestHarness(t)
		r := gin.New()
		r.POST("/api/v1/oauth2/authorize", func(c *gin.Context) {
			c.Set("user_id", "not-a-uuid")
			h.handler.Authorize(c)
		})
		w := doJSON(t, r, http.MethodPost, "/api/v1/oauth2/authorize?client_id="+uuid.NewString()+"&redirect_uri=https://app/cb&response_type=code", nil)
		assert.Equal(t, http.StatusBadRequest, w.Code)
	})

	t.Run("success_redirects_with_code", func(t *testing.T) {
		t.Parallel()
		h := newTestHarness(t)
		uid := uuid.New()
		r := gin.New()
		r.POST("/api/v1/oauth2/authorize", func(c *gin.Context) {
			c.Set("user_id", uid.String())
			h.handler.Authorize(c)
		})
		w := doJSON(t, r, http.MethodPost, "/api/v1/oauth2/authorize?client_id="+uuid.NewString()+"&redirect_uri=https://app/cb&response_type=code&scope=openid&state=xyz", nil)
		assert.Equal(t, http.StatusFound, w.Code)
		loc := w.Header().Get("Location")
		assert.Contains(t, loc, "code=")
		assert.Contains(t, loc, "state=xyz")
	})

	t.Run("create_code_error", func(t *testing.T) {
		t.Parallel()
		h := newTestHarness(t)
		uid := uuid.New()
		h.authCodeRepo.createCodeFn = func(_ context.Context, _ *model.OAuth2AuthorizationCode) error {
			return errors.New("insert failed")
		}
		r := gin.New()
		r.POST("/api/v1/oauth2/authorize", func(c *gin.Context) {
			c.Set("user_id", uid.String())
			h.handler.Authorize(c)
		})
		w := doJSON(t, r, http.MethodPost, "/api/v1/oauth2/authorize?client_id="+uuid.NewString()+"&redirect_uri=https://app/cb&response_type=code", nil)
		assert.Equal(t, http.StatusInternalServerError, w.Code)
	})
}

func TestTokenHandler(t *testing.T) {
	t.Parallel()

	form := func(values map[string]string) io.Reader {
		data := url.Values{}
		for k, v := range values {
			data.Set(k, v)
		}
		return strings.NewReader(data.Encode())
	}

	doForm := func(r http.Handler, path string, values map[string]string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPost, path, form(values))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		return w
	}

	t.Run("missing_grant_type", func(t *testing.T) {
		t.Parallel()
		h := newTestHarness(t)
		r := gin.New()
		r.POST("/api/v1/oauth2/token", h.handler.Token)
		w := doForm(r, "/api/v1/oauth2/token", map[string]string{})
		assert.Equal(t, http.StatusBadRequest, w.Code)
	})

	t.Run("unsupported_grant_type", func(t *testing.T) {
		t.Parallel()
		h := newTestHarness(t)
		r := gin.New()
		r.POST("/api/v1/oauth2/token", h.handler.Token)
		w := doForm(r, "/api/v1/oauth2/token", map[string]string{"grant_type": "weird"})
		assert.Equal(t, http.StatusBadRequest, w.Code)
	})

	t.Run("authorization_code_missing_params", func(t *testing.T) {
		t.Parallel()
		h := newTestHarness(t)
		r := gin.New()
		r.POST("/api/v1/oauth2/token", h.handler.Token)
		w := doForm(r, "/api/v1/oauth2/token", map[string]string{"grant_type": "authorization_code"})
		assert.Equal(t, http.StatusBadRequest, w.Code)
	})

	t.Run("authorization_code_invalid_grant", func(t *testing.T) {
		t.Parallel()
		h := newTestHarness(t)
		r := gin.New()
		r.POST("/api/v1/oauth2/token", h.handler.Token)
		w := doForm(r, "/api/v1/oauth2/token", map[string]string{
			"grant_type": "authorization_code", "code": "c", "client_id": "id",
			"client_secret": "s", "redirect_uri": "https://app/cb",
		})
		assert.Equal(t, http.StatusBadRequest, w.Code)
	})

	t.Run("authorization_code_success", func(t *testing.T) {
		t.Parallel()
		h := newTestHarness(t)
		clientID := uuid.New()
		secretHash := computeSecretHash("s")
		h.authCodeRepo.getCodeFn = func(_ context.Context, _ string) (*model.OAuth2AuthorizationCode, error) {
			return &model.OAuth2AuthorizationCode{
				ClientID: clientID, UserID: uuid.New(), RedirectURI: "https://app/cb",
				Scopes: []string{"openid"}, ExpiresAt: time.Now().Add(time.Hour),
			}, nil
		}
		h.clientRepo.getClientFn = func(_ context.Context, _ uuid.UUID) (*model.OAuth2Client, error) {
			return &model.OAuth2Client{ID: clientID, SecretHash: secretHash}, nil
		}
		r := gin.New()
		r.POST("/api/v1/oauth2/token", h.handler.Token)
		w := doForm(r, "/api/v1/oauth2/token", map[string]string{
			"grant_type": "authorization_code", "code": "c", "client_id": clientID.String(),
			"client_secret": "s", "redirect_uri": "https://app/cb",
		})
		assert.Equal(t, http.StatusOK, w.Code)
		assert.Contains(t, w.Body.String(), "access_token")
	})

	t.Run("refresh_token_missing_params", func(t *testing.T) {
		t.Parallel()
		h := newTestHarness(t)
		r := gin.New()
		r.POST("/api/v1/oauth2/token", h.handler.Token)
		w := doForm(r, "/api/v1/oauth2/token", map[string]string{
			"grant_type": "refresh_token", "refresh_token": "r",
		})
		assert.Equal(t, http.StatusBadRequest, w.Code)
	})

	t.Run("refresh_token_invalid_grant", func(t *testing.T) {
		t.Parallel()
		h := newTestHarness(t)
		r := gin.New()
		r.POST("/api/v1/oauth2/token", h.handler.Token)
		w := doForm(r, "/api/v1/oauth2/token", map[string]string{
			"grant_type": "refresh_token", "refresh_token": "r",
			"client_id": "id", "client_secret": "s",
		})
		assert.Equal(t, http.StatusBadRequest, w.Code)
	})

	t.Run("client_credentials_missing", func(t *testing.T) {
		t.Parallel()
		h := newTestHarness(t)
		r := gin.New()
		r.POST("/api/v1/oauth2/token", h.handler.Token)
		w := doForm(r, "/api/v1/oauth2/token", map[string]string{
			"grant_type": "client_credentials",
		})
		assert.Equal(t, http.StatusBadRequest, w.Code)
	})

	t.Run("client_credentials_bad_client_id", func(t *testing.T) {
		t.Parallel()
		h := newTestHarness(t)
		r := gin.New()
		r.POST("/api/v1/oauth2/token", h.handler.Token)
		w := doForm(r, "/api/v1/oauth2/token", map[string]string{
			"grant_type": "client_credentials", "client_id": "nope", "client_secret": "s",
		})
		assert.Equal(t, http.StatusBadRequest, w.Code)
	})

	t.Run("client_credentials_invalid", func(t *testing.T) {
		t.Parallel()
		h := newTestHarness(t)
		r := gin.New()
		r.POST("/api/v1/oauth2/token", h.handler.Token)
		w := doForm(r, "/api/v1/oauth2/token", map[string]string{
			"grant_type": "client_credentials", "client_id": uuid.NewString(), "client_secret": "wrong",
		})
		assert.Equal(t, http.StatusUnauthorized, w.Code)
	})

	t.Run("client_credentials_success", func(t *testing.T) {
		t.Parallel()
		h := newTestHarness(t)
		clientID := uuid.New()
		h.clientRepo.getBySecretHashFn = func(_ context.Context, _ string) (*model.OAuth2Client, error) {
			return &model.OAuth2Client{ID: clientID, Secret: "s"}, nil
		}
		r := gin.New()
		r.POST("/api/v1/oauth2/token", h.handler.Token)
		w := doForm(r, "/api/v1/oauth2/token", map[string]string{
			"grant_type": "client_credentials", "client_id": clientID.String(),
			"client_secret": "s", "scope": "read write",
		})
		assert.Equal(t, http.StatusOK, w.Code)
		assert.Contains(t, w.Body.String(), "access_token")
	})
}

func TestAuthMiddlewareRejectsMissingHeader(t *testing.T) {
	t.Parallel()
	h := newTestHarness(t)
	r := h.router()
	w := doJSON(t, r, http.MethodGet, "/api/v1/users/me", nil)
	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestAuthMiddlewareRejectsMalformedHeader(t *testing.T) {
	t.Parallel()
	h := newTestHarness(t)
	r := h.router()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/users/me", nil)
	req.Header.Set("Authorization", "Token abc")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	assert.Equal(t, http.StatusUnauthorized, w.Code)
}