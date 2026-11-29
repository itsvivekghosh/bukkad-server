package model

import (
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

// Review represents a restaurant/menu item review
type Review struct {
	ID           uuid.UUID       `json:"id" db:"id"`
	UserID       uuid.UUID       `json:"user_id" db:"user_id"`
	EntityType   string          `json:"entity_type" db:"entity_type"` // restaurant, menu_item
	EntityID     uuid.UUID       `json:"entity_id" db:"entity_id"`
	Rating       decimal.Decimal `json:"rating" db:"rating"`
	Title        string          `json:"title,omitempty" db:"title"`
	Content      string          `json:"content,omitempty" db:"content"`
	Photos       []string        `json:"photos,omitempty" db:"photos"`
	IsVerified   bool            `json:"is_verified" db:"is_verified"`
	IsAnonymous  bool            `json:"is_anonymous" db:"is_anonymous"`
	HelpfulCount int             `json:"helpful_count" db:"helpful_count"`
	Status       string          `json:"status" db:"status"` // pending, approved, rejected
	CreatedAt    time.Time       `json:"created_at" db:"created_at"`
	UpdatedAt    time.Time       `json:"updated_at" db:"updated_at"`
}

// ReviewReply represents a reply to a review (from restaurant owner)
type ReviewReply struct {
	ID        uuid.UUID `json:"id" db:"id"`
	ReviewID  uuid.UUID `json:"review_id" db:"review_id"`
	UserID    uuid.UUID `json:"user_id" db:"user_id"`
	Content   string    `json:"content" db:"content"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
}

// SocialPost represents a user social post
type SocialPost struct {
	ID            uuid.UUID `json:"id" db:"id"`
	UserID        uuid.UUID `json:"user_id" db:"user_id"`
	Content       string    `json:"content" db:"content"`
	Photos        []string  `json:"photos,omitempty" db:"photos"`
	Tags          []string  `json:"tags,omitempty" db:"tags"`
	Location      *Location `json:"location,omitempty" db:"location"`
	Visibility    string    `json:"visibility" db:"visibility"` // public, friends, private
	LikesCount    int       `json:"likes_count" db:"likes_count"`
	CommentsCount int       `json:"comments_count" db:"comments_count"`
	SharesCount   int       `json:"shares_count" db:"shares_count"`
	CreatedAt     time.Time `json:"created_at" db:"created_at"`
	UpdatedAt     time.Time `json:"updated_at" db:"updated_at"`
}

// Location represents a geographic location
type Location struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
	Address   string  `json:"address,omitempty"`
	City      string  `json:"city,omitempty"`
}

// SocialComment represents a comment on a social post
type SocialComment struct {
	ID         uuid.UUID  `json:"id" db:"id"`
	PostID     uuid.UUID  `json:"post_id" db:"post_id"`
	UserID     uuid.UUID  `json:"user_id" db:"user_id"`
	Content    string     `json:"content" db:"content"`
	ParentID   *uuid.UUID `json:"parent_id,omitempty" db:"parent_id"`
	LikesCount int        `json:"likes_count" db:"likes_count"`
	CreatedAt  time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at" db:"updated_at"`
}

// SocialLike represents a like on a post or comment
type SocialLike struct {
	ID         uuid.UUID `json:"id" db:"id"`
	UserID     uuid.UUID `json:"user_id" db:"user_id"`
	EntityType string    `json:"entity_type" db:"entity_type"` // post, comment
	EntityID   uuid.UUID `json:"entity_id" db:"entity_id"`
	CreatedAt  time.Time `json:"created_at" db:"created_at"`
}

// Notification represents a user notification
type Notification struct {
	ID        uuid.UUID  `json:"id" db:"id"`
	UserID    uuid.UUID  `json:"user_id" db:"user_id"`
	Type      string     `json:"type" db:"type"` // order, promotion, social, system
	Title     string     `json:"title" db:"title"`
	Message   string     `json:"message" db:"message"`
	Data      string     `json:"data,omitempty" db:"data"` // JSON data
	IsRead    bool       `json:"is_read" db:"is_read"`
	ReadAt    *time.Time `json:"read_at,omitempty" db:"read_at"`
	Priority  string     `json:"priority" db:"priority"`           // low, normal, high, urgent
	Channels  []string   `json:"channels,omitempty" db:"channels"` // push, email, sms, in_app
	CreatedAt time.Time  `json:"created_at" db:"created_at"`
	SentAt    *time.Time `json:"sent_at,omitempty" db:"sent_at"`
}

// NotificationTemplate represents a notification template
type NotificationTemplate struct {
	ID        uuid.UUID `json:"id" db:"id"`
	Name      string    `json:"name" db:"name"`
	Type      string    `json:"type" db:"type"`
	Subject   string    `json:"subject" db:"subject"`
	Body      string    `json:"body" db:"body"`
	Variables []string  `json:"variables,omitempty" db:"variables"`
	Channels  []string  `json:"channels" db:"channels"`
	IsActive  bool      `json:"is_active" db:"is_active"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
}

// NotificationPreference represents user notification preferences
type NotificationPreference struct {
	ID              uuid.UUID `json:"id" db:"id"`
	UserID          uuid.UUID `json:"user_id" db:"user_id"`
	Type            string    `json:"type" db:"type"`
	EmailEnabled    bool      `json:"email_enabled" db:"email_enabled"`
	PushEnabled     bool      `json:"push_enabled" db:"push_enabled"`
	SMSEnabled      bool      `json:"sms_enabled" db:"sms_enabled"`
	InAppEnabled    bool      `json:"in_app_enabled" db:"in_app_enabled"`
	Frequency       string    `json:"frequency" db:"frequency"` // immediate, daily, weekly, never
	QuietHoursStart string    `json:"quiet_hours_start,omitempty" db:"quiet_hours_start"`
	QuietHoursEnd   string    `json:"quiet_hours_end,omitempty" db:"quiet_hours_end"`
	CreatedAt       time.Time `json:"created_at" db:"created_at"`
	UpdatedAt       time.Time `json:"updated_at" db:"updated_at"`
}

// Badge represents a gamification badge
type Badge struct {
	ID          uuid.UUID `json:"id" db:"id"`
	Name        string    `json:"name" db:"name"`
	Description string    `json:"description" db:"description"`
	IconURL     string    `json:"icon_url" db:"icon_url"`
	Category    string    `json:"category" db:"category"`
	Criteria    string    `json:"criteria" db:"criteria"` // JSON criteria
	Points      int       `json:"points" db:"points"`
	IsActive    bool      `json:"is_active" db:"is_active"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`
}

// UserBadge represents a badge earned by a user
type UserBadge struct {
	ID        uuid.UUID  `json:"id" db:"id"`
	UserID    uuid.UUID  `json:"user_id" db:"user_id"`
	BadgeID   uuid.UUID  `json:"badge_id" db:"badge_id"`
	Progress  int        `json:"progress" db:"progress"`
	EarnedAt  *time.Time `json:"earned_at,omitempty" db:"earned_at"`
	CreatedAt time.Time  `json:"created_at" db:"created_at"`
}

// Leaderboard represents a leaderboard entry
type Leaderboard struct {
	ID          uuid.UUID `json:"id" db:"id"`
	UserID      uuid.UUID `json:"user_id" db:"user_id"`
	Period      string    `json:"period" db:"period"`     // daily, weekly, monthly, all_time
	Category    string    `json:"category" db:"category"` // orders, reviews, social, referrals
	Score       int       `json:"score" db:"score"`
	Rank        int       `json:"rank" db:"rank"`
	PeriodStart time.Time `json:"period_start" db:"period_start"`
	PeriodEnd   time.Time `json:"period_end" db:"period_end"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
}

// Referral represents a referral code and tracking
type Referral struct {
	ID          uuid.UUID  `json:"id" db:"id"`
	ReferrerID  uuid.UUID  `json:"referrer_id" db:"referrer_id"`
	ReferredID  *uuid.UUID `json:"referred_id,omitempty" db:"referred_id"`
	Code        string     `json:"code" db:"code"`
	Status      string     `json:"status" db:"status"`           // pending, completed, expired
	RewardType  string     `json:"reward_type" db:"reward_type"` // discount, credit, badge
	RewardValue string     `json:"reward_value" db:"reward_value"`
	CompletedAt *time.Time `json:"completed_at,omitempty" db:"completed_at"`
	ExpiresAt   *time.Time `json:"expires_at,omitempty" db:"expires_at"`
	CreatedAt   time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at" db:"updated_at"`
}

// ReferralReward represents a reward for a referral
type ReferralReward struct {
	ID          uuid.UUID  `json:"id" db:"id"`
	ReferralID  uuid.UUID  `json:"referral_id" db:"referral_id"`
	UserID      uuid.UUID  `json:"user_id" db:"user_id"`
	RewardType  string     `json:"reward_type" db:"reward_type"`
	RewardValue string     `json:"reward_value" db:"reward_value"`
	Status      string     `json:"status" db:"status"` // pending, claimed, expired
	ClaimedAt   *time.Time `json:"claimed_at,omitempty" db:"claimed_at"`
	ExpiresAt   *time.Time `json:"expires_at,omitempty" db:"expires_at"`
	CreatedAt   time.Time  `json:"created_at" db:"created_at"`
}

// LeaderboardEntry represents a computed, ranked leaderboard position.
type LeaderboardEntry struct {
	UserID       uuid.UUID `json:"user_id" db:"user_id"`
	DisplayName  string    `json:"display_name,omitempty"`
	Score        int       `json:"score" db:"score"`
	Rank         int       `json:"rank" db:"rank"`
	PreviousRank int       `json:"previous_rank,omitempty"`
}

// ReviewModerateRequest is the payload for moderating a review.
type ReviewModerateRequest struct {
	Status string `json:"status" binding:"required,oneof=pending approved rejected"`
}

// ReviewReplyRequest is the payload for posting a reply to a review.
type ReviewReplyRequest struct {
	Content string `json:"content" binding:"required"`
}

// CommentRequest is the payload for commenting on a social post.
type CommentRequest struct {
	Content  string     `json:"content" binding:"required"`
	ParentID *uuid.UUID `json:"parent_id,omitempty"`
}

// SendNotificationRequest is the payload for dispatching a notification.
type SendNotificationRequest struct {
	UserID    uuid.UUID         `json:"user_id,omitempty"`
	Template  string            `json:"template,omitempty"`
	Type      string            `json:"type" binding:"required"`
	Title     string            `json:"title,omitempty"`
	Message   string            `json:"message,omitempty"`
	Priority  string            `json:"priority,omitempty"`
	Data      map[string]string `json:"data,omitempty"`
	Variables map[string]string `json:"variables,omitempty"`
	Channels  []string          `json:"channels,omitempty"`
	Email     string            `json:"email,omitempty"`
	Phone     string            `json:"phone,omitempty"`
}

// NotificationPreferenceUpdate is the payload for updating a user's preference.
type NotificationPreferenceUpdate struct {
	Type            string `json:"type" binding:"required"`
	EmailEnabled    bool   `json:"email_enabled"`
	PushEnabled     bool   `json:"push_enabled"`
	SMSEnabled      bool   `json:"sms_enabled"`
	InAppEnabled    bool   `json:"in_app_enabled"`
	Frequency       string `json:"frequency,omitempty"`
	QuietHoursStart string `json:"quiet_hours_start,omitempty"`
	QuietHoursEnd   string `json:"quiet_hours_end,omitempty"`
}

// BadgeProgressRequest is the payload for reporting badge progress.
type BadgeProgressRequest struct {
	Progress int `json:"progress"`
}

// ReferralApplyRequest is the payload for applying a referral code.
type ReferralApplyRequest struct {
	Code string `json:"code" binding:"required"`
}

// ReferralCompleteRequest is the payload for completing a referral.
type ReferralCompleteRequest struct {
	OrderID string `json:"order_id,omitempty"`
}

// LeaderboardQuery holds query parameters for leaderboard retrieval.
type LeaderboardQuery struct {
	Period   string `form:"period"`
	Category string `form:"category"`
	Limit    int    `form:"limit"`
}

// ChatMessage represents a message in a chat session
type ChatMessage struct {
	ID        uuid.UUID `json:"id" db:"id"`
	SessionID uuid.UUID `json:"session_id" db:"session_id"`
	UserID    uuid.UUID `json:"user_id" db:"user_id"`
	Content   string    `json:"content" db:"content"`
	Role      string    `json:"role" db:"role"` // user, assistant, system
	Metadata  string    `json:"metadata,omitempty" db:"metadata"` // JSON metadata
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
}

// ChatSession represents a chat session between user and AI
type ChatSession struct {
	ID         uuid.UUID  `json:"id" db:"id"`
	UserID     uuid.UUID  `json:"user_id" db:"user_id"`
	Status     string     `json:"status" db:"status"` // active, closed, escalated
	Title      string     `json:"title,omitempty" db:"title"`
	Context    string     `json:"context,omitempty" db:"context"` // JSON context
	Language   string     `json:"language" db:"language"`
	Metadata   string     `json:"metadata,omitempty" db:"metadata"` // JSON metadata
	CreatedAt  time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at" db:"updated_at"`
	ClosedAt   *time.Time `json:"closed_at,omitempty" db:"closed_at"`
	ClosedBy   *uuid.UUID `json:"closed_by,omitempty" db:"closed_by"`
}

// ChatBot represents an AI chatbot configuration
type ChatBot struct {
	ID           uuid.UUID `json:"id" db:"id"`
	Name         string     `json:"name" db:"name"`
	Description  string     `json:"description,omitempty" db:"description"`
	SystemPrompt string     `json:"system_prompt" db:"system_prompt"`
	Model        string     `json:"model" db:"model"` // e.g., gpt-4, claude-3
	Temperature  float64    `json:"temperature" db:"temperature"`
	MaxTokens    int        `json:"max_tokens" db:"max_tokens"`
	IsActive     bool       `json:"is_active" db:"is_active"`
	Language     string     `json:"language" db:"language"`
	CreatedAt    time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at" db:"updated_at"`
}

// ChatBotIntent represents an intent for the chatbot
type ChatBotIntent struct {
	ID          uuid.UUID `json:"id" db:"id"`
	BotID       uuid.UUID `json:"bot_id" db:"bot_id"`
	Name        string    `json:"name" db:"name"`
	Patterns    []string   `json:"patterns" db:"patterns"` // JSON array of patterns
	Responses   []string   `json:"responses" db:"responses"` // JSON array of responses
	Action      string     `json:"action,omitempty" db:"action"` // optional action to execute
	Parameters  string     `json:"parameters,omitempty" db:"parameters"` // JSON parameters
	Priority    int        `json:"priority" db:"priority"`
	IsActive     bool       `json:"is_active" db:"is_active"`
	CreatedAt    time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at" db:"updated_at"`
}

// ChatBotResponse represents a chatbot response
type ChatBotResponse struct {
	Message      string         `json:"message"`
	Intent       *ChatBotIntent `json:"intent,omitempty"`
	Suggestions  []string       `json:"suggestions,omitempty"`
	Actions      []string       `json:"actions,omitempty"`
	SessionID    uuid.UUID      `json:"session_id"`
	Confidence   float64        `json:"confidence"`
}

// ChatBotTrainRequest represents a request to train the chatbot
type ChatBotTrainRequest struct {
	BotID      uuid.UUID `json:"bot_id" binding:"required"`
	Intents    []ChatBotIntent `json:"intents" binding:"required"`
	Model      string    `json:"model,omitempty"`
	Parameters string    `json:"parameters,omitempty"`
}

// SearchFilter represents filters for engagement search
type SearchFilter struct {
	Query       string
	EntityTypes []string
	UserID      *uuid.UUID
	Status      *string
	Rating      *int
	DateFrom    *time.Time
	DateTo      *time.Time
	Tags        []string
	Page        int
	PageSize    int
	SortBy      string
	SortOrder   string
}

// ============================================================================
// Fraud Detection Models
// ============================================================================

// FraudAlert represents a fraud alert
type FraudAlert struct {
	ID          uuid.UUID  `json:"id" db:"id"`
	EntityType  string     `json:"entity_type" db:"entity_type"` // order, user, payment, review
	EntityID    uuid.UUID  `json:"entity_id" db:"entity_id"`
	RuleID      uuid.UUID  `json:"rule_id" db:"rule_id"`
	Severity    string     `json:"severity" db:"severity"` // low, medium, high, critical
	Status      string     `json:"status" db:"status"`       // open, investigating, resolved, dismissed
	Description string     `json:"description" db:"description"`
	Evidence    string     `json:"evidence,omitempty" db:"evidence"` // JSON evidence
	AssignedTo  *uuid.UUID `json:"assigned_to,omitempty" db:"assigned_to"`
	ResolvedAt  *time.Time `json:"resolved_at,omitempty" db:"resolved_at"`
	ResolvedBy  *uuid.UUID `json:"resolved_by,omitempty" db:"resolved_by"`
	CreatedAt   time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at" db:"updated_at"`
}

// FraudRule represents a fraud detection rule
type FraudRule struct {
	ID          uuid.UUID `json:"id" db:"id"`
	Name        string    `json:"name" db:"name"`
	Description string    `json:"description,omitempty" db:"description"`
	EntityType  string    `json:"entity_type" db:"entity_type"` // order, user, payment, review
	Conditions  string    `json:"conditions" db:"conditions"`   // JSON conditions
	Severity    string    `json:"severity" db:"severity"`       // low, medium, high, critical
	Action      string    `json:"action" db:"action"`           // alert, block, review, flag
	Threshold   float64   `json:"threshold" db:"threshold"`
	IsActive    bool      `json:"is_active" db:"is_active"`
	CreatedAt   time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at" db:"updated_at"`
}

// FraudDetection represents a fraud detection result
type FraudDetection struct {
	AlertID   uuid.UUID `json:"alert_id"`
	RuleID    uuid.UUID `json:"rule_id"`
	Score     float64   `json:"score"`
	RiskLevel string    `json:"risk_level"`
	Action    string    `json:"action"`
	Details   string    `json:"details,omitempty"`
}

// FraudRuleCreateRequest represents a request to create a fraud rule
type FraudRuleCreateRequest struct {
	Name        string  `json:"name" binding:"required"`
	Description string  `json:"description,omitempty"`
	EntityType  string  `json:"entity_type" binding:"required"`
	Conditions  string  `json:"conditions" binding:"required"`
	Severity    string  `json:"severity" binding:"required"`
	Action      string  `json:"action" binding:"required"`
	Threshold   float64 `json:"threshold" binding:"required"`
	IsActive    bool    `json:"is_active"`
}

// ChatBotSessionRequest represents a request to start a chat session
type ChatBotSessionRequest struct {
	BotID     uuid.UUID `json:"bot_id" binding:"required"`
	Title     string    `json:"title,omitempty"`
	Context   string    `json:"context,omitempty"`
	Language  string    `json:"language,omitempty"`
}

// ChatBotMessageRequest represents a request to send a message to the chatbot
type ChatBotMessageRequest struct {
	SessionID uuid.UUID `json:"session_id" binding:"required"`
	Content   string    `json:"content" binding:"required"`
	Language  string    `json:"language,omitempty"`
}

// ============================================================================
// Live Streaming Models
// ============================================================================

type LiveStream struct {
	ID           uuid.UUID  `json:"id" db:"id"`
	HostUserID   uuid.UUID  `json:"host_user_id" db:"host_user_id"`
	Title        string     `json:"title" db:"title"`
	Description  string     `json:"description,omitempty" db:"description"`
	ThumbnailURL string     `json:"thumbnail_url,omitempty" db:"thumbnail_url"`
	StreamKey    string     `json:"stream_key,omitempty" db:"stream_key"`
	PlaybackURL  string     `json:"playback_url,omitempty" db:"playback_url"`
	Status       string     `json:"status" db:"status"`
	Category     string     `json:"category,omitempty" db:"category"`
	ViewerCount  int        `json:"viewer_count" db:"viewer_count"`
	PeakViewers  int        `json:"peak_viewers" db:"peak_viewers"`
	TotalViews   int        `json:"total_views" db:"total_views"`
	StartedAt    *time.Time `json:"started_at,omitempty" db:"started_at"`
	EndedAt      *time.Time `json:"ended_at,omitempty" db:"ended_at"`
	CreatedAt    time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at" db:"updated_at"`
}

type StreamViewer struct {
	ID        uuid.UUID  `json:"id" db:"id"`
	StreamID  uuid.UUID  `json:"stream_id" db:"stream_id"`
	UserID    uuid.UUID  `json:"user_id" db:"user_id"`
	JoinedAt  time.Time  `json:"joined_at" db:"joined_at"`
	LeftAt    *time.Time `json:"left_at,omitempty" db:"left_at"`
	Duration  int        `json:"duration_seconds" db:"duration_seconds"`
	IsActive  bool       `json:"is_active" db:"is_active"`
}

type StreamGift struct {
	ID          uuid.UUID       `json:"id" db:"id"`
	StreamID    uuid.UUID       `json:"stream_id" db:"stream_id"`
	SenderID    uuid.UUID       `json:"sender_id" db:"sender_id"`
	RecipientID *uuid.UUID      `json:"recipient_id,omitempty" db:"recipient_id"`
	GiftType    string          `json:"gift_type" db:"gift_type"`
	Quantity    int             `json:"quantity" db:"quantity"`
	Value       decimal.Decimal `json:"value" db:"value"`
	Message     string          `json:"message,omitempty" db:"message"`
	CreatedAt   time.Time       `json:"created_at" db:"created_at"`
}

type LiveStreamCreateRequest struct {
	Title       string `json:"title" binding:"required"`
	Description string `json:"description,omitempty"`
	Category    string `json:"category,omitempty"`
}

type StreamGiftRequest struct {
	StreamID    uuid.UUID       `json:"stream_id" binding:"required"`
	RecipientID *uuid.UUID      `json:"recipient_id,omitempty"`
	GiftType    string          `json:"gift_type" binding:"required"`
	Quantity    int             `json:"quantity" binding:"required,min=1"`
	Value       decimal.Decimal `json:"value" binding:"required"`
	Message     string          `json:"message,omitempty"`
}

// ============================================================================
// Survey Models
// ============================================================================

type Survey struct {
	ID          uuid.UUID  `json:"id" db:"id"`
	Title       string     `json:"title" db:"title"`
	Description string     `json:"description,omitempty" db:"description"`
	Status      string     `json:"status" db:"status"`
	IsAnonymous bool       `json:"is_anonymous" db:"is_anonymous"`
	CreatedBy   uuid.UUID  `json:"created_by" db:"created_by"`
	CreatedAt   time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at" db:"updated_at"`
}

type SurveyQuestion struct {
	ID           uuid.UUID `json:"id" db:"id"`
	SurveyID     uuid.UUID `json:"survey_id" db:"survey_id"`
	QuestionText string    `json:"question_text" db:"question_text"`
	QuestionType string    `json:"question_type" db:"question_type"`
	Options      string    `json:"options,omitempty" db:"options"`
	IsRequired   bool      `json:"is_required" db:"is_required"`
	Order        int       `json:"order" db:"sort_order"`
}

type SurveyResponse struct {
	ID          uuid.UUID `json:"id" db:"id"`
	SurveyID    uuid.UUID `json:"survey_id" db:"survey_id"`
	UserID      *uuid.UUID `json:"user_id,omitempty" db:"user_id"`
	Answers     string    `json:"answers" db:"answers"`
	CompletedAt *time.Time `json:"completed_at,omitempty" db:"completed_at"`
	CreatedAt   time.Time  `json:"created_at" db:"created_at"`
}

type SurveyCreateRequest struct {
	Title       string                  `json:"title" binding:"required"`
	Description string                  `json:"description,omitempty"`
	IsAnonymous bool                    `json:"is_anonymous"`
	Questions   []SurveyQuestionRequest `json:"questions" binding:"required,min=1"`
}

type SurveyQuestionRequest struct {
	QuestionText string   `json:"question_text" binding:"required"`
	QuestionType string   `json:"question_type" binding:"required"`
	Options      []string `json:"options,omitempty"`
	IsRequired   bool     `json:"is_required"`
	Order        int      `json:"order"`
}

type SurveySubmitRequest struct {
	SurveyID uuid.UUID         `json:"survey_id" binding:"required"`
	Answers  map[string]string `json:"answers" binding:"required"`
}

// ============================================================================
// Growth / Loyalty Models
// ============================================================================

type LoyaltyPoints struct {
	ID        uuid.UUID       `json:"id" db:"id"`
	UserID    uuid.UUID       `json:"user_id" db:"user_id"`
	Points    decimal.Decimal `json:"points" db:"points"`
	Tier      string          `json:"tier" db:"tier"`
	UpdatedAt time.Time       `json:"updated_at" db:"updated_at"`
}

type LoyaltyTransaction struct {
	ID        uuid.UUID       `json:"id" db:"id"`
	UserID    uuid.UUID       `json:"user_id" db:"user_id"`
	Type      string          `json:"type" db:"type"` // EARN, REDEEM, EXPIRE
	Points    decimal.Decimal `json:"points" db:"points"`
	Reference string          `json:"reference,omitempty" db:"reference"`
	CreatedAt time.Time       `json:"created_at" db:"created_at"`
}

type Campaign struct {
	ID            uuid.UUID       `json:"id" db:"id"`
	Name          string          `json:"name" db:"name"`
	Description   string          `json:"description,omitempty" db:"description"`
	Type          string          `json:"type" db:"type"` // DISCOUNT, CASHBACK, FREE_DELIVERY
	Value         decimal.Decimal `json:"value" db:"value"`
	MinOrderValue decimal.Decimal `json:"min_order_value" db:"min_order_value"`
	MaxDiscount   decimal.Decimal `json:"max_discount" db:"max_discount"`
	StartDate     time.Time       `json:"start_date" db:"start_date"`
	EndDate       *time.Time      `json:"end_date,omitempty" db:"end_date"`
	IsActive      bool            `json:"is_active" db:"is_active"`
	CreatedAt     time.Time       `json:"created_at" db:"created_at"`
	UpdatedAt     time.Time       `json:"updated_at" db:"updated_at"`
}

type CampaignResponse struct {
	ID            uuid.UUID       `json:"id"`
	Name          string          `json:"name"`
	Description   string          `json:"description,omitempty"`
	Type          string          `json:"type"`
	Value         decimal.Decimal `json:"value"`
	MinOrderValue decimal.Decimal `json:"min_order_value"`
	MaxDiscount   decimal.Decimal `json:"max_discount"`
	StartDate     time.Time       `json:"start_date"`
	EndDate       *time.Time      `json:"end_date,omitempty"`
	IsActive      bool            `json:"is_active"`
}

// ============================================================================
// Support Chat Models
// ============================================================================

type SupportTicket struct {
	ID          uuid.UUID  `json:"id" db:"id"`
	UserID      uuid.UUID  `json:"user_id" db:"user_id"`
	Subject     string     `json:"subject" db:"subject"`
	Description string     `json:"description" db:"description"`
	Status      string     `json:"status" db:"status"` // OPEN, PENDING, RESOLVED, CLOSED
	Priority    string     `json:"priority" db:"priority"`
	AssignedTo  *uuid.UUID `json:"assigned_to,omitempty" db:"assigned_to"`
	CreatedAt   time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at" db:"updated_at"`
	ResolvedAt  *time.Time `json:"resolved_at,omitempty" db:"resolved_at"`
}

type SupportMessage struct {
	ID        uuid.UUID `json:"id" db:"id"`
	TicketID  uuid.UUID `json:"ticket_id" db:"ticket_id"`
	SenderID  uuid.UUID `json:"sender_id" db:"sender_id"`
	Message   string    `json:"message" db:"message"`
	IsAdmin   bool      `json:"is_admin" db:"is_admin"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}
