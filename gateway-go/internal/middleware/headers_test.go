package middleware

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestIsHopByHop(t *testing.T) {
	tests := []struct {
		name  string
		value string
		want  bool
	}{
		{"connection", "Connection", true},
		{"keep-alive", "Keep-Alive", true},
		{"te", "TE", true},
		{"transfer-encoding", "Transfer-Encoding", true},
		{"proxy-connection", "Proxy-Connection", true},
		{"content-type", "Content-Type", false},
		{"x-request-id", "X-Request-ID", false},
		{"empty", "", false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, IsHopByHop(tc.value))
		})
	}
}

func TestSanitizeResponseHeaders(t *testing.T) {
	h := http.Header{}
	h.Add("Connection", "keep-alive")
	h.Add("Transfer-Encoding", "chunked")
	h.Add("Content-Type", "application/json")
	h.Add("Access-Control-Allow-Origin", "https://a.example")
	h.Add("Access-Control-Allow-Origin", "https://b.example")

	SanitizeResponseHeaders(h)

	assert.Empty(t, h.Get("Connection"))
	assert.Empty(t, h.Get("Transfer-Encoding"))
	assert.Equal(t, "application/json", h.Get("Content-Type"))
	// Duplicate CORS header collapses to first value.
	assert.Equal(t, []string{"https://a.example"}, h.Values("Access-Control-Allow-Origin"))
}

func TestSanitizeRequestHeaders(t *testing.T) {
	h := http.Header{}
	h.Set("Proxy-Connection", "keep-alive")
	h.Set("TE", "trailers")
	h.Set("Authorization", "Bearer secret")
	h.Set("Content-Type", "application/grpc")

	SanitizeRequestHeaders(h)

	assert.Empty(t, h.Get("Proxy-Connection"))
	assert.Empty(t, h.Get("TE"))
	assert.Equal(t, "Bearer secret", h.Get("Authorization"))
	assert.Equal(t, "application/grpc", h.Get("Content-Type"))
}

func TestRedactHeaders(t *testing.T) {
	h := http.Header{}
	h.Set("Authorization", "Bearer super-secret-token")
	h.Set("X-Api-Key", "abc123")
	h.Set("Cookie", "session=xyz")
	h.Set("X-Request-Id", "req-1")

	out := RedactHeaders(h)

	assert.Equal(t, "[REDACTED]", out.Get("Authorization"))
	assert.Equal(t, "[REDACTED]", out.Get("X-Api-Key"))
	assert.Equal(t, "[REDACTED]", out.Get("Cookie"))
	assert.Equal(t, "req-1", out.Get("X-Request-Id"))

	// Input must not be mutated.
	assert.Equal(t, "Bearer super-secret-token", h.Get("Authorization"))
}

func TestRedactValue(t *testing.T) {
	assert.Equal(t, "[REDACTED]", RedactValue("Authorization", "Bearer x"))
	assert.Equal(t, "keep", RedactValue("X-Trace", "keep"))
}