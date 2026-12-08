package ai

import (
	"regexp"
	"strings"
)

type PiiRedactor struct {
	patterns map[string]*regexp.Regexp
}

func NewPiiRedactor() *PiiRedactor {
	return &PiiRedactor{
		patterns: map[string]*regexp.Regexp{
			"email":        regexp.MustCompile(`[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}`),
			"phone":        regexp.MustCompile(`(?:\+?\d{1,3}[-.\s]?)?\(?\d{3}\)?[-.\s]?\d{3}[-.\s]?\d{4}`),
			"credit_card":  regexp.MustCompile(`\b(?:\d{4}[-\s]?){3}\d{4}\b`),
			"ssn":          regexp.MustCompile(`\b\d{3}-\d{2}-\d{4}\b`),
			"aadhaar":      regexp.MustCompile(`\b\d{4}\s\d{4}\s\d{4}\b`),
			"pan":          regexp.MustCompile(`\b[A-Z]{5}\d{4}[A-Z]{1}\b`),
			"ip_address":   regexp.MustCompile(`\b(?:\d{1,3}\.){3}\d{1,3}\b`),
		},
	}
}

func (r *PiiRedactor) Redact(text string) string {
	result := text
	for _, re := range r.patterns {
		result = re.ReplaceAllStringFunc(result, func(match string) string {
			return r.maskString(match)
		})
	}
	return result
}

func (r *PiiRedactor) RedactWithLabels(text string) (string, map[string][]string) {
	result := text
	found := make(map[string][]string)
	
	for label, re := range r.patterns {
		matches := re.FindAllString(text, -1)
		if len(matches) > 0 {
			found[label] = matches
			for _, match := range matches {
				result = strings.ReplaceAll(result, match, r.maskString(match))
			}
		}
	}
	
	return result, found
}

func (r *PiiRedactor) maskString(s string) string {
	if len(s) <= 4 {
		return strings.Repeat("*", len(s))
	}
	// Show first and last char, mask middle
	return string(s[0]) + strings.Repeat("*", len(s)-2) + string(s[len(s)-1])
}