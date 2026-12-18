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

func TestMenuItemRepository_Model_JSON(t *testing.T) {
	item := &model.MenuItem{
		ID:            uuid.New(),
		RestaurantID:  uuid.New(),
		CategoryID:    uuid.New(),
		Name:          "Test Item",
		Description:   strPtr("Test Description"),
		ImageURL:      strPtr("http://example.com/item.jpg"),
		Price:         decimal.NewFromFloat(19.99),
		OriginalPrice: decimalPtr(decimal.NewFromFloat(24.99)),
		IsVeg:         true,
		IsActive:      true,
		IsAvailable:   true,
		SortOrder:     1,
		Tags:          []string{"popular", "spicy"},
		NutritionInfo: model.NutritionInfo{
			Calories:       350,
			Protein:        15.0,
			Carbohydrates:  40.0,
			Fat:            12.0,
			Fiber:          5.0,
			Sugar:          8.0,
			Sodium:         500,
		},
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	data, err := json.Marshal(item)
	require.NoError(t, err)
	assert.Contains(t, string(data), "Test Item")
	assert.Contains(t, string(data), "19.99")
	assert.Contains(t, string(data), "popular")
}

func TestMenuItemVariant_Model_JSON(t *testing.T) {
	variant := &model.MenuItemVariant{
		ID:          uuid.New(),
		MenuItemID:  uuid.New(),
		Name:        "Large",
		Price:       decimal.NewFromFloat(24.99),
		IsDefault:   false,
		IsActive:    true,
		SortOrder:   2,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	data, err := json.Marshal(variant)
	require.NoError(t, err)
	assert.Contains(t, string(data), "Large")
	assert.Contains(t, string(data), "24.99")
}

func TestMenuItemSearchFilter_Defaults(t *testing.T) {
	filter := model.MenuItemSearchFilter{}
	assert.Equal(t, 0, filter.Page)
	assert.Equal(t, 0, filter.PageSize)
	assert.Equal(t, uuid.Nil, filter.RestaurantID)
	assert.Equal(t, uuid.Nil, filter.CategoryID)
	assert.Nil(t, filter.IsVeg)
	assert.Equal(t, decimal.Zero, filter.MinPrice)
	assert.Equal(t, decimal.Zero, filter.MaxPrice)
	assert.Empty(t, filter.Tags)
	assert.Equal(t, "", filter.SortBy)
	assert.Equal(t, "", filter.SortOrder)
	assert.Equal(t, "", filter.Query)
}

func TestMenuItemSearchFilter_WithValues(t *testing.T) {
	catID := uuid.New()
	veg := true
	avail := true
	minPrice := decimal.NewFromFloat(10.0)
	maxPrice := decimal.NewFromFloat(50.0)

	filter := model.MenuItemSearchFilter{
		Page:        1,
		PageSize:    20,
		CategoryID:  catID,
		IsVeg:       &veg,
		IsAvailable: &avail,
		MinPrice:    minPrice,
		MaxPrice:    maxPrice,
		Tags:        []string{"spicy"},
		SortBy:      "price",
		SortOrder:   "asc",
		Query:       "chicken",
	}

	assert.Equal(t, 1, filter.Page)
	assert.Equal(t, 20, filter.PageSize)
	assert.Equal(t, catID, filter.CategoryID)
	assert.True(t, *filter.IsVeg)
	assert.True(t, *filter.IsAvailable)
	assert.Equal(t, minPrice, filter.MinPrice)
	assert.Equal(t, maxPrice, filter.MaxPrice)
	assert.Equal(t, []string{"spicy"}, filter.Tags)
	assert.Equal(t, "price", filter.SortBy)
	assert.Equal(t, "asc", filter.SortOrder)
	assert.Equal(t, "chicken", filter.Query)
}

func TestNutritionInfo_Model(t *testing.T) {
	nutrition := model.NutritionInfo{
		Calories:       350,
		Protein:        15.0,
		Carbohydrates:  40.0,
		Fat:            12.0,
		Fiber:          5.0,
		Sugar:          8.0,
		Sodium:         500,
	}

	assert.Equal(t, 350, nutrition.Calories)
	assert.Equal(t, 15.0, nutrition.Protein)
}

func TestMenuCategory_Model_JSON(t *testing.T) {
	cat := &model.MenuCategory{
		ID:            uuid.New(),
		RestaurantID:  uuid.New(),
		Name:          "Appetizers",
		Description:   "Start your meal right",
		DisplayOrder:  1,
		IsActive:      true,
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}

	data, err := json.Marshal(cat)
	require.NoError(t, err)
	assert.Contains(t, string(data), "Appetizers")
	assert.Contains(t, string(data), "Start your meal right")
}
