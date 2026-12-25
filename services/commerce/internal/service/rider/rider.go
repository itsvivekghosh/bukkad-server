package rider

import (
	"context"
	"errors"
	"fmt"
	"time"

	delivery_domain "github.com/bhukkad/commerce/internal/domain/delivery"
	delivery_repo "github.com/bhukkad/commerce/internal/repository/delivery"
)

// Service manages rider shifts, availability, and earnings.
type Service struct {
	repo *delivery_repo.Repository
}

// NewService creates a new Rider service.
func NewService(repo *delivery_repo.Repository) *Service {
	return &Service{repo: repo}
}

// CreateAgent registers a new delivery rider.
func (s *Service) CreateAgent(ctx context.Context, name, phone string) (*delivery_domain.DeliveryAgent, error) {
	if name == "" {
		return nil, errors.New("agent name is required")
	}
	if phone == "" {
		return nil, errors.New("agent phone is required")
	}

	return s.repo.CreateAgent(ctx, &delivery_domain.DeliveryAgent{
		Name:      name,
		Phone:     phone,
		IsActive:  true,
	})
}

// GetAgent returns a delivery agent by ID.
func (s *Service) GetAgent(ctx context.Context, id int64) (*delivery_domain.DeliveryAgent, error) {
	return s.repo.GetAgent(ctx, id)
}

// ListAgents returns all agents, optionally filtered by active status.
func (s *Service) ListAgents(ctx context.Context, activeOnly bool) ([]*delivery_domain.DeliveryAgent, error) {
	return s.repo.ListAgents(ctx, activeOnly)
}

// UpdateAgent updates agent details.
func (s *Service) UpdateAgent(ctx context.Context, id int64, name, phone string, isActive bool) (*delivery_domain.DeliveryAgent, error) {
	agent, err := s.repo.GetAgent(ctx, id)
	if err != nil {
		return nil, err
	}
	if agent == nil {
		return nil, fmt.Errorf("agent not found: %d", id)
	}

	agent.Name = name
	agent.Phone = phone
	agent.IsActive = isActive

	if err := s.repo.UpdateAgent(ctx, agent); err != nil {
		return nil, err
	}
	return agent, nil
}

// SetAgentStatus sets the agent's active/inactive status.
func (s *Service) SetAgentStatus(ctx context.Context, id int64, status delivery_domain.AgentStatus) error {
	agent, err := s.repo.GetAgent(ctx, id)
	if err != nil {
		return err
	}
	if agent == nil {
		return fmt.Errorf("agent not found: %d", id)
	}

	agent.IsActive = status == delivery_domain.AgentStatusActive

	return s.repo.UpdateAgent(ctx, agent)
}

// CreateShift starts a new shift for an agent.
func (s *Service) CreateShift(ctx context.Context, agentID int64) (*delivery_domain.AgentShift, error) {
	// Check if agent exists
	agent, err := s.repo.GetAgent(ctx, agentID)
	if err != nil {
		return nil, err
	}
	if agent == nil {
		return nil, fmt.Errorf("agent not found: %d", agentID)
	}
	if !agent.IsActive {
		return nil, fmt.Errorf("agent %d is not active", agentID)
	}

	// Check for existing active shift
	existingShift, err := s.repo.GetAgentActiveShift(ctx, agentID)
	if err != nil {
		return nil, err
	}
	if existingShift != nil {
		return nil, fmt.Errorf("agent %d already has an active shift", agentID)
	}

	shift := &delivery_domain.AgentShift{
		AgentID:   agentID,
		StartTime: time.Now(),
		Status:    "ACTIVE",
	}

	if _, err := s.repo.CreateAgentShift(ctx, shift); err != nil {
		return nil, fmt.Errorf("create shift: %w", err)
	}

	return shift, nil
}

// EndShift ends the current active shift for an agent.
func (s *Service) EndShift(ctx context.Context, agentID int64) (*delivery_domain.AgentShift, error) {
	shift, err := s.repo.GetAgentActiveShift(ctx, agentID)
	if err != nil {
		return nil, err
	}
	if shift == nil {
		return nil, fmt.Errorf("no active shift for agent %d", agentID)
	}

	now := time.Now()
	shift.EndTime = &now
	shift.Status = "COMPLETED"

	if err := s.repo.UpdateAgentShift(ctx, shift); err != nil {
		return nil, fmt.Errorf("end shift: %w", err)
	}

	return shift, nil
}

// GetShifts returns shift history for an agent.
func (s *Service) GetShifts(ctx context.Context, agentID int64, limit, offset int) ([]*delivery_domain.AgentShift, error) {
	return s.repo.GetAgentShifts(ctx, agentID, limit, offset)
}

// CreateZone creates a delivery zone.
func (s *Service) CreateZone(ctx context.Context, name string, centerLat, centerLng, radiusKm float64, isActive bool) (*delivery_domain.DeliveryZone, error) {
	if name == "" {
		return nil, errors.New("zone name is required")
	}
	if radiusKm <= 0 {
		return nil, errors.New("radius must be positive")
	}

	zone := &delivery_domain.DeliveryZone{
		Name:       name,
		CenterLat:  centerLat,
		CenterLng:  centerLng,
		RadiusKm:   radiusKm,
		IsActive:   isActive,
	}

	return s.repo.CreateZone(ctx, zone)
}

// GetZone returns a delivery zone by ID.
func (s *Service) GetZone(ctx context.Context, id int64) (*delivery_domain.DeliveryZone, error) {
	return s.repo.GetZone(ctx, id)
}

// ListZones returns all delivery zones, optionally filtered by active status.
func (s *Service) ListZones(ctx context.Context, activeOnly bool) ([]*delivery_domain.DeliveryZone, error) {
	return s.repo.ListZones(ctx, activeOnly)
}

// CreateCityConfig creates a city configuration.
func (s *Service) CreateCityConfig(ctx context.Context, cityName, currency, timezone string) (*delivery_domain.CityConfig, error) {
	if cityName == "" {
		return nil, errors.New("city name is required")
	}

	config := &delivery_domain.CityConfig{
		CityName:  cityName,
		Currency:  currency,
		Timezone:  timezone,
	}

	return s.repo.CreateCityConfig(ctx, config)
}

// GetCityConfig returns a city configuration by ID.
func (s *Service) GetCityConfig(ctx context.Context, id int64) (*delivery_domain.CityConfig, error) {
	return s.repo.GetCityConfig(ctx, id)
}

// ListCityConfigs returns all city configurations.
func (s *Service) ListCityConfigs(ctx context.Context) ([]*delivery_domain.CityConfig, error) {
	return s.repo.ListCityConfigs(ctx)
}

// CreateDeliveryProof creates a delivery proof record.
func (s *Service) CreateDeliveryProof(ctx context.Context, p *delivery_domain.OrderDeliveryProof) (*delivery_domain.OrderDeliveryProof, error) {
	return s.repo.CreateDeliveryProof(ctx, p)
}

// GetDeliveryProof returns the latest delivery proof for an order.
func (s *Service) GetDeliveryProof(ctx context.Context, orderID int64) (*delivery_domain.OrderDeliveryProof, error) {
	return s.repo.GetDeliveryProof(ctx, orderID)
}

// VerifyDeliveryProof verifies a delivery proof (OTP verification).
func (s *Service) VerifyDeliveryProof(ctx context.Context, orderID int64, otpCode string) (*delivery_domain.OrderDeliveryProof, error) {
	proof, err := s.repo.GetDeliveryProof(ctx, orderID)
	if err != nil {
		return nil, err
	}
	if proof == nil {
		return nil, fmt.Errorf("no delivery proof found for order %d", orderID)
	}
	if proof.Status != "PENDING" {
		return nil, fmt.Errorf("proof already verified or cancelled")
	}

	proof.Status = "VERIFIED"
	now := time.Now()
	proof.VerifiedAt = &now

	if err := s.repo.UpdateDeliveryProof(ctx, proof); err != nil {
		return nil, err
	}

	return proof, nil
}

// GetRiderEarningsSummary returns earnings summary for an agent.
func (s *Service) GetRiderEarningsSummary(ctx context.Context, agentID int64) (*delivery_domain.RiderEarningsSummary, error) {
	return s.repo.GetAgentEarningsSummary(ctx, agentID)
}

// ListRiderEarnings returns earnings history for an agent.
func (s *Service) ListRiderEarnings(ctx context.Context, agentID int64, limit, offset int) ([]*delivery_domain.RiderEarning, error) {
	return s.repo.ListRiderEarningsCursor(ctx, agentID, 0, limit)
}

// CreateEarnings creates an earning record for an agent.
func (s *Service) CreateEarnings(ctx context.Context, agentID, orderID int64, amount, bonusAmount float64, bonusReason, status string) (*delivery_domain.RiderEarning, error) {
	earning := &delivery_domain.RiderEarning{
		AgentID:      agentID,
		OrderID:      orderID,
		Amount:       amount,
		BonusAmount:  bonusAmount,
		BonusReason:  &bonusReason,
		Status:       status,
	}

	return s.repo.CreateRiderEarning(ctx, earning)
}

// MarkEarningPaid marks an earning as paid.
func (s *Service) MarkEarningPaid(ctx context.Context, id int64) error {
	return s.repo.MarkEarningPaid(ctx, id)
}

// CreateCODWallet creates a COD wallet for an agent.
func (s *Service) CreateCODWallet(ctx context.Context, agentID int64) (*delivery_domain.AgentCODWallet, error) {
	wallet := &delivery_domain.AgentCODWallet{
		AgentID:             agentID,
		TotalCashCollected:  0,
		TotalCashDeposited:  0,
	}

	if err := s.repo.CreateCODWallet(ctx, wallet); err != nil {
		return nil, err
	}
	return wallet, nil
}

// GetCODWallet returns the COD wallet for an agent.
func (s *Service) GetCODWallet(ctx context.Context, agentID int64) (*delivery_domain.AgentCODWallet, error) {
	return s.repo.GetCODWallet(ctx, agentID)
}

// UpdateCODWallet updates COD wallet balances.
func (s *Service) UpdateCODWallet(ctx context.Context, agentID int64, cashCollected, cashDeposited float64) (*delivery_domain.AgentCODWallet, error) {
	wallet, err := s.repo.GetCODWallet(ctx, agentID)
	if err != nil {
		return nil, err
	}
	if wallet == nil {
		return nil, fmt.Errorf("COD wallet not found for agent %d", agentID)
	}

	wallet.TotalCashCollected += cashCollected
	wallet.TotalCashDeposited += cashDeposited
	now := time.Now()
	wallet.LastReconciledAt = &now

	if err := s.repo.UpdateCODWallet(ctx, wallet); err != nil {
		return nil, err
	}

	return wallet, nil
}

// CreateZoneSurgeRule creates a surge pricing rule for a zone.
func (s *Service) CreateZoneSurgeRule(ctx context.Context, zoneID int64, dayOfWeek *int, startTime, endTime string, multiplier float64, active bool) (*delivery_domain.ZoneSurgeRule, error) {
	if multiplier <= 0 {
		return nil, errors.New("multiplier must be positive")
	}

	rule := &delivery_domain.ZoneSurgeRule{
		ZoneID:      zoneID,
		DayOfWeek:   dayOfWeek,
		StartTime:   startTime,
		EndTime:     endTime,
		Multiplier:  multiplier,
		Active:      active,
	}

	return s.repo.CreateZoneSurgeRule(ctx, rule)
}

// GetZoneSurgeRules returns surge rules for a zone.
func (s *Service) GetZoneSurgeRules(ctx context.Context, zoneID int64) ([]*delivery_domain.ZoneSurgeRule, error) {
	return s.repo.GetZoneSurgeRules(ctx, zoneID)
}

// GetZoneSurgeRuleByID returns a surge rule by ID.
func (s *Service) GetZoneSurgeRuleByID(ctx context.Context, id int64) (*delivery_domain.ZoneSurgeRule, error) {
	return s.repo.GetZoneSurgeRuleByID(ctx, id)
}

// UpdateZoneSurgeRule updates a surge rule.
func (s *Service) UpdateZoneSurgeRule(ctx context.Context, id int64, dayOfWeek *int, startTime, endTime string, multiplier float64, active bool) (*delivery_domain.ZoneSurgeRule, error) {
	rule, err := s.repo.GetZoneSurgeRuleByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if rule == nil {
		return nil, fmt.Errorf("surge rule not found: %d", id)
	}

	if dayOfWeek != nil {
		rule.DayOfWeek = dayOfWeek
	}
	if startTime != "" {
		rule.StartTime = startTime
	}
	if endTime != "" {
		rule.EndTime = endTime
	}
	if multiplier > 0 {
		rule.Multiplier = multiplier
	}
	rule.Active = active

	if err := s.repo.UpdateZoneSurgeRule(ctx, rule); err != nil {
		return nil, err
	}

	return rule, nil
}

// DeleteZone deletes a delivery zone.
func (s *Service) DeleteZone(ctx context.Context, id int64) error {
	return s.repo.DeleteZone(ctx, id)
}

// DeleteCityConfig deletes a city config.
func (s *Service) DeleteCityConfig(ctx context.Context, id int64) error {
	return s.repo.DeleteCityConfig(ctx, id)
}

// GetAvailableAssignments returns assignments awaiting pickup for an agent.
func (s *Service) GetAvailableAssignments(ctx context.Context, agentID int64, limit, offset int) ([]*delivery_domain.DeliveryAssignment, error) {
	return s.repo.GetAvailableAssignments(ctx, agentID, limit, offset)
}

// GetActiveAssignments returns the agent's active assignments.
func (s *Service) GetActiveAssignments(ctx context.Context, agentID int64) ([]*delivery_domain.DeliveryAssignment, error) {
	return s.repo.GetActiveAssignmentsByAgent(ctx, agentID)
}

// GetCompletedAssignments returns the agent's completed assignments.
func (s *Service) GetCompletedAssignments(ctx context.Context, agentID int64, limit, offset int) ([]*delivery_domain.DeliveryAssignment, error) {
	return s.repo.GetCompletedAssignmentsByAgent(ctx, agentID, limit, offset)
}

// AcceptAssignment assigns an available order to an agent.
func (s *Service) AcceptAssignment(ctx context.Context, orderID, agentID int64) (*delivery_domain.DeliveryAssignment, error) {
	return s.repo.AcceptAssignment(ctx, orderID, agentID)
}

// MarkPickedUp marks an assignment as picked up.
func (s *Service) MarkPickedUp(ctx context.Context, orderID int64) error {
	return s.repo.UpdateAssignmentStatus(ctx, orderID, delivery_domain.AssignmentStatusPickedUp)
}

// MarkDelivered marks an assignment as delivered.
func (s *Service) MarkDelivered(ctx context.Context, orderID int64) error {
	return s.repo.UpdateAssignmentStatus(ctx, orderID, delivery_domain.AssignmentStatusDelivered)
}