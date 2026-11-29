package chaos

import (
	"fmt"
	"math/rand"
	"time"
)

// FaultType represents a type of chaos fault to inject.
type FaultType string

const (
	FaultLatency    FaultType = "latency"
	FaultError      FaultType = "error"
	FaultChaos      FaultType = "chaos"
	FaultThrottle   FaultType = "throttle"
)

// ChaosConfig defines fault injection behavior.
type ChaosConfig struct {
	Enabled    bool
	FaultRate  float64 // 0.0 to 1.0
	FaultTypes []FaultType
	MinLatency time.Duration
	MaxLatency time.Duration
}

// ChaosEngine injects faults for resilience testing (chaos engineering).
type ChaosEngine struct {
	cfg ChaosConfig
	rng *rand.Rand
}

// NewChaosEngine creates a chaos engine with the given config.
func NewChaosEngine(cfg ChaosConfig) *ChaosEngine {
	return &ChaosEngine{
		cfg: cfg,
		rng: rand.New(rand.NewSource(time.Now().UnixNano())),
	}
}

// Enabled returns true if chaos injection is enabled.
func (e *ChaosEngine) Enabled() bool {
	return e.cfg.Enabled
}

// ShouldInject returns true if a fault should be injected based on the fault rate.
func (e *ChaosEngine) ShouldInject() bool {
	if !e.cfg.Enabled {
		return false
	}
	return e.rng.Float64() < e.cfg.FaultRate
}

// Inject applies a chaos fault and returns an error if one should occur.
func (e *ChaosEngine) Inject(op string) error {
	if !e.ShouldInject() {
		return nil
	}
	faultType := e.cfg.FaultTypes[e.rng.Intn(len(e.cfg.FaultTypes))]
	switch faultType {
	case FaultLatency:
		latency := e.cfg.MinLatency + time.Duration(e.rng.Int63n(int64(e.cfg.MaxLatency-e.cfg.MinLatency)))
		time.Sleep(latency)
		return nil
	case FaultError:
		return fmt.Errorf("chaos fault injected for operation: %s", op)
	case FaultChaos:
		return fmt.Errorf("chaos failure: %s", op)
	case FaultThrottle:
		time.Sleep(2 * time.Second)
		return nil
	default:
		return fmt.Errorf("chaos fault injected for operation: %s", op)
	}
}

// SetRate updates the fault injection rate.
func (e *ChaosEngine) SetRate(rate float64) {
	if rate < 0 {
		rate = 0
	}
	if rate > 1 {
		rate = 1
	}
	e.cfg.FaultRate = rate
}

// NewDefaultConfig returns a sensible default chaos config (disabled by default).
func NewDefaultConfig() ChaosConfig {
	return ChaosConfig{
		Enabled:    false,
		FaultRate:  0.1,
		FaultTypes: []FaultType{FaultLatency, FaultError, FaultChaos},
		MinLatency: 50 * time.Millisecond,
		MaxLatency: 500 * time.Millisecond,
	}
}
