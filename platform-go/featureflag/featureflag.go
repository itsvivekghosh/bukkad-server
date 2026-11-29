package featureflag

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"
)

type FeatureFlag struct {
	Key         string            `json:"key"`
	Name        string            `json:"name"`
	Description string            `json:"description"`
	Enabled     bool              `json:"enabled"`
	Rollout     int               `json:"rollout"` // Percentage 0-100
	Rules       []TargetingRule   `json:"rules"`
	Variants    map[string]string `json:"variants"`
	CreatedAt   time.Time         `json:"created_at"`
	UpdatedAt   time.Time         `json:"updated_at"`
	CreatedBy   string            `json:"created_by"`
}

type TargetingRule struct {
	Attribute string      `json:"attribute"`
	Operator  string      `json:"operator"`
	Value     interface{} `json:"value"`
	Rollout   int         `json:"rollout"`
	Variants  map[string]string `json:"variants"`
}

type FeatureFlagStore interface {
	Get(ctx context.Context, key string) (*FeatureFlag, error)
	Set(ctx context.Context, flag *FeatureFlag) error
	Delete(ctx context.Context, key string) error
	List(ctx context.Context) ([]*FeatureFlag, error)
	Exists(ctx context.Context, key string) (bool, error)
}

type InMemoryFeatureFlagStore struct {
	flags map[string]*FeatureFlag
	mu    sync.RWMutex
}

func NewInMemoryFeatureFlagStore() *InMemoryFeatureFlagStore {
	return &InMemoryFeatureFlagStore{
		flags: make(map[string]*FeatureFlag),
	}
}

func (s *InMemoryFeatureFlagStore) Get(ctx context.Context, key string) (*FeatureFlag, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	flag, ok := s.flags[key]
	if !ok {
		return nil, fmt.Errorf("feature flag not found: %s", key)
	}
	return flag, nil
}

func (s *InMemoryFeatureFlagStore) Set(ctx context.Context, flag *FeatureFlag) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	flag.UpdatedAt = time.Now()
	if flag.CreatedAt.IsZero() {
		flag.CreatedAt = time.Now()
	}
	s.flags[flag.Key] = flag
	return nil
}

func (s *InMemoryFeatureFlagStore) Delete(ctx context.Context, key string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.flags, key)
	return nil
}

func (s *InMemoryFeatureFlagStore) List(ctx context.Context) ([]*FeatureFlag, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	flags := make([]*FeatureFlag, 0, len(s.flags))
	for _, flag := range s.flags {
		flags = append(flags, flag)
	}
	return flags, nil
}

func (s *InMemoryFeatureFlagStore) Exists(ctx context.Context, key string) (bool, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	_, ok := s.flags[key]
	return ok, nil
}

type RedisFeatureFlagStore struct {
	client *redis.Client
}

func NewRedisFeatureFlagStore(client *redis.Client) *RedisFeatureFlagStore {
	return &RedisFeatureFlagStore{client: client}
}

func (s *RedisFeatureFlagStore) Get(ctx context.Context, key string) (*FeatureFlag, error) {
	data, err := s.client.Get(ctx, "featureflag:"+key).Bytes()
	if err != nil {
		if err == redis.Nil {
			return nil, fmt.Errorf("feature flag not found: %s", key)
		}
		return nil, err
	}

	var flag FeatureFlag
	err = json.Unmarshal(data, &flag)
	if err != nil {
		return nil, err
	}
	return &flag, nil
}

func (s *RedisFeatureFlagStore) Set(ctx context.Context, flag *FeatureFlag) error {
	data, err := json.Marshal(flag)
	if err != nil {
		return err
	}
	return s.client.Set(ctx, "featureflag:"+flag.Key, data, 0).Err()
}

func (s *RedisFeatureFlagStore) Delete(ctx context.Context, key string) error {
	return s.client.Del(ctx, "featureflag:"+key).Err()
}

func (s *RedisFeatureFlagStore) List(ctx context.Context) ([]*FeatureFlag, error) {
	keys, err := s.client.Keys(ctx, "featureflag:*").Result()
	if err != nil {
		return nil, err
	}

	flags := make([]*FeatureFlag, 0, len(keys))
	for _, key := range keys {
		flag, err := s.Get(ctx, key)
		if err != nil {
			continue
		}
		flags = append(flags, flag)
	}
	return flags, nil
}

func (s *RedisFeatureFlagStore) Exists(ctx context.Context, key string) (bool, error) {
	count, err := s.client.Exists(ctx, "featureflag:"+key).Result()
	return count > 0, err
}

type FeatureFlagManager struct {
	store FeatureFlagStore
}

func NewFeatureFlagManager(store FeatureFlagStore) *FeatureFlagManager {
	return &FeatureFlagManager{store: store}
}

func (m *FeatureFlagManager) Create(ctx context.Context, flag *FeatureFlag) error {
	exists, err := m.store.Exists(ctx, flag.Key)
	if err != nil {
		return err
	}
	if exists {
		return fmt.Errorf("feature flag already exists: %s", flag.Key)
	}
	return m.store.Set(ctx, flag)
}

func (m *FeatureFlagManager) Update(ctx context.Context, flag *FeatureFlag) error {
	exists, err := m.store.Exists(ctx, flag.Key)
	if err != nil {
		return err
	}
	if !exists {
		return fmt.Errorf("feature flag not found: %s", flag.Key)
	}
	return m.store.Set(ctx, flag)
}

func (m *FeatureFlagManager) Delete(ctx context.Context, key string) error {
	return m.store.Delete(ctx, key)
}

func (m *FeatureFlagManager) Get(ctx context.Context, key string) (*FeatureFlag, error) {
	return m.store.Get(ctx, key)
}

func (m *FeatureFlagManager) List(ctx context.Context) ([]*FeatureFlag, error) {
	return m.store.List(ctx)
}

func (m *FeatureFlagManager) IsEnabled(ctx context.Context, key string, userID string, attributes map[string]interface{}) (bool, string, error) {
	flag, err := m.store.Get(ctx, key)
	if err != nil {
		return false, "", err
	}

	if !flag.Enabled {
		return false, "", nil
	}

	// Check targeting rules
	for _, rule := range flag.Rules {
		if m.matchesRule(rule, userID, attributes) {
			// Check rollout percentage
			if rule.Rollout > 0 {
				return m.rollout(userID, rule.Rollout), rule.Variants["true"], nil
			}
			return true, rule.Variants["true"], nil
		}
	}

	// Check global rollout
	if flag.Rollout > 0 {
		return m.rollout(userID, flag.Rollout), flag.Variants["true"], nil
	}

	return true, flag.Variants["true"], nil
}

func (m *FeatureFlagManager) GetVariant(ctx context.Context, key string, userID string, attributes map[string]interface{}) (string, error) {
	flag, err := m.store.Get(ctx, key)
	if err != nil {
		return "", err
	}

	if !flag.Enabled {
		return "", fmt.Errorf("feature flag not enabled")
	}

	// Check targeting rules
	for _, rule := range flag.Rules {
		if m.matchesRule(rule, userID, attributes) {
			if rule.Rollout > 0 {
				if m.rollout(userID, rule.Rollout) {
					return rule.Variants["true"], nil
				}
				return rule.Variants["false"], nil
			}
			return rule.Variants["true"], nil
		}
	}

	// Check global rollout
	if flag.Rollout > 0 {
		if m.rollout(userID, flag.Rollout) {
			return flag.Variants["true"], nil
		}
		return flag.Variants["false"], nil
	}

	return flag.Variants["true"], nil
}

func (m *FeatureFlagManager) matchesRule(rule TargetingRule, userID string, attributes map[string]interface{}) bool {
	value, ok := attributes[rule.Attribute]
	if !ok {
		return false
	}

	switch rule.Operator {
	case "equals":
		return value == rule.Value
	case "not_equals":
		return value != rule.Value
	case "contains":
		if str, ok := value.(string); ok {
			if valStr, ok := rule.Value.(string); ok {
				return contains(str, valStr)
			}
		}
	case "not_contains":
		if str, ok := value.(string); ok {
			if valStr, ok := rule.Value.(string); ok {
				return !contains(str, valStr)
			}
		}
	case "in":
		if vals, ok := rule.Value.([]interface{}); ok {
			for _, v := range vals {
				if v == value {
					return true
				}
			}
			return false
		}
	case "not_in":
		if vals, ok := rule.Value.([]interface{}); ok {
			for _, v := range vals {
				if v == value {
					return false
				}
			}
			return true
		}
	case "greater_than":
		return compareNumbers(value, rule.Value) > 0
	case "less_than":
		return compareNumbers(value, rule.Value) < 0
	case "greater_equal":
		return compareNumbers(value, rule.Value) >= 0
	case "less_equal":
		return compareNumbers(value, rule.Value) <= 0
	default:
		return false
	}
	return false
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > len(substr) && (s[:len(substr)] == substr || s[len(s)-len(substr):] == substr || containsMiddle(s, substr)))
}

func containsMiddle(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

func compareNumbers(a, b interface{}) int {
	aFloat, aOk := toFloat64(a)
	bFloat, bOk := toFloat64(b)
	if !aOk || !bOk {
		return 0
	}
	if aFloat < bFloat {
		return -1
	}
	if aFloat > bFloat {
		return 1
	}
	return 0
}

func toFloat64(v interface{}) (float64, bool) {
	switch v := v.(type) {
	case int:
		return float64(v), true
	case int64:
		return float64(v), true
	case float64:
		return v, true
	case float32:
		return float64(v), true
	default:
		return 0, false
	}
}

func (m *FeatureFlagManager) rollout(userID string, percentage int) bool {
	if percentage >= 100 {
		return true
	}
	if percentage <= 0 {
		return false
	}

	hash := hashString(userID)
	return (hash % 100) < percentage
}

func hashString(s string) int {
	h := 0
	for _, c := range s {
		h = 31*h + int(c)
	}
	if h < 0 {
		h = -h
	}
	return h
}