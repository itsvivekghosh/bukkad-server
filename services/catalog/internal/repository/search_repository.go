package repository

import (
	"context"
	"strings"

	"github.com/bhukkad/catalog/internal/infrastructure/database"
	"github.com/bhukkad/catalog/internal/model"
	"github.com/shopspring/decimal"
)

// SearchRepository handles unified search across restaurants and menu items
type SearchRepository struct {
	db *database.Pool
}

func NewSearchRepository(db *database.Pool) *SearchRepository {
	return &SearchRepository{db: db}
}

// escapeLike escapes LIKE metacharacters (%, _, \) to prevent pattern injection.
func escapeLike(raw string) string {
	raw = strings.ReplaceAll(raw, "\\", "\\\\")
	raw = strings.ReplaceAll(raw, "%", "\\%")
	raw = strings.ReplaceAll(raw, "_", "\\_")
	return strings.ToLower(raw)
}

func (r *SearchRepository) UnifiedSearch(ctx context.Context, keyword string, limit int) (*model.UnifiedSearchResponse, error) {
	if keyword == "" {
		return &model.UnifiedSearchResponse{
			Restaurants:     []*model.RestaurantSearchResult{},
			MenuItems:       []*model.MenuItemSearchResult{},
			RestaurantCount: 0,
			MenuItemCount:   0,
		}, nil
	}

	if limit <= 0 {
		limit = 50
	}

	searchTerm := escapeLike(keyword)
	likePattern := "%" + searchTerm + "%"

	// Search restaurants
	restaurantQuery := `
		SELECT id, name, COALESCE(description, '') AS description, COALESCE(image_url, '') AS image_url, is_open, is_active, rating, review_count, cuisines, 0.0 as distance_km
		FROM restaurants
		WHERE is_active = true AND (search_vector @@ plainto_tsquery('english'::regconfig, $1::text) OR name ILIKE $2 OR cuisines @> $3)
		LIMIT $4
	`

	rows, err := r.db.GetPool().Query(ctx, restaurantQuery, keyword, likePattern, []string{strings.ToLower(keyword)}, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var restaurants []*model.RestaurantSearchResult
	for rows.Next() {
		var rst model.RestaurantSearchResult
		var cuisines []string
		err := rows.Scan(
			&rst.ID, &rst.Name, &rst.Description, &rst.ImageURL, &rst.IsOpen, &rst.IsActive,
			&rst.AverageRating, &rst.TotalReviews, &cuisines, &rst.DistanceKm,
		)
		if err != nil {
			return nil, err
		}
		if len(cuisines) > 0 {
			rst.CuisineSummary = strings.Join(cuisines, ", ")
		}
		restaurants = append(restaurants, &rst)
	}

	// Search menu items
	menuQuery := `
		SELECT mi.id, mi.name, COALESCE(mi.description, '') AS description, mi.price, mi.original_price, COALESCE(mi.image_url, '') AS image_url,
		       mi.is_available, mi.is_veg, 0 as preparation_time, false as bestseller,
		       r.name as restaurant_name, 0.0 as restaurant_distance_km,
		       c.name as category_name
		FROM menu_items mi
		JOIN restaurants r ON mi.restaurant_id = r.id
		LEFT JOIN menu_categories c ON mi.category_id = c.id
		WHERE mi.is_active = true AND r.is_active = true AND (mi.search_vector @@ plainto_tsquery('english'::regconfig, $1::text) OR mi.name ILIKE $2)
		LIMIT $3
	`

	rows, err = r.db.GetPool().Query(ctx, menuQuery, keyword, likePattern, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var menuItems []*model.MenuItemSearchResult
	for rows.Next() {
		var mit model.MenuItemSearchResult
		var originalPrice *decimal.Decimal
		err := rows.Scan(
			&mit.ID, &mit.Name, &mit.Description, &mit.Price, &originalPrice, &mit.ImageURL,
			&mit.Available, &mit.IsVeg, &mit.PreparationTime, &mit.Bestseller,
			&mit.RestaurantName, &mit.RestaurantDistanceKm, &mit.CategoryName,
		)
		if err != nil {
			return nil, err
		}
		mit.OriginalPrice = originalPrice
		mit.FoodType = "VEG"
		if !mit.IsVeg {
			mit.FoodType = "NON_VEG"
		}
		menuItems = append(menuItems, &mit)
	}

	return &model.UnifiedSearchResponse{
		Restaurants:     restaurants,
		MenuItems:       menuItems,
		RestaurantCount: len(restaurants),
		MenuItemCount:   len(menuItems),
	}, nil
}

func (r *SearchRepository) Suggest(ctx context.Context, prefix string, limit int) ([]model.SearchSuggestion, error) {
	if prefix == "" {
		return []model.SearchSuggestion{}, nil
	}
	if limit <= 0 {
		limit = 8
	}
	if limit > 50 {
		limit = 50
	}

	searchTerm := escapeLike(prefix)
	likePattern := searchTerm + "%"

	var suggestions []model.SearchSuggestion

	// Restaurant name prefix search
	restaurantQuery := `SELECT name FROM restaurants WHERE is_active = true AND name ILIKE $1 ORDER BY rating DESC LIMIT $2`
	rows, err := r.db.GetPool().Query(ctx, restaurantQuery, likePattern, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, err
		}
		suggestions = append(suggestions, model.SearchSuggestion{Text: name, Type: "RESTAURANT"})
		if len(suggestions) >= limit {
			return suggestions, nil
		}
	}

	// Menu item name prefix search for remaining slots
	remaining := limit - len(suggestions)
	if remaining > 0 {
		menuQuery := `SELECT name FROM menu_items WHERE is_active = true AND name ILIKE $1 ORDER BY sort_order LIMIT $2`
		rows, err = r.db.GetPool().Query(ctx, menuQuery, likePattern, remaining)
		if err != nil {
			return nil, err
		}
		defer rows.Close()

		for rows.Next() {
			var name string
			if err := rows.Scan(&name); err != nil {
				return nil, err
			}
			suggestions = append(suggestions, model.SearchSuggestion{Text: name, Type: "MENU_ITEM"})
		}
	}

	return suggestions, nil
}
