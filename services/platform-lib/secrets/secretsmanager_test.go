package secrets

import (
	"context"
	"testing"
	"time"
)

type memSM struct{ data map[string]string }

func (m *memSM) GetSecretValue(_ context.Context, id string) (string, error) {
	if v, ok := m.data[id]; ok {
		return v, nil
	}
	return "", ErrSecretNotFound
}
func (m *memSM) PutSecretValue(_ context.Context, id, v string) error { m.data[id] = v; return nil }
func (m *memSM) DeleteSecret(_ context.Context, id string) error     { delete(m.data, id); return nil }
func (m *memSM) ListSecrets(_ context.Context) ([]string, error) {
	var out []string
	for k := range m.data {
		out = append(out, k)
	}
	return out, nil
}

func TestSecretsManagerStore(t *testing.T) {
	sm := &memSM{data: map[string]string{"DB_PASS": "s3cr3t"}}
	store := NewSecretsManagerStore(sm, time.Minute)
	sec, err := store.Get(context.Background(), "DB_PASS")
	if err != nil || sec.Value != "s3cr3t" {
		t.Fatalf("get: %v %v", sec, err)
	}
	// cached second call
	if _, err := store.Get(context.Background(), "DB_PASS"); err != nil {
		t.Fatal(err)
	}
	if err := store.Set(context.Background(), &Secret{Key: "NEW", Value: "v"}); err != nil {
		t.Fatal(err)
	}
	if v, _ := store.Get(context.Background(), "NEW"); v.Value != "v" {
		t.Fatalf("expected v, got %q", v.Value)
	}
	list, _ := store.List(context.Background())
	if len(list) != 2 {
		t.Fatalf("expected 2, got %d", len(list))
	}
}