package repository

import (
	"encoding/json"
	"testing"

	"github.com/bhukkad/catalog/internal/model"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUnifiedSearchResponse_Model_JSON(t *testing.T) {
	result := &model.UnifiedSearchResponse{
		Restaurants: []*model.RestaurantSearchResult{
			{ID: uuid.New(), Name: "Restaurant 1"},
			{ID: uuid.New(), Name: "Restaurant 2"},
		},
		MenuItems: []*model.MenuItemSearchResult{
			{ID: uuid.New(), Name: "Item 1"},
			{ID: uuid.New(), Name: "Item 2"},
		},
		RestaurantCount: 2,
		MenuItemCount:   2,
	}

	data, err := json.Marshal(result)
	require.NoError(t, err)
	assert.Contains(t, string(data), "Restaurant 1")
	assert.Contains(t, string(data), "Item 1")
	assert.Contains(t, string(data), "2")
}

func TestSearchSuggestion_Model_JSON(t *testing.T) {
	suggestion := &model.SearchSuggestion{
		Text: "pizza margherita",
		Type: "menu_item",
	}

	data, err := json.Marshal(suggestion)
	require.NoError(t, err)
	assert.Contains(t, string(data), "pizza margherita")
	assert.Contains(t, string(data), "menu_item")
}

func TestFeedItem_Model(t *testing.T) {
	rating := decimal.NewFromFloat(4.5)
	reviewCount := 100

	item := &model.FeedItem{
		ID:          uuid.New(),
		Name:        "Test Restaurant",
		Address:     "123 Test St",
		ImageURL:    strPtr("http://example.com/image.jpg"),
		Rating:      &rating,
		ReviewCount: &reviewCount,
		IsOpen:      true,
		Score:       4.5,
	}

	assert.Equal(t, "Test Restaurant", item.Name)
	assert.True(t, item.IsOpen)
	assert.Equal(t, 4.5, item.Rating.InexactFloat64())
	assert.Equal(t, 100, *item.ReviewCount)
	assert.Equal(t, 4.5, item.Score)
}

func TestRestaurantSearchResult_Model_JSON(t *testing.T) {
	rating := decimal.NewFromFloat(4.5)
	reviews := 100
	distance := 2.5

	result := &model.RestaurantSearchResult{
		ID:             uuid.New(),
		Name:           "Test Restaurant",
		Description:    "Test Description",
		ImageURL:       strPtr("http://example.com/image.jpg"),
		IsOpen:         true,
		IsActive:       true,
		AverageRating:  &rating,
		TotalReviews:   &reviews,
		CuisineSummary: "Italian, Pizza",
		DistanceKm:     &distance,
	}

	data, err := json.Marshal(result)
	require.NoError(t, err)
	assert.Contains(t, string(data), "Test Restaurant")
	assert.Contains(t, string(data), "Italian")
}

func TestMenuItemSearchResult_Model_JSON(t *testing.T) {
	price := decimal.NewFromFloat(19.99)
	origPrice := decimal.NewFromFloat(24.99)
	discount := decimal.NewFromFloat(20.0)

	result := &model.MenuItemSearchResult{
		ID:                   uuid.New(),
		Name:                 "Test Item",
		Description:          strPtr("Test Description"),
		CategoryName:         "Appetizers",
		Price:                price,
		OriginalPrice:        &origPrice,
		DiscountPercentage:   &discount,
		Available:            true,
		FoodType:             "VEG",
		IsVeg:                true,
		ImageURL:             strPtr("http://example.com/item.jpg"),
		PreparationTime:      15,
		Bestseller:           true,
		RestaurantName:       "Test Restaurant",
	}

	data, err := json.Marshal(result)
	require.NoError(t, err)
	assert.Contains(t, string(data), "Test Item")
	assert.Contains(t, string(data), "19.99")
}
