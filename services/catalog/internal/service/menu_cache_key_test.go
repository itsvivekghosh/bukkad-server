package service

import (
	"testing"

	"github.com/bhukkad/catalog/internal/model"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

func TestMenuCacheKeyIncludesAllFilters(t *testing.T) {
	rid := uuid.New()
	base := model.MenuItemSearchFilter{Page: 1, PageSize: 50, SortBy: "sort_order", SortOrder: "asc"}
	veg := true
	variants := []model.MenuItemSearchFilter{
		{Page: 1, PageSize: 50, SortBy: "sort_order", SortOrder: "asc", Query: "pizza"},
		{Page: 1, PageSize: 50, SortBy: "sort_order", SortOrder: "asc", CategoryID: uuid.New()},
		{Page: 1, PageSize: 50, SortBy: "sort_order", SortOrder: "asc", IsVeg: &veg},
		{Page: 1, PageSize: 50, SortBy: "sort_order", SortOrder: "asc", MinPrice: decimal.NewFromInt(100)},
		{Page: 1, PageSize: 50, SortBy: "sort_order", SortOrder: "asc", Tags: []string{"spicy"}},
	}
	baseKey := menuCacheKey(rid, base)
	for i, v := range variants {
		if menuCacheKey(rid, v) == baseKey {
			t.Errorf("variant %d collides with base key", i)
		}
	}
	if menuCacheKey(rid, base) != baseKey {
		t.Error("base key not deterministic")
	}
}
