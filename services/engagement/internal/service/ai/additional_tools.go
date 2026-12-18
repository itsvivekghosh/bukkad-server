package ai

import (
	"context"
	"errors"
	"fmt"

	"github.com/bhukkad/engagement/internal/repository"
)

// paramString extracts a required string parameter.
func paramString(params map[string]interface{}, key string) (string, error) {
	v, ok := params[key].(string)
	if !ok || v == "" {
		return "", fmt.Errorf("%s is required", key)
	}
	return v, nil
}

// paramFloat extracts an optional float parameter (0 when absent/invalid type falls back to def).
func paramFloat(params map[string]interface{}, key string, def float64) float64 {
	switch v := params[key].(type) {
	case float64:
		return v
	case int:
		return float64(v)
	case int64:
		return float64(v)
	default:
		return def
	}
}

// MenuLookupTool looks up a menu item by ID or searches the menu by query
// via the catalog service.
type MenuLookupTool struct {
	catalog interface {
		GetMenuItem(ctx context.Context, menuItemID string) (interface{}, error)
		SearchMenuItems(ctx context.Context, query string, limit int) (interface{}, error)
	}
}

func NewMenuLookupTool(catalog interface {
	GetMenuItem(ctx context.Context, menuItemID string) (interface{}, error)
	SearchMenuItems(ctx context.Context, query string, limit int) (interface{}, error)
}) *MenuLookupTool {
	return &MenuLookupTool{catalog: catalog}
}

func (t *MenuLookupTool) Name() string { return "menu_lookup" }

func (t *MenuLookupTool) Description() string {
	return "Look up a menu item by ID or search menu items by query"
}

func (t *MenuLookupTool) Parameters() map[string]interface{} {
	return map[string]interface{}{
		"type": "object",
		"properties": map[string]interface{}{
			"menu_item_id": map[string]interface{}{
				"type":        "string",
				"description": "Menu item ID to look up (omit when searching)",
			},
			"query": map[string]interface{}{
				"type":        "string",
				"description": "Search query for menu items (used when menu_item_id is omitted)",
			},
			"limit": map[string]interface{}{
				"type":        "integer",
				"description": "Maximum number of search results (default 20)",
			},
		},
	}
}

func (t *MenuLookupTool) Execute(ctx context.Context, params map[string]interface{}) (interface{}, error) {
	if t.catalog == nil {
		return nil, errors.New("catalog service not configured")
	}
	if id, ok := params["menu_item_id"].(string); ok && id != "" {
		return t.catalog.GetMenuItem(ctx, id)
	}
	query, err := paramString(params, "query")
	if err != nil {
		return nil, errors.New("menu_item_id or query is required")
	}
	limit := int(paramFloat(params, "limit", 20))
	return t.catalog.SearchMenuItems(ctx, query, limit)
}

// RestaurantSearchTool searches restaurants via the catalog service.
type RestaurantSearchTool struct {
	catalog interface {
		SearchRestaurants(ctx context.Context, query string) (interface{}, error)
	}
}

func NewRestaurantSearchTool(catalog interface {
	SearchRestaurants(ctx context.Context, query string) (interface{}, error)
}) *RestaurantSearchTool {
	return &RestaurantSearchTool{catalog: catalog}
}

func (t *RestaurantSearchTool) Name() string { return "restaurant_search" }

func (t *RestaurantSearchTool) Description() string {
	return "Search restaurants by name, cuisine or keyword"
}

func (t *RestaurantSearchTool) Parameters() map[string]interface{} {
	return map[string]interface{}{
		"type": "object",
		"properties": map[string]interface{}{
			"query": map[string]interface{}{
				"type":        "string",
				"description": "Restaurant search query",
			},
		},
		"required": []string{"query"},
	}
}

func (t *RestaurantSearchTool) Execute(ctx context.Context, params map[string]interface{}) (interface{}, error) {
	if t.catalog == nil {
		return nil, errors.New("catalog service not configured")
	}
	query, err := paramString(params, "query")
	if err != nil {
		return nil, err
	}
	return t.catalog.SearchRestaurants(ctx, query)
}

// LoyaltyCheckerTool reports a user's loyalty points balance from the
// engagement loyalty service.
type LoyaltyCheckerTool struct {
	loyalty interface {
		GetLoyaltyPoints(ctx context.Context, userID string) (int, error)
	}
}

func NewLoyaltyCheckerTool(loyalty interface {
	GetLoyaltyPoints(ctx context.Context, userID string) (int, error)
}) *LoyaltyCheckerTool {
	return &LoyaltyCheckerTool{loyalty: loyalty}
}

func (t *LoyaltyCheckerTool) Name() string { return "loyalty_checker" }

func (t *LoyaltyCheckerTool) Description() string {
	return "Check a user's loyalty points balance"
}

func (t *LoyaltyCheckerTool) Parameters() map[string]interface{} {
	return map[string]interface{}{
		"type": "object",
		"properties": map[string]interface{}{
			"user_id": map[string]interface{}{
				"type":        "string",
				"description": "The user ID to check loyalty balance for",
			},
		},
		"required": []string{"user_id"},
	}
}

func (t *LoyaltyCheckerTool) Execute(ctx context.Context, params map[string]interface{}) (interface{}, error) {
	if t.loyalty == nil {
		return nil, errors.New("loyalty service not configured")
	}
	userID, err := paramString(params, "user_id")
	if err != nil {
		return nil, err
	}
	points, err := t.loyalty.GetLoyaltyPoints(ctx, userID)
	if err != nil {
		return nil, err
	}
	return map[string]interface{}{
		"user_id": userID,
		"points":  points,
	}, nil
}

// FraudCheckerTool returns fraud stats overall, or a user's fraud cases
// when a user_id is supplied.
type FraudCheckerTool struct {
	fraud interface {
		GetFraudStats(ctx context.Context) (map[string]interface{}, error)
		GetFraudCases(ctx context.Context, userID string) ([]*repository.FraudCase, error)
	}
}

func NewFraudCheckerTool(fraud interface {
	GetFraudStats(ctx context.Context) (map[string]interface{}, error)
	GetFraudCases(ctx context.Context, userID string) ([]*repository.FraudCase, error)
}) *FraudCheckerTool {
	return &FraudCheckerTool{fraud: fraud}
}

func (t *FraudCheckerTool) Name() string { return "fraud_checker" }

func (t *FraudCheckerTool) Description() string {
	return "Check fraud statistics or fraud cases for a user"
}

func (t *FraudCheckerTool) Parameters() map[string]interface{} {
	return map[string]interface{}{
		"type": "object",
		"properties": map[string]interface{}{
			"user_id": map[string]interface{}{
				"type":        "string",
				"description": "Optional user ID; when omitted, overall fraud stats are returned",
			},
		},
	}
}

func (t *FraudCheckerTool) Execute(ctx context.Context, params map[string]interface{}) (interface{}, error) {
	if t.fraud == nil {
		return nil, errors.New("fraud service not configured")
	}
	if userID, ok := params["user_id"].(string); ok && userID != "" {
		cases, err := t.fraud.GetFraudCases(ctx, userID)
		if err != nil {
			return nil, err
		}
		return map[string]interface{}{
			"user_id": userID,
			"cases":   cases,
			"count":   len(cases),
		}, nil
	}
	return t.fraud.GetFraudStats(ctx)
}

// DeliveryTrackerTool tracks an order's delivery status via the commerce
// delivery-truth endpoint.
type DeliveryTrackerTool struct {
	delivery interface {
		GetDeliveryTruth(ctx context.Context, orderID string) (interface{}, error)
	}
}

func NewDeliveryTrackerTool(delivery interface {
	GetDeliveryTruth(ctx context.Context, orderID string) (interface{}, error)
}) *DeliveryTrackerTool {
	return &DeliveryTrackerTool{delivery: delivery}
}

func (t *DeliveryTrackerTool) Name() string { return "delivery_tracker" }

func (t *DeliveryTrackerTool) Description() string {
	return "Track the delivery status of an order"
}

func (t *DeliveryTrackerTool) Parameters() map[string]interface{} {
	return map[string]interface{}{
		"type": "object",
		"properties": map[string]interface{}{
			"order_id": map[string]interface{}{
				"type":        "string",
				"description": "The order ID to track",
			},
		},
		"required": []string{"order_id"},
	}
}

func (t *DeliveryTrackerTool) Execute(ctx context.Context, params map[string]interface{}) (interface{}, error) {
	if t.delivery == nil {
		return nil, errors.New("delivery service not configured")
	}
	orderID, err := paramString(params, "order_id")
	if err != nil {
		return nil, err
	}
	return t.delivery.GetDeliveryTruth(ctx, orderID)
}

// PromotionValidatorTool validates a coupon/promotion code against the
// commerce coupon service for a given subtotal.
type PromotionValidatorTool struct {
	promotions interface {
		ValidateCoupon(ctx context.Context, code string, subtotal float64) (interface{}, error)
	}
}

func NewPromotionValidatorTool(promotions interface {
	ValidateCoupon(ctx context.Context, code string, subtotal float64) (interface{}, error)
}) *PromotionValidatorTool {
	return &PromotionValidatorTool{promotions: promotions}
}

func (t *PromotionValidatorTool) Name() string { return "promotion_validator" }

func (t *PromotionValidatorTool) Description() string {
	return "Validate a promotion or coupon code and compute its discount"
}

func (t *PromotionValidatorTool) Parameters() map[string]interface{} {
	return map[string]interface{}{
		"type": "object",
		"properties": map[string]interface{}{
			"code": map[string]interface{}{
				"type":        "string",
				"description": "Coupon/promotion code to validate",
			},
			"subtotal": map[string]interface{}{
				"type":        "number",
				"description": "Order subtotal the coupon is applied to",
			},
		},
		"required": []string{"code"},
	}
}

func (t *PromotionValidatorTool) Execute(ctx context.Context, params map[string]interface{}) (interface{}, error) {
	if t.promotions == nil {
		return nil, errors.New("promotion service not configured")
	}
	code, err := paramString(params, "code")
	if err != nil {
		return nil, err
	}
	subtotal := paramFloat(params, "subtotal", 0)
	return t.promotions.ValidateCoupon(ctx, code, subtotal)
}

// SurveyGeneratorTool generates a short satisfaction survey tailored to a
// topic (food quality, delivery, service, or general).
type SurveyGeneratorTool struct{}

func NewSurveyGeneratorTool() *SurveyGeneratorTool {
	return &SurveyGeneratorTool{}
}

func (t *SurveyGeneratorTool) Name() string { return "survey_generator" }

func (t *SurveyGeneratorTool) Description() string {
	return "Generate a customer satisfaction survey for a topic"
}

func (t *SurveyGeneratorTool) Parameters() map[string]interface{} {
	return map[string]interface{}{
		"type": "object",
		"properties": map[string]interface{}{
			"topic": map[string]interface{}{
				"type":        "string",
				"description": "Survey topic: food_quality, delivery, service, or general (default general)",
			},
			"questions_count": map[string]interface{}{
				"type":        "integer",
				"description": "Number of questions to generate (default 5, max 10)",
			},
		},
	}
}

var surveyQuestionBank = map[string][]map[string]interface{}{
	"food_quality": {
		{"id": "taste", "text": "How would you rate the taste of the food?", "type": "rating", "scale": "1-5"},
		{"id": "freshness", "text": "Was the food fresh on arrival?", "type": "rating", "scale": "1-5"},
		{"id": "portion", "text": "How satisfied were you with the portion size?", "type": "rating", "scale": "1-5"},
		{"id": "presentation", "text": "How would you rate the food presentation?", "type": "rating", "scale": "1-5"},
		{"id": "variety", "text": "How satisfied are you with the menu variety?", "type": "rating", "scale": "1-5"},
	},
	"delivery": {
		{"id": "speed", "text": "How timely was your delivery?", "type": "rating", "scale": "1-5"},
		{"id": "condition", "text": "Did your order arrive in good condition?", "type": "rating", "scale": "1-5"},
		{"id": "rider_behaviour", "text": "How courteous was the delivery rider?", "type": "rating", "scale": "1-5"},
		{"id": "tracking", "text": "How useful was the order tracking?", "type": "rating", "scale": "1-5"},
		{"id": "accuracy", "text": "Was the delivered order accurate?", "type": "rating", "scale": "1-5"},
	},
	"service": {
		{"id": "support_responsiveness", "text": "How responsive was customer support?", "type": "rating", "scale": "1-5"},
		{"id": "resolution", "text": "Was your issue resolved satisfactorily?", "type": "rating", "scale": "1-5"},
		{"id": "ease_of_ordering", "text": "How easy was it to place your order?", "type": "rating", "scale": "1-5"},
		{"id": "app_experience", "text": "How would you rate the app experience?", "type": "rating", "scale": "1-5"},
		{"id": "value_for_money", "text": "How would you rate the value for money?", "type": "rating", "scale": "1-5"},
	},
}

var generalSurveyQuestions = []map[string]interface{}{
	{"id": "overall_satisfaction", "text": "Overall, how satisfied are you?", "type": "rating", "scale": "1-5"},
	{"id": "recommend", "text": "How likely are you to recommend us to a friend?", "type": "rating", "scale": "1-5"},
	{"id": "quality", "text": "How would you rate the overall quality?", "type": "rating", "scale": "1-5"},
	{"id": "value", "text": "How would you rate the value for money?", "type": "rating", "scale": "1-5"},
	{"id": "comments", "text": "Any additional comments?", "type": "text"},
}

func (t *SurveyGeneratorTool) Execute(ctx context.Context, params map[string]interface{}) (interface{}, error) {
	topic, _ := params["topic"].(string)
	if topic == "" {
		topic = "general"
	}
	bank, ok := surveyQuestionBank[topic]
	if !ok {
		bank = generalSurveyQuestions
		topic = "general"
	}
	count := int(paramFloat(params, "questions_count", 5))
	if count <= 0 {
		count = 5
	}
	if count > len(bank) {
		count = len(bank)
	}
	questions := make([]map[string]interface{}, 0, count)
	for i := 0; i < count; i++ {
		q := make(map[string]interface{}, len(bank[i])+1)
		for k, v := range bank[i] {
			q[k] = v
		}
		q["order"] = i + 1
		questions = append(questions, q)
	}
	return map[string]interface{}{
		"topic":     topic,
		"questions": questions,
		"count":     len(questions),
	}, nil
}
