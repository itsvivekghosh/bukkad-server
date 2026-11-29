package storage

import (
	"context"
	"io"
	"strings"
	"testing"
)

type memS3 struct {
	objs map[string][]byte
}

func newMemS3() *memS3 { return &memS3{objs: map[string][]byte{}} }
func (m *memS3) PutObject(_ context.Context, _, key string, body io.Reader) error {
	b, _ := io.ReadAll(body)
	m.objs[key] = b
	return nil
}
func (m *memS3) GetObject(_ context.Context, _, key string) ([]byte, error) {
	if b, ok := m.objs[key]; ok {
		return b, nil
	}
	return nil, ErrNotFound
}
func (m *memS3) DeleteObject(_ context.Context, _, key string) error { delete(m.objs, key); return nil }
func (m *memS3) ListObjects(_ context.Context, _, prefix string) ([]string, error) {
	var out []string
	for k := range m.objs {
		if strings.HasPrefix(k, prefix) {
			out = append(out, k)
		}
	}
	return out, nil
}

func TestS3Storage(t *testing.T) {
	s := NewS3Storage(newMemS3(), "bucket")
	ctx := context.Background()
	if err := s.Put(ctx, "/img/a.png", []byte("data")); err != nil {
		t.Fatal(err)
	}
	got, err := s.Get(ctx, "/img/a.png")
	if err != nil || string(got) != "data" {
		t.Fatalf("get: %v %q", err, got)
	}
	if ok, _ := s.Exists(ctx, "img/a.png"); !ok {
		t.Fatal("expected exists")
	}
	keys, _ := s.List(ctx, "img/")
	if len(keys) != 1 {
		t.Fatalf("expected 1 key, got %d", len(keys))
	}
	if err := s.Delete(ctx, "img/a.png"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Get(ctx, "img/a.png"); err != ErrNotFound {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}