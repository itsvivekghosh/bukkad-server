package service

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/bhukkad/admin/internal/model"
	"github.com/bhukkad/admin/internal/repository"
	"github.com/bhukkad/platform/cache"
	"github.com/bhukkad/platform/database"
	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

const (
	featureFlagCachePrefix   = "feature_flag:"
	featureFlagPubSubChannel = "feature_flag_updates"
	featureFlagCacheTTL      = 5 * time.Minute
)

type FeatureFlagService struct {
	db            *database.Pool
	flagRepo      *repository.FeatureFlagRepository
	redisClient   *redis.Client
	cache         *cache.MultiLevelCache
	logger        *zap.Logger
	mu            sync.RWMutex
	localCache    map[string]*model.FeatureFlag
	pubsub        *redis.PubSub
}

func NewFeatureFlagService(
	db *database.Pool,
	flagRepo *repository.FeatureFlagRepository,
	redisClient *redis.Client,
	cache *cache.MultiLevelCache,
	logger *zap.Logger,
) *FeatureFlagService {
	svc := &FeatureFlagService{
		db:          db,
		flagRepo:    flagRepo,
		redisClient: redisClient,
		cache:       cache,
		logger:      logger,
		localCache:  make(map[string]*model.FeatureFlag),
	}

	if redisClient != nil {
		svc.pubsub = redisClient.Subscribe(context.Background(), featureFlagPubSubChannel)
		go svc.listenForUpdates()
	}

	return svc
}

func (s *FeatureFlagService) listenForUpdates() {
	ch := s.pubsub.Channel()
	for msg := range ch {
		var update FlagUpdate
		if err := json.Unmarshal([]byte(msg.Payload), &update); err != nil {
			s.logger.Warn("failed to unmarshal feature flag update", zap.Error(err))
			continue
		}

		s.mu.Lock()
		if update.Action == "delete" {
			delete(s.localCache, update.Key)
			s.cache.Delete(context.Background(), featureFlagCachePrefix+update.Key)
		} else {
			s.localCache[update.Key] = update.Flag
			s.cache.Set(context.Background(), featureFlagCachePrefix+update.Key, update.Flag, featureFlagCacheTTL)
		}
		s.mu.Unlock()
	}
}

type FlagUpdate struct {
	Action string            `json:"action"` // create, update, delete
	Key    string            `json:"key"`
	Flag   *model.FeatureFlag `json:"flag,omitempty"`
}

func (s *FeatureFlagService) CreateFeatureFlag(ctx context.Context, flag *model.FeatureFlag) error {
	flag.ID = uuid.New()
	flag.CreatedAt = time.Now()
	flag.UpdatedAt = time.Now()

	if err := s.flagRepo.CreateFeatureFlag(ctx, flag); err != nil {
		return err
	}

	s.publishUpdate(ctx, "create", flag.Key, flag)
	return nil
}

func (s *FeatureFlagService) GetFeatureFlag(ctx context.Context, key string) (*model.FeatureFlag, error) {
	s.mu.RLock()
	if flag, ok := s.localCache[key]; ok {
		s.mu.RUnlock()
		return flag, nil
	}
	s.mu.RUnlock()

	var cached model.FeatureFlag
	err := s.cache.Get(ctx, featureFlagCachePrefix+key, &cached, func() (interface{}, error) {
		return nil, fmt.Errorf("not found")
	})
	if err == nil && cached.Key != "" {
		s.mu.Lock()
		s.localCache[key] = &cached
		s.mu.Unlock()
		return &cached, nil
	}

	flag, err := s.flagRepo.GetFeatureFlag(ctx, key)
	if err != nil {
		return nil, err
	}

	if flag != nil {
		s.mu.Lock()
		s.localCache[key] = flag
		s.mu.Unlock()
		s.cache.Set(ctx, featureFlagCachePrefix+key, flag, featureFlagCacheTTL)
	}

	return flag, nil
}

func (s *FeatureFlagService) GetFeatureFlags(ctx context.Context, filter model.AdminSearchFilter) ([]*model.FeatureFlag, int64, error) {
	return s.flagRepo.GetFeatureFlags(ctx, filter)
}

func (s *FeatureFlagService) UpdateFeatureFlag(ctx context.Context, flag *model.FeatureFlag) error {
	flag.UpdatedAt = time.Now()

	if err := s.flagRepo.UpdateFeatureFlag(ctx, flag); err != nil {
		return err
	}

	s.publishUpdate(ctx, "update", flag.Key, flag)
	return nil
}

func (s *FeatureFlagService) DeleteFeatureFlag(ctx context.Context, key string) error {
	query := `DELETE FROM feature_flags WHERE key = $1`
	_, err := s.db.Exec(ctx, query, key)
	if err != nil {
		return err
	}

	s.publishUpdate(ctx, "delete", key, nil)
	return nil
}

func (s *FeatureFlagService) EvaluateFlag(ctx context.Context, key string, userID *uuid.UUID, role, email string) (bool, error) {
	flag, err := s.GetFeatureFlag(ctx, key)
	if err != nil {
		return false, err
	}
	if flag == nil {
		return false, nil
	}

	return EvaluateFeatureFlag(flag, userID, role, email), nil
}

func (s *FeatureFlagService) EvaluateFlagsBulk(ctx context.Context, keys []string, userID *uuid.UUID, role, email string) (map[string]bool, error) {
	results := make(map[string]bool)
	for _, key := range keys {
		enabled, err := s.EvaluateFlag(ctx, key, userID, role, email)
		if err != nil {
			return nil, err
		}
		results[key] = enabled
	}
	return results, nil
}

func (s *FeatureFlagService) GetRolloutStatus(ctx context.Context, key string) (*model.FeatureFlagRolloutStatus, error) {
	flag, err := s.GetFeatureFlag(ctx, key)
	if err != nil {
		return nil, err
	}
	if flag == nil {
		return nil, fmt.Errorf("feature flag not found: %s", key)
	}

	exposureCounts, err := s.getExposureCounts(ctx, key)
	if err != nil {
		return nil, err
	}

	return &model.FeatureFlagRolloutStatus{
		Key:            flag.Key,
		Enabled:        flag.Enabled,
		RolloutPct:     flag.RolloutPct,
		ExposureCounts: exposureCounts,
	}, nil
}

func (s *FeatureFlagService) getExposureCounts(ctx context.Context, key string) (map[string]int64, error) {
	query := `SELECT variant, COUNT(*) FROM experiment_exposures WHERE experiment_key = $1 GROUP BY variant`
	rows, err := s.db.Query(ctx, query, key)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	counts := make(map[string]int64)
	for rows.Next() {
		var variant string
		var count int64
		if err := rows.Scan(&variant, &count); err != nil {
			return nil, err
		}
		counts[variant] = count
	}
	return counts, rows.Err()
}

func (s *FeatureFlagService) publishUpdate(ctx context.Context, action, key string, flag *model.FeatureFlag) {
	update := FlagUpdate{
		Action: action,
		Key:    key,
		Flag:   flag,
	}

	payload, err := json.Marshal(update)
	if err != nil {
		s.logger.Warn("failed to marshal feature flag update", zap.Error(err))
		return
	}

	s.redisClient.Publish(ctx, featureFlagPubSubChannel, payload)

	// Invalidate local cache
	s.mu.Lock()
	if action == "delete" {
		delete(s.localCache, key)
	} else {
		s.localCache[key] = flag
	}
	s.mu.Unlock()

	s.cache.Delete(ctx, featureFlagCachePrefix+key)
}

func (s *FeatureFlagService) Close() error {
	if s.pubsub != nil {
		return s.pubsub.Close()
	}
	return nil
}
