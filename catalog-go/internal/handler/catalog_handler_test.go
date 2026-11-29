package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/bhukkad/catalog-go/internal/model"
	"github.com/bhukkad/catalog-go/internal/repository"
	"github.com/bhukkad/catalog-go/internal/service"
	"github.com/bhukkad/platform-go/v2/auth"
	"github.com/bhukkad/platform-go/v2/database"
	"github.com/bhukkad/platform-go/v2/observability/logging"
	"github.com/bhukkad/platform-go/v2/observability/metrics"
	"github.com/bhukkad/platform-go/v2/observability/tracing"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMain(m *testing.M) {
	gin.SetMode(gin.TestMode)
	os.Exit(m.Run())
}

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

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
		FilePath: filepath.Join(t.TempDir(), "handler-test.log"),
	})
}

func newTestHandler(t *testing.T, deps service.CatalogServiceDeps) *CatalogHandler {
	t.Helper()

	db := newFailingDB(t)
	svc := service.NewCatalogServiceExtended(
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

	tracer, err := tracing.New(tracing.Config{Enabled: false})
	require.NoError(t, err)

	authSvc := auth.NewAuthService(auth.DefaultAuthConfig(), noopUserStore{}, noopTokenStore{}, nil)

	return NewCatalogHandler(svc, authSvc, metrics.New(metrics.Config{Enabled: true, Namespace: "catalog_test"}), tracer)
}

type noopUserStore struct{}

func (noopUserStore) CreateUser(context.Context, *auth.User) error { return nil }
func (noopUserStore) GetUserByID(context.Context, string) (*auth.User, error) {
	return nil, nil
}
func (noopUserStore) GetUserByEmail(context.Context, string) (*auth.User, error) {
	return nil, nil
}
func (noopUserStore) GetUserByPhone(context.Context, string) (*auth.User, error) {
	return nil, nil
}
func (noopUserStore) UpdateUser(context.Context, *auth.User) error { return nil }
func (noopUserStore) DeleteUser(context.Context, string) error     { return nil }
func (noopUserStore) ListUsers(context.Context, auth.UserFilter) ([]*auth.User, int64, error) {
	return nil, 0, nil
}

type noopTokenStore struct{}

func (noopTokenStore) StoreRefreshToken(context.Context, string, string, string, time.Duration) error {
	return nil
}
func (noopTokenStore) GetRefreshToken(context.Context, string) (*auth.RefreshToken, error) {
	return nil, nil
}
func (noopTokenStore) RevokeRefreshToken(context.Context, string) error { return nil }
func (noopTokenStore) RevokeUserTokens(context.Context, string) error   { return nil }
func (noopTokenStore) IsTokenRevoked(context.Context, string) (bool, error) {
	return false, nil
}
func (noopTokenStore) StoreAccessToken(context.Context, string, *auth.Claims, time.Duration) error {
	return nil
}
func (noopTokenStore) GetAccessToken(context.Context, string) (*auth.Claims, error) {
	return nil, nil
}

func TestRegisterRoutes(t *testing.T) {
	t.Parallel()

	h := newTestHandler(t, service.CatalogServiceDeps{})

	router := gin.New()
	h.RegisterRoutes(router.Group("/api/v1"))

	registered := make(map[string]bool)
	for _, route := range router.Routes() {
		registered[route.Method+" "+route.Path] = true
	}

	for _, want := range []string{
		"GET /api/v1/restaurants",
		"GET /api/v1/restaurants/:id",
		"GET /api/v1/restaurants/:id/menu",
		"POST /api/v1/admin/restaurants",
		"PUT /api/v1/admin/restaurants/:id",
		"DELETE /api/v1/admin/restaurants/:id",
		"POST /api/v1/categories",
		"GET /api/v1/categories/restaurant/:restaurant_id",
		"POST /api/v1/menu-items",
		"PUT /api/v1/menu-items/:id",
		"DELETE /api/v1/menu-items/:id",
		"GET /api/v1/inventory/:menu_item_id",
		"PUT /api/v1/inventory/:menu_item_id",
		"POST /api/v1/inventory/:menu_item_id/reserve",
		"POST /api/v1/inventory/:menu_item_id/release",
		"GET /api/v1/search/autocomplete",
		"GET /api/v1/feed",
		"POST /api/v1/menu-categories",
		"GET /api/v1/menu-categories",
		"PUT /api/v1/menu-categories/:id",
		"DELETE /api/v1/menu-categories/:id",
		"POST /api/v1/promotions",
		"GET /api/v1/promotions",
		"GET /api/v1/promotions/:id",
		"PUT /api/v1/promotions/:id",
		"DELETE /api/v1/promotions/:id",
		"POST /api/v1/promotion-evaluation",
		"POST /api/v1/menu-versions",
		"GET /api/v1/menu-versions",
		"GET /api/v1/menu-versions/:id",
		"POST /api/v1/menu-versions/:id/publish",
		"GET /api/v1/menu-versions/:id/preview",
		"GET /api/v1/stock-reservations/enabled",
		"GET /api/v1/stock-reservations/active/:menu_item_id",
		"POST /api/v1/stock-reservations/reserve",
		"POST /api/v1/stock-reservations/release",
		"POST /api/v1/stock-reservations/expire",
		// Review endpoints
		"POST /api/v1/reviews",
		"GET /api/v1/reviews/my-reviews",
		"DELETE /api/v1/reviews/:review_id",
		"PUT /api/v1/admin/reviews/:review_id/moderate",
		"GET /api/v1/reviews/restaurant/:restaurant_id",
		// Search endpoints
		"GET /api/v1/search",
		"GET /api/v1/search/suggest",
		// Promo banner endpoints
		"GET /api/v1/promo-banners",
		"POST /api/v1/admin/promo-banners",
		"GET /api/v1/admin/promo-banners",
		"GET /api/v1/admin/promo-banners/:id",
		"PUT /api/v1/admin/promo-banners/:id",
		"DELETE /api/v1/admin/promo-banners/:id",
	} {
		assert.True(t, registered[want], "missing route %s", want)
	}
}

func newContext(method, target, body string, params gin.Params) (*gin.Context, *httptest.ResponseRecorder) {
	recorder := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(recorder)

	var reader *strings.Reader
	if body != "" {
		reader = strings.NewReader(body)
	}
	if reader != nil {
		c.Request = httptest.NewRequest(method, target, reader)
		c.Request.Header.Set("Content-Type", "application/json")
	} else {
		c.Request = httptest.NewRequest(method, target, nil)
	}
	c.Params = params
	return c, recorder
}

func decodeBody(t *testing.T, recorder *httptest.ResponseRecorder) map[string]interface{} {
	t.Helper()
	var payload map[string]interface{}
	require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &payload), "body: %s", recorder.Body.String())
	return payload
}

func param(key, value string) gin.Params {
	return gin.Params{{Key: key, Value: value}}
}

// ---------------------------------------------------------------------------
// Fakes for the extended repositories
// ---------------------------------------------------------------------------

type fakeMenuCategoryRepo struct {
	getFn  func(context.Context, uuid.UUID) (*model.MenuCategory, error)
	listFn func(context.Context, model.MenuCategoryFilter) ([]*model.MenuCategory, error)
}

func (f *fakeMenuCategoryRepo) CreateMenuCategory(context.Context, *model.MenuCategory) error {
	return nil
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
func (f *fakeMenuCategoryRepo) UpdateMenuCategory(context.Context, *model.MenuCategory) error {
	return nil
}
func (f *fakeMenuCategoryRepo) DeleteMenuCategory(context.Context, uuid.UUID) error { return nil }

type fakePromotionRepo struct {
	getFn  func(context.Context, uuid.UUID) (*model.RestaurantPromotion, error)
	findFn func(context.Context, time.Time) ([]*model.RestaurantPromotion, error)
	listFn func(context.Context, uuid.UUID) ([]*model.RestaurantPromotion, error)
}

func (f *fakePromotionRepo) CreatePromotion(context.Context, *model.RestaurantPromotion) error {
	return nil
}
func (f *fakePromotionRepo) UpdatePromotion(context.Context, *model.RestaurantPromotion) error {
	return nil
}
func (f *fakePromotionRepo) DeletePromotion(context.Context, uuid.UUID) error { return nil }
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
func (f *fakePromotionRepo) CountUsageByCampaign(context.Context, uuid.UUID) (int, error) {
	return 0, nil
}
func (f *fakePromotionRepo) CountUsageByCampaignAndUser(context.Context, uuid.UUID, uuid.UUID) (int, error) {
	return 0, nil
}

type fakeMenuVersionRepo struct {
	getFn     func(context.Context, uuid.UUID) (*model.MenuVersion, error)
	latestFn  func(context.Context, uuid.UUID) (*model.MenuVersion, error)
	createErr error
	updateErr error
}

func (f *fakeMenuVersionRepo) CreateMenuVersion(context.Context, *model.MenuVersion) error {
	return f.createErr
}
func (f *fakeMenuVersionRepo) GetMenuVersionByID(ctx context.Context, id uuid.UUID) (*model.MenuVersion, error) {
	if f.getFn != nil {
		return f.getFn(ctx, id)
	}
	return nil, nil
}
func (f *fakeMenuVersionRepo) ListMenuVersionsByRestaurant(context.Context, uuid.UUID) ([]*model.MenuVersion, error) {
	return nil, nil
}
func (f *fakeMenuVersionRepo) GetLatestMenuVersion(ctx context.Context, restaurantID uuid.UUID) (*model.MenuVersion, error) {
	if f.latestFn != nil {
		return f.latestFn(ctx, restaurantID)
	}
	return nil, nil
}
func (f *fakeMenuVersionRepo) UpdateMenuVersion(context.Context, *model.MenuVersion) error {
	return f.updateErr
}
func (f *fakeMenuVersionRepo) DeleteMenuVersion(context.Context, uuid.UUID) error { return nil }

type fakeReservationRepo struct {
	activeFn  func(context.Context, uuid.UUID) ([]*model.InventoryReservation, error)
	expiredFn func(context.Context, time.Time) ([]*model.InventoryReservation, error)
}

func (f *fakeReservationRepo) CreateReservation(context.Context, *model.InventoryReservation) error {
	return nil
}
func (f *fakeReservationRepo) GetReservationByID(context.Context, uuid.UUID) (*model.InventoryReservation, error) {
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
func (f *fakeReservationRepo) MarkReleased(context.Context, uuid.UUID) error { return nil }
func (f *fakeReservationRepo) MarkExpired(context.Context, uuid.UUID) error  { return nil }

// ---------------------------------------------------------------------------
// Restaurant handlers
// ---------------------------------------------------------------------------

func TestGetRestaurantHandler(t *testing.T) {
	t.Parallel()

	h := newTestHandler(t, service.CatalogServiceDeps{})

	t.Run("invalid id", func(t *testing.T) {
		t.Parallel()
		c, recorder := newContext(http.MethodGet, "/restaurants/nope", "", param("id", "nope"))
		h.GetRestaurant(c)
		assert.Equal(t, http.StatusBadRequest, recorder.Code)
		assert.Contains(t, recorder.Body.String(), "Invalid restaurant ID")
	})

	t.Run("repository failure", func(t *testing.T) {
		t.Parallel()
		c, recorder := newContext(http.MethodGet, "/restaurants/x", "", param("id", uuid.New().String()))
		h.GetRestaurant(c)
		assert.Equal(t, http.StatusInternalServerError, recorder.Code)
	})
}

func TestGetRestaurantMenuHandler(t *testing.T) {
	t.Parallel()

	h := newTestHandler(t, service.CatalogServiceDeps{})

	t.Run("invalid id", func(t *testing.T) {
		t.Parallel()
		c, recorder := newContext(http.MethodGet, "/restaurants/nope/menu", "", param("id", "nope"))
		h.GetRestaurantMenu(c)
		assert.Equal(t, http.StatusBadRequest, recorder.Code)
	})
}

func TestCreateRestaurantHandler(t *testing.T) {
	t.Parallel()

	h := newTestHandler(t, service.CatalogServiceDeps{})

	t.Run("invalid body", func(t *testing.T) {
		t.Parallel()
		c, recorder := newContext(http.MethodPost, "/restaurants", "{not-json", nil)
		h.CreateRestaurant(c)
		assert.Equal(t, http.StatusBadRequest, recorder.Code)
	})

	t.Run("repository failure", func(t *testing.T) {
		t.Parallel()
		c, recorder := newContext(http.MethodPost, "/restaurants", `{"name":"Biryani"}`, nil)
		h.CreateRestaurant(c)
		assert.Equal(t, http.StatusInternalServerError, recorder.Code)
	})
}

func TestUpdateRestaurantHandler(t *testing.T) {
	t.Parallel()

	h := newTestHandler(t, service.CatalogServiceDeps{})

	t.Run("invalid id", func(t *testing.T) {
		t.Parallel()
		c, recorder := newContext(http.MethodPut, "/restaurants/nope", `{"name":"x"}`, param("id", "nope"))
		h.UpdateRestaurant(c)
		assert.Equal(t, http.StatusBadRequest, recorder.Code)
	})

	t.Run("invalid body", func(t *testing.T) {
		t.Parallel()
		c, recorder := newContext(http.MethodPut, "/restaurants/x", "{", param("id", uuid.New().String()))
		h.UpdateRestaurant(c)
		assert.Equal(t, http.StatusBadRequest, recorder.Code)
	})

	t.Run("repository failure", func(t *testing.T) {
		t.Parallel()
		c, recorder := newContext(http.MethodPut, "/restaurants/x", `{"name":"x"}`, param("id", uuid.New().String()))
		h.UpdateRestaurant(c)
		assert.Equal(t, http.StatusInternalServerError, recorder.Code)
	})
}

func TestDeleteRestaurantHandler(t *testing.T) {
	t.Parallel()

	h := newTestHandler(t, service.CatalogServiceDeps{})

	t.Run("invalid id", func(t *testing.T) {
		t.Parallel()
		c, recorder := newContext(http.MethodDelete, "/restaurants/nope", "", param("id", "nope"))
		h.DeleteRestaurant(c)
		assert.Equal(t, http.StatusBadRequest, recorder.Code)
	})

	t.Run("repository failure", func(t *testing.T) {
		t.Parallel()
		c, recorder := newContext(http.MethodDelete, "/restaurants/x", "", param("id", uuid.New().String()))
		h.DeleteRestaurant(c)
		assert.Equal(t, http.StatusInternalServerError, recorder.Code)
	})
}

// ---------------------------------------------------------------------------
// Category handlers
// ---------------------------------------------------------------------------

func TestCreateCategoryHandler(t *testing.T) {
	t.Parallel()

	h := newTestHandler(t, service.CatalogServiceDeps{})

	t.Run("invalid body", func(t *testing.T) {
		t.Parallel()
		c, recorder := newContext(http.MethodPost, "/categories", "{", nil)
		h.CreateCategory(c)
		assert.Equal(t, http.StatusBadRequest, recorder.Code)
	})

	t.Run("repository failure", func(t *testing.T) {
		t.Parallel()
		c, recorder := newContext(http.MethodPost, "/categories", `{"name":"Starters"}`, nil)
		h.CreateCategory(c)
		assert.Equal(t, http.StatusInternalServerError, recorder.Code)
	})
}

func TestGetCategoriesHandler(t *testing.T) {
	t.Parallel()

	h := newTestHandler(t, service.CatalogServiceDeps{})

	c, recorder := newContext(http.MethodGet, "/categories/restaurant/nope", "", param("restaurant_id", "nope"))
	h.GetCategories(c)
	assert.Equal(t, http.StatusBadRequest, recorder.Code)
}

// ---------------------------------------------------------------------------
// Menu item handlers
// ---------------------------------------------------------------------------

func TestCreateMenuItemHandler(t *testing.T) {
	t.Parallel()

	h := newTestHandler(t, service.CatalogServiceDeps{})

	t.Run("invalid body", func(t *testing.T) {
		t.Parallel()
		c, recorder := newContext(http.MethodPost, "/menu-items", "{", nil)
		h.CreateMenuItem(c)
		assert.Equal(t, http.StatusBadRequest, recorder.Code)
	})

	t.Run("repository failure", func(t *testing.T) {
		t.Parallel()
		c, recorder := newContext(http.MethodPost, "/menu-items", `{"name":"Naan"}`, nil)
		h.CreateMenuItem(c)
		assert.Equal(t, http.StatusInternalServerError, recorder.Code)
	})
}

func TestUpdateMenuItemHandler(t *testing.T) {
	t.Parallel()

	h := newTestHandler(t, service.CatalogServiceDeps{})

	t.Run("invalid id", func(t *testing.T) {
		t.Parallel()
		c, recorder := newContext(http.MethodPut, "/menu-items/nope", `{"name":"x"}`, param("id", "nope"))
		h.UpdateMenuItem(c)
		assert.Equal(t, http.StatusBadRequest, recorder.Code)
	})

	t.Run("invalid body", func(t *testing.T) {
		t.Parallel()
		c, recorder := newContext(http.MethodPut, "/menu-items/x", "{", param("id", uuid.New().String()))
		h.UpdateMenuItem(c)
		assert.Equal(t, http.StatusBadRequest, recorder.Code)
	})

	t.Run("repository failure", func(t *testing.T) {
		t.Parallel()
		c, recorder := newContext(http.MethodPut, "/menu-items/x", `{"name":"x"}`, param("id", uuid.New().String()))
		h.UpdateMenuItem(c)
		assert.Equal(t, http.StatusInternalServerError, recorder.Code)
	})
}

func TestDeleteMenuItemHandler(t *testing.T) {
	t.Parallel()

	h := newTestHandler(t, service.CatalogServiceDeps{})

	t.Run("invalid id", func(t *testing.T) {
		t.Parallel()
		c, recorder := newContext(http.MethodDelete, "/menu-items/nope", "", param("id", "nope"))
		h.DeleteMenuItem(c)
		assert.Equal(t, http.StatusBadRequest, recorder.Code)
	})

	t.Run("repository failure", func(t *testing.T) {
		t.Parallel()
		c, recorder := newContext(http.MethodDelete, "/menu-items/x", "", param("id", uuid.New().String()))
		h.DeleteMenuItem(c)
		assert.Equal(t, http.StatusInternalServerError, recorder.Code)
	})
}

// ---------------------------------------------------------------------------
// Inventory handlers
// ---------------------------------------------------------------------------

func TestGetInventoryHandler(t *testing.T) {
	t.Parallel()

	h := newTestHandler(t, service.CatalogServiceDeps{})

	t.Run("invalid id", func(t *testing.T) {
		t.Parallel()
		c, recorder := newContext(http.MethodGet, "/inventory/nope", "", param("menu_item_id", "nope"))
		h.GetInventory(c)
		assert.Equal(t, http.StatusBadRequest, recorder.Code)
	})

	t.Run("repository failure", func(t *testing.T) {
		t.Parallel()
		c, recorder := newContext(http.MethodGet, "/inventory/x", "", param("menu_item_id", uuid.New().String()))
		h.GetInventory(c)
		assert.Equal(t, http.StatusInternalServerError, recorder.Code)
	})
}

func TestUpdateInventoryHandler(t *testing.T) {
	t.Parallel()

	h := newTestHandler(t, service.CatalogServiceDeps{})

	t.Run("invalid id", func(t *testing.T) {
		t.Parallel()
		c, recorder := newContext(http.MethodPut, "/inventory/nope", `{"quantity":1}`, param("menu_item_id", "nope"))
		h.UpdateInventory(c)
		assert.Equal(t, http.StatusBadRequest, recorder.Code)
	})

	t.Run("invalid body", func(t *testing.T) {
		t.Parallel()
		c, recorder := newContext(http.MethodPut, "/inventory/x", "{", param("menu_item_id", uuid.New().String()))
		h.UpdateInventory(c)
		assert.Equal(t, http.StatusBadRequest, recorder.Code)
	})

	t.Run("repository failure", func(t *testing.T) {
		t.Parallel()
		c, recorder := newContext(http.MethodPut, "/inventory/x", `{"quantity":5}`, param("menu_item_id", uuid.New().String()))
		h.UpdateInventory(c)
		assert.Equal(t, http.StatusInternalServerError, recorder.Code)
	})
}

func TestReserveStockHandler(t *testing.T) {
	t.Parallel()

	h := newTestHandler(t, service.CatalogServiceDeps{})

	t.Run("invalid id", func(t *testing.T) {
		t.Parallel()
		c, recorder := newContext(http.MethodPost, "/inventory/nope/reserve", `{"quantity":1}`, param("menu_item_id", "nope"))
		h.ReserveStock(c)
		assert.Equal(t, http.StatusBadRequest, recorder.Code)
	})

	t.Run("missing quantity", func(t *testing.T) {
		t.Parallel()
		c, recorder := newContext(http.MethodPost, "/inventory/x/reserve", `{}`, param("menu_item_id", uuid.New().String()))
		h.ReserveStock(c)
		assert.Equal(t, http.StatusBadRequest, recorder.Code)
	})

	t.Run("repository failure", func(t *testing.T) {
		t.Parallel()
		c, recorder := newContext(http.MethodPost, "/inventory/x/reserve", `{"quantity":2}`, param("menu_item_id", uuid.New().String()))
		h.ReserveStock(c)
		assert.Equal(t, http.StatusInternalServerError, recorder.Code)
	})
}

func TestReleaseStockHandler(t *testing.T) {
	t.Parallel()

	h := newTestHandler(t, service.CatalogServiceDeps{})

	t.Run("invalid id", func(t *testing.T) {
		t.Parallel()
		c, recorder := newContext(http.MethodPost, "/inventory/nope/release", `{"quantity":1}`, param("menu_item_id", "nope"))
		h.ReleaseStock(c)
		assert.Equal(t, http.StatusBadRequest, recorder.Code)
	})

	t.Run("missing quantity", func(t *testing.T) {
		t.Parallel()
		c, recorder := newContext(http.MethodPost, "/inventory/x/release", `{}`, param("menu_item_id", uuid.New().String()))
		h.ReleaseStock(c)
		assert.Equal(t, http.StatusBadRequest, recorder.Code)
	})

	t.Run("repository failure", func(t *testing.T) {
		t.Parallel()
		c, recorder := newContext(http.MethodPost, "/inventory/x/release", `{"quantity":2}`, param("menu_item_id", uuid.New().String()))
		h.ReleaseStock(c)
		assert.Equal(t, http.StatusInternalServerError, recorder.Code)
	})
}

// ---------------------------------------------------------------------------
// Menu category handlers
// ---------------------------------------------------------------------------

func TestCreateMenuCategoryHandler(t *testing.T) {
	t.Parallel()

	h := newTestHandler(t, service.CatalogServiceDeps{MenuCategoryRepo: &fakeMenuCategoryRepo{}})

	t.Run("invalid body", func(t *testing.T) {
		t.Parallel()
		c, recorder := newContext(http.MethodPost, "/menu-categories", "{", nil)
		h.CreateMenuCategory(c)
		assert.Equal(t, http.StatusBadRequest, recorder.Code)
	})

	t.Run("created", func(t *testing.T) {
		t.Parallel()
		c, recorder := newContext(http.MethodPost, "/menu-categories", `{"name":"Desserts"}`, nil)
		h.CreateMenuCategory(c)
		assert.Equal(t, http.StatusCreated, recorder.Code)
		assert.Contains(t, recorder.Body.String(), "Desserts")
	})
}

func TestListMenuCategoriesHandler(t *testing.T) {
	t.Parallel()

	fake := &fakeMenuCategoryRepo{listFn: func(context.Context, model.MenuCategoryFilter) ([]*model.MenuCategory, error) {
		return []*model.MenuCategory{{ID: uuid.New(), Name: "Desserts"}}, nil
	}}
	h := newTestHandler(t, service.CatalogServiceDeps{MenuCategoryRepo: fake})

	t.Run("invalid restaurant id", func(t *testing.T) {
		t.Parallel()
		c, recorder := newContext(http.MethodGet, "/menu-categories?restaurant_id=nope", "", nil)
		h.ListMenuCategories(c)
		assert.Equal(t, http.StatusBadRequest, recorder.Code)
	})

	t.Run("listed", func(t *testing.T) {
		t.Parallel()
		c, recorder := newContext(http.MethodGet, "/menu-categories?restaurant_id="+uuid.New().String(), "", nil)
		h.ListMenuCategories(c)
		assert.Equal(t, http.StatusOK, recorder.Code)
		assert.Contains(t, recorder.Body.String(), "Desserts")
	})

	t.Run("with is_active filter", func(t *testing.T) {
		t.Parallel()
		c, recorder := newContext(http.MethodGet, "/menu-categories?restaurant_id="+uuid.New().String()+"&is_active=true&sort_by=name&sort_order=desc", "", nil)
		h.ListMenuCategories(c)
		assert.Equal(t, http.StatusOK, recorder.Code)
	})
}

func TestUpdateMenuCategoryHandler(t *testing.T) {
	t.Parallel()

	h := newTestHandler(t, service.CatalogServiceDeps{MenuCategoryRepo: &fakeMenuCategoryRepo{}})

	t.Run("invalid id", func(t *testing.T) {
		t.Parallel()
		c, recorder := newContext(http.MethodPut, "/menu-categories/nope", `{"name":"x"}`, param("id", "nope"))
		h.UpdateMenuCategory(c)
		assert.Equal(t, http.StatusBadRequest, recorder.Code)
	})

	t.Run("invalid body", func(t *testing.T) {
		t.Parallel()
		c, recorder := newContext(http.MethodPut, "/menu-categories/x", "{", param("id", uuid.New().String()))
		h.UpdateMenuCategory(c)
		assert.Equal(t, http.StatusBadRequest, recorder.Code)
	})

	t.Run("updated", func(t *testing.T) {
		t.Parallel()
		c, recorder := newContext(http.MethodPut, "/menu-categories/x", `{"name":"x"}`, param("id", uuid.New().String()))
		h.UpdateMenuCategory(c)
		assert.Equal(t, http.StatusOK, recorder.Code)
	})
}

func TestDeleteMenuCategoryHandler(t *testing.T) {
	t.Parallel()

	h := newTestHandler(t, service.CatalogServiceDeps{MenuCategoryRepo: &fakeMenuCategoryRepo{}})

	t.Run("invalid id", func(t *testing.T) {
		t.Parallel()
		c, recorder := newContext(http.MethodDelete, "/menu-categories/nope", "", param("id", "nope"))
		h.DeleteMenuCategory(c)
		assert.Equal(t, http.StatusBadRequest, recorder.Code)
	})

	t.Run("deleted", func(t *testing.T) {
		t.Parallel()
		c, recorder := newContext(http.MethodDelete, "/menu-categories/x", "", param("id", uuid.New().String()))
		h.DeleteMenuCategory(c)
		assert.Equal(t, http.StatusOK, recorder.Code)
	})
}

// ---------------------------------------------------------------------------
// Promotion handlers
// ---------------------------------------------------------------------------

func TestCreatePromotionHandler(t *testing.T) {
	t.Parallel()

	h := newTestHandler(t, service.CatalogServiceDeps{PromotionRepo: &fakePromotionRepo{}})

	t.Run("invalid body", func(t *testing.T) {
		t.Parallel()
		c, recorder := newContext(http.MethodPost, "/promotions", "{", nil)
		h.CreatePromotion(c)
		assert.Equal(t, http.StatusBadRequest, recorder.Code)
	})

	t.Run("created", func(t *testing.T) {
		t.Parallel()
		c, recorder := newContext(http.MethodPost, "/promotions", `{"name":"Diwali"}`, nil)
		h.CreatePromotion(c)
		assert.Equal(t, http.StatusCreated, recorder.Code)
	})
}

func TestListPromotionsHandler(t *testing.T) {
	t.Parallel()

	fake := &fakePromotionRepo{listFn: func(context.Context, uuid.UUID) ([]*model.RestaurantPromotion, error) {
		return []*model.RestaurantPromotion{{ID: uuid.New(), Name: "Diwali"}}, nil
	}}
	h := newTestHandler(t, service.CatalogServiceDeps{PromotionRepo: fake})

	t.Run("invalid restaurant id", func(t *testing.T) {
		t.Parallel()
		c, recorder := newContext(http.MethodGet, "/promotions?restaurant_id=nope", "", nil)
		h.ListPromotions(c)
		assert.Equal(t, http.StatusBadRequest, recorder.Code)
	})

	t.Run("without restaurant id", func(t *testing.T) {
		t.Parallel()
		c, recorder := newContext(http.MethodGet, "/promotions", "", nil)
		h.ListPromotions(c)
		assert.Equal(t, http.StatusOK, recorder.Code)
	})

	t.Run("with restaurant id", func(t *testing.T) {
		t.Parallel()
		c, recorder := newContext(http.MethodGet, "/promotions?restaurant_id="+uuid.New().String(), "", nil)
		h.ListPromotions(c)
		assert.Equal(t, http.StatusOK, recorder.Code)
		assert.Contains(t, recorder.Body.String(), "Diwali")
	})
}

func TestGetPromotionHandler(t *testing.T) {
	t.Parallel()

	t.Run("invalid id", func(t *testing.T) {
		t.Parallel()
		h := newTestHandler(t, service.CatalogServiceDeps{PromotionRepo: &fakePromotionRepo{}})
		c, recorder := newContext(http.MethodGet, "/promotions/nope", "", param("id", "nope"))
		h.GetPromotion(c)
		assert.Equal(t, http.StatusBadRequest, recorder.Code)
	})

	t.Run("not found", func(t *testing.T) {
		t.Parallel()
		h := newTestHandler(t, service.CatalogServiceDeps{PromotionRepo: &fakePromotionRepo{}})
		c, recorder := newContext(http.MethodGet, "/promotions/x", "", param("id", uuid.New().String()))
		h.GetPromotion(c)
		assert.Equal(t, http.StatusNotFound, recorder.Code)
	})

	t.Run("found", func(t *testing.T) {
		t.Parallel()
		fake := &fakePromotionRepo{getFn: func(context.Context, uuid.UUID) (*model.RestaurantPromotion, error) {
			return &model.RestaurantPromotion{ID: uuid.New(), Name: "Diwali"}, nil
		}}
		h := newTestHandler(t, service.CatalogServiceDeps{PromotionRepo: fake})
		c, recorder := newContext(http.MethodGet, "/promotions/x", "", param("id", uuid.New().String()))
		h.GetPromotion(c)
		assert.Equal(t, http.StatusOK, recorder.Code)
		assert.Contains(t, recorder.Body.String(), "Diwali")
	})
}

func TestUpdatePromotionHandler(t *testing.T) {
	t.Parallel()

	h := newTestHandler(t, service.CatalogServiceDeps{PromotionRepo: &fakePromotionRepo{}})

	t.Run("invalid id", func(t *testing.T) {
		t.Parallel()
		c, recorder := newContext(http.MethodPut, "/promotions/nope", `{"name":"x"}`, param("id", "nope"))
		h.UpdatePromotion(c)
		assert.Equal(t, http.StatusBadRequest, recorder.Code)
	})

	t.Run("invalid body", func(t *testing.T) {
		t.Parallel()
		c, recorder := newContext(http.MethodPut, "/promotions/x", "{", param("id", uuid.New().String()))
		h.UpdatePromotion(c)
		assert.Equal(t, http.StatusBadRequest, recorder.Code)
	})

	t.Run("updated", func(t *testing.T) {
		t.Parallel()
		c, recorder := newContext(http.MethodPut, "/promotions/x", `{"name":"x"}`, param("id", uuid.New().String()))
		h.UpdatePromotion(c)
		assert.Equal(t, http.StatusOK, recorder.Code)
	})
}

func TestDeletePromotionHandler(t *testing.T) {
	t.Parallel()

	h := newTestHandler(t, service.CatalogServiceDeps{PromotionRepo: &fakePromotionRepo{}})

	t.Run("invalid id", func(t *testing.T) {
		t.Parallel()
		c, recorder := newContext(http.MethodDelete, "/promotions/nope", "", param("id", "nope"))
		h.DeletePromotion(c)
		assert.Equal(t, http.StatusBadRequest, recorder.Code)
	})

	t.Run("deleted", func(t *testing.T) {
		t.Parallel()
		c, recorder := newContext(http.MethodDelete, "/promotions/x", "", param("id", uuid.New().String()))
		h.DeletePromotion(c)
		assert.Equal(t, http.StatusOK, recorder.Code)
	})
}

func TestEvaluatePromotionHandler(t *testing.T) {
	t.Parallel()

	h := newTestHandler(t, service.CatalogServiceDeps{PromotionRepo: &fakePromotionRepo{}})

	t.Run("invalid body", func(t *testing.T) {
		t.Parallel()
		c, recorder := newContext(http.MethodPost, "/promotion-evaluation", "{", nil)
		h.EvaluatePromotion(c)
		assert.Equal(t, http.StatusBadRequest, recorder.Code)
	})

	t.Run("evaluated", func(t *testing.T) {
		t.Parallel()
		body := `{"restaurant_id":"` + uuid.New().String() + `","subtotal":500}`
		c, recorder := newContext(http.MethodPost, "/promotion-evaluation", body, nil)
		h.EvaluatePromotion(c)
		assert.Equal(t, http.StatusOK, recorder.Code)
		payload := decodeBody(t, recorder)
		assert.Contains(t, payload, "discount_amount")
	})
}

// ---------------------------------------------------------------------------
// Menu version handlers
// ---------------------------------------------------------------------------

func TestSnapshotMenuVersionHandler(t *testing.T) {
	t.Parallel()

	t.Run("invalid restaurant id", func(t *testing.T) {
		t.Parallel()
		h := newTestHandler(t, service.CatalogServiceDeps{MenuVersionRepo: &fakeMenuVersionRepo{}})
		c, recorder := newContext(http.MethodPost, "/menu-versions?restaurant_id=nope", "", nil)
		h.SnapshotMenuVersion(c)
		assert.Equal(t, http.StatusBadRequest, recorder.Code)
	})

	t.Run("invalid body", func(t *testing.T) {
		t.Parallel()
		h := newTestHandler(t, service.CatalogServiceDeps{MenuVersionRepo: &fakeMenuVersionRepo{}})
		target := "/menu-versions?restaurant_id=" + uuid.New().String()
		c, recorder := newContext(http.MethodPost, target, "{", nil)
		h.SnapshotMenuVersion(c)
		assert.Equal(t, http.StatusBadRequest, recorder.Code)
	})

	t.Run("repository failure", func(t *testing.T) {
		t.Parallel()
		fake := &fakeMenuVersionRepo{createErr: errors.New("boom")}
		h := newTestHandler(t, service.CatalogServiceDeps{MenuVersionRepo: fake})
		target := "/menu-versions?restaurant_id=" + uuid.New().String()
		c, recorder := newContext(http.MethodPost, target, "", nil)
		h.SnapshotMenuVersion(c)
		assert.Equal(t, http.StatusInternalServerError, recorder.Code)
	})
}

func TestGetMenuVersionHistoryHandler(t *testing.T) {
	t.Parallel()

	h := newTestHandler(t, service.CatalogServiceDeps{MenuVersionRepo: &fakeMenuVersionRepo{}})

	t.Run("invalid restaurant id", func(t *testing.T) {
		t.Parallel()
		c, recorder := newContext(http.MethodGet, "/menu-versions?restaurant_id=nope", "", nil)
		h.GetMenuVersionHistory(c)
		assert.Equal(t, http.StatusBadRequest, recorder.Code)
	})

	t.Run("history", func(t *testing.T) {
		t.Parallel()
		target := "/menu-versions?restaurant_id=" + uuid.New().String()
		c, recorder := newContext(http.MethodGet, target, "", nil)
		h.GetMenuVersionHistory(c)
		assert.Equal(t, http.StatusOK, recorder.Code)
	})
}

func TestGetMenuVersionHandler(t *testing.T) {
	t.Parallel()

	t.Run("invalid id", func(t *testing.T) {
		t.Parallel()
		h := newTestHandler(t, service.CatalogServiceDeps{MenuVersionRepo: &fakeMenuVersionRepo{}})
		c, recorder := newContext(http.MethodGet, "/menu-versions/nope", "", param("id", "nope"))
		h.GetMenuVersion(c)
		assert.Equal(t, http.StatusBadRequest, recorder.Code)
	})

	t.Run("not found", func(t *testing.T) {
		t.Parallel()
		h := newTestHandler(t, service.CatalogServiceDeps{MenuVersionRepo: &fakeMenuVersionRepo{}})
		c, recorder := newContext(http.MethodGet, "/menu-versions/x", "", param("id", uuid.New().String()))
		h.GetMenuVersion(c)
		assert.Equal(t, http.StatusNotFound, recorder.Code)
	})

	t.Run("found", func(t *testing.T) {
		t.Parallel()
		fake := &fakeMenuVersionRepo{getFn: func(context.Context, uuid.UUID) (*model.MenuVersion, error) {
			return &model.MenuVersion{ID: uuid.New(), Version: 2, Label: "lunch"}, nil
		}}
		h := newTestHandler(t, service.CatalogServiceDeps{MenuVersionRepo: fake})
		c, recorder := newContext(http.MethodGet, "/menu-versions/x", "", param("id", uuid.New().String()))
		h.GetMenuVersion(c)
		assert.Equal(t, http.StatusOK, recorder.Code)
		assert.Contains(t, recorder.Body.String(), "lunch")
	})
}

func TestPublishMenuVersionHandler(t *testing.T) {
	t.Parallel()

	t.Run("invalid id", func(t *testing.T) {
		t.Parallel()
		h := newTestHandler(t, service.CatalogServiceDeps{MenuVersionRepo: &fakeMenuVersionRepo{}})
		c, recorder := newContext(http.MethodPost, "/menu-versions/nope/publish", "", param("id", "nope"))
		h.PublishMenuVersion(c)
		assert.Equal(t, http.StatusBadRequest, recorder.Code)
	})

	t.Run("not found", func(t *testing.T) {
		t.Parallel()
		h := newTestHandler(t, service.CatalogServiceDeps{MenuVersionRepo: &fakeMenuVersionRepo{}})
		c, recorder := newContext(http.MethodPost, "/menu-versions/x/publish", "", param("id", uuid.New().String()))
		h.PublishMenuVersion(c)
		assert.Equal(t, http.StatusInternalServerError, recorder.Code)
	})

	t.Run("already published", func(t *testing.T) {
		t.Parallel()
		fake := &fakeMenuVersionRepo{getFn: func(context.Context, uuid.UUID) (*model.MenuVersion, error) {
			return &model.MenuVersion{ID: uuid.New(), Version: 1, Status: model.MenuVersionStatusPublished}, nil
		}}
		h := newTestHandler(t, service.CatalogServiceDeps{MenuVersionRepo: fake})
		c, recorder := newContext(http.MethodPost, "/menu-versions/x/publish", "", param("id", uuid.New().String()))
		h.PublishMenuVersion(c)
		assert.Equal(t, http.StatusInternalServerError, recorder.Code)
	})

	t.Run("repository failure", func(t *testing.T) {
		t.Parallel()
		fake := &fakeMenuVersionRepo{
			getFn: func(context.Context, uuid.UUID) (*model.MenuVersion, error) {
				return &model.MenuVersion{ID: uuid.New(), Version: 1, Status: model.MenuVersionStatusDraft}, nil
			},
			updateErr: errors.New("boom"),
		}
		h := newTestHandler(t, service.CatalogServiceDeps{MenuVersionRepo: fake})
		c, recorder := newContext(http.MethodPost, "/menu-versions/x/publish", "", param("id", uuid.New().String()))
		h.PublishMenuVersion(c)
		assert.Equal(t, http.StatusInternalServerError, recorder.Code)
	})
}

func TestPreviewMenuVersionHandler(t *testing.T) {
	t.Parallel()

	t.Run("invalid id", func(t *testing.T) {
		t.Parallel()
		h := newTestHandler(t, service.CatalogServiceDeps{MenuVersionRepo: &fakeMenuVersionRepo{}})
		c, recorder := newContext(http.MethodGet, "/menu-versions/nope/preview", "", param("id", "nope"))
		h.PreviewMenuVersion(c)
		assert.Equal(t, http.StatusBadRequest, recorder.Code)
	})

	t.Run("not found", func(t *testing.T) {
		t.Parallel()
		h := newTestHandler(t, service.CatalogServiceDeps{MenuVersionRepo: &fakeMenuVersionRepo{}})
		c, recorder := newContext(http.MethodGet, "/menu-versions/x/preview", "", param("id", uuid.New().String()))
		h.PreviewMenuVersion(c)
		assert.Equal(t, http.StatusInternalServerError, recorder.Code)
	})

	t.Run("invalid snapshot", func(t *testing.T) {
		t.Parallel()
		fake := &fakeMenuVersionRepo{getFn: func(context.Context, uuid.UUID) (*model.MenuVersion, error) {
			return &model.MenuVersion{ID: uuid.New(), SnapshotJSON: "{bad"}, nil
		}}
		h := newTestHandler(t, service.CatalogServiceDeps{MenuVersionRepo: fake})
		c, recorder := newContext(http.MethodGet, "/menu-versions/x/preview", "", param("id", uuid.New().String()))
		h.PreviewMenuVersion(c)
		assert.Equal(t, http.StatusInternalServerError, recorder.Code)
	})

	t.Run("previewed", func(t *testing.T) {
		t.Parallel()
		fake := &fakeMenuVersionRepo{getFn: func(context.Context, uuid.UUID) (*model.MenuVersion, error) {
			return &model.MenuVersion{ID: uuid.New(), SnapshotJSON: `{"sections":["starters"]}`}, nil
		}}
		h := newTestHandler(t, service.CatalogServiceDeps{MenuVersionRepo: fake})
		c, recorder := newContext(http.MethodGet, "/menu-versions/x/preview", "", param("id", uuid.New().String()))
		h.PreviewMenuVersion(c)
		assert.Equal(t, http.StatusOK, recorder.Code)
		assert.Contains(t, recorder.Body.String(), "sections")
	})
}

// ---------------------------------------------------------------------------
// Stock reservation handlers
// ---------------------------------------------------------------------------

func TestStockReservationEnabledHandler(t *testing.T) {
	t.Parallel()

	h := newTestHandler(t, service.CatalogServiceDeps{})
	c, recorder := newContext(http.MethodGet, "/stock-reservations/enabled", "", nil)
	h.StockReservationEnabled(c)

	assert.Equal(t, http.StatusOK, recorder.Code)
	payload := decodeBody(t, recorder)
	assert.Equal(t, true, payload["enabled"])
}

func TestGetActiveReservationsHandler(t *testing.T) {
	t.Parallel()

	t.Run("invalid id", func(t *testing.T) {
		t.Parallel()
		h := newTestHandler(t, service.CatalogServiceDeps{ReservationRepo: &fakeReservationRepo{}})
		c, recorder := newContext(http.MethodGet, "/stock-reservations/active/nope", "", param("menu_item_id", "nope"))
		h.GetActiveReservations(c)
		assert.Equal(t, http.StatusBadRequest, recorder.Code)
	})

	t.Run("listed", func(t *testing.T) {
		t.Parallel()
		fake := &fakeReservationRepo{activeFn: func(context.Context, uuid.UUID) ([]*model.InventoryReservation, error) {
			return []*model.InventoryReservation{{ID: uuid.New(), Quantity: 2}}, nil
		}}
		h := newTestHandler(t, service.CatalogServiceDeps{ReservationRepo: fake})
		c, recorder := newContext(http.MethodGet, "/stock-reservations/active/x", "", param("menu_item_id", uuid.New().String()))
		h.GetActiveReservations(c)
		assert.Equal(t, http.StatusOK, recorder.Code)
		assert.Contains(t, recorder.Body.String(), "data")
	})
}

func TestReserveStockItemsHandler(t *testing.T) {
	t.Parallel()

	h := newTestHandler(t, service.CatalogServiceDeps{ReservationRepo: &fakeReservationRepo{}})

	t.Run("invalid body", func(t *testing.T) {
		t.Parallel()
		c, recorder := newContext(http.MethodPost, "/stock-reservations/reserve", "{", nil)
		h.ReserveStockItems(c)
		assert.Equal(t, http.StatusBadRequest, recorder.Code)
	})

	t.Run("inventory failure", func(t *testing.T) {
		t.Parallel()
		body := `{"items":[{"menu_item_id":"` + uuid.New().String() + `","quantity":2}]}`
		c, recorder := newContext(http.MethodPost, "/stock-reservations/reserve?ttl_seconds=60", body, nil)
		h.ReserveStockItems(c)
		assert.Equal(t, http.StatusBadRequest, recorder.Code)
	})
}

func TestReleaseStockItemsHandler(t *testing.T) {
	t.Parallel()

	h := newTestHandler(t, service.CatalogServiceDeps{ReservationRepo: &fakeReservationRepo{}})

	t.Run("invalid body", func(t *testing.T) {
		t.Parallel()
		c, recorder := newContext(http.MethodPost, "/stock-reservations/release", "{", nil)
		h.ReleaseStockItems(c)
		assert.Equal(t, http.StatusBadRequest, recorder.Code)
	})

	t.Run("release failure", func(t *testing.T) {
		t.Parallel()
		body := `{"items":[{"menu_item_id":"` + uuid.New().String() + `","quantity":2}]}`
		c, recorder := newContext(http.MethodPost, "/stock-reservations/release", body, nil)
		h.ReleaseStockItems(c)
		assert.Equal(t, http.StatusBadRequest, recorder.Code)
	})
}

func TestExpireReservationsHandler(t *testing.T) {
	t.Parallel()

	fake := &fakeReservationRepo{expiredFn: func(context.Context, time.Time) ([]*model.InventoryReservation, error) {
		return nil, nil
	}}
	h := newTestHandler(t, service.CatalogServiceDeps{ReservationRepo: fake})

	c, recorder := newContext(http.MethodPost, "/stock-reservations/expire", "", nil)
	h.ExpireReservations(c)

	assert.Equal(t, http.StatusOK, recorder.Code)
	payload := decodeBody(t, recorder)
	assert.Equal(t, float64(0), payload["expired"])
}
