package service

import (
	"context"
	"fmt"
	"time"

	"github.com/bhukkad/catalog/internal/model"
	"github.com/google/uuid"
)

// Category operations
func (s *CatalogService) CreateCategory(ctx context.Context, category *model.Category) error {
	category.ID = uuid.New()
	category.CreatedAt = time.Now()
	category.UpdatedAt = time.Now()
	category.IsActive = true

	return s.categoryRepo.CreateCategory(ctx, category)
}

func (s *CatalogService) GetCategoriesByRestaurant(ctx context.Context, restaurantID uuid.UUID) ([]*model.Category, error) {
	if s.multiLevelCache != nil {
		var cached []*model.Category
		if err := s.multiLevelCache.Get(ctx, "categories:"+restaurantID.String(), &cached, func() (interface{}, error) {
			return s.categoryRepo.GetCategoriesByRestaurant(ctx, restaurantID)
		}); err == nil {
			if cached == nil {
				cached = []*model.Category{}
			}
			return cached, nil
		}
	}
	return s.categoryRepo.GetCategoriesByRestaurant(ctx, restaurantID)
}

// GetCategoriesByRestaurantIDs retrieves categories for multiple restaurants using batch queries
// This eliminates N+1 queries when loading categories for multiple restaurants
func (s *CatalogService) GetCategoriesByRestaurantIDs(ctx context.Context, restaurantIDs []uuid.UUID) (map[uuid.UUID][]*model.Category, error) {
	if s.batchRepo == nil {
		return nil, fmt.Errorf("batch repository not configured")
	}

	// Batch load categories for all restaurants
	categories, err := s.batchRepo.GetCategoriesByRestaurantIDs(ctx, restaurantIDs)
	if err != nil {
		return nil, fmt.Errorf("batch load categories: %w", err)
	}

	return categories, nil
}

func (s *CatalogService) UpdateCategory(ctx context.Context, category *model.Category) error {
	category.UpdatedAt = time.Now()
	return s.categoryRepo.UpdateCategory(ctx, category)
}

func (s *CatalogService) DeleteCategory(ctx context.Context, id uuid.UUID) error {
	return s.categoryRepo.DeleteCategory(ctx, id)
}

// Cuisine operations
func (s *CatalogService) GetAllCuisines(ctx context.Context) ([]*model.Cuisine, error) {
	if s.multiLevelCache != nil {
		var cached []*model.Cuisine
		if err := s.multiLevelCache.Get(ctx, "cuisines:all", &cached, func() (interface{}, error) {
			return s.cuisineRepo.GetAllCuisines(ctx)
		}); err == nil {
			if cached == nil {
				cached = []*model.Cuisine{}
			}
			return cached, nil
		}
	}
	return s.cuisineRepo.GetAllCuisines(ctx)
}

func (s *CatalogService) GetCuisineByID(ctx context.Context, id uuid.UUID) (*model.Cuisine, error) {
	return s.cuisineRepo.GetCuisineByID(ctx, id)
}

func (s *CatalogService) CreateCuisine(ctx context.Context, name string) (*model.Cuisine, error) {
	// Check if cuisine already exists
	existing, err := s.cuisineRepo.GetCuisineByName(ctx, name)
	if err == nil && existing != nil {
		return nil, fmt.Errorf("cuisine already exists: %s", name)
	}

	cuisine := &model.Cuisine{
		ID:        uuid.New(),
		Name:      name,
		IsActive:  true,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	err = s.cuisineRepo.CreateCuisine(ctx, cuisine)
	if err != nil {
		return nil, err
	}

	s.publishEvent(ctx, "cuisine.created", cuisine.ID.String(), map[string]interface{}{
		"name": name,
	})

	return cuisine, nil
}