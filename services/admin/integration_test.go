package admin_test

import (
	"context"
	"errors"
	"math"
	"testing"
	"time"

	"com.bhukkad/admin/internal/entity"
	adminsvc "com.bhukkad/admin/internal/service"
)

// ---- In-memory stub repositories for admin testing ----

type stubAnalyticsRepository struct {
	items  map[int64]*entity.AnalyticsMetric
	nextID int64
}

func newStubAnalyticsRepository() *stubAnalyticsRepository {
	return &stubAnalyticsRepository{items: make(map[int64]*entity.AnalyticsMetric)}
}

func (r *stubAnalyticsRepository) Create(ctx context.Context, m *entity.AnalyticsMetric) error {
	r.nextID++
	m.ID = r.nextID
	now := time.Now()
	m.CreatedAt = now
	r.items[r.nextID] = m
	return nil
}

func (r *stubAnalyticsRepository) FindByID(ctx context.Context, id int64) (*entity.AnalyticsMetric, error) {
	if m, ok := r.items[id]; ok {
		return m, nil
	}
	return nil, errors.New("analytics not found")
}

func (r *stubAnalyticsRepository) ListByMetric(ctx context.Context, metric string, offset, limit int) ([]*entity.AnalyticsMetric, error) {
	var result []*entity.AnalyticsMetric
	for _, m := range r.items {
		if m.Metric == metric {
			result = append(result, m)
		}
	}
	return result, nil
}

type stubAuditRepository struct {
	items  map[int64]*entity.AuditEvent
	nextID int64
}

func newStubAuditRepository() *stubAuditRepository {
	return &stubAuditRepository{items: make(map[int64]*entity.AuditEvent)}
}

func (r *stubAuditRepository) Create(ctx context.Context, e *entity.AuditEvent) error {
	r.nextID++
	e.ID = r.nextID
	now := time.Now()
	e.CreatedAt = now
	r.items[r.nextID] = e
	return nil
}

func (r *stubAuditRepository) FindByID(ctx context.Context, id int64) (*entity.AuditEvent, error) {
	if e, ok := r.items[id]; ok {
		return e, nil
	}
	return nil, errors.New("audit event not found")
}

func (r *stubAuditRepository) ListByActor(ctx context.Context, actorID string, offset, limit int) ([]*entity.AuditEvent, error) {
	var result []*entity.AuditEvent
	for _, e := range r.items {
		if e.ActorID == actorID {
			result = append(result, e)
		}
	}
	return result, nil
}

type stubFraudRepository struct {
	items  map[int64]*entity.FraudScore
	nextID int64
}

func newStubFraudRepository() *stubFraudRepository {
	return &stubFraudRepository{items: make(map[int64]*entity.FraudScore)}
}

func (r *stubFraudRepository) Create(ctx context.Context, fs *entity.FraudScore) error {
	r.nextID++
	fs.ID = r.nextID
	now := time.Now()
	fs.CreatedAt = now
	r.items[r.nextID] = fs
	return nil
}

func (r *stubFraudRepository) FindByID(ctx context.Context, id int64) (*entity.FraudScore, error) {
	if fs, ok := r.items[id]; ok {
		return fs, nil
	}
	return nil, errors.New("fraud score not found")
}

func (r *stubFraudRepository) FindByEntity(ctx context.Context, entityID, entityType string) (*entity.FraudScore, error) {
	for _, fs := range r.items {
		if fs.EntityID == entityID && fs.EntityType == entityType {
			return fs, nil
		}
	}
	return nil, errors.New("fraud score not found")
}

type stubExperimentRepository struct {
	items  map[int64]*entity.Experiment
	nextID int64
}

func newStubExperimentRepository() *stubExperimentRepository {
	return &stubExperimentRepository{items: make(map[int64]*entity.Experiment)}
}

func (r *stubExperimentRepository) Create(ctx context.Context, e *entity.Experiment) error {
	r.nextID++
	e.ID = r.nextID
	now := time.Now()
	e.CreatedAt = now
	r.items[r.nextID] = e
	return nil
}

func (r *stubExperimentRepository) FindByID(ctx context.Context, id int64) (*entity.Experiment, error) {
	if e, ok := r.items[id]; ok {
		return e, nil
	}
	return nil, errors.New("experiment not found")
}

func (r *stubExperimentRepository) List(ctx context.Context, offset, limit int) ([]*entity.Experiment, error) {
	var result []*entity.Experiment
	for _, e := range r.items {
		result = append(result, e)
	}
	return result, nil
}

type stubSupportTicketRepository struct {
	items  map[int64]*entity.SupportTicket
	nextID int64
}

func newStubSupportTicketRepository() *stubSupportTicketRepository {
	return &stubSupportTicketRepository{items: make(map[int64]*entity.SupportTicket)}
}

func (r *stubSupportTicketRepository) Create(ctx context.Context, st *entity.SupportTicket) error {
	r.nextID++
	st.ID = r.nextID
	now := time.Now()
	st.CreatedAt = now
	r.items[r.nextID] = st
	return nil
}

func (r *stubSupportTicketRepository) FindByID(ctx context.Context, id int64) (*entity.SupportTicket, error) {
	if st, ok := r.items[id]; ok {
		return st, nil
	}
	return nil, errors.New("support ticket not found")
}

func (r *stubSupportTicketRepository) ListByUser(ctx context.Context, userID string, offset, limit int) ([]*entity.SupportTicket, error) {
	var result []*entity.SupportTicket
	for _, st := range r.items {
		if st.UserID == userID {
			result = append(result, st)
		}
	}
	return result, nil
}

// ---- Test: Analytics ----

func TestAdminIntegration_Analytics(t *testing.T) {
	repo := newStubAnalyticsRepository()
	svc := adminsvc.NewAnalyticsService(repo)

	ctx := context.Background()

	// Record metrics
	metric1, err := svc.RecordMetric(ctx, adminsvc.RecordRequest{
		Metric: "order_count",
		Value:  150.0,
		Date:   "2024-01-15",
	})
	if err != nil {
		t.Fatalf("metric create failed: %v", err)
	}
	if metric1.ID == 0 {
		t.Fatal("expected non-zero metric ID")
	}
	if metric1.Metric != "order_count" {
		t.Fatalf("expected metric order_count, got %s", metric1.Metric)
	}
	if math.Abs(metric1.Value-150.0) > 0.001 {
		t.Fatalf("expected value 150.0, got %f", metric1.Value)
	}

	_, err = svc.RecordMetric(ctx, adminsvc.RecordRequest{
		Metric: "order_count",
		Value:  200.0,
		Date:   "2024-01-16",
	})
	if err != nil {
		t.Fatalf("metric create failed: %v", err)
	}

	// List metrics by metric name
	metrics, err := svc.ListMetrics(ctx, "order_count", 0, 10)
	if err != nil {
		t.Fatalf("metric list failed: %v", err)
	}
	if len(metrics) == 0 {
		t.Fatal("expected at least 1 metric")
	}
	if len(metrics) != 2 {
		t.Fatalf("expected 2 metrics, got %d", len(metrics))
	}

	// List metrics with different name (should be empty)
	emptyMetrics, err := svc.ListMetrics(ctx, "revenue", 0, 10)
	if err != nil {
		t.Fatalf("metric list failed: %v", err)
	}
	if len(emptyMetrics) != 0 {
		t.Fatalf("expected 0 metrics for revenue, got %d", len(emptyMetrics))
	}

	// Record metric with empty name (should fail)
	_, err = svc.RecordMetric(ctx, adminsvc.RecordRequest{
		Metric: "",
		Value:  100.0,
		Date:   "2024-01-17",
	})
	if err == nil {
		t.Fatal("expected error for empty metric name")
	}
}

// ---- Test: Audit ----

func TestAdminIntegration_Audit(t *testing.T) {
	repo := newStubAuditRepository()
	svc := adminsvc.NewAuditService(repo, nil)

	ctx := context.Background()

	// Record audit event
	event, err := svc.RecordEvent(ctx, adminsvc.AuditRecordRequest{
		ActorID:    "admin_1",
		Action:     "CREATE_ORDER",
		Resource:   "order",
		ResourceID: "order_123",
		Details:    "Created order for customer user_1",
	})
	if err != nil {
		t.Fatalf("audit event create failed: %v", err)
	}
	if event.ID == 0 {
		t.Fatal("expected non-zero audit event ID")
	}
	if event.ActorID != "admin_1" {
		t.Fatalf("expected actor ID admin_1, got %s", event.ActorID)
	}
	if event.Action != "CREATE_ORDER" {
		t.Fatalf("expected action CREATE_ORDER, got %s", event.Action)
	}
	if event.Resource != "order" {
		t.Fatalf("expected resource order, got %s", event.Resource)
	}
	if event.ResourceID != "order_123" {
		t.Fatalf("expected resource ID order_123, got %s", event.ResourceID)
	}

	// List events by actor
	events, err := svc.ListEventsByActor(ctx, "admin_1", 0, 10)
	if err != nil {
		t.Fatalf("audit event list failed: %v", err)
	}
	if len(events) == 0 {
		t.Fatal("expected at least 1 audit event")
	}
	if events[0].ID != event.ID {
		t.Fatalf("expected event ID %d, got %d", event.ID, events[0].ID)
	}

	// List events by different actor (should be empty)
	emptyEvents, err := svc.ListEventsByActor(ctx, "admin_2", 0, 10)
	if err != nil {
		t.Fatalf("audit event list failed: %v", err)
	}
	if len(emptyEvents) != 0 {
		t.Fatalf("expected 0 events for admin_2, got %d", len(emptyEvents))
	}

	// Record event with missing actor ID (should fail)
	_, err = svc.RecordEvent(ctx, adminsvc.AuditRecordRequest{
		Action:     "CREATE_ORDER",
		Resource:   "order",
		ResourceID: "order_456",
	})
	if err == nil {
		t.Fatal("expected error for missing actor ID")
	}

	// Record event with missing action (should fail)
	_, err = svc.RecordEvent(ctx, adminsvc.AuditRecordRequest{
		ActorID:    "admin_1",
		Resource:   "order",
		ResourceID: "order_456",
	})
	if err == nil {
		t.Fatal("expected error for missing action")
	}

	// Record event with missing resource (should fail)
	_, err = svc.RecordEvent(ctx, adminsvc.AuditRecordRequest{
		ActorID:    "admin_1",
		Action:     "CREATE_ORDER",
		ResourceID: "order_456",
	})
	if err == nil {
		t.Fatal("expected error for missing resource")
	}
}

// ---- Test: Fraud ----

func TestAdminIntegration_Fraud(t *testing.T) {
	repo := newStubFraudRepository()
	svc := adminsvc.NewFraudService(repo)

	ctx := context.Background()

	// Score an entity
	score, err := svc.ScoreEntity(ctx, adminsvc.ScoreRequest{
		EntityID:   "user_1",
		EntityType: "CUSTOMER",
		Score:      0.85,
		Level:      "HIGH",
	})
	if err != nil {
		t.Fatalf("fraud score failed: %v", err)
	}
	if score.ID == 0 {
		t.Fatal("expected non-zero fraud score ID")
	}
	if score.EntityID != "user_1" {
		t.Fatalf("expected entity ID user_1, got %s", score.EntityID)
	}
	if score.EntityType != "CUSTOMER" {
		t.Fatalf("expected entity type CUSTOMER, got %s", score.EntityType)
	}
	if math.Abs(score.Score-0.85) > 0.001 {
		t.Fatalf("expected score 0.85, got %f", score.Score)
	}
	if score.Level != "HIGH" {
		t.Fatalf("expected level HIGH, got %s", score.Level)
	}

	// Get fraud score by entity
	got, err := svc.GetScoreByEntity(ctx, "user_1", "CUSTOMER")
	if err != nil {
		t.Fatalf("fraud score get by entity failed: %v", err)
	}
	if got.ID != score.ID {
		t.Fatalf("expected fraud score ID %d, got %d", score.ID, got.ID)
	}
	if math.Abs(got.Score-0.85) > 0.001 {
		t.Fatalf("expected score 0.85, got %f", got.Score)
	}

	// Score entity with missing entity ID (should fail)
	_, err = svc.ScoreEntity(ctx, adminsvc.ScoreRequest{
		EntityType: "CUSTOMER",
		Score:      0.5,
		Level:      "MEDIUM",
	})
	if err == nil {
		t.Fatal("expected error for missing entity ID")
	}

	// Score entity with invalid score (> 1) (should fail)
	_, err = svc.ScoreEntity(ctx, adminsvc.ScoreRequest{
		EntityID:   "user_2",
		EntityType: "CUSTOMER",
		Score:      1.5,
		Level:      "LOW",
	})
	if err == nil {
		t.Fatal("expected error for score > 1")
	}

	// Score entity with invalid score (< 0) (should fail)
	_, err = svc.ScoreEntity(ctx, adminsvc.ScoreRequest{
		EntityID:   "user_3",
		EntityType: "CUSTOMER",
		Score:      -0.1,
		Level:      "LOW",
	})
	if err == nil {
		t.Fatal("expected error for score < 0")
	}
}

// ---- Test: Experiment ----

func TestAdminIntegration_Experiment(t *testing.T) {
	repo := newStubExperimentRepository()
	svc := adminsvc.NewExperimentService(repo)

	ctx := context.Background()

	// Create an experiment
	experiment, err := svc.CreateExperiment(ctx, adminsvc.CreateRequest{
		Name:        "Checkout Flow A/B Test",
		Description: "Test new checkout flow against existing",
		Status:      "ACTIVE",
		StartDate:   "2024-01-01",
		EndDate:     "2024-03-31",
	})
	if err != nil {
		t.Fatalf("experiment create failed: %v", err)
	}
	if experiment.ID == 0 {
		t.Fatal("expected non-zero experiment ID")
	}
	if experiment.Name != "Checkout Flow A/B Test" {
		t.Fatalf("expected name mismatch, got %s", experiment.Name)
	}
	if experiment.Status != "ACTIVE" {
		t.Fatalf("expected status ACTIVE, got %s", experiment.Status)
	}

	// List experiments
	experiments, err := svc.ListExperiments(ctx, 0, 10)
	if err != nil {
		t.Fatalf("experiment list failed: %v", err)
	}
	if len(experiments) == 0 {
		t.Fatal("expected at least 1 experiment")
	}
	if experiments[0].ID != experiment.ID {
		t.Fatalf("expected experiment ID %d, got %d", experiment.ID, experiments[0].ID)
	}

	// Create experiment with empty name (should fail)
	_, err = svc.CreateExperiment(ctx, adminsvc.CreateRequest{
		Name:        "",
		Description: "Test",
		Status:      "ACTIVE",
		StartDate:   "2024-01-01",
		EndDate:     "2024-03-31",
	})
	if err == nil {
		t.Fatal("expected error for empty experiment name")
	}
}

// ---- Test: Support Tickets ----

func TestAdminIntegration_SupportTickets(t *testing.T) {
	repo := newStubSupportTicketRepository()
	svc := adminsvc.NewSupportService(repo)

	ctx := context.Background()

	// Create a support ticket
	ticket, err := svc.CreateSupportTicket(ctx, adminsvc.SupportCreateRequest{
		UserID:      "user_1",
		Subject:     "Order Issue",
		Description: "My order #123 was not delivered on time.",
	})
	if err != nil {
		t.Fatalf("support ticket create failed: %v", err)
	}
	if ticket.ID == 0 {
		t.Fatal("expected non-zero ticket ID")
	}
	if ticket.UserID != "user_1" {
		t.Fatalf("expected user ID user_1, got %s", ticket.UserID)
	}
	if ticket.Subject != "Order Issue" {
		t.Fatalf("expected subject Order Issue, got %s", ticket.Subject)
	}
	if ticket.Status != "OPEN" {
		t.Fatalf("expected status OPEN, got %s", ticket.Status)
	}

	// List support tickets by user
	tickets, err := svc.ListSupportTickets(ctx, "user_1", 0, 10)
	if err != nil {
		t.Fatalf("support ticket list failed: %v", err)
	}
	if len(tickets) == 0 {
		t.Fatal("expected at least 1 ticket")
	}
	if tickets[0].ID != ticket.ID {
		t.Fatalf("expected ticket ID %d, got %d", ticket.ID, tickets[0].ID)
	}

	// Create ticket with missing user ID (should fail)
	_, err = svc.CreateSupportTicket(ctx, adminsvc.SupportCreateRequest{
		Subject:     "Test",
		Description: "Test description",
	})
	if err == nil {
		t.Fatal("expected error for missing user ID")
	}

	// Create ticket with missing subject (should fail)
	_, err = svc.CreateSupportTicket(ctx, adminsvc.SupportCreateRequest{
		UserID:      "user_1",
		Description: "Test description",
	})
	if err == nil {
		t.Fatal("expected error for missing subject")
	}
}
