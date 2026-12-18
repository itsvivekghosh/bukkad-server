package pkg

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"regexp"
	"strings"
	"time"
)

func GenerateID() string {
	bytes := make([]byte, 16)
	if _, err := rand.Read(bytes); err != nil {
		return fmt.Sprintf("%d", time.Now().UnixNano())
	}
	return hex.EncodeToString(bytes)
}

func ValidateEmail(email string) bool {
	pattern := `^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`
	re := regexp.MustCompile(pattern)
	return re.MatchString(email)
}

func ValidatePhone(phone string) bool {
	// E.164 format: +[country code][subscriber number]
	pattern := `^\+[1-9]\d{1,14}$`
	re := regexp.MustCompile(pattern)
	return re.MatchString(phone)
}

func SanitizeString(s string) string {
	return strings.TrimSpace(s)
}

func TruncateString(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen-3] + "..."
}

func ParseDuration(s string) (time.Duration, error) {
	return time.ParseDuration(s)
}