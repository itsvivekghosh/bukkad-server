package service

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base32"
	"encoding/hex"
	"fmt"
	"strings"
	"time"
)

// SHA256Hex returns the SHA-256 hex digest of a string.
func SHA256Hex(value string) string {
	hash := sha256.Sum256([]byte(value))
	return hex.EncodeToString(hash[:])
}

// GenerateReferralCode generates a referral code.
func GenerateReferralCode() string {
	b := make([]byte, 4)
	rand.Read(b)
	return "BK" + strings.ToUpper(hex.EncodeToString(b))
}

// GenerateResetToken generates a password reset token.
func GenerateResetToken() string {
	b := make([]byte, 32)
	rand.Read(b)
	return hex.EncodeToString(b)
}

// GenerateID generates a unique ID.
func GenerateID() string {
	return fmt.Sprintf("%d", time.Now().UnixNano())
}

// GenerateFamilyID generates a family ID for refresh tokens.
func GenerateFamilyID() string {
	b := make([]byte, 16)
	rand.Read(b)
	return hex.EncodeToString(b)
}

// Truncate truncates a string to max length.
func Truncate(s string, max int) string {
	if s == "" {
		return ""
	}
	s = strings.TrimSpace(s)
	if len(s) <= max {
		return s
	}
	return s[:max]
}

// GenerateAffiliateCode generates a base32 encoded affiliate code.
func GenerateAffiliateCode() string {
	b := make([]byte, 4)
	rand.Read(b)
	return "REF" + strings.ToUpper(hex.EncodeToString(b))
}

// GenerateTOTPSecret generates a base32 encoded TOTP secret.
func GenerateTOTPSecret() string {
	b := make([]byte, 20) // 160 bits for SHA-1, 20 bytes
	rand.Read(b)
	return base32.StdEncoding.EncodeToString(b)
}