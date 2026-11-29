package handler

import (
	"math"
	"strconv"

	"github.com/gofiber/fiber/v2"

	"com.bhukkad/catalog/internal/service"
)

// PublicBrowseHandler exposes public browse endpoints.
type PublicBrowseHandler struct {
	restaurantService    *service.RestaurantService
	promoBannerService   *service.PromoBannerService
}

// NewPublicBrowseHandler creates a PublicBrowse handler.
func NewPublicBrowseHandler(
	restaurantService *service.RestaurantService,
	promoBannerService *service.PromoBannerService,
) *PublicBrowseHandler {
	return &PublicBrowseHandler{
		restaurantService:  restaurantService,
		promoBannerService: promoBannerService,
	}
}

// ListActive handles GET /api/v1/restaurants/public.
func (h *PublicBrowseHandler) ListActive(c *fiber.Ctx) error {
	offset, _ := strconv.Atoi(c.Query("offset", "0"))
	limit, _ := strconv.Atoi(c.Query("limit", "20"))
	restaurants, err := h.restaurantService.FindActiveAndOpen(c.Context(), offset, limit)
	if err != nil {
		return writeError(c, 400, "LIST_FAILED", err.Error())
	}
	return c.JSON(fiber.Map{"success": true, "data": restaurants})
}

// GetByID handles GET /api/v1/restaurants/public/:id.
func (h *PublicBrowseHandler) GetByID(c *fiber.Ctx) error {
	id, _ := strconv.ParseInt(c.Params("id"), 10, 64)
	r, err := h.restaurantService.GetByID(c.Context(), id)
	if err != nil {
		return writeError(c, 404, "NOT_FOUND", err.Error())
	}
	return c.JSON(fiber.Map{"success": true, "data": r})
}

// GetByCuisine handles GET /api/v1/restaurants/public/cuisines/:cuisineID.
func (h *PublicBrowseHandler) GetByCuisine(c *fiber.Ctx) error {
	cuisineID, _ := strconv.ParseInt(c.Params("cuisineID"), 10, 64)
	offset, _ := strconv.Atoi(c.Query("offset", "0"))
	limit, _ := strconv.Atoi(c.Query("limit", "20"))
	restaurants, err := h.restaurantService.ListByCuisine(c.Context(), cuisineID, offset, limit)
	if err != nil {
		return writeError(c, 400, "LIST_FAILED", err.Error())
	}
	return c.JSON(fiber.Map{"success": true, "data": restaurants})
}

// SearchPublic handles GET /api/v1/restaurants/public/search.
func (h *PublicBrowseHandler) SearchPublic(c *fiber.Ctx) error {
	query := c.Query("q", c.Query("query", ""))
	offset, _ := strconv.Atoi(c.Query("offset", "0"))
	limit, _ := strconv.Atoi(c.Query("limit", "20"))
	restaurants, err := h.restaurantService.Search(c.Context(), query, offset, limit)
	if err != nil {
		return writeError(c, 400, "SEARCH_FAILED", err.Error())
	}
	return c.JSON(fiber.Map{"success": true, "data": restaurants})
}

// GetNearby handles GET /api/v1/restaurants/public/nearby.
func (h *PublicBrowseHandler) GetNearby(c *fiber.Ctx) error {
	lat, _ := strconv.ParseFloat(c.Query("lat", "0"), 64)
	lng, _ := strconv.ParseFloat(c.Query("lng", "0"), 64)
	radius, _ := strconv.Atoi(c.Query("radius", "5000"))
	offset, _ := strconv.Atoi(c.Query("offset", "0"))
	limit, _ := strconv.Atoi(c.Query("limit", "20"))

	if lat == 0 || lng == 0 {
		return writeError(c, 400, "INVALID_REQUEST", "lat and lng query parameters required")
	}

	restaurants, err := h.restaurantService.FindActiveAndOpen(c.Context(), 0, 200)
	if err != nil {
		return writeError(c, 400, "SEARCH_FAILED", err.Error())
	}

	// Haversine distance filter + sort
	type scored struct {
		r    interface{}
		dist float64
	}
	var scoredList []scored
	for _, r := range restaurants {
		d := haversine(lat, lng, r.Latitude, r.Longitude)
		if d <= float64(radius) {
			scoredList = append(scoredList, scored{r: r, dist: d})
		}
	}
	// sort by distance
	for i := 0; i < len(scoredList); i++ {
		for j := i + 1; j < len(scoredList); j++ {
			if scoredList[j].dist < scoredList[i].dist {
				scoredList[i], scoredList[j] = scoredList[j], scoredList[i]
			}
		}
	}
	// paginate
	start := offset
	if start > len(scoredList) {
		start = len(scoredList)
	}
	end := start + limit
	if end > len(scoredList) {
		end = len(scoredList)
	}
	out := make([]interface{}, 0, end-start)
	for _, s := range scoredList[start:end] {
		out = append(out, s.r)
	}
	return c.JSON(fiber.Map{"success": true, "data": out})
}

// haversine returns the distance in meters between two lat/lng points.
func haversine(lat1, lng1, lat2, lng2 float64) float64 {
	const earthRadius = 6371000.0
	dLat := (lat2 - lat1) * math.Pi / 180
	dLng := (lng2 - lng1) * math.Pi / 180
	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(lat1*math.Pi/180)*math.Cos(lat2*math.Pi/180)*math.Sin(dLng/2)*math.Sin(dLng/2)
	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))
	return earthRadius * c
}

// Feed handles GET /api/v1/feed (home/mobile feed with active restaurants + promo banners).
func (h *PublicBrowseHandler) Feed(c *fiber.Ctx) error {
	// Get active restaurants
	restaurants, err := h.restaurantService.FindActiveAndOpen(c.Context(), 0, 20)
	if err != nil {
		return writeError(c, 500, "FEED_FAILED", err.Error())
	}

	// Get active promo banners
	banners, err := h.promoBannerService.ListActive(c.Context(), 0, 10)
	if err != nil {
		return writeError(c, 500, "FEED_FAILED", err.Error())
	}

	// Build feed response
	type FeedRestaurant struct {
		ID        int64  `json:"id"`
		Name      string `json:"name"`
		Address   string `json:"address"`
		ImageURL  string `json:"image_url"`
	}

	type FeedResponse struct {
		Restaurants []FeedRestaurant `json:"restaurants"`
		Banners     interface{}      `json:"banners"`
	}

	feedRestaurants := make([]FeedRestaurant, len(restaurants))
	for i, r := range restaurants {
		feedRestaurants[i] = FeedRestaurant{
			ID:        r.ID,
			Name:      r.Name,
			Address:   r.Address,
			ImageURL:  r.ImageURL,
		}
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data": FeedResponse{
			Restaurants: feedRestaurants,
			Banners:     banners,
		},
	})
}

// FeedBanners handles GET /api/v1/feed/banners.
func (h *PublicBrowseHandler) FeedBanners(c *fiber.Ctx) error {
	banners, err := h.promoBannerService.ListActive(c.Context(), 0, 10)
	if err != nil {
		return writeError(c, 500, "FEED_FAILED", err.Error())
	}
	return c.JSON(fiber.Map{"success": true, "data": banners})
}