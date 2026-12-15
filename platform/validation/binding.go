package validation

import (
	"fmt"
	"reflect"
	"regexp"
	"strconv"
	"strings"
)

var slugPattern = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)

// ValidateStruct enforces `binding:"..."` tags (required, omitempty, email,
// numeric, e164, slug, min=N, max=N, len=N) on string fields via reflection.
// Returns *ValidationError naming the first failing field (json name).
func ValidateStruct(req interface{}) error {
	v := reflect.ValueOf(req)
	if v.Kind() == reflect.Pointer {
		if v.IsNil() {
			return &ValidationError{Field: "request", Message: "request is required"}
		}
		v = v.Elem()
	}
	if v.Kind() != reflect.Struct {
		return &ValidationError{Field: "request", Message: "invalid request type"}
	}
	typ := v.Type()
	for i := 0; i < v.NumField(); i++ {
		field := typ.Field(i)
		tag := field.Tag.Get("binding")
		if tag == "" || tag == "-" {
			continue
		}
		fv := v.Field(i)
		if fv.Kind() != reflect.String {
			if strings.Contains(tag, "required") && fv.IsZero() {
				return &ValidationError{Field: fieldName(field), Message: "is required"}
			}
			continue
		}
		val := fv.String()
		rules := strings.Split(tag, ",")
		optional := false
		for _, r := range rules {
			if r == "omitempty" {
				optional = true
			}
		}
		if val == "" && optional {
			continue
		}
		for _, r := range rules {
			switch {
			case r == "required" || r == "omitempty":
				if r == "required" && strings.TrimSpace(val) == "" {
					return &ValidationError{Field: fieldName(field), Message: "is required"}
				}
			case r == "email":
				if !ValidateEmail(val) {
					return &ValidationError{Field: fieldName(field), Message: "must be a valid email"}
				}
			case r == "numeric":
				if _, err := strconv.ParseUint(val, 10, 64); err != nil {
					return &ValidationError{Field: fieldName(field), Message: "must be numeric"}
				}
			case r == "e164":
				if !ValidatePhone(val) {
					return &ValidationError{Field: fieldName(field), Message: "must be a valid phone number"}
				}
			case r == "slug":
				if !slugPattern.MatchString(val) {
					return &ValidationError{Field: fieldName(field), Message: "must be a valid slug"}
				}
			case strings.HasPrefix(r, "min="):
				n, _ := strconv.Atoi(strings.TrimPrefix(r, "min="))
				if len(val) < n {
					return &ValidationError{Field: fieldName(field), Message: fmt.Sprintf("must be at least %d characters", n)}
				}
			case strings.HasPrefix(r, "max="):
				n, _ := strconv.Atoi(strings.TrimPrefix(r, "max="))
				if len(val) > n {
					return &ValidationError{Field: fieldName(field), Message: fmt.Sprintf("must be at most %d characters", n)}
				}
			case strings.HasPrefix(r, "len="):
				n, _ := strconv.Atoi(strings.TrimPrefix(r, "len="))
				if len(val) != n {
					return &ValidationError{Field: fieldName(field), Message: fmt.Sprintf("must be exactly %d characters", n)}
				}
			}
		}
	}
	return nil
}

func fieldName(f reflect.StructField) string {
	if j := f.Tag.Get("json"); j != "" {
		if name := strings.Split(j, ",")[0]; name != "" && name != "-" {
			return name
		}
	}
	return f.Name
}
