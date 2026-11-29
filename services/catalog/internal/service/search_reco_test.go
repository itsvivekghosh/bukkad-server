package service

import "testing"

func TestOptimizedSearch(t *testing.T) {
	s := NewOptimizedSearchService()
	data := []SearchableRestaurant{
		{ID: 1, Name: "Pizza Hut", Cuisine: "Italian", Rating: 4.5, IsActive: true},
		{ID: 2, Name: "Bella Pizza", Cuisine: "Italian", Rating: 4.0, IsActive: true},
		{ID: 3, Name: "Sushi Bar", Cuisine: "Japanese", Rating: 4.8, IsActive: true},
		{ID: 4, Name: "Inactive Pizza", Cuisine: "Italian", Rating: 5.0, IsActive: false},
	}
	res := s.Search("pizza", data, 10)
	if len(res) != 2 {
		t.Fatalf("expected 2 active pizza matches, got %d", len(res))
	}
	// exact/prefix name matches rank above cuisine-only
	if res[0].Restaurant.Name != "Pizza Hut" && res[0].Restaurant.Name != "Bella Pizza" {
		t.Fatalf("unexpected top: %+v", res[0])
	}
	if res[0].Restaurant.ID == 4 {
		t.Fatal("inactive restaurant should be excluded")
	}
}

func TestRecommendationQuery(t *testing.T) {
	r := NewRecommendationQueryService()
	history := []OrderRecord{{RestaurantID: 1, Cuisine: "Italian"}, {RestaurantID: 2, Cuisine: "Italian"}}
	data := []SearchableRestaurant{
		{ID: 1, Name: "A", Cuisine: "Italian", Rating: 4.0, IsActive: true},
		{ID: 2, Name: "B", Cuisine: "Japanese", Rating: 4.9, IsActive: true},
		{ID: 3, Name: "C", Cuisine: "Italian", Rating: 3.5, IsActive: true},
	}
	recs := r.Recommend(history, data, 10)
	// Italian affinity should rank Italian restaurants first
	if recs[0].Cuisine != "Italian" {
		t.Fatalf("expected Italian first, got %s", recs[0].Cuisine)
	}
	reorder := r.ReorderCandidates(history, 10)
	if len(reorder) != 2 || reorder[0] != 1 {
		t.Fatalf("unexpected reorder: %v", reorder)
	}
}