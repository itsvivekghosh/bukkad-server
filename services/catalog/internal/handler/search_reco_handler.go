package handler

import (
	"strconv"

	"github.com/gofiber/fiber/v2"

	"com.bhukkad/catalog/internal/service"
)

// SearchRecoHandler exposes ranked search and recommendation endpoints.
type SearchRecoHandler struct {
	search *service.OptimizedSearchService
	reco   *service.RecommendationQueryService
}

// NewSearchRecoHandler creates a handler.
func NewSearchRecoHandler(search *service.OptimizedSearchService, reco *service.RecommendationQueryService) *SearchRecoHandler {
	return &SearchRecoHandler{search: search, reco: reco}
}

// RankedSearch handles GET /api/v1/search/ranked.
func (h *SearchRecoHandler) RankedSearch(c *fiber.Ctx) error {
	limit, _ := strconv.Atoi(c.Query("limit", "10"))
	// Data source would be a repo; empty here until wired.
	results := h.search.Search(c.Query("q", c.Query("keyword", "")), nil, limit)
	return c.JSON(fiber.Map{"success": true, "data": results})
}

// Reorder handles GET /api/v1/recommendations/reorder.
func (h *SearchRecoHandler) Reorder(c *fiber.Ctx) error {
	limit, _ := strconv.Atoi(c.Query("limit", "10"))
	ids := h.reco.ReorderCandidates(nil, limit)
	return c.JSON(fiber.Map{"success": true, "data": ids})
}

// CollaborativeRecommend handles GET /api/v1/recommendations/collaborative.
func (h *SearchRecoHandler) CollaborativeRecommend(c *fiber.Ctx) error {
	limit, _ := strconv.Atoi(c.Query("limit", "10"))
	// In a real implementation, this would use collaborative filtering
	results := h.reco.Recommend(nil, nil, limit)
	return c.JSON(fiber.Map{"success": true, "data": results})
}

// TimeAwareRecommend handles GET /api/v1/recommendations/time-aware.
func (h *SearchRecoHandler) TimeAwareRecommend(c *fiber.Ctx) error {
	limit, _ := strconv.Atoi(c.Query("limit", "10"))
	// In a real implementation, this would use time-aware recommendation
	results := h.reco.Recommend(nil, nil, limit)
	return c.JSON(fiber.Map{"success": true, "data": results})
}

// FeedRankRecommend handles GET /api/v1/recommendations/feed-rank.
func (h *SearchRecoHandler) FeedRankRecommend(c *fiber.Ctx) error {
	limit, _ := strconv.Atoi(c.Query("limit", "10"))
	// In a real implementation, this would use feed ranking
	results := h.reco.Recommend(nil, nil, limit)
	return c.JSON(fiber.Map{"success": true, "data": results})
}

// ReorderMyRecommendations handles GET /api/v1/customers/me/recommendations/reorder.
func (h *SearchRecoHandler) ReorderMyRecommendations(c *fiber.Ctx) error {
	limit, _ := strconv.Atoi(c.Query("limit", "10"))
	ids := h.reco.ReorderCandidates(nil, limit)
	return c.JSON(fiber.Map{"success": true, "data": ids})
}

// ForYouRecommend handles GET /api/v1/customers/me/recommendations/for-you.
func (h *SearchRecoHandler) ForYouRecommend(c *fiber.Ctx) error {
	limit, _ := strconv.Atoi(c.Query("limit", "10"))
	// In a real implementation, this would use personalized recommendation
	results := h.reco.Recommend(nil, nil, limit)
	return c.JSON(fiber.Map{"success": true, "data": results})
}

// TimeAwareRecommendForMe handles GET /api/v1/customers/me/recommendations/time-aware.
func (h *SearchRecoHandler) TimeAwareRecommendForMe(c *fiber.Ctx) error {
	limit, _ := strconv.Atoi(c.Query("limit", "10"))
	// In a real implementation, this would use time-aware recommendation
	results := h.reco.Recommend(nil, nil, limit)
	return c.JSON(fiber.Map{"success": true, "data": results})
}

// FeedRankRecommendForMe handles GET /api/v1/customers/me/recommendations/feed-rank.
func (h *SearchRecoHandler) FeedRankRecommendForMe(c *fiber.Ctx) error {
	limit, _ := strconv.Atoi(c.Query("limit", "10"))
	// In a real implementation, this would use feed ranking
	results := h.reco.Recommend(nil, nil, limit)
	return c.JSON(fiber.Map{"success": true, "data": results})
}