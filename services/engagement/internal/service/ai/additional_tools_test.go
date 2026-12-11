package ai

import (
	"context"
	"testing"

	"github.com/bhukkad/engagement/internal/repository"
)

type fakeCatalog struct{}

func (f *fakeCatalog) GetMenuItem(ctx context.Context, id string) (interface{}, error) {
	return map[string]interface{}{"id": id}, nil
}
func (f *fakeCatalog) SearchMenuItems(ctx context.Context, q string, limit int) (interface{}, error) {
	return map[string]interface{}{"q": q, "limit": limit}, nil
}
func (f *fakeCatalog) SearchRestaurants(ctx context.Context, q string) (interface{}, error) {
	return map[string]interface{}{"q": q}, nil
}

type fakeCommerce struct{}

func (f *fakeCommerce) GetDeliveryTruth(ctx context.Context, orderID string) (interface{}, error) {
	return map[string]interface{}{"order_id": orderID, "status": "delivered"}, nil
}
func (f *fakeCommerce) ValidateCoupon(ctx context.Context, code string, subtotal float64) (interface{}, error) {
	return map[string]interface{}{"code": code, "subtotal": subtotal}, nil
}

type fakeLoyalty struct{}

func (f *fakeLoyalty) GetLoyaltyPoints(ctx context.Context, userID string) (int, error) {
	return 420, nil
}

type fakeFraud struct{}

func (f *fakeFraud) GetFraudStats(ctx context.Context) (map[string]interface{}, error) {
	return map[string]interface{}{"open_cases": 3}, nil
}
func (f *fakeFraud) GetFraudCases(ctx context.Context, userID string) ([]*repository.FraudCase, error) {
	return []*repository.FraudCase{}, nil
}

func TestAdditionalToolsExecute(t *testing.T) {
	ctx := context.Background()
	registry := NewInMemoryToolRegistry()
	for _, tool := range []ToolExecutor{
		NewMenuLookupTool(&fakeCatalog{}),
		NewRestaurantSearchTool(&fakeCatalog{}),
		NewLoyaltyCheckerTool(&fakeLoyalty{}),
		NewFraudCheckerTool(&fakeFraud{}),
		NewDeliveryTrackerTool(&fakeCommerce{}),
		NewPromotionValidatorTool(&fakeCommerce{}),
		NewSurveyGeneratorTool(),
	} {
		if err := registry.Register(tool); err != nil {
			t.Fatalf("register %s: %v", tool.Name(), err)
		}
	}

	cases := []struct {
		name   string
		params map[string]interface{}
	}{
		{"menu_lookup", map[string]interface{}{"menu_item_id": "m1"}},
		{"menu_lookup", map[string]interface{}{"query": "pizza"}},
		{"restaurant_search", map[string]interface{}{"query": "italian"}},
		{"loyalty_checker", map[string]interface{}{"user_id": "u1"}},
		{"fraud_checker", map[string]interface{}{"user_id": "u1"}},
		{"fraud_checker", map[string]interface{}{}},
		{"delivery_tracker", map[string]interface{}{"order_id": "o1"}},
		{"promotion_validator", map[string]interface{}{"code": "SAVE10", "subtotal": 500.0}},
		{"survey_generator", map[string]interface{}{"topic": "delivery", "questions_count": 3.0}},
	}
	for _, tc := range cases {
		res, err := registry.Execute(ctx, tc.name, tc.params)
		if err != nil {
			t.Errorf("%s: %v", tc.name, err)
			continue
		}
		if res == nil {
			t.Errorf("%s: nil result", tc.name)
		}
	}

	// Survey generator clamps count to bank size and defaults topic.
	res, err := registry.Execute(ctx, "survey_generator", map[string]interface{}{"questions_count": 99.0})
	if err != nil {
		t.Fatalf("survey default: %v", err)
	}
	m := res.(map[string]interface{})
	if m["topic"] != "general" || len(m["questions"].([]map[string]interface{})) != 5 {
		t.Errorf("unexpected survey: %#v", m)
	}

	// Missing required params fail.
	if _, err := registry.Execute(ctx, "menu_lookup", map[string]interface{}{}); err == nil {
		t.Error("menu_lookup without params should fail")
	}
	if _, err := registry.Execute(ctx, "loyalty_checker", map[string]interface{}{}); err == nil {
		t.Error("loyalty_checker without user_id should fail")
	}
}
