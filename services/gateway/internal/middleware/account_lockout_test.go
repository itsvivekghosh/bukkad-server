package middleware

import "testing"

func TestAccountLockout(t *testing.T) {
	f := NewEdgeAccountLockoutFilter(true, 3, 900, 900)
	if f.IsLocked("u1") {
		t.Fatal("should not be locked initially")
	}
	f.RecordFailure("u1")
	f.RecordFailure("u1")
	if f.IsLocked("u1") {
		t.Fatal("should not be locked before threshold")
	}
	f.RecordFailure("u1") // threshold reached
	if !f.IsLocked("u1") {
		t.Fatal("should be locked at threshold")
	}
	f.Reset("u1")
	if f.IsLocked("u1") {
		t.Fatal("should be unlocked after reset")
	}
}

func TestAccountLockoutDisabled(t *testing.T) {
	f := NewEdgeAccountLockoutFilter(false, 1, 900, 900)
	f.RecordFailure("u1")
	if f.IsLocked("u1") {
		// IsLocked still tracks even when disabled; middleware skips. Just ensure no panic.
		t.Log("locked state tracked but middleware disabled")
	}
}