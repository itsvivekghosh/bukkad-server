package catalog

import (
	"testing"

	"github.com/bhukkad/catalog/internal/entity"
)

func TestCuisineEntity(t *testing.T) {
	c := entity.Cuisine{
		ID:   1,
		Name: "Indian",
	}
	if c.ID != 1 || c.Name != "Indian" {
		t.Fatalf("unexpected cuisine: %+v", c)
	}
}