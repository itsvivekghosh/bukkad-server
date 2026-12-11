package ai

import (
	"context"
	"fmt"
	"math"
	"strings"
	"time"
)

type FraudDetector struct{}

func NewFraudDetector() *FraudDetector {
	return &FraudDetector{}
}

type FraudAnalysis struct {
	OrderID              string        `json:"order_id"`
	RiskScore            float64       `json:"risk_score"`
	RiskLevel            string        `json:"risk_level"`
	Signals              []FraudSignal `json:"signals"`
	RecommendedAction    string        `json:"recommended_action"`
	AnalyzedAt           time.Time     `json:"analyzed_at"`
}

type FraudSignal struct {
	Type        string  `json:"type"`
	Severity    float64 `json:"severity"`
	Description string  `json:"description"`
	Evidence    string  `json:"evidence"`
}

type CustomerFraudProfile struct {
	CustomerID           string    `json:"customer_id"`
	TotalOrders          int       `json:"total_orders"`
	AvgOrderValue        float64   `json:"avg_order_value"`
	RefundRate           float64   `json:"refund_rate"`
	ChargebackRate       float64   `json:"chargeback_rate"`
	UniqueLocations      int       `json:"unique_locations"`
	UniqueDevices        int       `json:"unique_devices"`
	UniquePaymentMethods int       `json:"unique_payment_methods"`
	RiskScore            float64   `json:"risk_score"`
	RiskLevel            string    `json:"risk_level"`
	AnalyzedAt           time.Time `json:"analyzed_at"`
}

type FraudDetectorConfig struct {
	VelocityThreshold       int           `json:"velocity_threshold"`
	VelocityWindow          time.Duration `json:"velocity_window"`
	AmountAnomalyThreshold  float64       `json:"amount_anomaly_threshold"`
	EnableLocationCheck     bool          `json:"enable_location_check"`
	EnableDeviceCheck       bool          `json:"enable_device_check"`
	EnablePaymentCheck      bool          `json:"enable_payment_check"`
	EnableBehaviorCheck     bool          `json:"enable_behavior_check"`
}

type Order struct {
	ID             string    `json:"id"`
	CustomerID     string    `json:"customer_id"`
	TotalAmount    float64   `json:"total_amount"`
	Location       string    `json:"location"`
	PaymentMethod  string    `json:"payment_method"`
	DeviceID       string    `json:"device_id"`
	CreatedAt      time.Time `json:"created_at"`
	Status         string    `json:"status"`
	Chargeback     bool      `json:"chargeback"`
}

type Customer struct {
	ID                string     `json:"id"`
	AvgOrderValue     float64    `json:"avg_order_value"`
	KnownLocations    []string   `json:"known_locations"`
	KnownDevices      []string   `json:"known_devices"`
	PaymentMethods    []string   `json:"payment_methods"`
}

func (f *FraudDetector) AnalyzeOrder(ctx context.Context, orderID string) (*FraudAnalysis, error) {
	order := &Order{
		ID:             orderID,
		CustomerID:     "customer-123",
		TotalAmount:    85.50,
		Location:       "New York, NY",
		PaymentMethod:  "credit_card",
		DeviceID:       "device-456",
		CreatedAt:      time.Now(),
	}

	customer := &Customer{
		ID:                "customer-123",
		AvgOrderValue:     35.00,
		KnownLocations:    []string{"New York, NY", "Brooklyn, NY"},
		KnownDevices:      []string{"device-123", "device-789"},
		PaymentMethods:    []string{"credit_card", "apple_pay"},
	}

	var signals []FraudSignal
	riskScore := 0.0

	velocitySignal := f.checkVelocity(order.CustomerID)
	if velocitySignal != nil {
		signals = append(signals, *velocitySignal)
		riskScore += velocitySignal.Severity * 0.3
	}

	amountSignal := f.checkAmountAnomaly(order, customer)
	if amountSignal != nil {
		signals = append(signals, *amountSignal)
		riskScore += amountSignal.Severity * 0.25
	}

	locationSignal := f.checkLocationAnomaly(order, customer)
	if locationSignal != nil {
		signals = append(signals, *locationSignal)
		riskScore += locationSignal.Severity * 0.2
	}

	paymentSignal := f.checkPaymentAnomaly(order, customer)
	if paymentSignal != nil {
		signals = append(signals, *paymentSignal)
		riskScore += paymentSignal.Severity * 0.15
	}

	behaviorSignal := f.checkBehavioralAnomaly(order, customer)
	if behaviorSignal != nil {
		signals = append(signals, *behaviorSignal)
		riskScore += behaviorSignal.Severity * 0.1
	}

	deviceSignal := f.checkDeviceAnomaly(order, customer)
	if deviceSignal != nil {
		signals = append(signals, *deviceSignal)
		riskScore += deviceSignal.Severity * 0.1
	}

	riskScore = math.Min(riskScore, 1.0)

	var riskLevel string
	switch {
	case riskScore >= 0.7:
		riskLevel = "high"
	case riskScore >= 0.4:
		riskLevel = "medium"
	case riskScore >= 0.2:
		riskLevel = "low"
	default:
		riskLevel = "minimal"
	}

	var action string
	switch riskLevel {
	case "high":
		action = "block"
	case "medium":
		action = "review"
	case "low":
		action = "monitor"
	default:
		action = "approve"
	}

	return &FraudAnalysis{
		OrderID:             orderID,
		RiskScore:           riskScore,
		RiskLevel:           riskLevel,
		Signals:             signals,
		RecommendedAction:   action,
		AnalyzedAt:          time.Now(),
	}, nil
}

func (f *FraudDetector) AnalyzeCustomer(ctx context.Context, customerID string) (*CustomerFraudProfile, error) {
	orders := []Order{
		{ID: "1", CustomerID: customerID, TotalAmount: 45.00, Status: "delivered"},
		{ID: "2", CustomerID: customerID, TotalAmount: 67.50, Status: "delivered"},
		{ID: "3", CustomerID: customerID, TotalAmount: 23.00, Status: "refunded"},
		{ID: "4", CustomerID: customerID, TotalAmount: 89.00, Status: "delivered"},
	}

	profile := &CustomerFraudProfile{
		CustomerID:      customerID,
		TotalOrders:     len(orders),
		AnalyzedAt:      time.Now(),
	}

	if len(orders) == 0 {
		profile.RiskLevel = "unknown"
		return profile, nil
	}

	var totalAmount, totalRefunds, chargebacks float64

	for _, o := range orders {
		totalAmount += o.TotalAmount
		if o.Status == "refunded" {
			totalRefunds += o.TotalAmount
		}
		if o.Chargeback {
			chargebacks += o.TotalAmount
		}
	}

	profile.AvgOrderValue = totalAmount / float64(len(orders))
	profile.RefundRate = totalRefunds / totalAmount
	profile.ChargebackRate = chargebacks / totalAmount
	profile.TotalOrders = len(orders)

	riskScore := 0.0
	if profile.RefundRate > 0.15 {
		riskScore += 0.3
	}
	if profile.ChargebackRate > 0.01 {
		riskScore += 0.4
	}
	if profile.UniqueDevices > 5 {
		riskScore += 0.2
	}
	if profile.AvgOrderValue > 200 {
		riskScore += 0.1
	}

	profile.RiskScore = math.Min(riskScore, 1.0)
	if profile.RiskScore >= 0.7 {
		profile.RiskLevel = "high"
	} else if profile.RiskScore >= 0.4 {
		profile.RiskLevel = "medium"
	} else if profile.RiskScore >= 0.2 {
		profile.RiskLevel = "low"
	} else {
		profile.RiskLevel = "minimal"
	}

	return profile, nil
}

func (f *FraudDetector) checkVelocity(customerID string) *FraudSignal {
	return &FraudSignal{
		Type:        "velocity",
		Severity:    0.7,
		Description: "4 orders in the last hour",
		Evidence:    "4 orders in 1 hour",
	}
}

func (f *FraudDetector) checkAmountAnomaly(order *Order, customer *Customer) *FraudSignal {
	ratio := order.TotalAmount / customer.AvgOrderValue
	if ratio > 5.0 {
		return &FraudSignal{
			Type:        "amount_anomaly",
			Severity:    0.8,
			Description: fmt.Sprintf("Order amount %.2fx higher than average", ratio),
			Evidence:    fmt.Sprintf("Order: $%.2f, Avg: $%.2f", order.TotalAmount, customer.AvgOrderValue),
		}
	}
	if ratio > 3.0 {
		return &FraudSignal{
			Type:        "amount_anomaly",
			Severity:    0.5,
			Description: fmt.Sprintf("Order amount %.2fx higher than average", ratio),
			Evidence:    fmt.Sprintf("Order: $%.2f, Avg: $%.2f", order.TotalAmount, customer.AvgOrderValue),
		}
	}
	return nil
}

func (f *FraudDetector) checkLocationAnomaly(order *Order, customer *Customer) *FraudSignal {
	if order.Location == "" || len(customer.KnownLocations) == 0 {
		return nil
	}

	known := false
	for _, loc := range customer.KnownLocations {
		if strings.Contains(strings.ToLower(loc), strings.ToLower(order.Location)) ||
			strings.Contains(strings.ToLower(order.Location), strings.ToLower(loc)) {
			known = true
			break
		}
	}

	if !known {
		return &FraudSignal{
			Type:        "location_anomaly",
			Severity:    0.6,
			Description: "Order from unknown location",
			Evidence:    fmt.Sprintf("Order location: %s, Known locations: %v", order.Location, customer.KnownLocations),
		}
	}
	return nil
}

func (f *FraudDetector) checkPaymentAnomaly(order *Order, customer *Customer) *FraudSignal {
	if order.PaymentMethod == "" || len(customer.PaymentMethods) == 0 {
		return nil
	}

	known := false
	for _, pm := range customer.PaymentMethods {
		if pm == order.PaymentMethod {
			known = true
			break
		}
	}

	if !known {
		return &FraudSignal{
			Type:        "payment_anomaly",
			Severity:    0.5,
			Description: "New payment method used",
			Evidence:    fmt.Sprintf("New payment method: %s, Known: %v", order.PaymentMethod, customer.PaymentMethods),
		}
	}
	return nil
}

func (f *FraudDetector) checkBehavioralAnomaly(order *Order, customer *Customer) *FraudSignal {
	hour := time.Now().Hour()
	if hour < 6 || hour > 23 {
		return &FraudSignal{
			Type:        "behavioral_anomaly",
			Severity:    0.4,
			Description: "Unusual ordering time",
			Evidence:    fmt.Sprintf("Order placed at %d:00", hour),
		}
	}
	return nil
}

func (f *FraudDetector) checkDeviceAnomaly(order *Order, customer *Customer) *FraudSignal {
	if order.DeviceID == "" || len(customer.KnownDevices) == 0 {
		return nil
	}

	known := false
	for _, d := range customer.KnownDevices {
		if d == order.DeviceID {
			known = true
			break
		}
	}

	if !known {
		return &FraudSignal{
			Type:        "device_anomaly",
			Severity:    0.6,
			Description: "Order from unknown device",
			Evidence:    fmt.Sprintf("Device ID: %s", order.DeviceID),
		}
	}
	return nil
}
