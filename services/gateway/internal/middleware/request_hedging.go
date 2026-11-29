package middleware

import (
	"crypto/rand"
	"encoding/binary"
	"fmt"
	"io"
	"math"
	"net/http"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/valyala/fasthttp"
)

// EdgeRequestHedgingFilter performs request hedging for idempotent GET endpoints.
type EdgeRequestHedgingFilter struct {
	secondaryURI     string
	hedgeProbability float64
	client           *http.Client
}

// NewEdgeRequestHedgingFilter creates a new EdgeRequestHedgingFilter.
func NewEdgeRequestHedgingFilter(secondaryURI string, hedgeProbability float64) *EdgeRequestHedgingFilter {
	return &EdgeRequestHedgingFilter{
		secondaryURI:     secondaryURI,
		hedgeProbability: hedgeProbability,
		client: &http.Client{
			Timeout: 8 * time.Second,
		},
	}
}

// Middleware returns the Fiber handler for request hedging.
func (f *EdgeRequestHedgingFilter) Middleware() fiber.Handler {
	return func(c *fiber.Ctx) error {
		if f.secondaryURI == "" || f.hedgeProbability <= 0.0 {
			return c.Next()
		}

		if c.Method() != fiber.MethodGet {
			return c.Next()
		}

		if !isEligiblePath(c.Path()) {
			return c.Next()
		}

		if randFloat64() >= f.hedgeProbability {
			return c.Next()
		}

		secondaryURL, err := buildSecondaryURL(f.secondaryURI, c.Request().URI())
		if err != nil {
			return c.Next()
		}

		hedgeReq, err := http.NewRequestWithContext(c.Context(), http.MethodGet, secondaryURL, nil)
		if err != nil {
			return c.Next()
		}

		c.Request().Header.VisitAll(func(key, value []byte) {
			keyStr := string(key)
			if !isHopByHopHeader(keyStr) {
				hedgeReq.Header.Add(keyStr, string(value))
			}
		})

		go func() {
			resp, err := f.client.Do(hedgeReq)
			if err != nil {
				_ = fmt.Sprintf("hedge request failed: %v", err)
				return
			}
			defer resp.Body.Close()
			io.Copy(io.Discard, resp.Body)
			_ = fmt.Sprintf("hedge request succeeded: %s", secondaryURL)
		}()

		return c.Next()
	}
}

func isEligiblePath(path string) bool {
	eligiblePrefixes := []string{
		"/api/v1/restaurants/public",
		"/api/v1/cuisines",
		"/api/v1/menu/items",
		"/api/v1/reviews",
		"/api/v1/feed",
		"/api/v1/search",
		"/api/v1/home/feed",
		"/api/v1/home/banners",
		"/api/v1/home/trending",
	}
	for _, prefix := range eligiblePrefixes {
		if strings.HasPrefix(path, prefix) {
			return true
		}
	}
	return false
}

func buildSecondaryURL(secondaryURI string, uri *fasthttp.URI) (string, error) {
	sec := strings.TrimRight(secondaryURI, "/")
	path := string(uri.Path())
	query := string(uri.QueryString())
	if query != "" {
		return sec + path + "?" + query, nil
	}
	return sec + path, nil
}

func randFloat64() float64 {
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		return 0.5
	}
	return float64(binary.BigEndian.Uint64(b)) / float64(math.MaxUint64)
}
