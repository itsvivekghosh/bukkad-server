package database

import (
	"runtime"
	"testing"
)

func TestPoolBudgetFromEnv_DefaultNoPrefork(t *testing.T) {
	t.Setenv("TEST_DB_MAX_CONNS", "")
	max, min := PoolBudgetFromEnv("TEST_DB_MAX_CONNS", 64, false)
	if max != 64 {
		t.Fatalf("expected max 64, got %d", max)
	}
	if min != 16 {
		t.Fatalf("expected min 16, got %d", min)
	}
}

func TestPoolBudgetFromEnv_EnvOverride(t *testing.T) {
	t.Setenv("TEST_DB_MAX_CONNS", "128")
	max, _ := PoolBudgetFromEnv("TEST_DB_MAX_CONNS", 64, false)
	if max != 128 {
		t.Fatalf("expected max 128 from env, got %d", max)
	}
}

func TestPoolBudgetFromEnv_InvalidEnvFallsBack(t *testing.T) {
	t.Setenv("TEST_DB_MAX_CONNS", "not-a-number")
	max, _ := PoolBudgetFromEnv("TEST_DB_MAX_CONNS", 48, false)
	if max != 48 {
		t.Fatalf("expected fallback 48, got %d", max)
	}
}

func TestPoolBudgetFromEnv_PreforkDividesBudget(t *testing.T) {
	t.Setenv("TEST_DB_MAX_CONNS", "96")
	max, min := PoolBudgetFromEnv("TEST_DB_MAX_CONNS", 96, true)
	children := int32(runtime.NumCPU())
	expected := int32(96) / children
	if expected < 2 {
		expected = 2
	}
	if max != expected {
		t.Fatalf("expected per-child max %d, got %d", expected, max)
	}
	if min >= max && max > 1 {
		t.Fatalf("min %d must be < max %d", min, max)
	}
}

func TestPoolBudgetFromEnv_SmallBudgetFloorsAtTwo(t *testing.T) {
	t.Setenv("TEST_DB_MAX_CONNS", "4")
	max, min := PoolBudgetFromEnv("TEST_DB_MAX_CONNS", 4, true)
	if max < 2 {
		t.Fatalf("expected floor of 2, got %d", max)
	}
	if min < 1 {
		t.Fatalf("expected min >= 1, got %d", min)
	}
}
