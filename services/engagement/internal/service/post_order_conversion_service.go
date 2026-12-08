package service

import (
	"context"
	"fmt"
	"time"

	"github.com/bhukkad/engagement/internal/repository"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostOrderConversionService struct {
	postRepo         *repository.PostRepository
	orderRepo        *repository.OrderFromPostRepository
	db               *pgxpool.Pool
	idempotencySvc   *OrderFromPostIdempotencyService
}

func NewPostOrderConversionService(
	postRepo *repository.PostRepository,
	orderRepo *repository.OrderFromPostRepository,
	db *pgxpool.Pool,
	idempotencySvc *OrderFromPostIdempotencyService,
) *PostOrderConversionService {
	return &PostOrderConversionService{
		postRepo:       postRepo,
		orderRepo:      orderRepo,
		db:             db,
		idempotencySvc: idempotencySvc,
	}
}

func (pocs *PostOrderConversionService) ConvertPostToOrder(ctx context.Context, input ConversionInput) (ConversionResult, error) {
	// Check idempotency
	if input.IdempotencyKey != "" {
		existing, err := pocs.idempotencySvc.CheckAndStore(ctx, input.IdempotencyKey, input.PostID, input.UserID)
		if err == nil && existing != "" {
			// Return existing order
			return ConversionResult{
				OrderID:        existing,
				PostID:         input.PostID,
				Status:         "COMPLETED",
				IdempotencyKey: input.IdempotencyKey,
			}, nil
		}
	}
	
	// Verify post exists and belongs to restaurant
	post, err := pocs.postRepo.GetByID(ctx, input.PostID)
	if err != nil {
		return ConversionResult{}, fmt.Errorf("post not found: %w", err)
	}
	
	if post.RestaurantID != input.RestaurantID {
		return ConversionResult{}, fmt.Errorf("post does not belong to restaurant")
	}
	
	// Create order in commerce service (would call commerce service API in real implementation)
	orderID := "ORD-" + uuid.New().String()[:12]
	
	// Store conversion record
	conversion := &repository.OrderFromPost{
		ID:              uuid.New().String(),
		PostID:          input.PostID,
		UserID:          input.UserID,
		OrderID:         orderID,
		IdempotencyKey:  input.IdempotencyKey,
		Status:          "COMPLETED",
		CreatedAt:       time.Now(),
		UpdatedAt:       time.Now(),
	}
	
	err = pocs.orderRepo.Create(ctx, conversion)
	if err != nil {
		return ConversionResult{}, fmt.Errorf("failed to store conversion: %w", err)
	}
	
	return ConversionResult{
		OrderID:        orderID,
		PostID:         input.PostID,
		Status:         "COMPLETED",
		IdempotencyKey: input.IdempotencyKey,
	}, nil
}

func (pocs *PostOrderConversionService) GetConversionsForPost(ctx context.Context, postID string) ([]*repository.OrderFromPost, error) {
	return pocs.orderRepo.GetByPostID(ctx, postID)
}

func (pocs *PostOrderConversionService) GetConversionByIdempotencyKey(ctx context.Context, key string) (*repository.OrderFromPost, error) {
	return pocs.orderRepo.GetByIdempotencyKey(ctx, key)
}