package service

import (
	"context"
	"fmt"
	"time"

	"github.com/bhukkad/catalog/internal/model"
	"github.com/google/uuid"
)

// Menu category operations
func (s *CatalogService) CreateMenuCategory(ctx context.Context, category *model.MenuCategory) error {
	if s.menuCategoryRepo == nil {
		return fmt.Errorf("menu category repository not configured")
	}
	category.ID = uuid.New()
	category.CreatedAt = time.Now()
	category.UpdatedAt = time.Now()
	category.IsActive = true
	return s.menuCategoryRepo.CreateMenuCategory(ctx, category)
}

func (s *CatalogService) GetMenuCategory(ctx context.Context, id uuid.UUID) (*model.MenuCategory, error) {
	if s.menuCategoryRepo == nil {
		return nil, fmt.Errorf("menu category repository not configured")
	}
	return s.menuCategoryRepo.GetMenuCategoryByID(ctx, id)
}

func (s *CatalogService) ListMenuCategories(ctx context.Context, filter model.MenuCategoryFilter) ([]*model.MenuCategory, error) {
	if s.menuCategoryRepo == nil {
		return nil, fmt.Errorf("menu category repository not configured")
	}
	return s.menuCategoryRepo.ListMenuCategoriesByRestaurant(ctx, filter)
}

func (s *CatalogService) UpdateMenuCategory(ctx context.Context, category *model.MenuCategory) error {
	if s.menuCategoryRepo == nil {
		return fmt.Errorf("menu category repository not configured")
	}
	category.UpdatedAt = time.Now()
	return s.menuCategoryRepo.UpdateMenuCategory(ctx, category)
}

func (s *CatalogService) DeleteMenuCategory(ctx context.Context, id uuid.UUID) error {
	if s.menuCategoryRepo == nil {
		return fmt.Errorf("menu category repository not configured")
	}
	return s.menuCategoryRepo.DeleteMenuCategory(ctx, id)
}

func (s *CatalogService) GetMenuCategoriesByRestaurant(ctx context.Context, restaurantID uuid.UUID) ([]*model.MenuCategory, error) {
	if s.menuCategoryRepo == nil {
		return nil, fmt.Errorf("menu category repository not configured")
	}
	return s.menuCategoryRepo.ListMenuCategoriesByRestaurant(ctx, model.MenuCategoryFilter{RestaurantID: restaurantID})
}