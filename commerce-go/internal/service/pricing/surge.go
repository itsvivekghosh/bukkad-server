package pricing

import (
	"context"
	"fmt"
	"math"
	"time"

	delivery_domain "github.com/bhukkad/commerce-go/internal/domain/delivery"
	delivery_service "github.com/bhukkad/commerce-go/internal/service/delivery"
	"github.com/rs/zerolog"
)

type SurgePricingService struct {
	deliverySvc *delivery_service.Service
	logger      zerolog.Logger
	config      SurgeConfig
}

type SurgeConfig struct {
	BaseMultiplier        float64
	MaxMultiplier         float64
	MinMultiplier         float64
	DemandThresholdHigh   float64 // Orders per minute threshold for high demand
	DemandThresholdLow    float64 // Orders per minute threshold for low demand
	SupplyThresholdHigh   float64 // Available agents per order threshold
	SupplyThresholdLow    float64
	UpdateIntervalMinutes int
}

type SurgeCalculationRequest struct {
	ZoneID       int64
	CurrentTime  time.Time
	OrderCount   int
	AgentCount   int
	Lat          float64
	Lng          float64
}

type SurgeCalculationResult struct {
	ZoneID          int64
	Multiplier      float64
	EffectiveFrom   time.Time
	EffectiveUntil  time.Time
	FactorsApplied  []string
	CalculatedAt    time.Time
}

type SurgeEvent struct {
	ZoneID      int64
	Multiplier  float64
	StartTime   time.Time
	EndTime     time.Time
	Reason      string
}

func NewSurgePricingService(deliverySvc *delivery_service.Service, config SurgeConfig) *SurgePricingService {
	if config.BaseMultiplier == 0 {
		config.BaseMultiplier = 1.0
	}
	if config.MaxMultiplier == 0 {
		config.MaxMultiplier = 3.0
	}
	if config.MinMultiplier == 0 {
		config.MinMultiplier = 0.8
	}
	if config.DemandThresholdHigh == 0 {
		config.DemandThresholdHigh = 10.0 // 10 orders/minute
	}
	if config.DemandThresholdLow == 0 {
		config.DemandThresholdLow = 2.0
	}
	if config.SupplyThresholdHigh == 0 {
		config.SupplyThresholdHigh = 5.0 // 5 orders per agent
	}
	if config.SupplyThresholdLow == 0 {
		config.SupplyThresholdLow = 1.0
	}
	if config.UpdateIntervalMinutes == 0 {
		config.UpdateIntervalMinutes = 5
	}

	return &SurgePricingService{
		deliverySvc: deliverySvc,
		logger:      zerolog.New(zerolog.ConsoleWriter{Out: zerolog.ConsoleWriter{Out: nil}.Out}).With().Str("component", "surge_pricing").Logger(),
		config:      config,
	}
}

func (s *SurgePricingService) CalculateSurge(ctx context.Context, req SurgeCalculationRequest) (*SurgeCalculationResult, error) {
	now := req.CurrentTime
	if now.IsZero() {
		now = time.Now()
	}

	// Get active surge rules for the zone
	rules, err := s.deliverySvc.GetZoneSurgeRules(ctx, req.ZoneID)
	if err != nil {
		return nil, fmt.Errorf("get surge rules: %w", err)
	}

	// Check time-based rules first
	ruleMultiplier := s.getRuleMultiplier(rules, now)

	// Calculate dynamic surge based on demand/supply
	dynamicMultiplier := s.calculateDynamicMultiplier(req.OrderCount, req.AgentCount)

	// Combine multipliers
	finalMultiplier := ruleMultiplier * dynamicMultiplier

	// Apply bounds
	if finalMultiplier > s.config.MaxMultiplier {
		finalMultiplier = s.config.MaxMultiplier
	}
	if finalMultiplier < s.config.MinMultiplier {
		finalMultiplier = s.config.MinMultiplier
	}

	// Determine factors applied
	factors := s.getFactorsApplied(ruleMultiplier, dynamicMultiplier, req.OrderCount, req.AgentCount)

	// Determine effective time window
	effectiveFrom := now
	effectiveUntil := now.Add(time.Duration(s.config.UpdateIntervalMinutes) * time.Minute)

	result := &SurgeCalculationResult{
		ZoneID:         req.ZoneID,
		Multiplier:     finalMultiplier,
		EffectiveFrom:  effectiveFrom,
		EffectiveUntil: effectiveUntil,
		FactorsApplied: factors,
		CalculatedAt:   now,
	}

	// Store/update surge rule if multiplier changed significantly
	s.updateSurgeRule(ctx, req.ZoneID, finalMultiplier, factors)

	s.logger.Debug().
		Int64("zone_id", req.ZoneID).
		Float64("multiplier", finalMultiplier).
		Strs("factors", factors).
		Msg("Surge pricing calculated")

	return result, nil
}

func (s *SurgePricingService) getRuleMultiplier(rules []*delivery_domain.ZoneSurgeRule, at time.Time) float64 {
	dayOfWeek := int(at.Weekday()) // 0 = Sunday
	currentTime := at.Format("15:04")

	for _, rule := range rules {
		if !rule.Active {
			continue
		}

		// Check day of week
		if rule.DayOfWeek != nil && *rule.DayOfWeek != dayOfWeek {
			continue
		}

		// Check time range
		if currentTime >= rule.StartTime && currentTime <= rule.EndTime {
			return rule.Multiplier
		}
	}

	return 1.0
}

func (s *SurgePricingService) calculateDynamicMultiplier(orderCount, agentCount int) float64 {
	if agentCount == 0 {
		return s.config.MaxMultiplier
	}

	// Calculate demand-supply ratio
	ratio := float64(orderCount) / float64(agentCount)

	// High demand, low supply -> surge
	if ratio > s.config.SupplyThresholdHigh {
		// Exponential surge based on ratio
		surge := 1.0 + math.Min((ratio-s.config.SupplyThresholdHigh)/s.config.SupplyThresholdHigh, 1.0)
		return math.Min(surge, s.config.MaxMultiplier)
	}

	// Low demand, high supply -> discount
	if ratio < s.config.SupplyThresholdLow {
		discount := 1.0 - math.Min((s.config.SupplyThresholdLow-ratio)/s.config.SupplyThresholdLow, 0.2)
		return math.Max(discount, s.config.MinMultiplier)
	}

	return 1.0
}

func (s *SurgePricingService) getFactorsApplied(ruleMultiplier, dynamicMultiplier float64, orderCount, agentCount int) []string {
	var factors []string

	if ruleMultiplier > 1.0 {
		factors = append(factors, "time_based_surge")
	} else if ruleMultiplier < 1.0 {
		factors = append(factors, "time_based_discount")
	}

	if dynamicMultiplier > 1.0 {
		factors = append(factors, "demand_surge")
	} else if dynamicMultiplier < 1.0 {
		factors = append(factors, "supply_surplus_discount")
	}

	if orderCount > 20 {
		factors = append(factors, "high_volume")
	}

	if agentCount < 5 {
		factors = append(factors, "low_supply")
	}

	return factors
}

func (s *SurgePricingService) updateSurgeRule(ctx context.Context, zoneID int64, multiplier float64, factors []string) {
	// Only update if multiplier is significantly different from 1.0
	if math.Abs(multiplier-1.0) < 0.1 {
		return
	}

	// Create or update surge rule
	_ = &delivery_domain.ZoneSurgeRule{
		ZoneID:     zoneID,
		Multiplier: multiplier,
		Active:     true,
		StartTime:  time.Now().Format("15:04"),
		EndTime:    time.Now().Add(time.Duration(s.config.UpdateIntervalMinutes) * time.Minute).Format("15:04"),
	}

	// In a real implementation, this would upsert the rule
	// s.deliverySvc.CreateZoneSurgeRule(ctx, rule) or UpdateZoneSurgeRule
}

func (s *SurgePricingService) GetCurrentSurge(ctx context.Context, zoneID int64) (*SurgeCalculationResult, error) {
	// Get current surge for a zone
	rules, err := s.deliverySvc.GetZoneSurgeRules(ctx, zoneID)
	if err != nil {
		return nil, err
	}

	now := time.Now()
	ruleMultiplier := s.getRuleMultiplier(rules, now)

	return &SurgeCalculationResult{
		ZoneID:        zoneID,
		Multiplier:    ruleMultiplier,
		EffectiveFrom: now,
		EffectiveUntil: now.Add(time.Duration(s.config.UpdateIntervalMinutes) * time.Minute),
		CalculatedAt:   now,
	}, nil
}

func (s *SurgePricingService) GetSurgeHistory(ctx context.Context, zoneID int64, from, to time.Time) ([]*SurgeEvent, error) {
	// Implementation would fetch historical surge data
	return []*SurgeEvent{}, nil
}