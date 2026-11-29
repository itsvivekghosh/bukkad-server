package audit

import (
	"context"
)

// AuditService handles audit business logic.
type AuditService struct {
	repo AuditRepository
}

// NewAuditService creates an AuditService.
func NewAuditService(repo AuditRepository) *AuditService {
	return &AuditService{repo: repo}
}

// RecordEvent records an audit event.
func (s *AuditService) RecordEvent(ctx context.Context, actorID, action, resource, resourceID, details string) (*AuditEvent, error) {
	event := &AuditEvent{
		ActorID:     actorID,
		Action:      action,
		Resource:    resource,
		ResourceID:  resourceID,
		Details:     details,
	}
	if err := s.repo.Create(ctx, event); err != nil {
		return nil, err
	}
	return event, nil
}

// GetEvent retrieves an audit event by ID.
func (s *AuditService) GetEvent(ctx context.Context, id int64) (*AuditEvent, error) {
	return s.repo.GetByID(ctx, id)
}

// ListEventsByActor returns audit events for an actor.
func (s *AuditService) ListEventsByActor(ctx context.Context, actorID string, offset, limit int) ([]*AuditEvent, error) {
	if limit > 100 {
		limit = 100
	}
	return s.repo.ListByActor(ctx, actorID, offset, limit)
}
