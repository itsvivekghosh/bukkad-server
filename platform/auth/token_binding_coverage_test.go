package auth

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGenerateBindingHash(t *testing.T) {
	tests := []struct {
		name     string
		binding  *TokenBinding
		expected string
	}{
		{name: "nil", binding: nil, expected: ""},
		{name: "values", binding: &TokenBinding{DeviceFingerprint: "device", IPAddress: "127.0.0.1", UserAgent: "agent"}, expected: "bca9660a0fdc5150"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, GenerateBindingHash(tt.binding))
		})
	}
}

func TestValidateBinding(t *testing.T) {
	binding := CreateBinding("device", "127.0.0.1", "agent")
	hash := GenerateBindingHash(binding)

	tests := []struct {
		name       string
		storedHash string
		current    *TokenBinding
		expected   bool
	}{
		{name: "not configured", current: binding, expected: true},
		{name: "missing current", storedHash: hash, expected: true},
		{name: "matches", storedHash: hash, current: binding, expected: true},
		{name: "differs", storedHash: "different", current: binding, expected: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, ValidateBinding(tt.storedHash, tt.current))
		})
	}
}
