package service

import (
	"context"
	"testing"
)

func TestLikeCounterManager_IncrementDecrement(t *testing.T) {
	m := NewLikeCounterManager()
	ctx := context.Background()

	if got := m.Increment(ctx, 1); got != 1 {
		t.Fatalf("expected 1, got %d", got)
	}
	if got := m.Increment(ctx, 1); got != 2 {
		t.Fatalf("expected 2, got %d", got)
	}
	if got := m.Decrement(ctx, 1); got != 1 {
		t.Fatalf("expected 1, got %d", got)
	}
	if got := m.Get(ctx, 1); got != 1 {
		t.Fatalf("expected 1, got %d", got)
	}
}

func TestLikeCounterManager_DecrementFloor(t *testing.T) {
	m := NewLikeCounterManager()
	ctx := context.Background()
	if got := m.Decrement(ctx, 1); got != 0 {
		t.Fatalf("expected 0 (floor), got %d", got)
	}
}

func TestLikeCounterManager_Reset(t *testing.T) {
	m := NewLikeCounterManager()
	ctx := context.Background()
	m.Increment(ctx, 1)
	m.Reset(ctx, 1)
	if got := m.Get(ctx, 1); got != 0 {
		t.Fatalf("expected 0 after reset, got %d", got)
	}
}