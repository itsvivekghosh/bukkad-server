package service

import (
	"context"
	"math"
	"sort"
)

// OrderAmountResolver computes order totals (subtotal, tax, delivery, total).
type OrderAmountResolver struct {
	TaxRate     float64 // e.g. 0.18 for 18% GST
	DeliveryFee float64
}

// NewOrderAmountResolver creates a resolver.
func NewOrderAmountResolver(taxRate, deliveryFee float64) *OrderAmountResolver {
	return &OrderAmountResolver{TaxRate: taxRate, DeliveryFee: deliveryFee}
}

// AmountBreakdown holds the computed amounts.
type AmountBreakdown struct {
	Subtotal    float64 `json:"subtotal"`
	Tax         float64 `json:"tax"`
	DeliveryFee float64 `json:"delivery_fee"`
	Total       float64 `json:"total"`
}

// Resolve computes the breakdown from line items (unitPrice * quantity).
func (r *OrderAmountResolver) Resolve(items []CreateOrderItemRequest) AmountBreakdown {
	var subtotal float64
	for _, it := range items {
		subtotal += it.UnitPrice * float64(it.Quantity)
	}
	tax := subtotal * r.TaxRate
	total := subtotal + tax + r.DeliveryFee
	return AmountBreakdown{Subtotal: subtotal, Tax: tax, DeliveryFee: r.DeliveryFee, Total: total}
}

// EtaService estimates delivery ETA.
type EtaService struct {
	AvgSpeedKmph float64 // average rider speed
	PrepMinutes  int     // restaurant prep time
}

// NewEtaService creates an ETA service.
func NewEtaService(avgSpeedKmph float64, prepMinutes int) *EtaService {
	if avgSpeedKmph <= 0 {
		avgSpeedKmph = 20
	}
	return &EtaService{AvgSpeedKmph: avgSpeedKmph, PrepMinutes: prepMinutes}
}

// EstimateMinutes returns the estimated delivery time in minutes for a distance.
func (e *EtaService) EstimateMinutes(distanceKm float64) int {
	if distanceKm < 0 {
		distanceKm = 0
	}
	travel := (distanceKm / e.AvgSpeedKmph) * 60.0
	return e.PrepMinutes + int(math.Ceil(travel))
}

// RiderProximityMatcher matches the nearest rider to a restaurant.
type RiderProximityMatcher struct{}

// NewRiderProximityMatcher creates a matcher.
func NewRiderProximityMatcher() *RiderProximityMatcher { return &RiderProximityMatcher{} }

// RiderLocation is a rider's current position.
type RiderLocation struct {
	RiderID int64
	Lat     float64
	Lng     float64
}

// Match returns the nearest rider within maxRadiusKm, or nil if none.
func (m *RiderProximityMatcher) Match(restaurantLat, restaurantLng float64, riders []RiderLocation, maxRadiusKm float64) *RiderLocation {
	var best *RiderLocation
	bestDist := maxRadiusKm
	for i := range riders {
		d := haversineKm(restaurantLat, restaurantLng, riders[i].Lat, riders[i].Lng)
		if d <= bestDist {
			bestDist = d
			best = &riders[i]
		}
	}
	return best
}

// SortByProximity returns riders sorted nearest-first.
func (m *RiderProximityMatcher) SortByProximity(restaurantLat, restaurantLng float64, riders []RiderLocation) []RiderLocation {
	out := make([]RiderLocation, len(riders))
	copy(out, riders)
	sort.SliceStable(out, func(i, j int) bool {
		return haversineKm(restaurantLat, restaurantLng, out[i].Lat, out[i].Lng) <
			haversineKm(restaurantLat, restaurantLng, out[j].Lat, out[j].Lng)
	})
	return out
}

func haversineKm(lat1, lng1, lat2, lng2 float64) float64 {
	const r = 6371.0
	dLat := (lat2 - lat1) * math.Pi / 180
	dLng := (lng2 - lng1) * math.Pi / 180
	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(lat1*math.Pi/180)*math.Cos(lat2*math.Pi/180)*math.Sin(dLng/2)*math.Sin(dLng/2)
	return r * 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))
}

var _ = context.Background