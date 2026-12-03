package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/bhukkad/commerce/internal/entity"
)

// ---- In-memory fakes ----

type fakeOrderRepo struct {
	items []*entity.Order
	next  int64
}

func (f *fakeOrderRepo) Create(_ context.Context, o *entity.Order) error {
	f.next++
	o.ID = f.next
	if o.CreatedAt.IsZero() {
		o.CreatedAt = time.Now()
	}
	o.UpdatedAt = time.Now()
	f.items = append(f.items, o)
	return nil
}
func (f *fakeOrderRepo) FindByID(_ context.Context, id int64) (*entity.Order, error) {
	for _, o := range f.items {
		if o.ID == id {
			return o, nil
		}
	}
	return nil, errors.New("order not found")
}
func (f *fakeOrderRepo) FindByCustomerID(_ context.Context, _ int64, _, _ int) ([]*entity.Order, error) {
	return f.items, nil
}
func (f *fakeOrderRepo) FindByRestaurantID(_ context.Context, _ int64, _, _ int) ([]*entity.Order, error) {
	return f.items, nil
}
func (f *fakeOrderRepo) FindByStatus(_ context.Context, _ string, _, _ int) ([]*entity.Order, error) {
	return f.items, nil
}
func (f *fakeOrderRepo) FindByStatusAndScheduledAtLessThanEqual(_ context.Context, _ string, _ time.Time, _, _ int) ([]*entity.Order, error) {
	return f.items, nil
}
func (f *fakeOrderRepo) UpdateStatus(_ context.Context, id int64, status string) error {
	for _, o := range f.items {
		if o.ID == id {
			o.Status = status
			return nil
		}
	}
	return errors.New("order not found")
}
func (f *fakeOrderRepo) CountByCustomerID(_ context.Context, _ int64) (int64, error) {
	return int64(len(f.items)), nil
}
func (f *fakeOrderRepo) CountByRestaurantID(_ context.Context, _ int64) (int64, error) {
	return int64(len(f.items)), nil
}
func (f *fakeOrderRepo) CountByStatus(_ context.Context, _ string) (int64, error) {
	return int64(len(f.items)), nil
}
func (f *fakeOrderRepo) ExistsByID(_ context.Context, id int64) (bool, error) {
	for _, o := range f.items {
		if o.ID == id {
			return true, nil
		}
	}
	return false, nil
}

func (f *fakeOrderRepo) FindByIDWithItems(_ context.Context, id int64) (*entity.Order, error) {
	for _, o := range f.items {
		if o.ID == id {
			return o, nil
		}
	}
	return nil, errors.New("order not found")
}

func (f *fakeOrderRepo) FindByCustomerIDCursor(_ context.Context, _ int64, _ string, _ int) ([]*entity.Order, string, error) {
	return f.items, "", nil
}

func (f *fakeOrderRepo) FindTimeline(_ context.Context, _ int64) ([]*entity.OrderTimelineEvent, error) {
	return nil, nil
}

type fakeOrderItemRepo struct {
	items []*entity.OrderItem
	next  int64
}

func (f *fakeOrderItemRepo) Create(_ context.Context, it *entity.OrderItem) error {
	f.next++
	it.ID = f.next
	f.items = append(f.items, it)
	return nil
}
func (f *fakeOrderItemRepo) FindByOrderID(_ context.Context, orderID int64) ([]*entity.OrderItem, error) {
	var out []*entity.OrderItem
	for _, it := range f.items {
		if it.OrderID == orderID {
			out = append(out, it)
		}
	}
	return out, nil
}

// ---- Tests ----

func TestOrderService_CreateOrder(t *testing.T) {
	svc := NewOrderService(&fakeOrderRepo{}, &fakeOrderItemRepo{})
	o, err := svc.CreateOrder(context.Background(), CreateRequest{
		CustomerID:   1,
		RestaurantID: 2,
		Items:        []CreateOrderItemRequest{{MenuItemID: 10, Quantity: 2, UnitPrice: 50}},
	})
	if err != nil {
		t.Fatalf("CreateOrder: %v", err)
	}
	if o.ID == 0 || o.CustomerID != 1 || o.RestaurantID != 2 {
		t.Fatalf("unexpected order: %+v", o)
	}
	if o.TotalAmount <= 0 {
		t.Fatalf("expected positive total, got %v", o.TotalAmount)
	}
}

func TestOrderService_CreateOrderValidation(t *testing.T) {
	svc := NewOrderService(&fakeOrderRepo{}, &fakeOrderItemRepo{})
	cases := []CreateRequest{
		{CustomerID: 0, RestaurantID: 2, Items: []CreateOrderItemRequest{{MenuItemID: 1, Quantity: 1, UnitPrice: 1}}},
		{CustomerID: 1, RestaurantID: 0, Items: []CreateOrderItemRequest{{MenuItemID: 1, Quantity: 1, UnitPrice: 1}}},
		{CustomerID: 1, RestaurantID: 2, Items: nil},
		{CustomerID: 1, RestaurantID: 2, Items: []CreateOrderItemRequest{{MenuItemID: 1, Quantity: 0, UnitPrice: 1}}},
		{CustomerID: 1, RestaurantID: 2, Items: []CreateOrderItemRequest{{MenuItemID: 1, Quantity: 1, UnitPrice: 0}}},
	}
	for i, c := range cases {
		if _, err := svc.CreateOrder(context.Background(), c); err == nil {
			t.Fatalf("case %d: expected validation error", i)
		}
	}
}

func TestOrderService_GetOrder(t *testing.T) {
	repo := &fakeOrderRepo{}
	svc := NewOrderService(repo, &fakeOrderItemRepo{})
	created, err := svc.CreateOrder(context.Background(), CreateRequest{
		CustomerID: 1, RestaurantID: 2,
		Items: []CreateOrderItemRequest{{MenuItemID: 10, Quantity: 1, UnitPrice: 100}},
	})
	if err != nil {
		t.Fatalf("CreateOrder: %v", err)
	}
	got, err := svc.GetOrder(context.Background(), created.ID)
	if err != nil {
		t.Fatalf("GetOrder: %v", err)
	}
	if got.ID != created.ID {
		t.Fatalf("expected order %d, got %d", created.ID, got.ID)
	}
}