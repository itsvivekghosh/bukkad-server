package service

import (
	"context"
	"encoding/json"
	"time"

	"github.com/redis/go-redis/v9"
)

// RedisClientInterface defines the Redis operations needed by LikeSyncService
type RedisClientInterface interface {
	Publish(ctx context.Context, channel string, message interface{}) *redis.IntCmd
	Subscribe(ctx context.Context, channels ...string) *redis.PubSub
	LRange(ctx context.Context, key string, start, stop int64) *redis.StringSliceCmd
	RPush(ctx context.Context, key string, values ...interface{}) *redis.IntCmd
	LTrim(ctx context.Context, key string, start, stop int64) *redis.StatusCmd
	LLen(ctx context.Context, key string) *redis.IntCmd
}

type LikeSyncService struct {
	postRepo   PostRepositoryInterface
	redis      RedisClientInterface
	channel    string
}

func NewLikeSyncService(postRepo PostRepositoryInterface, redis RedisClientInterface) *LikeSyncService {
	return &LikeSyncService{
		postRepo: postRepo,
		redis:    redis,
		channel:  "like:sync",
	}
}

type LikeEvent struct {
	PostID    string `json:"post_id"`
	UserID    string `json:"user_id"`
	Action    string `json:"action"` // "like" or "unlike"
	Timestamp int64  `json:"timestamp"`
}

func (lss *LikeSyncService) PublishLikeEvent(ctx context.Context, event LikeEvent) error {
	event.Timestamp = time.Now().UnixMilli()
	data, err := json.Marshal(event)
	if err != nil {
		return err
	}
	return lss.redis.Publish(ctx, lss.channel, data).Err()
}

func (lss *LikeSyncService) Subscribe(ctx context.Context) (<-chan LikeEvent, error) {
	pubsub := lss.redis.Subscribe(ctx, lss.channel)
	ch := make(chan LikeEvent)
	
	go func() {
		defer close(ch)
		for msg := range pubsub.Channel() {
			var event LikeEvent
			if err := json.Unmarshal([]byte(msg.Payload), &event); err == nil {
				ch <- event
			}
		}
	}()
	
	return ch, nil
}

func (lss *LikeSyncService) SyncFromRedis(ctx context.Context) error {
	// Get all pending like events from a Redis list
	events, err := lss.redis.LRange(ctx, "like:pending", 0, -1).Result()
	if err != nil {
		return err
	}
	
	for _, eventData := range events {
		var event LikeEvent
		if err := json.Unmarshal([]byte(eventData), &event); err != nil {
			continue
		}
		
		switch event.Action {
		case "like":
			lss.postRepo.Like(ctx, event.PostID, event.UserID)
		case "unlike":
			lss.postRepo.Unlike(ctx, event.PostID, event.UserID)
		}
	}
	
	// Clear processed events
	if len(events) > 0 {
		lss.redis.LTrim(ctx, "like:pending", int64(len(events)), -1)
	}
	
	return nil
}

func (lss *LikeSyncService) QueueLikeEvent(ctx context.Context, event LikeEvent) error {
	data, err := json.Marshal(event)
	if err != nil {
		return err
	}
	return lss.redis.RPush(ctx, "like:pending", data).Err()
}

func (lss *LikeSyncService) GetPendingCount(ctx context.Context) (int64, error) {
	return lss.redis.LLen(ctx, "like:pending").Result()
}