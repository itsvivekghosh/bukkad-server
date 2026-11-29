package retry

import (
	"errors"
	"sync/atomic"
	"testing"
	"time"
)

func TestCircuitBreaker_ExecuteSuccess(t *testing.T) {
	cb := NewCircuitBreaker("test-service")
	var calls int32
	result, err := cb.Execute(func() (interface{}, error) {
		atomic.AddInt32(&calls, 1)
		return "success", nil
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result != "success" {
		t.Fatalf("expected success, got %v", result)
	}
	if atomic.LoadInt32(&calls) != 1 {
		t.Fatalf("expected 1 call, got %d", atomic.LoadInt32(&calls))
	}
}

func TestCircuitBreaker_ExecuteFailure(t *testing.T) {
	cb := NewCircuitBreaker("test-service")
	var calls int32
	_, err := cb.Execute(func() (interface{}, error) {
		atomic.AddInt32(&calls, 1)
		return nil, errors.New("service down")
	})
	if err == nil {
		t.Fatal("expected error for failing function")
	}
	if atomic.LoadInt32(&calls) != 1 {
		t.Fatalf("expected 1 call, got %d", atomic.LoadInt32(&calls))
	}
}

func TestCircuitBreaker_State(t *testing.T) {
	cb := NewCircuitBreaker("test-service")
	state := cb.State()
	if state != "closed" {
		t.Fatalf("expected closed state, got %s", state)
	}
}

func TestCircuitBreaker_ConcurrentExecute(t *testing.T) {
	cb := NewCircuitBreaker("test-service")
	var calls int32
	done := make(chan bool, 10)
	for i := 0; i < 10; i++ {
		go func() {
			cb.Execute(func() (interface{}, error) {
				atomic.AddInt32(&calls, 1)
				time.Sleep(10 * time.Millisecond)
				return "ok", nil
			})
			done <- true
		}()
	}
	for i := 0; i < 10; i++ {
		<-done
	}
	if atomic.LoadInt32(&calls) != 10 {
		t.Fatalf("expected 10 calls, got %d", atomic.LoadInt32(&calls))
	}
}
