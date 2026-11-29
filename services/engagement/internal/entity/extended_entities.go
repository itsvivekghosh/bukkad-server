package entity

import "time"

// ChatSession represents a support chat session.
type ChatSession struct {
	ID         int64     `json:"id" db:"id"`
	SessionID  string    `json:"session_id" db:"session_id"`
	CustomerID int64     `json:"customer_id" db:"customer_id"`
	OrderID    *int64    `json:"order_id,omitempty" db:"order_id"`
	Department string    `json:"department" db:"department"`
	Subject    string    `json:"subject,omitempty" db:"subject"`
	Priority   string    `json:"priority" db:"priority"`
	Status     string    `json:"status" db:"status"`
	CreatedAt  time.Time `json:"created_at" db:"created_at"`
	UpdatedAt  time.Time `json:"updated_at" db:"updated_at"`
}

// ChatSessionMessage represents a message within a chat session.
type ChatSessionMessage struct {
	ID          int64     `json:"id" db:"id"`
	MessageID   string    `json:"message_id" db:"message_id"`
	SessionID   string    `json:"session_id" db:"session_id"`
	SenderID    int64     `json:"sender_id" db:"sender_id"`
	SenderRole  string    `json:"sender_role" db:"sender_role"`
	MessageType string    `json:"message_type" db:"message_type"`
	ContentType string    `json:"content_type" db:"content_type"`
	Content     string    `json:"content" db:"content"`
	ReplyToID   *string   `json:"reply_to_id,omitempty" db:"reply_to_id"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
}

// Chat session status constants.
const (
	ChatSessionStatusOpen    = "OPEN"
	ChatSessionStatusClosed  = "CLOSED"
	ChatSessionStatusPending = "PENDING"
)

// Fraud case type constants.
const (
	FraudCaseTypeBehavioralAnomaly = "BEHAVIORAL_ANOMALY"
	FraudCaseTypeIdentitySpoofing  = "IDENTITY_SPOOFING"
	FraudCaseTypeRefundScam        = "REFUND_SCAM"
	FraudCaseTypeFakeOrderClaim    = "FAKE_ORDER_CLAIM"
)

// Fraud case status constants.
const (
	FraudStatusDetected  = "DETECTED"
	FraudStatusConfirmed = "CONFIRMED"
	FraudStatusDismissed = "DISMISSED"
)

// Fraud confidence level constants.
const (
	FraudConfidenceLow      = "LOW"
	FraudConfidenceMedium   = "MEDIUM"
	FraudConfidenceHigh     = "HIGH"
	FraudConfidenceCritical = "CRITICAL"
)

// Attachment represents a chat attachment.
type Attachment struct {
	ID        int64     `json:"id" db:"id"`
	MessageID string    `json:"message_id" db:"message_id"`
	FileName  string    `json:"file_name" db:"file_name"`
	URL       string    `json:"url" db:"url"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

// FraudCase represents a fraud detection case.
type FraudCase struct {
	ID              int64     `json:"id" db:"id"`
	CaseID          string    `json:"case_id" db:"case_id"`
	SessionID       string    `json:"session_id" db:"session_id"`
	FraudType       string    `json:"fraud_type" db:"fraud_type"`
	RiskScore       float64   `json:"risk_score" db:"risk_score"`
	ConfidenceLevel string    `json:"confidence_level" db:"confidence_level"`
	DetectionMethod string    `json:"detection_method" db:"detection_method"`
	FlagsFound      string    `json:"flags_found" db:"flags_found"`
	Details         string    `json:"details" db:"details"`
	Status          string    `json:"status" db:"status"`
	CreatedAt       time.Time `json:"created_at" db:"created_at"`
	UpdatedAt       time.Time `json:"updated_at" db:"updated_at"`
}

// LoyaltyPointBalance represents a customer's loyalty point balance.
type LoyaltyPointBalance struct {
	ID             int64     `json:"id" db:"id"`
	CustomerID     int64     `json:"customer_id" db:"customer_id"`
	Points         int64     `json:"points" db:"points"`
	LifetimePoints int64     `json:"lifetime_points" db:"lifetime_points"`
	UpdatedAt      time.Time `json:"updated_at" db:"updated_at"`
}

// LoyaltyPointsLedger represents a loyalty points ledger entry.
type LoyaltyPointsLedger struct {
	ID          int64     `json:"id" db:"id"`
	CustomerID  int64     `json:"customer_id" db:"customer_id"`
	Points      int       `json:"points" db:"points"`
	Reason      string    `json:"reason" db:"reason"`
	ReferenceID string    `json:"reference_id" db:"reference_id"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
}

// SupportChatRoom represents a support chat room.
type SupportChatRoom struct {
	ID        int64     `json:"id" db:"id"`
	RoomID    int64     `json:"room_id" db:"room_id"`
	Name      string    `json:"name" db:"name"`
	Type      string    `json:"type" db:"type"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

// SupportChatMessage represents a message in a support chat room.
type SupportChatMessage struct {
	ID        int64     `json:"id" db:"id"`
	RoomID    int64     `json:"room_id" db:"room_id"`
	SenderID  string    `json:"sender_id" db:"sender_id"`
	Content   string    `json:"content" db:"content"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

// FraudAlert represents a fraud alert raised in a support chat room.
type FraudAlert struct {
	ID          int64     `json:"id" db:"id"`
	RoomID      int64     `json:"room_id" db:"room_id"`
	AlertType   string    `json:"alert_type" db:"alert_type"`
	Severity    string    `json:"severity" db:"severity"`
	Description string    `json:"description" db:"description"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
}

// OrderReference represents an order referenced by a support chat room.
type OrderReference struct {
	ID         int64     `json:"id" db:"id"`
	RoomID     int64     `json:"room_id" db:"room_id"`
	OrderID    int64     `json:"order_id" db:"order_id"`
	CustomerID int64     `json:"customer_id" db:"customer_id"`
	CreatedAt  time.Time `json:"created_at" db:"created_at"`
}

// AffiliateCode represents an affiliate referral code.
type AffiliateCode struct {
	ID           int64     `json:"id" db:"id"`
	Code         string    `json:"code" db:"code"`
	Name         string    `json:"name" db:"name"`
	Channel      string    `json:"channel" db:"channel"`
	RewardAmount float64   `json:"reward_amount" db:"reward_amount"`
	IsActive     bool      `json:"is_active" db:"is_active"`
	CreatedAt    time.Time `json:"created_at" db:"created_at"`
}

// AffiliateReferral represents a referral made via an affiliate code.
type AffiliateReferral struct {
	ID             int64     `json:"id" db:"id"`
	AffiliateCode  string    `json:"affiliate_code" db:"affiliate_code"`
	ReferredUserID int64     `json:"referred_user_id" db:"referred_user_id"`
	ReferredByID   int64     `json:"referred_by_id" db:"referred_by_id"`
	RewardAmount   float64   `json:"reward_amount" db:"reward_amount"`
	CreatedAt      time.Time `json:"created_at" db:"created_at"`
}

// ReferralRewardLedger represents a referral reward ledger entry.
type ReferralRewardLedger struct {
	ID           int64     `json:"id" db:"id"`
	CustomerID   int64     `json:"customer_id" db:"customer_id"`
	ReferralCode string    `json:"referral_code" db:"referral_code"`
	RewardAmount float64   `json:"reward_amount" db:"reward_amount"`
	Status       string    `json:"status" db:"status"`
	CreatedAt    time.Time `json:"created_at" db:"created_at"`
}

// UserReferralCode represents a user's referral code.
type UserReferralCode struct {
	ID         int64     `json:"id" db:"id"`
	UserID     string    `json:"user_id" db:"user_id"`
	Code       string    `json:"code" db:"code"`
	IsActive   bool      `json:"is_active" db:"is_active"`
	CreatedAt  time.Time `json:"created_at" db:"created_at"`
}

// OrderLiveUpdate represents a live order status update.
type OrderLiveUpdate struct {
	ID        int64     `json:"id" db:"id"`
	OrderID   int64     `json:"order_id" db:"order_id"`
	EventType string    `json:"event_type" db:"event_type"`
	Payload   string    `json:"payload" db:"payload"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}