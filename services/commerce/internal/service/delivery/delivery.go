package delivery

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"time"

	delivery_domain "github.com/bhukkad/commerce/internal/domain/delivery"
	delivery_repo "github.com/bhukkad/commerce/internal/repository/delivery"
	"github.com/bhukkad/commerce/pkg/kafka"
	"github.com/bhukkad/commerce/pkg/redis"
)

// ErrAgentNotFound is returned when a delivery agent does not exist.
var ErrAgentNotFound = errors.New("agent not found")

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

func (s *Service) GetOrCreateAgent(ctx context.Context, id int64, email string) (*delivery_domain.DeliveryAgent, error) {
	agent, err := s.repo.GetAgent(ctx, id)
	if err != nil {
		return nil, err
	}
	if agent != nil {
		return agent, nil
	}
	name := email
	if name == "" {
		name = fmt.Sprintf("Rider %d", id)
	}
	return s.repo.CreateAgentWithID(ctx, &delivery_domain.DeliveryAgent{ID: id, Name: name, IsActive: true})
}

func (s *Service) GetAgent(ctx context.Context, id int64) (*delivery_domain.DeliveryAgentResponse, error) {
	agent, err := s.repo.GetAgent(ctx, id)
	if err != nil {
		return nil, err
	}
	if agent == nil {
		return nil, ErrAgentNotFound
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

func (s *Service) SetAgentActive(ctx context.Context, id int64, active bool) (*delivery_domain.DeliveryAgent, error) {
	agent, err := s.repo.GetAgent(ctx, id)
	if err != nil {
		return nil, err
	}
	if agent == nil {
		return nil, fmt.Errorf("agent not found")
	}
	agent.IsActive = active
	if err := s.repo.UpdateAgent(ctx, agent); err != nil {
		return nil, err
	}
	return s.repo.GetAgent(ctx, id)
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

// CreateZoneWithDetails creates a delivery zone with explicit center/radius.
func (s *Service) CreateZoneWithDetails(ctx context.Context, name string, centerLat, centerLng, radiusKm float64) (*delivery_domain.DeliveryZone, error) {
	z := &delivery_domain.DeliveryZone{Name: name, CenterLat: centerLat, CenterLng: centerLng, RadiusKm: radiusKm, IsActive: true}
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

func (s *Service) GetBatchesByAgent(ctx context.Context, agentID int64) ([]*delivery_domain.RiderDeliveryBatch, error) {
	return s.repo.GetBatchesByAgent(ctx, agentID)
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

func (s *Service) CreateCODWallet(ctx context.Context, w *delivery_domain.AgentCODWallet) error {
	return s.repo.CreateCODWallet(ctx, w)
}

func (s *Service) UpdateCODWallet(ctx context.Context, w *delivery_domain.AgentCODWallet) error {
	return s.repo.UpdateCODWallet(ctx, w)
}

func (s *Service) publishEvent(ctx context.Context, eventType string, payload interface{}) error {
	if s.kafka == nil {
		return nil
	}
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
		CityName: cityName,
		Currency: currency,
		Timezone: timezone,
	}
	return s.repo.CreateCityConfig(ctx, c)
}

func (s *Service) ListCityConfigs(ctx context.Context) ([]*delivery_domain.CityConfig, error) {
	return s.repo.ListCityConfigs(ctx)
}

func (s *Service) GetCityConfig(ctx context.Context, id int64) (*delivery_domain.CityConfig, error) {
	return s.repo.GetCityConfig(ctx, id)
}

func (s *Service) DeleteCityConfig(ctx context.Context, id int64) error {
	return s.repo.DeleteCityConfig(ctx, id)
}

func (s *Service) DeleteZone(ctx context.Context, id int64) error {
	return s.repo.DeleteZone(ctx, id)
}

func (s *Service) GetAnalytics(ctx context.Context) (map[string]interface{}, error) {
	// Return basic analytics
	zones, _ := s.repo.ListZones(ctx, true)
	agents, _ := s.repo.ListAgents(ctx, true)
	cities, _ := s.repo.ListCityConfigs(ctx)

	return map[string]interface{}{
		"total_zones":   len(zones),
		"total_agents":  len(agents),
		"total_cities":  len(cities),
		"active_zones":  len(zones),
		"active_agents": len(agents),
	}, nil
}

func (s *Service) GetMyDeliveries(ctx context.Context, riderID int64, status string, limit, offset int) ([]*delivery_domain.DeliveryAssignment, error) {
	return s.repo.GetAssignmentsByAgent(ctx, riderID, status, limit, offset)
}

// GetAvailableAssignments returns awaiting-pickup assignments available
// for other riders to accept.
func (s *Service) GetAvailableAssignments(ctx context.Context, riderID int64, limit, offset int) ([]*delivery_domain.DeliveryAssignment, error) {
	return s.repo.GetAvailableAssignments(ctx, riderID, limit, offset)
}

// GetActiveAssignments returns the rider's ASSIGNED/PICKED_UP assignments.
func (s *Service) GetActiveAssignments(ctx context.Context, riderID int64) ([]*delivery_domain.DeliveryAssignment, error) {
	return s.repo.GetActiveAssignmentsByAgent(ctx, riderID)
}

// GetCompletedAssignments returns the rider's DELIVERED assignments.
func (s *Service) GetCompletedAssignments(ctx context.Context, riderID int64, limit, offset int) ([]*delivery_domain.DeliveryAssignment, error) {
	return s.repo.GetCompletedAssignmentsByAgent(ctx, riderID, limit, offset)
}

// AcceptAssignment claims an awaiting-pickup assignment for the rider.
func (s *Service) AcceptAssignment(ctx context.Context, orderID, riderID int64) (*delivery_domain.DeliveryAssignment, error) {
	return s.repo.AcceptAssignment(ctx, orderID, riderID)
}

// UpdateZone merges non-zero fields into the existing zone and persists it.
func (s *Service) UpdateZone(ctx context.Context, zone *delivery_domain.DeliveryZone) (*delivery_domain.DeliveryZone, error) {
	existing, err := s.repo.GetZone(ctx, zone.ID)
	if err != nil {
		return nil, err
	}
	if existing == nil {
		return nil, nil
	}
	if zone.Name != "" {
		existing.Name = zone.Name
	}
	if zone.CenterLat != 0 {
		existing.CenterLat = zone.CenterLat
	}
	if zone.CenterLng != 0 {
		existing.CenterLng = zone.CenterLng
	}
	if zone.RadiusKm != 0 {
		existing.RadiusKm = zone.RadiusKm
	}
	existing.IsActive = zone.IsActive
	return s.repo.UpdateZone(ctx, existing)
}

func (s *Service) GetMyDeliveriesCursor(ctx context.Context, riderID int64, status, cursor string, limit int) ([]*delivery_domain.DeliveryAssignment, string, error) {
	assignments, err := s.repo.GetAssignmentsByAgent(ctx, riderID, status, limit+1, 0)
	if err != nil {
		return nil, "", err
	}

	nextCursor := ""
	if len(assignments) > limit {
		assignments = assignments[:limit]
		if len(assignments) > 0 {
			nextCursor = fmt.Sprintf("%d", assignments[len(assignments)-1].ID)
		}
	}
	return assignments, nextCursor, nil
}

func (s *Service) CreateRiderEarning(ctx context.Context, e *delivery_domain.RiderEarning) (*delivery_domain.RiderEarning, error) {
	if e.Status == "" {
		e.Status = "PENDING"
	}
	return s.repo.CreateRiderEarning(ctx, e)
}

func (s *Service) MarkEarningPaid(ctx context.Context, id int64) error {
	return s.repo.MarkEarningPaid(ctx, id)
}

func (s *Service) ListRiderEarningsCursor(ctx context.Context, agentID, cursorID int64, limit int) ([]*delivery_domain.RiderEarning, error) {
	return s.repo.ListRiderEarningsCursor(ctx, agentID, cursorID, limit)
}

func (s *Service) GetZoneSurgeRules(ctx context.Context, zoneID int64) ([]*delivery_domain.ZoneSurgeRule, error) {
	return s.repo.GetZoneSurgeRules(ctx, zoneID)
}

func (s *Service) CreateZoneSurgeRule(ctx context.Context, r *delivery_domain.ZoneSurgeRule) (*delivery_domain.ZoneSurgeRule, error) {
	return s.repo.CreateZoneSurgeRule(ctx, r)
}

func (s *Service) GetZoneSurgeRuleByID(ctx context.Context, id int64) (*delivery_domain.ZoneSurgeRule, error) {
	return s.repo.GetZoneSurgeRuleByID(ctx, id)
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
