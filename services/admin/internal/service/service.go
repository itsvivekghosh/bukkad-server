package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"strconv"
	"time"

	"com.bhukkad/admin/internal/entity"
	"com.bhukkad/admin/internal/repository"
)

// OutboxClient enqueues events to the transactional outbox.
type OutboxClient interface {
	Enqueue(ctx context.Context, aggregateID, aggregateType, eventType string, payload map[string]interface{}) error
}

// AnalyticsService handles analytics business logic.
type AnalyticsService struct {
	repo repository.AnalyticsRepository
}

// NewAnalyticsService creates a new analytics service.
func NewAnalyticsService(repo repository.AnalyticsRepository) *AnalyticsService {
	return &AnalyticsService{repo: repo}
}

// RecordRequest represents an analytics metric creation request.
type RecordRequest struct {
	Metric string  `json:"metric"`
	Value  float64 `json:"value"`
	Date   string  `json:"date"`
}

// RecordMetric records an analytics metric.
func (s *AnalyticsService) RecordMetric(ctx context.Context, req RecordRequest) (*entity.AnalyticsMetric, error) {
	if req.Metric == "" {
		return nil, errors.New("metric is required")
	}

	metric := &entity.AnalyticsMetric{
		Metric: req.Metric,
		Value:  req.Value,
		Date:   req.Date,
		CreatedAt: time.Now(),
	}
	if err := s.repo.Create(ctx, metric); err != nil {
		return nil, fmt.Errorf("failed to record metric: %w", err)
	}
	return metric, nil
}

// ListMetrics lists metrics by metric name.
func (s *AnalyticsService) ListMetrics(ctx context.Context, metric string, offset, limit int) ([]*entity.AnalyticsMetric, error) {
	return s.repo.ListByMetric(ctx, metric, offset, limit)
}

// AuditService handles audit business logic.
type AuditService struct {
	repo    repository.AuditRepository
	outbox  OutboxClient
}

// NewAuditService creates a new audit service.
func NewAuditService(repo repository.AuditRepository, outbox OutboxClient) *AuditService {
	return &AuditService{repo: repo, outbox: outbox}
}

// RecordRequest represents an audit event creation request.
type AuditRecordRequest struct {
	ActorID    string `json:"actor_id"`
	Action     string `json:"action"`
	Resource   string `json:"resource"`
	ResourceID string `json:"resource_id"`
	Details    string `json:"details,omitempty"`
}

// RecordEvent records an audit event.
func (s *AuditService) RecordEvent(ctx context.Context, req AuditRecordRequest) (*entity.AuditEvent, error) {
	if req.ActorID == "" {
		return nil, errors.New("actor ID is required")
	}
	if req.Action == "" {
		return nil, errors.New("action is required")
	}
	if req.Resource == "" {
		return nil, errors.New("resource is required")
	}

	event := &entity.AuditEvent{
		ActorID:    req.ActorID,
		Action:     req.Action,
		Resource:   req.Resource,
		ResourceID: req.ResourceID,
		Details:    req.Details,
		CreatedAt:  time.Now(),
	}
	if err := s.repo.Create(ctx, event); err != nil {
		return nil, fmt.Errorf("failed to record event: %w", err)
	}

	// Publish event to outbox for event-driven architecture
	if s.outbox != nil {
		payload := map[string]interface{}{
			"actor_id":    req.ActorID,
			"action":      req.Action,
			"resource":    req.Resource,
			"resource_id": req.ResourceID,
			"details":     req.Details,
			"created_at":  time.Now(),
		}
		payloadBytes, _ := json.Marshal(payload)
		_ = payloadBytes
		if err := s.outbox.Enqueue(ctx, strconv.FormatInt(event.ID, 10), "audit_event", "audit.recorded", payload); err != nil {
			// Log error but don't fail the request
			log.Printf("Failed to enqueue audit event to outbox: %v", err)
		}
	}
	return event, nil
}

// ListEventsByActor lists audit events by actor.
func (s *AuditService) ListEventsByActor(ctx context.Context, actorID string, offset, limit int) ([]*entity.AuditEvent, error) {
	return s.repo.ListByActor(ctx, actorID, offset, limit)
}

// FraudService handles fraud scoring business logic.
type FraudService struct {
	repo repository.FraudRepository
}

// NewFraudService creates a new fraud service.
func NewFraudService(repo repository.FraudRepository) *FraudService {
	return &FraudService{repo: repo}
}

// ScoreRequest represents a fraud scoring request.
type ScoreRequest struct {
	EntityID   string  `json:"entity_id"`
	EntityType string  `json:"entity_type"`
	Score      float64 `json:"score"`
	Level      string  `json:"level"`
}

// ScoreEntity scores an entity for fraud.
func (s *FraudService) ScoreEntity(ctx context.Context, req ScoreRequest) (*entity.FraudScore, error) {
	if req.EntityID == "" {
		return nil, errors.New("entity ID is required")
	}
	if req.EntityType == "" {
		return nil, errors.New("entity type is required")
	}
	if req.Score < 0 || req.Score > 1 {
		return nil, errors.New("score must be between 0 and 1")
	}

	score := &entity.FraudScore{
		EntityID:   req.EntityID,
		EntityType: req.EntityType,
		Score:      req.Score,
		Level:      req.Level,
		CreatedAt:  time.Now(),
	}
	if err := s.repo.Create(ctx, score); err != nil {
		return nil, fmt.Errorf("failed to create fraud score: %w", err)
	}
	return score, nil
}

// GetScoreByEntity gets a fraud score by entity.
func (s *FraudService) GetScoreByEntity(ctx context.Context, entityID, entityType string) (*entity.FraudScore, error) {
	return s.repo.FindByEntity(ctx, entityID, entityType)
}

// ExperimentService handles experiment business logic.
type ExperimentService struct {
	repo repository.ExperimentRepository
}

// NewExperimentService creates a new experiment service.
func NewExperimentService(repo repository.ExperimentRepository) *ExperimentService {
	return &ExperimentService{repo: repo}
}

// CreateRequest represents an experiment creation request.
type CreateRequest struct {
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	Status      string `json:"status"`
	StartDate   string `json:"start_date"`
	EndDate     string `json:"end_date,omitempty"`
}

// CreateExperiment creates a new experiment.
func (s *ExperimentService) CreateExperiment(ctx context.Context, req CreateRequest) (*entity.Experiment, error) {
	if req.Name == "" {
		return nil, errors.New("name is required")
	}

	experiment := &entity.Experiment{
		Name:        req.Name,
		Description: req.Description,
		Status:      req.Status,
		StartDate:   req.StartDate,
		EndDate:     req.EndDate,
		CreatedAt:   time.Now(),
	}
	if err := s.repo.Create(ctx, experiment); err != nil {
		return nil, fmt.Errorf("failed to create experiment: %w", err)
	}
	return experiment, nil
}

// ListExperiments lists experiments.
func (s *ExperimentService) ListExperiments(ctx context.Context, offset, limit int) ([]*entity.Experiment, error) {
	return s.repo.List(ctx, offset, limit)
}

// SupportService handles support ticket business logic.
type SupportService struct {
	repo repository.SupportTicketRepository
}

// NewSupportService creates a new support service.
func NewSupportService(repo repository.SupportTicketRepository) *SupportService {
	return &SupportService{repo: repo}
}

// CreateRequest represents a support ticket creation request.
type SupportCreateRequest struct {
	UserID      string `json:"user_id"`
	Subject     string `json:"subject"`
	Description string `json:"description"`
}

// CreateSupportTicket creates a new support ticket.
func (s *SupportService) CreateSupportTicket(ctx context.Context, req SupportCreateRequest) (*entity.SupportTicket, error) {
	if req.UserID == "" {
		return nil, errors.New("user ID is required")
	}
	if req.Subject == "" {
		return nil, errors.New("subject is required")
	}

	ticket := &entity.SupportTicket{
		UserID:      req.UserID,
		Subject:     req.Subject,
		Description: req.Description,
		Status:      "OPEN",
		CreatedAt:   time.Now(),
	}
	if err := s.repo.Create(ctx, ticket); err != nil {
		return nil, fmt.Errorf("failed to create support ticket: %w", err)
	}
	return ticket, nil
}

// ListSupportTickets lists support tickets by user.
func (s *SupportService) ListSupportTickets(ctx context.Context, userID string, offset, limit int) ([]*entity.SupportTicket, error) {
	return s.repo.ListByUser(ctx, userID, offset, limit)
}