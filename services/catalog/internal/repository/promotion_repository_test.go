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

func TestPromotion_Model_JSON(t *testing.T) {
	promo := &model.RestaurantPromotion{
		ID:                   uuid.New(),
		RestaurantID:         uuidPtr(uuid.New()),
		Name:                 "Summer Sale",
		Description:          "20% off all items",
		CampaignType:         "PERCENTAGE",
		DiscountPercent:      decimal.NewFromFloat(20.0),
		FlatDiscountAmount:   decimal.Zero,
		MaxDiscountAmount:    decimal.NewFromFloat(100.0),
		MinOrderAmount:       decimal.NewFromFloat(50.0),
		FreeDelivery:         false,
		Priority:             10,
		UsageLimit:           intPtr(1000),
		PerUserLimit:         1,
		BuyQuantity:          nil,
		GetQuantity:          nil,
		GetDiscountPercent:   decimal.Zero,
		ApplicableMenuItemID: nil,
		StartsAt:             time.Now(),
		EndsAt:               time.Now().AddDate(0, 1, 0),
		IsActive:             true,
		CreatedAt:            time.Now(),
		UpdatedAt:            time.Now(),
	}

	data, err := json.Marshal(promo)
	require.NoError(t, err)
	assert.Contains(t, string(data), "Summer Sale")
	assert.Contains(t, string(data), "PERCENTAGE")
}

func TestPromoBanner_Model_JSON(t *testing.T) {
	banner := &model.PromoBanner{
		ID:         uuid.New(),
		Title:      "Special Offer",
		ImageURL:   strPtr("http://example.com/banner.jpg"),
		CampaignID: uuidPtr(uuid.New()),
		IsActive:   true,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}

	data, err := json.Marshal(banner)
	require.NoError(t, err)
	assert.Contains(t, string(data), "Special Offer")
	assert.Contains(t, string(data), "http://example.com/banner.jpg")
}

func TestPricingRule_Model_JSON(t *testing.T) {
	rule := &model.DynamicPricingRule{
		ID:           uuid.New(),
		RestaurantID: uuid.New(),
		Name:         "Happy Hour",
		Multiplier:   decimal.NewFromFloat(1.5),
		IsActive:     true,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	data, err := json.Marshal(rule)
	require.NoError(t, err)
	assert.Contains(t, string(data), "Happy Hour")
	assert.Contains(t, string(data), "1.5")
}

func TestInventory_Model_JSON(t *testing.T) {
	inv := &model.Inventory{
		ID:                uuid.New(),
		MenuItemID:        uuid.New(),
		Quantity:          100,
		ReservedQty:       10,
		LowStockThreshold: 20,
		IsTracked:         true,
		CreatedAt:         time.Now(),
		UpdatedAt:         time.Now(),
	}

	data, err := json.Marshal(inv)
	require.NoError(t, err)
	assert.Contains(t, string(data), "100")
}

func TestInventoryReservation_Model_JSON(t *testing.T) {
	res := &model.InventoryReservation{
		ID:         uuid.New(),
		MenuItemID: uuid.New(),
		Quantity:   5,
		Status:     "active",
		ExpiresAt:  timePtr(time.Now().Add(30 * time.Minute)),
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}

	data, err := json.Marshal(res)
	require.NoError(t, err)
	assert.Contains(t, string(data), "5")
	assert.Contains(t, string(data), "active")
}

func TestInventoryReservationStatus_Values(t *testing.T) {
	statuses := []string{"active", "released", "expired"}
	for _, status := range statuses {
		res := &model.InventoryReservation{Status: status}
		assert.Equal(t, status, res.Status)
	}
}

func TestCategory_Model_JSON(t *testing.T) {
	cat := &model.Category{
		ID:           uuid.New(),
		RestaurantID: uuid.New(),
		Name:         "Appetizers",
		Description:  strPtr("Start your meal"),
		ImageURL:     strPtr("http://example.com/cat.jpg"),
		SortOrder:    1,
		IsActive:     true,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	data, err := json.Marshal(cat)
	require.NoError(t, err)
	assert.Contains(t, string(data), "Appetizers")
}

func TestCuisine_Model_JSON(t *testing.T) {
	imageURL := "http://example.com/italian.jpg"
	cuisine := &model.Cuisine{
		ID:        uuid.New(),
		Name:      "Italian",
		ImageURL:  &imageURL,
		IsActive:  true,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	data, err := json.Marshal(cuisine)
	require.NoError(t, err)
	assert.Contains(t, string(data), "Italian")
}

func TestImage_Model_JSON(t *testing.T) {
	img := &model.Image{
		ID:         uuid.New(),
		EntityType: "menu_item",
		EntityID:   uuid.New(),
		URL:        "http://example.com/image.jpg",
		AltText:    "Menu item image",
		SortOrder:  1,
		IsPrimary:  true,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}

	data, err := json.Marshal(img)
	require.NoError(t, err)
	assert.Contains(t, string(data), "menu_item")
	assert.Contains(t, string(data), "http://example.com/image.jpg")
}
