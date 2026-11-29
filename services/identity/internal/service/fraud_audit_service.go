package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"com.bhukkad/identity/internal/entity"
	"com.bhukkad/identity/internal/repository"
)

var (
	ErrAuditEventNotFound = errors.New("audit event not found")
	ErrFraudEventNotFound = errors.New("fraud event not found")
	ErrInvalidRiskScore   = errors.New("invalid risk score")
	ErrInvalidAction      = errors.New("invalid action")
)

// AuditService handles audit logging.
type AuditService struct {
	repo repository.AuditEventRepository
}

func NewAuditService(repo repository.AuditEventRepository) *AuditService {
	return &AuditService{repo: repo}
}

// RecordEvent records an audit event.
func (s *AuditService) RecordEvent(ctx context.Context, req RecordAuditRequest) (*entity.AuditEvent, error) {
	if req.ActorID == "" {
		return nil, ErrInvalidAction
	}
	if req.Action == "" {
		return nil, ErrInvalidAction
	}
	if req.Resource == "" {
		return nil, ErrInvalidAction
	}

	event := &entity.AuditEvent{
		ActorID:     req.ActorID,
		Action:      req.Action,
		Resource:    req.Resource,
		ResourceID:  req.ResourceID,
		Details:     req.Details,
		IPAddress:   req.IPAddress,
		UserAgent:   req.UserAgent,
		CreatedAt:   time.Now().UTC(),
	}

	if err := s.repo.Create(ctx, event); err != nil {
		return nil, fmt.Errorf("failed to create audit event: %w", err)
	}

	return event, nil
}

// GetAuditEvents retrieves audit events with filters.
func (s *AuditService) GetAuditEvents(ctx context.Context, filter AuditFilter) ([]*entity.AuditEvent, error) {
	return s.repo.FindWithFilter(ctx, filter)
}

// GetAuditEventByID retrieves a single audit event by ID.
func (s *AuditService) GetAuditEventByID(ctx context.Context, id int64) (*entity.AuditEvent, error) {
	return s.repo.FindByID(ctx, id)
}

// AuditFilter represents filters for audit event queries.
type AuditFilter struct {
	ActorID    string
	Action     string
	Resource   string
	ResourceID string
	StartTime  *time.Time
	EndTime    *time.Time
	Limit      int
	Offset     int
}

// FraudService handles fraud detection and scoring.
type FraudService struct {
	repo         repository.FraudEventRepository
	customerRepo repository.CustomerRepository
	riskRules    []RiskRule
}

func NewFraudService(
	repo repository.FraudEventRepository,
	customerRepo repository.CustomerRepository,
) *FraudService {
	return &FraudService{
		repo:         repo,
		customerRepo: customerRepo,
		riskRules:    defaultRiskRules(),
	}
}

// EvaluateRisk evaluates risk for a given action.
func (s *FraudService) EvaluateRisk(ctx context.Context, req RiskEvaluationRequest) (*RiskEvaluationResult, error) {
	var totalScore float64
	var triggeredRules []string

	for _, rule := range s.riskRules {
		score, triggered := rule.Evaluate(ctx, req)
		if triggered {
			totalScore += score
			triggeredRules = append(triggeredRules, rule.Name)
		}
	}

	// Normalize score to 0-100
	if totalScore > 100 {
		totalScore = 100
	}

	riskLevel := "low"
	if totalScore >= 70 {
		riskLevel = "critical"
	} else if totalScore >= 50 {
		riskLevel = "high"
	} else if totalScore >= 30 {
		riskLevel = "medium"
	}

	result := &RiskEvaluationResult{
		RiskScore:      totalScore,
		RiskLevel:      riskLevel,
		TriggeredRules: triggeredRules,
		ActionAllowed:  riskLevel != "critical",
	}

	// Record fraud event if score is significant
	if totalScore >= 30 {
		s.recordFraudEvent(ctx, req, result)
	}

	return result, nil
}

// CheckVelocity checks velocity limits for an action.
func (s *FraudService) CheckVelocity(ctx context.Context, actorID string, action string, window time.Duration, limit int) (bool, error) {
	// In a real implementation, this would check a sliding window
	// For now, return true (allowed)
	return true, nil
}

// RecordFraudEvent manually records a fraud event.
func (s *FraudService) RecordFraudEvent(ctx context.Context, req RecordFraudRequest) (*entity.FraudEvent, error) {
	return s.recordFraudEvent(ctx, RiskEvaluationRequest{
		CustomerID:     req.CustomerID,
		ActorID:        req.ActorID,
		Action:         req.Action,
		IPAddress:      req.IPAddress,
		UserAgent:      req.UserAgent,
		DeviceID:       req.DeviceID,
		Metadata:       req.Metadata,
	}, &RiskEvaluationResult{
		RiskScore:      req.RiskScore,
		RiskLevel:      req.RiskLevel,
		TriggeredRules: req.TriggeredRules,
	})
}

// GetFraudEvents retrieves fraud events with filters.
func (s *FraudService) GetFraudEvents(ctx context.Context, filter FraudFilter) ([]*entity.FraudEvent, error) {
	return s.repo.FindWithFilter(ctx, filter)
}

// GetFraudEventByID retrieves a single fraud event by ID.
func (s *FraudService) GetFraudEventByID(ctx context.Context, id int64) (*entity.FraudEvent, error) {
	return s.repo.FindByID(ctx, id)
}

// RecordFraudEvent records a fraud event to the repository.
func (s *FraudService) recordFraudEvent(ctx context.Context, req RiskEvaluationRequest, result *RiskEvaluationResult) (*entity.FraudEvent, error) {
	metadata := ""
	if req.Metadata != nil {
		metadata = fmt.Sprintf("%v", req.Metadata)
	}
	event := &entity.FraudEvent{
		CustomerID:     req.CustomerID,
		ActorID:        req.ActorID,
		Action:         req.Action,
		RiskScore:      result.RiskScore,
		RiskLevel:      result.RiskLevel,
		TriggeredRules: result.TriggeredRules,
		IPAddress:      req.IPAddress,
		UserAgent:      req.UserAgent,
		DeviceID:       req.DeviceID,
		Metadata:       metadata,
		CreatedAt:      time.Now().UTC(),
	}

	if err := s.repo.Create(ctx, event); err != nil {
		return nil, err
	}
	return event, nil
}

// RiskRule represents a fraud detection rule.
type RiskRule struct {
	Name        string
	Weight      float64
	Evaluate    func(ctx context.Context, req RiskEvaluationRequest) (float64, bool)
}

// defaultRiskRules returns default fraud detection rules.
func defaultRiskRules() []RiskRule {
	return []RiskRule{
		{
			Name:   "high_velocity_login",
			Weight: 25,
			Evaluate: func(ctx context.Context, req RiskEvaluationRequest) (float64, bool) {
				// Check if more than 5 logins in 1 minute
				// In real implementation, check Redis/sliding window
				return 0, false
			},
		},
		{
			Name:   "new_device_login",
			Weight: 15,
			Evaluate: func(ctx context.Context, req RiskEvaluationRequest) (float64, bool) {
				// Check if device is new
				// In real implementation, check device registry
				return 0, false
			},
		},
		{
			Name:   "unusual_location",
			Weight: 20,
			Evaluate: func(ctx context.Context, req RiskEvaluationRequest) (float64, bool) {
				// Check if login from unusual location
				return 0, false
			},
		},
		{
			Name:   "failed_login_attempts",
			Weight: 30,
			Evaluate: func(ctx context.Context, req RiskEvaluationRequest) (float64, bool) {
				// Check failed login attempts
				return 0, false
			},
		},
		{
			Name:   "new_account_high_value",
			Weight: 25,
			Evaluate: func(ctx context.Context, req RiskEvaluationRequest) (float64, bool) {
				// Check if new account doing high-value action
				return 0, false
			},
		},
	}
}

// Request/Response types
type RecordAuditRequest struct {
	ActorID    string                 `json:"actor_id"`
	Action     string                 `json:"action"`
	Resource   string                 `json:"resource"`
	ResourceID string                 `json:"resource_id,omitempty"`
	Details    string                 `json:"details,omitempty"`
	IPAddress  string                 `json:"ip_address,omitempty"`
	UserAgent  string                 `json:"user_agent,omitempty"`
	Metadata   map[string]interface{} `json:"metadata,omitempty"`
}

type RiskEvaluationRequest struct {
	CustomerID  int64                  `json:"customer_id,omitempty"`
	ActorID     string                 `json:"actor_id"`
	Action      string                 `json:"action"`
	IPAddress   string                 `json:"ip_address,omitempty"`
	UserAgent   string                 `json:"user_agent,omitempty"`
	DeviceID    string                 `json:"device_id,omitempty"`
	Metadata    map[string]interface{} `json:"metadata,omitempty"`
}

type RiskEvaluationResult struct {
	RiskScore      float64  `json:"risk_score"`
	RiskLevel      string   `json:"risk_level"` // low, medium, high, critical
	TriggeredRules []string `json:"triggered_rules"`
	ActionAllowed  bool     `json:"action_allowed"`
}

type RecordFraudRequest struct {
	CustomerID     int64                  `json:"customer_id,omitempty"`
	ActorID        string                 `json:"actor_id"`
	Action         string                 `json:"action"`
	RiskScore      float64                `json:"risk_score"`
	RiskLevel      string                 `json:"risk_level"`
	TriggeredRules []string               `json:"triggered_rules"`
	IPAddress      string                 `json:"ip_address,omitempty"`
	UserAgent      string                 `json:"user_agent,omitempty"`
	DeviceID       string                 `json:"device_id,omitempty"`
	Metadata       map[string]interface{} `json:"metadata,omitempty"`
}

type FraudFilter struct {
	CustomerID int64
	ActorID    string
	Action     string
	RiskLevel  string
	StartTime  *time.Time
	EndTime    *time.Time
	Limit      int
	Offset     int
}