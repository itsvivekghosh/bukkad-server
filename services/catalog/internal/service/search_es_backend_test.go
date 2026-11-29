package service

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestElasticsearchBackend_IndexAndSearch(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Method == http.MethodPut {
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"result":"created"}`))
			return
		}
		// search
		_, _ = w.Write([]byte(`{"hits":{"hits":[{"_source":{"id":"1","restaurant_id":1,"name":"Pizza Palace","cuisine":"Italian","city":"Mumbai"}}]}}`))
	}))
	defer srv.Close()

	backend := NewElasticsearchBackend(srv.URL, "restaurants", nil)
	ctx := context.Background()

	doc := SearchDocument{ID: "1", RestaurantID: 1, Name: "Pizza Palace", Cuisine: "Italian", City: "Mumbai"}
	if err := backend.Index(ctx, doc); err != nil {
		t.Fatalf("index: %v", err)
	}

	results, err := backend.Search(ctx, "pizza", 10)
	if err != nil {
		t.Fatalf("search: %v", err)
	}
	if len(results) != 1 || results[0].Name != "Pizza Palace" {
		t.Fatalf("unexpected results: %v", results)
	}
}

func TestElasticsearchBackend_Delete(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodDelete {
			w.WriteHeader(http.StatusOK)
			return
		}
	}))
	defer srv.Close()

	backend := NewElasticsearchBackend(srv.URL, "restaurants", nil)
	if err := backend.Delete(context.Background(), "1"); err != nil {
		t.Fatalf("delete: %v", err)
	}
}