package repository

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/bhukkad/catalog/internal/model"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestReview_Model_JSON(t *testing.T) {
	review := &model.Review{
		ID:             uuid.New(),
		RestaurantID:   uuid.New(),
		CustomerID:     uuid.New(),
		MenuItemID:     uuidPtr(uuid.New()),
		OrderID:        uuidPtr(uuid.New()),
		Rating:         5,
		Comment:        "Excellent food!",
		FoodRating:     intPtr(5),
		DeliveryRating: intPtr(4),
		Images:         []string{"http://example.com/img1.jpg", "http://example.com/img2.jpg"},
		Status:         model.ReviewStatusApproved,
		OwnerResponse:  "Thank you!",
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}

	data, err := json.Marshal(review)
	require.NoError(t, err)
	assert.Contains(t, string(data), "Excellent food!")
	assert.Contains(t, string(data), "APPROVED")
	assert.Contains(t, string(data), "img1.jpg")
}

func TestReviewStatus_Values(t *testing.T) {
	statuses := []model.ReviewStatus{
		model.ReviewStatusPending,
		model.ReviewStatusApproved,
		model.ReviewStatusRejected,
	}
	for _, status := range statuses {
		review := &model.Review{Status: status}
		assert.Equal(t, status, review.Status)
	}
}

func TestRating_Model_JSON(t *testing.T) {
	rating := &model.Rating{
		ID:           uuid.New(),
		UserID:       uuid.New(),
		EntityType:   "restaurant",
		EntityID:     uuid.New(),
		Rating:       decimal.NewFromFloat(4.5),
		Title:        "Great place",
		Content:      "Really enjoyed the food",
		Photos:       []string{"http://example.com/photo.jpg"},
		IsVerified:   true,
		IsAnonymous:  false,
		HelpfulCount: 10,
		Status:       "approved",
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	data, err := json.Marshal(rating)
	require.NoError(t, err)
	assert.Contains(t, string(data), "Great place")
	assert.Contains(t, string(data), "4.5")
}

func TestRating_ScoreRange(t *testing.T) {
	for i := 1; i <= 5; i++ {
		rating := &model.Rating{Rating: decimal.NewFromFloat(float64(i))}
		assert.Equal(t, decimal.NewFromFloat(float64(i)), rating.Rating)
	}
}

func TestReviewFilter_Defaults(t *testing.T) {
	filter := model.ReviewFilter{}
	assert.Equal(t, uuid.Nil, filter.RestaurantID)
	assert.Nil(t, filter.CustomerID)
	assert.Nil(t, filter.Status)
	assert.Equal(t, 0, filter.Page)
	assert.Equal(t, 0, filter.PageSize)
	assert.Equal(t, "", filter.SortBy)
	assert.Equal(t, "", filter.SortOrder)
}
