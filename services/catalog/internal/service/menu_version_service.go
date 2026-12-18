package service

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/bhukkad/catalog/internal/model"
	"github.com/google/uuid"
)

// Menu version operations
func (s *CatalogService) SnapshotMenuVersion(ctx context.Context, restaurantID uuid.UUID, label string, snapshot map[string]interface{}) (*model.MenuVersion, error) {
	if s.menuVersionRepo == nil {
		return nil, fmt.Errorf("menu version repository not configured")
	}
	next := 1
	if latest, err := s.menuVersionRepo.GetLatestMenuVersion(ctx, restaurantID); err == nil && latest != nil {
		next = latest.Version + 1
	}
	snapshotJSON := "{}"
	if snapshot != nil {
		encoded, err := encodeSnapshot(snapshot)
		if err != nil {
			return nil, err
		}
		snapshotJSON = encoded
	}
	version := &model.MenuVersion{
		ID:           uuid.New(),
		RestaurantID: restaurantID,
		Version:      next,
		Label:        strings.TrimSpace(label),
		SnapshotJSON: snapshotJSON,
		Status:       model.MenuVersionStatusDraft,
		CreatedAt:    time.Now(),
	}
	if err := s.menuVersionRepo.CreateMenuVersion(ctx, version); err != nil {
		return nil, err
	}
	s.publishEvent(ctx, "menu_version.snapshot", version.ID.String(), map[string]interface{}{
		"restaurant_id": restaurantID.String(),
		"version":       version.Version,
	})
	return version, nil
}

func (s *CatalogService) GetMenuVersion(ctx context.Context, id uuid.UUID) (*model.MenuVersion, error) {
	if s.menuVersionRepo == nil {
		return nil, fmt.Errorf("menu version repository not configured")
	}
	return s.menuVersionRepo.GetMenuVersionByID(ctx, id)
}

func (s *CatalogService) GetMenuVersionHistory(ctx context.Context, restaurantID uuid.UUID) ([]*model.MenuVersion, error) {
	if s.menuVersionRepo == nil {
		return nil, fmt.Errorf("menu version repository not configured")
	}
	return s.menuVersionRepo.ListMenuVersionsByRestaurant(ctx, restaurantID)
}

func (s *CatalogService) PublishMenuVersion(ctx context.Context, id uuid.UUID) (*model.MenuVersion, error) {
	if s.menuVersionRepo == nil {
		return nil, fmt.Errorf("menu version repository not configured")
	}
	version, err := s.menuVersionRepo.GetMenuVersionByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if version == nil {
		return nil, fmt.Errorf("menu version not found")
	}
	if version.Status == model.MenuVersionStatusPublished {
		return nil, fmt.Errorf("version %d is already published", version.Version)
	}
	now := time.Now()
	version.Status = model.MenuVersionStatusPublished
	version.PublishedAt = &now
	if err := s.menuVersionRepo.UpdateMenuVersion(ctx, version); err != nil {
		return nil, err
	}
	s.publishEvent(ctx, "menu_version.published", version.ID.String(), map[string]interface{}{
		"restaurant_id": version.RestaurantID.String(),
		"version":       version.Version,
	})
	return version, nil
}

func (s *CatalogService) PreviewMenuVersion(ctx context.Context, id uuid.UUID) (map[string]interface{}, error) {
	version, err := s.GetMenuVersion(ctx, id)
	if err != nil {
		return nil, err
	}
	if version == nil {
		return nil, fmt.Errorf("menu version not found")
	}
	snapshot, err := decodeSnapshot(version.SnapshotJSON)
	if err != nil {
		return nil, err
	}
	return snapshot, nil
}

// decodeSnapshot decodes a snapshot JSON string to a map.
func decodeSnapshot(snapshotJSON string) (map[string]interface{}, error) {
	var result map[string]interface{}
	if err := json.Unmarshal([]byte(snapshotJSON), &result); err != nil {
		return nil, err
	}
	return result, nil
}