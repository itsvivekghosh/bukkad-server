package featureflag

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

// FeatureFlag represents a feature flag
type FeatureFlag struct {
	Key         string                 `json:"key"`
	Name        string                 `json:"name"`
	Description string                 `json:"description"`
	Enabled     bool                   `json:"enabled"`
	Type        FlagType               `json:"type"`
	Rules       []TargetingRule        `json:"rules,omitempty"`
	Variants    map[string]interface{} `json:"variants,omitempty"`
	Default     interface{}            `json:"default,omitempty"`
	CreatedAt   time.Time              `json:"created_at"`
	UpdatedAt   time.Time              `json:"updated_at"`
	CreatedBy   string                 `json:"created_by,omitempty"`
	Tags        []string               `json:"tags,omitempty"`
}

// FlagType represents the type of feature flag
type FlagType string

const (
	FlagTypeBoolean  FlagType = "boolean"
	FlagTypeString   FlagType = "string"
	FlagTypeNumber   FlagType = "number"
	FlagTypeJSON     FlagType = "json"
	FlagTypeRollout  FlagType = "rollout"
)

func (f FlagType) String() string {
	return string(f)
}

// TargetingRule defines a targeting rule for a feature flag
type TargetingRule struct {
	ID          string                 `json:"id"`
	Name        string                 `json:"name"`
	Conditions  []Condition            `json:"conditions"`
	Value       interface{}            `json:"value"`
	Rollout     int                    `json:"rollout,omitempty"` // percentage 0-100
	Priority    int                    `json:"priority"`
	Enabled     bool                   `json:"enabled"`
}

// Condition defines a targeting condition
type Condition struct {
	Attribute string      `json:"attribute"` // e.g., "user.id", "user.email", "tenant.id"
	Operator  Operator    `json:"operator"`
	Value     interface{} `json:"value"`
}

// Operator defines a comparison operator
type Operator string

const (
	OperatorEquals           Operator = "equals"
	OperatorNotEquals        Operator = "not_equals"
	OperatorContains         Operator = "contains"
	OperatorNotContains      Operator = "not_contains"
	OperatorStartsWith       Operator = "starts_with"
	OperatorEndsWith         Operator = "ends_with"
	OperatorMatches          Operator = "matches"          // regex
	OperatorIn               Operator = "in"               // value in list
	OperatorNotIn            Operator = "not_in"
	OperatorGreaterThan      Operator = "greater_than"
	OperatorLessThan         Operator = "less_than"
	OperatorGreaterThanEqual Operator = "greater_than_equal"
	OperatorLessThanEqual    Operator = "less_than_equal"
)

// EvaluationContext provides context for flag evaluation
type EvaluationContext struct {
	UserID     string                 `json:"user_id,omitempty"`
	Email      string                 `json:"email,omitempty"`
	TenantID   string                 `json:"tenant_id,omitempty"`
	Attributes map[string]interface{} `json:"attributes,omitempty"`
	Anonymous  bool                   `json:"anonymous"`
}

// EvaluationResult represents the result of a flag evaluation
type EvaluationResult struct {
	Key       string      `json:"key"`
	Value     interface{} `json:"value"`
	Variant   string      `json:"variant,omitempty"`
	FlagType  FlagType    `json:"flag_type"`
	Reason    string      `json:"reason"`
	Timestamp time.Time   `json:"timestamp"`
}

// Store defines the interface for flag storage
type Store interface {
	Get(ctx context.Context, key string) (*FeatureFlag, error)
	Set(ctx context.Context, flag *FeatureFlag) error
	Delete(ctx context.Context, key string) error
	List(ctx context.Context) ([]*FeatureFlag, error)
	Watch(ctx context.Context, key string) (<-chan *FeatureFlag, error)
}

// InMemoryStore implements Store using in-memory storage
type InMemoryStore struct {
	mu    sync.RWMutex
	flags map[string]*FeatureFlag
}

func NewInMemoryStore() *InMemoryStore {
	return &InMemoryStore{
		flags: make(map[string]*FeatureFlag),
	}
}

func (s *InMemoryStore) Get(ctx context.Context, key string) (*FeatureFlag, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	flag, ok := s.flags[key]
	if !ok {
		return nil, fmt.Errorf("flag not found: %s", key)
	}
	return flag, nil
}

func (s *InMemoryStore) Set(ctx context.Context, flag *FeatureFlag) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	flag.UpdatedAt = time.Now()
	if flag.CreatedAt.IsZero() {
		flag.CreatedAt = time.Now()
	}
	s.flags[flag.Key] = flag
	return nil
}

func (s *InMemoryStore) Delete(ctx context.Context, key string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.flags[key]; !ok {
		return fmt.Errorf("flag not found: %s", key)
	}
	delete(s.flags, key)
	return nil
}

func (s *InMemoryStore) List(ctx context.Context) ([]*FeatureFlag, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	flags := make([]*FeatureFlag, 0, len(s.flags))
	for _, flag := range s.flags {
		flags = append(flags, flag)
	}
	return flags, nil
}

func (s *InMemoryStore) Watch(ctx context.Context, key string) (<-chan *FeatureFlag, error) {
	ch := make(chan *FeatureFlag, 1)

	flag, err := s.Get(ctx, key)
	if err != nil {
		close(ch)
		return nil, err
	}

	ch <- flag
	close(ch)
	return ch, nil
}

// RedisStore implements Store using Redis
type RedisStore struct {
	client    *redis.Client
	keyPrefix string
	pubsub    *redis.PubSub
	mu        sync.Mutex
	watchers  map[string][]chan *FeatureFlag
}

func NewRedisStore(client *redis.Client) *RedisStore {
	return &RedisStore{
		client:    client,
		keyPrefix: "featureflag:",
		watchers:  make(map[string][]chan *FeatureFlag),
	}
}

func (s *RedisStore) Get(ctx context.Context, key string) (*FeatureFlag, error) {
	data, err := s.client.Get(ctx, s.keyPrefix+key).Bytes()
	if err == redis.Nil {
		return nil, fmt.Errorf("flag not found: %s", key)
	}
	if err != nil {
		return nil, err
	}

	var flag FeatureFlag
	if err := json.Unmarshal(data, &flag); err != nil {
		return nil, err
	}
	return &flag, nil
}

func (s *RedisStore) Set(ctx context.Context, flag *FeatureFlag) error {
	flag.UpdatedAt = time.Now()
	if flag.CreatedAt.IsZero() {
		flag.CreatedAt = time.Now()
	}

	data, err := json.Marshal(flag)
	if err != nil {
		return err
	}

	if err := s.client.Set(ctx, s.keyPrefix+flag.Key, data, 0).Err(); err != nil {
		return err
	}

	// Publish update
	s.publishUpdate(flag)
	return nil
}

func (s *RedisStore) Delete(ctx context.Context, key string) error {
	err := s.client.Del(ctx, s.keyPrefix+key).Err()
	if err == redis.Nil {
		return fmt.Errorf("flag not found: %s", key)
	}

	// Publish deletion
	s.publishDeletion(key)
	return err
}

func (s *RedisStore) List(ctx context.Context) ([]*FeatureFlag, error) {
	keys, err := s.client.Keys(ctx, s.keyPrefix+"*").Result()
	if err != nil {
		return nil, err
	}

	flags := make([]*FeatureFlag, 0, len(keys))
	for _, key := range keys {
		data, err := s.client.Get(ctx, key).Bytes()
		if err != nil {
			continue
		}

		var flag FeatureFlag
		if err := json.Unmarshal(data, &flag); err != nil {
			continue
		}
		flags = append(flags, &flag)
	}
	return flags, nil
}

func (s *RedisStore) Watch(ctx context.Context, key string) (<-chan *FeatureFlag, error) {
	ch := make(chan *FeatureFlag, 1)

	s.mu.Lock()
	s.watchers[key] = append(s.watchers[key], ch)
	s.mu.Unlock()

	// Send current value
	flag, err := s.Get(ctx, key)
	if err == nil {
		ch <- flag
	}

	return ch, nil
}

func (s *RedisStore) publishUpdate(flag *FeatureFlag) {
	_, _ = json.Marshal(flag)
	s.client.Publish(context.Background(), "featureflag:updates", s.keyPrefix+flag.Key)

	s.mu.Lock()
	defer s.mu.Unlock()

	if watchers, ok := s.watchers[flag.Key]; ok {
		for _, ch := range watchers {
			select {
			case ch <- flag:
			default:
			}
		}
	}
}

func (s *RedisStore) publishDeletion(key string) {
	s.client.Publish(context.Background(), "featureflag:deletions", s.keyPrefix+key)

	s.mu.Lock()
	defer s.mu.Unlock()

	if watchers, ok := s.watchers[key]; ok {
		for _, ch := range watchers {
			close(ch)
		}
		delete(s.watchers, key)
	}
}

// Evaluator evaluates feature flags
type Evaluator struct {
	store Store
}

func NewEvaluator(store Store) *Evaluator {
	return &Evaluator{store: store}
}

func (e *Evaluator) Evaluate(ctx context.Context, key string, ctxEval *EvaluationContext) (*EvaluationResult, error) {
	flag, err := e.store.Get(ctx, key)
	if err != nil {
		return &EvaluationResult{
			Key:       key,
			Value:     nil,
			FlagType:  FlagTypeBoolean,
			Reason:    "flag_not_found",
			Timestamp: time.Now(),
		}, nil
	}

	if !flag.Enabled {
		return &EvaluationResult{
			Key:       key,
			Value:     flag.Default,
			Variant:   "disabled",
			FlagType:  flag.Type,
			Reason:    "flag_disabled",
			Timestamp: time.Now(),
		}, nil
	}

	// Evaluate targeting rules in priority order
	for _, rule := range flag.Rules {
		if !rule.Enabled {
			continue
		}

		matches, err := e.evaluateRule(ctxEval, rule)
		if err != nil {
			continue
		}

		if matches {
			// Check rollout percentage
			if rule.Rollout > 0 && rule.Rollout < 100 {
				if !e.inRollout(ctxEval, rule.Rollout, key) {
					continue
				}
			}

			return &EvaluationResult{
				Key:       key,
				Value:     rule.Value,
				Variant:   rule.Name,
				FlagType:  flag.Type,
				Reason:    "rule_matched",
				Timestamp: time.Now(),
			}, nil
		}
	}

	// No rules matched, return default
	return &EvaluationResult{
		Key:       key,
		Value:     flag.Default,
		Variant:   "default",
		FlagType:  flag.Type,
		Reason:    "default",
		Timestamp: time.Now(),
	}, nil
}

func (e *Evaluator) evaluateRule(ctx *EvaluationContext, rule TargetingRule) (bool, error) {
	if !rule.Enabled {
		return false, nil
	}

	for _, condition := range rule.Conditions {
		matches, err := e.evaluateCondition(ctx, condition)
		if err != nil {
			return false, err
		}
		if !matches {
			return false, nil
		}
	}
	return true, nil
}

func (e *Evaluator) evaluateCondition(ctx *EvaluationContext, condition Condition) (bool, error) {
	var actualValue interface{}

	// Get attribute value from context
	switch condition.Attribute {
	case "user.id":
		actualValue = ctx.UserID
	case "user.email":
		actualValue = ctx.Email
	case "tenant.id":
		actualValue = ctx.TenantID
	default:
		actualValue = ctx.Attributes[condition.Attribute]
	}

	if actualValue == nil {
		return false, nil
	}

	return e.compareValues(condition.Operator, actualValue, condition.Value)
}

func (e *Evaluator) compareValues(op Operator, actual, expected interface{}) (bool, error) {
	switch op {
	case OperatorEquals:
		return e.valuesEqual(actual, expected), nil
	case OperatorNotEquals:
		return !e.valuesEqual(actual, expected), nil
	case OperatorContains:
		return e.stringContains(actual, expected), nil
	case OperatorNotContains:
		return !e.stringContains(actual, expected), nil
	case OperatorStartsWith:
		return e.stringStartsWith(actual, expected), nil
	case OperatorEndsWith:
		return e.stringEndsWith(actual, expected), nil
	case OperatorMatches:
		return e.regexMatch(actual, expected), nil
	case OperatorIn:
		return e.valueInList(actual, expected), nil
	case OperatorNotIn:
		return !e.valueInList(actual, expected), nil
	case OperatorGreaterThan:
		return e.compareNumeric(actual, expected, func(a, b float64) bool { return a > b })
	case OperatorLessThan:
		return e.compareNumeric(actual, expected, func(a, b float64) bool { return a < b })
	case OperatorGreaterThanEqual:
		return e.compareNumeric(actual, expected, func(a, b float64) bool { return a >= b })
	case OperatorLessThanEqual:
		return e.compareNumeric(actual, expected, func(a, b float64) bool { return a <= b })
	default:
		return false, fmt.Errorf("unknown operator: %s", op)
	}
}

func (e *Evaluator) valuesEqual(a, b interface{}) bool {
	return fmt.Sprintf("%v", a) == fmt.Sprintf("%v", b)
}

func (e *Evaluator) stringContains(actual, expected interface{}) bool {
	actualStr := fmt.Sprintf("%v", actual)
	expectedStr := fmt.Sprintf("%v", expected)
	return len(actualStr) >= len(expectedStr) &&
		(actualStr == expectedStr ||
			len(actualStr) > len(expectedStr) &&
			(actualStr[:len(expectedStr)] == expectedStr ||
				actualStr[len(actualStr)-len(expectedStr):] == expectedStr ||
				containsSubstring(actualStr, expectedStr)))
}

func containsSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

func (e *Evaluator) stringStartsWith(actual, expected interface{}) bool {
	actualStr := fmt.Sprintf("%v", actual)
	expectedStr := fmt.Sprintf("%v", expected)
	return len(actualStr) >= len(expectedStr) && actualStr[:len(expectedStr)] == expectedStr
}

func (e *Evaluator) stringEndsWith(actual, expected interface{}) bool {
	actualStr := fmt.Sprintf("%v", actual)
	expectedStr := fmt.Sprintf("%v", expected)
	return len(actualStr) >= len(expectedStr) && actualStr[len(actualStr)-len(expectedStr):] == expectedStr
}

func (e *Evaluator) valueInList(actual, expected interface{}) bool {
	expectedList, ok := expected.([]interface{})
	if !ok {
		return false
	}
	actualStr := fmt.Sprintf("%v", actual)
	for _, v := range expectedList {
		if fmt.Sprintf("%v", v) == actualStr {
			return true
		}
	}
	return false
}

func (e *Evaluator) regexMatch(actual, expected interface{}) bool {
	// Simplified - in production use regexp package
	return false
}

func (e *Evaluator) compareNumeric(actual, expected interface{}, fn func(float64, float64) bool) (bool, error) {
	actualFloat, ok1 := toFloat64(actual)
	expectedFloat, ok2 := toFloat64(expected)
	if !ok1 || !ok2 {
		return false, fmt.Errorf("cannot compare non-numeric values")
	}
	return fn(actualFloat, expectedFloat), nil
}

func toFloat64(v interface{}) (float64, bool) {
	switch val := v.(type) {
	case int:
		return float64(val), true
	case int64:
		return float64(val), true
	case float64:
		return val, true
	case float32:
		return float64(val), true
	case string:
		var f float64
		_, err := fmt.Sscanf(val, "%f", &f)
		return f, err == nil
	default:
		return 0, false
	}
}

func (e *Evaluator) inRollout(ctx *EvaluationContext, rollout int, flagKey string) bool {
	// Use consistent hashing based on user ID and flag key
	if ctx.UserID == "" {
		return false
	}

	hash := simpleHash(ctx.UserID + flagKey)
	return (hash % 100) < rollout
}

func simpleHash(s string) int {
	h := 0
	for i := 0; i < len(s); i++ {
		h = h*31 + int(s[i])
	}
	if h < 0 {
		h = -h
	}
	return h
}

// FeatureFlagManager manages feature flags
type FeatureFlagManager struct {
	evaluator *Evaluator
	store     Store
	mu        sync.RWMutex
	cache     map[string]*FeatureFlag
	cacheTTL  time.Duration
	lastSync  time.Time
}

func NewFeatureFlagManager(store Store) *FeatureFlagManager {
	return &FeatureFlagManager{
		evaluator: NewEvaluator(store),
		store:     store,
		cache:     make(map[string]*FeatureFlag),
		cacheTTL:  5 * time.Minute,
	}
}

func (m *FeatureFlagManager) Evaluate(ctx context.Context, key string, ctxEval *EvaluationContext) (*EvaluationResult, error) {
	return m.evaluator.Evaluate(ctx, key, ctxEval)
}

func (m *FeatureFlagManager) EvaluateBoolean(ctx context.Context, key string, ctxEval *EvaluationContext) (bool, error) {
	result, err := m.Evaluate(ctx, key, ctxEval)
	if err != nil {
		return false, err
	}

	if result.Value == nil {
		return false, nil
	}

	switch v := result.Value.(type) {
	case bool:
		return v, nil
	case string:
		return v == "true", nil
	case int, int64, float64:
		return result.Value != 0 && result.Value != 0.0, nil
	default:
		return false, nil
	}
}

func (m *FeatureFlagManager) EvaluateString(ctx context.Context, key string, ctxEval *EvaluationContext) (string, error) {
	result, err := m.Evaluate(ctx, key, ctxEval)
	if err != nil {
		return "", err
	}

	if result.Value == nil {
		return "", nil
	}

	return fmt.Sprintf("%v", result.Value), nil
}

func (m *FeatureFlagManager) EvaluateNumber(ctx context.Context, key string, ctxEval *EvaluationContext) (float64, error) {
	result, err := m.Evaluate(ctx, key, ctxEval)
	if err != nil {
		return 0, err
	}

	if result.Value == nil {
		return 0, nil
	}

	val, ok := toFloat64(result.Value)
	if !ok {
		return 0, fmt.Errorf("value is not a number")
	}
	return val, nil
}

func (m *FeatureFlagManager) GetFlag(ctx context.Context, key string) (*FeatureFlag, error) {
	return m.store.Get(ctx, key)
}

func (m *FeatureFlagManager) SetFlag(ctx context.Context, flag *FeatureFlag) error {
	return m.store.Set(ctx, flag)
}

func (m *FeatureFlagManager) DeleteFlag(ctx context.Context, key string) error {
	return m.store.Delete(ctx, key)
}

func (m *FeatureFlagManager) ListFlags(ctx context.Context) ([]*FeatureFlag, error) {
	return m.store.List(ctx)
}

func (m *FeatureFlagManager) SyncCache(ctx context.Context) error {
	flags, err := m.store.List(ctx)
	if err != nil {
		return err
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	m.cache = make(map[string]*FeatureFlag)
	for _, flag := range flags {
		m.cache[flag.Key] = flag
	}
	m.lastSync = time.Now()

	return nil
}

// Metrics
var (
	FlagEvaluationsTotal = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "feature_flag_evaluations_total",
		Help: "Total number of feature flag evaluations",
	}, []string{"flag_key", "result", "variant"})

	FlagEvaluationDuration = promauto.NewHistogramVec(prometheus.HistogramOpts{
		Name:    "feature_flag_evaluation_duration_seconds",
		Help:    "Duration of feature flag evaluations",
		Buckets: []float64{.001, .005, .01, .05, .1, .5},
	}, []string{"flag_key"})
)
