package service

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/bhukkad/catalog/internal/model"
	"github.com/bhukkad/catalog/internal/repository"
	"github.com/bhukkad/platform/cache"
	"github.com/bhukkad/platform/kafka"
	"github.com/bhukkad/platform/logger"
	"github.com/bhukkad/platform/outbox"
	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

func boolPtr(b bool) *bool {
	return &b
}

type CatalogService struct {
	restaurantRepo  *repository.RestaurantRepository
	categoryRepo    *repository.CategoryRepository
	cuisineRepo     *repository.CuisineRepository
	menuItemRepo    *repository.MenuItemRepository
	inventoryRepo   *repository.InventoryRepository
	ratingRepo      *repository.RatingRepository
	imageRepo       *repository.ImageRepository
	reviewRepo      *repository.ReviewRepository
	promoBannerRepo *repository.PromoBannerRepository
	searchRepo      *repository.SearchRepository
	batchRepo       *repository.BatchRepository
	kafkaProducer   *kafka.Producer
	outboxClient    *outbox.Client
	multiLevelCache *cache.MultiLevelCache
	logger          *logger.Logger

	// Extended repositories (optional; set via NewCatalogServiceExtended).
	menuCategoryRepo        repository.MenuCategoryRepository
	promotionRepo           repository.PromotionRepository
	experimentRepo          repository.ExperimentRepository
	reservationRepo         repository.ReservationRepository
	menuVersionRepo         repository.MenuVersionRepository
	customizationChoiceRepo repository.CustomizationChoiceRepository
	customizationOptionRepo repository.CustomizationOptionRepository
	tenantRepo              repository.TenantRepository
	stockReservationRepo    repository.StockReservationRepository
	extendedRepo            *repository.ExtendedRepository
	imagePresigner          ImagePresigner
	imageBucket             string

	autocomplete *autocompleteIndex
}

// autocompleteIndex is an in-memory trie of menu item names, guarded for
// concurrent reads. It is warmed lazily on first use and rebuilt on demand.
type autocompleteIndex struct {
	mu     sync.RWMutex
	root   *trieNode
	loaded bool
}

type trieNode struct {
	children map[rune]*trieNode
	terminal bool
}

func newAutocompleteIndex() *autocompleteIndex {
	return &autocompleteIndex{root: &trieNode{children: make(map[rune]*trieNode)}}
}

func NewCatalogService(
	restaurantRepo *repository.RestaurantRepository,
	categoryRepo *repository.CategoryRepository,
	cuisineRepo *repository.CuisineRepository,
	menuItemRepo *repository.MenuItemRepository,
	inventoryRepo *repository.InventoryRepository,
	ratingRepo *repository.RatingRepository,
	imageRepo *repository.ImageRepository,
	reviewRepo *repository.ReviewRepository,
	promoBannerRepo *repository.PromoBannerRepository,
	searchRepo *repository.SearchRepository,
	kafkaProducer *kafka.Producer,
	logger *logger.Logger,
) *CatalogService {
	return &CatalogService{
		restaurantRepo:  restaurantRepo,
		categoryRepo:    categoryRepo,
		cuisineRepo:     cuisineRepo,
		menuItemRepo:    menuItemRepo,
		inventoryRepo:   inventoryRepo,
		ratingRepo:      ratingRepo,
		imageRepo:       imageRepo,
		reviewRepo:      reviewRepo,
		promoBannerRepo: promoBannerRepo,
		searchRepo:      searchRepo,
		kafkaProducer:   kafkaProducer,
		logger:          logger,
		autocomplete:    newAutocompleteIndex(),
	}
}

// CatalogServiceDeps bundles the extended repositories used by the ported
// business logic. Keeping them in a struct avoids a long positional signature.
type CatalogServiceDeps struct {
	MenuCategoryRepo        repository.MenuCategoryRepository
	PromotionRepo           repository.PromotionRepository
	ExperimentRepo          repository.ExperimentRepository
	ReservationRepo         repository.ReservationRepository
	MenuVersionRepo         repository.MenuVersionRepository
	CustomizationChoiceRepo repository.CustomizationChoiceRepository
	CustomizationOptionRepo repository.CustomizationOptionRepository
	TenantRepo              repository.TenantRepository
	StockReservationRepo    repository.StockReservationRepository
	OutboxClient            *outbox.Client
	RedisClient             redis.UniversalClient
	BatchRepo               *repository.BatchRepository
	ExtendedRepository      *repository.ExtendedRepository
}

// NewCatalogServiceExtended constructs a CatalogService with the extended
// repositories wired in, while preserving the original constructor's behavior.
func NewCatalogServiceExtended(
	restaurantRepo *repository.RestaurantRepository,
	categoryRepo *repository.CategoryRepository,
	cuisineRepo *repository.CuisineRepository,
	menuItemRepo *repository.MenuItemRepository,
	inventoryRepo *repository.InventoryRepository,
	ratingRepo *repository.RatingRepository,
	imageRepo *repository.ImageRepository,
	reviewRepo *repository.ReviewRepository,
	promoBannerRepo *repository.PromoBannerRepository,
	searchRepo *repository.SearchRepository,
	deps CatalogServiceDeps,
	kafkaProducer *kafka.Producer,
	logger *logger.Logger,
) *CatalogService {
	svc := NewCatalogService(restaurantRepo, categoryRepo, cuisineRepo, menuItemRepo, inventoryRepo, ratingRepo, imageRepo, reviewRepo, promoBannerRepo, searchRepo, kafkaProducer, logger)
	svc.menuCategoryRepo = deps.MenuCategoryRepo
	svc.promotionRepo = deps.PromotionRepo
	svc.experimentRepo = deps.ExperimentRepo
	svc.reservationRepo = deps.ReservationRepo
	svc.menuVersionRepo = deps.MenuVersionRepo
	svc.customizationChoiceRepo = deps.CustomizationChoiceRepo
	svc.customizationOptionRepo = deps.CustomizationOptionRepo
	svc.tenantRepo = deps.TenantRepo
	svc.stockReservationRepo = deps.StockReservationRepo
	svc.outboxClient = deps.OutboxClient
	svc.batchRepo = deps.BatchRepo
	svc.extendedRepo = deps.ExtendedRepository
	if deps.RedisClient != nil {
		localCache := cache.NewLocalCache(10000, time.Minute, nil)
		redisCache := cache.NewRedisCache(deps.RedisClient, "catalog", 5*time.Minute)
		svc.multiLevelCache = cache.NewMultiLevelCache(localCache, redisCache)
	}
	return svc
}

// publishOutbox enqueues a domain event via the platform outbox (best
// effort: failures are logged and never fail the business operation).
func (s *CatalogService) publishOutbox(ctx context.Context, aggregateID, aggregateType, eventType string, payload map[string]interface{}) {
	if s.outboxClient == nil {
		return
	}
	if err := s.outboxClient.Enqueue(ctx, aggregateID, aggregateType, eventType, payload); err != nil {
		if s.logger != nil {
			s.logger.WarnContext(ctx, "failed to enqueue outbox event",
				"event_type", eventType,
				"aggregate_id", aggregateID,
				"error", err,
			)
		}
	}
}

// publishEvent publishes an event to Kafka (best effort: failures are logged).
func (s *CatalogService) publishEvent(ctx context.Context, eventType, entityID string, metadata map[string]interface{}) {
	event := map[string]interface{}{
		"event_type": eventType,
		"entity_id":  entityID,
		"timestamp":  time.Now().UTC(),
		"metadata":   metadata,
	}

	eventBytes, err := json.Marshal(event)
	if err != nil {
		s.logger.ErrorContext(ctx, "failed to marshal event",
			"error", err,
		)
		return
	}

	// Bound publish latency: a slow/absent broker must not stall the
	// request (outbox relay provides durable at-least-once delivery).
	pubCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	if err := s.kafkaProducer.Publish(pubCtx, []byte(entityID), eventBytes); err != nil {
		s.logger.ErrorContext(ctx, "failed to publish event",
			"error", err,
		)
	}
}

// ImagePresigner issues presigned PUT URLs for menu-item images.
type ImagePresigner interface {
	PresignedPutObject(ctx context.Context, bucket, key, contentType string, expiry time.Duration) (string, error)
}

// SetImagePresigner wires S3 presigning for menu-item image uploads.
func (s *CatalogService) SetImagePresigner(presigner ImagePresigner, bucket string) {
	s.imagePresigner = presigner
	s.imageBucket = bucket
}

// encodeSnapshot encodes a snapshot map to JSON string.
func encodeSnapshot(snapshot map[string]interface{}) (string, error) {
	bytes, err := json.Marshal(snapshot)
	if err != nil {
		return "", err
	}
	return string(bytes), nil
}

// invalidateRestaurantCache drops cached restaurant + menu entries.
func (s *CatalogService) invalidateRestaurantCache(ctx context.Context, id uuid.UUID) {
	if s.multiLevelCache == nil {
		return
	}
	s.multiLevelCache.Delete(context.Background(), "restaurant:"+id.String())
	s.multiLevelCache.DeletePattern(context.Background(), "menu:"+id.String()+":*")
}

// invalidateMenuCache drops cached menu listings for a restaurant.
func (s *CatalogService) invalidateMenuCache(ctx context.Context, restaurantID uuid.UUID) {
	if s.multiLevelCache == nil {
		return
	}
	s.multiLevelCache.DeletePattern(context.Background(), "menu:"+restaurantID.String()+":*")
}

// menuCacheKey includes every filter dimension so differently-filtered
// listings never share a cache entry.
func menuCacheKey(restaurantID uuid.UUID, filter model.MenuItemSearchFilter) string {
	veg := "any"
	if filter.IsVeg != nil {
		if *filter.IsVeg {
			veg = "veg"
		} else {
			veg = "nonveg"
		}
	}
	avail := "any"
	if filter.IsAvailable != nil {
		if *filter.IsAvailable {
			avail = "available"
		} else {
			avail = "unavailable"
		}
	}
	tags := append([]string(nil), filter.Tags...)
	sort.Strings(tags)
	return fmt.Sprintf("menu:%s:%d:%d:%s:%s:q=%s:cat=%s:veg=%s:avail=%s:min=%s:max=%s:tags=%s",
		restaurantID.String(), filter.Page, filter.PageSize, filter.SortBy, filter.SortOrder,
		filter.Query, filter.CategoryID.String(), veg, avail,
		filter.MinPrice.String(), filter.MaxPrice.String(), strings.Join(tags, ","))
}

type menuItemsCacheEntry struct {
	Items []*model.MenuItem `json:"items"`
	Total int64             `json:"total"`
}

// scoreFeedItem ranks a restaurant for the home feed.
func scoreFeedItem(item *model.FeedItem) float64 {
	score := 0.0
	if item.Rating != nil {
		score = item.Rating.InexactFloat64() * 10.0
	}
	if item.ReviewCount != nil {
		score += math.Log1p(float64(*item.ReviewCount))
	}
	if item.IsOpen {
		score += 5.0
	}
	return score
}
