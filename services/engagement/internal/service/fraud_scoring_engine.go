package service

import (
	"context"
	"encoding/json"
	"time"

	"github.com/bhukkad/engagement/internal/repository"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type FraudScoringEngine struct {
	fraudRepo *repository.FraudRepository
	db        *pgxpool.Pool
}

type FraudSignal struct {
	UserID    string
	OrderID   string
	Type      string
	Score     float64
	Evidence  map[string]interface{}
}

type FraudScoreResult struct {
	Score     float64
	Severity  string
	Signals   []FraudSignal
	Action    string // "ALLOW", "REVIEW", "BLOCK"
}

func NewFraudScoringEngine(fraudRepo *repository.FraudRepository, db *pgxpool.Pool) *FraudScoringEngine {
	return &FraudScoringEngine{
		fraudRepo: fraudRepo,
		db:        db,
	}
}

func (fse *FraudScoringEngine) ScoreOrder(ctx context.Context, userID, orderID string, orderAmount float64) (FraudScoreResult, error) {
	var signals []FraudSignal
	totalScore := 0.0
	
	// Signal 1: High frequency orders
	freqScore, freqSignal := fse.checkOrderFrequency(ctx, userID)
	if freqSignal != nil {
		signals = append(signals, *freqSignal)
		totalScore += freqScore
	}
	
	// Signal 2: Suspicious address patterns
	addrScore, addrSignal := fse.checkAddressPatterns(ctx, userID)
	if addrSignal != nil {
		signals = append(signals, *addrSignal)
		totalScore += addrScore
	}
	
	// Signal 3: Fast refund requests
	refundScore, refundSignal := fse.checkRefundPatterns(ctx, userID)
	if refundSignal != nil {
		signals = append(signals, *refundSignal)
		totalScore += refundScore
	}
	
	// Signal 4: High value orders for new users
	valueScore, valueSignal := fse.checkOrderValue(ctx, userID, orderAmount)
	if valueSignal != nil {
		signals = append(signals, *valueSignal)
		totalScore += valueScore
	}
	
	// Signal 5: Multiple accounts from same device/IP
	deviceScore, deviceSignal := fse.checkDeviceSharing(ctx, userID)
	if deviceSignal != nil {
		signals = append(signals, *deviceSignal)
		totalScore += deviceScore
	}
	
	// Signal 6: Dispute history
	disputeScore, disputeSignal := fse.checkDisputeHistory(ctx, userID)
	if disputeSignal != nil {
		signals = append(signals, *disputeSignal)
		totalScore += disputeScore
	}
	
	// Normalize score to 0-1 range
	if totalScore > 1.0 {
		totalScore = 1.0
	}
	
	severity := fse.calculateSeverity(totalScore)
	action := fse.determineAction(totalScore, severity)
	
	// Create fraud case if score is high enough
	if totalScore >= 0.5 {
		fse.createFraudCase(ctx, userID, orderID, totalScore, severity, signals)
	}
	
	return FraudScoreResult{
		Score:    totalScore,
		Severity: severity,
		Signals:  signals,
		Action:   action,
	}, nil
}

func (fse *FraudScoringEngine) checkOrderFrequency(ctx context.Context, userID string) (float64, *FraudSignal) {
	var orderCount int
	err := fse.db.QueryRow(ctx, `
		SELECT COUNT(*) FROM orders 
		WHERE user_id = $1 AND created_at > NOW() - INTERVAL '1 hour'`, userID).Scan(&orderCount)
	if err != nil || orderCount < 3 {
		return 0, nil
	}
	
	score := float64(orderCount-2) * 0.15 // 0.15 per order over 2
	if score > 0.5 {
		score = 0.5
	}
	
	return score, &FraudSignal{
		UserID: userID,
		Type:   "HIGH_FREQUENCY",
		Score:  score,
		Evidence: map[string]interface{}{
			"orders_in_last_hour": orderCount,
			"threshold":           3,
		},
	}
}

func (fse *FraudScoringEngine) checkAddressPatterns(ctx context.Context, userID string) (float64, *FraudSignal) {
	// Check for multiple orders to different addresses in short time
	var addressCount int
	err := fse.db.QueryRow(ctx, `
		SELECT COUNT(DISTINCT delivery_address) FROM orders 
		WHERE user_id = $1 AND created_at > NOW() - INTERVAL '24 hours'`, userID).Scan(&addressCount)
	if err != nil || addressCount < 3 {
		return 0, nil
	}
	
	score := float64(addressCount-2) * 0.1
	if score > 0.4 {
		score = 0.4
	}
	
	return score, &FraudSignal{
		UserID: userID,
		Type:   "SUSPICIOUS_ADDRESS",
		Score:  score,
		Evidence: map[string]interface{}{
			"unique_addresses_24h": addressCount,
			"threshold":            3,
		},
	}
}

func (fse *FraudScoringEngine) checkRefundPatterns(ctx context.Context, userID string) (float64, *FraudSignal) {
	var refundCount int
	err := fse.db.QueryRow(ctx, `
		SELECT COUNT(*) FROM refund_requests 
		WHERE user_id = $1 AND created_at > NOW() - INTERVAL '30 days'`, userID).Scan(&refundCount)
	if err != nil || refundCount < 2 {
		return 0, nil
	}
	
	score := float64(refundCount-1) * 0.2
	if score > 0.5 {
		score = 0.5
	}
	
	return score, &FraudSignal{
		UserID: userID,
		Type:   "FAST_REFUND",
		Score:  score,
		Evidence: map[string]interface{}{
			"refunds_in_30_days": refundCount,
			"threshold":          2,
		},
	}
}

func (fse *FraudScoringEngine) checkOrderValue(ctx context.Context, userID string, orderAmount float64) (float64, *FraudSignal) {
	// Check if user is new (first order within 7 days)
	var firstOrderDays int
	err := fse.db.QueryRow(ctx, `
		SELECT EXTRACT(DAY FROM (NOW() - MIN(created_at))) FROM orders WHERE user_id = $1`, userID).Scan(&firstOrderDays)
	if err != nil || firstOrderDays > 7 {
		return 0, nil
	}
	
	// High value order for new user
	if orderAmount < 1000 { // Threshold in currency units
		return 0, nil
	}
	
	score := 0.3
	if orderAmount > 5000 {
		score = 0.5
	}
	
	return score, &FraudSignal{
		UserID: userID,
		Type:   "HIGH_VALUE_NEW_USER",
		Score:  score,
		Evidence: map[string]interface{}{
			"order_amount":      orderAmount,
			"days_since_first":  firstOrderDays,
			"threshold_amount":  1000,
		},
	}
}

func (fse *FraudScoringEngine) checkDeviceSharing(ctx context.Context, userID string) (float64, *FraudSignal) {
	// Check for multiple users from same device fingerprint
	var sharedCount int
	err := fse.db.QueryRow(ctx, `
		SELECT COUNT(DISTINCT user_id) FROM user_devices 
		WHERE device_fingerprint IN (
			SELECT device_fingerprint FROM user_devices WHERE user_id = $1
		) AND user_id != $1`, userID).Scan(&sharedCount)
	if err != nil || sharedCount < 2 {
		return 0, nil
	}
	
	score := float64(sharedCount) * 0.15
	if score > 0.6 {
		score = 0.6
	}
	
	return score, &FraudSignal{
		UserID: userID,
		Type:   "DEVICE_SHARING",
		Score:  score,
		Evidence: map[string]interface{}{
			"shared_device_users": sharedCount,
			"threshold":           2,
		},
	}
}

func (fse *FraudScoringEngine) checkDisputeHistory(ctx context.Context, userID string) (float64, *FraudSignal) {
	var disputeCount int
	err := fse.db.QueryRow(ctx, `
		SELECT COUNT(*) FROM disputes WHERE user_id = $1`, userID).Scan(&disputeCount)
	if err != nil || disputeCount == 0 {
		return 0, nil
	}
	
	score := float64(disputeCount) * 0.2
	if score > 0.5 {
		score = 0.5
	}
	
	return score, &FraudSignal{
		UserID: userID,
		Type:   "DISPUTE_HISTORY",
		Score:  score,
		Evidence: map[string]interface{}{
			"total_disputes": disputeCount,
			"threshold":      1,
		},
	}
}

func (fse *FraudScoringEngine) calculateSeverity(score float64) string {
	switch {
	case score >= 0.8:
		return "CRITICAL"
	case score >= 0.6:
		return "HIGH"
	case score >= 0.4:
		return "MEDIUM"
	case score >= 0.2:
		return "LOW"
	default:
		return "NONE"
	}
}

func (fse *FraudScoringEngine) determineAction(score float64, severity string) string {
	if severity == "CRITICAL" || score >= 0.8 {
		return "BLOCK"
	}
	if severity == "HIGH" || score >= 0.5 {
		return "REVIEW"
	}
	return "ALLOW"
}

func (fse *FraudScoringEngine) createFraudCase(ctx context.Context, userID, orderID string, score float64, severity string, signals []FraudSignal) error {
	evidence := make(map[string]interface{})
	evidence["signals"] = signals
	evidence["scored_at"] = time.Now()
	
	evidenceJSON, _ := json.Marshal(evidence)
	
	fraudCase := &repository.FraudCase{
		ID:        uuid.New().String(),
		UserID:    userID,
		OrderID:   orderID,
		Type:      "COMPOSITE",
		Score:     score,
		Severity:  severity,
		Status:    "OPEN",
		Evidence:  evidenceJSON,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	
	return fse.fraudRepo.Create(ctx, fraudCase)
}

func (fse *FraudScoringEngine) GetFraudTrends(ctx context.Context, days int) (map[string]interface{}, error) {
	var totalCases int
	var byType map[string]int
	var bySeverity map[string]int
	
	err := fse.db.QueryRow(ctx, `
		SELECT COUNT(*) FROM fraud_cases WHERE created_at > NOW() - INTERVAL '1 day' * $1`, days).Scan(&totalCases)
	if err != nil {
		return nil, err
	}
	
	rows, err := fse.db.Query(ctx, `
		SELECT type, COUNT(*) FROM fraud_cases 
		WHERE created_at > NOW() - INTERVAL '1 day' * $1 GROUP BY type`, days)
	if err == nil {
		byType = make(map[string]int)
		for rows.Next() {
			var t string
			var c int
			rows.Scan(&t, &c)
			byType[t] = c
		}
		rows.Close()
	}
	
	rows, err = fse.db.Query(ctx, `
		SELECT severity, COUNT(*) FROM fraud_cases 
		WHERE created_at > NOW() - INTERVAL '1 day' * $1 GROUP BY severity`, days)
	if err == nil {
		bySeverity = make(map[string]int)
		for rows.Next() {
			var s string
			var c int
			rows.Scan(&s, &c)
			bySeverity[s] = c
		}
		rows.Close()
	}
	
	return map[string]interface{}{
		"period_days":    days,
		"total_cases":    totalCases,
		"by_type":        byType,
		"by_severity":    bySeverity,
	}, nil
}