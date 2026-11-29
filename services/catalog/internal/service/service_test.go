package service

import (
	"context"
	"errors"
	"testing"

	"com.bhukkad/catalog/internal/entity"
	"com.bhukkad/catalog/internal/repository"
)

// ---- In-memory fakes ----

type fakeCuisineRepo struct {
	items []*entity.Cuisine
	next  int64
}

func (f *fakeCuisineRepo) Create(_ context.Context, c *entity.Cuisine) error {
	f.next++
	c.ID = f.next
	f.items = append(f.items, c)
	return nil
}
func (f *fakeCuisineRepo) FindByID(_ context.Context, id int64) (*entity.Cuisine, error) {
	for _, c := range f.items {
		if c.ID == id {
			return c, nil
		}
	}
	return nil, errors.New("cuisine not found")
}
func (f *fakeCuisineRepo) List(_ context.Context, _, _ int) ([]*entity.Cuisine, error) {
	return f.items, nil
}
func (f *fakeCuisineRepo) All(_ context.Context) ([]*entity.Cuisine, error) {
	return f.items, nil
}

type fakeMenuItemRepo struct {
	items []*entity.MenuItem
	next  int64
}

func (f *fakeMenuItemRepo) Create(_ context.Context, m *entity.MenuItem) error {
	f.next++
	m.ID = f.next
	f.items = append(f.items, m)
	return nil
}
func (f *fakeMenuItemRepo) FindByID(_ context.Context, id int64) (*entity.MenuItem, error) {
	for _, m := range f.items {
		if m.ID == id {
			return m, nil
		}
	}
	return nil, errors.New("menu item not found")
}
func (f *fakeMenuItemRepo) FindByRestaurantID(_ context.Context, _ int64, _, _ int) ([]*entity.MenuItem, error) {
	return f.items, nil
}
func (f *fakeMenuItemRepo) ListByRestaurant(_ context.Context, _ int64, _, _ int) ([]*entity.MenuItem, error) {
	return f.items, nil
}
func (f *fakeMenuItemRepo) FindAvailableByRestaurantID(_ context.Context, _ int64, _, _ int) ([]*entity.MenuItem, error) {
	return f.items, nil
}
func (f *fakeMenuItemRepo) Update(_ context.Context, m *entity.MenuItem) error {
	for i, it := range f.items {
		if it.ID == m.ID {
			f.items[i] = m
			return nil
		}
	}
	return errors.New("menu item not found")
}
func (f *fakeMenuItemRepo) Delete(_ context.Context, id int64) error {
	for i, it := range f.items {
		if it.ID == id {
			f.items = append(f.items[:i], f.items[i+1:]...)
			return nil
		}
	}
	return nil
}

type fakeReviewRepo struct {
	items []*entity.Review
	next  int64
}

func (f *fakeReviewRepo) Create(_ context.Context, r *entity.Review) error {
	f.next++
	r.ID = f.next
	f.items = append(f.items, r)
	return nil
}
func (f *fakeReviewRepo) FindByID(_ context.Context, id int64) (*entity.Review, error) {
	for _, r := range f.items {
		if r.ID == id {
			return r, nil
		}
	}
	return nil, errors.New("review not found")
}
func (f *fakeReviewRepo) ApprovedByRestaurant(_ context.Context, _ int64, _, _ int) ([]*entity.Review, error) {
	return f.items, nil
}
func (f *fakeReviewRepo) ByCustomer(_ context.Context, _ string, _, _ int) ([]*entity.Review, error) {
	return f.items, nil
}
func (f *fakeReviewRepo) Moderate(_ context.Context, id int64, status string) error {
	for _, r := range f.items {
		if r.ID == id {
			r.Status = status
			return nil
		}
	}
	return errors.New("review not found")
}
func (f *fakeReviewRepo) Delete(_ context.Context, id int64) error {
	for i, r := range f.items {
		if r.ID == id {
			f.items = append(f.items[:i], f.items[i+1:]...)
			return nil
		}
	}
	return nil
}
func (f *fakeReviewRepo) DeleteFor(_ context.Context, _ repository.CustomerPrincipal, id int64) error {
	return f.Delete(context.Background(), id)
}
func (f *fakeReviewRepo) FindByRestaurantID(_ context.Context, _ int64, _, _ int) ([]*entity.Review, error) {
	return f.items, nil
}

type fakeCampaignRepo struct {
	items []*entity.PromotionCampaign
	next  int64
}

func (f *fakeCampaignRepo) Create(_ context.Context, c *entity.PromotionCampaign) error {
	f.next++
	c.ID = f.next
	f.items = append(f.items, c)
	return nil
}
func (f *fakeCampaignRepo) FindByID(_ context.Context, id int64) (*entity.PromotionCampaign, error) {
	for _, c := range f.items {
		if c.ID == id {
			return c, nil
		}
	}
	return nil, errors.New("campaign not found")
}
func (f *fakeCampaignRepo) FindActive(_ context.Context, _, _ int) ([]*entity.PromotionCampaign, error) {
	return f.items, nil
}
func (f *fakeCampaignRepo) FindByRestaurantID(_ context.Context, _ int64, _, _ int) ([]*entity.PromotionCampaign, error) {
	return f.items, nil
}
func (f *fakeCampaignRepo) Update(_ context.Context, c *entity.PromotionCampaign) error {
	for i, it := range f.items {
		if it.ID == c.ID {
			f.items[i] = c
			return nil
		}
	}
	return errors.New("campaign not found")
}

// ---- Tests ----

func TestCuisineService_CreateAndAll(t *testing.T) {
	svc := NewCuisineService(&fakeCuisineRepo{})
	got, err := svc.Create(context.Background(), &CreateCuisineRequest{Name: "Italian"})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if got.Name != "Italian" || got.ID == 0 {
		t.Fatalf("unexpected cuisine: %+v", got)
	}
	all, err := svc.All(context.Background())
	if err != nil || len(all) != 1 {
		t.Fatalf("All: %v len=%d", err, len(all))
	}
}

func TestCuisineService_CreateValidation(t *testing.T) {
	svc := NewCuisineService(&fakeCuisineRepo{})
	if _, err := svc.Create(context.Background(), &CreateCuisineRequest{Name: ""}); err == nil {
		t.Fatal("expected error for empty name")
	}
}

func TestMenuItemService_CreateValidation(t *testing.T) {
	svc := NewMenuItemService(&fakeMenuItemRepo{})
	if _, err := svc.Create(context.Background(), &CreateMenuItemRequest{RestaurantID: 0, Name: "X", Price: 10}); err == nil {
		t.Fatal("expected error for missing restaurant")
	}
	if _, err := svc.Create(context.Background(), &CreateMenuItemRequest{RestaurantID: 1, Name: "", Price: 10}); err == nil {
		t.Fatal("expected error for empty name")
	}
	if _, err := svc.Create(context.Background(), &CreateMenuItemRequest{RestaurantID: 1, Name: "X", Price: 0}); err == nil {
		t.Fatal("expected error for non-positive price")
	}
}

func TestMenuItemService_CreateAndUpdate(t *testing.T) {
	repo := &fakeMenuItemRepo{}
	svc := NewMenuItemService(repo)
	item, err := svc.Create(context.Background(), &CreateMenuItemRequest{RestaurantID: 1, Name: "Dosa", Price: 50})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	upd, err := svc.Update(context.Background(), item.ID, &UpdateMenuItemRequest{Name: "Masala Dosa", Price: 60})
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	if upd.Name != "Masala Dosa" || upd.Price != 60 {
		t.Fatalf("unexpected update: %+v", upd)
	}
}

func TestReviewService_SubmitValidation(t *testing.T) {
	svc := NewReviewService(&fakeReviewRepo{})
	if _, err := svc.Submit(context.Background(), &CreateReviewRequest{RestaurantID: 0, CustomerID: "c1", Rating: 5}); err == nil {
		t.Fatal("expected error for missing restaurant")
	}
	if _, err := svc.Submit(context.Background(), &CreateReviewRequest{RestaurantID: 1, CustomerID: "", Rating: 5}); err == nil {
		t.Fatal("expected error for missing customer")
	}
	if _, err := svc.Submit(context.Background(), &CreateReviewRequest{RestaurantID: 1, CustomerID: "c1", Rating: 6}); err == nil {
		t.Fatal("expected error for invalid rating")
	}
}

func TestReviewService_SubmitAndModerate(t *testing.T) {
	repo := &fakeReviewRepo{}
	svc := NewReviewService(repo)
	r, err := svc.Submit(context.Background(), &CreateReviewRequest{RestaurantID: 1, CustomerID: "c1", Rating: 5, Comment: "great"})
	if err != nil {
		t.Fatalf("Submit: %v", err)
	}
	if r.Status != entity.ReviewStatusPending {
		t.Fatalf("expected pending, got %s", r.Status)
	}
	if err := svc.Moderate(context.Background(), r.ID, entity.ReviewStatusApproved); err != nil {
		t.Fatalf("Moderate: %v", err)
	}
	if err := svc.Moderate(context.Background(), r.ID, "bogus"); err == nil {
		t.Fatal("expected error for invalid status")
	}
}

func TestPromotionCampaignService_CreateValidation(t *testing.T) {
	svc := NewPromotionCampaignService(&fakeCampaignRepo{})
	if _, err := svc.Create(context.Background(), &CreatePromotionCampaignRequest{Name: ""}); err == nil {
		t.Fatal("expected error for empty name")
	}
}
func (f *fakeReviewRepo) ListForModeration(_ context.Context, _, _ int) ([]*entity.Review, error) {
	var result []*entity.Review
	for _, r := range f.items {
		if r.Status == "PENDING" {
			result = append(result, r)
		}
	}
	return result, nil
}
