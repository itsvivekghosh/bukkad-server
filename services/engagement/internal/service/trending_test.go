package service

import "testing"

func TestTrendingDish(t *testing.T) {
	s := NewTrendingDishService()
	stats := []DishStat{
		{MenuItemID: 1, Name: "A", OrderCount: 5},
		{MenuItemID: 2, Name: "B", OrderCount: 20},
		{MenuItemID: 3, Name: "C", OrderCount: 10},
	}
	top := s.Trending(stats, 2)
	if len(top) != 2 || top[0].MenuItemID != 2 || top[1].MenuItemID != 3 {
		t.Fatalf("unexpected trending: %+v", top)
	}
}