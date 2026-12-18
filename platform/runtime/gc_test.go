package runtime_test

import (
	"runtime/debug"
	"testing"

	platformruntime "github.com/bhukkad/platform/runtime"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestInitGC(t *testing.T) {
	prev := debug.SetGCPercent(100)
	defer debug.SetGCPercent(prev)
	assert.NotPanics(t, func() { platformruntime.InitGC() })
	// SetGCPercent returns previous; calling again returns what InitGC set (50).
	prev2 := debug.SetGCPercent(100)
	assert.Equal(t, 50, prev2)
}

func TestTuneForHighThroughput(t *testing.T) {
	prev := debug.SetGCPercent(100)
	defer debug.SetGCPercent(prev)
	assert.NotPanics(t, func() { platformruntime.TuneForHighThroughput() })
	assert.Equal(t, 25, debug.SetGCPercent(100))
}

func TestTuneForLowLatency(t *testing.T) {
	prev := debug.SetGCPercent(100)
	defer debug.SetGCPercent(prev)
	assert.NotPanics(t, func() { platformruntime.TuneForLowLatency() })
	assert.Equal(t, 10, debug.SetGCPercent(100))
}

func TestAllTuningFunctionsIdempotent(t *testing.T) {
	prev := debug.SetGCPercent(100)
	prevLimit := debug.SetMemoryLimit(-1)
	defer func() { debug.SetGCPercent(prev); debug.SetMemoryLimit(prevLimit) }()
	for i := 0; i < 3; i++ {
		platformruntime.InitGC()
		platformruntime.TuneForHighThroughput()
		platformruntime.TuneForLowLatency()
	}
	require.Equal(t, 10, debug.SetGCPercent(100))
}
