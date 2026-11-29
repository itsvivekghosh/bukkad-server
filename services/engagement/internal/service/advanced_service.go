package service

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strings"
	"sync"
	"time"

	"com.bhukkad/engagement/internal/entity"
	"com.bhukkad/engagement/internal/repository"
)

// ============================================================================
// CHAT SESSION SERVICE
// ============================================================================

type ChatSessionService struct {
	sessionRepo repository.ChatSessionRepository
	msgRepo     repository.ChatMessageRepository
	attachmentRepo repository.AttachmentRepository
}

func NewChatSessionService(sessionRepo repository.ChatSessionRepository, msgRepo repository.ChatMessageRepository, attachmentRepo repository.AttachmentRepository) *ChatSessionService {
	return &ChatSessionService{sessionRepo: sessionRepo, msgRepo: msgRepo, attachmentRepo: attachmentRepo}
}

type CreateChatSessionRequest struct {
	CustomerID int64  `json:"customer_id"`
	OrderID    *int64 `json:"order_id,omitempty"`
	Department string `json:"department"`
	Subject    string `json:"subject,omitempty"`
	Priority   string `json:"priority"`
}

type ChatSessionResponse struct {
	ID             int64     `json:"id"`
	SessionID      string    `json:"session_id"`
	CustomerID     int64     `json:"customer_id"`
	OrderID        *int64    `json:"order_id,omitempty"`
	Department     string    `json:"department"`
	Subject        string    `json:"subject,omitempty"`
	Status         string    `json:"status"`
	Priority       string    `json:"priority"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

func (s *ChatSessionService) CreateSession(ctx context.Context, req CreateChatSessionRequest) (*ChatSessionResponse, error) {
	session := &entity.ChatSession{
		SessionID:    generateUUID(),
		CustomerID:   req.CustomerID,
		OrderID:      req.OrderID,
		Department:   req.Department,
		Subject:      req.Subject,
		Status:       entity.ChatSessionStatusOpen,
		Priority:     req.Priority,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}
	if err := s.sessionRepo.Create(ctx, session); err != nil {
		return nil, fmt.Errorf("failed to create chat session: %w", err)
	}
	return chatSessionResponse(session), nil
}

func (s *ChatSessionService) GetSession(ctx context.Context, sessionID string) (*ChatSessionResponse, error) {
	session, err := s.sessionRepo.FindBySessionID(ctx, sessionID)
	if err != nil {
		return nil, err
	}
	return chatSessionResponse(session), nil
}

func (s *ChatSessionService) ListSessions(ctx context.Context, customerID int64, offset, limit int) ([]*ChatSessionResponse, error) {
	sessions, err := s.sessionRepo.ListByCustomer(ctx, customerID, offset, limit)
	if err != nil {
		return nil, err
	}
	responses := make([]*ChatSessionResponse, len(sessions))
	for i, s := range sessions {
		responses[i] = chatSessionResponse(s)
	}
	return responses, nil
}

type SendMessageRequest struct {
	SessionID   string `json:"session_id"`
	SenderID    int64  `json:"sender_id"`
	SenderRole  string `json:"sender_role"`
	MessageType string `json:"message_type"`
	Content     string `json:"content"`
	ContentType string `json:"content_type,omitempty"`
	ReplyToID   *string `json:"reply_to_message_id,omitempty"`
}

type ChatMessageResponse struct {
	ID          int64     `json:"id"`
	MessageID   string    `json:"message_id"`
	SessionID   string    `json:"session_id"`
	SenderID    int64     `json:"sender_id"`
	SenderRole  string    `json:"sender_role"`
	MessageType string    `json:"message_type"`
	Content     string    `json:"content"`
	ContentType string    `json:"content_type,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
}

func (s *ChatSessionService) SendMessage(ctx context.Context, req SendMessageRequest) (*ChatMessageResponse, error) {
	msg := &entity.ChatSessionMessage{
		MessageID:   generateUUID(),
		SessionID:   req.SessionID,
		SenderID:    req.SenderID,
		SenderRole:  req.SenderRole,
		MessageType: req.MessageType,
		Content:     req.Content,
		ContentType: req.ContentType,
		ReplyToID:   req.ReplyToID,
		CreatedAt:   time.Now(),
	}
	if err := s.msgRepo.Create(ctx, msg); err != nil {
		return nil, fmt.Errorf("failed to send message: %w", err)
	}
	return chatMessageResponse(msg), nil
}

func (s *ChatSessionService) ListMessages(ctx context.Context, sessionID string, offset, limit int) ([]*ChatMessageResponse, error) {
	messages, err := s.msgRepo.ListBySession(ctx, sessionID, offset, limit)
	if err != nil {
		return nil, err
	}
	responses := make([]*ChatMessageResponse, len(messages))
	for i, m := range messages {
		responses[i] = chatMessageResponse(m)
	}
	return responses, nil
}

func chatSessionResponse(s *entity.ChatSession) *ChatSessionResponse {
	return &ChatSessionResponse{
		ID:         s.ID,
		SessionID:  s.SessionID,
		CustomerID: s.CustomerID,
		OrderID:    s.OrderID,
		Department: s.Department,
		Subject:    s.Subject,
		Status:     s.Status,
		Priority:   s.Priority,
		CreatedAt:  s.CreatedAt,
		UpdatedAt:  s.UpdatedAt,
	}
}

func chatMessageResponse(m *entity.ChatSessionMessage) *ChatMessageResponse {
	return &ChatMessageResponse{
		ID:          m.ID,
		MessageID:   m.MessageID,
		SessionID:   m.SessionID,
		SenderID:    m.SenderID,
		SenderRole:  m.SenderRole,
		MessageType: m.MessageType,
		Content:     m.Content,
		ContentType: m.ContentType,
		CreatedAt:   m.CreatedAt,
	}
}

// ============================================================================
// FRAUD DETECTION SERVICE
// ============================================================================

type FraudDetectionService struct {
	caseRepo   repository.FraudCaseRepository
	properties *FraudProperties
}

type FraudProperties struct {
	DefaultRiskThreshold   float64
	HighRiskThreshold      float64
	CriticalRiskThreshold  float64
}

type FraudScore struct {
	TotalScore    float64
	FactorScores  map[string]float64
	DetectedFlags []FraudFlag
}

type FraudFlag struct {
	FlagType    string
	Severity    string
	Description string
}

func NewFraudDetectionService(caseRepo repository.FraudCaseRepository, props *FraudProperties) *FraudDetectionService {
	return &FraudDetectionService{caseRepo: caseRepo, properties: props}
}

type EvaluateRiskRequest struct {
	SessionID string `json:"session_id"`
	Message   string `json:"message"`
	SenderID  int64  `json:"sender_id"`
}

type EvaluateRiskResponse struct {
	RiskScore   float64 `json:"risk_score"`
	Confidence  string  `json:"confidence"`
	FraudType   string  `json:"fraud_type"`
	FlagsFound  []string `json:"flags_found"`
}

func (s *FraudDetectionService) EvaluateRisk(ctx context.Context, req EvaluateRiskRequest) (*EvaluateRiskResponse, error) {
	suspiciousKeywords := []string{"fake", "never received", "wrong order", "stolen", "scam", "refund fraud"}
	lowerContent := strings.ToLower(req.Message)
	score := 0.0
	flags := make([]string, 0)

	for _, kw := range suspiciousKeywords {
		if strings.Contains(lowerContent, kw) {
			score += 25.0
			flags = append(flags, kw)
		}
	}

	confidence := "LOW"
	fraudType := entity.FraudCaseTypeBehavioralAnomaly

	if score >= s.properties.CriticalRiskThreshold {
		confidence = entity.FraudConfidenceCritical
		fraudType = entity.FraudCaseTypeIdentitySpoofing
	} else if score >= s.properties.HighRiskThreshold {
		confidence = entity.FraudConfidenceHigh
		fraudType = entity.FraudCaseTypeRefundScam
	} else if score >= s.properties.DefaultRiskThreshold {
		confidence = entity.FraudConfidenceMedium
		fraudType = entity.FraudCaseTypeFakeOrderClaim
	}

	flagsJSON, _ := json.Marshal(flags)
	case_ := &entity.FraudCase{
		CaseID:         generateUUID(),
		SessionID:      req.SessionID,
		FraudType:      fraudType,
		RiskScore:      score,
		ConfidenceLevel: confidence,
		Status:         entity.FraudStatusDetected,
		DetectionMethod: strings.Join(flags, ", "),
		FlagsFound:     string(flagsJSON),
		Details:        `{"message": "` + req.Message + `"}`,
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}

	if score >= s.properties.DefaultRiskThreshold {
		if err := s.caseRepo.Create(ctx, case_); err != nil {
			return nil, fmt.Errorf("failed to create fraud case: %w", err)
		}
	}

	return &EvaluateRiskResponse{
		RiskScore:   score,
		Confidence:  confidence,
		FraudType:   fraudType,
		FlagsFound:  flags,
	}, nil
}

func (s *FraudDetectionService) ListFraudCases(ctx context.Context, status string, offset, limit int) ([]*entity.FraudCase, error) {
	return s.caseRepo.ListByStatus(ctx, status, offset, limit)
}

// ============================================================================
// LOYALTY SERVICE
// ============================================================================

type LoyaltyService struct {
	balanceRepo repository.LoyaltyPointBalanceRepository
	ledgerRepo  repository.LoyaltyPointsLedgerRepository
}

func NewLoyaltyService(balanceRepo repository.LoyaltyPointBalanceRepository, ledgerRepo repository.LoyaltyPointsLedgerRepository) *LoyaltyService {
	return &LoyaltyService{balanceRepo: balanceRepo, ledgerRepo: ledgerRepo}
}

type CreditPointsRequest struct {
	CustomerID  int64  `json:"customer_id"`
	Points      int    `json:"points"`
	Reason      string `json:"reason"`
	ReferenceID string `json:"reference_id,omitempty"`
}

type LoyaltyPointsResponse struct {
	CustomerID     int64 `json:"customer_id"`
	Points         int64 `json:"points"`
	LifetimePoints int64 `json:"lifetime_points"`
}

func (s *LoyaltyService) GetLoyaltyPoints(ctx context.Context, customerID int64) (*LoyaltyPointsResponse, error) {
	balance, err := s.balanceRepo.FindByCustomerID(ctx, customerID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) || errors.Is(err, repository.ErrNotFound) {
			return &LoyaltyPointsResponse{CustomerID: customerID, Points: 0, LifetimePoints: 0}, nil
		}
		return nil, err
	}
	return &LoyaltyPointsResponse{
		CustomerID:     balance.CustomerID,
		Points:         balance.Points,
		LifetimePoints: balance.LifetimePoints,
	}, nil
}

func (s *LoyaltyService) CreditPoints(ctx context.Context, req CreditPointsRequest) (*LoyaltyPointsResponse, error) {
	if req.Points <= 0 {
		return nil, errors.New("points must be positive")
	}

	balance, err := s.balanceRepo.FindByCustomerID(ctx, req.CustomerID)
	if err != nil && !errors.Is(err, repository.ErrNotFound) {
		return nil, err
	}

	if balance == nil {
		balance = &entity.LoyaltyPointBalance{
			CustomerID:     req.CustomerID,
			Points:         int64(req.Points),
			LifetimePoints: int64(req.Points),
			UpdatedAt:      time.Now(),
		}
		s.balanceRepo.Create(ctx, balance)
	} else {
		balance.Points += int64(req.Points)
		balance.LifetimePoints += int64(req.Points)
		balance.UpdatedAt = time.Now()
		s.balanceRepo.Update(ctx, balance)
	}

	ledgerEntry := &entity.LoyaltyPointsLedger{
		CustomerID:  req.CustomerID,
		Points:      req.Points,
		Reason:      req.Reason,
		ReferenceID: req.ReferenceID,
		CreatedAt:   time.Now(),
	}
	if err := s.ledgerRepo.Create(ctx, ledgerEntry); err != nil {
		return nil, fmt.Errorf("failed to record ledger entry: %w", err)
	}

	return &LoyaltyPointsResponse{
		CustomerID:     balance.CustomerID,
		Points:         balance.Points,
		LifetimePoints: balance.LifetimePoints,
	}, nil
}

func (s *LoyaltyService) RedeemPoints(ctx context.Context, customerID int64, points int) error {
	if points <= 0 {
		return errors.New("points must be positive")
	}
	balance, err := s.balanceRepo.FindByCustomerID(ctx, customerID)
	if err != nil {
		return errors.New("insufficient points")
	}
	if balance.Points < int64(points) {
		return errors.New("insufficient points")
	}
	balance.Points -= int64(points)
	balance.UpdatedAt = time.Now()
	if err := s.balanceRepo.Update(ctx, balance); err != nil {
		return err
	}
	ledgerEntry := &entity.LoyaltyPointsLedger{
		CustomerID: customerID,
		Points:     -points,
		Reason:     "REDEEM",
		CreatedAt:  time.Now(),
	}
	return s.ledgerRepo.Create(ctx, ledgerEntry)
}

func (s *LoyaltyService) CalculatePointsForOrder(orderAmount float64) int {
	return int(math.Floor(orderAmount / 100.0))
}

// ============================================================================
// SUPPORT CHAT SERVICE
// ============================================================================

type SupportChatService struct {
	roomRepo    repository.SupportChatRoomRepository
	msgRepo     repository.SupportChatMessageRepository
	alertRepo   repository.FraudAlertRepository
	orderRefRepo repository.OrderReferenceRepository
}

func NewSupportChatService(roomRepo repository.SupportChatRoomRepository, msgRepo repository.SupportChatMessageRepository, alertRepo repository.FraudAlertRepository, orderRefRepo repository.OrderReferenceRepository) *SupportChatService {
	return &SupportChatService{roomRepo: roomRepo, msgRepo: msgRepo, alertRepo: alertRepo, orderRefRepo: orderRefRepo}
}

type CreateSupportRoomRequest struct {
	Name string `json:"name"`
	Type string `json:"type"`
}

type SupportRoomResponse struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Type      string    `json:"type"`
	CreatedAt time.Time `json:"created_at"`
}

func (s *SupportChatService) CreateRoom(ctx context.Context, req CreateSupportRoomRequest) (*SupportRoomResponse, error) {
	room := &entity.SupportChatRoom{
		Name:      req.Name,
		Type:      req.Type,
		CreatedAt: time.Now(),
	}
	if err := s.roomRepo.Create(ctx, room); err != nil {
		return nil, fmt.Errorf("failed to create support room: %w", err)
	}
	return supportRoomResponse(room), nil
}

type SendSupportMessageRequest struct {
	RoomID   int64  `json:"room_id"`
	SenderID string `json:"sender_id"`
	Content  string `json:"content"`
}

type SupportMessageResponse struct {
	ID        int64     `json:"id"`
	RoomID    int64     `json:"room_id"`
	SenderID  string    `json:"sender_id"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
}

func (s *SupportChatService) SendMessage(ctx context.Context, req SendSupportMessageRequest) (*SupportMessageResponse, error) {
	msg := &entity.SupportChatMessage{
		RoomID:   req.RoomID,
		SenderID: req.SenderID,
		Content:  req.Content,
		CreatedAt: time.Now(),
	}
	if err := s.msgRepo.Create(ctx, msg); err != nil {
		return nil, fmt.Errorf("failed to send message: %w", err)
	}
	return supportMessageResponse(msg), nil
}

type RaiseFraudAlertRequest struct {
	RoomID      int64  `json:"room_id"`
	AlertType   string `json:"alert_type"`
	Severity    string `json:"severity"`
	Description string `json:"description,omitempty"`
}

type FraudAlertResponse struct {
	ID          int64     `json:"id"`
	RoomID      int64     `json:"room_id"`
	AlertType   string    `json:"alert_type"`
	Severity    string    `json:"severity"`
	Description string    `json:"description,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
}

func (s *SupportChatService) RaiseFraudAlert(ctx context.Context, req RaiseFraudAlertRequest) (*FraudAlertResponse, error) {
	alert := &entity.FraudAlert{
		RoomID:      req.RoomID,
		AlertType:   req.AlertType,
		Severity:    req.Severity,
		Description: req.Description,
		CreatedAt:   time.Now(),
	}
	if err := s.alertRepo.Create(ctx, alert); err != nil {
		return nil, fmt.Errorf("failed to raise fraud alert: %w", err)
	}
	return fraudAlertResponse(alert), nil
}

type LinkOrderReferenceRequest struct {
	RoomID     int64 `json:"room_id"`
	OrderID    int64 `json:"order_id"`
	CustomerID int64 `json:"customer_id"`
}

func (s *SupportChatService) LinkOrderReference(ctx context.Context, req LinkOrderReferenceRequest) error {
	ref := &entity.OrderReference{
		RoomID:     req.RoomID,
		OrderID:    req.OrderID,
		CustomerID: req.CustomerID,
	}
	return s.orderRefRepo.Create(ctx, ref)
}

func supportRoomResponse(r *entity.SupportChatRoom) *SupportRoomResponse {
	return &SupportRoomResponse{
		ID:        r.ID,
		Name:      r.Name,
		Type:      r.Type,
		CreatedAt: r.CreatedAt,
	}
}

func supportMessageResponse(m *entity.SupportChatMessage) *SupportMessageResponse {
	return &SupportMessageResponse{
		ID:        m.ID,
		RoomID:    m.RoomID,
		SenderID:  m.SenderID,
		Content:   m.Content,
		CreatedAt: m.CreatedAt,
	}
}

func fraudAlertResponse(a *entity.FraudAlert) *FraudAlertResponse {
	return &FraudAlertResponse{
		ID:          a.ID,
		RoomID:      a.RoomID,
		AlertType:   a.AlertType,
		Severity:    a.Severity,
		Description: a.Description,
		CreatedAt:   a.CreatedAt,
	}
}

// ============================================================================
// AFFILIATE REFERRAL SERVICE
// ============================================================================
// AFFILIATE REFERRAL SERVICE
// ============================================================================

type AffiliateReferralService struct {
	affiliateRepo repository.AffiliateCodeRepository
	referralRepo  repository.AffiliateReferralRepository
	ledgerRepo    repository.ReferralRewardLedgerRepository
	userCodeRepo  repository.UserReferralCodeRepository
}

func NewAffiliateReferralService(affiliateRepo repository.AffiliateCodeRepository, referralRepo repository.AffiliateReferralRepository, ledgerRepo repository.ReferralRewardLedgerRepository, userCodeRepo repository.UserReferralCodeRepository) *AffiliateReferralService {
	return &AffiliateReferralService{affiliateRepo: affiliateRepo, referralRepo: referralRepo, ledgerRepo: ledgerRepo, userCodeRepo: userCodeRepo}
}

type CreateAffiliateCodeRequest struct {
	Code         string  `json:"code"`
	Name         string  `json:"name,omitempty"`
	Channel      string  `json:"channel,omitempty"`
	RewardAmount float64 `json:"reward_amount"`
}

type AffiliateCodeResponse struct {
	ID          int64     `json:"id"`
	Code        string    `json:"code"`
	Name        string    `json:"name,omitempty"`
	Channel     string    `json:"channel,omitempty"`
	RewardAmount float64  `json:"reward_amount"`
	IsActive    bool      `json:"is_active"`
	CreatedAt   time.Time `json:"created_at"`
}

func (s *AffiliateReferralService) CreateAffiliateCode(ctx context.Context, req CreateAffiliateCodeRequest) (*AffiliateCodeResponse, error) {
	code := &entity.AffiliateCode{
		Code:         req.Code,
		Name:         req.Name,
		Channel:      req.Channel,
		RewardAmount: req.RewardAmount,
		IsActive:     true,
		CreatedAt:    time.Now(),
	}
	if err := s.affiliateRepo.Create(ctx, code); err != nil {
		return nil, fmt.Errorf("failed to create affiliate code: %w", err)
	}
	return affiliateCodeResponse(code), nil
}

type ApplyReferralRequest struct {
	AffiliateCode string `json:"affiliate_code"`
	ReferredByID  int64  `json:"referred_by_id"`
	ReferredUserID int64 `json:"referred_user_id"`
	RewardAmount  float64 `json:"reward_amount"`
}

func (s *AffiliateReferralService) ApplyReferral(ctx context.Context, req ApplyReferralRequest) error {
	_, err := s.affiliateRepo.FindByCode(ctx, req.AffiliateCode)
	if err != nil {
		return errors.New("invalid affiliate code")
	}
	referral := &entity.AffiliateReferral{
		AffiliateCode: req.AffiliateCode,
		ReferredByID:  req.ReferredByID,
		ReferredUserID: req.ReferredUserID,
		RewardAmount:  req.RewardAmount,
		CreatedAt:     time.Now(),
	}
	if err := s.referralRepo.Create(ctx, referral); err != nil {
		return fmt.Errorf("failed to apply referral: %w", err)
	}
	ledger := &entity.ReferralRewardLedger{
		ReferralCode: req.AffiliateCode,
		CustomerID:   req.ReferredUserID,
		RewardAmount: req.RewardAmount,
		Status:       "PENDING",
		CreatedAt:    time.Now(),
	}
	return s.ledgerRepo.Create(ctx, ledger)
}

func (s *AffiliateReferralService) GetReferralStats(ctx context.Context, referredByID int64) (int64, error) {
	return s.referralRepo.CountByReferrer(ctx, referredByID)
}

// ListCodes returns affiliate codes with pagination.
func (s *AffiliateReferralService) ListCodes(ctx context.Context, offset, limit int) ([]*entity.AffiliateCode, error) {
	return s.affiliateRepo.List(ctx, offset, limit)
}

func affiliateCodeResponse(c *entity.AffiliateCode) *AffiliateCodeResponse {
	return &AffiliateCodeResponse{
		ID:          c.ID,
		Code:        c.Code,
		Name:        c.Name,
		Channel:     c.Channel,
		RewardAmount: c.RewardAmount,
		IsActive:    c.IsActive,
		CreatedAt:   c.CreatedAt,
	}
}

// ============================================================================
// ORDER LIVE UPDATE SERVICE (SSE)
// ============================================================================

type OrderLiveUpdateService struct {
	updateRepo   repository.OrderLiveUpdateRepository
	subscribers  map[int64]chan *entity.OrderLiveUpdate
	mu           sync.RWMutex
}

func NewOrderLiveUpdateService(updateRepo repository.OrderLiveUpdateRepository) *OrderLiveUpdateService {
	return &OrderLiveUpdateService{
		updateRepo:   updateRepo,
		subscribers:  make(map[int64]chan *entity.OrderLiveUpdate),
	}
}

func (s *OrderLiveUpdateService) Publish(ctx context.Context, orderID int64, eventType string, payload string) error {
	update := &entity.OrderLiveUpdate{
		OrderID:   orderID,
		EventType: eventType,
		Payload:   payload,
		CreatedAt: time.Now(),
	}
	if err := s.updateRepo.Create(ctx, update); err != nil {
		return err
	}

	s.mu.RLock()
	ch, ok := s.subscribers[orderID]
	s.mu.RUnlock()
	if ok {
		select {
		case ch <- update:
		default:
		}
	}
	return nil
}

func (s *OrderLiveUpdateService) Subscribe(orderID int64) (<-chan *entity.OrderLiveUpdate, error) {
	ch := make(chan *entity.OrderLiveUpdate, 10)
	s.mu.Lock()
	s.subscribers[orderID] = ch
	s.mu.Unlock()

	updates, err := s.updateRepo.ListByOrder(context.Background(), orderID, 0, 50)
	if err != nil {
		return nil, err
	}
	go func() {
		for _, u := range updates {
			select {
			case ch <- u:
			case <-time.After(5 * time.Second):
				return
			}
		}
	}()

	return ch, nil
}

func (s *OrderLiveUpdateService) Unsubscribe(orderID int64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if ch, ok := s.subscribers[orderID]; ok {
		close(ch)
		delete(s.subscribers, orderID)
	}
}

func (s *OrderLiveUpdateService) GetOrderUpdates(ctx context.Context, orderID int64, offset, limit int) ([]*entity.OrderLiveUpdate, error) {
	return s.updateRepo.ListByOrder(ctx, orderID, offset, limit)
}

// ============================================================================
// NOTIFICATION SENDER
// ============================================================================

type NotificationSenderType string

const (
	SenderTypeEmail     NotificationSenderType = "EMAIL"
	SenderTypeSMS       NotificationSenderType = "SMS"
	SenderTypePush      NotificationSenderType = "PUSH"
	SenderTypeWhatsApp  NotificationSenderType = "WHATSAPP"
)

type NotificationSender interface {
	Send(ctx context.Context, recipient string, subject, body string) error
	Type() NotificationSenderType
}

type EmailSender struct {
	from      string
	smtpHost  string
	smtpPort  int
}

func NewEmailSender(from, smtpHost string, smtpPort int) *EmailSender {
	return &EmailSender{from: from, smtpHost: smtpHost, smtpPort: smtpPort}
}

func (s *EmailSender) Send(ctx context.Context, recipient, subject, body string) error {
	if recipient == "" {
		return errors.New("recipient is required")
	}
	_ = ctx
	_ = s.from
	_ = s.smtpHost
	_ = s.smtpPort
	return nil
}

func (s *EmailSender) Type() NotificationSenderType {
	return SenderTypeEmail
}

type SMSSender struct {
	accountSid string
	authToken  string
	fromNumber string
}

func NewSMSSender(accountSid, authToken, fromNumber string) *SMSSender {
	return &SMSSender{accountSid: accountSid, authToken: authToken, fromNumber: fromNumber}
}

func (s *SMSSender) Send(ctx context.Context, recipient, subject, body string) error {
	if recipient == "" {
		return errors.New("recipient is required")
	}
	_ = ctx
	_ = s.accountSid
	_ = s.authToken
	_ = s.fromNumber
	_ = subject
	return nil
}

func (s *SMSSender) Type() NotificationSenderType {
	return SenderTypeSMS
}

type PushSender struct {
	apiKey string
}

func NewPushSender(apiKey string) *PushSender {
	return &PushSender{apiKey: apiKey}
}

func (s *PushSender) Send(ctx context.Context, recipient, subject, body string) error {
	if recipient == "" {
		return errors.New("recipient is required")
	}
	_ = ctx
	_ = s.apiKey
	_ = subject
	_ = body
	return nil
}

func (s *PushSender) Type() NotificationSenderType {
	return SenderTypePush
}

type WhatsAppSender struct {
	accountSid string
	authToken  string
	fromNumber string
}

func NewWhatsAppSender(accountSid, authToken, fromNumber string) *WhatsAppSender {
	return &WhatsAppSender{accountSid: accountSid, authToken: authToken, fromNumber: fromNumber}
}

func (s *WhatsAppSender) Send(ctx context.Context, recipient, subject, body string) error {
	if recipient == "" {
		return errors.New("recipient is required")
	}
	_ = ctx
	_ = s.accountSid
	_ = s.authToken
	_ = s.fromNumber
	_ = subject
	_ = body
	return nil
}

func (s *WhatsAppSender) Type() NotificationSenderType {
	return SenderTypeWhatsApp
}

type NotificationDispatcher struct {
	senders map[NotificationSenderType]NotificationSender
	mu      sync.RWMutex
}

func NewNotificationDispatcher() *NotificationDispatcher {
	return &NotificationDispatcher{
		senders: make(map[NotificationSenderType]NotificationSender),
	}
}

func (d *NotificationDispatcher) RegisterSender(senderType NotificationSenderType, sender NotificationSender) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.senders[senderType] = sender
}

func (d *NotificationDispatcher) Dispatch(ctx context.Context, senderType NotificationSenderType, recipient, subject, body string) error {
	d.mu.RLock()
	sender, ok := d.senders[senderType]
	d.mu.RUnlock()
	if !ok {
		return fmt.Errorf("no sender registered for type: %s", senderType)
	}
	return sender.Send(ctx, recipient, subject, body)
}

func generateUUID() string {
	now := time.Now().UnixNano()
	return fmt.Sprintf("%x-%x-%x-%x-%x", now&0xffff, now>>16&0xffff, now>>32&0xffff, now>>48&0xffff, now)
}
