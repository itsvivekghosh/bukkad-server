package delivery

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"time"

	delivery_domain "github.com/bhukkad/commerce-go/internal/domain/delivery"
	delivery_repo "github.com/bhukkad/commerce-go/internal/repository/delivery"
	"github.com/bhukkad/commerce-go/pkg/kafka"
	"github.com/bhukkad/commerce-go/pkg/redis"
)

type Service struct {
	repo  *delivery_repo.Repository
	kafka *kafka.Producer
	redis *redis.Client
}

func NewService(repo *delivery_repo.Repository, kafkaProducer *kafka.Producer, redisClient *redis.Client) *Service {
	return &Service{repo: repo, kafka: kafkaProducer, redis: redisClient}
}

func (s *Service) CreateAgent(ctx context.Context, req *delivery_domain.DeliveryAgentCreateRequest) (*delivery_domain.DeliveryAgent, error) {
	a := &delivery_domain.DeliveryAgent{
		Name:     req.Name,
		Phone:    req.Phone,
		IsActive: true,
	}
	return s.repo.CreateAgent(ctx, a)
}

func (s *Service) GetAgent(ctx context.Context, id int64) (*delivery_domain.DeliveryAgentResponse, error) {
	agent, err := s.repo.GetAgent(ctx, id)
	if err != nil {
		return nil, err
	}
	if agent == nil {
		return nil, fmt.Errorf("agent not found")
	}

	summary, _ := s.repo.GetAgentEarningsSummary(ctx, id)

	return &delivery_domain.DeliveryAgentResponse{
		DeliveryAgent: agent,
		Earnings:      summary,
	}, nil
}

func (s *Service) ListAgents(ctx context.Context, activeOnly bool) ([]*delivery_domain.DeliveryAgent, error) {
	return s.repo.ListAgents(ctx, activeOnly)
}

func (s *Service) UpdateAgent(ctx context.Context, id int64, req *delivery_domain.DeliveryAgentCreateRequest) error {
	agent, err := s.repo.GetAgent(ctx, id)
	if err != nil {
		return err
	}
	if agent == nil {
		return fmt.Errorf("agent not found")
	}

	agent.Name = req.Name
	agent.Phone = req.Phone
	return s.repo.UpdateAgent(ctx, agent)
}

func (s *Service) CreateAssignment(ctx context.Context, req *delivery_domain.DeliveryAssignmentCreateRequest) (*delivery_domain.DeliveryAssignment, error) {
	asg := &delivery_domain.DeliveryAssignment{
		OrderID: req.OrderID,
		AgentID: req.AgentID,
		Status:  delivery_domain.AssignmentStatusAssigned,
	}
	return s.repo.CreateAssignment(ctx, asg)
}

func (s *Service) GetAssignment(ctx context.Context, id int64) (*delivery_domain.DeliveryAssignment, error) {
	return s.repo.GetAssignment(ctx, id)
}

func (s *Service) GetAssignmentsByOrder(ctx context.Context, orderID int64) ([]*delivery_domain.DeliveryAssignment, error) {
	return s.repo.GetAssignmentsByOrder(ctx, orderID)
}

func (s *Service) UpdateAssignmentStatus(ctx context.Context, id int64, status delivery_domain.AssignmentStatus) error {
	err := s.repo.UpdateAssignmentStatus(ctx, id, status)
	if err != nil {
		return err
	}

	event := AssignmentStatusChangedEvent{
		AssignmentID: id,
		Status:       string(status),
	}
	s.publishEvent(ctx, "assignment.status_changed", event)

	return nil
}

func (s *Service) GetAgentAssignments(ctx context.Context, agentID int64, status string) ([]*delivery_domain.DeliveryAssignment, error) {
	return s.repo.GetAssignmentsByOrder(ctx, 0)
}

func (s *Service) CreateZone(ctx context.Context, name string) (*delivery_domain.DeliveryZone, error) {
	z := &delivery_domain.DeliveryZone{Name: name, IsActive: true}
	return s.repo.CreateZone(ctx, z)
}

func (s *Service) GetZone(ctx context.Context, id int64) (*delivery_domain.DeliveryZone, error) {
	return s.repo.GetZone(ctx, id)
}

func (s *Service) ListZones(ctx context.Context, activeOnly bool) ([]*delivery_domain.DeliveryZone, error) {
	return s.repo.ListZones(ctx, activeOnly)
}

func (s *Service) CreateBatch(ctx context.Context, agentID int64) (*delivery_domain.RiderDeliveryBatch, error) {
	b := &delivery_domain.RiderDeliveryBatch{
		AgentID: agentID,
		Status:  delivery_domain.BatchStatusCreated,
	}
	return s.repo.CreateBatch(ctx, b)
}

func (s *Service) AddOrderToBatch(ctx context.Context, batchID, orderID int64) error {
	return s.repo.AddOrderToBatch(ctx, batchID, orderID)
}

func (s *Service) UpdateBatchStatus(ctx context.Context, batchID int64, status delivery_domain.BatchStatus) error {
	return s.repo.UpdateBatchStatus(ctx, batchID, status)
}

func (s *Service) UpdateLocation(ctx context.Context, agentID int64, lat, lng float64) error {
	loc := &delivery_domain.RiderLocationUpdate{
		AgentID:    agentID,
		Latitude:   lat,
		Longitude:  lng,
		RecordedAt: time.Now(),
	}
	return s.repo.CreateLocationUpdate(ctx, loc)
}

func (s *Service) GetAgentLocationHistory(ctx context.Context, agentID int64, limit int) ([]*delivery_domain.RiderLocationUpdate, error) {
	return s.repo.GetAgentLocationHistory(ctx, agentID, limit)
}

func (s *Service) CreateEarnings(ctx context.Context, e *delivery_domain.RiderEarnings) error {
	return s.repo.CreateEarnings(ctx, e)
}

func (s *Service) GetAgentEarnings(ctx context.Context, agentID int64, limit, offset int) ([]*delivery_domain.RiderEarnings, error) {
	return s.repo.GetAgentEarnings(ctx, agentID, limit, offset)
}

func (s *Service) GetAgentEarningsSummary(ctx context.Context, agentID int64) (*delivery_domain.RiderEarningsSummary, error) {
	return s.repo.GetAgentEarningsSummary(ctx, agentID)
}

func (s *Service) GetCODWallet(ctx context.Context, agentID int64) (*delivery_domain.AgentCODWallet, error) {
	return s.repo.GetCODWallet(ctx, agentID)
}

func (s *Service) UpdateCODWallet(ctx context.Context, w *delivery_domain.AgentCODWallet) error {
	return s.repo.UpdateCODWallet(ctx, w)
}

func (s *Service) publishEvent(ctx context.Context, eventType string, payload interface{}) error {
	data, _ := json.Marshal(payload)
	return s.kafka.Write(ctx, []byte(eventType), data)
}

type AssignmentStatusChangedEvent struct {
	AssignmentID int64  `json:"assignment_id"`
	Status       string `json:"status"`
}

func (s *Service) CreateDeliveryProof(ctx context.Context, p *delivery_domain.OrderDeliveryProof) (*delivery_domain.OrderDeliveryProof, error) {
	return s.repo.CreateDeliveryProof(ctx, p)
}

func (s *Service) GetDeliveryProof(ctx context.Context, orderID int64) (*delivery_domain.OrderDeliveryProof, error) {
	return s.repo.GetDeliveryProof(ctx, orderID)
}

func (s *Service) UpdateDeliveryProof(ctx context.Context, p *delivery_domain.OrderDeliveryProof) error {
	return s.repo.UpdateDeliveryProof(ctx, p)
}

func (s *Service) StartShift(ctx context.Context, agentID int64) (*delivery_domain.AgentShift, error) {
	shift := &delivery_domain.AgentShift{
		AgentID:   agentID,
		StartTime: time.Now(),
		Status:    "ACTIVE",
	}
	return s.repo.CreateAgentShift(ctx, shift)
}

func (s *Service) EndShift(ctx context.Context, shiftID int64) error {
	shift, err := s.repo.GetAgentActiveShift(ctx, shiftID)
	if err != nil {
		return err
	}
	if shift == nil {
		return fmt.Errorf("no active shift found")
	}

	now := time.Now()
	shift.EndTime = &now
	shift.Status = "COMPLETED"
	return s.repo.UpdateAgentShift(ctx, shift)
}

func (s *Service) GetShift(ctx context.Context, id int64) (*delivery_domain.AgentShift, error) {
	return s.repo.GetAgentShift(ctx, id)
}

func (s *Service) GetAgentShifts(ctx context.Context, agentID int64, limit, offset int) ([]*delivery_domain.AgentShift, error) {
	return s.repo.GetAgentShifts(ctx, agentID, limit, offset)
}

func (s *Service) GetAgentActiveShift(ctx context.Context, agentID int64) (*delivery_domain.AgentShift, error) {
	return s.repo.GetAgentActiveShift(ctx, agentID)
}

func (s *Service) CreateCityConfig(ctx context.Context, cityName, currency, timezone string) (*delivery_domain.CityConfig, error) {
	c := &delivery_domain.CityConfig{
		CityName:  cityName,
		Currency:  currency,
		Timezone:  timezone,
	}
	return s.repo.CreateCityConfig(ctx, c)
}

func (s *Service) ListCityConfigs(ctx context.Context) ([]*delivery_domain.CityConfig, error) {
	return s.repo.ListCityConfigs(ctx)
}

func (s *Service) GetCityConfig(ctx context.Context, id int64) (*delivery_domain.CityConfig, error) {
	return s.repo.GetCityConfig(ctx, id)
}

func (s *Service) CreateZoneSurgeRule(ctx context.Context, r *delivery_domain.ZoneSurgeRule) (*delivery_domain.ZoneSurgeRule, error) {
	return s.repo.CreateZoneSurgeRule(ctx, r)
}

func (s *Service) GetZoneSurgeRules(ctx context.Context, zoneID int64) ([]*delivery_domain.ZoneSurgeRule, error) {
	return s.repo.GetZoneSurgeRules(ctx, zoneID)
}

func (s *Service) UpdateZoneSurgeRule(ctx context.Context, r *delivery_domain.ZoneSurgeRule) error {
	return s.repo.UpdateZoneSurgeRule(ctx, r)
}

// CheckServiceability checks if a location is serviceable by finding the nearest zone.
func (s *Service) CheckServiceability(ctx context.Context, customerLat, customerLng float64, restaurantID int64) (*delivery_domain.ServiceabilityCheckResponse, error) {
	zones, err := s.repo.ListZones(ctx, true)
	if err != nil {
		return nil, err
	}

	// Find the nearest zone by haversine distance.
	var nearest *delivery_domain.DeliveryZone
	var nearestDist float64
	for _, z := range zones {
		d := haversineKm(customerLat, customerLng, z.CenterLat, z.CenterLng)
		if nearest == nil || d < nearestDist {
			nearest = z
			nearestDist = d
		}
	}

	resp := &delivery_domain.ServiceabilityCheckResponse{
		Serviceable:   true,
		Distance:      round2(nearestDist),
		EstimatedTime: estimateMinutes(nearestDist),
	}
	if nearest != nil {
		resp.ZoneID = nearest.ID
		resp.ZoneName = nearest.Name
		// Not serviceable if outside the zone radius.
		if nearest.RadiusKm > 0 && nearestDist > nearest.RadiusKm {
			resp.Serviceable = false
		}
	}
	return resp, nil
}

// haversineKm returns the great-circle distance in kilometers between two points.
func haversineKm(lat1, lng1, lat2, lng2 float64) float64 {
	const earthRadiusKm = 6371.0
	dLat := (lat2 - lat1) * math.Pi / 180
	dLng := (lng2 - lng1) * math.Pi / 180
	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(lat1*math.Pi/180)*math.Cos(lat2*math.Pi/180)*math.Sin(dLng/2)*math.Sin(dLng/2)
	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))
	return earthRadiusKm * c
}

// estimateMinutes estimates delivery minutes from distance (avg 30 km/h + 10 min prep).
func estimateMinutes(distanceKm float64) int {
	return int(math.Round(distanceKm/30.0*60)) + 10
}

func round2(v float64) float64 {
	return math.Round(v*100) / 100
}