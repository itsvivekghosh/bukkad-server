package utils

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"math"
	"math/big"
	mrand "math/rand"
	"net"
	"net/url"
	"regexp"
	"strings"
	"time"
	"unicode"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

// ============================================================================
// ID Generation
// ============================================================================

// GenerateUUID generates a new UUID
func GenerateUUID() string {
	return uuid.New().String()
}

// GenerateShortID generates a short URL-safe ID
func GenerateShortID(length int) (string, error) {
	b := make([]byte, length)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.URLEncoding.EncodeToString(b)[:length], nil
}

// GenerateSecureToken generates a secure random token
func GenerateSecureToken(length int) string {
	b := make([]byte, length)
	rand.Read(b)
	return base64.URLEncoding.EncodeToString(b)
}

// GenerateAPIKey generates an API key with prefix
func GenerateAPIKey(prefix string, length int) (string, error) {
	token, err := GenerateShortID(length)
	if err != nil {
		return "", err
	}
	return prefix + "_" + token, nil
}

// GenerateNumericID generates a numeric ID
func GenerateNumericID(length int) (string, error) {
	max := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(length)), nil)
	n, err := rand.Int(rand.Reader, max)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%0*d", length, n), nil
}

// ============================================================================
// String Utilities
// ============================================================================

// IsEmpty checks if a string is empty or whitespace
func IsEmpty(s string) bool {
	return strings.TrimSpace(s) == ""
}

// IsNotEmpty checks if a string is not empty
func IsNotEmpty(s string) bool {
	return !IsEmpty(s)
}

// Truncate truncates a string to max length
func Truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen-3] + "..."
}

// Sanitize removes special characters from a string
func Sanitize(s string) string {
	reg := regexp.MustCompile(`[^a-zA-Z0-9\s\-_]`)
	return reg.ReplaceAllString(s, "")
}

// Slugify converts a string to a URL-friendly slug
func Slugify(s string) string {
	s = strings.ToLower(s)
	s = regexp.MustCompile(`[^a-z0-9]+`).ReplaceAllString(s, "-")
	s = strings.Trim(s, "-")
	return s
}

// MaskEmail masks an email address
func MaskEmail(email string) string {
	parts := strings.Split(email, "@")
	if len(parts) != 2 {
		return email
	}
	local := parts[0]
	domain := parts[1]
	if len(local) <= 2 {
		return "*" + local[1:] + "@" + domain
	}
	return local[:2] + strings.Repeat("*", len(local)-2) + "@" + domain
}

// MaskPhone masks a phone number
func MaskPhone(phone string) string {
	if len(phone) <= 4 {
		return strings.Repeat("*", len(phone))
	}
	return phone[:2] + strings.Repeat("*", len(phone)-4) + phone[len(phone)-2:]
}

// ============================================================================
// Time Utilities
// ============================================================================

// Now returns current UTC time
func Now() time.Time {
	return time.Now().UTC()
}

// UnixMilli returns current time in milliseconds
func UnixMilli() int64 {
	return time.Now().UnixMilli()
}

// UnixMicro returns current time in microseconds
func UnixMicro() int64 {
	return time.Now().UnixMicro()
}

// ParseTime parses a time string with multiple formats
func ParseTime(value string) (time.Time, error) {
	formats := []string{
		time.RFC3339,
		time.RFC3339Nano,
		"2006-01-02T15:04:05",
		"2006-01-02 15:04:05",
		"2006-01-02",
		"01/02/2006",
		"02-01-2006",
	}

	for _, format := range formats {
		if t, err := time.Parse(format, value); err == nil {
			return t, nil
		}
	}
	return time.Time{}, fmt.Errorf("unable to parse time: %s", value)
}

// FormatTime formats a time with the given format
func FormatTime(t time.Time, format string) string {
	if format == "" {
		format = time.RFC3339
	}
	return t.Format(format)
}

// StartOfDay returns the start of the day for a given time
func StartOfDay(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())
}

// EndOfDay returns the end of the day for a given time
func EndOfDay(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 23, 59, 59, 999999999, t.Location())
}

// StartOfWeek returns the start of the week (Monday) for a given time
func StartOfWeek(t time.Time) time.Time {
	weekday := int(t.Weekday())
	if weekday == 0 {
		weekday = 7
	}
	return StartOfDay(t.AddDate(0, 0, -weekday+1))
}

// EndOfWeek returns the end of the week (Sunday) for a given time
func EndOfWeek(t time.Time) time.Time {
	return EndOfDay(StartOfWeek(t).AddDate(0, 0, 6))
}

// StartOfMonth returns the start of the month for a given time
func StartOfMonth(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, t.Location())
}

// EndOfMonth returns the end of the month for a given time
func EndOfMonth(t time.Time) time.Time {
	return StartOfMonth(t).AddDate(0, 1, -1).Add(23*time.Hour + 59*time.Minute + 59*time.Second)
}

// AddBusinessDays adds business days to a time
func AddBusinessDays(t time.Time, days int) time.Time {
	for days > 0 {
		t = t.AddDate(0, 0, 1)
		if t.Weekday() != time.Saturday && t.Weekday() != time.Sunday {
			days--
		}
	}
	return t
}

// BusinessDaysBetween calculates business days between two dates
func BusinessDaysBetween(start, end time.Time) int {
	if start.After(end) {
		start, end = end, start
	}

	days := 0
	for d := start; !d.After(end); d = d.AddDate(0, 0, 1) {
		if d.Weekday() != time.Saturday && d.Weekday() != time.Sunday {
			days++
		}
	}
	return days
}

// ============================================================================
// Decimal Utilities
// ============================================================================

// DecimalFromString creates a decimal from string
func DecimalFromString(s string) decimal.Decimal {
	d, _ := decimal.NewFromString(s)
	return d
}

// DecimalFromFloat creates a decimal from float64
func DecimalFromFloat(f float64) decimal.Decimal {
	return decimal.NewFromFloat(f)
}

// DecimalFromInt creates a decimal from int64
func DecimalFromInt(i int64) decimal.Decimal {
	return decimal.NewFromInt(i)
}

// RoundDecimal rounds a decimal to specified places
func RoundDecimal(d decimal.Decimal, places int32) decimal.Decimal {
	return d.Round(places)
}

// MultiplyDecimal multiplies two decimals
func MultiplyDecimal(a, b decimal.Decimal) decimal.Decimal {
	return a.Mul(b)
}

// DivideDecimal divides two decimals
func DivideDecimal(a, b decimal.Decimal) decimal.Decimal {
	if b.IsZero() {
		return decimal.Zero
	}
	return a.Div(b)
}

// Percentage calculates percentage
func Percentage(value, total decimal.Decimal) decimal.Decimal {
	if total.IsZero() {
		return decimal.Zero
	}
	return value.Div(total).Mul(decimal.NewFromInt(100))
}

// ============================================================================
// Math Utilities
// ============================================================================

// Clamp clamps a value between min and max
func Clamp[T ~int | ~int8 | ~int16 | ~int32 | ~int64 | ~float32 | ~float64](value, min, max T) T {
	if value < min {
		return min
	}
	if value > max {
		return max
	}
	return value
}

// Min returns the minimum of two values
func Min[T ~int | ~int8 | ~int16 | ~int32 | ~int64 | ~float32 | ~float64](a, b T) T {
	if a < b {
		return a
	}
	return b
}

// Max returns the maximum of two values
func Max[T ~int | ~int8 | ~int16 | ~int32 | ~int64 | ~float32 | ~float64](a, b T) T {
	if a > b {
		return a
	}
	return b
}

// Round rounds a float to specified decimal places
func Round(val float64, precision int) float64 {
	ratio := math.Pow(10, float64(precision))
	return math.Round(val*ratio) / ratio
}

// RoundUp rounds a float up to specified decimal places
func RoundUp(val float64, precision int) float64 {
	ratio := math.Pow(10, float64(precision))
	return math.Ceil(val*ratio) / ratio
}

// RoundDown rounds a float down to specified decimal places
func RoundDown(val float64, precision int) float64 {
	ratio := math.Pow(10, float64(precision))
	return math.Floor(val*ratio) / ratio
}

// Percentile calculates the percentile of a value in a slice
func Percentile(sorted []float64, p float64) float64 {
	if len(sorted) == 0 {
		return 0
	}
	index := p * float64(len(sorted)-1)
	lower := int(math.Floor(index))
	upper := int(math.Ceil(index))
	if lower == upper {
		return sorted[lower]
	}
	weight := index - float64(lower)
	return sorted[lower]*(1-weight) + sorted[upper]*weight
}

// ============================================================================
// Network Utilities
// ============================================================================

// IsValidIP checks if a string is a valid IP address
func IsValidIP(ip string) bool {
	return net.ParseIP(ip) != nil
}

// IsValidIPv4 checks if a string is a valid IPv4 address
func IsValidIPv4(ip string) bool {
	return net.ParseIP(ip).To4() != nil
}

// IsValidIPv6 checks if a string is a valid IPv6 address
func IsValidIPv6(ip string) bool {
	return net.ParseIP(ip).To16() != nil && net.ParseIP(ip).To4() == nil
}

// IsPrivateIP checks if an IP is private
func IsPrivateIP(ip string) bool {
	parsedIP := net.ParseIP(ip)
	if parsedIP == nil {
		return false
	}
	return parsedIP.IsPrivate()
}

// IsLoopbackIP checks if an IP is loopback
func IsLoopbackIP(ip string) bool {
	parsedIP := net.ParseIP(ip)
	if parsedIP == nil {
		return false
	}
	return parsedIP.IsLoopback()
}

// GetLocalIP returns the local IP address
func GetLocalIP() (string, error) {
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		return "", err
	}
	for _, addr := range addrs {
		if ipnet, ok := addr.(*net.IPNet); ok && !ipnet.IP.IsLoopback() {
			if ipnet.IP.To4() != nil {
				return ipnet.IP.String(), nil
			}
		}
	}
	return "", fmt.Errorf("no local IP found")
}

// IsValidURL checks if a string is a valid URL
func IsValidURL(rawURL string) bool {
	_, err := url.ParseRequestURI(rawURL)
	return err == nil
}

// GetDomainFromURL extracts domain from URL
func GetDomainFromURL(rawURL string) (string, error) {
	u, err := url.Parse(rawURL)
	if err != nil {
		return "", err
	}
	return u.Hostname(), nil
}

// ============================================================================
// Validation Utilities
// ============================================================================

// IsValidEmail checks if a string is a valid email
func IsValidEmail(email string) bool {
	pattern := `^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`
	matched, _ := regexp.MatchString(pattern, email)
	return matched
}

// IsValidPhone checks if a string is a valid phone number (Indian format)
func IsValidPhone(phone string) bool {
	// Remove non-digits
	digits := regexp.MustCompile(`\D`).ReplaceAllString(phone, "")
	// Check if it's 10 digits (Indian mobile)
	return len(digits) == 10 && digits[0] >= '6' && digits[0] <= '9'
}

// IsValidPincode checks if a string is a valid Indian pincode
func IsValidPincode(pincode string) bool {
	pattern := `^[1-9][0-9]{5}$`
	matched, _ := regexp.MatchString(pattern, pincode)
	return matched
}

// IsValidGSTIN checks if a string is a valid GSTIN
func IsValidGSTIN(gstin string) bool {
	pattern := `^[0-9]{2}[A-Z]{5}[0-9]{4}[A-Z]{1}[1-9A-Z]{1}Z[0-9A-Z]{1}$`
	matched, _ := regexp.MatchString(pattern, gstin)
	return matched
}

// IsStrongPassword checks if a password is strong
func IsStrongPassword(password string) bool {
	if len(password) < 8 {
		return false
	}
	var hasUpper, hasLower, hasDigit, hasSpecial bool
	for _, c := range password {
		switch {
		case unicode.IsUpper(c):
			hasUpper = true
		case unicode.IsLower(c):
			hasLower = true
		case unicode.IsDigit(c):
			hasDigit = true
		case unicode.IsPunct(c) || unicode.IsSymbol(c):
			hasSpecial = true
		}
	}
	return hasUpper && hasLower && hasDigit && hasSpecial
}

// ============================================================================
// Collection Utilities
// ============================================================================

// Contains checks if a slice contains a value
func Contains[T comparable](slice []T, value T) bool {
	for _, v := range slice {
		if v == value {
			return true
		}
	}
	return false
}

// Unique returns unique elements from a slice
func Unique[T comparable](slice []T) []T {
	seen := make(map[T]bool)
	result := make([]T, 0, len(slice))
	for _, v := range slice {
		if !seen[v] {
			seen[v] = true
			result = append(result, v)
		}
	}
	return result
}

// Filter filters a slice based on a predicate
func Filter[T any](slice []T, predicate func(T) bool) []T {
	result := make([]T, 0)
	for _, v := range slice {
		if predicate(v) {
			result = append(result, v)
		}
	}
	return result
}

// Map maps a slice to another slice
func Map[T, U any](slice []T, fn func(T) U) []U {
	result := make([]U, len(slice))
	for i, v := range slice {
		result[i] = fn(v)
	}
	return result
}

// Chunk splits a slice into chunks of size n
func Chunk[T any](slice []T, size int) [][]T {
	if size <= 0 {
		return nil
	}
	var chunks [][]T
	for i := 0; i < len(slice); i += size {
		end := i + size
		if end > len(slice) {
			end = len(slice)
		}
		chunks = append(chunks, slice[i:end])
	}
	return chunks
}

// Difference returns elements in a that are not in b
func Difference[T comparable](a, b []T) []T {
	bSet := make(map[T]bool)
	for _, v := range b {
		bSet[v] = true
	}
	result := make([]T, 0)
	for _, v := range a {
		if !bSet[v] {
			result = append(result, v)
		}
	}
	return result
}

// Intersection returns elements present in both slices
func Intersection[T comparable](a, b []T) []T {
	bSet := make(map[T]bool)
	for _, v := range b {
		bSet[v] = true
	}
	result := make([]T, 0)
	for _, v := range a {
		if bSet[v] {
			result = append(result, v)
		}
	}
	return Unique(result)
}

// ============================================================================
// Pointer Utilities
// ============================================================================

// Ptr returns a pointer to a value
func Ptr[T any](v T) *T {
	return &v
}

// Value returns the value of a pointer or zero value
func Value[T any](p *T) T {
	if p == nil {
		var zero T
		return zero
	}
	return *p
}

// ============================================================================
// Retry Utilities
// ============================================================================

// RetryConfig holds retry configuration
type RetryConfig struct {
	MaxRetries int
	BaseDelay  time.Duration
	MaxDelay   time.Duration
	Multiplier float64
	Jitter     bool
}

// DefaultRetryConfig returns default retry configuration
func DefaultRetryConfig() RetryConfig {
	return RetryConfig{
		MaxRetries: 3,
		BaseDelay:  100 * time.Millisecond,
		MaxDelay:   5 * time.Second,
		Multiplier: 2.0,
		Jitter:     true,
	}
}

// Retry executes a function with retry logic
func Retry(ctx context.Context, config RetryConfig, fn func() error) error {
	var lastErr error
	delay := config.BaseDelay

	for i := 0; i <= config.MaxRetries; i++ {
		if i > 0 {
			// Apply jitter
			if config.Jitter {
				jitter := time.Duration(float64(delay) * 0.1 * (2*mrand.Float64() - 1))
				delay += jitter
			}

			// Cap delay
			if delay > config.MaxDelay {
				delay = config.MaxDelay
			}

			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(delay):
			}

			// Increase delay for next retry
			delay = time.Duration(float64(delay) * config.Multiplier)
		}

		err := fn()
		if err == nil {
			return nil
		}

		lastErr = err

		// Don't retry on context cancellation
		if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
			return err
		}
	}

	return lastErr
}

// RetryWithBackoff executes a function with exponential backoff
func RetryWithBackoff(ctx context.Context, maxRetries int, baseDelay time.Duration, fn func() error) error {
	return Retry(ctx, RetryConfig{
		MaxRetries: maxRetries,
		BaseDelay:  baseDelay,
		MaxDelay:   30 * time.Second,
		Multiplier: 2.0,
		Jitter:     true,
	}, fn)
}

// ============================================================================
// Context Utilities
// ============================================================================

// ContextKey represents a context key
type ContextKey string

// WithValue returns a copy of ctx with the key-value pair
func WithValue(ctx context.Context, key, value interface{}) context.Context {
	return context.WithValue(ctx, key, value)
}

// GetValue gets a value from context
func GetValue(ctx context.Context, key interface{}) (interface{}, bool) {
	val := ctx.Value(key)
	return val, val != nil
}

// GetString gets a string value from context
func GetString(ctx context.Context, key interface{}) (string, bool) {
	val := ctx.Value(key)
	if val == nil {
		return "", false
	}
	s, ok := val.(string)
	return s, ok
}

// GetInt gets an int value from context
func GetInt(ctx context.Context, key interface{}) (int, bool) {
	val := ctx.Value(key)
	if val == nil {
		return 0, false
	}
	i, ok := val.(int)
	return i, ok
}

// ============================================================================
// Conversion Utilities
// ============================================================================

// ToPtr converts a value to a pointer
func ToPtr[T any](v T) *T {
	return &v
}

// FromPtr returns the value of a pointer or zero value
func FromPtr[T any](p *T) T {
	if p == nil {
		var zero T
		return zero
	}
	return *p
}

// BoolPtr returns a pointer to a bool
func BoolPtr(b bool) *bool {
	return &b
}

// IntPtr returns a pointer to an int
func IntPtr(i int) *int {
	return &i
}

// Int64Ptr returns a pointer to an int64
func Int64Ptr(i int64) *int64 {
	return &i
}

// StringPtr returns a pointer to a string
func StringPtr(s string) *string {
	return &s
}

// TimePtr returns a pointer to a time.Time
func TimePtr(t time.Time) *time.Time {
	return &t
}

// DecimalPtr returns a pointer to a decimal
func DecimalPtr(d decimal.Decimal) *decimal.Decimal {
	return &d
}