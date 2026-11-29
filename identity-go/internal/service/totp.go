package service

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha1"
	"crypto/subtle"
	"encoding/base32"
	"encoding/binary"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"
)

// ErrTOTPInvalid is returned when a TOTP code does not match.
var ErrTOTPInvalid = errors.New("invalid mfa code")

// TOTPConfig controls TOTP generation and verification.
type TOTPConfig struct {
	Issuer      string
	Account     string
	Digits      int
	Period      uint32
	Skew        uint32
}

// DefaultTOTPConfig returns RFC 6238 defaults (6 digits, 30s period, 1 skew).
func DefaultTOTPConfig(issuer, account string) TOTPConfig {
	return TOTPConfig{
		Issuer:  issuer,
		Account: account,
		Digits:  6,
		Period:  30,
		Skew:    1,
	}
}

// GenerateTOTPSecret returns a base32-encoded random secret. length is the
// number of random bytes (10 => 80-bit secret, 20 => 160-bit secret).
func GenerateTOTPSecret(length int) (string, error) {
	if length <= 0 {
		length = 20
	}
	buf := make([]byte, length)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("generate totp secret: %w", err)
	}
	return strings.TrimRight(base32.StdEncoding.EncodeToString(buf), "="), nil
}

// TOTPCode computes the TOTP code for the given secret at time t.
func TOTPCode(secret string, t time.Time, digits int, period uint32) (string, error) {
	if digits == 0 {
		digits = 6
	}
	if period == 0 {
		period = 30
	}
	key, err := base32.StdEncoding.WithPadding(base32.NoPadding).DecodeString(strings.ToUpper(secret))
	if err != nil {
		return "", fmt.Errorf("decode secret: %w", err)
	}

	counter := uint64(t.Unix()) / uint64(period)
	var buf [8]byte
	binary.BigEndian.PutUint64(buf[:], counter)

	mac := hmac.New(sha1.New, key)
	mac.Write(buf[:])
	sum := mac.Sum(nil)

	offset := sum[len(sum)-1] & 0x0f
	code := (uint32(sum[offset])&0x7f)<<24 |
		(uint32(sum[offset+1])&0xff)<<16 |
		(uint32(sum[offset+2])&0xff)<<8 |
		(uint32(sum[offset+3]) & 0xff)

	mod := uint32(1)
	for i := 0; i < digits; i++ {
		mod *= 10
	}
	return fmt.Sprintf("%0*d", digits, code%mod), nil
}

// VerifyTOTP checks a user-supplied code against the secret, allowing for
// clock skew in either direction.
func VerifyTOTP(secret, code string, cfg TOTPConfig, now time.Time) bool {
	code = strings.TrimSpace(code)
	if code == "" {
		return false
	}
	if len(code) != cfg.Digits {
		return false
	}

	skew := int64(cfg.Skew)
	for delta := -skew; delta <= skew; delta++ {
		candidate := now.Add(time.Duration(delta) * time.Duration(cfg.Period) * time.Second)
		want, err := TOTPCode(secret, candidate, cfg.Digits, cfg.Period)
		if err != nil {
			return false
		}
		if subtle.ConstantTimeCompare([]byte(want), []byte(code)) == 1 {
			return true
		}
	}
	return false
}

// TOTPProvisioningURI builds an otpauth:// URI for authenticator enrolment.
func TOTPProvisioningURI(secret string, cfg TOTPConfig) string {
	label := url.PathEscape(fmt.Sprintf("%s:%s", cfg.Issuer, cfg.Account))
	q := url.Values{}
	q.Set("secret", secret)
	q.Set("issuer", cfg.Issuer)
	q.Set("algorithm", "SHA1")
	q.Set("digits", I2A(cfg.Digits))
	q.Set("period", I2A(int(cfg.Period)))
	return "otpauth://totp/" + label + "?" + q.Encode()
}

// GenerateBackupCodes returns n single-use recovery codes of the given byte
// length. Callers must store only hashes.
func GenerateBackupCodes(n, length int) ([]string, error) {
	if n <= 0 {
		n = 10
	}
	if length <= 0 {
		length = 8
	}
	out := make([]string, 0, n)
	for i := 0; i < n; i++ {
		code, err := GenerateTOTPSecret(length)
		if err != nil {
			return nil, err
		}
		out = append(out, strings.ToUpper(code))
	}
	return out, nil
}

// I2A is a tiny int-to-string helper that avoids importing strconv in callers.
func I2A(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}