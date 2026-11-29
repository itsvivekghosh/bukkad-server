package chaos

import (
	"testing"
	"time"
)

func TestChaosEngine_Disabled(t *testing.T) {
	e := NewChaosEngine(NewDefaultConfig())
	if e.Enabled() {
		t.Fatal("expected chaos to be disabled by default")
	}
	if e.ShouldInject() {
		t.Fatal("expected ShouldInject to return false when disabled")
	}
	if err := e.Inject("test-op"); err != nil {
		t.Fatalf("expected no error when disabled, got: %v", err)
	}
}

func TestChaosEngine_Enabled(t *testing.T) {
	e := NewChaosEngine(ChaosConfig{
		Enabled:    true,
		FaultRate:  1.0,
		FaultTypes: []FaultType{FaultError},
	})
	if !e.Enabled() {
		t.Fatal("expected chaos to be enabled")
	}
	if !e.ShouldInject() {
		t.Fatal("expected ShouldInject to return true with rate 1.0")
	}
	err := e.Inject("test-op")
	if err == nil {
		t.Fatal("expected error when chaos error fault is injected")
	}
}

func TestChaosEngine_SetRate(t *testing.T) {
	e := NewChaosEngine(NewDefaultConfig())
	e.SetRate(0.5)
	if e.cfg.FaultRate != 0.5 {
		t.Fatalf("expected fault rate 0.5, got %f", e.cfg.FaultRate)
	}
	e.SetRate(-1)
	if e.cfg.FaultRate != 0 {
		t.Fatalf("expected fault rate clamped to 0, got %f", e.cfg.FaultRate)
	}
	e.SetRate(2)
	if e.cfg.FaultRate != 1 {
		t.Fatalf("expected fault rate clamped to 1, got %f", e.cfg.FaultRate)
	}
}

func TestChaosEngine_Latency(t *testing.T) {
	e := NewChaosEngine(ChaosConfig{
		Enabled:    true,
		FaultRate:  1.0,
		FaultTypes: []FaultType{FaultLatency},
		MinLatency: 10 * time.Millisecond,
		MaxLatency: 20 * time.Millisecond,
	})
	start := time.Now()
	err := e.Inject("test-op")
	elapsed := time.Since(start)
	if err != nil {
		t.Fatalf("expected no error for latency fault, got: %v", err)
	}
	if elapsed < 10*time.Millisecond {
		t.Fatalf("expected at least 10ms latency, got %v", elapsed)
	}
}
