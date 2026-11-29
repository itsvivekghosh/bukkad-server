package service

import (
	"regexp"
	"strings"
)

// Intent represents a classified user intent.
type Intent string

const (
	IntentOrderStatus   Intent = "ORDER_STATUS"
	IntentRefund        Intent = "REFUND"
	IntentOrderTracking Intent = "ORDER_TRACKING"
	IntentSupportTicket Intent = "SUPPORT_TICKET"
	IntentGreeting      Intent = "GREETING"
	IntentUnknown       Intent = "UNKNOWN"
)

// IntentClassifier classifies user messages into intents using keyword matching.
type IntentClassifier struct {
	keywords map[Intent][]string
}

// NewIntentClassifier creates a classifier with default keyword rules.
func NewIntentClassifier() *IntentClassifier {
	return &IntentClassifier{keywords: map[Intent][]string{
		IntentOrderStatus:   {"order status", "where is my order", "order confirmed", "status of order"},
		IntentRefund:        {"refund", "money back", "cancel order", "return"},
		IntentOrderTracking: {"track", "tracking", "delivery status", "where is my delivery"},
		IntentSupportTicket: {"complaint", "issue", "problem", "help", "support", "raise ticket"},
		IntentGreeting:      {"hi", "hello", "hey", "good morning", "good evening"},
	}}
}

// Classify returns the best-matching intent for a message.
func (c *IntentClassifier) Classify(message string) Intent {
	msg := strings.ToLower(strings.TrimSpace(message))
	if msg == "" {
		return IntentUnknown
	}
	best := IntentUnknown
	bestScore := 0
	for intent, kws := range c.keywords {
		score := 0
		for _, kw := range kws {
			if strings.Contains(msg, kw) {
				score += len(kw)
			}
		}
		if score > bestScore {
			bestScore = score
			best = intent
		}
	}
	return best
}

// PiiRedactor redacts personally identifiable information from text.
type PiiRedactor struct {
	emailRe  *regexp.Regexp
	phoneRe  *regexp.Regexp
	otpRe    *regexp.Regexp
}

// NewPiiRedactor creates a redactor.
func NewPiiRedactor() *PiiRedactor {
	return &PiiRedactor{
		emailRe: regexp.MustCompile(`[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}`),
		phoneRe: regexp.MustCompile(`\b\d{10}\b`),
		otpRe:   regexp.MustCompile(`\b\d{6}\b`),
	}
}

// Redact masks emails, phone numbers, and 6-digit OTPs.
func (r *PiiRedactor) Redact(text string) string {
	text = r.emailRe.ReplaceAllString(text, "[EMAIL]")
	text = r.phoneRe.ReplaceAllString(text, "[PHONE]")
	text = r.otpRe.ReplaceAllString(text, "[OTP]")
	return text
}