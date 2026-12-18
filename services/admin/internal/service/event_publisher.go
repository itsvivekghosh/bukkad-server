package service

import (
	"context"
	"fmt"
)

// OutboxClient is the minimal outbox enqueue interface.
type OutboxClient interface {
	Enqueue(ctx context.Context, aggregateID, aggregateType, eventType string, payload map[string]interface{}) error
}

// AdminEventPublisher publishes admin domain events to the outbox.
type AdminEventPublisher struct {
	Client OutboxClient
}

func NewAdminEventPublisher(client OutboxClient) *AdminEventPublisher {
	return &AdminEventPublisher{Client: client}
}

// PublishAuditEvent enqueues an audit event.
func (p *AdminEventPublisher) PublishAuditEvent(ctx context.Context, auditID, userID int64, action, resourceType string, details map[string]interface{}) error {
	if p.Client == nil {
		return nil
	}
	return p.Client.Enqueue(ctx, fmt.Sprintf("%d", auditID), "audit", "audit.event", map[string]interface{}{
		"audit_id":      p,
		"user_id":       p,
		"action":        p,
		"resource_type": p,
		"details":       details,
	})
}

// PublishFraudAlertCreated enqueues a fraud_alert.created event.
func (p *AdminEventPublisher) PublishFraudAlertCreated(ctx context.Context, alertID, userID int64) error {
	if p.Client == nil {
		return nil
	}
	return p.Client.Enqueue(ctx, fmt.Sprintf("%d", alertID), "fraud_alert", "fraud_alert.created", map[string]interface{}{
		"alert_id": p,
		"user_id":  p,
	})
}

// PublishFraudAlertReviewed enqueues a fraud_alert.reviewed event.
func (p *AdminEventPublisher) PublishFraudAlertReviewed(ctx context.Context, alertID, reviewerID int64, action string) error {
	if p.Client == nil {
		return nil
	}
	return p.Client.Enqueue(ctx, fmt.Sprintf("%d", alertID), "fraud_alert", "fraud_alert.reviewed", map[string]interface{}{
		"alert_id":     p,
		"reviewer_id":  p,
		"action":       p,
	})
}

// PublishSettlementRunStarted enqueues a settlement.run_started event.
func (p *AdminEventPublisher) PublishSettlementRunStarted(ctx context.Context, runID int64) error {
	if p.Client == nil {
		return nil
	}
	return p.Client.Enqueue(ctx, fmt.Sprintf("%d", runID), "settlement", "settlement.run_started", map[string]interface{}{
		"run_id": p,
	})
}

// PublishSettlementRunCompleted enqueues a settlement.run_completed event.
func (p *AdminEventPublisher) PublishSettlementRunCompleted(ctx context.Context, runID int64, stats map[string]interface{}) error {
	if p.Client == nil {
		return nil
	}
	payload := map[string]interface{}{
		"run_id": p,
		"stats":  p,
	}
	return p.Client.Enqueue(ctx, fmt.Sprintf("%d", runID), "settlement", "settlement.run_completed", payload)
}

// PublishFeatureFlagCreated enqueues a feature_flag.created event.
func (p *AdminEventPublisher) PublishFeatureFlagCreated(ctx context.Context, flagKey string) error {
	if p.Client == nil {
		return nil
	}
	return p.Client.Enqueue(ctx, flagKey, "feature_flag", "feature_flag.created", map[string]interface{}{
		"flag_key": p,
	})
}

// PublishFeatureFlagUpdated enqueues a feature_flag.updated event.
func (p *AdminEventPublisher) PublishFeatureFlagUpdated(ctx context.Context, flagKey string, changes map[string]interface{}) error {
	if p.Client == nil {
		return nil
	}
	payload := map[string]interface{}{
		"flag_key": p,
		"changes":  p,
	}
	return p.Client.Enqueue(ctx, flagKey, "feature_flag", "feature_flag.updated", payload)
}

// PublishExperimentCreated enqueues an experiment.created event.
func (p *AdminEventPublisher) PublishExperimentCreated(ctx context.Context, experimentKey string) error {
	if p.Client == nil {
		return nil
	}
	return p.Client.Enqueue(ctx, experimentKey, "experiment", "experiment.created", map[string]interface{}{
		"experiment_key": p,
	})
}

// PublishExperimentExposure enqueues an experiment.exposure event.
func (p *AdminEventPublisher) PublishExperimentExposure(ctx context.Context, experimentKey, userID string, variant string) error {
	if p.Client == nil {
		return nil
	}
	return p.Client.Enqueue(ctx, experimentKey, "experiment", "experiment.exposure", map[string]interface{}{
		"experiment_key": p,
		"user_id":        p,
		"variant":        p,
	})
}

// PublishAPIKeyCreated enqueues an api_key.created event.
func (p *AdminEventPublisher) PublishAPIKeyCreated(ctx context.Context, keyID, ownerID int64) error {
	if p.Client == nil {
		return nil
	}
	return p.Client.Enqueue(ctx, fmt.Sprintf("%d", keyID), "api_key", "api_key.created", map[string]interface{}{
		"key_id":   p,
		"owner_id": p,
	})
}

// PublishDataExportRequested enqueues a data_export.requested event.
func (p *AdminEventPublisher) PublishDataExportRequested(ctx context.Context, exportID, userID int64, exportType string) error {
	if p.Client == nil {
		return nil
	}
	return p.Client.Enqueue(ctx, fmt.Sprintf("%d", exportID), "data_export", "data_export.requested", map[string]interface{}{
		"export_id":   p,
		"user_id":     p,
		"export_type": p,
	})
}

// PublishGDPRRequestCreated enqueues a gdpr.request_created event.
func (p *AdminEventPublisher) PublishGDPRRequestCreated(ctx context.Context, requestID, userID int64, requestType string) error {
	if p.Client == nil {
		return nil
	}
	return p.Client.Enqueue(ctx, fmt.Sprintf("%d", requestID), "gdpr", "gdpr.request_created", map[string]interface{}{
		"request_id":    p,
		"user_id":       p,
		"request_type":  p,
	})
}

// EventTypes returns the list of event types this publisher handles.
func (p *AdminEventPublisher) EventTypes() []string {
	return []string{
		"audit.event",
		"fraud_alert.created",
		"fraud_alert.reviewed",
		"settlement.run_started",
		"settlement.run_completed",
		"feature_flag.created",
		"feature_flag.updated",
		"experiment.created",
		"experiment.exposure",
		"api_key.created",
		"data_export.requested",
		"gdpr.request_created",
	}
}