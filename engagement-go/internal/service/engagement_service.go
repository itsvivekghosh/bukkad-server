package service

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/bhukkad/engagement-go/internal/model"
	"github.com/bhukkad/engagement-go/internal/repository"
	"github.com/bhukkad/platform-go/v2/kafka"
	"github.com/bhukkad/platform-go/v2/observability/logging"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/shopspring/decimal"
)

// NotificationMessage is a fully rendered, channel-agnostic notification.
type NotificationMessage struct {
	Channel   string
	Recipient string
	Subject   string
	Body      string
}

// NotificationSender delivers a rendered notification over a single channel.
type NotificationSender interface {
	Send(ctx context.Context, msg NotificationMessage) error
}

// LogNotificationSender is the default sender: it records the dispatch in the
// application log. Production wiring swaps in FCM/SES/Twilio adapters.
type LogNotificationSender struct {
	channel string
	logger  *logging.Logger
}

func NewLogNotificationSender(channel string, logger *logging.Logger) *LogNotificationSender {
	return &LogNotificationSender{channel: channel, logger: logger}
}

func (l *LogNotificationSender) Send(ctx context.Context, msg NotificationMessage) error {
	if l.logger != nil {
		l.logger.WithUserID(msg.Recipient).Info("notification dispatched",
			"channel", l.channel, "subject", msg.Subject)
	}
	return nil
}

// DefaultNotificationSenders builds a sender set for every supported channel.
// Each channel uses a real HTTP integration when its endpoint/credentials are
// configured via env, otherwise it falls back to log-only delivery.
func DefaultNotificationSenders(logger *logging.Logger) map[string]NotificationSender {
	return map[string]NotificationSender{
		"push":   NewHTTPNotificationSender("push", os.Getenv("FCM_ENDPOINT"), logger),
		"email":  NewHTTPNotificationSender("email", os.Getenv("SES_ENDPOINT"), logger),
		"sms":    NewHTTPNotificationSender("sms", os.Getenv("TWILIO_ENDPOINT"), logger),
		"in_app": NewLogNotificationSender("in_app", logger),
	}
}

// HTTPNotificationSender delivers a notification by POSTing JSON to a configured
// endpoint (FCM/SES/Twilio). If no endpoint is configured it falls back to logging.
type HTTPNotificationSender struct {
	channel  string
	endpoint string
	logger   *logging.Logger
	client   *http.Client
}

func NewHTTPNotificationSender(channel, endpoint string, logger *logging.Logger) *HTTPNotificationSender {
	return &HTTPNotificationSender{
		channel:  channel,
		endpoint: endpoint,
		logger:   logger,
		client:   &http.Client{Timeout: 10 * time.Second},
	}
}

func (h *HTTPNotificationSender) Send(ctx context.Context, msg NotificationMessage) error {
	if h.endpoint == "" {
		// No endpoint configured: fall back to structured logging.
		if h.logger != nil {
			h.logger.WithUserID(msg.Recipient).Info("notification dispatched (log fallback)",
				"channel", h.channel, "subject", msg.Subject)
		}
		return nil
	}
	payload, _ := json.Marshal(map[string]interface{}{
		"channel":   h.channel,
		"recipient": msg.Recipient,
		"subject":   msg.Subject,
		"body":      msg.Body,
	})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, h.endpoint, bytes.NewReader(payload))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	if key := os.Getenv("NOTIFICATION_API_KEY"); key != "" {
		req.Header.Set("Authorization", "Bearer "+key)
	}
	resp, err := h.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return fmt.Errorf("notification delivery failed: status %d", resp.StatusCode)
	}
	return nil
}

type EngagementService struct {
	reviewRepo       *repository.ReviewRepository
	socialRepo       *repository.SocialRepository
	notificationRepo *repository.NotificationRepository
	gamificationRepo *repository.GamificationRepository
	referralRepo     *repository.ReferralRepository
	fraudRepo        *repository.FraudRepository
	liveStreamRepo   *repository.LiveStreamRepository
	surveyRepo       *repository.SurveyRepository
	growthRepo       *repository.GrowthRepository
	supportRepo      *repository.SupportRepository
	kafkaProducer    *kafka.Producer
	logger           *logging.Logger
	senders          map[string]NotificationSender
}

func NewEngagementService(
	reviewRepo *repository.ReviewRepository,
	socialRepo *repository.SocialRepository,
	notificationRepo *repository.NotificationRepository,
	gamificationRepo *repository.GamificationRepository,
	referralRepo *repository.ReferralRepository,
	fraudRepo *repository.FraudRepository,
	liveStreamRepo *repository.LiveStreamRepository,
	surveyRepo *repository.SurveyRepository,
	growthRepo *repository.GrowthRepository,
	supportRepo *repository.SupportRepository,
	kafkaProducer *kafka.Producer,
	logger *logging.Logger,
) *EngagementService {
	return NewEngagementServiceWithSenders(
		reviewRepo, socialRepo, notificationRepo, gamificationRepo, referralRepo, fraudRepo, liveStreamRepo, surveyRepo, growthRepo, supportRepo,
		kafkaProducer, logger, DefaultNotificationSenders(logger),
	)
}

// NewEngagementServiceWithSenders is the constructor-injection entry point that
// accepts an explicit sender registry.
func NewEngagementServiceWithSenders(
	reviewRepo *repository.ReviewRepository,
	socialRepo *repository.SocialRepository,
	notificationRepo *repository.NotificationRepository,
	gamificationRepo *repository.GamificationRepository,
	referralRepo *repository.ReferralRepository,
	fraudRepo *repository.FraudRepository,
	liveStreamRepo *repository.LiveStreamRepository,
	surveyRepo *repository.SurveyRepository,
	growthRepo *repository.GrowthRepository,
	supportRepo *repository.SupportRepository,
	kafkaProducer *kafka.Producer,
	logger *logging.Logger,
	senders map[string]NotificationSender,
) *EngagementService {
	return &EngagementService{
		reviewRepo:       reviewRepo,
		socialRepo:       socialRepo,
		notificationRepo: notificationRepo,
		gamificationRepo: gamificationRepo,
		referralRepo:     referralRepo,
		fraudRepo:        fraudRepo,
		liveStreamRepo:   liveStreamRepo,
		surveyRepo:       surveyRepo,
		growthRepo:       growthRepo,
		supportRepo:      supportRepo,
		kafkaProducer:    kafkaProducer,
		logger:           logger,
		senders:          senders,
	}
}

// Review operations
func (s *EngagementService) CreateReview(ctx context.Context, review *model.Review) error {
	review.ID = uuid.New()
	review.CreatedAt = time.Now()
	review.UpdatedAt = time.Now()
	review.Status = "pending"
	review.HelpfulCount = 0

	if err := s.reviewRepo.CreateReview(ctx, review); err != nil {
		return err
	}

	s.publishEvent(ctx, "review.created", review.UserID.String(), map[string]interface{}{
		"review_id":   review.ID.String(),
		"entity_type": review.EntityType,
		"entity_id":   review.EntityID.String(),
		"rating":      review.Rating,
	})

	return nil
}

func (s *EngagementService) GetReview(ctx context.Context, id uuid.UUID) (*model.Review, error) {
	return s.reviewRepo.GetReviewByID(ctx, id)
}

func (s *EngagementService) GetReviewsByEntity(ctx context.Context, entityType string, entityID uuid.UUID, filter model.SearchFilter) ([]*model.Review, int64, error) {
	return s.reviewRepo.GetReviewsByEntity(ctx, entityType, entityID, filter)
}

// Social operations
func (s *EngagementService) CreatePost(ctx context.Context, post *model.SocialPost) error {
	post.ID = uuid.New()
	post.CreatedAt = time.Now()
	post.UpdatedAt = time.Now()
	post.LikesCount = 0
	post.CommentsCount = 0
	post.SharesCount = 0

	if err := s.socialRepo.CreatePost(ctx, post); err != nil {
		return err
	}

	s.publishEvent(ctx, "post.created", post.UserID.String(), map[string]interface{}{
		"post_id": post.ID.String(),
		"tags":    post.Tags,
	})

	return nil
}

func (s *EngagementService) GetPost(ctx context.Context, id uuid.UUID) (*model.SocialPost, error) {
	return s.socialRepo.GetPostByID(ctx, id)
}

func (s *EngagementService) GetFeed(ctx context.Context, userID uuid.UUID, filter model.SearchFilter) ([]*model.SocialPost, int64, error) {
	return s.socialRepo.GetFeed(ctx, userID, filter)
}

// Notification operations
func (s *EngagementService) CreateNotification(ctx context.Context, notification *model.Notification) error {
	notification.ID = uuid.New()
	notification.CreatedAt = time.Now()
	notification.IsRead = false

	if err := s.notificationRepo.CreateNotification(ctx, notification); err != nil {
		return err
	}

	// Dispatch via configured channel senders (FCM/SES/Twilio/log fallback).
	s.publishEvent(ctx, "notification.created", notification.UserID.String(), map[string]interface{}{
		"notification_id": notification.ID.String(),
		"type":            notification.Type,
		"priority":        notification.Priority,
	})

	return nil
}

func (s *EngagementService) GetNotifications(ctx context.Context, userID uuid.UUID, filter model.SearchFilter) ([]*model.Notification, int64, error) {
	return s.notificationRepo.GetNotifications(ctx, userID, filter)
}

func (s *EngagementService) MarkNotificationRead(ctx context.Context, notificationID uuid.UUID, userID uuid.UUID) error {
	return s.notificationRepo.MarkAsRead(ctx, notificationID, userID)
}

// Gamification operations
func (s *EngagementService) GetBadges(ctx context.Context) ([]*model.Badge, error) {
	return s.gamificationRepo.GetBadges(ctx)
}

func (s *EngagementService) GetUserBadges(ctx context.Context, userID uuid.UUID) ([]*model.UserBadge, error) {
	return s.gamificationRepo.GetUserBadges(ctx, userID)
}

func (s *EngagementService) GetLeaderboard(ctx context.Context, period, category string, filter model.SearchFilter) ([]*model.Leaderboard, int64, error) {
	return s.gamificationRepo.GetLeaderboard(ctx, period, category, filter)
}

// Referral operations
func (s *EngagementService) CreateReferral(ctx context.Context, referral *model.Referral) error {
	referral.ID = uuid.New()
	referral.CreatedAt = time.Now()
	referral.UpdatedAt = time.Now()
	referral.Status = "pending"

	if err := s.referralRepo.CreateReferral(ctx, referral); err != nil {
		return err
	}

	s.publishEvent(ctx, "referral.created", referral.ReferrerID.String(), map[string]interface{}{
		"referral_id": referral.ID.String(),
		"code":        referral.Code,
	})

	return nil
}

func (s *EngagementService) GetReferralByCode(ctx context.Context, code string) (*model.Referral, error) {
	return s.referralRepo.GetReferralByCode(ctx, code)
}

// Event publishing
func (s *EngagementService) publishEvent(ctx context.Context, eventType, userID string, metadata map[string]interface{}) {
	event := map[string]interface{}{
		"event_type": eventType,
		"user_id":    userID,
		"timestamp":  time.Now().UTC(),
		"metadata":   metadata,
	}
	s.kafkaProducer.WriteJSON(ctx, userID, event)
}

// ---- Pure domain helpers (unit tested) ----

// RenderTemplate substitutes {{key}} placeholders in tmpl with values from vars.
// Unknown placeholders are left untouched.
func RenderTemplate(tmpl string, vars map[string]string) string {
	if tmpl == "" || len(vars) == 0 {
		return tmpl
	}
	pairs := make([]string, 0, len(vars)*2)
	for k, v := range vars {
		pairs = append(pairs, "{{"+k+"}}", v)
	}
	return strings.NewReplacer(pairs...).Replace(tmpl)
}

// BadgeTierForPoints returns the gamification tier for a lifetime point total.
func BadgeTierForPoints(points int) string {
	switch {
	case points >= 5000:
		return "diamond"
	case points >= 2500:
		return "platinum"
	case points >= 1000:
		return "gold"
	case points >= 500:
		return "silver"
	case points >= 100:
		return "bronze"
	default:
		return "none"
	}
}

// RankLeaderboard sorts entries by score descending and assigns competition
// ranking (1, 2, 2, 4). Ties are ordered deterministically by user ID.
func RankLeaderboard(entries []*model.LeaderboardEntry) []*model.LeaderboardEntry {
	sorted := make([]*model.LeaderboardEntry, len(entries))
	copy(sorted, entries)

	sort.SliceStable(sorted, func(i, j int) bool {
		if sorted[i].Score == sorted[j].Score {
			return sorted[i].UserID.String() < sorted[j].UserID.String()
		}
		return sorted[i].Score > sorted[j].Score
	})

	rank := 0
	var prevScore int
	havePrev := false
	for i, entry := range sorted {
		if !havePrev || entry.Score != prevScore {
			rank = i + 1
			prevScore = entry.Score
			havePrev = true
		}
		entry.Rank = rank
	}
	return sorted
}

// LeaderboardPeriodBounds returns the [start, end) window for a leaderboard period.
func LeaderboardPeriodBounds(period string, now time.Time) (time.Time, time.Time) {
	now = now.UTC()
	switch strings.ToLower(period) {
	case "daily":
		start := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
		return start, start.AddDate(0, 0, 1)
	case "weekly":
		weekday := int(now.Weekday())
		if weekday == 0 {
			weekday = 7
		}
		start := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC).AddDate(0, 0, -(weekday - 1))
		return start, start.AddDate(0, 0, 7)
	case "monthly":
		start := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)
		return start, start.AddDate(0, 1, 0)
	default:
		return time.Time{}, now.AddDate(100, 0, 0)
	}
}

// CalculateReferralPayout computes percent% of base, rounded to 2 decimals.
func CalculateReferralPayout(base decimal.Decimal, percent decimal.Decimal) decimal.Decimal {
	return base.Mul(percent).Div(decimal.NewFromInt(100)).Round(2)
}

func badgeThreshold(criteria string, fallback int) int {
	criteria = strings.TrimSpace(criteria)
	if criteria == "" {
		return fallback
	}
	var parsed map[string]interface{}
	if err := json.Unmarshal([]byte(criteria), &parsed); err == nil {
		for _, key := range []string{"threshold", "target", "count", "required", "points"} {
			if raw, ok := parsed[key]; ok {
				switch v := raw.(type) {
				case float64:
					return int(v)
				case string:
					if i, err := strconv.Atoi(v); err == nil {
						return i
					}
				}
			}
		}
	}
	if i, err := strconv.Atoi(criteria); err == nil {
		return i
	}
	return fallback
}

// NormalizeReferralCode trims and upper-cases a referral code.
func NormalizeReferralCode(code string) string {
	return strings.ToUpper(strings.TrimSpace(code))
}

func defaultPriority(priority string) string {
	switch strings.ToLower(priority) {
	case "low", "normal", "high", "urgent":
		return strings.ToLower(priority)
	default:
		return "normal"
	}
}

func channelEnabled(pref *model.NotificationPreference, channel string) bool {
	switch channel {
	case "email":
		return pref.EmailEnabled
	case "push":
		return pref.PushEnabled
	case "sms":
		return pref.SMSEnabled
	case "in_app":
		return pref.InAppEnabled
	default:
		return false
	}
}

func recipientFor(channel string, req *model.SendNotificationRequest) string {
	switch channel {
	case "email":
		return req.Email
	case "sms":
		return req.Phone
	default:
		return req.UserID.String()
	}
}

func (s *EngagementService) senderFor(channel string) NotificationSender {
	if s.senders == nil {
		return nil
	}
	return s.senders[channel]
}

// ============================================================================
// Fraud Detection Operations
// ============================================================================

func (s *EngagementService) CreateFraudAlert(ctx context.Context, alert *model.FraudAlert) error {
	alert.ID = uuid.New()
	alert.Status = "open"
	alert.CreatedAt = time.Now()
	alert.UpdatedAt = time.Now()

	if err := s.fraudRepo.CreateFraudAlert(ctx, alert); err != nil {
		return err
	}

	s.publishEvent(ctx, "fraud.alert_created", alert.EntityID.String(), map[string]interface{}{
		"alert_id":   alert.ID.String(),
		"entity_type": alert.EntityType,
		"entity_id":   alert.EntityID.String(),
		"severity":    alert.Severity,
		"rule_id":     alert.RuleID.String(),
	})

	return nil
}

func (s *EngagementService) GetFraudAlert(ctx context.Context, id uuid.UUID) (*model.FraudAlert, error) {
	return s.fraudRepo.GetFraudAlert(ctx, id)
}

func (s *EngagementService) ListFraudAlerts(ctx context.Context, entityType, status string, filter model.SearchFilter) ([]*model.FraudAlert, int64, error) {
	return s.fraudRepo.ListFraudAlerts(ctx, entityType, status, filter)
}

func (s *EngagementService) UpdateFraudAlert(ctx context.Context, alert *model.FraudAlert) error {
	alert.UpdatedAt = time.Now()
	return s.fraudRepo.UpdateFraudAlert(ctx, alert)
}

func (s *EngagementService) ResolveFraudAlert(ctx context.Context, id uuid.UUID, resolvedBy uuid.UUID, resolution string) error {
	alert, err := s.fraudRepo.GetFraudAlert(ctx, id)
	if err != nil {
		return err
	}
	if alert == nil {
		return fmt.Errorf("fraud alert not found")
	}

	alert.Status = "resolved"
	alert.ResolvedAt = &time.Time{}
	*alert.ResolvedAt = time.Now()
	alert.ResolvedBy = &resolvedBy
	alert.Description = alert.Description + "\nResolution: " + resolution
	alert.UpdatedAt = time.Now()

	if err := s.fraudRepo.UpdateFraudAlert(ctx, alert); err != nil {
		return err
	}

	s.publishEvent(ctx, "fraud.alert_resolved", alert.EntityID.String(), map[string]interface{}{
		"alert_id":    alert.ID.String(),
		"resolved_by": resolvedBy.String(),
		"resolution":  resolution,
	})

	return nil
}

// Fraud Rule operations
func (s *EngagementService) CreateFraudRule(ctx context.Context, rule *model.FraudRule) error {
	rule.ID = uuid.New()
	rule.CreatedAt = time.Now()
	rule.UpdatedAt = time.Now()
	return s.fraudRepo.CreateFraudRule(ctx, rule)
}

func (s *EngagementService) GetFraudRule(ctx context.Context, id uuid.UUID) (*model.FraudRule, error) {
	return s.fraudRepo.GetFraudRule(ctx, id)
}

func (s *EngagementService) ListFraudRules(ctx context.Context, entityType string, activeOnly bool) ([]*model.FraudRule, error) {
	return s.fraudRepo.ListFraudRules(ctx, entityType, activeOnly)
}

func (s *EngagementService) UpdateFraudRule(ctx context.Context, rule *model.FraudRule) error {
	rule.UpdatedAt = time.Now()
	return s.fraudRepo.UpdateFraudRule(ctx, rule)
}

func (s *EngagementService) DeleteFraudRule(ctx context.Context, id uuid.UUID) error {
	return s.fraudRepo.DeleteFraudRule(ctx, id)
}

// EvaluateFraud evaluates an entity against fraud rules
func (s *EngagementService) EvaluateFraud(ctx context.Context, entityType string, entityID uuid.UUID, metadata map[string]interface{}) (*model.FraudDetection, error) {
	rules, err := s.ListFraudRules(ctx, entityType, true)
	if err != nil {
		return nil, err
	}

	for _, rule := range rules {
		// In production, evaluate rule conditions against metadata
		// For now, return a basic detection
		detection := &model.FraudDetection{
			AlertID:   uuid.New(),
			RuleID:    rule.ID,
			Score:     rule.Threshold,
			RiskLevel: rule.Severity,
			Action:    rule.Action,
			Details:   fmt.Sprintf("Rule '%s' triggered", rule.Name),
		}

		// Create alert
		alert := &model.FraudAlert{
			EntityType:  entityType,
			EntityID:    entityID,
			RuleID:      rule.ID,
			Severity:    rule.Severity,
			Status:      "open",
			Description: fmt.Sprintf("Fraud rule '%s' triggered", rule.Name),
			Evidence:    metadataToJSON(metadata),
		}
		s.CreateFraudAlert(ctx, alert)

		return detection, nil
	}

	return nil, nil
}

func metadataToJSON(metadata map[string]interface{}) string {
	data, _ := json.Marshal(metadata)
	return string(data)
}

// ---- Review moderation ----

// ModerateReview transitions a review to pending, approved, or rejected.
func (s *EngagementService) ModerateReview(ctx context.Context, id uuid.UUID, status string) error {
	switch status {
	case "pending", "approved", "rejected":
	default:
		return fmt.Errorf("invalid moderation status %q", status)
	}
	if err := s.reviewRepo.UpdateReviewStatus(ctx, id, status); err != nil {
		return err
	}
	s.publishEvent(ctx, "review.moderated", id.String(), map[string]interface{}{"status": status})
	return nil
}

// MarkReviewHelpful increments the helpful counter for a review.
func (s *EngagementService) MarkReviewHelpful(ctx context.Context, id uuid.UUID) error {
	return s.reviewRepo.IncrementHelpfulCount(ctx, id)
}

// PostReviewReply attaches an owner reply to a review.
func (s *EngagementService) PostReviewReply(ctx context.Context, reviewID, userID uuid.UUID, content string) (*model.ReviewReply, error) {
	content = strings.TrimSpace(content)
	if content == "" {
		return nil, fmt.Errorf("reply content is required")
	}
	reply := &model.ReviewReply{
		ID:        uuid.New(),
		ReviewID:  reviewID,
		UserID:    userID,
		Content:   content,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	if err := s.reviewRepo.CreateReviewReply(ctx, reply); err != nil {
		return nil, err
	}
	s.publishEvent(ctx, "review.reply_created", reviewID.String(), map[string]interface{}{"reply_id": reply.ID.String()})
	return reply, nil
}

func (s *EngagementService) GetReviewReplies(ctx context.Context, reviewID uuid.UUID) ([]*model.ReviewReply, error) {
	return s.reviewRepo.GetReviewReplies(ctx, reviewID)
}

func (s *EngagementService) ListReviewsForModeration(ctx context.Context, status string, filter model.SearchFilter) ([]*model.Review, int64, error) {
	return s.reviewRepo.ListReviewsForModeration(ctx, status, filter)
}

// ---- Social comments and likes ----

// CreateComment adds a comment (optionally a reply) to a post.
func (s *EngagementService) CreateComment(ctx context.Context, postID, userID uuid.UUID, content string, parentID *uuid.UUID) (*model.SocialComment, error) {
	content = strings.TrimSpace(content)
	if content == "" {
		return nil, fmt.Errorf("comment content is required")
	}
	comment := &model.SocialComment{
		ID:        uuid.New(),
		PostID:    postID,
		UserID:    userID,
		Content:   content,
		ParentID:  parentID,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	if err := s.socialRepo.CreateComment(ctx, comment); err != nil {
		return nil, err
	}
	if err := s.socialRepo.UpdatePostCounters(ctx, postID, 0, 1); err != nil && s.logger != nil {
		s.logger.Error("failed to increment comment counter", "post_id", postID.String())
	}
	s.publishEvent(ctx, "post.comment_created", postID.String(), map[string]interface{}{"comment_id": comment.ID.String()})
	return comment, nil
}

func (s *EngagementService) GetComments(ctx context.Context, postID uuid.UUID, filter model.SearchFilter) ([]*model.SocialComment, int64, error) {
	return s.socialRepo.GetComments(ctx, postID, filter)
}

// ToggleLike adds or removes a like for the current user and returns the new state.
func (s *EngagementService) ToggleLike(ctx context.Context, userID uuid.UUID, entityType string, entityID uuid.UUID) (bool, error) {
	exists, err := s.socialRepo.HasLike(ctx, userID, entityType, entityID)
	if err != nil {
		return false, err
	}
	if exists {
		if err := s.socialRepo.RemoveLike(ctx, userID, entityType, entityID); err != nil {
			return false, err
		}
		if entityType == "post" {
			s.socialRepo.UpdatePostCounters(ctx, entityID, -1, 0)
		}
		return false, nil
	}
	like := &model.SocialLike{
		ID:         uuid.New(),
		UserID:     userID,
		EntityType: entityType,
		EntityID:   entityID,
		CreatedAt:  time.Now(),
	}
	if err := s.socialRepo.AddLike(ctx, like); err != nil {
		return false, err
	}
	if entityType == "post" {
		s.socialRepo.UpdatePostCounters(ctx, entityID, 1, 0)
	}
	s.publishEvent(ctx, "post.liked", entityID.String(), map[string]interface{}{"user_id": userID.String()})
	return true, nil
}

// ---- Notifications with templates and preferences ----

// SendNotification renders a template, honours user channel preferences, records
// an in-app notification, and dispatches through every enabled channel.
func (s *EngagementService) SendNotification(ctx context.Context, req *model.SendNotificationRequest) (*model.Notification, error) {
	if req.UserID == uuid.Nil {
		return nil, fmt.Errorf("user id is required")
	}

	channels := req.Channels
	subject := req.Title
	body := req.Message

	if req.Template != "" {
		tmpl, err := s.notificationRepo.GetTemplateByName(ctx, req.Template)
		if err != nil {
			return nil, fmt.Errorf("notification template %q not found", req.Template)
		}
		subject = RenderTemplate(tmpl.Subject, req.Variables)
		body = RenderTemplate(tmpl.Body, req.Variables)
		if len(channels) == 0 {
			channels = tmpl.Channels
		}
	}
	if len(channels) == 0 {
		channels = []string{"in_app"}
	}

	enabled, err := s.resolveChannels(ctx, req.UserID, req.Type, channels)
	if err != nil {
		return nil, err
	}

	notification := &model.Notification{
		ID:        uuid.New(),
		UserID:    req.UserID,
		Type:      req.Type,
		Title:     subject,
		Message:   body,
		IsRead:    false,
		Priority:  defaultPriority(req.Priority),
		Channels:  enabled,
		CreatedAt: time.Now(),
	}
	if len(req.Data) > 0 {
		if encoded, err := json.Marshal(req.Data); err == nil {
			notification.Data = string(encoded)
		}
	}

	if err := s.notificationRepo.CreateNotification(ctx, notification); err != nil {
		return nil, err
	}

	var sendErr error
	for _, channel := range enabled {
		sender := s.senderFor(channel)
		if sender == nil {
			continue
		}
		recipient := recipientFor(channel, req)
		if recipient == "" {
			continue
		}
		if err := sender.Send(ctx, NotificationMessage{
			Channel:   channel,
			Recipient: recipient,
			Subject:   subject,
			Body:      body,
		}); err != nil {
			sendErr = err
			if s.logger != nil {
				s.logger.Error("notification channel failed", "channel", channel)
			}
		}
	}

	if err := s.notificationRepo.MarkSent(ctx, notification.ID); err != nil && s.logger != nil {
		s.logger.Error("failed to mark notification sent", "notification_id", notification.ID.String())
	}

	s.publishEvent(ctx, "notification.sent", req.UserID.String(), map[string]interface{}{
		"notification_id": notification.ID.String(),
		"type":            req.Type,
		"channels":        enabled,
	})

	return notification, sendErr
}

func (s *EngagementService) resolveChannels(ctx context.Context, userID uuid.UUID, notifType string, requested []string) ([]string, error) {
	pref, err := s.notificationRepo.GetPreference(ctx, userID, notifType)
	if err != nil {
		if err == pgx.ErrNoRows {
			return requested, nil
		}
		return nil, err
	}
	if pref.Frequency == "never" {
		return []string{}, nil
	}
	enabled := make([]string, 0, len(requested))
	for _, channel := range requested {
		if channelEnabled(pref, channel) {
			enabled = append(enabled, channel)
		}
	}
	return enabled, nil
}

func (s *EngagementService) ListTemplates(ctx context.Context) ([]*model.NotificationTemplate, error) {
	return s.notificationRepo.ListTemplates(ctx)
}

func (s *EngagementService) ListPreferences(ctx context.Context, userID uuid.UUID) ([]*model.NotificationPreference, error) {
	return s.notificationRepo.ListPreferences(ctx, userID)
}

func (s *EngagementService) UpdatePreference(ctx context.Context, userID uuid.UUID, req *model.NotificationPreferenceUpdate) (*model.NotificationPreference, error) {
	frequency := req.Frequency
	if frequency == "" {
		frequency = "immediate"
	}
	pref := &model.NotificationPreference{
		ID:              uuid.New(),
		UserID:          userID,
		Type:            req.Type,
		EmailEnabled:    req.EmailEnabled,
		PushEnabled:     req.PushEnabled,
		SMSEnabled:      req.SMSEnabled,
		InAppEnabled:    req.InAppEnabled,
		Frequency:       frequency,
		QuietHoursStart: req.QuietHoursStart,
		QuietHoursEnd:   req.QuietHoursEnd,
		CreatedAt:       time.Now(),
		UpdatedAt:       time.Now(),
	}
	if err := s.notificationRepo.UpsertPreference(ctx, pref); err != nil {
		return nil, err
	}
	return pref, nil
}

func (s *EngagementService) CountUnreadNotifications(ctx context.Context, userID uuid.UUID) (int64, error) {
	return s.notificationRepo.CountUnread(ctx, userID)
}

// ---- Badges ----

// AwardBadge grants a badge to a user. It is idempotent: an already-earned badge
// is returned unchanged.
func (s *EngagementService) AwardBadge(ctx context.Context, userID, badgeID uuid.UUID) (*model.UserBadge, error) {
	badge, err := s.gamificationRepo.GetBadgeByID(ctx, badgeID)
	if err != nil {
		return nil, fmt.Errorf("badge not found")
	}
	if !badge.IsActive {
		return nil, fmt.Errorf("badge is not active")
	}

	existing, err := s.gamificationRepo.GetUserBadge(ctx, userID, badgeID)
	if err == nil && existing.EarnedAt != nil {
		return existing, nil
	}

	now := time.Now()
	userBadge := existing
	if userBadge == nil {
		userBadge = &model.UserBadge{ID: uuid.New(), UserID: userID, BadgeID: badgeID, CreatedAt: now}
	}
	if userBadge.Progress < badge.Points {
		userBadge.Progress = badge.Points
	}
	userBadge.EarnedAt = &now

	if err := s.gamificationRepo.UpsertUserBadge(ctx, userBadge); err != nil {
		return nil, err
	}
	s.publishEvent(ctx, "badge.awarded", userID.String(), map[string]interface{}{
		"badge_id": badgeID.String(),
		"points":   badge.Points,
	})
	return userBadge, nil
}

// UpdateBadgeProgress records progress and auto-awards the badge when the
// configured threshold is reached.
func (s *EngagementService) UpdateBadgeProgress(ctx context.Context, userID, badgeID uuid.UUID, progress int) (*model.UserBadge, error) {
	if progress < 0 {
		return nil, fmt.Errorf("progress must be non-negative")
	}
	badge, err := s.gamificationRepo.GetBadgeByID(ctx, badgeID)
	if err != nil {
		return nil, fmt.Errorf("badge not found")
	}

	existing, err := s.gamificationRepo.GetUserBadge(ctx, userID, badgeID)
	if err == nil && existing.EarnedAt != nil {
		return existing, nil
	}

	threshold := badgeThreshold(badge.Criteria, badge.Points)
	now := time.Now()
	userBadge := existing
	if userBadge == nil {
		userBadge = &model.UserBadge{ID: uuid.New(), UserID: userID, BadgeID: badgeID, CreatedAt: now}
	}
	userBadge.Progress = progress
	awarded := threshold > 0 && progress >= threshold
	if awarded {
		userBadge.EarnedAt = &now
	}

	if err := s.gamificationRepo.UpsertUserBadge(ctx, userBadge); err != nil {
		return nil, err
	}
	if awarded {
		s.publishEvent(ctx, "badge.awarded", userID.String(), map[string]interface{}{
			"badge_id": badgeID.String(),
			"progress": progress,
		})
	}
	return userBadge, nil
}

// ComputeLeaderboard aggregates a category over a period, ranks the entries, and
// persists the resulting leaderboard rows.
func (s *EngagementService) ComputeLeaderboard(ctx context.Context, period, category string, limit int) ([]model.LeaderboardEntry, error) {
	if period == "" {
		period = "weekly"
	}
	if category == "" {
		category = "reviews"
	}
	start, end := LeaderboardPeriodBounds(period, time.Now())

	entries, err := s.gamificationRepo.AggregateLeaderboard(ctx, category, start, end)
	if err != nil {
		return nil, err
	}
	ranked := RankLeaderboard(entries)
	if limit > 0 && len(ranked) > limit {
		ranked = ranked[:limit]
	}

	now := time.Now()
	for _, entry := range ranked {
		row := &model.Leaderboard{
			ID:          uuid.New(),
			UserID:      entry.UserID,
			Period:      period,
			Category:    category,
			Score:       entry.Score,
			Rank:        entry.Rank,
			PeriodStart: start,
			PeriodEnd:   end,
			CreatedAt:   now,
		}
		if err := s.gamificationRepo.UpsertLeaderboard(ctx, row); err != nil && s.logger != nil {
			s.logger.Error("failed to persist leaderboard entry", "user_id", entry.UserID.String())
		}
	}

	result := make([]model.LeaderboardEntry, len(ranked))
	for i, entry := range ranked {
		result[i] = *entry
	}
	return result, nil
}

// ---- Referral attribution and rewards ----

// ApplyReferral binds a new user to a referral code and records the apply reward.
func (s *EngagementService) ApplyReferral(ctx context.Context, referredID uuid.UUID, code string) (*model.Referral, error) {
	code = NormalizeReferralCode(code)
	if code == "" {
		return nil, fmt.Errorf("referral code is required")
	}

	referral, err := s.referralRepo.GetReferralByCode(ctx, code)
	if err != nil {
		return nil, fmt.Errorf("invalid referral code")
	}
	if referral.ReferrerID == referredID {
		return nil, fmt.Errorf("cannot use your own referral code")
	}
	if referral.ReferredID != nil {
		return nil, fmt.Errorf("referral code already used")
	}
	if referral.Status != "pending" {
		return nil, fmt.Errorf("referral code is not available")
	}

	if err := s.referralRepo.UpdateReferralReferred(ctx, referral.ID, referredID); err != nil {
		return nil, err
	}
	referral.ReferredID = &referredID

	reward := &model.ReferralReward{
		ID:          uuid.New(),
		ReferralID:  referral.ID,
		UserID:      referral.ReferrerID,
		RewardType:  "apply",
		RewardValue: referral.RewardValue,
		Status:      "pending",
		CreatedAt:   time.Now(),
	}
	if err := s.referralRepo.CreateReferralReward(ctx, reward); err != nil {
		return nil, err
	}

	s.publishEvent(ctx, "referral.applied", referredID.String(), map[string]interface{}{
		"referral_id": referral.ID.String(),
		"code":        code,
	})
	return referral, nil
}

// CompleteReferral marks a referral complete and pays out the completion reward.
// The payout amount is computed with decimal arithmetic.
func (s *EngagementService) CompleteReferral(ctx context.Context, referredID uuid.UUID, orderID string) (*model.ReferralReward, error) {
	referral, err := s.referralRepo.GetReferralByReferredID(ctx, referredID)
	if err != nil {
		return nil, fmt.Errorf("referral not found")
	}
	if referral.Status == "completed" {
		return nil, fmt.Errorf("referral already completed")
	}

	if err := s.referralRepo.CompleteReferral(ctx, referral.ID); err != nil {
		return nil, err
	}

	base := decimal.Zero
	if parsed, err := decimal.NewFromString(strings.TrimSpace(referral.RewardValue)); err == nil {
		base = parsed
	}
	payout := CalculateReferralPayout(base, decimal.NewFromInt(100))

	now := time.Now()
	reward := &model.ReferralReward{
		ID:          uuid.New(),
		ReferralID:  referral.ID,
		UserID:      referral.ReferrerID,
		RewardType:  "completion",
		RewardValue: payout.StringFixed(2),
		Status:      "pending",
		CreatedAt:   now,
	}
	if err := s.referralRepo.CreateReferralReward(ctx, reward); err != nil {
		return nil, err
	}

	s.publishEvent(ctx, "referral.completed", referredID.String(), map[string]interface{}{
		"referral_id":  referral.ID.String(),
		"order_id":     orderID,
		"reward_value": reward.RewardValue,
	})
	return reward, nil
}

func (s *EngagementService) ListReferrals(ctx context.Context, referrerID uuid.UUID) ([]*model.Referral, error) {
	return s.referralRepo.ListReferralsByReferrer(ctx, referrerID)
}

func (s *EngagementService) ListReferralRewards(ctx context.Context, userID uuid.UUID) ([]*model.ReferralReward, error) {
	return s.referralRepo.ListRewardsByUser(ctx, userID)
}

// ============================================================================
// Chat/AI Operations
// ============================================================================

// Chat operations
func (s *EngagementService) CreateChatSession(ctx context.Context, session *model.ChatSession) error {
	session.ID = uuid.New()
	session.Status = "active"
	session.CreatedAt = time.Now()
	session.UpdatedAt = time.Now()
	return s.socialRepo.CreateChatSession(ctx, session)
}

func (s *EngagementService) GetChatSession(ctx context.Context, id uuid.UUID) (*model.ChatSession, error) {
	return s.socialRepo.GetChatSession(ctx, id)
}

func (s *EngagementService) GetUserChatSessions(ctx context.Context, userID uuid.UUID) ([]*model.ChatSession, error) {
	return s.socialRepo.GetUserChatSessions(ctx, userID)
}

func (s *EngagementService) CloseChatSession(ctx context.Context, id uuid.UUID, closedBy uuid.UUID) error {
	now := time.Now()
	return s.socialRepo.CloseChatSession(ctx, id, &now, closedBy)
}

func (s *EngagementService) AddChatMessage(ctx context.Context, message *model.ChatMessage) error {
	message.ID = uuid.New()
	message.CreatedAt = time.Now()
	message.UpdatedAt = time.Now()
	return s.socialRepo.CreateChatMessage(ctx, message)
}

func (s *EngagementService) GetChatMessages(ctx context.Context, sessionID uuid.UUID, limit, offset int) ([]*model.ChatMessage, error) {
	return s.socialRepo.GetChatMessages(ctx, sessionID, limit, offset)
}

// ChatBot operations
func (s *EngagementService) CreateChatBot(ctx context.Context, bot *model.ChatBot) error {
	bot.ID = uuid.New()
	bot.CreatedAt = time.Now()
	bot.UpdatedAt = time.Now()
	return s.socialRepo.CreateChatBot(ctx, bot)
}

func (s *EngagementService) GetChatBot(ctx context.Context, id uuid.UUID) (*model.ChatBot, error) {
	return s.socialRepo.GetChatBot(ctx, id)
}

func (s *EngagementService) ListChatBots(ctx context.Context, activeOnly bool) ([]*model.ChatBot, error) {
	return s.socialRepo.ListChatBots(ctx, activeOnly)
}

func (s *EngagementService) UpdateChatBot(ctx context.Context, bot *model.ChatBot) error {
	bot.UpdatedAt = time.Now()
	return s.socialRepo.UpdateChatBot(ctx, bot)
}

func (s *EngagementService) DeleteChatBot(ctx context.Context, id uuid.UUID) error {
	return s.socialRepo.DeleteChatBot(ctx, id)
}

func (s *EngagementService) CreateChatBotIntent(ctx context.Context, intent *model.ChatBotIntent) error {
	intent.ID = uuid.New()
	intent.CreatedAt = time.Now()
	intent.UpdatedAt = time.Now()
	return s.socialRepo.CreateChatBotIntent(ctx, intent)
}

func (s *EngagementService) GetChatBotIntents(ctx context.Context, botID uuid.UUID) ([]*model.ChatBotIntent, error) {
	return s.socialRepo.GetChatBotIntents(ctx, botID)
}

func (s *EngagementService) UpdateChatBotIntent(ctx context.Context, intent *model.ChatBotIntent) error {
	intent.UpdatedAt = time.Now()
	return s.socialRepo.UpdateChatBotIntent(ctx, intent)
}

func (s *EngagementService) DeleteChatBotIntent(ctx context.Context, id uuid.UUID) error {
	return s.socialRepo.DeleteChatBotIntent(ctx, id)
}

// ProcessChatMessage processes a user message and returns a bot response
func (s *EngagementService) ProcessChatMessage(ctx context.Context, req *model.ChatBotMessageRequest) (*model.ChatBotResponse, error) {
	// Get session
	session, err := s.GetChatSession(ctx, req.SessionID)
	if err != nil {
		return nil, err
	}
	if session == nil {
		return nil, fmt.Errorf("session not found")
	}

	// Save user message
	userMsg := &model.ChatMessage{
		SessionID: req.SessionID,
		UserID:    session.UserID,
		Content:   req.Content,
		Role:      "user",
	}
	s.AddChatMessage(ctx, userMsg)

	// Get bot for this session (or default)
	bots, err := s.ListChatBots(ctx, true)
	if err != nil || len(bots) == 0 {
		// No bot available, return fallback
		botMsg := &model.ChatMessage{
			SessionID: req.SessionID,
			UserID:    uuid.Nil,
			Content:   "I'm sorry, I'm currently unavailable. Please try again later.",
			Role:      "assistant",
		}
		s.AddChatMessage(ctx, botMsg)
		return &model.ChatBotResponse{
			Message:     "I'm sorry, I'm currently unavailable. Please try again later.",
			SessionID:   req.SessionID,
			Confidence:  0.0,
		}, nil
	}

	bot := bots[0] // Use first active bot

	// Try a real LLM completion when configured (OpenAI-compatible endpoint).
	reply := s.callLLM(ctx, bot, req.Content)
	if reply == "" {
		reply = "I understand. How can I help you further?"
	}

	botMsg := &model.ChatMessage{
		SessionID: req.SessionID,
		UserID:    uuid.Nil,
		Content:   reply,
		Role:      "assistant",
		Metadata:  fmt.Sprintf(`{"bot_id": "%s", "model": "%s"}`, bot.ID.String(), bot.Model),
	}
	s.AddChatMessage(ctx, botMsg)

	return &model.ChatBotResponse{
		Message:    reply,
		SessionID:  req.SessionID,
		Confidence: 0.8,
	}, nil
}

// callLLM sends the user message to a configured OpenAI-compatible chat endpoint.
// Returns empty string if no endpoint is configured or the call fails.
func (s *EngagementService) callLLM(ctx context.Context, bot *model.ChatBot, userText string) string {
	endpoint := os.Getenv("LLM_ENDPOINT")
	if endpoint == "" {
		return ""
	}
	reqBody, _ := json.Marshal(map[string]interface{}{
		"model": bot.Model,
		"messages": []map[string]string{
			{"role": "system", "content": bot.SystemPrompt},
			{"role": "user", "content": userText},
		},
		"temperature": bot.Temperature,
		"max_tokens":  bot.MaxTokens,
	})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(reqBody))
	if err != nil {
		return ""
	}
	req.Header.Set("Content-Type", "application/json")
	if key := os.Getenv("LLM_API_KEY"); key != "" {
		req.Header.Set("Authorization", "Bearer "+key)
	}
	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return ""
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return ""
	}
	var out struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil || len(out.Choices) == 0 {
		return ""
	}
	return out.Choices[0].Message.Content
}

// ChatBot training
func (s *EngagementService) TrainChatBot(ctx context.Context, req *model.ChatBotTrainRequest) error {
	// Update bot model if specified
	if req.BotID != uuid.Nil {
		bot, err := s.GetChatBot(ctx, req.BotID)
		if err != nil {
			return err
		}
		if req.Model != "" {
			bot.Model = req.Model
		}
		if err := s.UpdateChatBot(ctx, bot); err != nil {
			return err
		}
	}

	// Create/update intents
	for _, intent := range req.Intents {
		intent.BotID = req.BotID
		existing, err := s.GetChatBotIntents(ctx, req.BotID)
		found := false
		if err == nil {
			for _, e := range existing {
				if e.Name == intent.Name {
					intent.ID = e.ID
					found = true
					break
				}
			}
		}
		if found {
			s.UpdateChatBotIntent(ctx, &intent)
		} else {
			s.CreateChatBotIntent(ctx, &intent)
		}
	}

	return nil
}

// ============================================================================
// Live Streaming Operations
// ============================================================================

func (s *EngagementService) CreateLiveStream(ctx context.Context, hostID uuid.UUID, req *model.LiveStreamCreateRequest) (*model.LiveStream, error) {
	stream := &model.LiveStream{
		ID:          uuid.New(),
		HostUserID:  hostID,
		Title:       req.Title,
		Description: req.Description,
		Category:    req.Category,
		Status:      "LIVE",
		StreamKey:   uuid.New().String(),
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}
	now := time.Now()
	stream.StartedAt = &now
	if err := s.liveStreamRepo.CreateStream(ctx, stream); err != nil {
		return nil, err
	}
	s.publishEvent(ctx, "stream.started", hostID.String(), map[string]interface{}{"stream_id": stream.ID.String()})
	return stream, nil
}

func (s *EngagementService) GetLiveStream(ctx context.Context, id uuid.UUID) (*model.LiveStream, error) {
	return s.liveStreamRepo.GetStream(ctx, id)
}

func (s *EngagementService) ListLiveStreams(ctx context.Context, status string, limit, offset int) ([]*model.LiveStream, error) {
	if limit <= 0 {
		limit = 20
	}
	return s.liveStreamRepo.ListStreams(ctx, status, limit, offset)
}

func (s *EngagementService) EndLiveStream(ctx context.Context, id, hostID uuid.UUID) error {
	stream, err := s.liveStreamRepo.GetStream(ctx, id)
	if err != nil {
		return err
	}
	if stream == nil {
		return fmt.Errorf("stream not found")
	}
	if stream.HostUserID != hostID {
		return fmt.Errorf("only host can end stream")
	}
	now := time.Now()
	stream.Status = "ENDED"
	stream.EndedAt = &now
	stream.UpdatedAt = now
	if err := s.liveStreamRepo.UpdateStream(ctx, stream); err != nil {
		return err
	}
	s.publishEvent(ctx, "stream.ended", hostID.String(), map[string]interface{}{"stream_id": id.String()})
	return nil
}

func (s *EngagementService) JoinLiveStream(ctx context.Context, streamID, userID uuid.UUID) error {
	viewer := &model.StreamViewer{
		ID:       uuid.New(),
		StreamID: streamID,
		UserID:   userID,
		JoinedAt: time.Now(),
		IsActive: true,
	}
	if err := s.liveStreamRepo.CreateViewer(ctx, viewer); err != nil {
		return err
	}
	stream, _ := s.liveStreamRepo.GetStream(ctx, streamID)
	if stream != nil {
		stream.ViewerCount++
		if stream.ViewerCount > stream.PeakViewers {
			stream.PeakViewers = stream.ViewerCount
		}
		stream.TotalViews++
		s.liveStreamRepo.UpdateStream(ctx, stream)
	}
	return nil
}

func (s *EngagementService) LeaveLiveStream(ctx context.Context, streamID, userID uuid.UUID) error {
	if err := s.liveStreamRepo.LeaveStream(ctx, streamID, userID); err != nil {
		return err
	}
	stream, _ := s.liveStreamRepo.GetStream(ctx, streamID)
	if stream != nil && stream.ViewerCount > 0 {
		stream.ViewerCount--
		s.liveStreamRepo.UpdateStream(ctx, stream)
	}
	return nil
}

func (s *EngagementService) SendStreamGift(ctx context.Context, senderID uuid.UUID, req *model.StreamGiftRequest) (*model.StreamGift, error) {
	gift := &model.StreamGift{
		ID:          uuid.New(),
		StreamID:    req.StreamID,
		SenderID:    senderID,
		RecipientID: req.RecipientID,
		GiftType:    req.GiftType,
		Quantity:    req.Quantity,
		Value:       req.Value,
		Message:     req.Message,
		CreatedAt:   time.Now(),
	}
	if err := s.liveStreamRepo.CreateGift(ctx, gift); err != nil {
		return nil, err
	}
	s.publishEvent(ctx, "stream.gift_sent", senderID.String(), map[string]interface{}{"stream_id": req.StreamID.String(), "gift_type": req.GiftType})
	return gift, nil
}

func (s *EngagementService) ListStreamGifts(ctx context.Context, streamID uuid.UUID, limit, offset int) ([]*model.StreamGift, error) {
	if limit <= 0 {
		limit = 50
	}
	return s.liveStreamRepo.ListGifts(ctx, streamID, limit, offset)
}

// ============================================================================
// Survey Operations
// ============================================================================

func (s *EngagementService) CreateSurvey(ctx context.Context, createdBy uuid.UUID, req *model.SurveyCreateRequest) (*model.Survey, error) {
	survey := &model.Survey{
		ID:          uuid.New(),
		Title:       req.Title,
		Description: req.Description,
		Status:      "PUBLISHED",
		IsAnonymous: req.IsAnonymous,
		CreatedBy:   createdBy,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}
	if err := s.surveyRepo.CreateSurvey(ctx, survey); err != nil {
		return nil, err
	}
	for _, q := range req.Questions {
		opts, _ := json.Marshal(q.Options)
		question := &model.SurveyQuestion{
			ID:           uuid.New(),
			SurveyID:     survey.ID,
			QuestionText: q.QuestionText,
			QuestionType: q.QuestionType,
			Options:      string(opts),
			IsRequired:   q.IsRequired,
			Order:        q.Order,
		}
		s.surveyRepo.CreateQuestion(ctx, question)
	}
	s.publishEvent(ctx, "survey.created", createdBy.String(), map[string]interface{}{"survey_id": survey.ID.String()})
	return survey, nil
}

func (s *EngagementService) GetSurvey(ctx context.Context, id uuid.UUID) (*model.Survey, error) {
	return s.surveyRepo.GetSurvey(ctx, id)
}

func (s *EngagementService) ListSurveys(ctx context.Context, status string, limit, offset int) ([]*model.Survey, error) {
	if limit <= 0 {
		limit = 20
	}
	return s.surveyRepo.ListSurveys(ctx, status, limit, offset)
}

func (s *EngagementService) GetSurveyQuestions(ctx context.Context, surveyID uuid.UUID) ([]*model.SurveyQuestion, error) {
	return s.surveyRepo.GetQuestions(ctx, surveyID)
}

func (s *EngagementService) SubmitSurveyResponse(ctx context.Context, userID *uuid.UUID, req *model.SurveySubmitRequest) (*model.SurveyResponse, error) {
	survey, err := s.surveyRepo.GetSurvey(ctx, req.SurveyID)
	if err != nil {
		return nil, err
	}
	if survey == nil {
		return nil, fmt.Errorf("survey not found")
	}
	answers, _ := json.Marshal(req.Answers)
	now := time.Now()
	resp := &model.SurveyResponse{
		ID:          uuid.New(),
		SurveyID:    req.SurveyID,
		UserID:      userID,
		Answers:     string(answers),
		CompletedAt: &now,
		CreatedAt:   time.Now(),
	}
	if err := s.surveyRepo.CreateResponse(ctx, resp); err != nil {
		return nil, err
	}
	s.publishEvent(ctx, "survey.responded", req.SurveyID.String(), map[string]interface{}{"survey_id": req.SurveyID.String()})
	return resp, nil
}

func (s *EngagementService) CountSurveyResponses(ctx context.Context, surveyID uuid.UUID) (int64, error) {
	return s.surveyRepo.CountResponses(ctx, surveyID)
}

// ============================================================================
// Growth / Loyalty Operations
// ============================================================================

func (s *EngagementService) GetLoyaltyPoints(ctx context.Context, userID uuid.UUID) (*model.LoyaltyPoints, error) {
	lp, err := s.growthRepo.GetLoyaltyPoints(ctx, userID)
	if err != nil {
		return nil, err
	}
	if lp == nil {
		return &model.LoyaltyPoints{ID: uuid.New(), UserID: userID, Points: decimal.Zero, Tier: "BRONZE", UpdatedAt: time.Now()}, nil
	}
	return lp, nil
}

func (s *EngagementService) CreditLoyaltyPoints(ctx context.Context, userID uuid.UUID, points decimal.Decimal, reference string) error {
	lp, _ := s.growthRepo.GetLoyaltyPoints(ctx, userID)
	if lp == nil {
		lp = &model.LoyaltyPoints{ID: uuid.New(), UserID: userID, Points: decimal.Zero, Tier: "BRONZE"}
	}
	lp.Points = lp.Points.Add(points)
	lp.UpdatedAt = time.Now()
	if err := s.growthRepo.UpsertLoyaltyPoints(ctx, lp); err != nil {
		return err
	}
	tx := &model.LoyaltyTransaction{ID: uuid.New(), UserID: userID, Type: "EARN", Points: points, Reference: reference, CreatedAt: time.Now()}
	s.growthRepo.CreateLoyaltyTransaction(ctx, tx)
	s.publishEvent(ctx, "loyalty.credited", userID.String(), map[string]interface{}{"points": points.String()})
	return nil
}

func (s *EngagementService) RedeemLoyaltyPoints(ctx context.Context, userID uuid.UUID, points decimal.Decimal, reference string) error {
	lp, err := s.growthRepo.GetLoyaltyPoints(ctx, userID)
	if err != nil || lp == nil || lp.Points.LessThan(points) {
		return fmt.Errorf("insufficient points")
	}
	lp.Points = lp.Points.Sub(points)
	lp.UpdatedAt = time.Now()
	if err := s.growthRepo.UpsertLoyaltyPoints(ctx, lp); err != nil {
		return err
	}
	tx := &model.LoyaltyTransaction{ID: uuid.New(), UserID: userID, Type: "REDEEM", Points: points, Reference: reference, CreatedAt: time.Now()}
	s.growthRepo.CreateLoyaltyTransaction(ctx, tx)
	s.publishEvent(ctx, "loyalty.redeemed", userID.String(), map[string]interface{}{"points": points.String()})
	return nil
}

func (s *EngagementService) ListActiveCampaigns(ctx context.Context) ([]*model.Campaign, error) {
	return s.growthRepo.ListCampaigns(ctx, true)
}

func (s *EngagementService) GetCampaign(ctx context.Context, id uuid.UUID) (*model.Campaign, error) {
	return s.growthRepo.GetCampaign(ctx, id)
}

func (s *EngagementService) GetBestDiscountCampaign(ctx context.Context, orderValue decimal.Decimal) (*model.Campaign, error) {
	campaigns, err := s.growthRepo.ListCampaigns(ctx, true)
	if err != nil {
		return nil, err
	}
	var best *model.Campaign
	for _, c := range campaigns {
		if c.Type == "DISCOUNT" && orderValue.GreaterThanOrEqual(c.MinOrderValue) {
			if best == nil || c.Value.GreaterThan(best.Value) {
				best = c
			}
		}
	}
	return best, nil
}

// ============================================================================
// Support Operations
// ============================================================================

func (s *EngagementService) CreateSupportTicket(ctx context.Context, t *model.SupportTicket) (*model.SupportTicket, error) {
	t.ID = uuid.New()
	t.Status = "OPEN"
	t.CreatedAt = time.Now()
	t.UpdatedAt = time.Now()
	if err := s.supportRepo.CreateTicket(ctx, t); err != nil {
		return nil, err
	}
	s.publishEvent(ctx, "support.ticket_created", t.UserID.String(), map[string]interface{}{"ticket_id": t.ID.String()})
	return t, nil
}

func (s *EngagementService) GetSupportTicket(ctx context.Context, id uuid.UUID) (*model.SupportTicket, error) {
	return s.supportRepo.GetTicket(ctx, id)
}

func (s *EngagementService) ListSupportTickets(ctx context.Context, userID uuid.UUID, status string, limit, offset int) ([]*model.SupportTicket, error) {
	if limit <= 0 {
		limit = 20
	}
	return s.supportRepo.ListTickets(ctx, userID, status, limit, offset)
}

func (s *EngagementService) AddSupportMessage(ctx context.Context, m *model.SupportMessage) error {
	m.ID = uuid.New()
	m.CreatedAt = time.Now()
	return s.supportRepo.AddMessage(ctx, m)
}

func (s *EngagementService) ListSupportMessages(ctx context.Context, ticketID uuid.UUID) ([]*model.SupportMessage, error) {
	return s.supportRepo.ListMessages(ctx, ticketID)
}
