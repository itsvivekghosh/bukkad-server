// Package main provides template substitution utilities for the E2E test suite.
package main

import (
	"encoding/json"
	"regexp"
	"strconv"
	"strings"
)

// TemplateVarRegex matches {{variable}} patterns in strings.
var TemplateVarRegex = regexp.MustCompile(`\{\{([^}]+)\}\}`)

// SubstituteString replaces {{variable}} placeholders in a string with values from TestContext.
// It performs case-insensitive lookup and falls back to lowercase keys.
func SubstituteString(s string) string {
	return TemplateVarRegex.ReplaceAllStringFunc(s, func(m string) string {
		key := strings.TrimSpace(m[2 : len(m)-2])
		if v, ok := TestContext[key]; ok {
			return v
		}
		if v, ok := TestContext[strings.ToLower(key)]; ok {
			return v
		}
		return m // Leave unsubstituted if not found
	})
}

// SubstituteValue recursively substitutes template variables in any JSON-serializable value.
// It handles strings, maps, slices, and primitive types.
// For strings that were substituted and look like pure integers, it converts them to int
// so that JSON request bodies satisfy integer-typed handler fields.
func SubstituteValue(v interface{}) interface{} {
	switch val := v.(type) {
	case string:
		sv := SubstituteString(val)
		// Convert pure-numeric substituted values to numbers so JSON
		// request bodies satisfy integer-typed handler fields.
		if sv != val {
			if n, err := strconv.Atoi(sv); err == nil {
				return n
			}
		}
		return sv
	case map[string]interface{}:
		out := make(map[string]interface{}, len(val))
		for k, vv := range val {
			out[k] = SubstituteValue(vv)
		}
		return out
	case []interface{}:
		out := make([]interface{}, len(val))
		for i, vv := range val {
			out[i] = SubstituteValue(vv)
		}
		return out
	default:
		return v
	}
}

// SubstituteHeaders substitutes template variables in HTTP headers.
func SubstituteHeaders(headers map[string]string) map[string]string {
	out := make(map[string]string, len(headers))
	for k, v := range headers {
		out[k] = SubstituteString(v)
	}
	return out
}

// SubstituteURL substitutes template variables in a URL string.
func SubstituteURL(url string) string {
	return SubstituteString(url)
}

// ExtractField extracts a field from a JSON response string using dot notation.
// Example: "user.id" extracts the "id" field from the "user" object;
// "data.0.id" additionally indexes into arrays (e.g. list responses).
func ExtractField(raw, field string) string {
	var root interface{}
	if err := json.Unmarshal([]byte(raw), &root); err != nil {
		return ""
	}
	parts := strings.Split(field, ".")
	cur := root
	for _, p := range parts {
		switch v := cur.(type) {
		case map[string]interface{}:
			if val, ok := v[p]; ok {
				cur = val
			} else {
				// Servers disagree on casing (id vs ID); fall back to a
				// case-insensitive key match instead of silently failing.
				found := false
				for k, val := range v {
					if strings.EqualFold(k, p) || strings.EqualFold(strings.ReplaceAll(k, "_", ""), strings.ReplaceAll(p, "_", "")) {
						cur, found = val, true
						break
					}
				}
				if !found {
					return ""
				}
			}
		case []interface{}:
			idx, err := strconv.Atoi(p)
			if err != nil || idx < 0 || idx >= len(v) {
				return ""
			}
			cur = v[idx]
		default:
			return ""
		}
	}
	if cur == nil {
		return ""
	}
	return toString(cur)
}

// toString converts an interface{} to string representation.
func toString(v interface{}) string {
	switch val := v.(type) {
	case string:
		return val
	case float64:
		// JSON numbers are float64; format without decimal if whole number
		if val == float64(int64(val)) {
			return strconv.FormatInt(int64(val), 10)
		}
		return strconv.FormatFloat(val, 'f', -1, 64)
	case bool:
		return strconv.FormatBool(val)
	case int:
		return strconv.Itoa(val)
	case int64:
		return strconv.FormatInt(val, 10)
	default:
		// fallback to JSON marshaling for complex types
		b, _ := json.Marshal(v)
		return string(b)
	}
}