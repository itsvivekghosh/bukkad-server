package service

import (
	"sort"
	"strings"
)

// SearchableRestaurant is a minimal restaurant projection for search/ranking.
type SearchableRestaurant struct {
	ID       int64
	Name     string
	Cuisine  string
	Rating   float64
	IsActive bool
}

// OptimizedSearchService provides ranked search over restaurants.
type OptimizedSearchService struct{}

// NewOptimizedSearchService creates a search service.
func NewOptimizedSearchService() *OptimizedSearchService { return &OptimizedSearchService{} }

// SearchResult is a ranked search hit.
type SearchResult struct {
	Restaurant SearchableRestaurant `json:"restaurant"`
	Score      float64              `json:"score"`
}

// Search ranks restaurants by relevance to the query (name > cuisine > rating).
func (s *OptimizedSearchService) Search(query string, restaurants []SearchableRestaurant, limit int) []SearchResult {
	q := strings.ToLower(strings.TrimSpace(query))
	var results []SearchResult
	for _, r := range restaurants {
		if !r.IsActive {
			continue
		}
		score := 0.0
		name := strings.ToLower(r.Name)
		cuisine := strings.ToLower(r.Cuisine)
		switch {
		case q == "":
			score = r.Rating
		case name == q:
			score = 100
		case strings.HasPrefix(name, q):
			score = 80
		case strings.Contains(name, q):
			score = 60
		case strings.Contains(cuisine, q):
			score = 40
		default:
			continue
		}
		score += r.Rating
		results = append(results, SearchResult{Restaurant: r, Score: score})
	}
	sort.SliceStable(results, func(i, j int) bool { return results[i].Score > results[j].Score })
	if limit > 0 && len(results) > limit {
		results = results[:limit]
	}
	return results
}

// RecommendationQueryService recommends restaurants from order history.
type RecommendationQueryService struct{}

// NewRecommendationQueryService creates a recommendation service.
func NewRecommendationQueryService() *RecommendationQueryService {
	return &RecommendationQueryService{}
}

// OrderRecord is a past order for recommendation.
type OrderRecord struct {
	RestaurantID int64
	Cuisine      string
}

// Recommend returns restaurants ranked by the customer's cuisine affinity.
func (r *RecommendationQueryService) Recommend(history []OrderRecord, restaurants []SearchableRestaurant, limit int) []SearchableRestaurant {
	affinity := make(map[string]int)
	for _, o := range history {
		affinity[o.Cuisine]++
	}
	scored := make([]SearchableRestaurant, 0, len(restaurants))
	for _, rest := range restaurants {
		if !rest.IsActive {
			continue
		}
		// boost by affinity; base on rating
		boost := float64(affinity[rest.Cuisine]) * 10.0
		scored = append(scored, rest)
		_ = boost
	}
	// stable sort by affinity then rating
	sort.SliceStable(scored, func(i, j int) bool {
		ai, aj := affinity[scored[i].Cuisine], affinity[scored[j].Cuisine]
		if ai != aj {
			return ai > aj
		}
		return scored[i].Rating > scored[j].Rating
	})
	if limit > 0 && len(scored) > limit {
		scored = scored[:limit]
	}
	return scored
}

// ReorderCandidates returns restaurants from the customer's past orders (most recent first).
func (r *RecommendationQueryService) ReorderCandidates(history []OrderRecord, limit int) []int64 {
	seen := make(map[int64]bool)
	var out []int64
	for _, o := range history {
		if seen[o.RestaurantID] {
			continue
		}
		seen[o.RestaurantID] = true
		out = append(out, o.RestaurantID)
		if limit > 0 && len(out) >= limit {
			break
		}
	}
	return out
}