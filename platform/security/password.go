package security

import (
	"fmt"
	"regexp"
	"strings"
)

// PasswordPolicy defines complexity requirements for passwords.
type PasswordPolicy struct {
	MinLength        int  `json:"min_length"`        // Minimum password length
	MaxLength        int  `json:"max_length"`        // Maximum password length
	RequireUppercase bool `json:"require_uppercase"` // Require at least one uppercase letter
	RequireLowercase bool `json:"require_lowercase"` // Require at least one lowercase letter
	RequireDigit     bool `json:"require_digit"`     // Require at least one digit
	RequireSymbol    bool `json:"require_symbol"`    // Require at least one symbol
	PreventCommon    bool `json:"prevent_common"`    // Prevent common passwords
}

// DefaultPasswordPolicy returns a secure default password policy.
func DefaultPasswordPolicy() PasswordPolicy {
	return PasswordPolicy{
		MinLength:        10,
		MaxLength:        128,
		RequireUppercase: true,
		RequireLowercase: true,
		RequireDigit:     true,
		RequireSymbol:    true,
		PreventCommon:    true,
	}
}

// commonPasswords is a small set of commonly used passwords to reject.
var commonPasswords = map[string]bool{
	"password": true, "123456": true, "12345678": true, "qwerty": true,
	"abc123": true, "monkey": true, "1234567": true, "letmein": true,
	"trustno1": true, "dragon": true, "baseball": true, "iloveyou": true,
	"superman": true, "batman": true, "football": true, "welcome": true,
	"shadow": true, "sunshine": true, "princess": true, "admin": true,
	"root": true, "test": true, "guest": true, "demo": true,
	"password123": true, "1234567890": true, "qwertyuiop": true,
}

// Validate checks a password against the policy and returns an error if invalid.
func (p PasswordPolicy) Validate(password string) error {
	if len(password) < p.MinLength {
		return fmt.Errorf("password too short: minimum %d characters required", p.MinLength)
	}
	if len(password) > p.MaxLength {
		return fmt.Errorf("password too long: maximum %d characters allowed", p.MaxLength)
	}

	if p.RequireUppercase {
		if !hasUppercase(password) {
			return fmt.Errorf("password must contain at least one uppercase letter")
		}
	}
	if p.RequireLowercase {
		if !hasLowercase(password) {
			return fmt.Errorf("password must contain at least one lowercase letter")
		}
	}
	if p.RequireDigit {
		if !hasDigit(password) {
			return fmt.Errorf("password must contain at least one digit")
		}
	}
	if p.RequireSymbol {
		if !hasSymbol(password) {
			return fmt.Errorf("password must contain at least one symbol")
		}
	}
	if p.PreventCommon {
		if commonPasswords[strings.ToLower(password)] {
			return fmt.Errorf("password is too common, please choose a stronger password")
		}
	}

	return nil
}

var (
	upperRe = regexp.MustCompile(`[A-Z]`)
	lowerRe = regexp.MustCompile(`[a-z]`)
	digitRe = regexp.MustCompile(`[0-9]`)
	symbolRe = regexp.MustCompile(`[^a-zA-Z0-9]`)
)

func hasUppercase(s string) bool { return upperRe.MatchString(s) }
func hasLowercase(s string) bool { return lowerRe.MatchString(s) }
func hasDigit(s string) bool     { return digitRe.MatchString(s) }
func hasSymbol(s string) bool    { return symbolRe.MatchString(s) }

// ValidatePassword validates a password against the default policy.
// This is a convenience function for use in handlers.
func ValidatePassword(password string) error {
	return DefaultPasswordPolicy().Validate(password)
}
