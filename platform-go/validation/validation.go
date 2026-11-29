package validation

import (
	"encoding/json"
	"fmt"
	"net/mail"
	"net/url"
	"regexp"
	"strings"
	"unicode"

	"github.com/google/uuid"
)

type Validator struct {
	rules map[string][]ValidationRule
}

type ValidationRule struct {
	Field   string
	Check   func(value interface{}) error
	Message string
}

type ValidationError struct {
	Field   string
	Message string
}

func (e ValidationError) Error() string {
	return fmt.Sprintf("%s: %s", e.Field, e.Message)
}

func (e ValidationError) MarshalJSON() ([]byte, error) {
	return json.Marshal(map[string]string{
		"field":   e.Field,
		"message": e.Message,
	})
}

func NewValidator() *Validator {
	return &Validator{
		rules: make(map[string][]ValidationRule),
	}
}

func (v *Validator) AddRule(field string, check func(value interface{}) error, message string) {
	v.rules[field] = append(v.rules[field], ValidationRule{
		Field:   field,
		Check:   check,
		Message: message,
	})
}

func (v *Validator) Validate(data map[string]interface{}) []ValidationError {
	var errs []ValidationError

	for field, rules := range v.rules {
		value := data[field]
		for _, rule := range rules {
			if err := rule.Check(value); err != nil {
				errs = append(errs, ValidationError{
					Field:   field,
					Message: rule.Message,
				})
			}
		}
	}

	return errs
}

func Required() func(value interface{}) error {
	return func(value interface{}) error {
		if value == nil {
			return fmt.Errorf("field is required")
		}
		return nil
	}
}

func MinLength(min int) func(value interface{}) error {
	return func(value interface{}) error {
		str, ok := value.(string)
		if !ok {
			return fmt.Errorf("value must be a string")
		}
		if len(str) < min {
			return fmt.Errorf("must be at least %d characters", min)
		}
		return nil
	}
}

func MaxLength(max int) func(value interface{}) error {
	return func(value interface{}) error {
		str, ok := value.(string)
		if !ok {
			return fmt.Errorf("value must be a string")
		}
		if len(str) > max {
			return fmt.Errorf("must be at most %d characters", max)
		}
		return nil
	}
}

func Email() func(value interface{}) error {
	return func(value interface{}) error {
		str, ok := value.(string)
		if !ok {
			return fmt.Errorf("value must be a string")
		}
		if _, err := mail.ParseAddress(str); err != nil {
			return fmt.Errorf("invalid email format")
		}
		return nil
	}
}

func Phone() func(value interface{}) error {
	return func(value interface{}) error {
		str, ok := value.(string)
		if !ok {
			return fmt.Errorf("value must be a string")
		}
		if len(str) < 10 {
			return fmt.Errorf("invalid phone number")
		}
		return nil
	}
}

func Min(min interface{}) func(value interface{}) error {
	return func(value interface{}) error {
		v, ok := value.(float64)
		if !ok {
			return fmt.Errorf("value must be a number")
		}
		minVal, _ := min.(float64)
		if v < minVal {
			return fmt.Errorf("must be at least %v", min)
		}
		return nil
	}
}

func Max(max interface{}) func(value interface{}) error {
	return func(value interface{}) error {
		v, ok := value.(float64)
		if !ok {
			return fmt.Errorf("value must be a number")
		}
		maxVal, _ := max.(float64)
		if v > maxVal {
			return fmt.Errorf("must be at most %v", max)
		}
		return nil
	}
}

func Regex(pattern string) func(value interface{}) error {
	return func(value interface{}) error {
		str, ok := value.(string)
		if !ok {
			return fmt.Errorf("value must be a string")
		}
		matched, _ := regexp.MatchString(pattern, str)
		if !matched {
			return fmt.Errorf("value does not match pattern")
		}
		return nil
	}
}

func AlphaNumeric() func(value interface{}) error {
	return func(value interface{}) error {
		str, ok := value.(string)
		if !ok {
			return fmt.Errorf("value must be a string")
		}
		for _, r := range str {
			if !unicode.IsLetter(r) && !unicode.IsDigit(r) {
				return fmt.Errorf("must contain only alphanumeric characters")
			}
		}
		return nil
	}
}

func Contains(substr string) func(value interface{}) error {
	return func(value interface{}) error {
		str, ok := value.(string)
		if !ok {
			return fmt.Errorf("value must be a string")
		}
		if !strings.Contains(str, substr) {
			return fmt.Errorf("must contain %s", substr)
		}
		return nil
	}
}

func StartsWith(prefix string) func(value interface{}) error {
	return func(value interface{}) error {
		str, ok := value.(string)
		if !ok {
			return fmt.Errorf("value must be a string")
		}
		if !strings.HasPrefix(str, prefix) {
			return fmt.Errorf("must start with %s", prefix)
		}
		return nil
	}
}

func EndsWith(suffix string) func(value interface{}) error {
	return func(value interface{}) error {
		str, ok := value.(string)
		if !ok {
			return fmt.Errorf("value must be a string")
		}
		if !strings.HasSuffix(str, suffix) {
			return fmt.Errorf("must end with %s", suffix)
		}
		return nil
	}
}

func ValidateEmail(email string) error {
	if _, err := mail.ParseAddress(email); err != nil {
		return fmt.Errorf("invalid email format")
	}
	return nil
}

func ValidatePhone(phone string) error {
	if len(phone) < 10 {
		return fmt.Errorf("invalid phone number")
	}
	return nil
}

func ValidateURL(urlStr string) error {
	if _, err := url.Parse(urlStr); err != nil {
		return fmt.Errorf("invalid URL format")
	}
	return nil
}

func ValidateUUID(uuidStr string) error {
	if _, err := uuid.Parse(uuidStr); err != nil {
		return fmt.Errorf("invalid UUID format")
	}
	return nil
}

func ValidatePassword(password string) []ValidationError {
	var errors []ValidationError

	if len(password) < 8 {
		errors = append(errors, ValidationError{
			Field:   "password",
			Message: "password must be at least 8 characters",
		})
	}

	if !containsUpper(password) {
		errors = append(errors, ValidationError{
			Field:   "password",
			Message: "password must contain at least one uppercase letter",
		})
	}

	if !containsLower(password) {
		errors = append(errors, ValidationError{
			Field:   "password",
			Message: "password must contain at least one lowercase letter",
		})
	}

	if !containsDigit(password) {
		errors = append(errors, ValidationError{
			Field:   "password",
			Message: "password must contain at least one digit",
		})
	}

	if !containsSpecial(password) {
		errors = append(errors, ValidationError{
			Field:   "password",
			Message: "password must contain at least one special character",
		})
	}

	return errors
}

func containsUpper(s string) bool {
	for _, r := range s {
		if unicode.IsUpper(r) {
			return true
		}
	}
	return false
}

func containsLower(s string) bool {
	for _, r := range s {
		if unicode.IsLower(r) {
			return true
		}
	}
	return false
}

func containsDigit(s string) bool {
	for _, r := range s {
		if unicode.IsDigit(r) {
			return true
		}
	}
	return false
}

func containsSpecial(s string) bool {
	for _, r := range s {
		if unicode.IsPunct(r) || unicode.IsSymbol(r) {
			return true
		}
	}
	return false
}