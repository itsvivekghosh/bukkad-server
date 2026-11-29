package service

import (
	"encoding/json"
	"strings"

	"github.com/bhukkad/admin-go/internal/model"
	"github.com/google/uuid"
)

// StableBucket returns a deterministic bucket in [0, 100) for a (key, subject)
// pair. It mirrors the Java FeatureFlagService.stableHash so percentage
// rollouts are stable across replicas and ports.
func StableBucket(key, subject string) int {
	h := int64(1125899906842597)
	input := key + ":" + subject
	for _, r := range input {
		h = 31*h + int64(r)
	}
	rem := h % 100
	if rem < 0 {
		rem = -rem
	}
	return int(rem)
}

// ParseFeatureFlagRules decodes the JSON rules blob on a flag. An empty or
// malformed blob yields empty rules rather than an error.
func ParseFeatureFlagRules(raw string) model.FeatureFlagRules {
	var rules model.FeatureFlagRules
	if strings.TrimSpace(raw) == "" {
		return rules
	}
	_ = json.Unmarshal([]byte(raw), &rules)
	return rules
}

// EvaluateFeatureFlag decides whether a flag is active for the given subject.
// Rules (targeting) are evaluated first: if any targeting rule is configured the
// subject must match one of them. Percentage rollout is then applied using a
// stable hash of the user id, and finally the global enabled switch.
func EvaluateFeatureFlag(flag *model.FeatureFlag, userID *uuid.UUID, role, email string) bool {
	if flag == nil || !flag.Enabled {
		return false
	}

	rules := ParseFeatureFlagRules(flag.Rules)
	if hasTargeting(rules) && !matchesTargeting(rules, userID, role, email) {
		return false
	}

	pct := flag.RolloutPct
	if pct >= 100 {
		return true
	}
	if pct <= 0 {
		return false
	}
	if userID == nil {
		return false
	}
	return StableBucket(flag.Key, userID.String()) < pct
}

func hasTargeting(rules model.FeatureFlagRules) bool {
	return len(rules.UserIDs) > 0 || len(rules.Roles) > 0 || len(rules.EmailDomains) > 0
}

func matchesTargeting(rules model.FeatureFlagRules, userID *uuid.UUID, role, email string) bool {
	if userID != nil {
		for _, id := range rules.UserIDs {
			if id == userID.String() {
				return true
			}
		}
	}
	if role != "" {
		for _, r := range rules.Roles {
			if strings.EqualFold(r, role) {
				return true
			}
		}
	}
	if email != "" {
		addr := strings.ToLower(email)
		for _, domain := range rules.EmailDomains {
			d := strings.ToLower(strings.TrimPrefix(domain, "@"))
			if d != "" && strings.HasSuffix(addr, "@"+d) {
				return true
			}
		}
	}
	return false
}
