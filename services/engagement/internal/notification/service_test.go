package notification

import (
	"context"
	"errors"
	"testing"
)

// mockNotificationRepository implements NotificationRepository for testing.
type mockNotificationRepository struct {
	notifications map[int64]*Notification
	nextID        int64
}

func newMockNotificationRepository() *mockNotificationRepository {
	return &mockNotificationRepository{
		notifications: make(map[int64]*Notification),
		nextID:        1,
	}
}

func (m *mockNotificationRepository) Create(ctx context.Context, n *Notification) error {
	n.ID = m.nextID
	m.nextID++
	m.notifications[n.ID] = n
	return nil
}

func (m *mockNotificationRepository) GetByID(ctx context.Context, id int64) (*Notification, error) {
	n, ok := m.notifications[id]
	if !ok {
		return nil, errors.New("notification not found")
	}
	return n, nil
}

func (m *mockNotificationRepository) ListByUser(ctx context.Context, userID string, offset, limit int) ([]*Notification, error) {
	var result []*Notification
	for _, n := range m.notifications {
		if n.UserID == userID {
			result = append(result, n)
		}
	}
	return result, nil
}

func (m *mockNotificationRepository) MarkRead(ctx context.Context, id int64) error {
	if _, ok := m.notifications[id]; !ok {
		return errors.New("notification not found")
	}
	m.notifications[id].Read = true
	return nil
}

func TestNotificationService_CreateNotification(t *testing.T) {
	repo := newMockNotificationRepository()
	svc := NewNotificationService(repo)

	n, err := svc.CreateNotification(context.Background(), "user-1", "order", "Order Confirmed", "Your order has been confirmed")
	if err != nil {
		t.Fatalf("create failed: %v", err)
	}
	if n.ID == 0 {
		t.Fatal("expected non-zero ID")
	}
	if n.Read {
		t.Fatal("expected notification to be unread")
	}
}

func TestNotificationService_CreateEmptyUserID(t *testing.T) {
	repo := newMockNotificationRepository()
	svc := NewNotificationService(repo)

	_, err := svc.CreateNotification(context.Background(), "", "order", "Title", "Content")
	if err == nil {
		t.Fatal("expected error for empty user ID")
	}
}

func TestNotificationService_GetNotification(t *testing.T) {
	repo := newMockNotificationRepository()
	svc := NewNotificationService(repo)

	n, err := svc.CreateNotification(context.Background(), "user-1", "order", "Order Confirmed", "Your order has been confirmed")
	if err != nil {
		t.Fatalf("create failed: %v", err)
	}

	fetched, err := svc.GetNotification(context.Background(), n.ID)
	if err != nil {
		t.Fatalf("get failed: %v", err)
	}
	if fetched.ID != n.ID {
		t.Fatalf("expected notification ID %d, got %d", n.ID, fetched.ID)
	}
}

func TestNotificationService_MarkRead(t *testing.T) {
	repo := newMockNotificationRepository()
	svc := NewNotificationService(repo)

	n, err := svc.CreateNotification(context.Background(), "user-1", "order", "Order Confirmed", "Your order has been confirmed")
	if err != nil {
		t.Fatalf("create failed: %v", err)
	}

	err = svc.MarkRead(context.Background(), n.ID)
	if err != nil {
		t.Fatalf("mark read failed: %v", err)
	}

	fetched, err := svc.GetNotification(context.Background(), n.ID)
	if err != nil {
		t.Fatalf("get failed: %v", err)
	}
	if !fetched.Read {
		t.Fatal("expected notification to be read")
	}
}
