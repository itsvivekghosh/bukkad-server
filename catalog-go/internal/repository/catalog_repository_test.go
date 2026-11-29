package repository

import (
	"context"
	"errors"
	"net"
	"testing"

	"github.com/bhukkad/catalog-go/internal/model"
	"github.com/bhukkad/platform-go/v2/database"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// newFailingPool builds a pgx pool whose dialer always fails. It lets the
// repository tests exercise the error branches of every Exec/QueryRow based
// method without requiring a live database (and without touching the
// Query-based methods, which are covered by the integration suite).
func newFailingPool(t *testing.T) *database.Pool {
	t.Helper()

	cfg, err := pgxpool.ParseConfig("postgres://user:pass@127.0.0.1:5432/db?sslmode=disable")
	require.NoError(t, err)
	cfg.MinConns = 0
	cfg.MaxConns = 1
	cfg.ConnConfig.DialFunc = func(ctx context.Context, network, addr string) (net.Conn, error) {
		return nil, errors.New("test: database unavailable")
	}

	pool, err := pgxpool.NewWithConfig(context.Background(), cfg)
	require.NoError(t, err)
	t.Cleanup(pool.Close)

	return database.NewPool(pool)
}

// stubRow is a pgx.Row stand-in used to drive the scan helpers.
type stubRow struct{ err error }

func (r stubRow) Scan(dest ...interface{}) error { return r.err }

func TestConstructors(t *testing.T) {
	t.Parallel()

	db := newFailingPool(t)

	assert.NotNil(t, NewRestaurantRepository(db))
	assert.NotNil(t, NewCategoryRepository(db))
	assert.NotNil(t, NewMenuItemRepository(db))
	assert.NotNil(t, NewInventoryRepository(db))
	assert.NotNil(t, NewRatingRepository(db))
	assert.NotNil(t, NewImageRepository(db))
	assert.NotNil(t, NewMenuCategoryRepository(db))
	assert.NotNil(t, NewPromotionRepository(db))
	assert.NotNil(t, NewExperimentRepository(db))
	assert.NotNil(t, NewReservationRepository(db))
	assert.NotNil(t, NewMenuVersionRepository(db))
}

func TestExecMethodsReturnError(t *testing.T) {
	t.Parallel()

	db := newFailingPool(t)
	ctx := context.Background()

	id := uuid.New()
	restaurantID := uuid.New()
	menuItemID := uuid.New()

	tests := []struct {
		name string
		call func() error
	}{
		{"CreateRestaurant", func() error {
			return NewRestaurantRepository(db).CreateRestaurant(ctx, &model.Restaurant{ID: id})
		}},
		{"UpdateRestaurant", func() error {
			return NewRestaurantRepository(db).UpdateRestaurant(ctx, &model.Restaurant{ID: id})
		}},
		{"DeleteRestaurant", func() error {
			return NewRestaurantRepository(db).DeleteRestaurant(ctx, id)
		}},
		{"CreateCategory", func() error {
			return NewCategoryRepository(db).CreateCategory(ctx, &model.Category{ID: id})
		}},
		{"UpdateCategory", func() error {
			return NewCategoryRepository(db).UpdateCategory(ctx, &model.Category{ID: id})
		}},
		{"DeleteCategory", func() error {
			return NewCategoryRepository(db).DeleteCategory(ctx, id)
		}},
		{"CreateMenuItem", func() error {
			return NewMenuItemRepository(db).CreateMenuItem(ctx, &model.MenuItem{ID: id})
		}},
		{"UpdateMenuItem", func() error {
			return NewMenuItemRepository(db).UpdateMenuItem(ctx, &model.MenuItem{ID: id})
		}},
		{"DeleteMenuItem", func() error {
			return NewMenuItemRepository(db).DeleteMenuItem(ctx, id)
		}},
		{"CreateMenuItemVariant", func() error {
			return NewMenuItemRepository(db).CreateMenuItemVariant(ctx, &model.MenuItemVariant{ID: id})
		}},
		{"UpdateMenuItemVariant", func() error {
			return NewMenuItemRepository(db).UpdateMenuItemVariant(ctx, &model.MenuItemVariant{ID: id})
		}},
		{"DeleteMenuItemVariant", func() error {
			return NewMenuItemRepository(db).DeleteMenuItemVariant(ctx, id)
		}},
		{"CreateInventory", func() error {
			return NewInventoryRepository(db).CreateInventory(ctx, &model.Inventory{ID: id})
		}},
		{"UpdateInventory", func() error {
			return NewInventoryRepository(db).UpdateInventory(ctx, &model.Inventory{ID: id})
		}},
		{"ReserveStock", func() error {
			return NewInventoryRepository(db).ReserveStock(ctx, menuItemID, 2)
		}},
		{"ReleaseStock", func() error {
			return NewInventoryRepository(db).ReleaseStock(ctx, menuItemID, 2)
		}},
		{"CreateRating", func() error {
			return NewRatingRepository(db).CreateRating(ctx, &model.Rating{ID: id})
		}},
		{"UpdateRating", func() error {
			return NewRatingRepository(db).UpdateRating(ctx, &model.Rating{ID: id})
		}},
		{"CreateImage", func() error {
			return NewImageRepository(db).CreateImage(ctx, &model.Image{ID: id})
		}},
		{"DeleteImage", func() error {
			return NewImageRepository(db).DeleteImage(ctx, id)
		}},
		{"CreateMenuCategory", func() error {
			return NewMenuCategoryRepository(db).CreateMenuCategory(ctx, &model.MenuCategory{ID: id})
		}},
		{"UpdateMenuCategory", func() error {
			return NewMenuCategoryRepository(db).UpdateMenuCategory(ctx, &model.MenuCategory{ID: id})
		}},
		{"DeleteMenuCategory", func() error {
			return NewMenuCategoryRepository(db).DeleteMenuCategory(ctx, id)
		}},
		{"CreatePromotion", func() error {
			return NewPromotionRepository(db).CreatePromotion(ctx, &model.RestaurantPromotion{ID: id})
		}},
		{"UpdatePromotion", func() error {
			return NewPromotionRepository(db).UpdatePromotion(ctx, &model.RestaurantPromotion{ID: id})
		}},
		{"DeletePromotion", func() error {
			return NewPromotionRepository(db).DeletePromotion(ctx, id)
		}},
		{"RecordExposure", func() error {
			return NewExperimentRepository(db).RecordExposure(ctx, &model.RestaurantExperiment{ID: id})
		}},
		{"CreateReservation", func() error {
			return NewReservationRepository(db).CreateReservation(ctx, &model.InventoryReservation{ID: id})
		}},
		{"MarkReleased", func() error {
			return NewReservationRepository(db).MarkReleased(ctx, id)
		}},
		{"MarkExpired", func() error {
			return NewReservationRepository(db).MarkExpired(ctx, id)
		}},
		{"CreateMenuVersion", func() error {
			return NewMenuVersionRepository(db).CreateMenuVersion(ctx, &model.MenuVersion{ID: id})
		}},
		{"UpdateMenuVersion", func() error {
			return NewMenuVersionRepository(db).UpdateMenuVersion(ctx, &model.MenuVersion{ID: id})
		}},
		{"DeleteMenuVersion", func() error {
			return NewMenuVersionRepository(db).DeleteMenuVersion(ctx, id)
		}},
		// Keep restaurantID referenced for clarity of intent.
		{"DeleteRestaurantSecond", func() error {
			return NewRestaurantRepository(db).DeleteRestaurant(ctx, restaurantID)
		}},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			assert.Error(t, tt.call(), "expected a database error")
		})
	}
}

func TestQueryRowMethodsReturnError(t *testing.T) {
	t.Parallel()

	db := newFailingPool(t)
	ctx := context.Background()
	id := uuid.New()

	tests := []struct {
		name string
		call func() error
	}{
		{"GetRestaurantByID", func() error {
			_, err := NewRestaurantRepository(db).GetRestaurantByID(ctx, id)
			return err
		}},
		{"GetMenuItemByID", func() error {
			_, err := NewMenuItemRepository(db).GetMenuItemByID(ctx, id)
			return err
		}},
		{"GetInventory", func() error {
			_, err := NewInventoryRepository(db).GetInventory(ctx, id)
			return err
		}},
		{"GetRatingByID", func() error {
			_, err := NewRatingRepository(db).GetRatingByID(ctx, id)
			return err
		}},
		{"GetMenuCategoryByID", func() error {
			_, err := NewMenuCategoryRepository(db).GetMenuCategoryByID(ctx, id)
			return err
		}},
		{"GetPromotionByID", func() error {
			_, err := NewPromotionRepository(db).GetPromotionByID(ctx, id)
			return err
		}},
		{"CountUsageByCampaign", func() error {
			_, err := NewPromotionRepository(db).CountUsageByCampaign(ctx, id)
			return err
		}},
		{"CountUsageByCampaignAndUser", func() error {
			_, err := NewPromotionRepository(db).CountUsageByCampaignAndUser(ctx, id, id)
			return err
		}},
		{"GetExposure", func() error {
			_, err := NewExperimentRepository(db).GetExposure(ctx, "key", id)
			return err
		}},
		{"GetReservationByID", func() error {
			_, err := NewReservationRepository(db).GetReservationByID(ctx, id)
			return err
		}},
		{"GetMenuVersionByID", func() error {
			_, err := NewMenuVersionRepository(db).GetMenuVersionByID(ctx, id)
			return err
		}},
		{"GetLatestMenuVersion", func() error {
			_, err := NewMenuVersionRepository(db).GetLatestMenuVersion(ctx, id)
			return err
		}},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			assert.Error(t, tt.call(), "expected a database error")
		})
	}
}

func TestScanPromotion(t *testing.T) {
	t.Parallel()

	t.Run("success", func(t *testing.T) {
		t.Parallel()
		got, err := scanPromotion(stubRow{})
		require.NoError(t, err)
		require.NotNil(t, got)
		assert.Equal(t, uuid.Nil, got.ID)
	})

	t.Run("scan error", func(t *testing.T) {
		t.Parallel()
		got, err := scanPromotion(stubRow{err: errors.New("boom")})
		assert.Error(t, err)
		assert.Nil(t, got)
	})
}

func TestScanMenuVersion(t *testing.T) {
	t.Parallel()

	t.Run("success", func(t *testing.T) {
		t.Parallel()
		got, err := scanMenuVersion(stubRow{})
		require.NoError(t, err)
		require.NotNil(t, got)
		assert.Equal(t, uuid.Nil, got.ID)
	})

	t.Run("scan error", func(t *testing.T) {
		t.Parallel()
		got, err := scanMenuVersion(stubRow{err: errors.New("boom")})
		assert.Error(t, err)
		assert.Nil(t, got)
	})
}
