package middleware

import "strings"

// isHopByHopHeader returns true if the header is a hop-by-hop header
// that should not be forwarded to upstream services.
func isHopByHopHeader(header string) bool {
	switch strings.ToLower(header) {
	case "connection", "keep-alive", "proxy-authenticate", "proxy-authorization",
		"te", "trailers", "transfer-encoding", "upgrade":
		return true
	default:
		return false
	}
}
