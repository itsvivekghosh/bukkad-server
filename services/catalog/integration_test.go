package catalog

import (
	"context"
	"errors"
	"testing"

	"com.bhukkad/catalog/internal/entity"
	"com.bhukkad/catalog/internal/service"
)

// stubCuisineRepo is a minimal in-memory CuisineRepository.
type stubCuisineRepo struct {
	items []*entity.Cuisine
	next  int64
}

func (s *stubCuisineRepo) Create(_ context.Context, c *entity.Cuisine) error {
	s.next++
	c.ID = s.next
	s.items = append(s.items, c)
	return nil
}
func (s *stubCuisineRepo) FindByID(_ context.Context, id int64) (*entity.Cuisine, error) {
	for _, c := range s.items {
		if c.ID == id {
			return c, nil
		}
	}
	return nil, errors.New("not found")
}
func (s *stubCuisineRepo) List(_ context.Context, _, _ int) ([]*entity.Cuisine, error) {
	return s.items, nil
}
func (s *stubCuisineRepo) All(_ context.Context) ([]*entity.Cuisine, error) {
	return s.items, nil
}

// TestCatalogCuisineFlow exercises the current CuisineService end-to-end.
func TestCatalogCuisineFlow(t *testing.T) {
	svc := service.NewCuisineService(&stubCuisineRepo{})
	created, err := svc.Create(context.Background(), &service.CreateCuisineRequest{Name: "Indian"})
	if err != nil {
		t.Fatalf("create cuisine: %v", err)
	}
	if created.ID == 0 || created.Name != "Indian" {
		t.Fatalf("unexpected created cuisine: %+v", created)
	}
	all, err := svc.All(context.Background())
	if err != nil {
		t.Fatalf("list cuisines: %v", err)
	}
	if len(all) != 1 {
		t.Fatalf("expected 1 cuisine, got %d", len(all))
	}
}

// TestCatalogCuisineValidation verifies validation rejects empty names.
func TestCatalogCuisineValidation(t *testing.T) {
	svc := service.NewCuisineService(&stubCuisineRepo{})
	if _, err := svc.Create(context.Background(), &service.CreateCuisineRequest{Name: ""}); err == nil {
		t.Fatal("expected validation error for empty cuisine name")
	}
}