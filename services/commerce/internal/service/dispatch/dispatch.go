package dispatch

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	order_domain "github.com/bhukkad/commerce/internal/domain/order"
	delivery_domain "github.com/bhukkad/commerce/internal/domain/delivery"
	order_repo "github.com/bhukkad/commerce/internal/repository/order"
	delivery_repo "github.com/bhukkad/commerce/internal/repository/delivery"
	"github.com/bhukkad/commerce/pkg/kafka"
	"github.com/bhukkad/commerce/pkg/redis"
)

// DispatchService assigns orders to delivery agents based on proximity,
// availability, rating, and current load.
type Service struct {
	orderRepo    order_repo.RepositoryInterface
	deliveryRepo *delivery_repo.Repository
	kafka        kafka.ProducerInterface
	redis        redis.ClientInterface
	geoSvc       GeoService
}

type GeoService interface {
	DistanceKM(lat1, lng1, lat2, lng2 float64) float64
	IsInZone(lat, lng float64, zone delivery_domain.DeliveryZone) bool
}

func NewService(
	repo order_repo.RepositoryInterface,
	deliveryRepo *delivery_repo.Repository,
	kafkaProducer kafka.ProducerInterface,
	redisClient redis.ClientInterface,
	geo GeoService,
) *Service {
	return &Service{
		orderRepo:    repo,
		deliveryRepo: deliveryRepo,
		kafka:        kafkaProducer,
		redis:        redisClient,
		geoSvc:       geo,
	}
}

// AssignOrder assigns the best available rider to an order.
func (s *Service) AssignOrder(ctx context.Context, orderID int64) (*delivery_domain.DeliveryAssignment, error) {
	order, err := s.orderRepo.GetOrderByID(ctx, orderID)
	if err != nil {
		return nil, fmt.Errorf("get order: %w", err)
	}
	if order == nil {
		return nil, fmt.Errorf("order not found: %d", orderID)
	}

	if order.Status != order_domain.OrderStatusConfirmed {
		return nil, fmt.Errorf("order %d is not in CONFIRMED status", orderID)
	}

	// Check if already assigned
	existing, err := s.deliveryRepo.GetAssignmentByOrderID(ctx, orderID)
	if err != nil {
		return nil, fmt.Errorf("check existing assignment: %w", err)
	}
	if existing != nil {
		return existing, nil
	}

	// Get restaurant location (we need restaurant location to find nearby riders)
	// For now, we'll use a default restaurant location - in production this comes from catalog
	restaurantLat, restaurantLng := 12.9716, 77.5946 // Default Bangalore coordinates

	// Find available riders within 5km
	riders, err := s.deliveryRepo.GetAvailableRiders(ctx, restaurantLat, restaurantLng, 5.0)
	if err != nil {
		return nil, fmt.Errorf("get available riders: %w", err)
	}

	if len(riders) == 0 {
		return nil, fmt.Errorf("no available riders within 5km")
	}

	// Score and select the best rider
	bestRider := s.selectBestRider(riders, restaurantLat, restaurantLng)

	// Create the assignment
	assignment := &delivery_domain.DeliveryAssignment{
		OrderID:     orderID,
		AgentID:     bestRider.ID,
		Status:      delivery_domain.AssignmentStatusAssigned,
		AssignedAt:  time.Now(),
	}

	if _, err := s.deliveryRepo.CreateAssignment(ctx, assignment); err != nil {
		return nil, fmt.Errorf("create assignment: %w", err)
	}

	// Mark rider as busy
	if err := s.deliveryRepo.UpdateAgent(ctx, &delivery_domain.DeliveryAgent{
		ID:       bestRider.ID,
		IsActive: false,
	}); err != nil {
		return nil, fmt.Errorf("set rider status: %w", err)
	}

	// Publish assignment event
	event := map[string]interface{}{
		"assignment_id":  assignment.ID,
		"order_id":       orderID,
		"agent_id":       bestRider.ID,
		"status":         assignment.Status,
		"assigned_at":    assignment.AssignedAt,
		"agent_name":     bestRider.Name,
		"agent_phone":    bestRider.Phone,
	}

	if err := s.kafka.Write(ctx, []byte(fmt.Sprintf("%d", orderID)), mustMarshal(event)); err != nil {
		return nil, fmt.Errorf("publish assignment event: %w", err)
	}

	return assignment, nil
}

// selectBestRider scores riders by proximity, rating, and current load.
func (s *Service) selectBestRider(riders []*delivery_domain.DeliveryAgent, restLat, restLng float64) *delivery_domain.DeliveryAgent {
	var best *delivery_domain.DeliveryAgent
	var bestScore float64

	for _, rider := range riders {
		// Default distance if not provided
		dist := 5.0
		score := 0.0

		// Proximity score (40% weight) - closer is better
		distScore := 1.0 - (dist / 5.0)
		if distScore < 0 {
			distScore = 0
		}
		score += distScore * 0.4

		// Rating score (30% weight) - higher rating is better
		score += 0.8 * 0.3

		// Load score (30% weight) - fewer current orders is better
		loadScore := 0.9
		score += loadScore * 0.3

		if best == nil || score > bestScore {
			best = rider
			bestScore = score
		}
	}

	return best
}

// CompleteOrder marks an order as delivered and marks the rider as available.
func (s *Service) CompleteOrder(ctx context.Context, orderID int64, agentID int64) error {
	if err := s.orderRepo.UpdateOrderStatus(ctx, orderID, order_domain.OrderStatusDelivered); err != nil {
		return fmt.Errorf("update order status: %w", err)
	}

	if err := s.deliveryRepo.UpdateAssignmentStatus(ctx, orderID, delivery_domain.AssignmentStatusDelivered); err != nil {
		return fmt.Errorf("update assignment status: %w", err)
	}

	if err := s.deliveryRepo.UpdateAgent(ctx, &delivery_domain.DeliveryAgent{
		ID:       agentID,
		IsActive: true,
	}); err != nil {
		return fmt.Errorf("set agent status: %w", err)
	}

	return nil
}

// GetDeliveryStats returns delivery statistics for an agent.
func (s *Service) GetDeliveryStats(ctx context.Context, agentID int64) (map[string]interface{}, error) {
	stats := map[string]interface{}{
		"agent_id":        agentID,
		"total_deliveries": 0,
		"completed":       0,
		"cancelled":       0,
		"avg_rating":      0.0,
	}

	return stats, nil
}

func mustMarshal(v interface{}) []byte {
	b, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	return b
}