package service

import (
	"testing"

	"github.com/bhukkad/admin-go/internal/model"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func TestStableBucket(t *testing.T) {
	tests := []struct {
		name    string
		key     string
		subject string
	}{
		{name: "simple", key: "new_checkout_flow", subject: "user-1"},
		{name: "uuid subject", key: "recommendation_engine", subject: uuid.New().String()},
		{name: "empty", key: "", subject: ""},
		{name: "unicode", key: "flag-é", subject: "üser-2"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			first := StableBucket(tt.key, tt.subject)
			assert.GreaterOrEqual(t, first, 0)
			assert.Less(t, first, 100)
			assert.Equal(t, first, StableBucket(tt.key, tt.subject), "bucket must be deterministic")
		})
	}
}

func TestEvaluateFeatureFlag(t *testing.T) {
	userA := uuid.New()
	userB := uuid.New()

	tests := []struct {
		name   string
		flag   *model.FeatureFlag
		userID *uuid.UUID
		role   string
		email  string
		want   bool
	}{
		{
			name: "nil flag disabled",
			flag: nil,
			want: false,
		},
		{
			name: "flag disabled",
			flag: &model.FeatureFlag{Key: "k", Enabled: false, RolloutPct: 100},
			want: false,
		},
		{
			name: "full rollout",
			flag: &model.FeatureFlag{Key: "k", Enabled: true, RolloutPct: 100},
			want: true,
		},
		{
			name: "zero rollout",
			flag: &model.FeatureFlag{Key: "k", Enabled: true, RolloutPct: 0},
			want: false,
		},
		{
			name:   "partial rollout without user disabled",
			flag:   &model.FeatureFlag{Key: "k", Enabled: true, RolloutPct: 50},
			userID: nil,
			want:   false,
		},
		{
			name:   "partial rollout user A",
			flag:   &model.FeatureFlag{Key: "k", Enabled: true, RolloutPct: 50},
			userID: &userA,
			want:   StableBucket("k", userA.String()) < 50,
		},
		{
			name:   "partial rollout user B",
			flag:   &model.FeatureFlag{Key: "k", Enabled: true, RolloutPct: 50},
			userID: &userB,
			want:   StableBucket("k", userB.String()) < 50,
		},
		{
			name:   "targeting role match",
			flag:   &model.FeatureFlag{Key: "k", Enabled: true, RolloutPct: 100, Rules: `{"roles":["admin"]}`},
			userID: &userA,
			role:   "admin",
			want:   true,
		},
		{
			name:   "targeting role mismatch",
			flag:   &model.FeatureFlag{Key: "k", Enabled: true, RolloutPct: 100, Rules: `{"roles":["admin"]}`},
			userID: &userA,
			role:   "support",
			want:   false,
		},
		{
			name:   "targeting email domain match",
			flag:   &model.FeatureFlag{Key: "k", Enabled: true, RolloutPct: 100, Rules: `{"email_domains":["bhukkad.com"]}`},
			userID: &userA,
			email:  "person@bhukkad.com",
			want:   true,
		},
		{
			name:   "targeting user id match",
			flag:   &model.FeatureFlag{Key: "k", Enabled: true, RolloutPct: 100, Rules: `{"user_ids":["` + userA.String() + `"]}`},
			userID: &userA,
			want:   true,
		},
		{
			name:   "malformed rules treated as no targeting",
			flag:   &model.FeatureFlag{Key: "k", Enabled: true, RolloutPct: 100, Rules: `{not-json`},
			userID: &userA,
			want:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, EvaluateFeatureFlag(tt.flag, tt.userID, tt.role, tt.email))
		})
	}
}
