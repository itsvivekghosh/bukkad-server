package service

import "sort"

// TrendingDishService computes trending dishes from order counts.
type TrendingDishService struct{}

// NewTrendingDishService creates a trending service.
func NewTrendingDishService() *TrendingDishService { return &TrendingDishService{} }

// DishStat is a dish with an order count.
type DishStat struct {
	MenuItemID int64
	Name       string
	OrderCount int
}

// Trending returns the top-N dishes by order count.
func (s *TrendingDishService) Trending(stats []DishStat, limit int) []DishStat {
	out := make([]DishStat, len(stats))
	copy(out, stats)
	sort.SliceStable(out, func(i, j int) bool { return out[i].OrderCount > out[j].OrderCount })
	if limit > 0 && len(out) > limit {
		out = out[:limit]
	}
	return out
}