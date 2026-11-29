package discovery

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestEvaluateHealth(t *testing.T) {
	const (
		unhealthyThreshold = 3
		healthyThreshold   = 1
	)

	tests := []struct {
		name        string
		failures    int
		successes   int
		wantHealthy bool
		wantEject   bool
	}{
		{"first failure keeps healthy", 1, 0, false, false},
		{"below threshold keeps healthy", 2, 0, false, false},
		{"at threshold ejects", 3, 0, false, true},
		{"above threshold ejects", 5, 0, false, true},
		{"success recovers", 0, 1, true, false},
		{"success resets failure streak", 0, 3, true, false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			healthy, eject := EvaluateHealth(tc.failures, tc.successes, unhealthyThreshold, healthyThreshold)
			assert.Equal(t, tc.wantEject, eject)
			assert.Equal(t, tc.wantHealthy, healthy)
		})
	}
}

func TestEvaluateHealthThresholdDisabled(t *testing.T) {
	// A zero unhealthy threshold disables ejection.
	healthy, eject := EvaluateHealth(100, 0, 0, 1)
	assert.False(t, eject)
	assert.False(t, healthy)
}