package service

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base32"
	"fmt"
	"math"
	"strings"
	"time"

	"com.bhukkad/identity/internal/entity"
)

// TotpService handles TOTP MFA enrollment and verification (RFC 6238).
type TotpService struct {
	issuer       string
	digits       int
	period       int
	skew         int
	userRepo     UserRepository
	customerRepo CustomerRepository
	adminRepo    AdminRepository
}

type UserRepository interface {
	FindByID(ctx context.Context, id int64) (*entity.User, error)
	Update(ctx context.Context, u *entity.User) error
}

type CustomerRepository interface {
	FindByID(ctx context.Context, id int64) (*entity.Customer, error)
	Update(ctx context.Context, c *entity.Customer) error
}

type AdminRepository interface {
	FindByID(ctx context.Context, id int64) (*entity.Admin, error)
	Update(ctx context.Context, a *entity.Admin) error
}

type Enrollment struct {
	Secret     string `json:"secret"`
	OtpauthURI string `json:"otpauth_uri"`
}

func NewTotpService(
	issuer string,
	userRepo UserRepository,
	customerRepo CustomerRepository,
	adminRepo AdminRepository,
) *TotpService {
	return &TotpService{
		issuer:       issuer,
		digits:       6,
		period:       30,
		skew:         1,
		userRepo:     userRepo,
		customerRepo: customerRepo,
		adminRepo:    adminRepo,
	}
}

// Enroll generates a new TOTP secret for the user and returns the provisioning URI.
func (s *TotpService) Enroll(ctx context.Context, userID int64, email string) (*Enrollment, error) {
	secret := GenerateTOTPSecret()
	
	if err := s.storeSecret(ctx, userID, secret); err != nil {
		return nil, err
	}
	
	// Disable TOTP until confirmed
	user, err := s.userRepo.FindByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	user.TOTPEnabled = false
	user.TOTPConfirmedAt = nil
	if err := s.userRepo.Update(ctx, user); err != nil {
		return nil, err
	}

	otpauthURI := s.generateOtpauthURI(secret, email)
	return &Enrollment{
		Secret:     secret,
		OtpauthURI: otpauthURI,
	}, nil
}

// Confirm verifies a TOTP code and enables TOTP for the user.
func (s *TotpService) Confirm(ctx context.Context, userID int64, code string) error {
	secret, err := s.getSecret(ctx, userID)
	if err != nil {
		return err
	}
	if secret == "" {
		return ErrTOTPNotEnrolled
	}

	if !s.verifyCode(secret, code) {
		return ErrTOTPInvalidCode
	}

	user, err := s.userRepo.FindByID(ctx, userID)
	if err != nil {
		return err
	}
	now := time.Now().UTC()
	user.TOTPEnabled = true
	user.TOTPConfirmedAt = &now
	return s.userRepo.Update(ctx, user)
}

// IsRequired returns true if TOTP is enabled for the user.
func (s *TotpService) IsRequired(ctx context.Context, userID int64) (bool, error) {
	user, err := s.userRepo.FindByID(ctx, userID)
	if err != nil {
		// User not found - TOTP not required
		return false, nil
	}
	return user.TOTPEnabled, nil
}

// VerifyLoginCode verifies a TOTP code during login.
func (s *TotpService) VerifyLoginCode(ctx context.Context, userID int64, code string) (bool, error) {
	secret, err := s.getSecret(ctx, userID)
	if err != nil {
		return false, err
	}
	if secret == "" {
		return false, nil
	}
	return s.verifyCode(secret, code), nil
}

func (s *TotpService) getSecret(ctx context.Context, userID int64) (string, error) {
	// Try customer first
	customer, err := s.customerRepo.FindByID(ctx, userID)
	if err == nil && customer.TOTPSecret != "" {
		return customer.TOTPSecret, nil
	}
	// Try admin
	_, err = s.adminRepo.FindByID(ctx, userID)
	if err == nil {
		// Admin might not have TOTPSecret field, use a generic approach
		return "", ErrTOTPSecretMissing
	}
	return "", ErrTOTPSecretMissing
}

func (s *TotpService) storeSecret(ctx context.Context, userID int64, secret string) error {
	customer, err := s.customerRepo.FindByID(ctx, userID)
	if err == nil {
		customer.TOTPSecret = secret
		return s.customerRepo.Update(ctx, customer)
	}
	// Try admin (if applicable)
	return nil
}

func (s *TotpService) generateOtpauthURI(secret, email string) string {
	encodedSecret := base32.StdEncoding.EncodeToString([]byte(secret))
	encodedSecret = strings.TrimRight(encodedSecret, "=")
	return fmt.Sprintf("otpauth://totp/%s:%s?secret=%s&issuer=%s&algorithm=SHA256&digits=%d&period=%d",
		s.issuer, email, encodedSecret, s.issuer, s.digits, s.period)
}

func (s *TotpService) verifyCode(secret, code string) bool {
	if len(code) != s.digits {
		return false
	}
	expected := s.generateCode(secret, time.Now().Unix())
	return subtle.ConstantTimeCompare([]byte(expected), []byte(code)) == 1
}

func (s *TotpService) generateCode(secret string, timestamp int64) string {
	steps := timestamp / int64(s.period)
	return s.hotp(secret, steps)
}

func (s *TotpService) hotp(secret string, counter int64) string {
	key, err := base32.StdEncoding.DecodeString(strings.ToUpper(secret))
	if err != nil {
		return ""
	}

	counterBytes := make([]byte, 8)
	for i := 7; i >= 0; i-- {
		counterBytes[i] = byte(counter & 0xFF)
		counter >>= 8
	}

	mac := hmac.New(sha256.New, key)
	mac.Write(counterBytes)
	hash := mac.Sum(nil)

	offset := hash[len(hash)-1] & 0x0F
	truncated := int(hash[offset])&0x7F<<24 |
		int(hash[offset+1])&0xFF<<16 |
		int(hash[offset+2])&0xFF<<8 |
		int(hash[offset+3])&0xFF

	code := truncated % int(math.Pow10(s.digits))
	return fmt.Sprintf("%0*d", s.digits, code)
}