package ai

import (
	"context"
	"math"
	"time"
)

type MenuOptimizer struct{}

func NewMenuOptimizer() *MenuOptimizer {
	return &MenuOptimizer{}
}

type MenuOptimization struct {
	RestaurantID     string             `json:"restaurant_id"`
	Period           time.Duration      `json:"period"`
	TotalRevenue     float64            `json:"total_revenue"`
	TotalOrders      int                `json:"total_orders"`
	Recommendations  []MenuRecommendation `json:"recommendations"`
	GeneratedAt      time.Time          `json:"generated_at"`
}

type MenuRecommendation struct {
	ItemID       string  `json:"item_id"`
	ItemName     string  `json:"item_name"`
	CurrentPrice float64 `json:"current_price"`
	Action       string  `json:"action"` // promote, discount, remove, reprice, bundle
	NewPrice     float64 `json:"new_price,omitempty"`
	Reason       string  `json:"reason"`
	Impact       float64 `json:"impact"`
	Confidence   float64 `json:"confidence"`
}

type ItemSuggestion struct {
	Name            string  `json:"name"`
	Description     string  `json:"description"`
	Category        string  `json:"category"`
	EstimatedPrice  float64 `json:"estimated_price"`
	Confidence      float64 `json:"confidence"`
	Reason          string  `json:"reason"`
}

type MenuItem struct {
	ID       string  `json:"id"`
	Name     string  `json:"name"`
	Price    float64 `json:"price"`
	Margin   float64 `json:"margin"`
	Category string  `json:"category"`
}

type SalesData struct {
	Orders   int     `json:"orders"`
	Revenue  float64 `json:"revenue"`
	Margin   float64 `json:"margin"`
}

type CustomerPreferences struct {
	FavoriteCategories []string  `json:"favorite_categories"`
	MinPrice           float64   `json:"min_price"`
	MaxPrice           float64   `json:"max_price"`
}

type TrendingItem struct {
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Category    string  `json:"category"`
	Price       float64 `json:"price"`
	TrendScore  float64 `json:"trend_score"`
}

func (o *MenuOptimizer) OptimizeMenu(ctx context.Context, restaurantID string, period time.Duration) (*MenuOptimization, error) {
	// Mock data for demonstration
	items := []MenuItem{
		{ID: "1", Name: "Margherita Pizza", Price: 18.99, Margin: 0.45, Category: "Pizza"},
		{ID: "2", Name: "Caesar Salad", Price: 12.99, Margin: 0.35, Category: "Salads"},
		{ID: "3", Name: "Chicken Wings", Price: 14.99, Margin: 0.25, Category: "Appetizers"},
		{ID: "4", Name: "Cheesecake", Price: 8.99, Margin: 0.15, Category: "Desserts"},
	}

	salesData := map[string]SalesData{
		"1": {Orders: 150, Revenue: 2848.50, Margin: 0.45},
		"2": {Orders: 80, Revenue: 1039.20, Margin: 0.35},
		"3": {Orders: 200, Revenue: 2998.00, Margin: 0.25},
		"4": {Orders: 5, Revenue: 44.95, Margin: 0.15},
	}

	var recommendations []MenuRecommendation
	for _, item := range items {
		rec := o.analyzeItem(item, salesData[item.ID])
		if rec.Action != "keep" {
			recommendations = append(recommendations, rec)
		}
	}

	sortRecommendationsByImpact(recommendations)

	return &MenuOptimization{
		RestaurantID:     restaurantID,
		Period:           time.Hour * 24 * 30,
		TotalRevenue:     6930.65,
		TotalOrders:      435,
		Recommendations:  recommendations,
		GeneratedAt:      time.Now(),
	}, nil
}

func (o *MenuOptimizer) SuggestNewItems(ctx context.Context, restaurantID string, limit int) ([]ItemSuggestion, error) {
	suggestions := []ItemSuggestion{
		{Name: "Vegan Pizza", Description: "Plant-based cheese with seasonal vegetables", Category: "Pizza", EstimatedPrice: 19.99, Confidence: 0.85, Reason: "Growing vegan demand, trending in area"},
		{Name: "Korean Fried Chicken", Description: "Crispy double-fried with gochujang glaze", Category: "Appetizers", EstimatedPrice: 15.99, Confidence: 0.78, Reason: "Korean food trending, high margin"},
		{Name: "Acai Bowl", Description: "Organic acai with granola and fresh fruits", Category: "Healthy", EstimatedPrice: 13.99, Confidence: 0.72, Reason: "Health trend, high margin"},
	}

	sortSuggestionsByConfidence(suggestions)

	if len(suggestions) > limit {
		suggestions = suggestions[:limit]
	}

	return suggestions, nil
}

func (o *MenuOptimizer) analyzeItem(item MenuItem, sales SalesData) MenuRecommendation {
	rec := MenuRecommendation{
		ItemID:       item.ID,
		ItemName:     item.Name,
		CurrentPrice: item.Price,
		Action:       "keep",
		Confidence:   0.5,
	}

	if sales.Orders < 10 && item.Margin > 0.4 {
		rec.Action = "promote"
		rec.Reason = "High margin but low visibility"
		rec.Impact = item.Price * 0.3 * float64(10-sales.Orders)
		rec.Confidence = 0.7
	}

	if sales.Orders > 100 && item.Margin < 0.2 {
		rec.Action = "reprice"
		rec.NewPrice = item.Price * 1.15
		rec.Reason = "High volume but low margin"
		rec.Impact = (rec.NewPrice - item.Price) * float64(sales.Orders)
		rec.Confidence = 0.8
	}

	if sales.Orders < 5 && item.Margin < 0.25 {
		rec.Action = "discount"
		rec.NewPrice = item.Price * 0.85
		rec.Reason = "Low volume and low margin"
		rec.Impact = (item.Price - rec.NewPrice) * float64(sales.Orders)
		rec.Confidence = 0.6
	}

	if sales.Orders > 50 && item.Margin > 0.35 {
		rec.Action = "bundle"
		rec.Reason = "High performer, good for bundles"
		rec.Impact = item.Price * 0.1 * float64(sales.Orders)
		rec.Confidence = 0.75
	}

	return rec
}

func calculateSuggestionScore(trend TrendingItem, prefs CustomerPreferences) float64 {
	score := 0.5
	for _, cat := range prefs.FavoriteCategories {
		if cat == trend.Category {
			score += 0.2
			break
		}
	}
	if trend.Price >= prefs.MinPrice && trend.Price <= prefs.MaxPrice {
		score += 0.15
	}
	score += trend.TrendScore * 0.3
	return math.Min(score, 1.0)
}

func sortRecommendationsByImpact(recs []MenuRecommendation) {
	for i := 0; i < len(recs)-1; i++ {
		for j := i + 1; j < len(recs); j++ {
			if recs[i].Impact < recs[j].Impact {
				recs[i], recs[j] = recs[j], recs[i]
			}
		}
	}
}

func sortSuggestionsByConfidence(recs []ItemSuggestion) {
	for i := 0; i < len(recs)-1; i++ {
		for j := i + 1; j < len(recs); j++ {
			if recs[i].Confidence < recs[j].Confidence {
				recs[i], recs[j] = recs[j], recs[i]
			}
		}
	}
}
