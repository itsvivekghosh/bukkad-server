package validation

import (
	"fmt"
	"net/mail"
	"regexp"
	"strings"
	"unicode"
)

// Validator provides validation functions.
type Validator struct {
	errors []string
}

// NewValidator creates a new validator.
func NewValidator() *Validator {
	return &Validator{}
}

// AddError adds a validation error.
func (v *Validator) AddError(field, message string) {
	v.errors = append(v.errors, fmt.Sprintf("%s: %s", field, message))
}

// HasErrors returns true if there are validation errors.
func (v *Validator) HasErrors() bool {
	return len(v.errors) > 0
}

// Errors returns all validation errors.
func (v *Validator) Errors() []string {
	return v.errors
}

// Error returns a combined error string.
func (v *Validator) Error() string {
	return strings.Join(v.errors, "; ")
}

// Required validates that a field is not empty.
func (v *Validator) Required(field, value string) {
	if strings.TrimSpace(value) == "" {
		v.AddError(field, "is required")
	}
}

// MinLength validates that a field has a minimum length.
func (v *Validator) MinLength(field, value string, min int) {
	if len(strings.TrimSpace(value)) < min {
		v.AddError(field, fmt.Sprintf("must be at least %d characters", min))
	}
}

// MaxLength validates that a field has a maximum length.
func (v *Validator) MaxLength(field, value string, max int) {
	if len(strings.TrimSpace(value)) > max {
		v.AddError(field, fmt.Sprintf("must be at most %d characters", max))
	}
}

// Email validates that a field is a valid email address.
func (v *Validator) Email(field, value string) {
	if value == "" {
		return
	}
	if _, err := mail.ParseAddress(value); err != nil {
		v.AddError(field, "must be a valid email address")
	}
}

// Min validates that a numeric value is at least min.
func (v *Validator) Min(field string, value float64, min float64) {
	if value < min {
		v.AddError(field, fmt.Sprintf("must be at least %v", min))
	}
}

// Max validates that a numeric value is at most max.
func (v *Validator) Max(field string, value float64, max float64) {
	if value > max {
		v.AddError(field, fmt.Sprintf("must be at most %v", max))
	}
}

// OneOf validates that a field value is one of the allowed values.
func (v *Validator) OneOf(field, value string, allowed ...string) {
	found := false
	for _, allowedValue := range allowed {
		if value == allowedValue {
			found = true
			break
		}
	}
	if !found {
		v.AddError(field, fmt.Sprintf("must be one of %v", allowed))
	}
}

// Regex validates that a field matches a regex pattern.
func (v *Validator) Regex(field, value, pattern string) {
	if value == "" {
		return
	}
	matched, err := regexp.MatchString(pattern, value)
	if err != nil {
		v.AddError(field, "invalid pattern")
		return
	}
	if !matched {
		v.AddError(field, fmt.Sprintf("must match pattern %s", pattern))
	}
}

// Len validates that a string has an exact length.
func (v *Validator) Len(field, value string, length int) {
	if len(strings.TrimSpace(value)) != length {
		v.AddError(field, fmt.Sprintf("must be exactly %d characters", length))
	}
}

// MinWords validates that a field has at least min words.
func (v *Validator) MinWords(field, value string, min int) {
	words := len(strings.Fields(strings.TrimSpace(value)))
	if words < min {
		v.AddError(field, fmt.Sprintf("must have at least %d words", min))
	}
}

// MaxWords validates that a field has at most max words.
func (v *Validator) MaxWords(field, value string, max int) {
	words := len(strings.Fields(strings.TrimSpace(value)))
	if words > max {
		v.AddError(field, fmt.Sprintf("must have at most %d words", max))
	}
}

// IsASCII validates that a field contains only ASCII characters.
func (v *Validator) IsASCII(field, value string) {
	for _, r := range value {
		if r > unicode.MaxASCII {
			v.AddError(field, "must contain only ASCII characters")
			return
		}
	}
}

// NoHTML validates that a field does not contain HTML tags.
func (v *Validator) NoHTML(field, value string) {
	htmlRegex := regexp.MustCompile(`<[^>]*>`)
	if htmlRegex.MatchString(value) {
		v.AddError(field, "must not contain HTML tags")
	}
}

// UUID validates that a field is a valid UUID.
func (v *Validator) UUID(field, value string) {
	uuidRegex := regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)
	if !uuidRegex.MatchString(value) {
		v.AddError(field, "must be a valid UUID")
	}
}

// UUIDOrEmpty validates that a field is either empty or a valid UUID.
func (v *Validator) UUIDOrEmpty(field, value string) {
	if value == "" {
		return
	}
	v.UUID(field, value)
}