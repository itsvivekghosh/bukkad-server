package service

import (
	"testing"
	"time"

	"github.com/bhukkad/engagement-go/internal/model"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestBadgeTierForPoints(t *testing.T) {
	tests := []struct {
		name   string
		points int
		want   string
	}{
		{name: "no tier below bronze", points: 0, want: "none"},
		{name: "bronze threshold", points: 100, want: "bronze"},
		{name: "silver threshold", points: 500, want: "silver"},
		{name: "gold threshold", points: 1000, want: "gold"},
		{name: "platinum threshold", points: 2500, want: "platinum"},
		{name: "diamond threshold", points: 5000, want: "diamond"},
		{name: "above diamond", points: 999999, want: "diamond"},
		{name: "just below silver", points: 499, want: "bronze"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, BadgeTierForPoints(tt.points))
		})
	}
}

func TestRankLeaderboard(t *testing.T) {
	u1 := uuid.MustParse("00000000-0000-0000-0000-000000000001")
	u2 := uuid.MustParse("00000000-0000-0000-0000-000000000002")
	u3 := uuid.MustParse("00000000-0000-0000-0000-000000000003")
	u4 := uuid.MustParse("00000000-0000-0000-0000-000000000004")

	tests := []struct {
		name      string
		entries   []*model.LeaderboardEntry
		wantOrder []uuid.UUID
		wantRanks []int
	}{
		{
			name: "descending order with competition ranks",
			entries: []*model.LeaderboardEntry{
				{UserID: u1, Score: 10},
				{UserID: u2, Score: 30},
				{UserID: u3, Score: 30},
				{UserID: u4, Score: 5},
			},
			// 30,30 tie -> ranks 1,1; next 10 -> rank 3; next 5 -> rank 4
			wantOrder: []uuid.UUID{u2, u3, u1, u4},
			wantRanks: []int{1, 1, 3, 4},
		},
		{
			name:      "empty",
			entries:   []*model.LeaderboardEntry{},
			wantOrder: []uuid.UUID{},
			wantRanks: []int{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := RankLeaderboard(tt.entries)
			require.Len(t, got, len(tt.wantOrder))
			for i := range got {
				assert.Equal(t, tt.wantOrder[i], got[i].UserID)
				assert.Equal(t, tt.wantRanks[i], got[i].Rank)
			}
		})
	}
}

func TestRankLeaderboardTiesShareRank(t *testing.T) {
	u1 := uuid.New()
	u2 := uuid.New()
	u3 := uuid.New()

	entries := RankLeaderboard([]*model.LeaderboardEntry{
		{UserID: u1, Score: 50},
		{UserID: u2, Score: 50},
		{UserID: u3, Score: 10},
	})

	assert.Equal(t, 1, entries[0].Rank)
	assert.Equal(t, 1, entries[1].Rank)
	assert.Equal(t, 3, entries[2].Rank)
}

func TestRenderTemplate(t *testing.T) {
	tests := []struct {
		name string
		tmpl string
		vars map[string]string
		want string
	}{
		{
			name: "single variable",
			tmpl: "Hello {{name}}!",
			vars: map[string]string{"name": "Vivek"},
			want: "Hello Vivek!",
		},
		{
			name: "multiple variables",
			tmpl: "{{greeting}}, {{name}} — order {{order_id}} is {{status}}",
			vars: map[string]string{
				"greeting": "Hi",
				"name":     "Vivek",
				"order_id": "42",
				"status":   "confirmed",
			},
			want: "Hi, Vivek — order 42 is confirmed",
		},
		{
			name: "missing variable left intact",
			tmpl: "Hello {{name}}, code {{code}}",
			vars: map[string]string{"name": "Vivek"},
			want: "Hello Vivek, code {{code}}",
		},
		{
			name: "empty template",
			tmpl: "",
			vars: map[string]string{"name": "Vivek"},
			want: "",
		},
		{
			name: "no variables",
			tmpl: "Static body",
			vars: nil,
			want: "Static body",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, RenderTemplate(tt.tmpl, tt.vars))
		})
	}
}

func TestLeaderboardPeriodBounds(t *testing.T) {
	now := time.Date(2026, time.November, 22, 15, 30, 0, 0, time.UTC) // Sunday

	dailyStart, dailyEnd := LeaderboardPeriodBounds("daily", now)
	assert.Equal(t, time.Date(2026, time.November, 22, 0, 0, 0, 0, time.UTC), dailyStart)
	assert.Equal(t, time.Date(2026, time.November, 23, 0, 0, 0, 0, time.UTC), dailyEnd)

	weeklyStart, weeklyEnd := LeaderboardPeriodBounds("weekly", now)
	assert.Equal(t, time.Date(2026, time.November, 16, 0, 0, 0, 0, time.UTC), weeklyStart)
	assert.Equal(t, time.Date(2026, time.November, 23, 0, 0, 0, 0, time.UTC), weeklyEnd)

	monthlyStart, monthlyEnd := LeaderboardPeriodBounds("monthly", now)
	assert.Equal(t, time.Date(2026, time.November, 1, 0, 0, 0, 0, time.UTC), monthlyStart)
	assert.Equal(t, time.Date(2026, time.December, 1, 0, 0, 0, 0, time.UTC), monthlyEnd)
}

func TestCalculateReferralPayout(t *testing.T) {
	tests := []struct {
		name    string
		base    string
		percent string
		want    string
	}{
		{name: "ten percent of one hundred", base: "100", percent: "10", want: "10"},
		{name: "two point five percent rounds", base: "33.33", percent: "2.5", want: "0.83"},
		{name: "full value", base: "250.00", percent: "100", want: "250"},
		{name: "zero base", base: "0", percent: "50", want: "0"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			base, err := decimal.NewFromString(tt.base)
			require.NoError(t, err)
			percent, err := decimal.NewFromString(tt.percent)
			require.NoError(t, err)
			got := CalculateReferralPayout(base, percent)
			want, err := decimal.NewFromString(tt.want)
			require.NoError(t, err)
			assert.True(t, got.Equal(want), "expected %s, got %s", want, got)
		})
	}
}
