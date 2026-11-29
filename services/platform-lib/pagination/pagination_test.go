package pagination

import (
	"testing"
)

func TestPagination(t *testing.T) {
	p := NewPaginator(1, 10, 100)
	if p.Page != 1 {
		t.Fatalf("expected page 1, got %d", p.Page)
	}
	if p.PageSize != 10 {
		t.Fatalf("expected pageSize 10, got %d", p.PageSize)
	}
	if p.Total != 100 {
		t.Fatalf("expected total 100, got %d", p.Total)
	}
	if p.TotalPages != 10 {
		t.Fatalf("expected totalPages 10, got %d", p.TotalPages)
	}
	if !p.HasNext {
		t.Fatal("expected hasNext true")
	}
	if p.HasPrev {
		t.Fatal("expected hasPrev false")
	}
}

func TestPagination_LastPage(t *testing.T) {
	p := NewPaginator(10, 10, 100)
	if p.TotalPages != 10 {
		t.Fatalf("expected totalPages 10, got %d", p.TotalPages)
	}
	if p.HasNext {
		t.Fatal("expected hasNext false for last page")
	}
	if !p.HasPrev {
		t.Fatal("expected hasPrev true for last page")
	}
}

func TestPagination_SinglePage(t *testing.T) {
	p := NewPaginator(1, 100, 5)
	if p.TotalPages != 1 {
		t.Fatalf("expected totalPages 1, got %d", p.TotalPages)
	}
	if p.HasNext {
		t.Fatal("expected hasNext false for single page")
	}
	if p.HasPrev {
		t.Fatal("expected hasPrev false for single page")
	}
}