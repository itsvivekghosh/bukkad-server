package service

import (
	"context"
	"errors"
	"net"
	"path/filepath"
	"testing"
	"time"

	"github.com/bhukkad/catalog-go/internal/model"
	"github.com/bhukkad/catalog-go/internal/repository"
	"github.com/bhukkad/platform-go/v2/database"
	"github.com/bhukkad/platform-go/v2/observability/logging"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func intPtr(v int) *int { return &v }

func TestCalculateCampaignDiscount(t *testing.T) {
	itemID := uuid.New()
	otherID := uuid.New()

	tests := []struct {
		name     string
		promo    *model.RestaurantPromotion
		subtotal decimal.Decimal
		items    []model.CartItem
		want     decimal.Decimal
	}{
		{
			name: "percentage with cap applied",
			promo: &model.RestaurantPromotion{
				DiscountPercent:   decimal.NewFromFloat(10),
				MaxDiscountAmount: decimal.NewFromFloat(50),
			},
			subtotal: decimal.NewFromFloat(1000),
			want:     decimal.NewFromFloat(50),
		},
		{
			name: "percentage under cap",
			promo: &model.RestaurantPromotion{
				DiscountPercent:   decimal.NewFromFloat(10),
				MaxDiscountAmount: decimal.NewFromFloat(500),
			},
			subtotal: decimal.NewFromFloat(1000),
			want:     decimal.NewFromFloat(100),
		},
		{
			name: "flat discount",
			promo: &model.RestaurantPromotion{
				FlatDiscountAmount: decimal.NewFromFloat(75),
			},
			subtotal: decimal.NewFromFloat(500),
			want:     decimal.NewFromFloat(75),
		},
		{
			name: "buy x get y free",
			promo: &model.RestaurantPromotion{
				BuyQuantity:        intPtr(2),
				GetQuantity:        intPtr(1),
				GetDiscountPercent: decimal.NewFromFloat(100),
			},
			subtotal: decimal.NewFromFloat(400),
			items: []model.CartItem{
				{MenuItemID: itemID, Price: decimal.NewFromFloat(100), Quantity: 3},
			},
			// 3 units at buy-2-get-1 => 1 cycle => 1 free unit @100% off = 100.
			want: decimal.NewFromFloat(100),
		},
		{
			name: "buy x get y restricted to menu item",
			promo: &model.RestaurantPromotion{
				BuyQuantity:          intPtr(1),
				GetQuantity:          intPtr(1),
				GetDiscountPercent:   decimal.NewFromFloat(50),
				ApplicableMenuItemID: &itemID,
			},
			subtotal: decimal.NewFromFloat(300),
			items: []model.CartItem{
				{MenuItemID: itemID, Price: decimal.NewFromFloat(100), Quantity: 2},
				{MenuItemID: otherID, Price: decimal.NewFromFloat(100), Quantity: 5},
			},
			// Only itemID counts: buy 1 get 1 => 1 cycle, min(1*2, 2)=2 free units *100 *50% = 100.
			want: decimal.NewFromFloat(100),
		},
		{
			name:     "no discount configured",
			promo:    &model.RestaurantPromotion{},
			subtotal: decimal.NewFromFloat(500),
			want:     decimal.Zero,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := calculateCampaignDiscount(tt.promo, tt.subtotal, tt.items)
			assert.True(t, tt.want.Equal(got), "want %s, got %s", tt.want.String(), got.String())
		})
	}
}

func TestRankSuggestions(t *testing.T) {
	matches := []string{"Paneer Tikka", "paneer", "Chicken Paneer", "Naan"}

	tests := []struct {
		name   string
		prefix string
		limit  int
		want   []string
	}{
		{
			name:   "exact match first, then prefix, then contains",
			prefix: "paneer",
			limit:  10,
			want:   []string{"paneer", "Paneer Tikka", "Chicken Paneer"},
		},
		{
			name:   "limit clamps results",
			prefix: "p",
			limit:  1,
			want:   []string{"paneer"},
		},
		{
			name:   "limit lower bound clamp",
			prefix: "paneer",
			limit:  0,
			want:   []string{"paneer"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := rankSuggestions(matches, tt.prefix, tt.limit)
			texts := make([]string, len(got))
			for i, s := range got {
				texts[i] = s.Text
			}
			require.Equal(t, tt.want, texts)
		})
	}
}

func TestScoreFeedItem(t *testing.T) {
	tests := []struct {
		name   string
		item   *model.FeedItem
		higher *model.FeedItem
	}{
		{
			name:   "higher rating scores higher",
			item:   &model.FeedItem{Rating: decimal.NewFromFloat(4.0), ReviewCount: 10},
			higher: &model.FeedItem{Rating: decimal.NewFromFloat(4.8), ReviewCount: 10},
		},
		{
			name:   "open beats closed at same rating",
			item:   &model.FeedItem{Rating: decimal.NewFromFloat(4.0), IsOpen: false},
			higher: &model.FeedItem{Rating: decimal.NewFromFloat(4.0), IsOpen: true},
		},
		{
			name:   "more reviews scores higher at same rating",
			item:   &model.FeedItem{Rating: decimal.NewFromFloat(4.0), ReviewCount: 5},
			higher: &model.FeedItem{Rating: decimal.NewFromFloat(4.0), ReviewCount: 500},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			low := scoreFeedItem(tt.item)
			high := scoreFeedItem(tt.higher)
			assert.Greater(t, high, low, "expected %v > %v", high, low)
		})
	}
}

// ---------------------------------------------------------------------------
// Test helpers
// ---------------------------------------------------------------------------

// newFailingDB builds a pgx pool whose dialer always fails. Core repositories
// are concrete types, so these tests exercise their error branches without a
// live database.
func newFailingDB(t *testing.T) *database.Pool {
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

func newTestLogger(t *testing.T) *logging.Logger {
	t.Helper()
	return logging.New(logging.Config{
		Level:    "error",
		Format:   "json",
		Output:   "file",
		FilePath: filepath.Join(t.TempDir(), "catalog-test.log"),
	})
}

func newTestService(t *testing.T, deps CatalogServiceDeps) *CatalogService {
	t.Helper()
	db := newFailingDB(t)
	return NewCatalogServiceExtended(
		repository.NewRestaurantRepository(db),
		repository.NewCategoryRepository(db),
		repository.NewCuisineRepository(db),
		repository.NewMenuItemRepository(db),
		repository.NewInventoryRepository(db),
		repository.NewRatingRepository(db),
		repository.NewImageRepository(db),
		repository.NewReviewRepository(db),
		repository.NewPromoBannerRepository(db),
		repository.NewSearchRepository(db),
		deps,
		nil,
		newTestLogger(t),
	)
}

func uuidPtr(v uuid.UUID) *uuid.UUID { return &v }

// ---------------------------------------------------------------------------
// Hand-written fakes for the extended repository interfaces
// ---------------------------------------------------------------------------

type fakeMenuCategoryRepo struct {
	createErr error
	updateErr error
	deleteErr error
	getFn     func(context.Context, uuid.UUID) (*model.MenuCategory, error)
	listFn    func(context.Context, model.MenuCategoryFilter) ([]*model.MenuCategory, error)

	created *model.MenuCategory
	updated *model.MenuCategory
	deleted uuid.UUID
}

func (f *fakeMenuCategoryRepo) CreateMenuCategory(_ context.Context, c *model.MenuCategory) error {
	f.created = c
	return f.createErr
}

func (f *fakeMenuCategoryRepo) GetMenuCategoryByID(ctx context.Context, id uuid.UUID) (*model.MenuCategory, error) {
	if f.getFn != nil {
		return f.getFn(ctx, id)
	}
	return nil, nil
}

func (f *fakeMenuCategoryRepo) ListMenuCategoriesByRestaurant(ctx context.Context, filter model.MenuCategoryFilter) ([]*model.MenuCategory, error) {
	if f.listFn != nil {
		return f.listFn(ctx, filter)
	}
	return nil, nil
}

func (f *fakeMenuCategoryRepo) UpdateMenuCategory(_ context.Context, c *model.MenuCategory) error {
	f.updated = c
	return f.updateErr
}

func (f *fakeMenuCategoryRepo) DeleteMenuCategory(_ context.Context, id uuid.UUID) error {
	f.deleted = id
	return f.deleteErr
}

type fakePromotionRepo struct {
	createErr   error
	updateErr   error
	deleteErr   error
	getFn       func(context.Context, uuid.UUID) (*model.RestaurantPromotion, error)
	findFn      func(context.Context, time.Time) ([]*model.RestaurantPromotion, error)
	listFn      func(context.Context, uuid.UUID) ([]*model.RestaurantPromotion, error)
	countFn     func(context.Context, uuid.UUID) (int, error)
	countUserFn func(context.Context, uuid.UUID, uuid.UUID) (int, error)

	created *model.RestaurantPromotion
	updated *model.RestaurantPromotion
	deleted uuid.UUID
}

func (f *fakePromotionRepo) CreatePromotion(_ context.Context, p *model.RestaurantPromotion) error {
	f.created = p
	return f.createErr
}

func (f *fakePromotionRepo) UpdatePromotion(_ context.Context, p *model.RestaurantPromotion) error {
	f.updated = p
	return f.updateErr
}

func (f *fakePromotionRepo) DeletePromotion(_ context.Context, id uuid.UUID) error {
	f.deleted = id
	return f.deleteErr
}

func (f *fakePromotionRepo) GetPromotionByID(ctx context.Context, id uuid.UUID) (*model.RestaurantPromotion, error) {
	if f.getFn != nil {
		return f.getFn(ctx, id)
	}
	return nil, nil
}

func (f *fakePromotionRepo) FindActivePromotions(ctx context.Context, now time.Time) ([]*model.RestaurantPromotion, error) {
	if f.findFn != nil {
		return f.findFn(ctx, now)
	}
	return nil, nil
}

func (f *fakePromotionRepo) ListPromotionsByRestaurant(ctx context.Context, restaurantID uuid.UUID) ([]*model.RestaurantPromotion, error) {
	if f.listFn != nil {
		return f.listFn(ctx, restaurantID)
	}
	return nil, nil
}

func (f *fakePromotionRepo) CountUsageByCampaign(ctx context.Context, campaignID uuid.UUID) (int, error) {
	if f.countFn != nil {
		return f.countFn(ctx, campaignID)
	}
	return 0, nil
}

func (f *fakePromotionRepo) CountUsageByCampaignAndUser(ctx context.Context, campaignID, userID uuid.UUID) (int, error) {
	if f.countUserFn != nil {
		return f.countUserFn(ctx, campaignID, userID)
	}
	return 0, nil
}

type fakeExperimentRepo struct {
	recordErr error
	getFn     func(context.Context, string, uuid.UUID) (*model.RestaurantExperiment, error)
	listFn    func(context.Context, string) ([]*model.RestaurantExperiment, error)

	recorded *model.RestaurantExperiment
}

func (f *fakeExperimentRepo) RecordExposure(_ context.Context, e *model.RestaurantExperiment) error {
	f.recorded = e
	return f.recordErr
}

func (f *fakeExperimentRepo) GetExposure(ctx context.Context, key string, userID uuid.UUID) (*model.RestaurantExperiment, error) {
	if f.getFn != nil {
		return f.getFn(ctx, key, userID)
	}
	return nil, nil
}

func (f *fakeExperimentRepo) ListExposuresByKey(ctx context.Context, key string) ([]*model.RestaurantExperiment, error) {
	if f.listFn != nil {
		return f.listFn(ctx, key)
	}
	return nil, nil
}

type fakeReservationRepo struct {
	createErr  error
	releaseErr error
	expireErr  error
	getFn      func(context.Context, uuid.UUID) (*model.InventoryReservation, error)
	activeFn   func(context.Context, uuid.UUID) ([]*model.InventoryReservation, error)
	expiredFn  func(context.Context, time.Time) ([]*model.InventoryReservation, error)

	created  *model.InventoryReservation
	released []uuid.UUID
	expired  []uuid.UUID
}

func (f *fakeReservationRepo) CreateReservation(_ context.Context, r *model.InventoryReservation) error {
	f.created = r
	return f.createErr
}

func (f *fakeReservationRepo) GetReservationByID(ctx context.Context, id uuid.UUID) (*model.InventoryReservation, error) {
	if f.getFn != nil {
		return f.getFn(ctx, id)
	}
	return nil, nil
}

func (f *fakeReservationRepo) ListActiveReservationsByMenuItem(ctx context.Context, menuItemID uuid.UUID) ([]*model.InventoryReservation, error) {
	if f.activeFn != nil {
		return f.activeFn(ctx, menuItemID)
	}
	return nil, nil
}

func (f *fakeReservationRepo) ListExpiredReservations(ctx context.Context, now time.Time) ([]*model.InventoryReservation, error) {
	if f.expiredFn != nil {
		return f.expiredFn(ctx, now)
	}
	return nil, nil
}

func (f *fakeReservationRepo) MarkReleased(_ context.Context, id uuid.UUID) error {
	f.released = append(f.released, id)
	return f.releaseErr
}

func (f *fakeReservationRepo) MarkExpired(_ context.Context, id uuid.UUID) error {
	f.expired = append(f.expired, id)
	return f.expireErr
}

type fakeMenuVersionRepo struct {
	createErr error
	updateErr error
	deleteErr error
	getFn     func(context.Context, uuid.UUID) (*model.MenuVersion, error)
	listFn    func(context.Context, uuid.UUID) ([]*model.MenuVersion, error)
	latestFn  func(context.Context, uuid.UUID) (*model.MenuVersion, error)

	created *model.MenuVersion
	updated *model.MenuVersion
	deleted uuid.UUID
}

func (f *fakeMenuVersionRepo) CreateMenuVersion(_ context.Context, v *model.MenuVersion) error {
	f.created = v
	return f.createErr
}

func (f *fakeMenuVersionRepo) GetMenuVersionByID(ctx context.Context, id uuid.UUID) (*model.MenuVersion, error) {
	if f.getFn != nil {
		return f.getFn(ctx, id)
	}
	return nil, nil
}

func (f *fakeMenuVersionRepo) ListMenuVersionsByRestaurant(ctx context.Context, restaurantID uuid.UUID) ([]*model.MenuVersion, error) {
	if f.listFn != nil {
		return f.listFn(ctx, restaurantID)
	}
	return nil, nil
}

func (f *fakeMenuVersionRepo) GetLatestMenuVersion(ctx context.Context, restaurantID uuid.UUID) (*model.MenuVersion, error) {
	if f.latestFn != nil {
		return f.latestFn(ctx, restaurantID)
	}
	return nil, nil
}

func (f *fakeMenuVersionRepo) UpdateMenuVersion(_ context.Context, v *model.MenuVersion) error {
	f.updated = v
	return f.updateErr
}

func (f *fakeMenuVersionRepo) DeleteMenuVersion(_ context.Context, id uuid.UUID) error {
	f.deleted = id
	return f.deleteErr
}

// ---------------------------------------------------------------------------
// Constructors
// ---------------------------------------------------------------------------

func TestNewCatalogService(t *testing.T) {
	t.Parallel()

	db := newFailingDB(t)
	logger := newTestLogger(t)

	svc := NewCatalogService(
		repository.NewRestaurantRepository(db),
		repository.NewCategoryRepository(db),
		repository.NewCuisineRepository(db),
		repository.NewMenuItemRepository(db),
		repository.NewInventoryRepository(db),
		repository.NewRatingRepository(db),
		repository.NewImageRepository(db),
		repository.NewReviewRepository(db),
		repository.NewPromoBannerRepository(db),
		repository.NewSearchRepository(db),
		nil,
		logger,
	)

	require.NotNil(t, svc)
	assert.NotNil(t, svc.autocomplete)
	assert.False(t, svc.autocomplete.loaded)
}

func TestNewCatalogServiceExtended(t *testing.T) {
	t.Parallel()

	db := newFailingDB(t)
	mc := &fakeMenuCategoryRepo{}
	pr := &fakePromotionRepo{}
	er := &fakeExperimentRepo{}
	rr := &fakeReservationRepo{}
	mv := &fakeMenuVersionRepo{}

	svc := NewCatalogServiceExtended(
		repository.NewRestaurantRepository(db),
		repository.NewCategoryRepository(db),
		repository.NewCuisineRepository(db),
		repository.NewMenuItemRepository(db),
		repository.NewInventoryRepository(db),
		repository.NewRatingRepository(db),
		repository.NewImageRepository(db),
		repository.NewReviewRepository(db),
		repository.NewPromoBannerRepository(db),
		repository.NewSearchRepository(db),
		CatalogServiceDeps{
			MenuCategoryRepo: mc,
			PromotionRepo:    pr,
			ExperimentRepo:   er,
			ReservationRepo:  rr,
			MenuVersionRepo:  mv,
		},
		nil,
		newTestLogger(t),
	)

	require.NotNil(t, svc)
	assert.Same(t, mc, svc.menuCategoryRepo)
	assert.Same(t, pr, svc.promotionRepo)
	assert.Same(t, er, svc.experimentRepo)
	assert.Same(t, rr, svc.reservationRepo)
	assert.Same(t, mv, svc.menuVersionRepo)
}

// ---------------------------------------------------------------------------
// Restaurant operations (core repository error paths)
// ---------------------------------------------------------------------------

func TestCreateRestaurantAppliesDefaults(t *testing.T) {
	t.Parallel()

	svc := newTestService(t, CatalogServiceDeps{})
	restaurant := &model.Restaurant{Name: "Biryani House", City: "Pune"}

	err := svc.CreateRestaurant(context.Background(), restaurant)
	require.Error(t, err, "repository failure should propagate")

	assert.NotEqual(t, uuid.Nil, restaurant.ID)
	assert.True(t, restaurant.IsActive)
	assert.False(t, restaurant.IsOpen)
	assert.True(t, restaurant.Rating.IsZero())
	assert.Zero(t, restaurant.ReviewCount)
	assert.False(t, restaurant.CreatedAt.IsZero())
	assert.False(t, restaurant.UpdatedAt.IsZero())
}

func TestGetRestaurantError(t *testing.T) {
	t.Parallel()

	svc := newTestService(t, CatalogServiceDeps{})
	got, err := svc.GetRestaurant(context.Background(), uuid.New())
	assert.Error(t, err)
	assert.Nil(t, got)
}

func TestUpdateRestaurant(t *testing.T) {
	t.Parallel()

	svc := newTestService(t, CatalogServiceDeps{})
	restaurant := &model.Restaurant{ID: uuid.New()}
	err := svc.UpdateRestaurant(context.Background(), restaurant)
	assert.Error(t, err)
	assert.False(t, restaurant.UpdatedAt.IsZero())
}

func TestDeleteRestaurant(t *testing.T) {
	t.Parallel()

	svc := newTestService(t, CatalogServiceDeps{})
	assert.Error(t, svc.DeleteRestaurant(context.Background(), uuid.New()))
}

func TestUpdateRestaurantStatusError(t *testing.T) {
	t.Parallel()

	svc := newTestService(t, CatalogServiceDeps{})
	assert.Error(t, svc.UpdateRestaurantStatus(context.Background(), uuid.New(), true))
}

func TestUpdateRestaurantOperatingHoursError(t *testing.T) {
	t.Parallel()

	svc := newTestService(t, CatalogServiceDeps{})
	assert.Error(t, svc.UpdateRestaurantOperatingHours(context.Background(), uuid.New(), "09:00-22:00"))
}

// ---------------------------------------------------------------------------
// Category operations
// ---------------------------------------------------------------------------

func TestCreateCategoryAppliesDefaults(t *testing.T) {
	t.Parallel()

	svc := newTestService(t, CatalogServiceDeps{})
	category := &model.Category{Name: "Starters"}

	err := svc.CreateCategory(context.Background(), category)
	require.Error(t, err)

	assert.NotEqual(t, uuid.Nil, category.ID)
	assert.True(t, category.IsActive)
	assert.False(t, category.CreatedAt.IsZero())
}

func TestUpdateCategory(t *testing.T) {
	t.Parallel()

	svc := newTestService(t, CatalogServiceDeps{})
	category := &model.Category{ID: uuid.New()}
	err := svc.UpdateCategory(context.Background(), category)
	assert.Error(t, err)
	assert.False(t, category.UpdatedAt.IsZero())
}

func TestDeleteCategory(t *testing.T) {
	t.Parallel()

	svc := newTestService(t, CatalogServiceDeps{})
	assert.Error(t, svc.DeleteCategory(context.Background(), uuid.New()))
}

// ---------------------------------------------------------------------------
// Menu item operations
// ---------------------------------------------------------------------------

func TestCreateMenuItemAppliesDefaults(t *testing.T) {
	t.Parallel()

	svc := newTestService(t, CatalogServiceDeps{})
	item := &model.MenuItem{Name: "Paneer Tikka"}

	err := svc.CreateMenuItem(context.Background(), item)
	require.Error(t, err)

	assert.NotEqual(t, uuid.Nil, item.ID)
	assert.True(t, item.IsActive)
	assert.True(t, item.IsAvailable)
	assert.False(t, item.CreatedAt.IsZero())
}

func TestGetMenuItemError(t *testing.T) {
	t.Parallel()

	svc := newTestService(t, CatalogServiceDeps{})
	got, err := svc.GetMenuItem(context.Background(), uuid.New())
	assert.Error(t, err)
	assert.Nil(t, got)
}

func TestUpdateMenuItem(t *testing.T) {
	t.Parallel()

	svc := newTestService(t, CatalogServiceDeps{})
	item := &model.MenuItem{ID: uuid.New()}
	err := svc.UpdateMenuItem(context.Background(), item)
	assert.Error(t, err)
	assert.False(t, item.UpdatedAt.IsZero())
}

func TestDeleteMenuItem(t *testing.T) {
	t.Parallel()

	svc := newTestService(t, CatalogServiceDeps{})
	assert.Error(t, svc.DeleteMenuItem(context.Background(), uuid.New()))
}

func TestUpdateMenuItemAvailabilityError(t *testing.T) {
	t.Parallel()

	svc := newTestService(t, CatalogServiceDeps{})
	assert.Error(t, svc.UpdateMenuItemAvailability(context.Background(), uuid.New(), false))
}

func TestMenuItemVariants(t *testing.T) {
	t.Parallel()

	svc := newTestService(t, CatalogServiceDeps{})
	variant := &model.MenuItemVariant{Name: "Large"}

	require.Error(t, svc.CreateMenuItemVariant(context.Background(), variant))
	assert.NotEqual(t, uuid.Nil, variant.ID)
	assert.True(t, variant.IsActive)

	update := &model.MenuItemVariant{ID: uuid.New()}
	require.Error(t, svc.UpdateMenuItemVariant(context.Background(), update))
	assert.False(t, update.UpdatedAt.IsZero())

	assert.Error(t, svc.DeleteMenuItemVariant(context.Background(), uuid.New()))
}

// ---------------------------------------------------------------------------
// Inventory operations
// ---------------------------------------------------------------------------

func TestGetInventoryError(t *testing.T) {
	t.Parallel()

	svc := newTestService(t, CatalogServiceDeps{})
	got, err := svc.GetInventory(context.Background(), uuid.New())
	assert.Error(t, err)
	assert.Nil(t, got)
}

func TestUpdateInventory(t *testing.T) {
	t.Parallel()

	svc := newTestService(t, CatalogServiceDeps{})
	inventory := &model.Inventory{ID: uuid.New()}
	err := svc.UpdateInventory(context.Background(), inventory)
	assert.Error(t, err)
	assert.False(t, inventory.UpdatedAt.IsZero())
}

func TestReserveAndReleaseStockError(t *testing.T) {
	t.Parallel()

	svc := newTestService(t, CatalogServiceDeps{})
	assert.Error(t, svc.ReserveStock(context.Background(), uuid.New(), 2))
	assert.Error(t, svc.ReleaseStock(context.Background(), uuid.New(), 2))
}

// ---------------------------------------------------------------------------
// Rating and image operations
// ---------------------------------------------------------------------------

func TestCreateRatingAppliesDefaults(t *testing.T) {
	t.Parallel()

	svc := newTestService(t, CatalogServiceDeps{})

	for _, entityType := range []string{"menu_item", "restaurant"} {
		rating := &model.Rating{EntityType: entityType, EntityID: uuid.New()}
		err := svc.CreateRating(context.Background(), rating)
		require.Error(t, err)
		assert.NotEqual(t, uuid.Nil, rating.ID)
		assert.False(t, rating.CreatedAt.IsZero())
	}
}

func TestUploadImageAppliesDefaults(t *testing.T) {
	t.Parallel()

	svc := newTestService(t, CatalogServiceDeps{})
	image := &model.Image{URL: "https://example.com/x.png"}

	err := svc.UploadImage(context.Background(), image)
	require.Error(t, err)
	assert.NotEqual(t, uuid.Nil, image.ID)
	assert.False(t, image.CreatedAt.IsZero())
}

func TestDeleteImage(t *testing.T) {
	t.Parallel()

	svc := newTestService(t, CatalogServiceDeps{})
	assert.Error(t, svc.DeleteImage(context.Background(), uuid.New()))
}

// ---------------------------------------------------------------------------
// Menu category business logic
// ---------------------------------------------------------------------------

func TestMenuCategoryCRUD(t *testing.T) {
	t.Parallel()

	t.Run("create without repository", func(t *testing.T) {
		t.Parallel()
		svc := newTestService(t, CatalogServiceDeps{})
		assert.Error(t, svc.CreateMenuCategory(context.Background(), &model.MenuCategory{}))
	})

	t.Run("create success", func(t *testing.T) {
		t.Parallel()
		fake := &fakeMenuCategoryRepo{}
		svc := newTestService(t, CatalogServiceDeps{MenuCategoryRepo: fake})
		category := &model.MenuCategory{Name: "Desserts"}

		require.NoError(t, svc.CreateMenuCategory(context.Background(), category))
		assert.NotEqual(t, uuid.Nil, category.ID)
		assert.True(t, category.IsActive)
		assert.Same(t, category, fake.created)
	})

	t.Run("create repository error", func(t *testing.T) {
		t.Parallel()
		fake := &fakeMenuCategoryRepo{createErr: errors.New("db down")}
		svc := newTestService(t, CatalogServiceDeps{MenuCategoryRepo: fake})
		assert.Error(t, svc.CreateMenuCategory(context.Background(), &model.MenuCategory{}))
	})

	t.Run("get success", func(t *testing.T) {
		t.Parallel()
		want := &model.MenuCategory{ID: uuid.New()}
		fake := &fakeMenuCategoryRepo{getFn: func(context.Context, uuid.UUID) (*model.MenuCategory, error) {
			return want, nil
		}}
		svc := newTestService(t, CatalogServiceDeps{MenuCategoryRepo: fake})
		got, err := svc.GetMenuCategory(context.Background(), want.ID)
		require.NoError(t, err)
		assert.Same(t, want, got)
	})

	t.Run("get error", func(t *testing.T) {
		t.Parallel()
		fake := &fakeMenuCategoryRepo{getFn: func(context.Context, uuid.UUID) (*model.MenuCategory, error) {
			return nil, errors.New("boom")
		}}
		svc := newTestService(t, CatalogServiceDeps{MenuCategoryRepo: fake})
		got, err := svc.GetMenuCategory(context.Background(), uuid.New())
		assert.Error(t, err)
		assert.Nil(t, got)
	})

	t.Run("list success", func(t *testing.T) {
		t.Parallel()
		want := []*model.MenuCategory{{ID: uuid.New()}}
		fake := &fakeMenuCategoryRepo{listFn: func(context.Context, model.MenuCategoryFilter) ([]*model.MenuCategory, error) {
			return want, nil
		}}
		svc := newTestService(t, CatalogServiceDeps{MenuCategoryRepo: fake})
		got, err := svc.ListMenuCategories(context.Background(), model.MenuCategoryFilter{})
		require.NoError(t, err)
		assert.Equal(t, want, got)
	})

	t.Run("list error", func(t *testing.T) {
		t.Parallel()
		fake := &fakeMenuCategoryRepo{listFn: func(context.Context, model.MenuCategoryFilter) ([]*model.MenuCategory, error) {
			return nil, errors.New("boom")
		}}
		svc := newTestService(t, CatalogServiceDeps{MenuCategoryRepo: fake})
		got, err := svc.ListMenuCategories(context.Background(), model.MenuCategoryFilter{})
		assert.Error(t, err)
		assert.Nil(t, got)
	})

	t.Run("update success", func(t *testing.T) {
		t.Parallel()
		fake := &fakeMenuCategoryRepo{}
		svc := newTestService(t, CatalogServiceDeps{MenuCategoryRepo: fake})
		category := &model.MenuCategory{ID: uuid.New()}
		require.NoError(t, svc.UpdateMenuCategory(context.Background(), category))
		assert.False(t, category.UpdatedAt.IsZero())
		assert.Same(t, category, fake.updated)
	})

	t.Run("update repository error", func(t *testing.T) {
		t.Parallel()
		fake := &fakeMenuCategoryRepo{updateErr: errors.New("boom")}
		svc := newTestService(t, CatalogServiceDeps{MenuCategoryRepo: fake})
		assert.Error(t, svc.UpdateMenuCategory(context.Background(), &model.MenuCategory{}))
	})

	t.Run("delete success", func(t *testing.T) {
		t.Parallel()
		fake := &fakeMenuCategoryRepo{}
		svc := newTestService(t, CatalogServiceDeps{MenuCategoryRepo: fake})
		id := uuid.New()
		require.NoError(t, svc.DeleteMenuCategory(context.Background(), id))
		assert.Equal(t, id, fake.deleted)
	})

	t.Run("delete repository error", func(t *testing.T) {
		t.Parallel()
		fake := &fakeMenuCategoryRepo{deleteErr: errors.New("boom")}
		svc := newTestService(t, CatalogServiceDeps{MenuCategoryRepo: fake})
		assert.Error(t, svc.DeleteMenuCategory(context.Background(), uuid.New()))
	})
}

// ---------------------------------------------------------------------------
// Promotion business logic
// ---------------------------------------------------------------------------

func TestCreatePromotionAppliesDefaults(t *testing.T) {
	t.Parallel()

	t.Run("without repository", func(t *testing.T) {
		t.Parallel()
		svc := newTestService(t, CatalogServiceDeps{})
		assert.Error(t, svc.CreatePromotion(context.Background(), &model.RestaurantPromotion{}))
	})

	t.Run("defaults", func(t *testing.T) {
		t.Parallel()
		fake := &fakePromotionRepo{}
		svc := newTestService(t, CatalogServiceDeps{PromotionRepo: fake})
		promo := &model.RestaurantPromotion{Name: "Diwali"}

		require.NoError(t, svc.CreatePromotion(context.Background(), promo))
		assert.NotEqual(t, uuid.Nil, promo.ID)
		assert.Equal(t, "PERCENTAGE", promo.CampaignType)
		assert.Equal(t, 1, promo.PerUserLimit)
		assert.True(t, promo.IsActive)
		assert.Same(t, promo, fake.created)
	})

	t.Run("repository error", func(t *testing.T) {
		t.Parallel()
		fake := &fakePromotionRepo{createErr: errors.New("boom")}
		svc := newTestService(t, CatalogServiceDeps{PromotionRepo: fake})
		assert.Error(t, svc.CreatePromotion(context.Background(), &model.RestaurantPromotion{}))
	})
}

func TestPromotionCRUD(t *testing.T) {
	t.Parallel()

	t.Run("get without repository", func(t *testing.T) {
		t.Parallel()
		svc := newTestService(t, CatalogServiceDeps{})
		got, err := svc.GetPromotion(context.Background(), uuid.New())
		assert.Error(t, err)
		assert.Nil(t, got)
	})

	t.Run("get success", func(t *testing.T) {
		t.Parallel()
		want := &model.RestaurantPromotion{ID: uuid.New()}
		fake := &fakePromotionRepo{getFn: func(context.Context, uuid.UUID) (*model.RestaurantPromotion, error) {
			return want, nil
		}}
		svc := newTestService(t, CatalogServiceDeps{PromotionRepo: fake})
		got, err := svc.GetPromotion(context.Background(), want.ID)
		require.NoError(t, err)
		assert.Same(t, want, got)
	})

	t.Run("get error", func(t *testing.T) {
		t.Parallel()
		fake := &fakePromotionRepo{getFn: func(context.Context, uuid.UUID) (*model.RestaurantPromotion, error) {
			return nil, errors.New("boom")
		}}
		svc := newTestService(t, CatalogServiceDeps{PromotionRepo: fake})
		got, err := svc.GetPromotion(context.Background(), uuid.New())
		assert.Error(t, err)
		assert.Nil(t, got)
	})

	t.Run("list success", func(t *testing.T) {
		t.Parallel()
		want := []*model.RestaurantPromotion{{ID: uuid.New()}}
		fake := &fakePromotionRepo{listFn: func(context.Context, uuid.UUID) ([]*model.RestaurantPromotion, error) {
			return want, nil
		}}
		svc := newTestService(t, CatalogServiceDeps{PromotionRepo: fake})
		got, err := svc.ListPromotions(context.Background(), uuid.Nil)
		require.NoError(t, err)
		assert.Equal(t, want, got)
	})

	t.Run("list error", func(t *testing.T) {
		t.Parallel()
		fake := &fakePromotionRepo{listFn: func(context.Context, uuid.UUID) ([]*model.RestaurantPromotion, error) {
			return nil, errors.New("boom")
		}}
		svc := newTestService(t, CatalogServiceDeps{PromotionRepo: fake})
		got, err := svc.ListPromotions(context.Background(), uuid.Nil)
		assert.Error(t, err)
		assert.Nil(t, got)
	})

	t.Run("update success", func(t *testing.T) {
		t.Parallel()
		fake := &fakePromotionRepo{}
		svc := newTestService(t, CatalogServiceDeps{PromotionRepo: fake})
		promo := &model.RestaurantPromotion{ID: uuid.New()}
		require.NoError(t, svc.UpdatePromotion(context.Background(), promo))
		assert.False(t, promo.UpdatedAt.IsZero())
		assert.Same(t, promo, fake.updated)
	})

	t.Run("delete success", func(t *testing.T) {
		t.Parallel()
		fake := &fakePromotionRepo{}
		svc := newTestService(t, CatalogServiceDeps{PromotionRepo: fake})
		id := uuid.New()
		require.NoError(t, svc.DeletePromotion(context.Background(), id))
		assert.Equal(t, id, fake.deleted)
	})

	t.Run("delete error", func(t *testing.T) {
		t.Parallel()
		fake := &fakePromotionRepo{deleteErr: errors.New("boom")}
		svc := newTestService(t, CatalogServiceDeps{PromotionRepo: fake})
		assert.Error(t, svc.DeletePromotion(context.Background(), uuid.New()))
	})
}

func TestIsBuyXGetY(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		promo *model.RestaurantPromotion
		want  bool
	}{
		{"nil", nil, false},
		{"missing buy", &model.RestaurantPromotion{GetQuantity: intPtr(1)}, false},
		{"missing get", &model.RestaurantPromotion{BuyQuantity: intPtr(1)}, false},
		{"zero buy", &model.RestaurantPromotion{BuyQuantity: intPtr(0), GetQuantity: intPtr(1)}, false},
		{"valid", &model.RestaurantPromotion{BuyQuantity: intPtr(1), GetQuantity: intPtr(1)}, true},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tt.want, isBuyXGetY(tt.promo))
		})
	}
}

func TestComputeBuyXGetYDiscount(t *testing.T) {
	t.Parallel()

	itemID := uuid.New()
	promo := &model.RestaurantPromotion{
		BuyQuantity:          intPtr(2),
		GetQuantity:          intPtr(1),
		GetDiscountPercent:   decimal.NewFromInt(100),
		ApplicableMenuItemID: uuidPtr(itemID),
	}

	items := []model.CartItem{
		{MenuItemID: itemID, Price: decimal.NewFromInt(100), Quantity: 5},
		{MenuItemID: uuid.New(), Price: decimal.NewFromInt(100), Quantity: 5},
	}

	got := computeBuyXGetYDiscount(promo, items)
	// 5 units => 2 cycles => 2 free units @100% of 100 = 200.
	assert.True(t, decimal.NewFromInt(200).Equal(got), "want 200, got %s", got)

	assert.True(t, decimal.Zero.Equal(computeBuyXGetYDiscount(nil, items)))
	assert.True(t, decimal.Zero.Equal(computeBuyXGetYDiscount(promo, nil)))
}

func TestCalculatePercentageDiscountAndRound(t *testing.T) {
	t.Parallel()

	got := calculatePercentageDiscount(decimal.NewFromInt(1000), decimal.NewFromInt(10))
	assert.True(t, decimal.NewFromInt(100).Equal(got))

	rounded := roundToTwoDecimals(decimal.NewFromFloat(10.126))
	assert.Equal(t, "10.13", rounded.String())
}

func TestEvaluateBestDiscount(t *testing.T) {
	t.Parallel()

	restaurantID := uuid.New()
	otherRestaurant := uuid.New()

	t.Run("without repository", func(t *testing.T) {
		t.Parallel()
		svc := newTestService(t, CatalogServiceDeps{})
		got, err := svc.EvaluateBestDiscount(context.Background(), model.PromotionEvaluateRequest{})
		assert.Error(t, err)
		assert.Nil(t, got)
	})

	t.Run("find error", func(t *testing.T) {
		t.Parallel()
		fake := &fakePromotionRepo{findFn: func(context.Context, time.Time) ([]*model.RestaurantPromotion, error) {
			return nil, errors.New("boom")
		}}
		svc := newTestService(t, CatalogServiceDeps{PromotionRepo: fake})
		got, err := svc.EvaluateBestDiscount(context.Background(), model.PromotionEvaluateRequest{})
		assert.Error(t, err)
		assert.Nil(t, got)
	})

	t.Run("no promotions", func(t *testing.T) {
		t.Parallel()
		fake := &fakePromotionRepo{}
		svc := newTestService(t, CatalogServiceDeps{PromotionRepo: fake})
		got, err := svc.EvaluateBestDiscount(context.Background(), model.PromotionEvaluateRequest{})
		require.NoError(t, err)
		require.NotNil(t, got)
		assert.Nil(t, got.CampaignID)
		assert.True(t, got.DiscountAmount.IsZero())
		assert.False(t, got.FreeDelivery)
	})

	t.Run("best percentage wins", func(t *testing.T) {
		t.Parallel()
		low := &model.RestaurantPromotion{ID: uuid.New(), DiscountPercent: decimal.NewFromInt(10)}
		high := &model.RestaurantPromotion{ID: uuid.New(), DiscountPercent: decimal.NewFromInt(20), FreeDelivery: true}
		fake := &fakePromotionRepo{findFn: func(context.Context, time.Time) ([]*model.RestaurantPromotion, error) {
			return []*model.RestaurantPromotion{low, high}, nil
		}}
		svc := newTestService(t, CatalogServiceDeps{PromotionRepo: fake})

		got, err := svc.EvaluateBestDiscount(context.Background(), model.PromotionEvaluateRequest{
			RestaurantID: restaurantID,
			Subtotal:     decimal.NewFromInt(1000),
		})
		require.NoError(t, err)
		require.NotNil(t, got.CampaignID)
		assert.Equal(t, high.ID, *got.CampaignID)
		assert.True(t, decimal.NewFromInt(200).Equal(got.DiscountAmount))
		assert.True(t, got.FreeDelivery)
	})

	t.Run("minimum order not met", func(t *testing.T) {
		t.Parallel()
		promo := &model.RestaurantPromotion{
			ID:              uuid.New(),
			DiscountPercent: decimal.NewFromInt(50),
			MinOrderAmount:  decimal.NewFromInt(500),
		}
		fake := &fakePromotionRepo{findFn: func(context.Context, time.Time) ([]*model.RestaurantPromotion, error) {
			return []*model.RestaurantPromotion{promo}, nil
		}}
		svc := newTestService(t, CatalogServiceDeps{PromotionRepo: fake})

		got, err := svc.EvaluateBestDiscount(context.Background(), model.PromotionEvaluateRequest{
			RestaurantID: restaurantID,
			Subtotal:     decimal.NewFromInt(100),
		})
		require.NoError(t, err)
		assert.Nil(t, got.CampaignID)
		assert.True(t, got.DiscountAmount.IsZero())
	})

	t.Run("restaurant mismatch", func(t *testing.T) {
		t.Parallel()
		promo := &model.RestaurantPromotion{
			ID:              uuid.New(),
			RestaurantID:    uuidPtr(otherRestaurant),
			DiscountPercent: decimal.NewFromInt(50),
		}
		fake := &fakePromotionRepo{findFn: func(context.Context, time.Time) ([]*model.RestaurantPromotion, error) {
			return []*model.RestaurantPromotion{promo}, nil
		}}
		svc := newTestService(t, CatalogServiceDeps{PromotionRepo: fake})

		got, err := svc.EvaluateBestDiscount(context.Background(), model.PromotionEvaluateRequest{
			RestaurantID: restaurantID,
			Subtotal:     decimal.NewFromInt(1000),
		})
		require.NoError(t, err)
		assert.Nil(t, got.CampaignID)
	})

	t.Run("global promotion matches any restaurant", func(t *testing.T) {
		t.Parallel()
		promo := &model.RestaurantPromotion{
			ID:              uuid.New(),
			RestaurantID:    nil,
			DiscountPercent: decimal.NewFromInt(10),
		}
		fake := &fakePromotionRepo{findFn: func(context.Context, time.Time) ([]*model.RestaurantPromotion, error) {
			return []*model.RestaurantPromotion{promo}, nil
		}}
		svc := newTestService(t, CatalogServiceDeps{PromotionRepo: fake})

		got, err := svc.EvaluateBestDiscount(context.Background(), model.PromotionEvaluateRequest{
			RestaurantID: restaurantID,
			Subtotal:     decimal.NewFromInt(1000),
		})
		require.NoError(t, err)
		require.NotNil(t, got.CampaignID)
		assert.Equal(t, promo.ID, *got.CampaignID)
	})

	t.Run("usage limit reached", func(t *testing.T) {
		t.Parallel()
		promo := &model.RestaurantPromotion{
			ID:              uuid.New(),
			DiscountPercent: decimal.NewFromInt(50),
			UsageLimit:      intPtr(5),
		}
		fake := &fakePromotionRepo{
			findFn: func(context.Context, time.Time) ([]*model.RestaurantPromotion, error) {
				return []*model.RestaurantPromotion{promo}, nil
			},
			countFn: func(context.Context, uuid.UUID) (int, error) { return 5, nil },
		}
		svc := newTestService(t, CatalogServiceDeps{PromotionRepo: fake})

		got, err := svc.EvaluateBestDiscount(context.Background(), model.PromotionEvaluateRequest{
			RestaurantID: restaurantID,
			Subtotal:     decimal.NewFromInt(1000),
		})
		require.NoError(t, err)
		assert.Nil(t, got.CampaignID)
	})

	t.Run("usage count error ignored", func(t *testing.T) {
		t.Parallel()
		promo := &model.RestaurantPromotion{
			ID:              uuid.New(),
			DiscountPercent: decimal.NewFromInt(50),
			UsageLimit:      intPtr(5),
		}
		fake := &fakePromotionRepo{
			findFn: func(context.Context, time.Time) ([]*model.RestaurantPromotion, error) {
				return []*model.RestaurantPromotion{promo}, nil
			},
			countFn: func(context.Context, uuid.UUID) (int, error) { return 0, errors.New("boom") },
		}
		svc := newTestService(t, CatalogServiceDeps{PromotionRepo: fake})

		got, err := svc.EvaluateBestDiscount(context.Background(), model.PromotionEvaluateRequest{
			RestaurantID: restaurantID,
			Subtotal:     decimal.NewFromInt(1000),
		})
		require.NoError(t, err)
		require.NotNil(t, got.CampaignID)
	})

	t.Run("per user limit reached", func(t *testing.T) {
		t.Parallel()
		promo := &model.RestaurantPromotion{
			ID:              uuid.New(),
			DiscountPercent: decimal.NewFromInt(50),
			PerUserLimit:    1,
		}
		fake := &fakePromotionRepo{
			findFn: func(context.Context, time.Time) ([]*model.RestaurantPromotion, error) {
				return []*model.RestaurantPromotion{promo}, nil
			},
			countUserFn: func(context.Context, uuid.UUID, uuid.UUID) (int, error) { return 1, nil },
		}
		svc := newTestService(t, CatalogServiceDeps{PromotionRepo: fake})

		customerID := uuid.New()
		got, err := svc.EvaluateBestDiscount(context.Background(), model.PromotionEvaluateRequest{
			RestaurantID: restaurantID,
			Subtotal:     decimal.NewFromInt(1000),
			CustomerID:   &customerID,
		})
		require.NoError(t, err)
		assert.Nil(t, got.CampaignID)
	})

	t.Run("per user limit defaults to one", func(t *testing.T) {
		t.Parallel()
		promo := &model.RestaurantPromotion{
			ID:              uuid.New(),
			DiscountPercent: decimal.NewFromInt(50),
			PerUserLimit:    0,
		}
		fake := &fakePromotionRepo{
			findFn: func(context.Context, time.Time) ([]*model.RestaurantPromotion, error) {
				return []*model.RestaurantPromotion{promo}, nil
			},
			countUserFn: func(context.Context, uuid.UUID, uuid.UUID) (int, error) { return 1, nil },
		}
		svc := newTestService(t, CatalogServiceDeps{PromotionRepo: fake})

		customerID := uuid.New()
		got, err := svc.EvaluateBestDiscount(context.Background(), model.PromotionEvaluateRequest{
			RestaurantID: restaurantID,
			Subtotal:     decimal.NewFromInt(1000),
			CustomerID:   &customerID,
		})
		require.NoError(t, err)
		assert.Nil(t, got.CampaignID)
	})

	t.Run("per user count error ignored", func(t *testing.T) {
		t.Parallel()
		promo := &model.RestaurantPromotion{
			ID:              uuid.New(),
			DiscountPercent: decimal.NewFromInt(50),
		}
		fake := &fakePromotionRepo{
			findFn: func(context.Context, time.Time) ([]*model.RestaurantPromotion, error) {
				return []*model.RestaurantPromotion{promo}, nil
			},
			countUserFn: func(context.Context, uuid.UUID, uuid.UUID) (int, error) { return 0, errors.New("boom") },
		}
		svc := newTestService(t, CatalogServiceDeps{PromotionRepo: fake})

		customerID := uuid.New()
		got, err := svc.EvaluateBestDiscount(context.Background(), model.PromotionEvaluateRequest{
			RestaurantID: restaurantID,
			Subtotal:     decimal.NewFromInt(1000),
			CustomerID:   &customerID,
		})
		require.NoError(t, err)
		require.NotNil(t, got.CampaignID)
	})

	t.Run("flat discount", func(t *testing.T) {
		t.Parallel()
		promo := &model.RestaurantPromotion{
			ID:                 uuid.New(),
			FlatDiscountAmount: decimal.NewFromInt(75),
		}
		fake := &fakePromotionRepo{findFn: func(context.Context, time.Time) ([]*model.RestaurantPromotion, error) {
			return []*model.RestaurantPromotion{promo}, nil
		}}
		svc := newTestService(t, CatalogServiceDeps{PromotionRepo: fake})

		got, err := svc.EvaluateBestDiscount(context.Background(), model.PromotionEvaluateRequest{
			RestaurantID: restaurantID,
			Subtotal:     decimal.NewFromInt(500),
		})
		require.NoError(t, err)
		require.NotNil(t, got.CampaignID)
		assert.True(t, decimal.NewFromInt(75).Equal(got.DiscountAmount))
	})
}

// ---------------------------------------------------------------------------
// Autocomplete business logic
// ---------------------------------------------------------------------------

func TestTrieInsert(t *testing.T) {
	t.Parallel()

	root := &trieNode{children: make(map[rune]*trieNode)}
	assert.False(t, trieInsert(root, ""))
	assert.False(t, trieInsert(root, "   "))
	assert.True(t, trieInsert(root, "Naan"))
	assert.True(t, trieInsert(root, "paneer"))
}

func TestTrieWalk(t *testing.T) {
	t.Parallel()

	root := &trieNode{children: make(map[rune]*trieNode)}
	trieInsert(root, "paneer")

	assert.Nil(t, trieWalk(root, ""))
	assert.NotNil(t, trieWalk(root, "PAN"))
	assert.Nil(t, trieWalk(root, "missing"))
}

func TestTrieCollect(t *testing.T) {
	t.Parallel()

	root := &trieNode{children: make(map[rune]*trieNode)}
	trieInsert(root, "naan")
	trieInsert(root, "paneer")

	var out []string
	trieCollect(nil, nil, &out, 10)
	assert.Empty(t, out)

	out = nil
	trieCollect(root, nil, &out, 10)
	assert.ElementsMatch(t, []string{"naan", "paneer"}, out)

	out = nil
	trieCollect(root, nil, &out, 0)
	assert.Empty(t, out)
}

func TestSuggest(t *testing.T) {
	t.Parallel()

	newSvc := func(t *testing.T) *CatalogService {
		t.Helper()
		svc := newTestService(t, CatalogServiceDeps{})
		for _, name := range []string{"Paneer Tikka", "paneer", "Naan", "Chicken Tikka"} {
			trieInsert(svc.autocomplete.root, name)
		}
		svc.autocomplete.loaded = true
		return svc
	}

	t.Run("prefix matches", func(t *testing.T) {
		t.Parallel()
		svc := newSvc(t)
		got, err := svc.Suggest(context.Background(), "pan", 10)
		require.NoError(t, err)
		require.NotEmpty(t, got)
		assert.Equal(t, "paneer", got[0].Text)
	})

	t.Run("empty prefix yields no matches", func(t *testing.T) {
		t.Parallel()
		svc := newSvc(t)
		got, err := svc.Suggest(context.Background(), "", 10)
		require.NoError(t, err)
		assert.Empty(t, got)
	})

	t.Run("limit clamps to one", func(t *testing.T) {
		t.Parallel()
		svc := newSvc(t)
		got, err := svc.Suggest(context.Background(), "pan", 0)
		require.NoError(t, err)
		assert.Len(t, got, 1)
	})

	t.Run("limit clamps to fifty", func(t *testing.T) {
		t.Parallel()
		svc := newSvc(t)
		got, err := svc.Suggest(context.Background(), "pan", 1000)
		require.NoError(t, err)
		assert.LessOrEqual(t, len(got), 50)
	})
}

func TestRefreshAutocompleteWithoutRepository(t *testing.T) {
	t.Parallel()

	svc := &CatalogService{}
	assert.Error(t, svc.RefreshAutocomplete(context.Background()))
}

// ---------------------------------------------------------------------------
// Feed scoring
// ---------------------------------------------------------------------------

func TestScoreFeedItemBounds(t *testing.T) {
	t.Parallel()

	closed := scoreFeedItem(&model.FeedItem{Rating: decimal.NewFromInt(5)})
	open := scoreFeedItem(&model.FeedItem{Rating: decimal.NewFromInt(5), IsOpen: true})
	assert.Greater(t, open, closed)
}

// ---------------------------------------------------------------------------
// Menu version business logic
// ---------------------------------------------------------------------------

func TestSnapshotMenuVersion(t *testing.T) {
	t.Parallel()

	restaurantID := uuid.New()

	t.Run("without repository", func(t *testing.T) {
		t.Parallel()
		svc := newTestService(t, CatalogServiceDeps{})
		got, err := svc.SnapshotMenuVersion(context.Background(), restaurantID, "", nil)
		assert.Error(t, err)
		assert.Nil(t, got)
	})

	t.Run("increments latest version", func(t *testing.T) {
		t.Parallel()
		fake := &fakeMenuVersionRepo{
			latestFn: func(context.Context, uuid.UUID) (*model.MenuVersion, error) {
				return &model.MenuVersion{Version: 3}, nil
			},
			createErr: errors.New("stop before publish"),
		}
		svc := newTestService(t, CatalogServiceDeps{MenuVersionRepo: fake})

		_, err := svc.SnapshotMenuVersion(context.Background(), restaurantID, "  lunch  ", map[string]interface{}{"menu": "value"})
		require.Error(t, err)
		require.NotNil(t, fake.created)
		assert.Equal(t, 4, fake.created.Version)
		assert.Equal(t, model.MenuVersionStatusDraft, fake.created.Status)
		assert.Equal(t, "lunch", fake.created.Label)
		assert.JSONEq(t, `{"menu":"value"}`, fake.created.SnapshotJSON)
	})

	t.Run("latest lookup error starts at one", func(t *testing.T) {
		t.Parallel()
		fake := &fakeMenuVersionRepo{
			latestFn: func(context.Context, uuid.UUID) (*model.MenuVersion, error) {
				return nil, errors.New("boom")
			},
			createErr: errors.New("stop before publish"),
		}
		svc := newTestService(t, CatalogServiceDeps{MenuVersionRepo: fake})

		_, err := svc.SnapshotMenuVersion(context.Background(), restaurantID, "", nil)
		require.Error(t, err)
		require.NotNil(t, fake.created)
		assert.Equal(t, 1, fake.created.Version)
		assert.Equal(t, "{}", fake.created.SnapshotJSON)
	})

	t.Run("nil snapshot encodes empty object", func(t *testing.T) {
		t.Parallel()
		fake := &fakeMenuVersionRepo{createErr: errors.New("stop before publish")}
		svc := newTestService(t, CatalogServiceDeps{MenuVersionRepo: fake})

		_, err := svc.SnapshotMenuVersion(context.Background(), restaurantID, "", nil)
		require.Error(t, err)
		require.NotNil(t, fake.created)
		assert.Equal(t, "{}", fake.created.SnapshotJSON)
	})

	t.Run("unserializable snapshot", func(t *testing.T) {
		t.Parallel()
		fake := &fakeMenuVersionRepo{}
		svc := newTestService(t, CatalogServiceDeps{MenuVersionRepo: fake})

		_, err := svc.SnapshotMenuVersion(context.Background(), restaurantID, "", map[string]interface{}{"bad": make(chan int)})
		assert.Error(t, err)
		assert.Nil(t, fake.created)
	})
}

func TestGetMenuVersion(t *testing.T) {
	t.Parallel()

	t.Run("without repository", func(t *testing.T) {
		t.Parallel()
		svc := newTestService(t, CatalogServiceDeps{})
		got, err := svc.GetMenuVersion(context.Background(), uuid.New())
		assert.Error(t, err)
		assert.Nil(t, got)
	})

	t.Run("success", func(t *testing.T) {
		t.Parallel()
		want := &model.MenuVersion{ID: uuid.New()}
		fake := &fakeMenuVersionRepo{getFn: func(context.Context, uuid.UUID) (*model.MenuVersion, error) {
			return want, nil
		}}
		svc := newTestService(t, CatalogServiceDeps{MenuVersionRepo: fake})
		got, err := svc.GetMenuVersion(context.Background(), want.ID)
		require.NoError(t, err)
		assert.Same(t, want, got)
	})
}

func TestGetMenuVersionHistory(t *testing.T) {
	t.Parallel()

	t.Run("without repository", func(t *testing.T) {
		t.Parallel()
		svc := newTestService(t, CatalogServiceDeps{})
		got, err := svc.GetMenuVersionHistory(context.Background(), uuid.New())
		assert.Error(t, err)
		assert.Nil(t, got)
	})

	t.Run("success", func(t *testing.T) {
		t.Parallel()
		want := []*model.MenuVersion{{ID: uuid.New()}}
		fake := &fakeMenuVersionRepo{listFn: func(context.Context, uuid.UUID) ([]*model.MenuVersion, error) {
			return want, nil
		}}
		svc := newTestService(t, CatalogServiceDeps{MenuVersionRepo: fake})
		got, err := svc.GetMenuVersionHistory(context.Background(), uuid.New())
		require.NoError(t, err)
		assert.Equal(t, want, got)
	})
}

func TestPublishMenuVersion(t *testing.T) {
	t.Parallel()

	t.Run("without repository", func(t *testing.T) {
		t.Parallel()
		svc := newTestService(t, CatalogServiceDeps{})
		got, err := svc.PublishMenuVersion(context.Background(), uuid.New())
		assert.Error(t, err)
		assert.Nil(t, got)
	})

	t.Run("get error", func(t *testing.T) {
		t.Parallel()
		fake := &fakeMenuVersionRepo{getFn: func(context.Context, uuid.UUID) (*model.MenuVersion, error) {
			return nil, errors.New("boom")
		}}
		svc := newTestService(t, CatalogServiceDeps{MenuVersionRepo: fake})
		got, err := svc.PublishMenuVersion(context.Background(), uuid.New())
		assert.Error(t, err)
		assert.Nil(t, got)
	})

	t.Run("not found", func(t *testing.T) {
		t.Parallel()
		fake := &fakeMenuVersionRepo{}
		svc := newTestService(t, CatalogServiceDeps{MenuVersionRepo: fake})
		got, err := svc.PublishMenuVersion(context.Background(), uuid.New())
		assert.Error(t, err)
		assert.Nil(t, got)
	})

	t.Run("already published", func(t *testing.T) {
		t.Parallel()
		fake := &fakeMenuVersionRepo{getFn: func(context.Context, uuid.UUID) (*model.MenuVersion, error) {
			return &model.MenuVersion{ID: uuid.New(), Version: 2, Status: model.MenuVersionStatusPublished}, nil
		}}
		svc := newTestService(t, CatalogServiceDeps{MenuVersionRepo: fake})
		got, err := svc.PublishMenuVersion(context.Background(), uuid.New())
		assert.Error(t, err)
		assert.Nil(t, got)
	})

	t.Run("update error", func(t *testing.T) {
		t.Parallel()
		fake := &fakeMenuVersionRepo{
			getFn: func(context.Context, uuid.UUID) (*model.MenuVersion, error) {
				return &model.MenuVersion{ID: uuid.New(), Version: 1, Status: model.MenuVersionStatusDraft}, nil
			},
			updateErr: errors.New("boom"),
		}
		svc := newTestService(t, CatalogServiceDeps{MenuVersionRepo: fake})
		got, err := svc.PublishMenuVersion(context.Background(), uuid.New())
		assert.Error(t, err)
		assert.Nil(t, got)
	})
}

func TestPreviewMenuVersion(t *testing.T) {
	t.Parallel()

	t.Run("without repository", func(t *testing.T) {
		t.Parallel()
		svc := newTestService(t, CatalogServiceDeps{})
		got, err := svc.PreviewMenuVersion(context.Background(), uuid.New())
		assert.Error(t, err)
		assert.Nil(t, got)
	})

	t.Run("not found", func(t *testing.T) {
		t.Parallel()
		fake := &fakeMenuVersionRepo{}
		svc := newTestService(t, CatalogServiceDeps{MenuVersionRepo: fake})
		got, err := svc.PreviewMenuVersion(context.Background(), uuid.New())
		assert.Error(t, err)
		assert.Nil(t, got)
	})

	t.Run("invalid snapshot json", func(t *testing.T) {
		t.Parallel()
		fake := &fakeMenuVersionRepo{getFn: func(context.Context, uuid.UUID) (*model.MenuVersion, error) {
			return &model.MenuVersion{ID: uuid.New(), SnapshotJSON: "{not-json"}, nil
		}}
		svc := newTestService(t, CatalogServiceDeps{MenuVersionRepo: fake})
		got, err := svc.PreviewMenuVersion(context.Background(), uuid.New())
		assert.Error(t, err)
		assert.Nil(t, got)
	})

	t.Run("valid snapshot", func(t *testing.T) {
		t.Parallel()
		fake := &fakeMenuVersionRepo{getFn: func(context.Context, uuid.UUID) (*model.MenuVersion, error) {
			return &model.MenuVersion{ID: uuid.New(), SnapshotJSON: `{"sections":["starters"]}`}, nil
		}}
		svc := newTestService(t, CatalogServiceDeps{MenuVersionRepo: fake})
		got, err := svc.PreviewMenuVersion(context.Background(), uuid.New())
		require.NoError(t, err)
		require.NotNil(t, got)
		assert.Contains(t, got, "sections")
	})
}

// ---------------------------------------------------------------------------
// Inventory reservation business logic
// ---------------------------------------------------------------------------

func TestReserveStockItems(t *testing.T) {
	t.Parallel()

	menuItemID := uuid.New()

	t.Run("without repository", func(t *testing.T) {
		t.Parallel()
		svc := newTestService(t, CatalogServiceDeps{})
		err := svc.ReserveStockItems(context.Background(), []model.StockReservationItem{{MenuItemID: menuItemID, Quantity: 1}}, time.Minute)
		assert.Error(t, err)
	})

	t.Run("empty items", func(t *testing.T) {
		t.Parallel()
		fake := &fakeReservationRepo{}
		svc := newTestService(t, CatalogServiceDeps{ReservationRepo: fake})
		err := svc.ReserveStockItems(context.Background(), nil, time.Minute)
		assert.Error(t, err)
		assert.Nil(t, fake.created)
	})

	t.Run("non positive quantity", func(t *testing.T) {
		t.Parallel()
		fake := &fakeReservationRepo{}
		svc := newTestService(t, CatalogServiceDeps{ReservationRepo: fake})
		err := svc.ReserveStockItems(context.Background(), []model.StockReservationItem{{MenuItemID: menuItemID, Quantity: 0}}, time.Minute)
		assert.Error(t, err)
		assert.Nil(t, fake.created)
	})

	t.Run("inventory failure aborts", func(t *testing.T) {
		t.Parallel()
		fake := &fakeReservationRepo{}
		svc := newTestService(t, CatalogServiceDeps{ReservationRepo: fake})
		err := svc.ReserveStockItems(context.Background(), []model.StockReservationItem{{MenuItemID: menuItemID, Quantity: 2}}, time.Minute)
		assert.Error(t, err)
		assert.Nil(t, fake.created)
	})
}

func TestReleaseStockItems(t *testing.T) {
	t.Parallel()

	menuItemID := uuid.New()

	t.Run("without repository", func(t *testing.T) {
		t.Parallel()
		svc := newTestService(t, CatalogServiceDeps{})
		err := svc.ReleaseStockItems(context.Background(), []model.StockReservationItem{{MenuItemID: menuItemID, Quantity: 1}})
		assert.Error(t, err)
	})

	t.Run("non positive quantity", func(t *testing.T) {
		t.Parallel()
		fake := &fakeReservationRepo{}
		svc := newTestService(t, CatalogServiceDeps{ReservationRepo: fake})
		err := svc.ReleaseStockItems(context.Background(), []model.StockReservationItem{{MenuItemID: menuItemID, Quantity: -1}})
		assert.Error(t, err)
	})

	t.Run("release failure", func(t *testing.T) {
		t.Parallel()
		fake := &fakeReservationRepo{}
		svc := newTestService(t, CatalogServiceDeps{ReservationRepo: fake})
		err := svc.ReleaseStockItems(context.Background(), []model.StockReservationItem{{MenuItemID: menuItemID, Quantity: 2}})
		assert.Error(t, err)
	})
}

func TestExpireReservations(t *testing.T) {
	t.Parallel()

	t.Run("without repository", func(t *testing.T) {
		t.Parallel()
		svc := newTestService(t, CatalogServiceDeps{})
		count, err := svc.ExpireReservations(context.Background())
		assert.Error(t, err)
		assert.Zero(t, count)
	})

	t.Run("list error", func(t *testing.T) {
		t.Parallel()
		fake := &fakeReservationRepo{expiredFn: func(context.Context, time.Time) ([]*model.InventoryReservation, error) {
			return nil, errors.New("boom")
		}}
		svc := newTestService(t, CatalogServiceDeps{ReservationRepo: fake})
		count, err := svc.ExpireReservations(context.Background())
		assert.Error(t, err)
		assert.Zero(t, count)
	})

	t.Run("nothing expired", func(t *testing.T) {
		t.Parallel()
		fake := &fakeReservationRepo{}
		svc := newTestService(t, CatalogServiceDeps{ReservationRepo: fake})
		count, err := svc.ExpireReservations(context.Background())
		require.NoError(t, err)
		assert.Zero(t, count)
	})

	t.Run("release failure is logged and skipped", func(t *testing.T) {
		t.Parallel()
		fake := &fakeReservationRepo{expiredFn: func(context.Context, time.Time) ([]*model.InventoryReservation, error) {
			return []*model.InventoryReservation{{ID: uuid.New(), MenuItemID: uuid.New(), Quantity: 2}}, nil
		}}
		svc := newTestService(t, CatalogServiceDeps{ReservationRepo: fake})
		count, err := svc.ExpireReservations(context.Background())
		require.NoError(t, err)
		assert.Zero(t, count)
		assert.Empty(t, fake.expired)
	})
}

func TestGetActiveReservations(t *testing.T) {
	t.Parallel()

	t.Run("without repository", func(t *testing.T) {
		t.Parallel()
		svc := newTestService(t, CatalogServiceDeps{})
		got, err := svc.GetActiveReservations(context.Background(), uuid.New())
		assert.Error(t, err)
		assert.Nil(t, got)
	})

	t.Run("success", func(t *testing.T) {
		t.Parallel()
		want := []*model.InventoryReservation{{ID: uuid.New()}}
		fake := &fakeReservationRepo{activeFn: func(context.Context, uuid.UUID) ([]*model.InventoryReservation, error) {
			return want, nil
		}}
		svc := newTestService(t, CatalogServiceDeps{ReservationRepo: fake})
		got, err := svc.GetActiveReservations(context.Background(), uuid.New())
		require.NoError(t, err)
		assert.Equal(t, want, got)
	})
}

func TestCompensateReservations(t *testing.T) {
	t.Parallel()

	held := []reservationHold{{reservationID: uuid.New(), menuItemID: uuid.New(), quantity: 2}}

	t.Run("mark released failure is logged", func(t *testing.T) {
		t.Parallel()
		fake := &fakeReservationRepo{releaseErr: errors.New("boom")}
		svc := newTestService(t, CatalogServiceDeps{ReservationRepo: fake})
		svc.compensateReservations(context.Background(), held)
		assert.Len(t, fake.released, 1)
	})

	t.Run("mark released succeeds", func(t *testing.T) {
		t.Parallel()
		fake := &fakeReservationRepo{}
		svc := newTestService(t, CatalogServiceDeps{ReservationRepo: fake})
		svc.compensateReservations(context.Background(), held)
		assert.Len(t, fake.released, 1)
	})
}

// ---------------------------------------------------------------------------
// Experiment business logic
// ---------------------------------------------------------------------------

func TestRecordExperimentExposure(t *testing.T) {
	t.Parallel()

	t.Run("without repository", func(t *testing.T) {
		t.Parallel()
		svc := newTestService(t, CatalogServiceDeps{})
		err := svc.RecordExperimentExposure(context.Background(), &model.RestaurantExperiment{Variant: "A", Bucket: 10})
		assert.Error(t, err)
	})

	t.Run("empty variant", func(t *testing.T) {
		t.Parallel()
		fake := &fakeExperimentRepo{}
		svc := newTestService(t, CatalogServiceDeps{ExperimentRepo: fake})
		err := svc.RecordExperimentExposure(context.Background(), &model.RestaurantExperiment{Bucket: 10})
		assert.Error(t, err)
		assert.Nil(t, fake.recorded)
	})

	t.Run("bucket too low", func(t *testing.T) {
		t.Parallel()
		fake := &fakeExperimentRepo{}
		svc := newTestService(t, CatalogServiceDeps{ExperimentRepo: fake})
		err := svc.RecordExperimentExposure(context.Background(), &model.RestaurantExperiment{Variant: "A", Bucket: -1})
		assert.Error(t, err)
		assert.Nil(t, fake.recorded)
	})

	t.Run("bucket too high", func(t *testing.T) {
		t.Parallel()
		fake := &fakeExperimentRepo{}
		svc := newTestService(t, CatalogServiceDeps{ExperimentRepo: fake})
		err := svc.RecordExperimentExposure(context.Background(), &model.RestaurantExperiment{Variant: "A", Bucket: 100})
		assert.Error(t, err)
		assert.Nil(t, fake.recorded)
	})

	t.Run("success", func(t *testing.T) {
		t.Parallel()
		fake := &fakeExperimentRepo{}
		svc := newTestService(t, CatalogServiceDeps{ExperimentRepo: fake})
		exposure := &model.RestaurantExperiment{ExperimentKey: "checkout", Variant: "B", Bucket: 50}

		require.NoError(t, svc.RecordExperimentExposure(context.Background(), exposure))
		assert.NotEqual(t, uuid.Nil, exposure.ID)
		assert.False(t, exposure.ExposedAt.IsZero())
		assert.Same(t, exposure, fake.recorded)
	})

	t.Run("repository error", func(t *testing.T) {
		t.Parallel()
		fake := &fakeExperimentRepo{recordErr: errors.New("boom")}
		svc := newTestService(t, CatalogServiceDeps{ExperimentRepo: fake})
		err := svc.RecordExperimentExposure(context.Background(), &model.RestaurantExperiment{Variant: "A", Bucket: 10})
		assert.Error(t, err)
	})
}

func TestGetExperimentExposure(t *testing.T) {
	t.Parallel()

	t.Run("without repository", func(t *testing.T) {
		t.Parallel()
		svc := newTestService(t, CatalogServiceDeps{})
		got, err := svc.GetExperimentExposure(context.Background(), "checkout", uuid.New())
		assert.Error(t, err)
		assert.Nil(t, got)
	})

	t.Run("success", func(t *testing.T) {
		t.Parallel()
		want := &model.RestaurantExperiment{ID: uuid.New()}
		fake := &fakeExperimentRepo{getFn: func(context.Context, string, uuid.UUID) (*model.RestaurantExperiment, error) {
			return want, nil
		}}
		svc := newTestService(t, CatalogServiceDeps{ExperimentRepo: fake})
		got, err := svc.GetExperimentExposure(context.Background(), "checkout", uuid.New())
		require.NoError(t, err)
		assert.Same(t, want, got)
	})

	t.Run("error", func(t *testing.T) {
		t.Parallel()
		fake := &fakeExperimentRepo{getFn: func(context.Context, string, uuid.UUID) (*model.RestaurantExperiment, error) {
			return nil, errors.New("boom")
		}}
		svc := newTestService(t, CatalogServiceDeps{ExperimentRepo: fake})
		got, err := svc.GetExperimentExposure(context.Background(), "checkout", uuid.New())
		assert.Error(t, err)
		assert.Nil(t, got)
	})
}

// ---------------------------------------------------------------------------
// Snapshot encoding helpers
// ---------------------------------------------------------------------------

func TestEncodeSnapshot(t *testing.T) {
	t.Parallel()

	encoded, err := encodeSnapshot(map[string]interface{}{"a": float64(1)})
	require.NoError(t, err)
	assert.JSONEq(t, `{"a":1}`, encoded)

	_, err = encodeSnapshot(map[string]interface{}{"bad": make(chan int)})
	assert.Error(t, err)
}

func TestDecodeSnapshot(t *testing.T) {
	t.Parallel()

	t.Run("empty string", func(t *testing.T) {
		t.Parallel()
		got, err := decodeSnapshot("")
		require.NoError(t, err)
		assert.Empty(t, got)
	})

	t.Run("valid", func(t *testing.T) {
		t.Parallel()
		got, err := decodeSnapshot(`{"a":1}`)
		require.NoError(t, err)
		assert.Equal(t, float64(1), got["a"])
	})

	t.Run("invalid", func(t *testing.T) {
		t.Parallel()
		got, err := decodeSnapshot("{")
		assert.Error(t, err)
		assert.Nil(t, got)
	})
}
