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

func TestMenuCategoryRepository_Model(t *testing.T) {
	cat := &model.MenuCategory{
		ID:            uuid.New(),
		RestaurantID:  uuid.New(),
		Name:          "Main Course",
		Description:   "Hearty meals",
		DisplayOrder:  2,
		IsActive:      true,
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}

	assert.Equal(t, "Main Course", cat.Name)
	assert.Equal(t, 2, cat.DisplayOrder)

	data, err := json.Marshal(cat)
	require.NoError(t, err)
	assert.Contains(t, string(data), "Main Course")
}

func TestPromotionRepository_Model(t *testing.T) {
	promo := &model.RestaurantPromotion{
		ID:                   uuid.New(),
		RestaurantID:         uuidPtr(uuid.New()),
		Name:                 "Weekend Special",
		Description:          "Special weekend menu",
		CampaignType:         "PERCENTAGE",
		DiscountPercent:      decimal.NewFromFloat(15.0),
		FlatDiscountAmount:   decimal.Zero,
		MaxDiscountAmount:    decimal.NewFromFloat(200.0),
		MinOrderAmount:       decimal.NewFromFloat(100.0),
		FreeDelivery:         false,
		Priority:             10,
		UsageLimit:           intPtr(500),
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

	assert.Equal(t, "Weekend Special", promo.Name)
	assert.Equal(t, "PERCENTAGE", promo.CampaignType)
	assert.Equal(t, 15.0, promo.DiscountPercent.InexactFloat64())
}

func TestExperimentRepository_Model(t *testing.T) {
	exp := &model.Experiment{
		ID:           uuid.New(),
		Key:          "price_test_ab",
		Name:         "Price Test A/B",
		Description:  "Testing price sensitivity",
		Variants:     []string{"control", "treatment"},
		TrafficSplit: []int{50, 50},
		IsActive:     true,
		StartDate:    timePtr(time.Now()),
		EndDate:      timePtr(time.Now().AddDate(0, 1, 0)),
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	assert.Equal(t, "price_test_ab", exp.Key)
	assert.Equal(t, "Price Test A/B", exp.Name)
	assert.Len(t, exp.Variants, 2)
}

func TestInventoryReservationRepository_Model(t *testing.T) {
	res := &model.InventoryReservation{
		ID:         uuid.New(),
		MenuItemID: uuid.New(),
		Quantity:   5,
		Status:     "active",
		ExpiresAt:  timePtr(time.Now().Add(30 * time.Minute)),
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}

	assert.Equal(t, 5, res.Quantity)
	assert.Equal(t, "active", res.Status)
}

func TestMenuVersionRepository_Model(t *testing.T) {
	mv := &model.MenuVersion{
		ID:            uuid.New(),
		RestaurantID:  uuid.New(),
		Version:       1,
		Label:         "Summer Menu v1",
		SnapshotJSON:  `{"items":["item1","item2"]}`,
		Status:        "PUBLISHED",
		PublishedAt:   timePtr(time.Now()),
		CreatedAt:     time.Now(),
	}

	assert.Equal(t, "Summer Menu v1", mv.Label)
	assert.Equal(t, 1, mv.Version)
	assert.Equal(t, "PUBLISHED", mv.Status)
}

func TestCustomizationChoiceRepository_Model(t *testing.T) {
	cc := &model.CustomizationChoice{
		ID:            uuid.New(),
		MenuItemID:    uuid.New(),
		Name:          "Spice Level",
		IsRequired:    false,
		MinChoices:    0,
		MaxChoices:    1,
		DisplayOrder:  1,
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}

	assert.Equal(t, "Spice Level", cc.Name)
	assert.Equal(t, 1, cc.DisplayOrder)
	assert.Equal(t, 0, cc.MinChoices)
	assert.Equal(t, 1, cc.MaxChoices)
}

func TestCustomizationOptionRepository_Model(t *testing.T) {
	co := &model.CustomizationOption{
		ID:            uuid.New(),
		ChoiceID:      uuid.New(),
		Label:         "Mild",
		PriceDelta:    decimal.Zero,
		IsDefault:     true,
		DisplayOrder:  1,
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}

	assert.Equal(t, "Mild", co.Label)
	assert.True(t, co.IsDefault)
	assert.Equal(t, decimal.Zero, co.PriceDelta)
}

func TestTenantRepository_Model(t *testing.T) {
	tenant := &model.Tenant{
		ID:        uuid.New(),
		Name:      "Test Tenant",
		Slug:      "test-tenant",
		IsActive:  true,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	assert.Equal(t, "Test Tenant", tenant.Name)
	assert.Equal(t, "test-tenant", tenant.Slug)
	assert.True(t, tenant.IsActive)
}

func TestStockReservationRepository_Model(t *testing.T) {
	sr := &model.StockReservation{
		ID:         uuid.New(),
		MenuItemID: uuid.New(),
		OrderID:    uuidPtr(uuid.New()),
		Quantity:   10,
		Status:     model.ReservationStatusActive,
		ExpiresAt:  timePtr(time.Now().Add(30 * time.Minute)),
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}

	assert.Equal(t, 10, sr.Quantity)
	assert.Equal(t, model.ReservationStatusActive, sr.Status)
}

func TestExtendedRepository_Model(t *testing.T) {
	ext := &ExtendedRepository{}
	assert.NotNil(t, ext)
}

func TestBatchRepository_Model(t *testing.T) {
	batch := &BatchRepository{}
	assert.NotNil(t, batch)
}
