package pkg

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGenerateID(t *testing.T) {
	id1 := GenerateID()
	id2 := GenerateID()

	require.NotEmpty(t, id1)
	require.NotEmpty(t, id2)
	assert.NotEqual(t, id1, id2)
	assert.Len(t, id1, 32) // 16 bytes = 32 hex chars
}

func TestValidateEmail(t *testing.T) {
	testCases := []struct {
		email     string
		expected  bool
	}{
		{"test@example.com", true},
		{"user.name@domain.org", true},
		{"user+tag@example.co.uk", true},
		{"user@sub.domain.com", true},
		{"invalid", false},
		{"@example.com", false},
		{"test@", false},
		{"test@.com", false},
		{"", false},
		{"test@domain", false},
	}

	for _, tc := range testCases {
		result := ValidateEmail(tc.email)
		assert.Equal(t, tc.expected, result, "email: %s", tc.email)
	}
}

func TestValidatePhone(t *testing.T) {
	testCases := []struct {
		phone    string
		expected bool
	}{
		{"+1234567890", true},
		{"+447911123456", true},
		{"+819012345678", true},
		{"1234567890", false},        // Missing +
		{"+0123456789", false},       // Invalid country code
		{"+1", false},                // Too short (only country code)
		{"++1234567890", false},      // Double +
		{"", false},
	}

	for _, tc := range testCases {
		result := ValidatePhone(tc.phone)
		assert.Equal(t, tc.expected, result, "phone: %s", tc.phone)
	}
}

func TestSanitizeString(t *testing.T) {
	testCases := []struct {
		input    string
		expected string
	}{
		{"  hello  ", "hello"},
		{"\t\nhello\n\t", "hello"},
		{"hello", "hello"},
		{"", ""},
		{"  ", ""},
	}

	for _, tc := range testCases {
		result := SanitizeString(tc.input)
		assert.Equal(t, tc.expected, result, "input: %q", tc.input)
	}
}

func TestTruncateString(t *testing.T) {
	testCases := []struct {
		input    string
		maxLen   int
		expected string
	}{
		{"hello world", 20, "hello world"},
		{"hello world", 8, "hello..."},
		{"hi", 5, "hi"},
		{"", 10, ""},
		{"exactlyten", 10, "exactlyten"},
		{"elevenchars", 10, "elevenc..."},
	}

	for _, tc := range testCases {
		result := TruncateString(tc.input, tc.maxLen)
		assert.Equal(t, tc.expected, result, "input: %q, maxLen: %d", tc.input, tc.maxLen)
	}
}

func TestParseDuration(t *testing.T) {
	testCases := []struct {
		input    string
		expected string
		hasError bool
	}{
		{"1s", "1s", false},
		{"1m", "1m0s", false},
		{"1h", "1h0m0s", false},
		{"1h30m", "1h30m0s", false},
		{"invalid", "", true},
		{"", "", true},
	}

	for _, tc := range testCases {
		result, err := ParseDuration(tc.input)
		if tc.hasError {
			assert.Error(t, err, "input: %s", tc.input)
		} else {
			require.NoError(t, err, "input: %s", tc.input)
			assert.Equal(t, tc.expected, result.String(), "input: %s", tc.input)
		}
	}
}