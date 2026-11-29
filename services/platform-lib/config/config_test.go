package config

import (
	"os"
	"testing"
)

func TestGetEnv(t *testing.T) {
	// Test fallback when env var not set
	os.Unsetenv("TEST_KEY_NOT_SET")
	result := GetEnv("TEST_KEY_NOT_SET", "fallback")
	if result != "fallback" {
		t.Fatalf("expected fallback, got %s", result)
	}

	// Test env var value
	os.Setenv("TEST_KEY_SET", "env_value")
	result = GetEnv("TEST_KEY_SET", "fallback")
	if result != "env_value" {
		t.Fatalf("expected env_value, got %s", result)
	}
}

func TestGetEnv_EmptyValue(t *testing.T) {
	os.Setenv("TEST_EMPTY", "")
	result := GetEnv("TEST_EMPTY", "fallback")
	if result != "fallback" {
		t.Fatalf("expected fallback for empty value, got %s", result)
	}
}