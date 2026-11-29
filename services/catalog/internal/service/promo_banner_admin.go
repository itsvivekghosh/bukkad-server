package service

import (
	"context"
	"errors"
	"sync"
)

// PromoBannerAdminService manages promo banners (admin).
type PromoBannerAdminService struct {
	mu     sync.RWMutex
	banners map[int64]*PromoBanner
	nextID int64
}

// PromoBanner represents a promo banner.
type PromoBanner struct {
	ID        int64
	Name      string
	ImageURL  string
	CampaignID int64
	Active    bool
}

// NewPromoBannerAdminService creates an admin promo banner service.
func NewPromoBannerAdminService() *PromoBannerAdminService {
	return &PromoBannerAdminService{banners: make(map[int64]*PromoBanner)}
}

// Create creates a banner.
func (s *PromoBannerAdminService) Create(ctx context.Context, name, imageURL string, campaignID int64) (*PromoBanner, error) {
	if name == "" {
		return nil, errors.New("banner name required")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.nextID++
	b := &PromoBanner{ID: s.nextID, Name: name, ImageURL: imageURL, CampaignID: campaignID, Active: true}
	s.banners[b.ID] = b
	return b, nil
}

// SetActive toggles a banner's active state.
func (s *PromoBannerAdminService) SetActive(ctx context.Context, id int64, active bool) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	b, ok := s.banners[id]
	if !ok {
		return errors.New("banner not found")
	}
	b.Active = active
	return nil
}

// ListActive returns active banners.
func (s *PromoBannerAdminService) ListActive(ctx context.Context) []*PromoBanner {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var out []*PromoBanner
	for _, b := range s.banners {
		if b.Active {
			out = append(out, b)
		}
	}
	return out
}