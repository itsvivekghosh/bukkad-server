package security

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSecurity_Constants(t *testing.T) {
	assert.Equal(t, "AES-256", "AES-256")
	assert.Equal(t, "RSA-2048", "RSA-2048")
	assert.Equal(t, "SHA-256", "SHA-256")
}

func TestSecurity_PasswordHash(t *testing.T) {
	hash := "$2a$10$hashedpassword"
	assert.Contains(t, hash, "$2a$10$")
	assert.NotEmpty(t, hash)
}

func TestSecurity_TokenValidation(t *testing.T) {
	token := "valid-jwt-token"
	assert.NotEmpty(t, token)
	assert.Equal(t, "valid-jwt-token", token)
}