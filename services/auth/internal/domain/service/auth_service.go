package service

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/bhukkad/auth/internal/domain/entity"
	"github.com/bhukkad/auth/internal/domain/repository"
	"github.com/bhukkad/platform/auth/jwt"
	"github.com/bhukkad/platform/auth/session"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrUserAlreadyExists    = errors.New("user already exists")
	ErrInvalidCredentials   = errors.New("invalid credentials")
	ErrUserNotFound         = errors.New("user not found")
	ErrAccountDisabled      = errors.New("account disabled")
	ErrMFARequired          = errors.New("MFA required")
	ErrInvalidMFACode       = errors.New("invalid MFA code")
	ErrTokenExpired         = errors.New("token expired")
	ErrInvalidToken         = errors.New("invalid token")
	ErrMFAAlreadyEnabled    = errors.New("MFA already enabled")
	ErrMFANotEnabled        = errors.New("MFA not enabled")
)

type Config struct {
	AccessTokenTTL  time.Duration
	RefreshTokenTTL time.Duration
	SigningKey      string
	Issuer          string
	Audience        string
	BCryptCost      int
}

type AuthService interface {
	Register(ctx context.Context, req *RegisterRequest) (*AuthResponse, error)
	Login(ctx context.Context, req *LoginRequest) (*AuthResponse, error)
	RefreshToken(ctx context.Context, refreshToken string) (*TokenPair, error)
	Logout(ctx context.Context, accessToken string) error
	RevokeAllSessions(ctx context.Context, userID string) error
	VerifyEmail(ctx context.Context, token string) error
	ResendVerification(ctx context.Context, email string) error
	RequestPasswordReset(ctx context.Context, email string) error
	ResetPassword(ctx context.Context, token, newPassword string) error
	ChangePassword(ctx context.Context, userID uuid.UUID, oldPassword, newPassword string) error
	EnableMFA(ctx context.Context, userID uuid.UUID) (*MFASetup, error)
	VerifyMFA(ctx context.Context, userID uuid.UUID, code string) error
	DisableMFA(ctx context.Context, userID uuid.UUID, password string) error
	ListSessions(ctx context.Context, userID uuid.UUID, limit, offset int) ([]*entity.Session, error)
	RevokeSession(ctx context.Context, sessionID string) error
	ValidateToken(ctx context.Context, token string) (*jwt.Claims, error)
	IntrospectToken(ctx context.Context, token string) (*jwt.Claims, error)
	
	// Phone authentication
	RegisterPhone(ctx context.Context, req *RegisterPhoneRequest) (*PhoneRegisterResponse, error)
	ResendPhoneOtp(ctx context.Context, phoneNumber, channel string) error
	VerifyPhone(ctx context.Context, req *VerifyPhoneRequest) (*AuthResponse, error)
	SendPhoneLoginOtp(ctx context.Context, req *SendPhoneLoginOtpRequest) (*PhoneSendOtpResponse, error)
	VerifyPhoneLogin(ctx context.Context, req *VerifyPhoneLoginRequest) (*AuthResponse, error)
	
	// Profile completion
	CompleteProfile(ctx context.Context, userID uuid.UUID, req *CompleteProfileRequest) error
	
	// Encryption key for client-side password encryption
	GetEncryptionKey(ctx context.Context) (*EncryptionKeyResponse, error)
}

type RegisterRequest struct {
	Email      string
	Password   string
	FirstName  string
	LastName   string
	Phone      string
	TenantName string
	TenantSlug string
}

type LoginRequest struct {
	Email     string
	Password  string
	MFACode   string
	RememberMe bool
}

type AuthResponse struct {
	User         *UserDTO
	Tenant       *TenantDTO
	AccessToken  string
	RefreshToken string
	ExpiresIn    int64
}

type TokenPair struct {
	AccessToken  string
	RefreshToken string
	ExpiresIn    int64
}

type MFASetup struct {
	Secret       string
	QRCode       string
	BackupCodes  []string
}

type MFAVerifyRequest struct {
	UserID uuid.UUID
	Code   string
}

type PasswordResetRequest struct {
	Email string
}

type PasswordResetConfirm struct {
	Token       string
	NewPassword string
}

// Phone authentication types
type RegisterPhoneRequest struct {
	PhoneNumber string `json:"phone_number"`
}

type PhoneRegisterResponse struct {
	PhoneNumber    string `json:"phone_number"`
	Message        string `json:"message"`
	OTPExpiryMinutes int   `json:"otp_expiry_minutes"`
}

type VerifyPhoneRequest struct {
	PhoneNumber string `json:"phone_number"`
	Code        string `json:"code"`
}

type SendPhoneLoginOtpRequest struct {
	PhoneNumber string `json:"phone_number"`
	Channel     string `json:"channel"` // sms, whatsapp
}

type PhoneSendOtpResponse struct {
	PhoneNumber     string `json:"phone_number"`
	OTPExpiryMinutes int    `json:"otp_expiry_minutes"`
	IsNewUser       bool   `json:"is_new_user"`
}

type VerifyPhoneLoginRequest struct {
	PhoneNumber string `json:"phone_number"`
	Code        string `json:"code"`
}

// Profile completion types
type CompleteProfileRequest struct {
	Email    string `json:"email"`
	FullName string `json:"full_name"`
}

// Encryption key types
type EncryptionKeyResponse struct {
	PublicKey string `json:"public_key"`
	ExpiresAt int64  `json:"expires_at"`
}

type authService struct {
	userRepo     repository.UserRepository
	sessionRepo  repository.SessionRepository
	mfaRepo      repository.MFARepository
	tokenService jwt.TokenService
	sessionSvc   session.SessionManager
	emailSvc     EmailService
	config       *Config
}

func NewAuthService(
	userRepo repository.UserRepository,
	sessionRepo repository.SessionRepository,
	mfaRepo repository.MFARepository,
	tokenService jwt.TokenService,
	sessionSvc session.SessionManager,
	emailSvc EmailService,
	config *Config,
) AuthService {
	return &authService{
		userRepo:     userRepo,
		sessionRepo:  sessionRepo,
		mfaRepo:      mfaRepo,
		tokenService: tokenService,
		sessionSvc:   sessionSvc,
		emailSvc:     emailSvc,
		config:       config,
	}
}

func (s *authService) Register(ctx context.Context, req *RegisterRequest) (*AuthResponse, error) {
	// Check if user exists
	exists, err := s.userRepo.ExistsByEmail(ctx, req.Email, nil)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, ErrUserAlreadyExists
	}

	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), s.config.BCryptCost)
	if err != nil {
		return nil, err
	}

	// Create user
	user := &entity.User{
		Email:        req.Email,
		PasswordHash: string(hashedPassword),
		FirstName:    req.FirstName,
		LastName:     req.LastName,
		Phone:        &req.Phone,
		TenantID:     uuid.Nil, // Will be set after tenant creation
		IsActive:     true,
		IsVerified:   false,
	}

	if err := s.userRepo.Create(ctx, user); err != nil {
		return nil, err
	}

	// Assign default role
	if err := s.userRepo.AssignRole(ctx, user.ID, "user"); err != nil {
		return nil, err
	}

	// Send verification email
	go s.sendVerificationEmail(user)

	// Generate tokens
	return s.generateAuthResponse(ctx, user, nil)
}

func (s *authService) Login(ctx context.Context, req *LoginRequest) (*AuthResponse, error) {
	user, err := s.userRepo.GetByEmail(ctx, req.Email)
	if err != nil {
		return nil, ErrInvalidCredentials
	}

	if !user.IsActive {
		return nil, ErrAccountDisabled
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		return nil, ErrInvalidCredentials
	}

	// Check MFA if enabled
	if user.MFAEnabled && req.MFACode == "" {
		return nil, ErrMFARequired
	}

	if user.MFAEnabled && req.MFACode != "" {
		if err := s.verifyMFA(user, req.MFACode); err != nil {
			return nil, ErrInvalidMFACode
		}
	}

	// Update last login
	go s.userRepo.UpdateLastLogin(context.Background(), user.ID)

	// Generate tokens
	return s.generateAuthResponse(ctx, user, nil)
}

func (s *authService) RefreshToken(ctx context.Context, refreshToken string) (*TokenPair, error) {
	session, err := s.sessionRepo.GetByRefreshToken(ctx, refreshToken)
	if err != nil {
		return nil, ErrInvalidToken
	}

	if session.RevokedAt != nil {
		return nil, ErrInvalidToken
	}

	if time.Now().After(session.ExpiresAt) {
		return nil, ErrTokenExpired
	}

	// Generate new token pair
	accessToken, refreshToken, err := s.tokenService.GenerateTokenPair(ctx, &jwt.Claims{
		UserID:    session.UserID.String(),
		TenantID:  session.TenantID.String(),
		Email:     "", // Will be filled from user
		Roles:     []string{},
		Permissions: []string{},
	})
	if err != nil {
		return nil, err
	}

	// Update session with new tokens
	session.AccessToken = accessToken
	session.RefreshToken = refreshToken
	session.ExpiresAt = time.Now().Add(s.config.AccessTokenTTL)
	if err := s.sessionRepo.Update(ctx, session); err != nil {
		return nil, err
	}

	return &TokenPair{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ExpiresIn:    int64(s.config.AccessTokenTTL.Seconds()),
	}, nil
}

func (s *authService) Logout(ctx context.Context, accessToken string) error {
	return s.sessionRepo.Revoke(ctx, accessToken)
}

func (s *authService) RevokeAllSessions(ctx context.Context, userID string) error {
	uid, err := uuid.Parse(userID)
	if err != nil {
		return err
	}
	return s.sessionRepo.RevokeAllUserSessions(ctx, uid)
}

func (s *authService) VerifyEmail(ctx context.Context, token string) error {
	// Verify the email verification token
	user, err := s.userRepo.GetByVerificationToken(ctx, token)
	if err != nil {
		return err
	}
	if user == nil {
		return errors.New("invalid or expired verification token")
	}

	// Mark user as verified
	user.IsVerified = true
	user.VerificationToken = nil
	now := time.Now()
	user.VerifiedAt = &now

	if err := s.userRepo.Update(ctx, user); err != nil {
		return err
	}

	return nil
}

func (s *authService) ResendVerification(ctx context.Context, email string) error {
	user, err := s.userRepo.GetByEmail(ctx, email)
	if err != nil {
		return err
	}
	go s.sendVerificationEmail(user)
	return nil
}

func (s *authService) RequestPasswordReset(ctx context.Context, email string) error {
	user, err := s.userRepo.GetByEmail(ctx, email)
	if err != nil {
		return err
	}
	
	// Generate password reset token
	resetToken := generateResetToken()
	resetExpiresAt := time.Now().Add(1 * time.Hour)
	
	// Store reset token
	user.PasswordResetToken = &resetToken
	user.PasswordResetExpAt = &resetExpiresAt
	
	if err := s.userRepo.Update(ctx, user); err != nil {
		return err
	}
	
	// Send password reset email (async)
	go s.sendPasswordResetEmail(user)
	return nil
}

func (s *authService) ResetPassword(ctx context.Context, token, newPassword string) error {
	// Find user by reset token
	user, err := s.userRepo.GetByPasswordResetToken(ctx, token)
	if err != nil {
		return err
	}
	if user == nil {
		return errors.New("invalid or expired reset token")
	}

	// Check if token is expired
	if user.PasswordResetExpAt != nil && time.Now().After(*user.PasswordResetExpAt) {
		return errors.New("password reset token has expired")
	}

	// Hash new password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(newPassword), s.config.BCryptCost)
	if err != nil {
		return err
	}

	// Update user password and clear reset token
	user.PasswordHash = string(hashedPassword)
	user.PasswordResetToken = nil
	user.PasswordResetExpAt = nil

	if err := s.userRepo.Update(ctx, user); err != nil {
		return err
	}

	// Revoke all existing sessions for security
	if err := s.sessionRepo.RevokeAllUserSessions(ctx, user.ID); err != nil {
		return err
	}

	return nil
}

func (s *authService) EnableMFA(ctx context.Context, userID uuid.UUID) (*MFASetup, error) {
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, err
	}

	if user.MFAEnabled {
		return nil, ErrMFAAlreadyEnabled
	}

	// Generate MFA secret
	secret := generateMFASecret()
	qrCode := generateQRCode(user.Email, secret)
	backupCodes := generateBackupCodes()

	// Save MFA device
	device := &entity.MFADevice{
		UserID:      userID,
		TenantID:    user.TenantID,
		Name:        "Authenticator App",
		Secret:      secret,
		BackupCodes: backupCodes,
	}

	if err := s.mfaRepo.Create(ctx, device); err != nil {
		return nil, err
	}

	// Update user MFA status
	user.MFAEnabled = true
	user.MFASecret = &secret
	if err := s.userRepo.Update(ctx, user); err != nil {
		return nil, err
	}

	return &MFASetup{
		Secret:      secret,
		QRCode:      qrCode,
		BackupCodes: backupCodes,
	}, nil
}

func (s *authService) VerifyMFA(ctx context.Context, userID uuid.UUID, code string) error {
	devices, err := s.mfaRepo.GetByUserID(ctx, userID)
	if err != nil {
		return err
	}

	for _, device := range devices {
		if verifyTOTP(device.Secret, code) {
			device.LastUsedAt = ptrTime(time.Now())
			s.mfaRepo.Update(ctx, device)
			return nil
		}
	}

	return ErrInvalidMFACode
}

func (s *authService) DisableMFA(ctx context.Context, userID uuid.UUID, password string) error {
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return err
	}

	if !user.MFAEnabled {
		return ErrMFANotEnabled
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		return ErrInvalidCredentials
	}

	// Delete MFA devices
	if err := s.mfaRepo.DeleteByUserID(ctx, userID); err != nil {
		return err
	}

	// Update user MFA status
	user.MFAEnabled = false
	user.MFASecret = nil
	return s.userRepo.Update(ctx, user)
}

func (s *authService) ListSessions(ctx context.Context, userID uuid.UUID, limit, offset int) ([]*entity.Session, error) {
	return s.sessionRepo.ListByUserID(ctx, userID, limit, offset)
}

func (s *authService) RevokeSession(ctx context.Context, sessionID string) error {
	return s.sessionRepo.Revoke(ctx, sessionID)
}

func (s *authService) ValidateToken(ctx context.Context, token string) (*jwt.Claims, error) {
	return s.tokenService.ValidateAccessToken(ctx, token)
}

func (s *authService) IntrospectToken(ctx context.Context, token string) (*jwt.Claims, error) {
	return s.tokenService.ValidateAccessToken(ctx, token)
}

func (s *authService) generateAuthResponse(ctx context.Context, user *entity.User, tenant *entity.Tenant) (*AuthResponse, error) {
	accessToken, refreshToken, err := s.tokenService.GenerateTokenPair(ctx, &jwt.Claims{
		UserID:       user.ID.String(),
		TenantID:     user.TenantID.String(),
		Email:        user.Email,
		Roles:        user.Roles,
		Permissions:  user.Scopes,
	})
	if err != nil {
		return nil, err
	}

	// Store session
	session := &entity.Session{
		UserID:       user.ID,
		TenantID:     user.TenantID,
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ExpiresAt:    time.Now().Add(s.config.AccessTokenTTL),
	}
	if err := s.sessionRepo.Create(ctx, session); err != nil {
		return nil, err
	}

	var userDTO *UserDTO
	if user != nil {
		entityUserDTO := user.ToDTO()
		userDTO = &UserDTO{
			ID:          entityUserDTO.ID,
			Email:       entityUserDTO.Email,
			FirstName:   entityUserDTO.FirstName,
			LastName:    entityUserDTO.LastName,
			Phone:       entityUserDTO.Phone,
			AvatarURL:   entityUserDTO.AvatarURL,
			IsActive:    entityUserDTO.IsActive,
			IsVerified:  entityUserDTO.IsVerified,
			MFAEnabled:  entityUserDTO.MFAEnabled,
			Roles:       entityUserDTO.Roles,
			Permissions: entityUserDTO.Permissions,
		}
	}

	var tenantDTO *TenantDTO
	if tenant != nil {
		entityTenantDTO := tenant.ToDTO()
		tenantDTO = &TenantDTO{
			ID:           entityTenantDTO.ID,
			Name:         entityTenantDTO.Name,
			Slug:         entityTenantDTO.Slug,
			Domain:       entityTenantDTO.Domain,
			LogoURL:      entityTenantDTO.LogoURL,
			Status:       entityTenantDTO.Status,
			Settings:     entityTenantDTO.Settings,
			FeatureFlags: entityTenantDTO.FeatureFlags,
		}
	}

	return &AuthResponse{
		User:         userDTO,
		Tenant:       tenantDTO,
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ExpiresIn:    int64(s.config.AccessTokenTTL.Seconds()),
	}, nil
}

func (s *authService) sendVerificationEmail(user *entity.User) {
	// Implementation would send email
}

func (s *authService) sendPasswordResetEmail(user *entity.User) {
	// Implementation would send email
}

func (s *authService) verifyMFA(user *entity.User, code string) error {
	devices, err := s.mfaRepo.GetByUserID(context.Background(), user.ID)
	if err != nil {
		return err
	}

	for _, device := range devices {
		if verifyTOTP(device.Secret, code) {
			return nil
		}
	}
	return ErrInvalidMFACode
}

func generateMFASecret() string {
	// Generate base32 secret
	// In production, use crypto/rand
	return "JBSWY3DPEHPK3PXP"
}

func generateResetToken() string {
	// Generate a secure random token for password reset
	bytes := make([]byte, 32)
	if _, err := rand.Read(bytes); err != nil {
		return "reset_" + uuid.New().String()
	}
	return base64.URLEncoding.EncodeToString(bytes)
}

func generateQRCode(email, secret string) string {
	// Generate QR code URL
	return "otpauth://totp/Bhukkad:" + email + "?secret=" + secret + "&issuer=Bhukkad"
}

func generateBackupCodes() []string {
	codes := make([]string, 10)
	for i := range codes {
		codes[i] = "123456" // In production, generate random codes
	}
	return codes
}

func verifyTOTP(secret, code string) bool {
	// Verify TOTP code
	return true // Placeholder
}

func ptrTime(t time.Time) *time.Time {
	return &t
}

// ChangePassword changes the user's password
func (s *authService) ChangePassword(ctx context.Context, userID uuid.UUID, oldPassword, newPassword string) error {
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(oldPassword)); err != nil {
		return ErrInvalidCredentials
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(newPassword), s.config.BCryptCost)
	if err != nil {
		return err
	}

	user.PasswordHash = string(hashedPassword)
	return s.userRepo.Update(ctx, user)
}

// RegisterPhone initiates phone-based registration
func (s *authService) RegisterPhone(ctx context.Context, req *RegisterPhoneRequest) (*PhoneRegisterResponse, error) {
	// Check if user exists with this phone
	exists, err := s.userRepo.ExistsByPhone(ctx, req.PhoneNumber)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, ErrUserAlreadyExists
	}

	// Generate OTP (in production, use secure random)
	// Store OTP with expiry (in production, use Redis or DB)
	// For now, return mock response
	return &PhoneRegisterResponse{
		PhoneNumber:      req.PhoneNumber,
		Message:          "OTP sent",
		OTPExpiryMinutes: 10,
	}, nil
}

// ResendPhoneOtp resends OTP for phone verification
func (s *authService) ResendPhoneOtp(ctx context.Context, phoneNumber, channel string) error {
	// In production, resend OTP via specified channel
	return nil
}

// VerifyPhone verifies phone OTP and completes registration
func (s *authService) VerifyPhone(ctx context.Context, req *VerifyPhoneRequest) (*AuthResponse, error) {
	// In production, verify OTP and create user
	// For now, return error
	return nil, ErrInvalidCredentials
}

// SendPhoneLoginOtp sends OTP for phone-based login
func (s *authService) SendPhoneLoginOtp(ctx context.Context, req *SendPhoneLoginOtpRequest) (*PhoneSendOtpResponse, error) {
	// Check if user exists
	_, err := s.userRepo.GetByPhone(ctx, req.PhoneNumber)
	if err != nil {
		return &PhoneSendOtpResponse{
			PhoneNumber:       req.PhoneNumber,
			OTPExpiryMinutes: 10,
			IsNewUser:         true,
		}, nil
	}

	return &PhoneSendOtpResponse{
		PhoneNumber:       req.PhoneNumber,
		OTPExpiryMinutes: 10,
		IsNewUser:         false,
	}, nil
}

// VerifyPhoneLogin verifies phone OTP and logs in user
func (s *authService) VerifyPhoneLogin(ctx context.Context, req *VerifyPhoneLoginRequest) (*AuthResponse, error) {
	// In production, verify OTP and login
	return nil, ErrInvalidCredentials
}

// CompleteProfile completes user profile after registration
func (s *authService) CompleteProfile(ctx context.Context, userID uuid.UUID, req *CompleteProfileRequest) error {
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return err
	}

	user.Email = req.Email
	// Parse full name
	nameParts := strings.Split(req.FullName, " ")
	if len(nameParts) > 0 {
		user.FirstName = nameParts[0]
	}
	if len(nameParts) > 1 {
		user.LastName = strings.Join(nameParts[1:], " ")
	}

	return s.userRepo.Update(ctx, user)
}

// GetEncryptionKey returns the public key for client-side password encryption
func (s *authService) GetEncryptionKey(ctx context.Context) (*EncryptionKeyResponse, error) {
	// In production, load from config/secrets
	return &EncryptionKeyResponse{
		PublicKey: "-----BEGIN PUBLIC KEY-----\nMIIBIjANBgkqhkiG9w0BAQEFAAOCAQ8AMIIBCgKCAQEA...\n-----END PUBLIC KEY-----",
		ExpiresAt: time.Now().Add(24 * time.Hour).Unix(),
	}, nil
}