package cache

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

// InvalidationMessage represents a cache invalidation message
type InvalidationMessage struct {
	Pattern   string    `json:"pattern"`
	Keys      []string  `json:"keys,omitempty"`
	Timestamp time.Time `json:"timestamp"`
	Source    string    `json:"source"`
}

// CacheInvalidator defines the interface for cache invalidation
type CacheInvalidator interface {
	// InvalidatePattern invalidates all keys matching a pattern using SCAN + DEL
	InvalidatePattern(ctx context.Context, pattern string) (int64, error)

	// InvalidateKeys invalidates specific keys
	InvalidateKeys(ctx context.Context, keys []string) (int64, error)

	// InvalidateAll invalidates all keys with the cache prefix
	InvalidateAll(ctx context.Context) (int64, error)
}

// CacheInvalidationSubscriber defines the interface for subscribing to invalidation events
type CacheInvalidationSubscriber interface {
	// Subscribe subscribes to invalidation events on a channel
	Subscribe(ctx context.Context, channel string) error

	// Unsubscribe unsubscribes from invalidation events
	Unsubscribe(ctx context.Context, channel string) error

	// OnInvalidation sets the callback for invalidation events
	OnInvalidation(handler func(ctx context.Context, msg *InvalidationMessage))
}

// CacheInvalidationListenerStarter starts and manages the invalidation listener
type CacheInvalidationListenerStarter interface {
	// Start starts the invalidation listener
	Start(ctx context.Context) error

	// Stop stops the invalidation listener
	Stop() error

	// IsRunning returns whether the listener is running
	IsRunning() bool
}

// redisCacheInvalidator implements CacheInvalidator for Redis
type redisCacheInvalidator struct {
	client    *redis.Client
	keyPrefix string
	logger    *zap.Logger
}

// NewRedisCacheInvalidator creates a new Redis cache invalidator
func NewRedisCacheInvalidator(client *redis.Client, keyPrefix string, logger *zap.Logger) CacheInvalidator {
	if keyPrefix == "" {
		keyPrefix = "cache"
	}
	if logger == nil {
		logger = zap.L().Named("cache.invalidator")
	}
	return &redisCacheInvalidator{
		client:    client,
		keyPrefix: keyPrefix,
		logger:    logger,
	}
}

// InvalidatePattern invalidates all keys matching a pattern using SCAN + DEL
func (r *redisCacheInvalidator) InvalidatePattern(ctx context.Context, pattern string) (int64, error) {
	fullPattern := r.keyPrefix + ":" + pattern
	r.logger.Debug("Invalidating pattern", zap.String("pattern", fullPattern))

	var totalDeleted int64
	var cursor uint64

	for {
		keys, nextCursor, err := r.client.Scan(ctx, cursor, fullPattern, 100).Result()
		if err != nil {
			r.logger.Error("Failed to scan keys", zap.Error(err), zap.String("pattern", fullPattern))
			return totalDeleted, fmt.Errorf("scan failed: %w", err)
		}

		if len(keys) > 0 {
			deleted, err := r.client.Del(ctx, keys...).Result()
			if err != nil {
				r.logger.Error("Failed to delete keys", zap.Error(err), zap.Int("count", len(keys)))
				return totalDeleted, fmt.Errorf("delete failed: %w", err)
			}
			totalDeleted += deleted
			r.logger.Debug("Deleted keys", zap.Int64("count", deleted), zap.Strings("keys", keys))
		}

		cursor = nextCursor
		if cursor == 0 {
			break
		}

		// Check context cancellation
		select {
		case <-ctx.Done():
			return totalDeleted, ctx.Err()
		default:
		}
	}

	r.logger.Info("Pattern invalidation complete", zap.String("pattern", fullPattern), zap.Int64("deleted", totalDeleted))
	return totalDeleted, nil
}

// InvalidateKeys invalidates specific keys
func (r *redisCacheInvalidator) InvalidateKeys(ctx context.Context, keys []string) (int64, error) {
	if len(keys) == 0 {
		return 0, nil
	}

	fullKeys := make([]string, len(keys))
	for i, key := range keys {
		fullKeys[i] = r.keyPrefix + ":" + key
	}

	deleted, err := r.client.Del(ctx, fullKeys...).Result()
	if err != nil {
		r.logger.Error("Failed to delete keys", zap.Error(err), zap.Int("count", len(keys)))
		return 0, fmt.Errorf("delete failed: %w", err)
	}

	r.logger.Info("Keys invalidated", zap.Int64("deleted", deleted))
	return deleted, nil
}

// InvalidateAll invalidates all keys with the cache prefix
func (r *redisCacheInvalidator) InvalidateAll(ctx context.Context) (int64, error) {
	return r.InvalidatePattern(ctx, "*")
}

// redisCacheInvalidationSubscriber implements CacheInvalidationSubscriber for Redis pub/sub
type redisCacheInvalidationSubscriber struct {
	client     *redis.Client
	pubsub     *redis.PubSub
	handler    func(ctx context.Context, msg *InvalidationMessage)
	channels   []string
	mu         sync.RWMutex
	running    bool
	stopCh     chan struct{}
	logger     *zap.Logger
}

// NewRedisCacheInvalidationSubscriber creates a new Redis cache invalidation subscriber
func NewRedisCacheInvalidationSubscriber(client *redis.Client, logger *zap.Logger) CacheInvalidationSubscriber {
	if logger == nil {
		logger = zap.L().Named("cache.invalidation.subscriber")
	}
	return &redisCacheInvalidationSubscriber{
		client:   client,
		channels: make([]string, 0),
		stopCh:   make(chan struct{}),
		logger:   logger,
	}
}

func (s *redisCacheInvalidationSubscriber) Subscribe(ctx context.Context, channel string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.pubsub == nil {
		s.pubsub = s.client.Subscribe(ctx, channel)
	} else {
		if err := s.pubsub.Subscribe(ctx, channel); err != nil {
			return err
		}
	}

	s.channels = append(s.channels, channel)
	s.logger.Info("Subscribed to invalidation channel", zap.String("channel", channel))

	// Start listening if not already running
	if !s.running {
		s.running = true
		go s.listen()
	}

	return nil
}

func (s *redisCacheInvalidationSubscriber) Unsubscribe(ctx context.Context, channel string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.pubsub != nil {
		if err := s.pubsub.Unsubscribe(ctx, channel); err != nil {
			return err
		}
	}

	// Remove from channels list
	newChannels := make([]string, 0, len(s.channels))
	for _, ch := range s.channels {
		if ch != channel {
			newChannels = append(newChannels, ch)
		}
	}
	s.channels = newChannels

	s.logger.Info("Unsubscribed from invalidation channel", zap.String("channel", channel))

	// Stop listening if no more channels
	if len(s.channels) == 0 && s.running {
		close(s.stopCh)
		s.running = false
	}

	return nil
}

func (s *redisCacheInvalidationSubscriber) OnInvalidation(handler func(ctx context.Context, msg *InvalidationMessage)) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.handler = handler
}

func (s *redisCacheInvalidationSubscriber) listen() {
	for {
		select {
		case <-s.stopCh:
			if s.pubsub != nil {
				s.pubsub.Close()
			}
			return
		default:
			msg, err := s.pubsub.ReceiveMessage(context.Background())
			if err != nil {
				s.logger.Error("Error receiving invalidation message", zap.Error(err))
				time.Sleep(100 * time.Millisecond)
				continue
			}

			// Parse invalidation message
			invalMsg := &InvalidationMessage{}
			if err := parseInvalidationMessage(msg.Payload, invalMsg); err != nil {
				s.logger.Error("Failed to parse invalidation message", zap.Error(err), zap.String("payload", msg.Payload))
				continue
			}

			s.mu.RLock()
			handler := s.handler
			s.mu.RUnlock()

			if handler != nil {
				ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
				handler(ctx, invalMsg)
				cancel()
			}
		}
	}
}

func parseInvalidationMessage(payload string, msg *InvalidationMessage) error {
	// Simple parsing - in production use JSON unmarshaling
	// Format: pattern|key1,key2,key3|timestamp|source
	parts := strings.Split(payload, "|")
	if len(parts) < 4 {
		return fmt.Errorf("invalid message format")
	}

	msg.Pattern = parts[0]
	if parts[1] != "" {
		msg.Keys = strings.Split(parts[1], ",")
	}

	if ts, err := time.Parse(time.RFC3339, parts[2]); err == nil {
		msg.Timestamp = ts
	} else {
		msg.Timestamp = time.Now()
	}

	msg.Source = parts[3]
	return nil
}

// redisCacheInvalidationListenerStarter implements CacheInvalidationListenerStarter
type redisCacheInvalidationListenerStarter struct {
	subscriber   CacheInvalidationSubscriber
	invalidator  CacheInvalidator
	channels     []string
	localCache   *CacheAside // Optional local cache to invalidate
	logger       *zap.Logger
	running      bool
	stopCh       chan struct{}
	mu           sync.Mutex
}

// NewCacheInvalidationListenerStarter creates a new invalidation listener starter
func NewCacheInvalidationListenerStarter(
	subscriber CacheInvalidationSubscriber,
	invalidator CacheInvalidator,
	channels []string,
	localCache *CacheAside,
	logger *zap.Logger,
) CacheInvalidationListenerStarter {
	if logger == nil {
		logger = zap.L().Named("cache.invalidation.listener")
	}
	return &redisCacheInvalidationListenerStarter{
		subscriber:  subscriber,
		invalidator: invalidator,
		channels:    channels,
		localCache:  localCache,
		logger:      logger,
		stopCh:      make(chan struct{}),
	}
}

func (s *redisCacheInvalidationListenerStarter) Start(ctx context.Context) error {
	s.mu.Lock()
	if s.running {
		s.mu.Unlock()
		return nil
	}
	s.running = true
	s.stopCh = make(chan struct{})
	s.mu.Unlock()

	// Subscribe to all channels
	for _, channel := range s.channels {
		if err := s.subscriber.Subscribe(ctx, channel); err != nil {
			s.logger.Error("Failed to subscribe to channel", zap.Error(err), zap.String("channel", channel))
			s.Stop()
			return fmt.Errorf("subscribe failed: %w", err)
		}
	}

	// Set up handler
	s.subscriber.OnInvalidation(func(ctx context.Context, msg *InvalidationMessage) {
		s.handleInvalidation(ctx, msg)
	})

	s.logger.Info("Cache invalidation listener started", zap.Strings("channels", s.channels))
	return nil
}

func (s *redisCacheInvalidationListenerStarter) Stop() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if !s.running {
		return nil
	}

	close(s.stopCh)
	s.running = false

	// Unsubscribe from all channels
	ctx := context.Background()
	for _, channel := range s.channels {
		if err := s.subscriber.Unsubscribe(ctx, channel); err != nil {
			s.logger.Error("Failed to unsubscribe", zap.Error(err), zap.String("channel", channel))
		}
	}

	s.logger.Info("Cache invalidation listener stopped")
	return nil
}

func (s *redisCacheInvalidationListenerStarter) IsRunning() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.running
}

func (s *redisCacheInvalidationListenerStarter) handleInvalidation(ctx context.Context, msg *InvalidationMessage) {
	s.logger.Debug("Handling invalidation", zap.String("pattern", msg.Pattern), zap.Int("keys", len(msg.Keys)))

	// Invalidate from Redis
	if len(msg.Keys) > 0 {
		if _, err := s.invalidator.InvalidateKeys(ctx, msg.Keys); err != nil {
			s.logger.Error("Failed to invalidate keys from Redis", zap.Error(err))
		}
	} else if msg.Pattern != "" {
		if _, err := s.invalidator.InvalidatePattern(ctx, msg.Pattern); err != nil {
			s.logger.Error("Failed to invalidate pattern from Redis", zap.Error(err))
		}
	}

	// Invalidate from local cache if available
	if s.localCache != nil {
		if len(msg.Keys) > 0 {
			for _, key := range msg.Keys {
				s.localCache.Delete(ctx, key)
			}
		} else if msg.Pattern != "" {
			s.localCache.DeletePattern(ctx, msg.Pattern)
		}
	}
}

// PublishInvalidation publishes an invalidation message to a Redis channel
func PublishInvalidation(ctx context.Context, client *redis.Client, channel, pattern string, keys []string, source string) error {
	msg := InvalidationMessage{
		Pattern:   pattern,
		Keys:      keys,
		Timestamp: time.Now(),
		Source:    source,
	}

	// Serialize message
	payload := fmt.Sprintf("%s:%s|%s|%s",
		msg.Pattern,
		strings.Join(msg.Keys, ","),
		msg.Timestamp.Format(time.RFC3339),
		msg.Source,
	)

	return client.Publish(ctx, channel, payload).Err()
}
