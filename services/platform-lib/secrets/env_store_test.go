package secrets

import (
	"context"
	"testing"
)

func TestEnvStore(t *testing.T) {
	t.Setenv("TEST_SECRET_KEY", "s3cr3t")
	store := NewEnvStore("")
	sec, err := store.Get(context.Background(), "TEST_SECRET_KEY")
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if sec.Value != "s3cr3t" {
		t.Fatalf("unexpected value %q", sec.Value)
	}
	if _, err := store.Get(context.Background(), "MISSING"); err != ErrSecretNotFound {
		t.Fatalf("expected ErrSecretNotFound, got %v", err)
	}
}

func TestEnvStorePrefix(t *testing.T) {
	t.Setenv("APP_DB_PASSWORD", "p@ss")
	store := NewEnvStore("APP_")
	sec, err := store.Get(context.Background(), "DB_PASSWORD")
	if err != nil || sec.Value != "p@ss" {
		t.Fatalf("prefix get: %v %v", sec, err)
	}
}

func TestFileStore(t *testing.T) {
	store := NewFileStore("# comment\nDB_URL=postgres://x\nAPI_KEY=abc\n")
	sec, err := store.Get(context.Background(), "API_KEY")
	if err != nil || sec.Value != "abc" {
		t.Fatalf("file get: %v %v", sec, err)
	}
	if _, err := store.Get(context.Background(), "DB_URL"); err != nil {
		t.Fatalf("db_url: %v", err)
	}
	list, _ := store.List(context.Background())
	if len(list) != 2 {
		t.Fatalf("expected 2 secrets, got %d", len(list))
	}
}