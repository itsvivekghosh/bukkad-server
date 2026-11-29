package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"com.bhukkad/admin/internal/entity"
	"com.bhukkad/admin/internal/repository"
)

// mockAnalyticsRepository implements AnalyticsRepository for testing.
type mockAnalyticsRepository struct {
	metrics map[int64]*entity.AnalyticsMetric
	nextID  int64
}

func newMockAnalyticsRepository() *mockAnalyticsRepository {
	return &mockAnalyticsRepository{
		metrics: make(map[int64]*entity.AnalyticsMetric),
		nextID:  1,
	}
}

func (m *mockAnalyticsRepository) Create(ctx context.Context, a *entity.AnalyticsMetric) error {
	a.ID = m.nextID
	m.nextID++
	a.CreatedAt = time.Now()
	m.metrics[a.ID] = a
	return nil
}

func (m *mockAnalyticsRepository) FindByID(ctx context.Context, id int64) (*entity.AnalyticsMetric, error) {
	a, ok := m.metrics[id]
	if !ok {
		return nil, repository.ErrNotFound
	}
	return a, nil
}

func (m *mockAnalyticsRepository) ListByMetric(ctx context.Context, metric string, offset, limit int) ([]*entity.AnalyticsMetric, error) {
	var result []*entity.AnalyticsMetric
	count := 0
	for _, a := range m.metrics {
		if a.Metric != metric {
			continue
		}
		if count < offset {
			count++
			continue
		}
		result = append(result, a)
		count++
		if len(result) >= limit {
			break
		}
	}
	return result, nil
}

// mockAuditRepository implements AuditRepository for testing.
type mockAuditRepository struct {
	events map[int64]*entity.AuditEvent
	nextID int64
}

func newMockAuditRepository() *mockAuditRepository {
	return &mockAuditRepository{
		events: make(map[int64]*entity.AuditEvent),
		nextID: 1,
	}
}

func (m *mockAuditRepository) Create(ctx context.Context, e *entity.AuditEvent) error {
	e.ID = m.nextID
	m.nextID++
	e.CreatedAt = time.Now()
	m.events[e.ID] = e
	return nil
}

func (m *mockAuditRepository) FindByID(ctx context.Context, id int64) (*entity.AuditEvent, error) {
	e, ok := m.events[id]
	if !ok {
		return nil, repository.ErrNotFound
	}
	return e, nil
}

func (m *mockAuditRepository) ListByActor(ctx context.Context, actorID string, offset, limit int) ([]*entity.AuditEvent, error) {
	var result []*entity.AuditEvent
	count := 0
	for _, e := range m.events {
		if e.ActorID != actorID {
			continue
		}
		if count < offset {
			count++
			continue
		}
		result = append(result, e)
		count++
		if len(result) >= limit {
			break
		}
	}
	return result, nil
}

// mockFraudRepository implements FraudRepository for testing.
type mockFraudRepository struct {
	scores map[int64]*entity.FraudScore
	nextID int64
}

func newMockFraudRepository() *mockFraudRepository {
	return &mockFraudRepository{
		scores: make(map[int64]*entity.FraudScore),
		nextID: 1,
	}
}

func (m *mockFraudRepository) Create(ctx context.Context, s *entity.FraudScore) error {
	s.ID = m.nextID
	m.nextID++
	s.CreatedAt = time.Now()
	m.scores[s.ID] = s
	return nil
}

func (m *mockFraudRepository) FindByID(ctx context.Context, id int64) (*entity.FraudScore, error) {
	s, ok := m.scores[id]
	if !ok {
		return nil, repository.ErrNotFound
	}
	return s, nil
}

func (m *mockFraudRepository) FindByEntity(ctx context.Context, entityID, entityType string) (*entity.FraudScore, error) {
	for _, s := range m.scores {
		if s.EntityID == entityID && s.EntityType == entityType {
			return s, nil
		}
	}
	return nil, repository.ErrNotFound
}

// mockExperimentRepository implements ExperimentRepository for testing.
type mockExperimentRepository struct {
	experiments map[int64]*entity.Experiment
	nextID      int64
}

func newMockExperimentRepository() *mockExperimentRepository {
	return &mockExperimentRepository{
		experiments: make(map[int64]*entity.Experiment),
		nextID:      1,
	}
}

func (m *mockExperimentRepository) Create(ctx context.Context, e *entity.Experiment) error {
	if e.Name == "" {
		return errors.New("experiment name is required")
	}
	e.ID = m.nextID
	m.nextID++
	e.CreatedAt = time.Now()
	m.experiments[e.ID] = e
	return nil
}

func (m *mockExperimentRepository) FindByID(ctx context.Context, id int64) (*entity.Experiment, error) {
	e, ok := m.experiments[id]
	if !ok {
		return nil, repository.ErrNotFound
	}
	return e, nil
}

func (m *mockExperimentRepository) List(ctx context.Context, offset, limit int) ([]*entity.Experiment, error) {
	var result []*entity.Experiment
	count := 0
	for _, e := range m.experiments {
		if count < offset {
			count++
			continue
		}
		result = append(result, e)
		count++
		if len(result) >= limit {
			break
		}
	}
	return result, nil
}

// mockSupportTicketRepository implements SupportTicketRepository for testing.
type mockSupportTicketRepository struct {
	tickets map[int64]*entity.SupportTicket
	nextID  int64
}

func newMockSupportTicketRepository() *mockSupportTicketRepository {
	return &mockSupportTicketRepository{
		tickets: make(map[int64]*entity.SupportTicket),
		nextID:  1,
	}
}

func (m *mockSupportTicketRepository) Create(ctx context.Context, t *entity.SupportTicket) error {
	if t.UserID == "" {
		return errors.New("user ID is required")
	}
	if t.Subject == "" {
		return errors.New("subject is required")
	}
	t.ID = m.nextID
	m.nextID++
	t.CreatedAt = time.Now()
	m.tickets[t.ID] = t
	return nil
}

func (m *mockSupportTicketRepository) FindByID(ctx context.Context, id int64) (*entity.SupportTicket, error) {
	t, ok := m.tickets[id]
	if !ok {
		return nil, repository.ErrNotFound
	}
	return t, nil
}

func (m *mockSupportTicketRepository) ListByUser(ctx context.Context, userID string, offset, limit int) ([]*entity.SupportTicket, error) {
	var result []*entity.SupportTicket
	count := 0
	for _, t := range m.tickets {
		if t.UserID != userID {
			continue
		}
		if count < offset {
			count++
			continue
		}
		result = append(result, t)
		count++
		if len(result) >= limit {
			break
		}
	}
	return result, nil
}

func TestAnalyticsService_RecordMetric(t *testing.T) {
	repo := newMockAnalyticsRepository()
	svc := NewAnalyticsService(repo)

	m, err := svc.RecordMetric(context.Background(), RecordRequest{
		Metric: "daily_orders",
		Value:  150.0,
		Date:   "2026-01-15",
	})
	if err != nil {
		t.Fatalf("record failed: %v", err)
	}
	if m.ID == 0 {
		t.Fatal("expected non-zero ID")
	}
	if m.Metric != "daily_orders" {
		t.Fatalf("expected 'daily_orders', got %s", m.Metric)
	}
}

func TestAnalyticsService_RecordMetricInvalid(t *testing.T) {
	repo := newMockAnalyticsRepository()
	svc := NewAnalyticsService(repo)

	_, err := svc.RecordMetric(context.Background(), RecordRequest{
		Metric: "",
		Value:  150.0,
		Date:   "2026-01-15",
	})
	if err == nil {
		t.Fatal("expected error for missing metric name")
	}
}

func TestAnalyticsService_ListMetrics(t *testing.T) {
	repo := newMockAnalyticsRepository()
	svc := NewAnalyticsService(repo)

	for i := 0; i < 5; i++ {
		_, err := svc.RecordMetric(context.Background(), RecordRequest{
			Metric: "daily_orders",
			Value:  float64(i * 10),
			Date:   "2026-01-15",
		})
		if err != nil {
			t.Fatalf("record failed: %v", err)
		}
	}

	metrics, err := svc.ListMetrics(context.Background(), "daily_orders", 0, 3)
	if err != nil {
		t.Fatalf("list failed: %v", err)
	}
	if len(metrics) != 3 {
		t.Fatalf("expected 3 metrics, got %d", len(metrics))
	}
}

func TestAuditService_RecordEvent(t *testing.T) {
	repo := newMockAuditRepository()
	svc := NewAuditService(repo, nil)

	event, err := svc.RecordEvent(context.Background(), AuditRecordRequest{
		ActorID:    "admin-1",
		Action:     "login",
		Resource:   "auth",
		ResourceID: "user-123",
		Details:    "successful login",
	})
	if err != nil {
		t.Fatalf("record failed: %v", err)
	}
	if event.ID == 0 {
		t.Fatal("expected non-zero ID")
	}
	if event.Action != "login" {
		t.Fatalf("expected 'login', got %s", event.Action)
	}
}

func TestAuditService_RecordEventInvalid(t *testing.T) {
	repo := newMockAuditRepository()
	svc := NewAuditService(repo, nil)

	_, err := svc.RecordEvent(context.Background(), AuditRecordRequest{
		ActorID: "",
		Action:  "login",
		Resource: "auth",
	})
	if err == nil {
		t.Fatal("expected error for missing actor ID")
	}
}

func TestAuditService_ListEventsByActor(t *testing.T) {
	repo := newMockAuditRepository()
	svc := NewAuditService(repo, nil)

	for i := 0; i < 3; i++ {
		_, err := svc.RecordEvent(context.Background(), AuditRecordRequest{
			ActorID: "admin-1",
			Action:  "action",
			Resource: "resource",
		})
		if err != nil {
			t.Fatalf("record failed: %v", err)
		}
	}

	events, err := svc.ListEventsByActor(context.Background(), "admin-1", 0, 10)
	if err != nil {
		t.Fatalf("list failed: %v", err)
	}
	if len(events) != 3 {
		t.Fatalf("expected 3 events, got %d", len(events))
	}
}

func TestFraudService_ScoreEntity(t *testing.T) {
	repo := newMockFraudRepository()
	svc := NewFraudService(repo)

	score, err := svc.ScoreEntity(context.Background(), ScoreRequest{
		EntityID:   "user-123",
		EntityType: "customer",
		Score:      0.75,
		Level:      "medium",
	})
	if err != nil {
		t.Fatalf("score failed: %v", err)
	}
	if score.Level != "medium" {
		t.Fatalf("expected 'medium', got %s", score.Level)
	}
}

func TestFraudService_ScoreEntityInvalid(t *testing.T) {
	repo := newMockFraudRepository()
	svc := NewFraudService(repo)

	_, err := svc.ScoreEntity(context.Background(), ScoreRequest{
		EntityID:   "user-123",
		EntityType: "customer",
		Score:      1.5,
		Level:      "high",
	})
	if err == nil {
		t.Fatal("expected error for invalid score")
	}
}

func TestFraudService_GetScoreByEntity(t *testing.T) {
	repo := newMockFraudRepository()
	svc := NewFraudService(repo)

	_, err := svc.ScoreEntity(context.Background(), ScoreRequest{
		EntityID:   "user-123",
		EntityType: "customer",
		Score:      0.75,
		Level:      "medium",
	})
	if err != nil {
		t.Fatalf("score failed: %v", err)
	}

	fs, err := svc.GetScoreByEntity(context.Background(), "user-123", "customer")
	if err != nil {
		t.Fatalf("get by entity failed: %v", err)
	}
	if fs.EntityID != "user-123" {
		t.Fatalf("expected entity ID user-123, got %s", fs.EntityID)
	}
}

func TestExperimentService_CreateExperiment(t *testing.T) {
	repo := newMockExperimentRepository()
	svc := NewExperimentService(repo)

	exp, err := svc.CreateExperiment(context.Background(), CreateRequest{
		Name:        "checkout-flow",
		Description: "Test checkout flow",
		Status:      "active",
		StartDate:   "2026-01-01",
		EndDate:     "2026-02-01",
	})
	if err != nil {
		t.Fatalf("create failed: %v", err)
	}
	if exp.ID == 0 {
		t.Fatal("expected non-zero ID")
	}
	if exp.Name != "checkout-flow" {
		t.Fatalf("expected 'checkout-flow', got %s", exp.Name)
	}
}

func TestExperimentService_CreateExperimentInvalid(t *testing.T) {
	repo := newMockExperimentRepository()
	svc := NewExperimentService(repo)

	_, err := svc.CreateExperiment(context.Background(), CreateRequest{
		Name:        "",
		Status:      "active",
	})
	if err == nil {
		t.Fatal("expected error for missing experiment name")
	}
}

func TestExperimentService_ListExperiments(t *testing.T) {
	repo := newMockExperimentRepository()
	svc := NewExperimentService(repo)

	for i := 0; i < 3; i++ {
		_, err := svc.CreateExperiment(context.Background(), CreateRequest{
			Name:        "exp-" + string(rune('A'+i)),
			Status:      "active",
		})
		if err != nil {
			t.Fatalf("create failed: %v", err)
		}
	}

	exps, err := svc.ListExperiments(context.Background(), 0, 10)
	if err != nil {
		t.Fatalf("list failed: %v", err)
	}
	if len(exps) != 3 {
		t.Fatalf("expected 3 experiments, got %d", len(exps))
	}
}

func TestSupportService_CreateSupportTicket(t *testing.T) {
	repo := newMockSupportTicketRepository()
	svc := NewSupportService(repo)

	ticket, err := svc.CreateSupportTicket(context.Background(), SupportCreateRequest{
		UserID:      "user-1",
		Subject:     "Billing Issue",
		Description: "I was charged twice",
	})
	if err != nil {
		t.Fatalf("create failed: %v", err)
	}
	if ticket.Subject != "Billing Issue" {
		t.Fatalf("expected 'Billing Issue', got %s", ticket.Subject)
	}
}

func TestSupportService_CreateSupportTicketInvalid(t *testing.T) {
	repo := newMockSupportTicketRepository()
	svc := NewSupportService(repo)

	_, err := svc.CreateSupportTicket(context.Background(), SupportCreateRequest{
		UserID:      "",
		Subject:     "Test",
	})
	if err == nil {
		t.Fatal("expected error for missing user ID")
	}

	_, err = svc.CreateSupportTicket(context.Background(), SupportCreateRequest{
		UserID:      "user-1",
		Subject:     "",
	})
	if err == nil {
		t.Fatal("expected error for missing subject")
	}
}

func TestSupportService_ListSupportTickets(t *testing.T) {
	repo := newMockSupportTicketRepository()
	svc := NewSupportService(repo)

	for i := 0; i < 3; i++ {
		_, err := svc.CreateSupportTicket(context.Background(), SupportCreateRequest{
			UserID:      "user-1",
			Subject:     "Test Issue",
			Description: "Test description",
		})
		if err != nil {
			t.Fatalf("create failed: %v", err)
		}
	}

	tickets, err := svc.ListSupportTickets(context.Background(), "user-1", 0, 10)
	if err != nil {
		t.Fatalf("list failed: %v", err)
	}
	if len(tickets) != 3 {
		t.Fatalf("expected 3 tickets, got %d", len(tickets))
	}
}

var _ = errors.Is
