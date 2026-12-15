package auth

import (
	"crypto/sha256"
	"encoding/hex"
	"time"
)

// TokenBinding represents device/IP binding information for tokens
type TokenBinding struct {
	DeviceFingerprint string    `json:"dfp"`
	IPAddress         string    `json:"ip"`
	UserAgent         string    `json:"ua"`
	CreatedAt         time.Time `json:"iat"`
}

// GenerateBindingHash creates a hash of the binding information for privacy
func GenerateBindingHash(binding *TokenBinding) string {
	if binding == nil {
		return ""
	}
	data := binding.DeviceFingerprint + binding.IPAddress + binding.UserAgent
	hash := sha256.Sum256([]byte(data))
	return hex.EncodeToString(hash[:8])
}

// ValidateBinding checks if the token binding matches the current request binding
func ValidateBinding(storedHash string, currentBinding *TokenBinding) bool {
	if storedHash == "" || currentBinding == nil {
		return true // No binding configured or no current binding to check
	}
	expectedHash := GenerateBindingHash(currentBinding)
	return storedHash == expectedHash
}

// CreateBinding creates a TokenBinding from request data
func CreateBinding(deviceFingerprint, ipAddress, userAgent string) *TokenBinding {
	return &TokenBinding{
		DeviceFingerprint: deviceFingerprint,
		IPAddress:         ipAddress,
		UserAgent:         userAgent,
		CreatedAt:         time.Now(),
	}
}

// ValidateBindingAny reports whether storedHash matches any candidate binding.
// Used to accept fingerprint-only bindings (mobile clients whose IP/UA change)
// as well as full bindings.
func ValidateBindingAny(storedHash string, candidates ...*TokenBinding) bool {
	if storedHash == "" {
		return true
	}
	for _, c := range candidates {
		if c != nil && GenerateBindingHash(c) == storedHash {
			return true
		}
	}
	return false
}
