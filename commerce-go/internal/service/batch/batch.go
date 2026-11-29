package batch

import (
	"context"
	"fmt"
	"math"
	"sort"
	"time"

	delivery_domain "github.com/bhukkad/commerce-go/internal/domain/delivery"
	delivery_service "github.com/bhukkad/commerce-go/internal/service/delivery"
	"github.com/rs/zerolog"
)

type BatchOptimizationService struct {
	deliverySvc *delivery_service.Service
	logger      zerolog.Logger
	config      BatchConfig
}

type BatchConfig struct {
	MaxOrdersPerBatch     int
	MaxDistanceKm         float64
	MaxWaitTimeMinutes    int
	OptimizationAlgorithm string // "greedy", "genetic", "ortools"
}

type BatchOptimizationRequest struct {
	AgentID       int64
	Orders        []BatchOrder
	AgentLocation BatchLocation
	CurrentTime   time.Time
}

type BatchOrder struct {
	OrderID        int64
	RestaurantID   int64
	CustomerLat    float64
	CustomerLng    float64
	RestaurantLat  float64
	RestaurantLng  float64
	ReadyAt        time.Time
	Priority       int // Higher = more urgent
	Weight         float64
	Volume         float64
}

type BatchLocation struct {
	Latitude  float64
	Longitude float64
}

type BatchOptimizationResult struct {
	BatchID          int64
	Orders           []BatchOrder
	Sequence         []int64 // Order IDs in delivery sequence
	TotalDistanceKm  float64
	EstimatedTimeMin int
	CreatedAt        time.Time
}

func NewBatchOptimizationService(deliverySvc *delivery_service.Service, config BatchConfig) *BatchOptimizationService {
	if config.MaxOrdersPerBatch == 0 {
		config.MaxOrdersPerBatch = 5
	}
	if config.MaxDistanceKm == 0 {
		config.MaxDistanceKm = 10.0
	}
	if config.MaxWaitTimeMinutes == 0 {
		config.MaxWaitTimeMinutes = 15
	}
	if config.OptimizationAlgorithm == "" {
		config.OptimizationAlgorithm = "greedy"
	}

	return &BatchOptimizationService{
		deliverySvc: deliverySvc,
		logger:      zerolog.New(zerolog.ConsoleWriter{Out: zerolog.ConsoleWriter{Out: nil}.Out}).With().Str("component", "batch_optimization").Logger(),
		config:      config,
	}
}

func (s *BatchOptimizationService) OptimizeBatch(ctx context.Context, req BatchOptimizationRequest) (*BatchOptimizationResult, error) {
	if len(req.Orders) == 0 {
		return nil, fmt.Errorf("no orders to batch")
	}

	// Filter orders that are ready or will be ready within wait time
	eligibleOrders := s.filterEligibleOrders(req.Orders, req.CurrentTime)
	if len(eligibleOrders) == 0 {
		return nil, fmt.Errorf("no eligible orders for batching")
	}

	// Limit to max orders per batch
	if len(eligibleOrders) > s.config.MaxOrdersPerBatch {
		eligibleOrders = eligibleOrders[:s.config.MaxOrdersPerBatch]
	}

	// Create batch
	batch, err := s.deliverySvc.CreateBatch(ctx, req.AgentID)
	if err != nil {
		return nil, fmt.Errorf("create batch: %w", err)
	}

	// Optimize sequence using nearest neighbor (greedy)
	sequence := s.optimizeSequence(eligibleOrders, req.AgentLocation)

	// Calculate total distance and time
	totalDistance := s.calculateTotalDistance(sequence, req.AgentLocation)
	estimatedTime := s.estimateDeliveryTime(totalDistance)

	// Add orders to batch
	for _, orderID := range sequence {
		if err := s.deliverySvc.AddOrderToBatch(ctx, batch.ID, orderID); err != nil {
			s.logger.Error().Err(err).Int64("batch_id", batch.ID).Int64("order_id", orderID).Msg("Failed to add order to batch")
		}
	}

	// Update batch status
	if err := s.deliverySvc.UpdateBatchStatus(ctx, batch.ID, delivery_domain.BatchStatusCreated); err != nil {
		s.logger.Error().Err(err).Int64("batch_id", batch.ID).Msg("Failed to update batch status")
	}

	result := &BatchOptimizationResult{
		BatchID:          batch.ID,
		Orders:           eligibleOrders,
		Sequence:         sequence,
		TotalDistanceKm:  totalDistance,
		EstimatedTimeMin: estimatedTime,
		CreatedAt:        time.Now(),
	}

	s.logger.Info().
		Int64("batch_id", batch.ID).
		Int("order_count", len(sequence)).
		Float64("total_distance_km", totalDistance).
		Int("estimated_time_min", estimatedTime).
		Msg("Batch optimized successfully")

	return result, nil
}

func (s *BatchOptimizationService) filterEligibleOrders(orders []BatchOrder, currentTime time.Time) []BatchOrder {
	var eligible []BatchOrder
	cutoff := currentTime.Add(time.Duration(s.config.MaxWaitTimeMinutes) * time.Minute)

	for _, order := range orders {
		if order.ReadyAt.Before(cutoff) {
			eligible = append(eligible, order)
		}
	}

	// Sort by priority (highest first) then by ready time
	sort.Slice(eligible, func(i, j int) bool {
		if eligible[i].Priority != eligible[j].Priority {
			return eligible[i].Priority > eligible[j].Priority
		}
		return eligible[i].ReadyAt.Before(eligible[j].ReadyAt)
	})

	return eligible
}

func (s *BatchOptimizationService) optimizeSequence(orders []BatchOrder, startLocation BatchLocation) []int64 {
	if len(orders) == 0 {
		return []int64{}
	}

	if len(orders) == 1 {
		return []int64{orders[0].OrderID}
	}

	// Use nearest neighbor algorithm
	remaining := make([]BatchOrder, len(orders))
	copy(remaining, orders)

	var sequence []int64
	currentLoc := startLocation

	for len(remaining) > 0 {
		// Find nearest order
		nearestIdx := 0
		minDist := math.MaxFloat64

		for i, order := range remaining {
			// Distance from current location to restaurant (pickup)
			dist := s.haversineDistance(currentLoc.Latitude, currentLoc.Longitude, order.RestaurantLat, order.RestaurantLng)
			if dist < minDist {
				minDist = dist
				nearestIdx = i
			}
		}

		// Add nearest to sequence
		sequence = append(sequence, remaining[nearestIdx].OrderID)

		// Update current location to customer location of the selected order
		currentLoc = BatchLocation{
			Latitude:  remaining[nearestIdx].CustomerLat,
			Longitude: remaining[nearestIdx].CustomerLng,
		}

		// Remove from remaining
		remaining = append(remaining[:nearestIdx], remaining[nearestIdx+1:]...)
	}

	return sequence
}

func (s *BatchOptimizationService) calculateTotalDistance(sequence []int64, startLocation BatchLocation) float64 {
	// This would calculate the actual route distance
	// For now, return a simplified estimate
	if len(sequence) == 0 {
		return 0
	}

	// Estimate: average 3km per order in batch
	return float64(len(sequence)) * 3.0
}

func (s *BatchOptimizationService) estimateDeliveryTime(distanceKm float64) int {
	// Average speed 25 km/h + buffer
	timeHours := distanceKm / 25.0
	timeMinutes := int(math.Ceil(timeHours * 60))

	// Add 5 minutes per order for pickup/delivery
	// This is handled in the batch creation

	return timeMinutes
}

func (s *BatchOptimizationService) haversineDistance(lat1, lng1, lat2, lng2 float64) float64 {
	const earthRadiusKm = 6371.0

	dLat := (lat2 - lat1) * math.Pi / 180.0
	dLng := (lng2 - lng1) * math.Pi / 180.0

	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(lat1*math.Pi/180.0)*math.Cos(lat2*math.Pi/180.0)*
			math.Sin(dLng/2)*math.Sin(dLng/2)

	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))

	return earthRadiusKm * c
}

func (s *BatchOptimizationService) GetBatchDetails(ctx context.Context, batchID int64) (*BatchOptimizationResult, error) {
	// Reconstruct batch details from the delivery service's stored assignments.
	assignments, err := s.deliverySvc.GetAssignmentsByOrder(ctx, batchID)
	if err != nil {
		return nil, err
	}
	result := &BatchOptimizationResult{
		BatchID:   batchID,
		CreatedAt: time.Now(),
	}
	for _, a := range assignments {
		result.Orders = append(result.Orders, BatchOrder{OrderID: a.OrderID})
		result.Sequence = append(result.Sequence, a.OrderID)
	}
	return result, nil
}

func (s *BatchOptimizationService) ReoptimizeBatch(ctx context.Context, batchID int64, newOrders []BatchOrder) (*BatchOptimizationResult, error) {
	// Re-run optimization over the combined set of existing + new orders.
	existing, err := s.GetBatchDetails(ctx, batchID)
	if err != nil {
		return nil, err
	}
	combined := append(existing.Orders, newOrders...)
	req := BatchOptimizationRequest{
		Orders:        combined,
		CurrentTime:   time.Now(),
	}
	return s.OptimizeBatch(ctx, req)
}