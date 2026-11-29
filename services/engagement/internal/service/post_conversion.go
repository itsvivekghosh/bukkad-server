package service

import (
	"context"
	"errors"
	"sync"
)

// PostOrderConversionService tracks social post → order conversions.
type PostOrderConversionService struct {
	mu         sync.Mutex
	conversions map[string]int64 // postID -> count
}

// NewPostOrderConversionService creates a conversion service.
func NewPostOrderConversionService() *PostOrderConversionService {
	return &PostOrderConversionService{conversions: make(map[string]int64)}
}

// Record records a conversion from a post to an order.
func (s *PostOrderConversionService) Record(ctx context.Context, postID string) error {
	if postID == "" {
		return errors.New("post id required")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.conversions[postID]++
	return nil
}

// Count returns the conversion count for a post.
func (s *PostOrderConversionService) Count(ctx context.Context, postID string) int64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.conversions[postID]
}