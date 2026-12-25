package geofence

import (
	"errors"
	"math"
	"time"
)

// DeliveryZone represents a geographic delivery zone.
type DeliveryZone struct {
	ID         int64     `json:"id" db:"id"`
	Name       string    `json:"name" db:"name"`
	CenterLat  float64   `json:"center_lat" db:"center_lat"`
	CenterLng  float64   `json:"center_lng" db:"center_lng"`
	RadiusKm   float64   `json:"radius_km" db:"radius_km"`
	IsActive   bool      `json:"is_active" db:"is_active"`
	CreatedAt  time.Time `json:"created_at" db:"created_at"`
}

// Service provides geofencing functionality for delivery area validation.
type Service struct {
	zones []DeliveryZone
}

// NewService creates a new geofence service.
func NewService(zones []DeliveryZone) *Service {
	return &Service{zones: zones}
}

// IsInZone checks if a given location is within any active delivery zone.
func (s *Service) IsInZone(lat, lng float64) (*DeliveryZone, bool) {
	for _, zone := range s.zones {
		if !zone.IsActive {
			continue
		}
		if s.haversineKM(zone.CenterLat, zone.CenterLng, lat, lng) <= zone.RadiusKm {
			return &zone, true
		}
	}
	return nil, false
}

// IsRestaurantInZone checks if a restaurant location is within any active delivery zone.
func (s *Service) IsRestaurantInZone(restaurantLat, restaurantLng float64) (*DeliveryZone, bool) {
	return s.IsInZone(restaurantLat, restaurantLng)
}

// GetZones returns all configured delivery zones.
func (s *Service) GetZones() []DeliveryZone {
	return s.zones
}

// AddZone adds a new delivery zone.
func (s *Service) AddZone(zone DeliveryZone) {
	s.zones = append(s.zones, zone)
}

// haversineKM calculates the great-circle distance between two points on Earth in kilometers.
func (s *Service) haversineKM(lat1, lng1, lat2, lng2 float64) float64 {
	const earthRadiusKm = 6371.0

	dLat := degToRad(lat2 - lat1)
	dLng := degToRad(lng2 - lng1)

	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(degToRad(lat1))*math.Cos(degToRad(lat2))*
			math.Sin(dLng/2)*math.Sin(dLng/2)

	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))

	return earthRadiusKm * c
}

// degToRad converts degrees to radians.
func degToRad(deg float64) float64 {
	return deg * math.Pi / 180.0
}

// IsDeliveryAllowed checks if a delivery address is within any active zone.
func (s *Service) IsDeliveryAllowed(lat, lng float64) (bool, error) {
	_, ok := s.IsInZone(lat, lng)
	if !ok {
		return false, errors.New("delivery address is outside all service zones")
	}
	return true, nil
}

// GetZonesByRadius returns zones within a given radius of a point.
func (s *Service) GetZonesByRadius(lat, lng, radiusKm float64) []DeliveryZone {
	var nearby []DeliveryZone
	for _, zone := range s.zones {
		if !zone.IsActive {
			continue
		}
		dist := s.haversineKM(lat, lng, zone.CenterLat, zone.CenterLng)
		if dist <= radiusKm {
			nearby = append(nearby, zone)
		}
	}
	return nearby
}

// CalculateDeliveryFee calculates delivery fee based on distance.
func (s *Service) CalculateDeliveryFee(lat, lng float64, baseFee, perKmFee float64) (float64, error) {
	_, ok := s.IsInZone(lat, lng)
	if !ok {
		return 0, errors.New("delivery address is outside all service zones")
	}

	// Find the closest zone center to estimate distance
	minDist := float64(0)
	first := true
	for _, zone := range s.zones {
		if !zone.IsActive {
			continue
		}
		dist := s.haversineKM(lat, lng, zone.CenterLat, zone.CenterLng)
		if first || dist < minDist {
			minDist = dist
			first = false
		}
	}

	fee := baseFee + (minDist * perKmFee)
	return fee, nil
}