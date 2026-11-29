package handler

import (
	"strconv"

	"github.com/gofiber/fiber/v2"

	"com.bhukkad/catalog/internal/service"
)

// SearchHandler exposes search, autocomplete, and personalization endpoints.
type SearchHandler struct {
	search          *service.SearchService
	personalization *service.PersonalizationService
}

// NewSearchHandler creates a new SearchHandler.
func NewSearchHandler(search *service.SearchService, personalization *service.PersonalizationService) *SearchHandler {
	return &SearchHandler{search: search, personalization: personalization}
}

// Search handles GET /api/v1/search.
func (h *SearchHandler) Search(c *fiber.Ctx) error {
	offset, _ := strconv.Atoi(c.Query("offset", "0"))
	limit, _ := strconv.Atoi(c.Query("limit", "20"))
	req := service.SearchRequest{
		Keyword: c.Query("keyword", c.Query("q", "")),
		Offset:  offset,
		Limit:   limit,
	}
	if v := c.Query("cuisine_id"); v != "" {
		if id, err := strconv.ParseInt(v, 10, 64); err == nil {
			req.CuisineID = &id
		}
	}
	resp, err := h.search.Search(c.Context(), req)
	if err != nil {
		return writeError(c, 400, "SEARCH_FAILED", err.Error())
	}
	return c.JSON(fiber.Map{"success": true, "data": resp})
}

// Autocomplete handles GET /api/v1/search/autocomplete.
func (h *SearchHandler) Autocomplete(c *fiber.Ctx) error {
	resp, err := h.search.Autocomplete(c.Context(), service.AutocompleteRequest{Keyword: c.Query("q", c.Query("query", ""))})
	if err != nil {
		return writeError(c, 400, "AUTOCOMPLETE_FAILED", err.Error())
	}
	return c.JSON(fiber.Map{"success": true, "data": resp})
}

// Recommend handles GET /api/v1/recommendations/for-you.
func (h *SearchHandler) Recommend(c *fiber.Ctx) error {
	customerID, _ := strconv.ParseInt(c.Query("customer_id", "0"), 10, 64)
	limit, _ := strconv.Atoi(c.Query("limit", "10"))
	req := service.RecommendRequest{CustomerID: customerID, Limit: limit}
	if v := c.Query("cuisine_id"); v != "" {
		if id, err := strconv.ParseInt(v, 10, 64); err == nil {
			req.CuisineID = &id
		}
	}
	recs, err := h.personalization.Recommend(c.Context(), req)
	if err != nil {
		return writeError(c, 400, "RECOMMEND_FAILED", err.Error())
	}
	return c.JSON(fiber.Map{"success": true, "data": recs})
}

// Trending handles GET /api/v1/recommendations/trending.
func (h *SearchHandler) Trending(c *fiber.Ctx) error {
	limit, _ := strconv.Atoi(c.Query("limit", "10"))
	resp, err := h.personalization.Trending(c.Context(), service.TrendingRequest{Limit: limit})
	if err != nil {
		return writeError(c, 400, "TRENDING_FAILED", err.Error())
	}
	return c.JSON(fiber.Map{"success": true, "data": resp})
}

// SurpriseMe handles GET /api/v1/surprise-me.
func (h *SearchHandler) SurpriseMe(c *fiber.Ctx) error {
	customerID, _ := strconv.ParseInt(c.Query("customer_id", "0"), 10, 64)
	limit, _ := strconv.Atoi(c.Query("limit", "5"))
	req := service.RecommendRequest{CustomerID: customerID, Limit: limit}
	recs, err := h.personalization.Recommend(c.Context(), req)
	if err != nil {
		return writeError(c, 400, "SURPRISE_FAILED", err.Error())
	}
	return c.JSON(fiber.Map{"success": true, "data": recs})
}

// SearchRestaurants handles GET /api/v1/search/restaurants.
func (h *SearchHandler) SearchRestaurants(c *fiber.Ctx) error {
	query := c.Query("q", c.Query("query", ""))
	offset := c.QueryInt("offset", 0)
	limit := c.QueryInt("limit", 20)

	restaurants, err := h.search.SearchRestaurants(c.Context(), query, offset, limit)
	if err != nil {
		return writeError(c, 400, "SEARCH_FAILED", err.Error())
	}
	return c.JSON(fiber.Map{"success": true, "data": restaurants})
}

// SearchMenuItems handles GET /api/v1/search/menu-items.
func (h *SearchHandler) SearchMenuItems(c *fiber.Ctx) error {
	query := c.Query("q", c.Query("query", ""))
	restaurantID, _ := strconv.ParseInt(c.Query("restaurant_id", "0"), 10, 64)
	offset := c.QueryInt("offset", 0)
	limit := c.QueryInt("limit", 20)

	items, err := h.search.SearchMenuItems(c.Context(), query, restaurantID, offset, limit)
	if err != nil {
		return writeError(c, 400, "SEARCH_FAILED", err.Error())
	}
	return c.JSON(fiber.Map{"success": true, "data": items})
}

// Suggest handles GET /api/v1/search/suggest.
func (h *SearchHandler) Suggest(c *fiber.Ctx) error {
	query := c.Query("q", c.Query("query", ""))
	if query == "" {
		return c.JSON(fiber.Map{"success": true, "data": []string{}})
	}

	suggestions, err := h.search.Suggest(c.Context(), query, 10)
	if err != nil {
		return writeError(c, 400, "SUGGEST_FAILED", err.Error())
	}
	return c.JSON(fiber.Map{"success": true, "data": suggestions})
}