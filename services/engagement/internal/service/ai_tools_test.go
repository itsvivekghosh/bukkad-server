package service

import "testing"

func TestIntentClassifier(t *testing.T) {
	c := NewIntentClassifier()
	cases := map[string]Intent{
		"where is my order":      IntentOrderStatus,
		"I want a refund":        IntentRefund,
		"track my delivery":      IntentOrderTracking,
		"I have a complaint":     IntentSupportTicket,
		"hello":                  IntentGreeting,
		"random gibberish xyz":   IntentUnknown,
	}
	for msg, want := range cases {
		if got := c.Classify(msg); got != want {
			t.Fatalf("classify(%q)=%s, want %s", msg, got, want)
		}
	}
}

func TestPiiRedactor(t *testing.T) {
	r := NewPiiRedactor()
	in := "contact me at john@example.com or 9876543210, otp 123456"
	out := r.Redact(in)
	for _, want := range []string{"[EMAIL]", "[PHONE]", "[OTP]"} {
		if !contains(out, want) {
			t.Fatalf("redacted %q missing %q", out, want)
		}
	}
	if contains(out, "john@example.com") || contains(out, "9876543210") {
		t.Fatalf("pii not redacted: %q", out)
	}
}

func contains(s, sub string) bool {
	return len(s) >= len(sub) && (s == sub || len(sub) == 0 || indexOf(s, sub) >= 0)
}

func indexOf(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}