package fraud

import (
	"context"
	"errors"
	"testing"
)

type mockFraudRepository struct {
	scores  map[int64]*FraudScore
	nextID  int64
}

func newMockFraudRepository() *mockFraudRepository {
	return &mockFraudRepository{
		scores: make(map[int64]*FraudScore),
		nextID: 1,
	}
}

func (m *mockFraudRepository) Create(ctx context.Context, s *FraudScore) error {
	s.ID = m.nextID
	m.nextID++
	m.scores[s.ID] = s
	return nil
}

func (m *mockFraudRepository) GetByID(ctx context.Context, id int64) (*FraudScore, error) {
	s, ok := m.scores[id]
	if !ok {
		return nil, errors.New("fraud score not found")
	}
	return s, nil
}

func (m *mockFraudRepository) GetByEntity(ctx context.Context, entityID, entityType string) (*FraudScore, error) {
	for _, s := range m.scores {
		if s.EntityID == entityID && s.EntityType == entityType {
			return s, nil
		}
	}
	return nil, errors.New("fraud score not found")
}

func TestFraudService_ScoreEntity(t *testing.T) {
	repo := newMockFraudRepository()
	svc := NewFraudService(repo)

	fs, err := svc.ScoreEntity(context.Background(), "user-123", "customer", 0.75, "medium")
	if err != nil {
		t.Fatalf("score failed: %v", err)
	}
	if fs.ID == 0 {
		t.Fatal("expected non-zero ID")
	}
	if fs.Level != "medium" {
		t.Fatalf("expected 'medium', got %s", fs.Level)
	}
}

func TestFraudService_ScoreInvalid(t *testing.T) {
	repo := newMockFraudRepository()
	svc := NewFraudService(repo)

	_, err := svc.ScoreEntity(context.Background(), "user-123", "customer", 1.5, "high")
	if err == nil {
		t.Fatal("expected error for invalid score")
	}
}

func TestFraudService_GetScoreByEntity(t *testing.T) {
	repo := newMockFraudRepository()
	svc := NewFraudService(repo)

	_, err := svc.ScoreEntity(context.Background(), "user-123", "customer", 0.75, "medium")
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
