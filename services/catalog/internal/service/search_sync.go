package service

import (
	"context"
	"strconv"
	"strings"
	"sync"

	"com.bhukkad/catalog/internal/entity"
)

// SearchDocument is a flattened document for the search index.
type SearchDocument struct {
	ID          string   `json:"id"`
	RestaurantID int64   `json:"restaurant_id"`
	Name        string   `json:"name"`
	Cuisine     string   `json:"cuisine"`
	City        string   `json:"city"`
	MenuItems   []string `json:"menu_items"`
}

// SearchSyncProjection maintains an in-memory search index of restaurants.
type SearchSyncProjection struct {
	mu      sync.RWMutex
	docs    map[string]SearchDocument
}

// NewSearchSyncProjection creates an empty SearchSyncProjection.
func NewSearchSyncProjection() *SearchSyncProjection {
	return &SearchSyncProjection{docs: make(map[string]SearchDocument)}
}

// Upsert adds or updates a document.
func (p *SearchSyncProjection) Upsert(ctx context.Context, doc SearchDocument) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.docs[doc.ID] = doc
	return nil
}

// Delete removes a document.
func (p *SearchSyncProjection) Delete(ctx context.Context, id string) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	delete(p.docs, id)
	return nil
}

// Search finds documents matching the query (case-insensitive substring).
func (p *SearchSyncProjection) Search(ctx context.Context, query string, limit int) []SearchDocument {
	p.mu.RLock()
	defer p.mu.RUnlock()
	q := strings.ToLower(query)
	var out []SearchDocument
	for _, d := range p.docs {
		if strings.Contains(strings.ToLower(d.Name), q) ||
			strings.Contains(strings.ToLower(d.Cuisine), q) ||
			strings.Contains(strings.ToLower(d.City), q) {
			out = append(out, d)
		}
		if len(out) >= limit {
			break
		}
	}
	return out
}

// Count returns the number of indexed documents.
func (p *SearchSyncProjection) Count() int {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return len(p.docs)
}

// RestaurantDocumentMapper maps a Restaurant to a SearchDocument.
type RestaurantDocumentMapper struct{}

// NewRestaurantDocumentMapper creates a RestaurantDocumentMapper.
func NewRestaurantDocumentMapper() *RestaurantDocumentMapper {
	return &RestaurantDocumentMapper{}
}

// Map converts a Restaurant to a SearchDocument.
func (m *RestaurantDocumentMapper) Map(r *entity.Restaurant) SearchDocument {
	return SearchDocument{
		ID:           string(rune(r.ID)),
		RestaurantID: r.ID,
		Name:         r.Name,
		Cuisine:      strconv.FormatInt(r.CuisineID, 10),
		City:         r.Address,
	}
}