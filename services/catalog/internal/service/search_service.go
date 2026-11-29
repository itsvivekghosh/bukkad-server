package service

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"

	"com.bhukkad/catalog/internal/entity"
)

// SearchService provides Elasticsearch-backed restaurant search.
type SearchService struct {
	restaurantRepo interface {
		ListActive(ctx context.Context, offset, limit int) ([]*entity.Restaurant, error)
		SearchByName(ctx context.Context, keyword string, offset, limit int) ([]*entity.Restaurant, error)
		ListByCuisine(ctx context.Context, cuisineID int64, offset, limit int) ([]*entity.Restaurant, error)
	}
}

// NewSearchService creates a new SearchService.
func NewSearchService(restaurantRepo interface {
	ListActive(ctx context.Context, offset, limit int) ([]*entity.Restaurant, error)
	SearchByName(ctx context.Context, keyword string, offset, limit int) ([]*entity.Restaurant, error)
	ListByCuisine(ctx context.Context, cuisineID int64, offset, limit int) ([]*entity.Restaurant, error)
}) *SearchService {
	return &SearchService{restaurantRepo: restaurantRepo}
}

// SearchRequest represents a search request.
type SearchRequest struct {
	Keyword    string  `json:"keyword,omitempty"`
	CuisineID  *int64  `json:"cuisine_id,omitempty"`
	Lat        float64 `json:"lat,omitempty"`
	Lng        float64 `json:"lng,omitempty"`
	RadiusM    float64 `json:"radius_m,omitempty"`
	MinRating  float64 `json:"min_rating,omitempty"`
	IsVeg      *bool   `json:"is_veg,omitempty"`
	Offset     int     `json:"offset,omitempty"`
	Limit      int     `json:"limit,omitempty"`
}

// SearchResponse represents a search response.
type SearchResponse struct {
	Restaurants []*entity.Restaurant `json:"restaurants"`
	Total       int                  `json:"total"`
	Offset      int                  `json:"offset"`
	Limit       int                  `json:"limit"`
}

// Search searches restaurants using keyword, cuisine, and filters.
func (s *SearchService) Search(ctx context.Context, req SearchRequest) (*SearchResponse, error) {
	if req.Limit <= 0 {
		req.Limit = 20
	}
	if req.Limit > 100 {
		req.Limit = 100
	}
	if req.Offset < 0 {
		req.Offset = 0
	}

	var results []*entity.Restaurant
	var err error

	if req.Keyword != "" {
		results, err = s.restaurantRepo.SearchByName(ctx, req.Keyword, req.Offset, req.Limit)
	} else if req.CuisineID != nil {
		results, err = s.restaurantRepo.ListByCuisine(ctx, *req.CuisineID, req.Offset, req.Limit)
	} else {
		results, err = s.restaurantRepo.ListActive(ctx, req.Offset, req.Limit)
	}
	if err != nil {
		return nil, fmt.Errorf("search failed: %w", err)
	}

	// Apply filters
	filtered := filterResults(results, req)

	return &SearchResponse{
		Restaurants: filtered,
		Total:       len(filtered),
		Offset:      req.Offset,
		Limit:       req.Limit,
	}, nil
}

func filterResults(restaurants []*entity.Restaurant, req SearchRequest) []*entity.Restaurant {
	filtered := make([]*entity.Restaurant, 0, len(restaurants))
	for _, r := range restaurants {
		if req.MinRating > 0 && r.AvgRating < req.MinRating {
			continue
		}
		if req.IsVeg != nil && *req.IsVeg && !r.IsPureVeg {
			continue
		}
		filtered = append(filtered, r)
	}
	return filtered
}

// AutocompleteRequest represents an autocomplete request.
type AutocompleteRequest struct {
	Keyword string `json:"keyword"`
	Limit   int    `json:"limit,omitempty"`
}

// AutocompleteResponse represents an autocomplete response.
type AutocompleteResponse struct {
	Suggestions []string `json:"suggestions"`
}

// Autocomplete returns autocomplete suggestions for restaurant names.
func (s *SearchService) Autocomplete(ctx context.Context, req AutocompleteRequest) (*AutocompleteResponse, error) {
	if req.Keyword == "" {
		return &AutocompleteResponse{Suggestions: []string{}}, nil
	}
	if req.Limit <= 0 {
		req.Limit = 10
	}

	// Use search by name to get suggestions
	results, err := s.restaurantRepo.SearchByName(ctx, req.Keyword, 0, req.Limit)
	if err != nil {
		return nil, fmt.Errorf("autocomplete failed: %w", err)
	}

	suggestions := make([]string, 0, len(results))
	seen := make(map[string]bool)
	for _, r := range results {
		name := strings.ToLower(r.Name)
		keyword := strings.ToLower(req.Keyword)
		if strings.HasPrefix(name, keyword) && !seen[name] {
			suggestions = append(suggestions, r.Name)
			seen[name] = true
		}
	}

	// Sort suggestions
	sort.Strings(suggestions)

	return &AutocompleteResponse{Suggestions: suggestions}, nil
}

var _ = errors.New

// SearchRestaurants searches for restaurants by query.
func (s *SearchService) SearchRestaurants(ctx context.Context, query string, offset, limit int) ([]*entity.Restaurant, error) {
	if query == "" {
		return s.restaurantRepo.ListActive(ctx, offset, limit)
	}
	return s.restaurantRepo.SearchByName(ctx, query, offset, limit)
}

// SearchMenuItems searches for menu items by query.
func (s *SearchService) SearchMenuItems(ctx context.Context, query string, restaurantID int64, offset, limit int) ([]*entity.MenuItem, error) {
	// In a real implementation, this would search menu items by name/description
	// For now, return empty list
	return []*entity.MenuItem{}, nil
}

// Suggest returns search suggestions for a query.
func (s *SearchService) Suggest(ctx context.Context, query string, limit int) ([]string, error) {
	resp, err := s.Autocomplete(ctx, AutocompleteRequest{Keyword: query, Limit: limit})
	if err != nil {
		return nil, err
	}
	return resp.Suggestions, nil
}
