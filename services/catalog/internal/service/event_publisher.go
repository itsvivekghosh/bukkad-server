package service

import (
	"context"

	"github.com/google/uuid"
)

// OutboxClient is the minimal outbox enqueue interface.
type OutboxClient interface {
	Enqueue(ctx context.Context, aggregateID, aggregateType, eventType string, payload map[string]interface{}) error
}

// CatalogEventPublisher publishes catalog domain events to the outbox.
type CatalogEventPublisher struct {
	Client OutboxClient
}

func NewCatalogEventPublisher(client OutboxClient) *CatalogEventPublisher {
	return &CatalogEventPublisher{Client: client}
}

func (p *CatalogEventPublisher) PublishRestaurantCreated(ctx context.Context, restaurantID uuid.UUID, ownerID int64, name string) error {
	if p.Client == nil {
		return nil
	}
	return p.Client.Enqueue(ctx, restaurantID.String(), "restaurant", "restaurant.created", map[string]interface{}{
		"restaurant_id": restaurantID.String(),
		"owner_id":      ownerID,
		"name":          name,
	})
}

func (p *CatalogEventPublisher) PublishRestaurantUpdated(ctx context.Context, restaurantID uuid.UUID, changes map[string]interface{}) error {
	if p.Client == nil {
		return nil
	}
	return p.Client.Enqueue(ctx, restaurantID.String(), "restaurant", "restaurant.updated", map[string]interface{}{
		"restaurant_id": restaurantID.String(),
		"changes":       changes,
	})
}

func (p *CatalogEventPublisher) PublishRestaurantDeleted(ctx context.Context, restaurantID uuid.UUID) error {
	if p.Client == nil {
		return nil
	}
	return p.Client.Enqueue(ctx, restaurantID.String(), "restaurant", "restaurant.deleted", map[string]interface{}{
		"restaurant_id": restaurantID.String(),
	})
}

func (p *CatalogEventPublisher) PublishMenuUpdated(ctx context.Context, menuID, restaurantID uuid.UUID) error {
	if p.Client == nil {
		return nil
	}
	return p.Client.Enqueue(ctx, menuID.String(), "menu", "menu.updated", map[string]interface{}{
		"menu_id":       menuID.String(),
		"restaurant_id": restaurantID.String(),
	})
}

func (p *CatalogEventPublisher) PublishMenuItemCreated(ctx context.Context, itemID, restaurantID uuid.UUID, name string) error {
	if p.Client == nil {
		return nil
	}
	return p.Client.Enqueue(ctx, itemID.String(), "menu_item", "menu_item.created", map[string]interface{}{
		"item_id":       itemID.String(),
		"restaurant_id": restaurantID.String(),
		"name":          name,
	})
}

func (p *CatalogEventPublisher) PublishMenuItemUpdated(ctx context.Context, itemID, restaurantID uuid.UUID, changes map[string]interface{}) error {
	if p.Client == nil {
		return nil
	}
	return p.Client.Enqueue(ctx, itemID.String(), "menu_item", "menu_item.updated", map[string]interface{}{
		"item_id":       itemID.String(),
		"restaurant_id": restaurantID.String(),
		"changes":       changes,
	})
}

func (p *CatalogEventPublisher) PublishMenuItemDeleted(ctx context.Context, itemID uuid.UUID) error {
	if p.Client == nil {
		return nil
	}
	return p.Client.Enqueue(ctx, itemID.String(), "menu_item", "menu_item.deleted", map[string]interface{}{
		"item_id": itemID.String(),
	})
}

func (p *CatalogEventPublisher) PublishRatingCreated(ctx context.Context, ratingID, restaurantID, customerID uuid.UUID, score int) error {
	if p.Client == nil {
		return nil
	}
	return p.Client.Enqueue(ctx, ratingID.String(), "rating", "rating.created", map[string]interface{}{
		"rating_id":     ratingID.String(),
		"restaurant_id": restaurantID.String(),
		"customer_id":   customerID.String(),
		"score":         score,
	})
}

func (p *CatalogEventPublisher) PublishReviewCreated(ctx context.Context, reviewID, restaurantID, customerID uuid.UUID) error {
	if p.Client == nil {
		return nil
	}
	return p.Client.Enqueue(ctx, reviewID.String(), "review", "review.created", map[string]interface{}{
		"review_id":     reviewID.String(),
		"restaurant_id": restaurantID.String(),
		"customer_id":   customerID.String(),
	})
}

func (p *CatalogEventPublisher) PublishPromotionCreated(ctx context.Context, promoID, restaurantID uuid.UUID) error {
	if p.Client == nil {
		return nil
	}
	return p.Client.Enqueue(ctx, promoID.String(), "promotion", "promotion.created", map[string]interface{}{
		"promotion_id":  promoID.String(),
		"restaurant_id": restaurantID.String(),
	})
}

func (p *CatalogEventPublisher) EventTypes() []string {
	return []string{
		"restaurant.created",
		"restaurant.updated",
		"restaurant.deleted",
		"menu.updated",
		"menu_item.created",
		"menu_item.updated",
		"menu_item.deleted",
		"rating.created",
		"review.created",
		"promotion.created",
	}
}
