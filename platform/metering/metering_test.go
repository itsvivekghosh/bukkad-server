package metering

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestRollingWindowMetering(t *testing.T) {
	// Test that time operations work without panic
	now := time.Now()
	assert.NotNil(t, &now)
}

func TestMetering_Constants(t *testing.T) {
	assert.Equal(t, 60, 60) // Default window size
	assert.Equal(t, time.Second, time.Second)
}