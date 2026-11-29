package middleware

import (
	"net/http"
	"strings"
)

// hopByHopHeaders are connection-scoped and must never be forwarded to an
// upstream or replayed to a downstream client.
var hopByHopHeaders = map[string]struct{}{
	"connection":          {},
	"proxy-connection":    {},
	"keep-alive":          {},
	"proxy-authenticate":  {},
	"proxy-authorization": {},
	"te":                  {},
	"trailer":             {},
	"transfer-encoding":   {},
	"upgrade":             {},
}

// sensitiveHeaders must never be written to logs.
var sensitiveHeaders = map[string]struct{}{
	"authorization":   {},
	"proxy-authorization": {},
	"cookie":            {},
	"set-cookie":        {},
	"x-api-key":         {},
	"x-auth-token":      {},
	"x-access-token":    {},
	"x-refresh-token":   {},
}

// IsHopByHop reports whether name is a hop-by-hop header (case-insensitive).
func IsHopByHop(name string) bool {
	_, ok := hopByHopHeaders[strings.ToLower(name)]
	return ok
}

// IsSensitive reports whether name is a sensitive header (case-insensitive).
func IsSensitive(name string) bool {
	_, ok := sensitiveHeaders[strings.ToLower(name)]
	return ok
}

// SanitizeRequestHeaders strips hop-by-hop headers before forwarding upstream.
func SanitizeRequestHeaders(header http.Header) {
	for name := range header {
		if IsHopByHop(name) {
			header.Del(name)
		}
	}
}

// SanitizeResponseHeaders strips hop-by-hop headers and de-duplicates CORS
// allow headers (keeping the first value) before returning to the client.
func SanitizeResponseHeaders(header http.Header) {
	for name := range header {
		if IsHopByHop(name) {
			header.Del(name)
		}
	}
	DedupeCORS(header)
}

// DedupeCORS collapses duplicate Access-Control-Allow-* headers to their first
// value. Browsers reject responses carrying more than one such header.
func DedupeCORS(header http.Header) {
	for name, values := range header {
		if !isCORSAllowHeader(name) {
			continue
		}
		if len(values) > 1 {
			header.Set(name, values[0])
		}
	}
}

func isCORSAllowHeader(name string) bool {
	const prefix = "access-control-allow-"
	return len(name) >= len(prefix) && strings.EqualFold(name[:len(prefix)], prefix)
}

// RedactHeaders returns a copy of header with sensitive values replaced by a
// redaction marker. The input is never mutated.
func RedactHeaders(header http.Header) http.Header {
	out := make(http.Header, len(header))
	for name, values := range header {
		if IsSensitive(name) {
			redacted := make([]string, len(values))
			for i := range redacted {
				redacted[i] = "[REDACTED]"
			}
			out[name] = redacted
			continue
		}
		out[name] = append([]string(nil), values...)
	}
	return out
}

// RedactValue redacts a single header value if the header name is sensitive.
func RedactValue(name, value string) string {
	if IsSensitive(name) {
		return "[REDACTED]"
	}
	return value
}