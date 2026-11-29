package service

import (
	"context"
	"testing"

	"com.bhukkad/catalog/internal/entity"
)

func TestSearchSyncProjection_UpsertAndSearch(t *testing.T) {
	p := NewSearchSyncProjection()
	ctx := context.Background()

	_ = p.Upsert(ctx, SearchDocument{ID: "1", RestaurantID: 1, Name: "Pizza Palace", Cuisine: "Italian", City: "Mumbai"})
	_ = p.Upsert(ctx, SearchDocument{ID: "2", RestaurantID: 2, Name: "Burger Barn", Cuisine: "American", City: "Delhi"})

	if p.Count() != 2 {
		t.Fatalf("expected 2 docs, got %d", p.Count())
	}

	results := p.Search(ctx, "pizza", 10)
	if len(results) != 1 || results[0].Name != "Pizza Palace" {
		t.Fatalf("expected Pizza Palace, got %v", results)
	}
}

func TestSearchSyncProjection_Delete(t *testing.T) {
	p := NewSearchSyncProjection()
	ctx := context.Background()
	_ = p.Upsert(ctx, SearchDocument{ID: "1", Name: "A"})
	_ = p.Delete(ctx, "1")
	if p.Count() != 0 {
		t.Fatalf("expected 0 after delete, got %d", p.Count())
	}
}

func TestRestaurantDocumentMapper_Map(t *testing.T) {
	m := NewRestaurantDocumentMapper()
	r := &entity.Restaurant{ID: 5, Name: "Test", CuisineID: 3, Address: "Pune"}
	doc := m.Map(r)
	if doc.RestaurantID != 5 || doc.Name != "Test" || doc.City != "Pune" {
		t.Fatalf("unexpected mapping: %+v", doc)
	}
}