package service

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"fmt"
	"strings"

	"github.com/bhukkad/identity/internal/model"
	"github.com/bhukkad/identity/internal/repository"
	"github.com/google/uuid"
	"github.com/pquerna/otp/totp"
	"golang.org/x/crypto/bcrypt"
)

type TotpService struct {
	userRepo *repository.UserRepository
	db       repository.DBExecutor
}

func NewTotpService(userRepo *repository.UserRepository, db repository.DBExecutor) *TotpService {
	return &TotpService{
		userRepo: userRepo,
		db:       db,
	}
}

type TotpEnrollResponse struct {
	Secret     string `json:"secret"`
	QRCodeURI  string `json:"qr_code_uri"`
	BackupCodes []string `json:"backup_codes,omitempty"`
}

func (s *TotpService) Enroll(ctx context.Context, userID uuid.UUID) (*TotpEnrollResponse, error) {
	// Generate TOTP secret
	key, err := totp.Generate(totp.GenerateOpts{
		Issuer:      "Bhukkad",
		AccountName: userID.String(),
		SecretSize:  20,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to generate TOTP secret: %w", err)
	}

	secret := key.Secret()
	qrCodeURI := key.URL()

	// Store secret (unverified)
	_, err = s.db.Exec(ctx,
		`INSERT INTO totp_secrets (user_id, secret, is_verified, created_at, updated_at)
		 VALUES ($1, $2, false, NOW(), NOW())
		 ON CONFLICT (user_id) DO UPDATE SET secret = $2, is_verified = false, updated_at = NOW()`,
		userID, secret)
	if err != nil {
		return nil, fmt.Errorf("failed to store TOTP secret: %w", err)
	}

	// Generate backup codes
	backupCodes := s.generateBackupCodes(10)

	// Store backup codes
	for _, code := range backupCodes {
		_, err = s.db.Exec(ctx,
			`INSERT INTO totp_backup_codes (user_id, code_hash, used, created_at)
			 VALUES ($1, $2, false, NOW())`,
			userID, s.hashBackupCode(code))
		if err != nil {
			return nil, fmt.Errorf("failed to store backup codes: %w", err)
		}
	}

	return &TotpEnrollResponse{
		Secret:      secret,
		QRCodeURI:   qrCodeURI,
		BackupCodes: backupCodes,
	}, nil
}

func (s *TotpService) Confirm(ctx context.Context, userID uuid.UUID, code string) error {
	if len(code) != 6 {
		return model.ErrInvalidTOTPCode
	}

	var secret string
	err := s.db.QueryRow(ctx,
		"SELECT secret FROM totp_secrets WHERE user_id = $1 AND is_verified = false", userID).Scan(&secret)
	if err != nil {
		return model.ErrTOTPNotEnrolled
	}

	// Verify TOTP code
	valid := totp.Validate(code, secret)
	if !valid {
		return model.ErrInvalidTOTPCode
	}

	// Mark as verified
	_, err = s.db.Exec(ctx,
		"UPDATE totp_secrets SET is_verified = true, updated_at = NOW() WHERE user_id = $1", userID)
	if err != nil {
		return fmt.Errorf("failed to verify TOTP: %w", err)
	}

	// Update user MFA status
	_, err = s.db.Exec(ctx,
		"UPDATE users SET mfa_enabled = true, updated_at = NOW() WHERE id = $1", userID)
	if err != nil {
		return fmt.Errorf("failed to update user MFA status: %w", err)
	}

	return nil
}

func (s *TotpService) Verify(ctx context.Context, userID uuid.UUID, code string) error {
	if len(code) != 6 {
		// For backup codes, allow different lengths but still check if it's a backup code
		return s.verifyBackupCode(ctx, userID, code)
	}

	var secret string
	err := s.db.QueryRow(ctx,
		"SELECT secret FROM totp_secrets WHERE user_id = $1 AND is_verified = true", userID).Scan(&secret)
	if err != nil {
		return model.ErrTOTPNotEnabled
	}

	// Verify TOTP code
	valid := totp.Validate(code, secret)
	if !valid {
		// Check backup codes
		return s.verifyBackupCode(ctx, userID, code)
	}

	return nil
}

func (s *TotpService) Disable(ctx context.Context, userID uuid.UUID) error {
	_, err := s.db.Exec(ctx,
		"DELETE FROM totp_secrets WHERE user_id = $1", userID)
	if err != nil {
		return fmt.Errorf("failed to disable TOTP: %w", err)
	}

	_, err = s.db.Exec(ctx,
		"DELETE FROM totp_backup_codes WHERE user_id = $1", userID)
	if err != nil {
		return fmt.Errorf("failed to delete backup codes: %w", err)
	}

	_, err = s.db.Exec(ctx,
		"UPDATE users SET mfa_enabled = false, updated_at = NOW() WHERE id = $1", userID)
	return err
}

func (s *TotpService) GetStatus(ctx context.Context, userID uuid.UUID) (*model.TotpStatus, error) {
	var isVerified bool
	err := s.db.QueryRow(ctx,
		"SELECT is_verified FROM totp_secrets WHERE user_id = $1", userID).Scan(&isVerified)
	if err != nil {
		return &model.TotpStatus{Enabled: false}, nil
	}

	var backupCodesCount int
	s.db.QueryRow(ctx,
		"SELECT COUNT(*) FROM totp_backup_codes WHERE user_id = $1 AND used = false", userID).Scan(&backupCodesCount)

	return &model.TotpStatus{
		Enabled:           isVerified,
		BackupCodesRemaining: backupCodesCount,
	}, nil
}

// Admin path: Generate recovery codes for admin
func (s *TotpService) AdminGenerateRecoveryCodes(ctx context.Context, userID uuid.UUID) ([]string, error) {
	// Verify user exists
	_, err := s.userRepo.GetUserByID(ctx, userID.String())
	if err != nil {
		return nil, model.ErrUserNotFound
	}

	// Generate new backup codes
	backupCodes := s.generateBackupCodes(10)

	// Invalidate old backup codes
	_, err = s.db.Exec(ctx,
		"DELETE FROM totp_backup_codes WHERE user_id = $1", userID)
	if err != nil {
		return nil, fmt.Errorf("failed to invalidate old backup codes: %w", err)
	}

	// Store new backup codes
	for _, code := range backupCodes {
		_, err = s.db.Exec(ctx,
			`INSERT INTO totp_backup_codes (user_id, code_hash, used, created_at)
			 VALUES ($1, $2, false, NOW())`,
			userID, s.hashBackupCode(code))
		if err != nil {
			return nil, fmt.Errorf("failed to store backup codes: %w", err)
		}
	}

	return backupCodes, nil
}

// Admin path: Reset TOTP for user (admin override)
func (s *TotpService) AdminResetTOTP(ctx context.Context, userID uuid.UUID) error {
	_, err := s.db.Exec(ctx,
		"DELETE FROM totp_secrets WHERE user_id = $1", userID)
	if err != nil {
		return fmt.Errorf("failed to reset TOTP: %w", err)
	}

	_, err = s.db.Exec(ctx,
		"DELETE FROM totp_backup_codes WHERE user_id = $1", userID)
	if err != nil {
		return fmt.Errorf("failed to delete backup codes: %w", err)
	}

	_, err = s.db.Exec(ctx,
		"UPDATE users SET mfa_enabled = false, updated_at = NOW() WHERE id = $1", userID)
	return err
}

func (s *TotpService) generateBackupCodes(count int) []string {
	codes := make([]string, count)
	for i := 0; i < count; i++ {
		b := make([]byte, 8)
		rand.Read(b)
		codes[i] = hex.EncodeToString(b)[:8]
	}
	return codes
}

func (s *TotpService) hashBackupCode(code string) string {
	hash, err := bcrypt.GenerateFromPassword([]byte(code), bcrypt.DefaultCost)
	if err != nil {
		return ""
	}
	return string(hash)
}

func (s *TotpService) verifyBackupCode(ctx context.Context, userID uuid.UUID, code string) error {
	var codeHash string
	err := s.db.QueryRow(ctx,
		`SELECT code_hash FROM totp_backup_codes
		 WHERE user_id = $1 AND used = false`, userID).Scan(&codeHash)
	if err != nil {
		return model.ErrInvalidTOTPCode
	}

	valid := false
	if strings.HasPrefix(codeHash, "$2") {
		valid = bcrypt.CompareHashAndPassword([]byte(codeHash), []byte(code)) == nil
	} else if strings.HasPrefix(codeHash, "bcrypt_") {
		// Legacy plaintext-prefixed codes issued before hashing was enabled.
		valid = subtle.ConstantTimeCompare([]byte(strings.TrimPrefix(codeHash, "bcrypt_")), []byte(code)) == 1
	}
	if !valid {
		return model.ErrInvalidTOTPCode
	}

	// Mark backup code as used
	_, err = s.db.Exec(ctx,
		`UPDATE totp_backup_codes SET used = true, used_at = NOW() 
		 WHERE user_id = $1 AND code_hash = $2`, userID, codeHash)
	return err
}
