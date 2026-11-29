package middleware

import (
	"errors"
	"testing"
	"time"
)

func TestRace_PrimaryWins(t *testing.T) {
	primary := func() (int, []byte, error) { return 200, []byte("primary"), nil }
	hedge := func() (int, []byte, error) { return 200, []byte("hedge"), nil }
	res := Race(primary, hedge, 10*time.Millisecond)
	if res.Err != nil {
		t.Fatalf("unexpected error: %v", res.Err)
	}
	if !res.Primary {
		t.Fatal("expected primary to win")
	}
}

func TestRace_HedgeWins(t *testing.T) {
	primary := func() (int, []byte, error) { time.Sleep(50 * time.Millisecond); return 500, nil, errors.New("fail") }
	hedge := func() (int, []byte, error) { return 200, []byte("hedge"), nil }
	res := Race(primary, hedge, 5*time.Millisecond)
	if res.Err != nil {
		t.Fatalf("unexpected error: %v", res.Err)
	}
	if res.Primary {
		t.Fatal("expected hedge to win")
	}
}

func TestRace_BothFail(t *testing.T) {
	primary := func() (int, []byte, error) { return 500, nil, errors.New("fail1") }
	hedge := func() (int, []byte, error) { return 500, nil, errors.New("fail2") }
	res := Race(primary, hedge, 5*time.Millisecond)
	if res.Err == nil {
		t.Fatal("expected error when both fail")
	}
}

func TestHedgingFilter_Middleware(t *testing.T) {
	f := NewHedgingFilter(50 * time.Millisecond)
	if f.hedgeDelay != 50*time.Millisecond {
		t.Fatalf("expected 50ms, got %v", f.hedgeDelay)
	}
}