package service

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestIdempotencyStore_GetSet(t *testing.T) {
	store := NewIdempotencyStore(time.Hour)
	ctx := context.Background()

	// miss
	_, _, ok := store.Get(ctx, "k1")
	if ok {
		t.Fatal("expected miss on empty store")
	}

	// set + hit
	store.Set(ctx, "k1", "resp1", nil)
	resp, err, ok := store.Get(ctx, "k1")
	if !ok || resp != "resp1" || err != nil {
		t.Fatalf("expected hit with resp1, got resp=%v err=%v ok=%v", resp, err, ok)
	}
}

func TestIdempotencyStore_Delete(t *testing.T) {
	store := NewIdempotencyStore(time.Hour)
	ctx := context.Background()
	store.Set(ctx, "k1", "resp1", nil)
	store.Delete(ctx, "k1")
	_, _, ok := store.Get(ctx, "k1")
	if ok {
		t.Fatal("expected miss after delete")
	}
}

func TestIdempotencyStore_Expiry(t *testing.T) {
	store := NewIdempotencyStore(1 * time.Millisecond)
	ctx := context.Background()
	store.Set(ctx, "k1", "resp1", nil)
	time.Sleep(5 * time.Millisecond)
	_, _, ok := store.Get(ctx, "k1")
	if ok {
		t.Fatal("expected miss after TTL expiry")
	}
}

func TestIdempotencyStore_ErrorResponse(t *testing.T) {
	store := NewIdempotencyStore(time.Hour)
	ctx := context.Background()
	store.Set(ctx, "k1", nil, errors.New("boom"))
	_, err, ok := store.Get(ctx, "k1")
	if !ok || err == nil {
		t.Fatalf("expected cached error, got ok=%v err=%v", ok, err)
	}
}