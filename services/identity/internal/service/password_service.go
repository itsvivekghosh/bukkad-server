package service

import (
	"com.bhukkad/platform-lib/security"
)

// PasswordService handles password hashing and verification using platform-lib security.
type PasswordService struct {
	hasher *security.PasswordHasher
}

func NewPasswordService() *PasswordService {
	return &PasswordService{
		hasher: security.NewPasswordHasher(),
	}
}

// Hash hashes a raw password using Argon2id.
func (s *PasswordService) Hash(rawPassword string) (string, error) {
	if len(rawPassword) < 8 {
		return "", ErrPasswordTooWeak
	}
	return s.hasher.Hash(rawPassword)
}

// Verify verifies a raw password against a stored hash.
func (s *PasswordService) Verify(rawPassword, storedHash string) (bool, error) {
	if rawPassword == "" || storedHash == "" {
		return false, ErrInvalidPassword
	}
	return s.hasher.Verify(rawPassword, storedHash), nil
}

// ValidatePassword checks if a password meets minimum requirements.
func (s *PasswordService) ValidatePassword(password string) error {
	if len(password) < 8 {
		return ErrPasswordTooWeak
	}
	// Additional checks can be added here (uppercase, lowercase, digit, special char)
	return nil
}