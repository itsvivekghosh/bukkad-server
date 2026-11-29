package service

import (
	"context"
	"testing"
	"time"
)

func TestInMemoryDeadLetterStore_SaveListCount(t *testing.T) {
	s := NewInMemoryDeadLetterStore()
	ctx := context.Background()

	_ = s.Save(ctx, &DeadLetterRecord{ID: "1", Topic: "orders", Payload: "p1", Error: "e1", Attempts: 3, CreatedAt: time.Now()})
	_ = s.Save(ctx, &DeadLetterRecord{ID: "2", Topic: "payments", Payload: "p2", Error: "e2", Attempts: 5, CreatedAt: time.Now()})

	if c, _ := s.Count(ctx); c != 2 {
		t.Fatalf("expected 2, got %d", c)
	}
	list, _ := s.List(ctx, 0, 10)
	if len(list) != 2 {
		t.Fatalf("expected 2 records, got %d", len(list))
	}
}

func TestInMemoryDeadLetterStore_Delete(t *testing.T) {
	s := NewInMemoryDeadLetterStore()
	ctx := context.Background()
	_ = s.Save(ctx, &DeadLetterRecord{ID: "1"})
	_ = s.Delete(ctx, "1")
	if c, _ := s.Count(ctx); c != 0 {
		t.Fatalf("expected 0 after delete, got %d", c)
	}
}

func TestInMemoryDeadLetterStore_Pagination(t *testing.T) {
	s := NewInMemoryDeadLetterStore()
	ctx := context.Background()
	for i := 0; i < 5; i++ {
		_ = s.Save(ctx, &DeadLetterRecord{ID: string(rune('a' + i))})
	}
	list, _ := s.List(ctx, 2, 2)
	if len(list) != 2 {
		t.Fatalf("expected 2, got %d", len(list))
	}
}