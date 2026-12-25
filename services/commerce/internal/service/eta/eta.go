package eta

import (
	"context"
	"math"
	"time"

	order_domain "github.com/bhukkad/commerce/internal/domain/order"
	order_repo "github.com/bhukkad/commerce/internal/repository/order"
	"github.com/bhukkad/commerce/internal/service/delivery"
	"github.com/rs/zerolog"
	"github.com/shopspring/decimal"
)

type ETAService struct {
	orderRepo     *order_repo.Repository
	deliverySvc   *delivery.Service
	logger        zerolog.Logger
	config        ETAConfig
}

type ETAConfig struct {
	BasePreparationTimeMinutes  int     // Base time for restaurant to prepare
	AverageSpeedKmh             float64 // Average delivery speed in km/h
	TrafficBufferFactor         decimal.Decimal // Buffer factor for traffic (e.g., 1.2 = 20% buffer)
	MaxETAMinutes               int     // Maximum ETA in minutes
	MinETAMinutes               int     // Minimum ETA in minutes
	SurgeBufferMinutes          int     // Additional minutes during surge
}

type ETACalculationRequest struct {
	OrderID            int64
	RestaurantID       int64
	DeliveryAddressID  int64
	CustomerLat        float64
	CustomerLng        float64
	RestaurantLat      float64
	RestaurantLng      float64
	OrderItems         []order_domain.OrderItemRequest
	ScheduledAt        *time.Time
	FulfillmentType    order_domain.FulfillmentType
	CurrentTime        time.Time
}

type ETACalculationResult struct {
	ETAMinutes            int             `json:"eta_minutes"`
	ConfidenceLowMinutes  int             `json:"confidence_low_minutes"`
	ConfidenceHighMinutes int             `json:"confidence_high_minutes"`
	PreparationTimeMinutes int            `json:"preparation_time_minutes"`
	DeliveryTimeMinutes   int             `json:"delivery_time_minutes"`
	TrafficFactor         decimal.Decimal `json:"traffic_factor"`
	SurgeMultiplier       decimal.Decimal `json:"surge_multiplier"`
	FactorsSummary        string          `json:"factors_summary"`
	CalculatedAt          time.Time       `json:"calculated_at"`
}

func NewETAService(orderRepo *order_repo.Repository, deliverySvc *delivery.Service, config ETAConfig) *ETAService {
	if config.BasePreparationTimeMinutes == 0 {
		config.BasePreparationTimeMinutes = 15
	}
	if config.AverageSpeedKmh == 0 {
		config.AverageSpeedKmh = 25.0
	}
	if config.TrafficBufferFactor.IsZero() {
		config.TrafficBufferFactor = decimal.NewFromFloat(1.2)
	}
	if config.MaxETAMinutes == 0 {
		config.MaxETAMinutes = 120
	}
	if config.MinETAMinutes == 0 {
		config.MinETAMinutes = 15
	}
	if config.SurgeBufferMinutes == 0 {
		config.SurgeBufferMinutes = 10
	}

	return &ETAService{
		orderRepo:   orderRepo,
		deliverySvc: deliverySvc,
		logger:      zerolog.New(zerolog.ConsoleWriter{Out: zerolog.ConsoleWriter{Out: nil}.Out}).With().Str("component", "eta_service").Logger(),
		config:      config,
	}
}

func (s *ETAService) CalculateETA(ctx context.Context, req ETACalculationRequest) (*ETACalculationResult, error) {
	now := req.CurrentTime
	if now.IsZero() {
		now = time.Now()
	}

	// Calculate preparation time based on order complexity
	prepTime := s.calculatePreparationTime(req.OrderItems)

	// Calculate delivery time based on distance
	deliveryTime := s.calculateDeliveryTime(req.RestaurantLat, req.RestaurantLng, req.CustomerLat, req.CustomerLng)

	// Get surge multiplier for the area
	surgeMultiplier := s.getSurgeMultiplier(ctx, req.RestaurantLat, req.RestaurantLng, now)

	// Get traffic factor based on time of day
	trafficFactor := s.getTrafficFactor(now, req.RestaurantLat, req.RestaurantLng)

	// Calculate total ETA
	baseTime := float64(prepTime + deliveryTime)
	adjustedTime := baseTime * trafficFactor.InexactFloat64() * surgeMultiplier.InexactFloat64()

	etaMinutes := int(math.Ceil(adjustedTime))

	// Apply bounds
	if etaMinutes < s.config.MinETAMinutes {
		etaMinutes = s.config.MinETAMinutes
	}
	if etaMinutes > s.config.MaxETAMinutes {
		etaMinutes = s.config.MaxETAMinutes
	}

	// Calculate confidence intervals (±20%)
	confidenceLow := int(math.Ceil(float64(etaMinutes) * 0.8))
	confidenceHigh := int(math.Ceil(float64(etaMinutes) * 1.2))

	// Build factors summary
	factors := s.buildFactorsSummary(prepTime, deliveryTime, trafficFactor, surgeMultiplier, req.FulfillmentType)

	result := &ETACalculationResult{
		ETAMinutes:            etaMinutes,
		ConfidenceLowMinutes:  confidenceLow,
		ConfidenceHighMinutes: confidenceHigh,
		PreparationTimeMinutes: prepTime,
		DeliveryTimeMinutes:   deliveryTime,
		TrafficFactor:         trafficFactor,
		SurgeMultiplier:       surgeMultiplier,
		FactorsSummary:        factors,
		CalculatedAt:          now,
	}

	// Store ETA snapshot
	s.storeETASnapshot(ctx, req.OrderID, result)

	return result, nil
}

func (s *ETAService) calculatePreparationTime(items []order_domain.OrderItemRequest) int {
	baseTime := s.config.BasePreparationTimeMinutes

	// Add time based on number of items
	itemCount := len(items)
	if itemCount > 5 {
		baseTime += (itemCount - 5) * 2 // 2 minutes per extra item beyond 5
	}

	// Add time for complex items (would check item types in real implementation)
	// For now, assume standard complexity

	return baseTime
}

func (s *ETAService) calculateDeliveryTime(restLat, restLng, custLat, custLng float64) int {
	// Calculate haversine distance
	distance := s.haversineDistance(restLat, restLng, custLat, custLng)

	// Time = distance / speed * 60 (to get minutes)
	timeMinutes := int(math.Ceil((distance / s.config.AverageSpeedKmh) * 60))

	// Add buffer for pickup, parking, etc.
	timeMinutes += 5

	return timeMinutes
}

func (s *ETAService) haversineDistance(lat1, lng1, lat2, lng2 float64) float64 {
	const earthRadiusKm = 6371.0

	dLat := (lat2 - lat1) * math.Pi / 180.0
	dLng := (lng2 - lng1) * math.Pi / 180.0

	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(lat1*math.Pi/180.0)*math.Cos(lat2*math.Pi/180.0)*
			math.Sin(dLng/2)*math.Sin(dLng/2)

	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))

	return earthRadiusKm * c
}

func (s *ETAService) getSurgeMultiplier(ctx context.Context, lat, lng float64, at time.Time) decimal.Decimal {
	// In a real implementation, this would check zone surge rules
	// For now, return 1.0 (no surge)
	return decimal.NewFromFloat(1.0)
}

func (s *ETAService) getTrafficFactor(at time.Time, lat, lng float64) decimal.Decimal {
	hour := at.Hour()

	// Peak hours: 8-10 AM, 12-2 PM, 6-9 PM
	isPeak := (hour >= 8 && hour <= 10) || (hour >= 12 && hour <= 14) || (hour >= 18 && hour <= 21)

	if isPeak {
		return s.config.TrafficBufferFactor
	}

	// Night hours (10 PM - 6 AM) have less traffic
	if hour >= 22 || hour <= 6 {
		return decimal.NewFromFloat(0.9)
	}

	return decimal.NewFromFloat(1.0)
}

func (s *ETAService) buildFactorsSummary(prepTime, deliveryTime int, trafficFactor, surgeMultiplier decimal.Decimal, fulfillmentType order_domain.FulfillmentType) string {
	factors := []string{}

	factors = append(factors, "preparation")
	if prepTime > 20 {
		factors = append(factors, "complex_order")
	}

	factors = append(factors, "delivery")
	if deliveryTime > 30 {
		factors = append(factors, "long_distance")
	}

	if trafficFactor.GreaterThan(decimal.NewFromInt(1)) {
		factors = append(factors, "peak_traffic")
	}

	if surgeMultiplier.GreaterThan(decimal.NewFromInt(1)) {
		factors = append(factors, "surge_pricing")
	}

	if fulfillmentType == order_domain.FulfillmentPickup {
		factors = append(factors, "pickup")
	}

	summary := ""
	for i, f := range factors {
		if i > 0 {
			summary += ","
		}
		summary += f
	}

	return summary
}

func (s *ETAService) storeETASnapshot(ctx context.Context, orderID int64, result *ETACalculationResult) error {
	snapshot := &order_domain.OrderETASnapshot{
		OrderID:               orderID,
		ETAMinutes:            result.ETAMinutes,
		CreatedAt:             result.CalculatedAt,
		ETAAt:                 &result.CalculatedAt,
		ConfidenceLowMinutes:  &result.ConfidenceLowMinutes,
		ConfidenceHighMinutes: &result.ConfidenceHighMinutes,
		TrafficFactor:         &result.TrafficFactor,
SurgeMultiplier:       &result.SurgeMultiplier,
	FactorsSummary:        result.FactorsSummary,
	}

	_, err := s.orderRepo.CreateOrderETASnapshot(ctx, snapshot)
	return err
}

func (s *ETAService) GetETASnapshots(ctx context.Context, orderID int64) ([]*order_domain.OrderETASnapshot, error) {
	return s.orderRepo.GetOrderETASnapshots(ctx, orderID)
}