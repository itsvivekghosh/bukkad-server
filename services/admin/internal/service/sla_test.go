package service

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestSLADeadline(t *testing.T) {
	created := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)

	tests := []struct {
		name     string
		priority string
		want     time.Time
	}{
		{name: "high", priority: "HIGH", want: created.Add(4 * time.Hour)},
		{name: "medium", priority: "MEDIUM", want: created.Add(24 * time.Hour)},
		{name: "low", priority: "LOW", want: created.Add(72 * time.Hour)},
		{name: "lowercase normalized", priority: "high", want: created.Add(4 * time.Hour)},
		{name: "unknown falls back to medium", priority: "URGENT", want: created.Add(24 * time.Hour)},
		{name: "empty falls back to medium", priority: "", want: created.Add(24 * time.Hour)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.True(t, tt.want.Equal(SLADeadline(created, tt.priority)))
		})
	}
}

func TestIsSLABreached(t *testing.T) {
	now := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)

	tests := []struct {
		name     string
		created  time.Time
		priority string
		now      time.Time
		want     bool
	}{
		{
			name:     "high breached after 5h",
			created:  now.Add(-5 * time.Hour),
			priority: "HIGH",
			now:      now,
			want:     true,
		},
		{
			name:     "high not breached after 3h",
			created:  now.Add(-3 * time.Hour),
			priority: "HIGH",
			now:      now,
			want:     false,
		},
		{
			name:     "exactly at deadline not breached",
			created:  now.Add(-4 * time.Hour),
			priority: "HIGH",
			now:      now,
			want:     false,
		},
		{
			name:     "low not breached after 2 days",
			created:  now.Add(-48 * time.Hour),
			priority: "LOW",
			now:      now,
			want:     false,
		},
		{
			name:     "medium breached after 25h",
			created:  now.Add(-25 * time.Hour),
			priority: "MEDIUM",
			now:      now,
			want:     true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, IsSLABreached(tt.created, tt.priority, tt.now))
		})
	}
}
