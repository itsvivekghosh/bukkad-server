package service

import (
	"context"
	"fmt"
	"time"

	"github.com/bhukkad/catalog/internal/model"
	"github.com/google/uuid"
)

// Experiment operations
func (s *CatalogService) RecordExperimentExposure(ctx context.Context, exposure *model.RestaurantExperiment) error {
	if s.experimentRepo == nil {
		return fmt.Errorf("experiment repository not configured")
	}
	if exposure.Variant == "" {
		return fmt.Errorf("variant must not be empty")
	}
	if exposure.Bucket < 0 || exposure.Bucket > 99 {
		return fmt.Errorf("bucket must be between 0 and 99")
	}
	exposure.ID = uuid.New()
	exposure.ExposedAt = time.Now()
	return s.experimentRepo.RecordExposure(ctx, exposure)
}

func (s *CatalogService) GetExperimentExposure(ctx context.Context, experimentKey string, userID uuid.UUID) (*model.RestaurantExperiment, error) {
	if s.experimentRepo == nil {
		return nil, fmt.Errorf("experiment repository not configured")
	}
	return s.experimentRepo.GetExposure(ctx, experimentKey, userID)
}

// Review operations
func (s *CatalogService) SubmitReview(ctx context.Context, review *model.Review) error {
	if s.reviewRepo == nil {
		return fmt.Errorf("review repository not configured")
	}
	if review.Rating < 1 || review.Rating > 5 {
		return fmt.Errorf("rating must be between 1 and 5")
	}
	if review.RestaurantID == uuid.Nil {
		return fmt.Errorf("restaurant_id is required")
	}
	if exists, err := s.reviewRepo.ExistsByCustomerAndRestaurant(ctx, review.CustomerID, review.RestaurantID); err == nil && exists {
		return fmt.Errorf("already reviewed this restaurant")
	}
	review.ID = uuid.New()
	review.CreatedAt = time.Now()
	review.UpdatedAt = time.Now()
	if review.Status == "" {
		review.Status = model.ReviewStatusPending
	}
	if err := s.reviewRepo.CreateReview(ctx, review); err != nil {
		return err
	}
	s.publishOutbox(ctx, review.ID.String(), "review", "ReviewSubmitted", map[string]interface{}{
		"review_id":     review.ID.String(),
		"restaurant_id": review.RestaurantID.String(),
		"customer_id":   review.CustomerID.String(),
		"rating":        review.Rating,
	})
	return nil
}

func (s *CatalogService) GetReview(ctx context.Context, id uuid.UUID) (*model.Review, error) {
	if s.reviewRepo == nil {
		return nil, fmt.Errorf("review repository not configured")
	}
	return s.reviewRepo.GetReviewByID(ctx, id)
}

func (s *CatalogService) ModerateReview(ctx context.Context, id uuid.UUID, status model.ReviewStatus) (*model.Review, error) {
	if s.reviewRepo == nil {
		return nil, fmt.Errorf("review repository not configured")
	}
	if status != model.ReviewStatusApproved && status != model.ReviewStatusRejected {
		return nil, fmt.Errorf("invalid moderation status: %s", status)
	}
	review, err := s.reviewRepo.GetReviewByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if review == nil {
		return nil, fmt.Errorf("review not found")
	}
	review.Status = status
	review.UpdatedAt = time.Now()
	if err := s.reviewRepo.UpdateReview(ctx, review); err != nil {
		return nil, err
	}
	return review, nil
}

func (s *CatalogService) DeleteReview(ctx context.Context, id uuid.UUID) error {
	if s.reviewRepo == nil {
		return fmt.Errorf("review repository not configured")
	}
	return s.reviewRepo.DeleteReview(ctx, id)
}

func (s *CatalogService) ListReviewsByRestaurant(ctx context.Context, restaurantID uuid.UUID, page, pageSize int) ([]*model.Review, int64, error) {
	if s.reviewRepo == nil {
		return nil, 0, fmt.Errorf("review repository not configured")
	}
	return s.reviewRepo.ListReviewsByRestaurant(ctx, model.ReviewFilter{RestaurantID: restaurantID, Page: page, PageSize: pageSize})
}

func (s *CatalogService) ListReviewsByMenuItem(ctx context.Context, menuItemID uuid.UUID, page, pageSize int) ([]*model.Review, int64, error) {
	if s.reviewRepo == nil {
		return nil, 0, fmt.Errorf("review repository not configured")
	}
	return s.reviewRepo.ListReviewsByMenuItem(ctx, menuItemID, page, pageSize)
}

func (s *CatalogService) ListReviewsByOrder(ctx context.Context, orderID uuid.UUID, page, pageSize int) ([]*model.Review, int64, error) {
	if s.reviewRepo == nil {
		return nil, 0, fmt.Errorf("review repository not configured")
	}
	return s.reviewRepo.ListReviewsByOrder(ctx, orderID, page, pageSize)
}

func (s *CatalogService) ListReviewsByCustomer(ctx context.Context, customerID uuid.UUID, page, pageSize int) ([]*model.Review, int64, error) {
	if s.reviewRepo == nil {
		return nil, 0, fmt.Errorf("review repository not configured")
	}
	return s.reviewRepo.ListReviewsByCustomer(ctx, customerID, page, pageSize)
}

func (s *CatalogService) RespondToReview(ctx context.Context, reviewID uuid.UUID, response string) (*model.Review, error) {
	if s.reviewRepo == nil {
		return nil, fmt.Errorf("review repository not configured")
	}
	review, err := s.reviewRepo.GetReviewByID(ctx, reviewID)
	if err != nil {
		return nil, err
	}
	if review == nil {
		return nil, fmt.Errorf("review not found")
	}
	review.OwnerResponse = response
	review.UpdatedAt = time.Now()
	if err := s.reviewRepo.UpdateReview(ctx, review); err != nil {
		return nil, err
	}
	return review, nil
}