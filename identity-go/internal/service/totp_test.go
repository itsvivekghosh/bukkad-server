package service

import (
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// rfc6238Secret is the ASCII string "12345678901234567890" base32-encoded.
// It is the canonical secret from RFC 6238 Appendix B.
const rfc6238Secret = "GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ"

func TestTOTPCodeRFC6238Vectors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		secret string
		unix   int64
		digits int
		period uint32
		want   string
	}{
		{"t59_8digit", rfc6238Secret, 59, 8, 30, "94287082"},
		{"t1111111109_8digit", rfc6238Secret, 1111111109, 8, 30, "07081804"},
		{"t1234567890_8digit", rfc6238Secret, 1234567890, 8, 30, "89005924"},
		{"t2000000000_8digit", rfc6238Secret, 2000000000, 8, 30, "69279037"},
		{"t20000000000_8digit", rfc6238Secret, 20000000000, 8, 30, "65353130"},
	}

	for _, tc := range tests {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got, err := TOTPCode(tc.secret, time.Unix(tc.unix, 0), tc.digits, tc.period)
			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestTOTPCodeDefaults(t *testing.T) {
	t.Parallel()

	// digits=0 and period=0 must fall back to 6 and 30 respectively. The
	// 6-digit truncation of the t=59 vector is 287082 (SHA1, mod 10^6).
	got, err := TOTPCode(rfc6238Secret, time.Unix(59, 0), 0, 0)
	require.NoError(t, err)
	assert.Len(t, got, 6)
	assert.Equal(t, "287082", got)
}

func TestTOTPCodeInvalidSecret(t *testing.T) {
	t.Parallel()

	_, err := TOTPCode("not-valid-base32-!!!", time.Unix(59, 0), 6, 30)
	assert.Error(t, err)
}

func TestTOTPCodeLowercaseSecretAccepted(t *testing.T) {
	t.Parallel()

	// The implementation upper-cases the secret before decoding.
	got, err := TOTPCode(strings.ToLower(rfc6238Secret), time.Unix(59, 0), 8, 30)
	require.NoError(t, err)
	assert.Equal(t, "94287082", got)
}

func TestDefaultTOTPConfig(t *testing.T) {
	t.Parallel()

	cfg := DefaultTOTPConfig("bhukkad", "user@example.com")
	assert.Equal(t, "bhukkad", cfg.Issuer)
	assert.Equal(t, "user@example.com", cfg.Account)
	assert.Equal(t, 6, cfg.Digits)
	assert.Equal(t, uint32(30), cfg.Period)
	assert.Equal(t, uint32(1), cfg.Skew)
}

func TestGenerateTOTPSecret(t *testing.T) {
	t.Parallel()

	t.Run("default_length_when_non_positive", func(t *testing.T) {
		t.Parallel()
		for _, n := range []int{0, -5} {
			secret, err := GenerateTOTPSecret(n)
			require.NoError(t, err)
			assert.NotEmpty(t, secret)
			// 20 bytes -> base32 is 32 chars without padding.
			assert.Len(t, secret, 32)
			assert.NotContains(t, secret, "=")
		}
	})

	t.Run("explicit_length", func(t *testing.T) {
		t.Parallel()
		secret, err := GenerateTOTPSecret(10)
		require.NoError(t, err)
		// 10 bytes -> 16 base32 chars, no padding.
		assert.Len(t, secret, 16)
	})

	t.Run("uniqueness", func(t *testing.T) {
		t.Parallel()
		seen := make(map[string]struct{}, 100)
		for i := 0; i < 100; i++ {
			s, err := GenerateTOTPSecret(20)
			require.NoError(t, err)
			_, dup := seen[s]
			assert.False(t, dup, "generated duplicate secret %q", s)
			seen[s] = struct{}{}
		}
	})
}

func TestVerifyTOTP(t *testing.T) {
	t.Parallel()

	cfg := DefaultTOTPConfig("bhukkad", "user@example.com")
	now := time.Unix(1111111109, 0)

	validCode, err := TOTPCode(rfc6238Secret, now, cfg.Digits, cfg.Period)
	require.NoError(t, err)

	tests := []struct {
		name   string
		secret string
		code   string
		cfg    TOTPConfig
		now    time.Time
		want   bool
	}{
		{"valid", rfc6238Secret, validCode, cfg, now, true},
		{"valid_with_whitespace", rfc6238Secret, "  " + validCode + " ", cfg, now, true},
		{"empty_code", rfc6238Secret, "", cfg, now, false},
		{"whitespace_only", rfc6238Secret, "   ", cfg, now, false},
		{"wrong_code", rfc6238Secret, "00000000", cfg, now, false},
		{"wrong_length", rfc6238Secret, "12345", cfg, now, false},
		{"expired_outside_skew", rfc6238Secret, validCode, cfg, now.Add(5 * time.Minute), false},
		{"within_skew", rfc6238Secret, validCode, cfg, now.Add(time.Duration(cfg.Period) * time.Second), true},
		{"invalid_secret", "!!!notbase32!!!", validCode, cfg, now, false},
	}

	for _, tc := range tests {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tc.want, VerifyTOTP(tc.secret, tc.code, tc.cfg, tc.now))
		})
	}
}

func TestTOTPProvisioningURI(t *testing.T) {
	t.Parallel()

	cfg := DefaultTOTPConfig("bhukkad", "user@example.com")
	uri := TOTPProvisioningURI(rfc6238Secret, cfg)

	assert.True(t, strings.HasPrefix(uri, "otpauth://totp/"), "uri = %s", uri)
	assert.Contains(t, uri, "secret="+rfc6238Secret)
	assert.Contains(t, uri, "issuer=bhukkad")
	assert.Contains(t, uri, "digits=6")
	assert.Contains(t, uri, "period=30")
	assert.Contains(t, uri, "algorithm=SHA1")
	// Issuer and account are combined into the path label.
	assert.Contains(t, uri, "bhukkad:user@example.com")
}

func TestGenerateBackupCodes(t *testing.T) {
	t.Parallel()

	t.Run("defaults", func(t *testing.T) {
		t.Parallel()
		codes, err := GenerateBackupCodes(0, 0)
		require.NoError(t, err)
		assert.Len(t, codes, 10)
		for _, c := range codes {
			assert.Len(t, c, 13) // 8 bytes -> 13 base32 chars after upper-casing
			assert.Equal(t, strings.ToUpper(c), c)
		}
	})

	t.Run("explicit", func(t *testing.T) {
		t.Parallel()
		codes, err := GenerateBackupCodes(5, 10)
		require.NoError(t, err)
		require.Len(t, codes, 5)
		seen := make(map[string]struct{}, len(codes))
		for _, c := range codes {
			assert.Len(t, c, 16) // 10 bytes -> 16 base32 chars
			_, dup := seen[c]
			assert.False(t, dup, "duplicate backup code %q", c)
			seen[c] = struct{}{}
		}
	})
}

func TestI2A(t *testing.T) {
	t.Parallel()

	tests := []struct {
		in   int
		want string
	}{
		{0, "0"},
		{1, "1"},
		{9, "9"},
		{10, "10"},
		{12345, "12345"},
		{-1, "-1"},
		{-9999, "-9999"},
	}
	for _, tc := range tests {
		assert.Equal(t, tc.want, I2A(tc.in))
	}
}