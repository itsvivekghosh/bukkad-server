package service

import (
	"encoding/json"
	"strings"
)

// sensitiveAuditKeys are normalized (lowercase, underscores removed) field
// names whose values must never be written to an audit log.
var sensitiveAuditKeys = map[string]struct{}{
	"password":      {},
	"passwordhash":  {},
	"token":         {},
	"accesstoken":   {},
	"refreshtoken":  {},
	"secret":        {},
	"authorization": {},
	"jwt":           {},
	"apikey":        {},
	"clientsecret":  {},
	"privatekey":    {},
	"creditcard":    {},
	"cardnumber":    {},
	"cvv":           {},
}

func normalizeAuditKey(key string) string {
	return strings.ToLower(strings.ReplaceAll(strings.TrimSpace(key), "_", ""))
}

// SanitizeAuditPayload returns a copy of payload with sensitive fields redacted
// so secrets and tokens never reach persistent audit logs.
func SanitizeAuditPayload(payload map[string]interface{}) map[string]interface{} {
	if payload == nil {
		return nil
	}
	out := make(map[string]interface{}, len(payload))
	for k, v := range payload {
		if _, sensitive := sensitiveAuditKeys[normalizeAuditKey(k)]; sensitive {
			out[k] = "[REDACTED]"
			continue
		}
		out[k] = v
	}
	return out
}

// MarshalAuditPayload renders an audit payload as sanitized JSON. It returns an
// empty string for nil payloads and never includes redacted secrets.
func MarshalAuditPayload(payload map[string]interface{}) string {
	if payload == nil {
		return ""
	}
	clean := SanitizeAuditPayload(payload)
	b, err := json.Marshal(clean)
	if err != nil {
		return ""
	}
	return string(b)
}
