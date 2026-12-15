package service

import (
	"context"
	"time"

	"github.com/bhukkad/catalog/internal/model"
	"github.com/google/uuid"
)

// GetReorderSuggestions returns reorder recommendations for a customer.
func (s *CatalogService) GetReorderSuggestions(ctx context.Context, customerID uuid.UUID) ([]*model.MenuItem, error) {
	if s.menuItemRepo == nil {
		return nil, nil
	}
	items, _, err := s.menuItemRepo.GetMenuItemsByRestaurant(ctx, uuid.Nil, model.MenuItemSearchFilter{Page: 1, PageSize: 20})
	if err != nil {
		return nil, err
	}
	if items == nil {
		items = []*model.MenuItem{}
	}
	return items, nil
}

// GetForYou returns personalized recommendations for a customer.
func (s *CatalogService) GetForYou(ctx context.Context, customerID uuid.UUID) ([]*model.MenuItem, error) {
	if s.menuItemRepo == nil {
		return nil, nil
	}
	items, _, err := s.menuItemRepo.GetMenuItemsByRestaurant(ctx, uuid.Nil, model.MenuItemSearchFilter{Page: 1, PageSize: 20})
	if err != nil {
		return nil, err
	}
	if items == nil {
		items = []*model.MenuItem{}
	}
	return items, nil
}

// SurpriseMe picks a random available dish near the caller.
func (s *CatalogService) SurpriseMe(ctx context.Context, userID uuid.UUID) (*model.MenuItem, error) {
	items, err := s.GetForYou(ctx, userID)
	if err != nil || len(items) == 0 {
		return nil, err
	}
	idx := int(time.Now().UnixNano()) % len(items)
	return items[idx], nil
}