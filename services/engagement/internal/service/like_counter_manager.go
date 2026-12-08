package service

import (
	"context"
	"sync"
	"time"

	"github.com/bhukkad/engagement/internal/repository"
	"github.com/jackc/pgx/v5/pgxpool"
)

type LikeCounterManager struct {
	postRepo     *repository.PostRepository
	db           *pgxpool.Pool
	mu           sync.RWMutex
	localCache   map[string]int
	dirtyKeys    map[string]bool
	flushInterval time.Duration
	stopChan     chan struct{}
}

func NewLikeCounterManager(postRepo *repository.PostRepository, db *pgxpool.Pool) *LikeCounterManager {
	lcm := &LikeCounterManager{
		postRepo:      postRepo,
		db:            db,
		localCache:    make(map[string]int),
		dirtyKeys:     make(map[string]bool),
		flushInterval: 30 * time.Second,
		stopChan:      make(chan struct{}),
	}
	
	go lcm.periodicFlush()
	return lcm
}

func (lcm *LikeCounterManager) Increment(ctx context.Context, postID string) (int, error) {
	lcm.mu.Lock()
	lcm.localCache[postID]++
	lcm.dirtyKeys[postID] = true
	newCount := lcm.localCache[postID]
	lcm.mu.Unlock()
	
	// Also update in database immediately for consistency
	err := lcm.postRepo.Like(ctx, postID, "system")
	return newCount, err
}

func (lcm *LikeCounterManager) Decrement(ctx context.Context, postID string) (int, error) {
	lcm.mu.Lock()
	if count, ok := lcm.localCache[postID]; ok && count > 0 {
		lcm.localCache[postID]--
	}
	lcm.dirtyKeys[postID] = true
	newCount := lcm.localCache[postID]
	lcm.mu.Unlock()
	
	err := lcm.postRepo.Unlike(ctx, postID, "system")
	return newCount, err
}

func (lcm *LikeCounterManager) GetCount(ctx context.Context, postID string) (int, error) {
	lcm.mu.RLock()
	count, ok := lcm.localCache[postID]
	lcm.mu.RUnlock()
	
	if ok {
		return count, nil
	}
	
	// Fallback to database
	post, err := lcm.postRepo.GetByID(ctx, postID)
	if err != nil {
		return 0, err
	}
	
	lcm.mu.Lock()
	lcm.localCache[postID] = post.LikesCount
	lcm.mu.Unlock()
	
	return post.LikesCount, nil
}

func (lcm *LikeCounterManager) GetCounts(ctx context.Context, postIDs []string) (map[string]int, error) {
	result := make(map[string]int)
	var missingIDs []string
	
	lcm.mu.RLock()
	for _, id := range postIDs {
		if count, ok := lcm.localCache[id]; ok {
			result[id] = count
		} else {
			missingIDs = append(missingIDs, id)
		}
	}
	lcm.mu.RUnlock()
	
	if len(missingIDs) > 0 {
		// Batch fetch from database
		for _, id := range missingIDs {
			post, err := lcm.postRepo.GetByID(ctx, id)
			if err == nil {
				result[id] = post.LikesCount
				lcm.mu.Lock()
				lcm.localCache[id] = post.LikesCount
				lcm.mu.Unlock()
			}
		}
	}
	
	return result, nil
}

func (lcm *LikeCounterManager) periodicFlush() {
	ticker := time.NewTicker(lcm.flushInterval)
	defer ticker.Stop()
	
	for {
		select {
		case <-ticker.C:
			lcm.flush()
		case <-lcm.stopChan:
			lcm.flush() // Final flush on stop
			return
		}
	}
}

func (lcm *LikeCounterManager) flush() {
	lcm.mu.Lock()
	dirty := make(map[string]int)
	for k := range lcm.dirtyKeys {
		dirty[k] = lcm.localCache[k]
	}
	lcm.dirtyKeys = make(map[string]bool)
	lcm.mu.Unlock()
	
	if len(dirty) == 0 {
		return
	}
	
	// Batch update database
	ctx := context.Background()
	tx, err := lcm.db.Begin(ctx)
	if err != nil {
		return
	}
	defer tx.Rollback(ctx)
	
	for postID, count := range dirty {
		_, err = tx.Exec(ctx, `
			UPDATE social_posts SET likes_count = $2, updated_at = NOW() WHERE id = $1`,
			postID, count)
		if err != nil {
			return
		}
	}
	
	tx.Commit(ctx)
}

func (lcm *LikeCounterManager) Stop() {
	close(lcm.stopChan)
}