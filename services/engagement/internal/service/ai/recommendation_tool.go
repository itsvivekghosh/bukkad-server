package ai

import (
	"context"
	"fmt"
	"strings"
)

// RecommendationTool provides personalized recommendations based on user history and preferences
type RecommendationTool struct{}

// NewRecommendationTool creates a new recommendation tool
func NewRecommendationTool() *RecommendationTool {
	return &RecommendationTool{}
}

// UserPreferences represents user preferences
type UserPreferences struct {
	Cuisine              string   `json:"cuisine"`
	Dietary              string   `json:"dietary"`
	PriceRange           string   `json:"price_range"`
	FavoriteIngredients  []string `json:"favorite_ingredients"`
	FavoriteCategories   []string `json:"favorite_categories"`
	MinPrice             float64  `json:"min_price"`
	MaxPrice             float64  `json:"max_price"`
}

// RecommendItems recommends items based on user preferences and history
func (t *RecommendationTool) RecommendItems(ctx context.Context, userID string, limit int, prefs UserPreferences, filters map[string]string) ([]Recommendation, error) {
	// Build query from preferences
	_ = buildPreferenceQuery(prefs)

	// In production, this would use embeddings and vector search
	// For now, return mock recommendations based on preferences
	recommendations := generateMockRecommendations(prefs, limit)

	// Apply filters
	filtered := filterRecommendations(recommendations, filters)

	if len(filtered) > limit {
		filtered = filtered[:limit]
	}

	return filtered, nil
}

// Recommendation represents a recommended item
type Recommendation struct {
	ItemID      string  `json:"item_id"`
	Name        string  `json:"name"`
	Score       float64 `json:"score"`
	Reason      string  `json:"reason"`
	Category    string  `json:"category,omitempty"`
	Price       float64 `json:"price,omitempty"`
	ImageURL    string  `json:"image_url,omitempty"`
}

// generateMockRecommendations generates mock recommendations based on preferences
func generateMockRecommendations(prefs UserPreferences, limit int) []Recommendation {
	// Mock data - in production, this would come from vector search
	mockItems := []Recommendation{
		{ItemID: "1", Name: "Margherita Pizza", Score: 0.95, Reason: "Matches your Italian cuisine preference", Category: "Italian", Price: 18.99, ImageURL: "/images/pizza.jpg"},
		{ItemID: "2", Name: "Caesar Salad", Score: 0.90, Reason: "Matches your healthy dietary preference", Category: "Salads", Price: 12.99, ImageURL: "/images/salad.jpg"},
		{ItemID: "3", Name: "Chicken Tikka Masala", Score: 0.88, Reason: "Matches your spicy food preference", Category: "Indian", Price: 22.99, ImageURL: "/images/tikka.jpg"},
		{ItemID: "4", Name: "Vegan Burger", Score: 0.85, Reason: "Matches your vegan dietary preference", Category: "Vegan", Price: 16.99, ImageURL: "/images/vegan_burger.jpg"},
		{ItemID: "5", Name: "Sushi Platter", Score: 0.82, Reason: "Matches your Japanese cuisine preference", Category: "Japanese", Price: 28.99, ImageURL: "/images/sushi.jpg"},
		{ItemID: "6", Name: "Pad Thai", Score: 0.80, Reason: "Matches your Thai cuisine preference", Category: "Thai", Price: 17.99, ImageURL: "/images/pad_thai.jpg"},
	}

	// Filter by preferences
	var recs []Recommendation
	for _, item := range mockItems {
		if prefs.Cuisine != "" && !strings.Contains(strings.ToLower(item.Category), strings.ToLower(prefs.Cuisine)) {
			continue
		}
		if prefs.PriceRange != "" && !priceInRange(item.Price, prefs.PriceRange) {
			continue
		}
		recs = append(recs, item)
	}

	// Sort by score
	sortRecommendations(recs)

	if len(recs) > limit {
		recs = recs[:limit]
	}

	return recs
}

// buildPreferenceQuery builds a query text from user preferences
func buildPreferenceQuery(prefs UserPreferences) string {
	var parts []string
	if prefs.Cuisine != "" {
		parts = append(parts, "cuisine: "+prefs.Cuisine)
	}
	if prefs.Dietary != "" {
		parts = append(parts, "dietary: "+prefs.Dietary)
	}
	if prefs.PriceRange != "" {
		parts = append(parts, "price: "+prefs.PriceRange)
	}
	for _, ing := range prefs.FavoriteIngredients {
		parts = append(parts, "ingredient: "+ing)
	}
	for _, cat := range prefs.FavoriteCategories {
		parts = append(parts, "category: "+cat)
	}
	return strings.Join(parts, " ")
}

func priceInRange(price float64, rangeStr string) bool {
	// Parse price range like "10-20" or "20+"
	parts := strings.Split(rangeStr, "-")
	if len(parts) == 2 {
		min := parseFloat(parts[0])
		max := parseFloat(parts[1])
		return price >= min && price <= max
	}
	if strings.HasSuffix(rangeStr, "+") {
		min := parseFloat(strings.TrimSuffix(rangeStr, "+"))
		return price >= min
	}
	return true
}

func parseFloat(s string) float64 {
	var f float64
	fmt.Sscanf(s, "%f", &f)
	return f
}

func filterRecommendations(recs []Recommendation, filters map[string]string) []Recommendation {
	var filtered []Recommendation
	for _, r := range recs {
		if cat, ok := filters["category"]; ok && r.Category != cat {
			continue
		}
		if maxPrice, ok := filters["max_price"]; ok {
			if max := parseFloat(maxPrice); r.Price > max {
				continue
			}
		}
		filtered = append(filtered, r)
	}
	return filtered
}

func sortRecommendations(recs []Recommendation) {
	for i := 0; i < len(recs)-1; i++ {
		for j := i + 1; j < len(recs); j++ {
			if recs[i].Score < recs[j].Score {
				recs[i], recs[j] = recs[j], recs[i]
			}
		}
	}
}
