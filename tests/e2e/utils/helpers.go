// Package utils provides common utility functions for E2E tests
package utils

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math/big"
	"net/url"
	"reflect"
	"regexp"
	"strings"
	"time"
)

// GenerateRandomString generates a random string of given length
func GenerateRandomString(length int) string {
	bytes := make([]byte, length)
	_, _ = rand.Read(bytes)
	return hex.EncodeToString(bytes)[:length]
}

// GenerateRandomEmail generates a random email address
func GenerateRandomEmail(prefix string) string {
	return fmt.Sprintf("%s-%d@example.com", prefix, time.Now().UnixNano())
}

// GenerateRandomPhone generates a random Indian phone number
func GenerateRandomPhone() string {
	// Indian mobile numbers start with 6-9 and are 10 digits
	firstDigit := randomInt(6, 9)
	rest := make([]byte, 9)
	for i := range rest {
		rest[i] = byte('0' + randomInt(0, 9))
	}
	return fmt.Sprintf("%d%s", firstDigit, string(rest))
}

// GenerateRandomName generates a random name
func GenerateRandomName() string {
	firstNames := []string{"Rahul", "Priya", "Amit", "Sneha", "Vikram", "Anjali", "Karan", "Pooja", "Arjun", "Neha"}
	lastNames := []string{"Sharma", "Patel", "Singh", "Gupta", "Kumar", "Reddy", "Nair", "Joshi", "Verma", "Mehta"}

	first := firstNames[randomInt(0, len(firstNames)-1)]
	last := lastNames[randomInt(0, len(lastNames)-1)]

	return fmt.Sprintf("%s %s", first, last)
}

// GenerateCorrelationID generates a unique correlation ID
func GenerateCorrelationID() string {
	bytes := make([]byte, 16)
	_, _ = rand.Read(bytes)
	return hex.EncodeToString(bytes)
}

// GenerateIdempotencyKey generates an idempotency key
func GenerateIdempotencyKey(prefix string) string {
	return fmt.Sprintf("%s-%d-%s", prefix, time.Now().UnixNano(), GenerateRandomString(8))
}

// RandomInt generates a random integer between min and max (inclusive)
func randomInt(min, max int) int {
	n, _ := rand.Int(rand.Reader, big.NewInt(int64(max-min+1)))
	return int(n.Int64()) + min
}

// RandomFloat generates a random float between min and max
func RandomFloat(min, max float64) float64 {
	n, _ := rand.Int(rand.Reader, big.NewInt(int64((max-min)*100)))
	return min + float64(n.Int64())/100.0
}

// RandomDate generates a random date within a range
func RandomDate(start, end time.Time) time.Time {
	if start.After(end) {
		start, end = end, start
	}
	diff := end.Sub(start)
	randomDuration := time.Duration(randomInt(0, int(diff.Nanoseconds())))
	return start.Add(randomDuration)
}

// RandomDateTime generates a random date-time within a range
func RandomDateTime(start, end time.Time) time.Time {
	return RandomDate(start, end)
}

// JSONMarshal marshals an object to JSON string
func JSONMarshal(v interface{}) string {
	bytes, _ := json.Marshal(v)
	return string(bytes)
}

// JSONMarshalIndent marshals an object to indented JSON string
func JSONMarshalIndent(v interface{}) string {
	bytes, _ := json.MarshalIndent(v, "", "  ")
	return string(bytes)
}

// JSONUnmarshal unmarshals JSON string into a struct
func JSONUnmarshal(data string, target interface{}) error {
	return json.Unmarshal([]byte(data), target)
}

// PrettyJSON returns a pretty-printed JSON string
func PrettyJSON(v interface{}) string {
	return JSONMarshalIndent(v)
}

// TruncateString truncates a string to max length
func TruncateString(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen] + "... [truncated]"
}

// ContainsAny checks if a string contains any of the substrings
func ContainsAny(s string, substrings []string) bool {
	for _, sub := range substrings {
		if strings.Contains(s, sub) {
			return true
		}
	}
	return false
}

// ContainsAll checks if a string contains all substrings
func ContainsAll(s string, substrings []string) bool {
	for _, sub := range substrings {
		if !strings.Contains(s, sub) {
			return false
		}
	}
	return true
}

// ExtractJSONField extracts a field from JSON using dot notation
func ExtractJSONField(jsonStr, path string) (interface{}, error) {
	var data interface{}
	if err := json.Unmarshal([]byte(jsonStr), &data); err != nil {
		return nil, err
	}

	parts := strings.Split(path, ".")
	current := data
	for _, part := range parts {
		switch v := current.(type) {
		case map[string]interface{}:
			current = v[part]
		case []interface{}:
			// Handle array index
			var idx int
			fmt.Sscanf(part, "%d", &idx)
			if idx >= 0 && idx < len(v) {
				current = v[idx]
			} else {
				return nil, fmt.Errorf("index out of bounds")
			}
		default:
			return nil, fmt.Errorf("invalid path: %s", path)
		}
	}
	return current, nil
}

// ExtractJSONFieldString extracts a string field from JSON
func ExtractJSONFieldString(jsonStr, path string) (string, error) {
	val, err := ExtractJSONField(jsonStr, path)
	if err != nil {
		return "", err
	}
	if val == nil {
		return "", nil
	}
	return fmt.Sprintf("%v", val), nil
}

// ExtractJSONFieldInt extracts an int field from JSON
func ExtractJSONFieldInt(jsonStr, path string) (int, error) {
	val, err := ExtractJSONField(jsonStr, path)
	if err != nil {
		return 0, err
	}
	if val == nil {
		return 0, nil
	}
	switch v := val.(type) {
	case float64:
		return int(v), nil
	case int:
		return v, nil
	case int64:
		return int(v), nil
	default:
		return 0, fmt.Errorf("value is not an integer")
	}
}

// IsValidEmail checks if a string is a valid email
func IsValidEmail(email string) bool {
	emailRegex := regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)
	return emailRegex.MatchString(email)
}

// IsValidPhone checks if a string is a valid Indian phone number
func IsValidPhone(phone string) bool {
	phoneRegex := regexp.MustCompile(`^[6-9]\d{9}$`)
	return phoneRegex.MatchString(phone)
}

// IsValidUUID checks if a string is a valid UUID
func IsValidUUID(uuid string) bool {
	uuidRegex := regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)
	return uuidRegex.MatchString(strings.ToLower(uuid))
}

// IsValidURL checks if a string is a valid URL
func IsValidURL(urlStr string) bool {
	_, err := url.ParseRequestURI(urlStr)
	return err == nil
}

// MaskString masks a string for logging (shows first and last n chars)
func MaskString(s string, visibleChars int) string {
	if len(s) <= visibleChars*2 {
		return strings.Repeat("*", len(s))
	}
	return s[:visibleChars] + strings.Repeat("*", len(s)-visibleChars*2) + s[len(s)-visibleChars:]
}

// MaskEmail masks an email address
func MaskEmail(email string) string {
	parts := strings.Split(email, "@")
	if len(parts) != 2 {
		return MaskString(email, 2)
	}
	return MaskString(parts[0], 2) + "@" + parts[1]
}

// MaskPhone masks a phone number
func MaskPhone(phone string) string {
	if len(phone) < 4 {
		return strings.Repeat("*", len(phone))
	}
	return phone[:2] + strings.Repeat("*", len(phone)-4) + phone[len(phone)-2:]
}

// ParseDuration parses a duration string with support for h, m, s, ms, us, ns
func ParseDuration(s string) (time.Duration, error) {
	return time.ParseDuration(s)
}

// FormatDuration formats a duration as a human-readable string
func FormatDuration(d time.Duration) string {
	if d < time.Millisecond {
		return fmt.Sprintf("%d µs", d.Microseconds())
	}
	if d < time.Second {
		return fmt.Sprintf("%d ms", d.Milliseconds())
	}
	if d < time.Minute {
		return fmt.Sprintf("%.2f s", d.Seconds())
	}
	if d < time.Hour {
		return fmt.Sprintf("%.2f min", d.Minutes())
	}
	return fmt.Sprintf("%.2f h", d.Hours())
}

// RetryFunc retries a function with exponential backoff
func RetryFunc(attempts int, delay time.Duration, fn func() error) error {
	var err error
	for i := 0; i < attempts; i++ {
		err = fn()
		if err == nil {
			return nil
		}
		if i < attempts-1 {
			time.Sleep(delay * time.Duration(i+1))
		}
	}
	return err
}

// RetryFuncWithContext retries a function with context and exponential backoff
func RetryFuncWithContext(ctx context.Context, attempts int, delay time.Duration, fn func() error) error {
	var err error
	for i := 0; i < attempts; i++ {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}
		err = fn()
		if err == nil {
			return nil
		}
		if i < attempts-1 {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(delay * time.Duration(i+1)):
			}
		}
	}
	return err
}

// DeepEqual checks if two objects are deeply equal
func DeepEqual(a, b interface{}) bool {
	return reflect.DeepEqual(a, b)
}

// CopyMap creates a deep copy of a map
func CopyMap(m map[string]interface{}) map[string]interface{} {
	result := make(map[string]interface{})
	for k, v := range m {
		if m, ok := v.(map[string]interface{}); ok {
			result[k] = CopyMap(m)
		} else if s, ok := v.([]interface{}); ok {
			result[k] = CopySlice(s)
		} else {
			result[k] = v
		}
	}
	return result
}

// CopySlice creates a deep copy of a slice
func CopySlice(s []interface{}) []interface{} {
	result := make([]interface{}, len(s))
	for i, v := range s {
		if m, ok := v.(map[string]interface{}); ok {
			result[i] = CopyMap(m)
		} else if s, ok := v.([]interface{}); ok {
			result[i] = CopySlice(s)
		} else {
			result[i] = v
		}
	}
	return result
}

// MergeMaps merges multiple maps (later maps override earlier ones)
func MergeMaps(maps ...map[string]interface{}) map[string]interface{} {
	result := make(map[string]interface{})
	for _, m := range maps {
		for k, v := range m {
			result[k] = v
		}
	}
	return result
}

// FilterMap filters a map by a predicate function
func FilterMap(m map[string]interface{}, predicate func(key string, value interface{}) bool) map[string]interface{} {
	result := make(map[string]interface{})
	for k, v := range m {
		if predicate(k, v) {
			result[k] = v
		}
	}
	return result
}

// MapKeys returns all keys of a map
func MapKeys(m map[string]interface{}) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	return keys
}

// MapValues returns all values of a map
func MapValues(m map[string]interface{}) []interface{} {
	values := make([]interface{}, 0, len(m))
	for _, v := range m {
		values = append(values, v)
	}
	return values
}

// ToJSON converts any value to JSON string
func ToJSON(v interface{}) string {
	return JSONMarshal(v)
}

// FromJSON converts JSON string to map
func FromJSON(s string) (map[string]interface{}, error) {
	var result map[string]interface{}
	err := json.Unmarshal([]byte(s), &result)
	return result, err
}

// MustJSON panics if JSON marshaling fails
func MustJSON(v interface{}) string {
	bytes, err := json.Marshal(v)
	if err != nil {
		panic(fmt.Sprintf("failed to marshal JSON: %v", err))
	}
	return string(bytes)
}

// MustUnmarshalJSON panics if JSON unmarshaling fails
func MustUnmarshalJSON(data string, target interface{}) {
	if err := json.Unmarshal([]byte(data), target); err != nil {
		panic(fmt.Sprintf("failed to unmarshal JSON: %v", err))
	}
}
