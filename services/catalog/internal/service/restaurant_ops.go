package service

import (
	"context"
	"errors"
	"math"
	"time"
)

// RestaurantBusyService manages restaurant busy-mode state.
type RestaurantBusyService struct {
	repo RestaurantBusyStore
}

// RestaurantBusyStore is the minimal store for busy-mode flags.
type RestaurantBusyStore interface {
	SetBusy(ctx context.Context, restaurantID int64, busy bool, extraPrepMinutes int) error
	IsBusy(ctx context.Context, restaurantID int64) (bool, int, error)
}

// NewRestaurantBusyService creates a busy-mode service.
func NewRestaurantBusyService(repo RestaurantBusyStore) *RestaurantBusyService {
	return &RestaurantBusyService{repo: repo}
}

// Enable puts a restaurant into busy mode with extra prep time.
func (s *RestaurantBusyService) Enable(ctx context.Context, restaurantID int64, extraPrepMinutes int) error {
	if restaurantID <= 0 {
		return errors.New("restaurant id is required")
	}
	if extraPrepMinutes < 0 {
		extraPrepMinutes = 0
	}
	return s.repo.SetBusy(ctx, restaurantID, true, extraPrepMinutes)
}

// Disable clears busy mode.
func (s *RestaurantBusyService) Disable(ctx context.Context, restaurantID int64) error {
	return s.repo.SetBusy(ctx, restaurantID, false, 0)
}

// Status returns the busy state and prep delay.
func (s *RestaurantBusyService) Status(ctx context.Context, restaurantID int64) (bool, int, error) {
	return s.repo.IsBusy(ctx, restaurantID)
}

// LocationService provides distance calculations.
type LocationService struct{}

// NewLocationService creates a location service.
func NewLocationService() *LocationService { return &LocationService{} }

// GeoPoint is a lat/lng coordinate.
type GeoPoint struct {
	Lat float64
	Lng float64
}

// DistanceKm returns the haversine distance in kilometres.
func (s *LocationService) DistanceKm(a, b GeoPoint) float64 {
	const r = 6371.0
	dLat := (b.Lat - a.Lat) * math.Pi / 180
	dLng := (b.Lng - a.Lng) * math.Pi / 180
	h := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(a.Lat*math.Pi/180)*math.Cos(b.Lat*math.Pi/180)*math.Sin(dLng/2)*math.Sin(dLng/2)
	return r * 2 * math.Atan2(math.Sqrt(h), math.Sqrt(1-h))
}

// WithinRadius reports whether b is within radiusKm of a.
func (s *LocationService) WithinRadius(a, b GeoPoint, radiusKm float64) bool {
	return s.DistanceKm(a, b) <= radiusKm
}

// MenuVersionSnapshot captures a menu at a point in time.
type MenuVersionSnapshot struct {
	Version   int           `json:"version"`
	Label     string        `json:"label"`
	CreatedAt time.Time     `json:"created_at"`
	ItemCount int           `json:"item_count"`
	Items     []interface{} `json:"items"`
}

// BuildSnapshot creates a menu version snapshot.
func BuildMenuVersionSnapshot(version int, label string, items []interface{}) *MenuVersionSnapshot {
	return &MenuVersionSnapshot{
		Version:   version,
		Label:     label,
		CreatedAt: time.Now(),
		ItemCount: len(items),
		Items:     items,
	}
}