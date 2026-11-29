package service

import (
	"context"
	"time"

	"com.bhukkad/catalog/internal/repository"
)

// RestaurantView is a read projection.
type RestaurantView struct {
	ID       int64
	Name     string
	Cuisine  string
	Rating   float64
	IsOpen   bool
	MenuCount int
}

// RestaurantQueryService provides read-side restaurant queries.
type RestaurantQueryService struct {
	repo repository.RestaurantRepository
}

// NewRestaurantQueryService creates a query service.
func NewRestaurantQueryService(repo repository.RestaurantRepository) *RestaurantQueryService {
	return &RestaurantQueryService{repo: repo}
}

// MenuSnapshot builds a menu snapshot for a restaurant.
func (s *RestaurantQueryService) MenuSnapshot(ctx context.Context, restaurantID int64) (map[string]interface{}, error) {
	r, err := s.repo.FindByID(ctx, restaurantID)
	if err != nil {
		return nil, err
	}
	return map[string]interface{}{
		"restaurant_id": r.ID,
		"name":          r.Name,
		"menu_count":    0,
		"generated_at":  time.Now(),
	}, nil
}

// ListActive returns active restaurants.
func (s *RestaurantQueryService) ListActive(ctx context.Context, offset, limit int) ([]*RestaurantView, error) {
	restaurants, err := s.repo.FindActiveAndOpen(context.Background(), offset, limit)
	if err != nil {
		return nil, err
	}
	views := make([]*RestaurantView, len(restaurants))
	for i, r := range restaurants {
		views[i] = &RestaurantView{
			ID:       r.ID,
			Name:     r.Name,
			Cuisine:  "", // Would need to query cuisine name
			Rating:   r.AvgRating,
			IsOpen:   r.IsOpen,
			MenuCount: 0,
		}
	}
	return views, nil
}

