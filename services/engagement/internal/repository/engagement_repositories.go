package repository

import (
	"context"
	"sync"

	"com.bhukkad/engagement/internal/entity"
)

// This file defines the remaining engagement repository interfaces and
// in-memory stub implementations used until SQL-backed adapters are wired.

// CommentRepository provides post comment data access.
type CommentRepository interface {
	Create(ctx context.Context, c *entity.PostComment) error
}

type memCommentRepository struct {
	mu    sync.Mutex
	items []*entity.PostComment
	next  int64
}

func NewCommentRepository() CommentRepository { return &memCommentRepository{} }
func (r *memCommentRepository) Create(_ context.Context, c *entity.PostComment) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.next++
	c.ID = r.next
	r.items = append(r.items, c)
	return nil
}

// NotificationRepository provides notification data access.
type NotificationRepository interface {
	Create(ctx context.Context, n *entity.Notification) error
	ListByUser(ctx context.Context, userID string, offset, limit int) ([]*entity.Notification, error)
	MarkRead(ctx context.Context, id int64) error
}

type memNotificationRepository struct {
	mu    sync.Mutex
	items []*entity.Notification
	next  int64
}

func NewNotificationRepository() NotificationRepository { return &memNotificationRepository{} }
func (r *memNotificationRepository) Create(_ context.Context, n *entity.Notification) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.next++
	n.ID = r.next
	r.items = append(r.items, n)
	return nil
}
func (r *memNotificationRepository) ListByUser(_ context.Context, userID string, _, _ int) ([]*entity.Notification, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []*entity.Notification
	for _, n := range r.items {
		if n.UserID == userID {
			out = append(out, n)
		}
	}
	return out, nil
}
func (r *memNotificationRepository) MarkRead(_ context.Context, id int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, n := range r.items {
		if n.ID == id {
			n.Read = true
			return nil
		}
	}
	return ErrNotFound
}

// GrowthCampaignRepository provides growth campaign data access.
type GrowthCampaignRepository interface {
	Create(ctx context.Context, c *entity.PromotionCampaign) error
	List(ctx context.Context, offset, limit int) ([]*entity.PromotionCampaign, error)
}

type memGrowthCampaignRepository struct {
	mu    sync.Mutex
	items []*entity.PromotionCampaign
	next  int64
}

func NewGrowthCampaignRepository() GrowthCampaignRepository { return &memGrowthCampaignRepository{} }
func (r *memGrowthCampaignRepository) Create(_ context.Context, c *entity.PromotionCampaign) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.next++
	c.ID = r.next
	r.items = append(r.items, c)
	return nil
}
func (r *memGrowthCampaignRepository) List(_ context.Context, _, _ int) ([]*entity.PromotionCampaign, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.items, nil
}

// ReferralRepository provides referral data access.
type ReferralRepository interface {
	Create(ctx context.Context, r *entity.Referral) error
	FindByReferrer(ctx context.Context, referrerID string, offset, limit int) ([]*entity.Referral, error)
}

type memReferralRepository struct {
	mu    sync.Mutex
	items []*entity.Referral
	next  int64
}

func NewReferralRepository() ReferralRepository { return &memReferralRepository{} }
func (r *memReferralRepository) Create(_ context.Context, ref *entity.Referral) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.next++
	ref.ID = r.next
	r.items = append(r.items, ref)
	return nil
}
func (r *memReferralRepository) FindByReferrer(_ context.Context, referrerID string, _, _ int) ([]*entity.Referral, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []*entity.Referral
	for _, ref := range r.items {
		if ref.ReferrerID == referrerID {
			out = append(out, ref)
		}
	}
	return out, nil
}

// SurveyRepository provides survey data access.
type SurveyRepository interface {
	Create(ctx context.Context, s *entity.Survey) error
	FindByID(ctx context.Context, id int64) (*entity.Survey, error)
	List(ctx context.Context, offset, limit int) ([]*entity.Survey, error)
}

type memSurveyRepository struct {
	mu    sync.Mutex
	items []*entity.Survey
	next  int64
}

func NewSurveyRepository() SurveyRepository { return &memSurveyRepository{} }
func (r *memSurveyRepository) Create(_ context.Context, s *entity.Survey) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.next++
	s.ID = r.next
	r.items = append(r.items, s)
	return nil
}
func (r *memSurveyRepository) FindByID(_ context.Context, id int64) (*entity.Survey, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, s := range r.items {
		if s.ID == id {
			return s, nil
		}
	}
	return nil, ErrNotFound
}
func (r *memSurveyRepository) List(_ context.Context, _, _ int) ([]*entity.Survey, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.items, nil
}

// FraudScoreRepository provides fraud score data access.
type FraudScoreRepository interface {
	Create(ctx context.Context, f *entity.FraudScore) error
	FindByEntity(ctx context.Context, entityID, entityType string) (*entity.FraudScore, error)
}

type memFraudScoreRepository struct {
	mu    sync.Mutex
	items []*entity.FraudScore
	next  int64
}

func NewFraudScoreRepository() FraudScoreRepository { return &memFraudScoreRepository{} }
func (r *memFraudScoreRepository) Create(_ context.Context, f *entity.FraudScore) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.next++
	f.ID = r.next
	r.items = append(r.items, f)
	return nil
}
func (r *memFraudScoreRepository) FindByEntity(_ context.Context, entityID, entityType string) (*entity.FraudScore, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, f := range r.items {
		if f.EntityID == entityID && f.EntityType == entityType {
			return f, nil
		}
	}
	return nil, ErrNotFound
}

// ChatRoomRepository provides chat room data access.
type ChatRoomRepository interface {
	Create(ctx context.Context, c *entity.ChatRoom) error
}

type memChatRoomRepository struct {
	mu    sync.Mutex
	items []*entity.ChatRoom
	next  int64
}

func NewChatRoomRepository() ChatRoomRepository { return &memChatRoomRepository{} }
func (r *memChatRoomRepository) Create(_ context.Context, c *entity.ChatRoom) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.next++
	c.ID = r.next
	r.items = append(r.items, c)
	return nil
}

// SupportTicketRepository provides support ticket data access.
type SupportTicketRepository interface {
	Create(ctx context.Context, t *entity.SupportTicket) error
	ListByUser(ctx context.Context, userID string, offset, limit int) ([]*entity.SupportTicket, error)
}

type memSupportTicketRepository struct {
	mu    sync.Mutex
	items []*entity.SupportTicket
	next  int64
}

func NewSupportTicketRepository() SupportTicketRepository { return &memSupportTicketRepository{} }
func (r *memSupportTicketRepository) Create(_ context.Context, t *entity.SupportTicket) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.next++
	t.ID = r.next
	r.items = append(r.items, t)
	return nil
}
func (r *memSupportTicketRepository) ListByUser(_ context.Context, userID string, _, _ int) ([]*entity.SupportTicket, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []*entity.SupportTicket
	for _, t := range r.items {
		if t.UserID == userID {
			out = append(out, t)
		}
	}
	return out, nil
}

// ChatSessionRepository provides chat session data access.
type ChatSessionRepository interface {
	Create(ctx context.Context, s *entity.ChatSession) error
	FindBySessionID(ctx context.Context, sessionID string) (*entity.ChatSession, error)
	ListByCustomer(ctx context.Context, customerID int64, offset, limit int) ([]*entity.ChatSession, error)
}

type memChatSessionRepository struct {
	mu    sync.Mutex
	items []*entity.ChatSession
	next  int64
}

func NewChatSessionRepository() ChatSessionRepository { return &memChatSessionRepository{} }
func (r *memChatSessionRepository) Create(_ context.Context, s *entity.ChatSession) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.next++
	s.ID = r.next
	r.items = append(r.items, s)
	return nil
}
func (r *memChatSessionRepository) FindBySessionID(_ context.Context, sessionID string) (*entity.ChatSession, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, s := range r.items {
		if s.SessionID == sessionID {
			return s, nil
		}
	}
	return nil, ErrNotFound
}
func (r *memChatSessionRepository) ListByCustomer(_ context.Context, customerID int64, _, _ int) ([]*entity.ChatSession, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []*entity.ChatSession
	for _, s := range r.items {
		if s.CustomerID == customerID {
			out = append(out, s)
		}
	}
	return out, nil
}

// ChatMessageRepository provides chat session message data access.
type ChatMessageRepository interface {
	Create(ctx context.Context, m *entity.ChatSessionMessage) error
	ListBySession(ctx context.Context, sessionID string, offset, limit int) ([]*entity.ChatSessionMessage, error)
}

type memChatMessageRepository struct {
	mu    sync.Mutex
	items []*entity.ChatSessionMessage
	next  int64
}

func NewChatMessageRepository() ChatMessageRepository { return &memChatMessageRepository{} }
func (r *memChatMessageRepository) Create(_ context.Context, m *entity.ChatSessionMessage) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.next++
	m.ID = r.next
	r.items = append(r.items, m)
	return nil
}
func (r *memChatMessageRepository) ListBySession(_ context.Context, sessionID string, _, _ int) ([]*entity.ChatSessionMessage, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []*entity.ChatSessionMessage
	for _, m := range r.items {
		if m.SessionID == sessionID {
			out = append(out, m)
		}
	}
	return out, nil
}

// AttachmentRepository provides attachment data access.
type AttachmentRepository interface {
	Create(ctx context.Context, a *entity.Attachment) error
	FindByMessageID(ctx context.Context, messageID string) ([]*entity.Attachment, error)
}

type memAttachmentRepository struct {
	mu    sync.Mutex
	items []*entity.Attachment
	next  int64
}

func NewAttachmentRepository() AttachmentRepository { return &memAttachmentRepository{} }
func (r *memAttachmentRepository) Create(_ context.Context, a *entity.Attachment) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.next++
	a.ID = r.next
	r.items = append(r.items, a)
	return nil
}
func (r *memAttachmentRepository) FindByMessageID(_ context.Context, messageID string) ([]*entity.Attachment, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []*entity.Attachment
	for _, a := range r.items {
		if a.MessageID == messageID {
			out = append(out, a)
		}
	}
	return out, nil
}

// FraudCaseRepository provides fraud case data access.
type FraudCaseRepository interface {
	Create(ctx context.Context, c *entity.FraudCase) error
	ListByStatus(ctx context.Context, status string, offset, limit int) ([]*entity.FraudCase, error)
}

type memFraudCaseRepository struct {
	mu    sync.Mutex
	items []*entity.FraudCase
	next  int64
}

func NewFraudCaseRepository() FraudCaseRepository { return &memFraudCaseRepository{} }
func (r *memFraudCaseRepository) Create(_ context.Context, c *entity.FraudCase) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.next++
	c.ID = r.next
	r.items = append(r.items, c)
	return nil
}
func (r *memFraudCaseRepository) ListByStatus(_ context.Context, status string, _, _ int) ([]*entity.FraudCase, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []*entity.FraudCase
	for _, c := range r.items {
		if c.Status == status {
			out = append(out, c)
		}
	}
	return out, nil
}

// LoyaltyPointBalanceRepository provides loyalty balance data access.
type LoyaltyPointBalanceRepository interface {
	Create(ctx context.Context, b *entity.LoyaltyPointBalance) error
	FindByCustomerID(ctx context.Context, customerID int64) (*entity.LoyaltyPointBalance, error)
	Update(ctx context.Context, b *entity.LoyaltyPointBalance) error
}

type memLoyaltyPointBalanceRepository struct {
	mu    sync.Mutex
	items map[int64]*entity.LoyaltyPointBalance
	next  int64
}

func NewLoyaltyPointBalanceRepository() LoyaltyPointBalanceRepository {
	return &memLoyaltyPointBalanceRepository{items: make(map[int64]*entity.LoyaltyPointBalance)}
}
func (r *memLoyaltyPointBalanceRepository) Create(_ context.Context, b *entity.LoyaltyPointBalance) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.next++
	b.ID = r.next
	r.items[b.CustomerID] = b
	return nil
}
func (r *memLoyaltyPointBalanceRepository) FindByCustomerID(_ context.Context, customerID int64) (*entity.LoyaltyPointBalance, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if b, ok := r.items[customerID]; ok {
		return b, nil
	}
	return nil, ErrNotFound
}
func (r *memLoyaltyPointBalanceRepository) Update(_ context.Context, b *entity.LoyaltyPointBalance) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.items[b.CustomerID] = b
	return nil
}

// LoyaltyPointsLedgerRepository provides loyalty ledger data access.
type LoyaltyPointsLedgerRepository interface {
	Create(ctx context.Context, l *entity.LoyaltyPointsLedger) error
}

type memLoyaltyPointsLedgerRepository struct {
	mu    sync.Mutex
	items []*entity.LoyaltyPointsLedger
	next  int64
}

func NewLoyaltyPointsLedgerRepository() LoyaltyPointsLedgerRepository {
	return &memLoyaltyPointsLedgerRepository{}
}
func (r *memLoyaltyPointsLedgerRepository) Create(_ context.Context, l *entity.LoyaltyPointsLedger) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.next++
	l.ID = r.next
	r.items = append(r.items, l)
	return nil
}

// SupportChatRoomRepository provides support chat room data access.
type SupportChatRoomRepository interface {
	Create(ctx context.Context, r *entity.SupportChatRoom) error
}

type memSupportChatRoomRepository struct {
	mu    sync.Mutex
	items []*entity.SupportChatRoom
	next  int64
}

func NewSupportChatRoomRepository() SupportChatRoomRepository { return &memSupportChatRoomRepository{} }
func (r *memSupportChatRoomRepository) Create(_ context.Context, room *entity.SupportChatRoom) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.next++
	room.ID = r.next
	r.items = append(r.items, room)
	return nil
}

// SupportChatMessageRepository provides support chat message data access.
type SupportChatMessageRepository interface {
	Create(ctx context.Context, m *entity.SupportChatMessage) error
	ListBySession(ctx context.Context, roomID int64, offset, limit int) ([]*entity.SupportChatMessage, error)
}

type memSupportChatMessageRepository struct {
	mu    sync.Mutex
	items []*entity.SupportChatMessage
	next  int64
}

func NewSupportChatMessageRepository() SupportChatMessageRepository {
	return &memSupportChatMessageRepository{}
}
func (r *memSupportChatMessageRepository) Create(_ context.Context, m *entity.SupportChatMessage) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.next++
	m.ID = r.next
	r.items = append(r.items, m)
	return nil
}
func (r *memSupportChatMessageRepository) ListBySession(_ context.Context, roomID int64, _, _ int) ([]*entity.SupportChatMessage, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []*entity.SupportChatMessage
	for _, m := range r.items {
		if m.RoomID == roomID {
			out = append(out, m)
		}
	}
	return out, nil
}

// FraudAlertRepository provides fraud alert data access.
type FraudAlertRepository interface {
	Create(ctx context.Context, a *entity.FraudAlert) error
}

type memFraudAlertRepository struct {
	mu    sync.Mutex
	items []*entity.FraudAlert
	next  int64
}

func NewFraudAlertRepository() FraudAlertRepository { return &memFraudAlertRepository{} }
func (r *memFraudAlertRepository) Create(_ context.Context, a *entity.FraudAlert) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.next++
	a.ID = r.next
	r.items = append(r.items, a)
	return nil
}

// OrderReferenceRepository provides order reference data access.
type OrderReferenceRepository interface {
	Create(ctx context.Context, r *entity.OrderReference) error
}

type memOrderReferenceRepository struct {
	mu    sync.Mutex
	items []*entity.OrderReference
	next  int64
}

func NewOrderReferenceRepository() OrderReferenceRepository { return &memOrderReferenceRepository{} }
func (r *memOrderReferenceRepository) Create(_ context.Context, ref *entity.OrderReference) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.next++
	ref.ID = r.next
	r.items = append(r.items, ref)
	return nil
}

// AffiliateCodeRepository provides affiliate code data access.
type AffiliateCodeRepository interface {
	Create(ctx context.Context, c *entity.AffiliateCode) error
	FindByCode(ctx context.Context, code string) (*entity.AffiliateCode, error)
	List(ctx context.Context, offset, limit int) ([]*entity.AffiliateCode, error)
}

type memAffiliateCodeRepository struct {
	mu    sync.Mutex
	items []*entity.AffiliateCode
	next  int64
}

func NewAffiliateCodeRepository() AffiliateCodeRepository { return &memAffiliateCodeRepository{} }
func (r *memAffiliateCodeRepository) Create(_ context.Context, c *entity.AffiliateCode) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.next++
	c.ID = r.next
	r.items = append(r.items, c)
	return nil
}
func (r *memAffiliateCodeRepository) FindByCode(_ context.Context, code string) (*entity.AffiliateCode, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, c := range r.items {
		if c.Code == code {
			return c, nil
		}
	}
	return nil, ErrNotFound
}

func (r *memAffiliateCodeRepository) List(_ context.Context, offset, limit int) ([]*entity.AffiliateCode, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if offset >= len(r.items) {
		return []*entity.AffiliateCode{}, nil
	}
	end := offset + limit
	if end > len(r.items) {
		end = len(r.items)
	}
	out := make([]*entity.AffiliateCode, end-offset)
	copy(out, r.items[offset:end])
	return out, nil
}

// AffiliateReferralRepository provides affiliate referral data access.
type AffiliateReferralRepository interface {
	Create(ctx context.Context, r *entity.AffiliateReferral) error
	CountByReferrer(ctx context.Context, referrerID int64) (int64, error)
}

type memAffiliateReferralRepository struct {
	mu    sync.Mutex
	items []*entity.AffiliateReferral
	next  int64
}

func NewAffiliateReferralRepository() AffiliateReferralRepository {
	return &memAffiliateReferralRepository{}
}
func (r *memAffiliateReferralRepository) Create(_ context.Context, ref *entity.AffiliateReferral) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.next++
	ref.ID = r.next
	r.items = append(r.items, ref)
	return nil
}
func (r *memAffiliateReferralRepository) CountByReferrer(_ context.Context, referrerID int64) (int64, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var count int64
	for _, ref := range r.items {
		if ref.ReferredByID == referrerID {
			count++
		}
	}
	return count, nil
}

// ReferralRewardLedgerRepository provides referral reward ledger data access.
type ReferralRewardLedgerRepository interface {
	Create(ctx context.Context, l *entity.ReferralRewardLedger) error
}

type memReferralRewardLedgerRepository struct {
	mu    sync.Mutex
	items []*entity.ReferralRewardLedger
	next  int64
}

func NewReferralRewardLedgerRepository() ReferralRewardLedgerRepository {
	return &memReferralRewardLedgerRepository{}
}
func (r *memReferralRewardLedgerRepository) Create(_ context.Context, l *entity.ReferralRewardLedger) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.next++
	l.ID = r.next
	r.items = append(r.items, l)
	return nil
}

// UserReferralCodeRepository provides user referral code data access.
type UserReferralCodeRepository interface {
	Create(ctx context.Context, c *entity.UserReferralCode) error
	FindByUserID(ctx context.Context, userID string) (*entity.UserReferralCode, error)
}

type memUserReferralCodeRepository struct {
	mu    sync.Mutex
	items []*entity.UserReferralCode
	next  int64
}

func NewUserReferralCodeRepository() UserReferralCodeRepository {
	return &memUserReferralCodeRepository{}
}
func (r *memUserReferralCodeRepository) Create(_ context.Context, c *entity.UserReferralCode) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.next++
	c.ID = r.next
	r.items = append(r.items, c)
	return nil
}
func (r *memUserReferralCodeRepository) FindByUserID(_ context.Context, userID string) (*entity.UserReferralCode, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, c := range r.items {
		if c.UserID == userID {
			return c, nil
		}
	}
	return nil, ErrNotFound
}

// OrderLiveUpdateRepository provides order live update data access.
type OrderLiveUpdateRepository interface {
	Create(ctx context.Context, u *entity.OrderLiveUpdate) error
	ListByOrder(ctx context.Context, orderID int64, offset, limit int) ([]*entity.OrderLiveUpdate, error)
}

type memOrderLiveUpdateRepository struct {
	mu    sync.Mutex
	items []*entity.OrderLiveUpdate
	next  int64
}

func NewOrderLiveUpdateRepository() OrderLiveUpdateRepository {
	return &memOrderLiveUpdateRepository{}
}
func (r *memOrderLiveUpdateRepository) Create(_ context.Context, u *entity.OrderLiveUpdate) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.next++
	u.ID = r.next
	r.items = append(r.items, u)
	return nil
}
func (r *memOrderLiveUpdateRepository) ListByOrder(_ context.Context, orderID int64, _, _ int) ([]*entity.OrderLiveUpdate, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []*entity.OrderLiveUpdate
	for _, u := range r.items {
		if u.OrderID == orderID {
			out = append(out, u)
		}
	}
	return out, nil
}