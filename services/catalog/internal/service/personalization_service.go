package service

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"time"

	"com.bhukkad/catalog/internal/entity"
)

// PersonalizationService provides restaurant recommendation and personalization.
type PersonalizationService struct {
	restaurantRepo interface {
		ListActive(ctx context.Context, offset, limit int) ([]*entity.Restaurant, error)
		ListByCuisine(ctx context.Context, cuisineID int64, offset, limit int) ([]*entity.Restaurant, error)
	}
	menuItemRepo interface {
		ListByRestaurant(ctx context.Context, restaurantID int64, offset, limit int) ([]*entity.MenuItem, error)
	}
	rng *rand.Rand
}

// NewPersonalizationService creates a new PersonalizationService.
func NewPersonalizationService(
	restaurantRepo interface {
		ListActive(ctx context.Context, offset, limit int) ([]*entity.Restaurant, error)
		ListByCuisine(ctx context.Context, cuisineID int64, offset, limit int) ([]*entity.Restaurant, error)
	},
	menuItemRepo interface {
		ListByRestaurant(ctx context.Context, restaurantID int64, offset, limit int) ([]*entity.MenuItem, error)
	},
) *PersonalizationService {
	return &PersonalizationService{
		restaurantRepo: restaurantRepo,
		menuItemRepo:   menuItemRepo,
		rng:            rand.New(rand.NewSource(time.Now().UnixNano())),
	}
}

// Recommendation represents a personalized recommendation.
type Recommendation struct {
	Restaurant *entity.Restaurant `json:"restaurant"`
	Reason     string             `json:"reason"`
	Score      float64            `json:"score"`
}

// scoredRestaurant is a restaurant with a personalization score and reason.
type scoredRestaurant struct {
	restaurant *entity.Restaurant
	score      float64
	reason     string
}

// RecommendRequest represents a personalization request.
type RecommendRequest struct {
	CustomerID   int64   `json:"customer_id"`
	Lat          float64 `json:"lat,omitempty"`
	Lng          float64 `json:"lng,omitempty"`
	CuisineID    *int64  `json:"cuisine_id,omitempty"`
	Limit        int     `json:"limit,omitempty"`
}

// Recommend returns personalized restaurant recommendations.
func (s *PersonalizationService) Recommend(ctx context.Context, req RecommendRequest) ([]*Recommendation, error) {
	if req.Limit <= 0 {
		req.Limit = 10
	}
	if req.Limit > 50 {
		req.Limit = 50
	}

	var restaurants []*entity.Restaurant
	var err error

	if req.CuisineID != nil {
		restaurants, err = s.restaurantRepo.ListByCuisine(ctx, *req.CuisineID, 0, 100)
	} else {
		restaurants, err = s.restaurantRepo.ListActive(ctx, 0, 100)
	}
	if err != nil {
		return nil, fmt.Errorf("recommendation failed: %w", err)
	}

	scored := make([]scoredRestaurant, 0, len(restaurants))
	for _, r := range restaurants {
		score, reason := s.scoreRestaurant(r, req)
		scored = append(scored, scoredRestaurant{restaurant: r, score: score, reason: reason})
	}

	// Sort by score descending
	sortScored(scored)

	// Take top results
	limit := req.Limit
	if limit > len(scored) {
		limit = len(scored)
	}

	recommendations := make([]*Recommendation, 0, limit)
	for i := 0; i < limit; i++ {
		recommendations = append(recommendations, &Recommendation{
			Restaurant: scored[i].restaurant,
			Reason:     scored[i].reason,
			Score:      scored[i].score,
		})
	}

	return recommendations, nil
}

func (s *PersonalizationService) scoreRestaurant(r *entity.Restaurant, req RecommendRequest) (float64, string) {
	score := r.AvgRating / 5.0 // Base score from rating (0-1)
	reason := "Popular restaurant"

	// Boost for high rating
	if r.AvgRating >= 4.5 {
		score += 0.2
		reason = "Highly rated"
	}

	// Boost for pure veg if customer prefers (simplified)
	if r.IsPureVeg {
		score += 0.1
		reason = "Pure vegetarian options"
	}

	// Add some randomness for variety
	score += s.rng.Float64() * 0.1

	if score > 1.0 {
		score = 1.0
	}

	return score, reason
}

func sortScored(items []scoredRestaurant) {
	for i := 0; i < len(items); i++ {
		for j := i + 1; j < len(items); j++ {
			if items[j].score > items[i].score {
				items[i], items[j] = items[j], items[i]
			}
		}
	}
}

// TrendingRequest represents a trending restaurants request.
type TrendingRequest struct {
	Limit int `json:"limit,omitempty"`
}

// TrendingResponse represents trending restaurants.
type TrendingResponse struct {
	Restaurants []*entity.Restaurant `json:"restaurants"`
}

// Trending returns trending restaurants (highest rated, most reviewed).
func (s *PersonalizationService) Trending(ctx context.Context, req TrendingRequest) (*TrendingResponse, error) {
	if req.Limit <= 0 {
		req.Limit = 10
	}
	if req.Limit > 50 {
		req.Limit = 50
	}

	restaurants, err := s.restaurantRepo.ListActive(ctx, 0, 100)
	if err != nil {
		return nil, fmt.Errorf("trending failed: %w", err)
	}

	// Sort by rating then review count
	sortRestaurants(restaurants)

	limit := req.Limit
	if limit > len(restaurants) {
		limit = len(restaurants)
	}

	return &TrendingResponse{
		Restaurants: restaurants[:limit],
	}, nil
}

func sortRestaurants(restaurants []*entity.Restaurant) {
	for i := 0; i < len(restaurants); i++ {
		for j := i + 1; j < len(restaurants); j++ {
			if restaurants[j].AvgRating > restaurants[i].AvgRating ||
				(restaurants[j].AvgRating == restaurants[i].AvgRating && restaurants[j].TotalReviews > restaurants[i].TotalReviews) {
				restaurants[i], restaurants[j] = restaurants[j], restaurants[i]
			}
		}
	}
}

var _ = errors.New
