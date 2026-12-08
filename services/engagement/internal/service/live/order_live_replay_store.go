package live

import (
	"context"
	"encoding/json"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
)

type OrderLiveReplayStore interface {
	Store(ctx context.Context, event OrderLiveEvent) error
	GetSince(ctx context.Context, orderID string, fromSequence int64) ([]OrderLiveEvent, error)
	GetLatest(ctx context.Context, orderID string, limit int) ([]OrderLiveEvent, error)
	Trim(ctx context.Context, orderID string, maxEvents int) error
}

type RedisOrderLiveReplayStore struct {
	redis     *redis.Client
	keyPrefix string
	maxEvents int
	ttl       time.Duration
}

func NewRedisOrderLiveReplayStore(redis *redis.Client) *RedisOrderLiveReplayStore {
	return &RedisOrderLiveReplayStore{
		redis:     redis,
		keyPrefix: "replay:order:",
		maxEvents: 1000,
		ttl:       24 * time.Hour,
	}
}

func (s *RedisOrderLiveReplayStore) Store(ctx context.Context, event OrderLiveEvent) error {
	key := s.keyPrefix + event.OrderID
	
	data, err := json.Marshal(event)
	if err != nil {
		return err
	}
	
	// Use sorted set with sequence number as score
	err = s.redis.ZAdd(ctx, key, redis.Z{
		Score:  float64(event.SequenceNum),
		Member: data,
	}).Err()
	if err != nil {
		return err
	}
	
	// Set TTL
	s.redis.Expire(ctx, key, s.ttl)
	
	// Trim old events
	s.Trim(ctx, event.OrderID, s.maxEvents)
	
	return nil
}

func (s *RedisOrderLiveReplayStore) GetSince(ctx context.Context, orderID string, fromSequence int64) ([]OrderLiveEvent, error) {
	key := s.keyPrefix + orderID
	
	// Get events with score > fromSequence
	results, err := s.redis.ZRangeByScore(ctx, key, &redis.ZRangeBy{
		Min:    strconv.FormatInt(fromSequence+1, 10),
		Max:    "+inf",
	}).Result()
	if err != nil {
		return nil, err
	}
	
	events := make([]OrderLiveEvent, 0, len(results))
	for _, data := range results {
		var event OrderLiveEvent
		if err := json.Unmarshal([]byte(data), &event); err == nil {
			events = append(events, event)
		}
	}
	
	return events, nil
}

func (s *RedisOrderLiveReplayStore) GetLatest(ctx context.Context, orderID string, limit int) ([]OrderLiveEvent, error) {
	key := s.keyPrefix + orderID
	
	// Get latest events (highest scores)
	results, err := s.redis.ZRevRange(ctx, key, 0, int64(limit-1)).Result()
	if err != nil {
		return nil, err
	}
	
	events := make([]OrderLiveEvent, 0, len(results))
	for _, data := range results {
		var event OrderLiveEvent
		if err := json.Unmarshal([]byte(data), &event); err == nil {
			events = append(events, event)
		}
	}
	
	// Reverse to get chronological order
	for i, j := 0, len(events)-1; i < j; i, j = i+1, j-1 {
		events[i], events[j] = events[j], events[i]
	}
	
	return events, nil
}

func (s *RedisOrderLiveReplayStore) Trim(ctx context.Context, orderID string, maxEvents int) error {
	key := s.keyPrefix + orderID
	
	// Get count
	count, err := s.redis.ZCard(ctx, key).Result()
	if err != nil {
		return err
	}
	
	if count > int64(maxEvents) {
		// Remove oldest events
		removeCount := count - int64(maxEvents)
		s.redis.ZRemRangeByRank(ctx, key, 0, removeCount-1)
	}
	
	return nil
}