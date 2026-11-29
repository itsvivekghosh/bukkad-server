//go:build integration

package repository

import (
	"context"
	"testing"
	"time"

	"github.com/bhukkad/catalog-go/internal/model"
	"github.com/bhukkad/platform-go/v2/database"
	"github.com/bhukkad/platform-go/v2/testutil"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// setupCatalogSchema creates the tables exercised by the integration tests.
// The suite already provisions PostgreSQL, Redis and Kafka containers.
func setupCatalogSchema(t *testing.T, db *database.Pool) {
	t.Helper()
	ctx := context.Background()

	statements := []string{
		`CREATE TABLE IF NOT EXISTS restaurants (
			id UUID PRIMARY KEY,
			name TEXT NOT NULL,
			description TEXT,
			address TEXT,
			city TEXT,
			state TEXT,
			pincode TEXT,
			latitude NUMERIC,
			longitude NUMERIC,
			phone TEXT,
			email TEXT,
			image_url TEXT,
			is_active BOOLEAN NOT NULL DEFAULT TRUE,
			is_open BOOLEAN NOT NULL DEFAULT FALSE,
			rating NUMERIC,
			review_count INTEGER,
			min_order NUMERIC,
			delivery_fee NUMERIC,
			delivery_time INTEGER,
			cuisines TEXT[],
			tags TEXT[],
			opening_hours TEXT,
			created_at TIMESTAMPTZ,
			updated_at TIMESTAMPTZ
		)`,
		`CREATE TABLE IF NOT EXISTS inventory (
			id UUID PRIMARY KEY,
			menu_item_id UUID NOT NULL UNIQUE,
			quantity INTEGER NOT NULL DEFAULT 0,
			reserved_qty INTEGER NOT NULL DEFAULT 0,
			low_stock_threshold INTEGER NOT NULL DEFAULT 0,
			is_tracked BOOLEAN NOT NULL DEFAULT TRUE,
			created_at TIMESTAMPTZ,
			updated_at TIMESTAMPTZ
		)`,
		`CREATE TABLE IF NOT EXISTS menu_categories (
			id UUID PRIMARY KEY,
			restaurant_id UUID NOT NULL,
			name TEXT NOT NULL,
			description TEXT,
			display_order INTEGER NOT NULL DEFAULT 0,
			is_active BOOLEAN NOT NULL DEFAULT TRUE,
			created_at TIMESTAMPTZ,
			updated_at TIMESTAMPTZ
		)`,
		`CREATE TABLE IF NOT EXISTS menu_versions (
			id UUID PRIMARY KEY,
			restaurant_id UUID NOT NULL,
			version INTEGER NOT NULL,
			label TEXT,
			snapshot_json TEXT NOT NULL DEFAULT '{}',
			status TEXT NOT NULL DEFAULT 'DRAFT',
			published_at TIMESTAMPTZ,
			created_at TIMESTAMPTZ
		)`,
		`CREATE TABLE IF NOT EXISTS inventory_reservations (
			id UUID PRIMARY KEY,
			menu_item_id UUID NOT NULL,
			quantity INTEGER NOT NULL,
			status TEXT NOT NULL,
			expires_at TIMESTAMPTZ,
			created_at TIMESTAMPTZ,
			updated_at TIMESTAMPTZ
		)`,
	}

	for _, statement := range statements {
		_, err := db.Exec(ctx, statement)
		require.NoError(t, err, "statement failed: %s", statement)
	}
}

func TestRestaurantRepositoryIntegration(t *testing.T) {
	suite := testutil.NewTestSuite(t)
	defer suite.Cleanup(t)

	db := database.NewPool(suite.Pool.Pool)
	setupCatalogSchema(t, db)

	repo := NewRestaurantRepository(db)
	ctx := context.Background()

	restaurant := &model.Restaurant{
		ID:           uuid.New(),
		Name:         "Integration Kitchen",
		Address:      "1 Test Road",
		City:         "Pune",
		State:        "MH",
		Pincode:      "411001",
		Latitude:     decimal.NewFromFloat(18.52),
		Longitude:    decimal.NewFromFloat(73.85),
		IsActive:     true,
		IsOpen:       true,
		Rating:       decimal.NewFromFloat(4.5),
		ReviewCount:  12,
		MinOrder:     decimal.NewFromInt(100),
		DeliveryFee:  decimal.NewFromInt(20),
		DeliveryTime: 30,
		Cuisines:     []string{"North Indian"},
		Tags:         []string{"veg"},
		OpeningHours: "09:00-22:00",
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	require.NoError(t, repo.CreateRestaurant(ctx, restaurant))

	got, err := repo.GetRestaurantByID(ctx, restaurant.ID)
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, restaurant.Name, got.Name)
	assert.Equal(t, restaurant.City, got.City)
	assert.True(t, got.IsOpen)

	got.Name = "Renamed Kitchen"
	got.UpdatedAt = time.Now()
	require.NoError(t, repo.UpdateRestaurant(ctx, got))

	again, err := repo.GetRestaurantByID(ctx, restaurant.ID)
	require.NoError(t, err)
	assert.Equal(t, "Renamed Kitchen", again.Name)

	require.NoError(t, repo.DeleteRestaurant(ctx, restaurant.ID))

	_, err = repo.GetRestaurantByID(ctx, restaurant.ID)
	assert.Error(t, err, "deleted restaurant should not be found")
}

func TestInventoryRepositoryIntegration(t *testing.T) {
	suite := testutil.NewTestSuite(t)
	defer suite.Cleanup(t)

	db := database.NewPool(suite.Pool.Pool)
	setupCatalogSchema(t, db)

	repo := NewInventoryRepository(db)
	ctx := context.Background()
	menuItemID := uuid.New()

	inventory := &model.Inventory{
		ID:                uuid.New(),
		MenuItemID:        menuItemID,
		Quantity:          10,
		ReservedQty:       0,
		LowStockThreshold: 2,
		IsTracked:         true,
		CreatedAt:         time.Now(),
		UpdatedAt:         time.Now(),
	}
	require.NoError(t, repo.CreateInventory(ctx, inventory))

	got, err := repo.GetInventory(ctx, menuItemID)
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, 10, got.Quantity)

	require.NoError(t, repo.ReserveStock(ctx, menuItemID, 3))
	got, err = repo.GetInventory(ctx, menuItemID)
	require.NoError(t, err)
	assert.Equal(t, 3, got.ReservedQty)

	require.NoError(t, repo.ReleaseStock(ctx, menuItemID, 1))
	got, err = repo.GetInventory(ctx, menuItemID)
	require.NoError(t, err)
	assert.Equal(t, 2, got.ReservedQty)

	got.Quantity = 5
	got.UpdatedAt = time.Now()
	require.NoError(t, repo.UpdateInventory(ctx, got))
}

func TestMenuCategoryRepositoryIntegration(t *testing.T) {
	suite := testutil.NewTestSuite(t)
	defer suite.Cleanup(t)

	db := database.NewPool(suite.Pool.Pool)
	setupCatalogSchema(t, db)

	repo := NewMenuCategoryRepository(db)
	ctx := context.Background()

	category := &model.MenuCategory{
		ID:           uuid.New(),
		RestaurantID: uuid.New(),
		Name:         "Starters",
		DisplayOrder: 1,
		IsActive:     true,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}
	require.NoError(t, repo.CreateMenuCategory(ctx, category))

	got, err := repo.GetMenuCategoryByID(ctx, category.ID)
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, "Starters", got.Name)

	got.Name = "Appetizers"
	got.UpdatedAt = time.Now()
	require.NoError(t, repo.UpdateMenuCategory(ctx, got))

	again, err := repo.GetMenuCategoryByID(ctx, category.ID)
	require.NoError(t, err)
	assert.Equal(t, "Appetizers", again.Name)

	require.NoError(t, repo.DeleteMenuCategory(ctx, category.ID))
}

func TestMenuVersionRepositoryIntegration(t *testing.T) {
	suite := testutil.NewTestSuite(t)
	defer suite.Cleanup(t)

	db := database.NewPool(suite.Pool.Pool)
	setupCatalogSchema(t, db)

	repo := NewMenuVersionRepository(db)
	ctx := context.Background()
	restaurantID := uuid.New()

	version := &model.MenuVersion{
		ID:           uuid.New(),
		RestaurantID: restaurantID,
		Version:      1,
		Label:        "launch",
		SnapshotJSON: `{"sections":[]}`,
		Status:       model.MenuVersionStatusDraft,
		CreatedAt:    time.Now(),
	}
	require.NoError(t, repo.CreateMenuVersion(ctx, version))

	got, err := repo.GetMenuVersionByID(ctx, version.ID)
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, 1, got.Version)

	latest, err := repo.GetLatestMenuVersion(ctx, restaurantID)
	require.NoError(t, err)
	require.NotNil(t, latest)
	assert.Equal(t, version.ID, latest.ID)

	now := time.Now()
	got.Status = model.MenuVersionStatusPublished
	got.PublishedAt = &now
	require.NoError(t, repo.UpdateMenuVersion(ctx, got))

	published, err := repo.GetMenuVersionByID(ctx, version.ID)
	require.NoError(t, err)
	assert.Equal(t, model.MenuVersionStatusPublished, published.Status)
	require.NotNil(t, published.PublishedAt)

	require.NoError(t, repo.DeleteMenuVersion(ctx, version.ID))
}

func TestReservationRepositoryIntegration(t *testing.T) {
	suite := testutil.NewTestSuite(t)
	defer suite.Cleanup(t)

	db := database.NewPool(suite.Pool.Pool)
	setupCatalogSchema(t, db)

	repo := NewReservationRepository(db)
	ctx := context.Background()

	expires := time.Now().Add(time.Hour)
	reservation := &model.InventoryReservation{
		ID:         uuid.New(),
		MenuItemID: uuid.New(),
		Quantity:   2,
		Status:     model.ReservationStatusActive,
		ExpiresAt:  &expires,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}
	require.NoError(t, repo.CreateReservation(ctx, reservation))

	got, err := repo.GetReservationByID(ctx, reservation.ID)
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, 2, got.Quantity)
	assert.Equal(t, model.ReservationStatusActive, got.Status)

	require.NoError(t, repo.MarkReleased(ctx, reservation.ID))
	got, err = repo.GetReservationByID(ctx, reservation.ID)
	require.NoError(t, err)
	assert.Equal(t, model.ReservationStatusReleased, got.Status)

	require.NoError(t, repo.MarkExpired(ctx, reservation.ID))
	got, err = repo.GetReservationByID(ctx, reservation.ID)
	require.NoError(t, err)
	assert.Equal(t, model.ReservationStatusExpired, got.Status)
}
