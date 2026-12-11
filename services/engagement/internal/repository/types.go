package repository

import (
	"encoding/json"
	"errors"
	"time"
)

type JSONB []byte

var ErrScanType = errors.New("cannot scan into JSONB")

func (j *JSONB) Scan(src interface{}) error {
	if src == nil {
		*j = nil
		return nil
	}
	switch v := src.(type) {
	case []byte:
		*j = append((*j)[:0], v...)
	case string:
		*j = []byte(v)
	default:
		return ErrScanType
	}
	return nil
}

func (j JSONB) MarshalJSON() ([]byte, error) {
	if j == nil {
		return []byte("null"), nil
	}
	return j, nil
}

func (j *JSONB) UnmarshalJSON(data []byte) error {
	*j = append((*j)[:0], data...)
	return nil
}

func JSONBFromMap(m map[string]interface{}) (JSONB, error) {
	return json.Marshal(m)
}

func (j JSONB) ToMap() (map[string]interface{}, error) {
	var m map[string]interface{}
	if j == nil {
		return nil, nil
	}
	err := json.Unmarshal(j, &m)
	return m, err
}

type SocialPost struct {
	ID            string
	UserID        string
	Content       string
	RestaurantID  string
	MediaURLs     JSONB
	LikesCount    int
	CommentsCount int
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

type SocialLike struct {
	PostID    string
	UserID    string
	CreatedAt time.Time
}

type SocialComment struct {
	ID        string
	PostID    string
	UserID    string
	Content   string
	CreatedAt time.Time
}

type Notification struct {
	ID        string
	UserID    string
	Channel   string
	Template  string
	Subject   string
	Body      string
	Status    string
	Data      JSONB
	CreatedAt time.Time
	SentAt    *time.Time
}

type ChatSession struct {
	ID           string
	UserID       string
	RestaurantID string
	AgentID      string
	Status       string
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

type ChatMessage struct {
	ID         string
	SessionID  string
	SenderID   string
	SenderType string
	Content    string
	Metadata   JSONB
	CreatedAt  time.Time
}

type FraudCase struct {
	ID        string
	UserID    string
	OrderID   string
	Type      string
	Score     float64
	Severity  string
	Status    string
	Evidence  JSONB
	CreatedAt time.Time
	UpdatedAt time.Time
}

type LoyaltyPoints struct {
	UserID    string
	Points    int
	UpdatedAt time.Time
}

type LoyaltyTransaction struct {
	ID          string
	UserID      string
	Type        string
	Points      int
	ReferenceID *string
	CreatedAt   time.Time
}

type ReferralLeaderboardEntry struct {
	ReferrerUserID  string
	ReferralCode    string
	ReferralsCount  int
	BonusAwarded    int
}

type ReferralCode struct {
	UserID         string
	Code           string
	ReferralsCount int
	BonusEarned    int
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

type SurveyResponse struct {
	ID        string
	SurveyID  string
	UserID    string
	Answers   JSONB
	CreatedAt time.Time
}

type OrderFromPost struct {
	ID          string
	PostID      string
	UserID      string
	OrderID     string
	IdempotencyKey string
	Status      string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type LoyaltyReconciliation struct {
	ID            string
	UserID        string
	ExpectedPoints int
	ActualPoints   int
	Difference     int
	Status         string
	CreatedAt      time.Time
	ResolvedAt     *time.Time
}

type ReferralTracking struct {
	ID              string
	ReferrerUserID  string
	ReferredUserID  string
	ReferralCode    string
	Status          string
	BonusAwarded    int
	CreatedAt       time.Time
	CompletedAt     *time.Time
}

type TrendingDish struct {
	ID              string
	RestaurantID    string
	MenuItemID      string
	DishName        string
	Score           float64
	OrderCount      int
	ViewCount       int
	PeriodStart     time.Time
	PeriodEnd       time.Time
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

type Attachment struct {
	ID            string
	EntityType    string
	EntityID      string
	URL           string
	FileName      string
	FileSize      int64
	MimeType      string
	UploadedBy    string
	CreatedAt     time.Time
}

type SupportTicket struct {
	ID          int64
	UserID      *int64
	Subject     string
	Status      string
	Priority    string
	AssignedTo  *string
	CreatedAt   time.Time
	UpdatedAt   time.Time
	ClosedAt    *time.Time
}
