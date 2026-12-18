package repository

import (
	"context"
	"time"

	"github.com/stretchr/testify/mock"
)

// MockPostRepository mocks PostRepository
type MockPostRepository struct {
	mock.Mock
}

func (m *MockPostRepository) Create(ctx context.Context, p *SocialPost) error {
	args := m.Called(ctx, p)
	return args.Error(0)
}

func (m *MockPostRepository) GetByID(ctx context.Context, id string) (*SocialPost, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*SocialPost), args.Error(1)
}

func (m *MockPostRepository) Update(ctx context.Context, p *SocialPost) error {
	args := m.Called(ctx, p)
	return args.Error(0)
}

func (m *MockPostRepository) Delete(ctx context.Context, id string) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockPostRepository) ListByRestaurant(ctx context.Context, restaurantID string, page, size int) ([]*SocialPost, error) {
	args := m.Called(ctx, restaurantID, page, size)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*SocialPost), args.Error(1)
}

func (m *MockPostRepository) ListByUser(ctx context.Context, userID string, page, size int) ([]*SocialPost, error) {
	args := m.Called(ctx, userID, page, size)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*SocialPost), args.Error(1)
}

func (m *MockPostRepository) ListAll(ctx context.Context, limit int) ([]*SocialPost, error) {
	args := m.Called(ctx, limit)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*SocialPost), args.Error(1)
}

func (m *MockPostRepository) Like(ctx context.Context, postID, userID string) error {
	args := m.Called(ctx, postID, userID)
	return args.Error(0)
}

func (m *MockPostRepository) Unlike(ctx context.Context, postID, userID string) error {
	args := m.Called(ctx, postID, userID)
	return args.Error(0)
}

func (m *MockPostRepository) IsLiked(ctx context.Context, postID, userID string) (bool, error) {
	args := m.Called(ctx, postID, userID)
	return args.Bool(0), args.Error(1)
}

func (m *MockPostRepository) AddComment(ctx context.Context, c *SocialComment) error {
	args := m.Called(ctx, c)
	return args.Error(0)
}

func (m *MockPostRepository) GetComments(ctx context.Context, postID string) ([]*SocialComment, error) {
	args := m.Called(ctx, postID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*SocialComment), args.Error(1)
}

// MockLoyaltyRepository mocks LoyaltyRepository
type MockLoyaltyRepository struct {
	mock.Mock
}

func (m *MockLoyaltyRepository) GetPoints(ctx context.Context, userID string) (int, error) {
	args := m.Called(ctx, userID)
	return args.Int(0), args.Error(1)
}

func (m *MockLoyaltyRepository) AddPoints(ctx context.Context, userID string, points int) (int, error) {
	args := m.Called(ctx, userID, points)
	return args.Int(0), args.Error(1)
}

func (m *MockLoyaltyRepository) RedeemPoints(ctx context.Context, userID string, points int) (int, error) {
	args := m.Called(ctx, userID, points)
	return args.Int(0), args.Error(1)
}

func (m *MockLoyaltyRepository) GetReferralCode(ctx context.Context, userID string) (*ReferralCode, error) {
	args := m.Called(ctx, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*ReferralCode), args.Error(1)
}

func (m *MockLoyaltyRepository) GetReferralCodeByCode(ctx context.Context, code string) (*ReferralCode, error) {
	args := m.Called(ctx, code)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*ReferralCode), args.Error(1)
}

func (m *MockLoyaltyRepository) CreateReferralCode(ctx context.Context, rc *ReferralCode) error {
	args := m.Called(ctx, rc)
	return args.Error(0)
}

func (m *MockLoyaltyRepository) IncrementReferral(ctx context.Context, code string) error {
	args := m.Called(ctx, code)
	return args.Error(0)
}

func (m *MockLoyaltyRepository) ListReferralCodes(ctx context.Context, limit int) ([]*ReferralCode, error) {
	args := m.Called(ctx, limit)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*ReferralCode), args.Error(1)
}

func (m *MockLoyaltyRepository) UpdateReferralCode(ctx context.Context, userID, code string) error {
	args := m.Called(ctx, userID, code)
	return args.Error(0)
}

func (m *MockLoyaltyRepository) DeleteReferralCode(ctx context.Context, userID string) error {
	args := m.Called(ctx, userID)
	return args.Error(0)
}

func (m *MockLoyaltyRepository) GetHistory(ctx context.Context, userID string, limit int) ([]*LoyaltyTransaction, error) {
	args := m.Called(ctx, userID, limit)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*LoyaltyTransaction), args.Error(1)
}

func (m *MockLoyaltyRepository) GrowthMetrics(ctx context.Context) (total, active, newToday int64, err error) {
	args := m.Called(ctx)
	return args.Get(0).(int64), args.Get(1).(int64), args.Get(2).(int64), args.Error(3)
}

func (m *MockLoyaltyRepository) AcquisitionMetrics(ctx context.Context) (totalReferrals, totalBonus, newToday int64, err error) {
	args := m.Called(ctx)
	return args.Get(0).(int64), args.Get(1).(int64), args.Get(2).(int64), args.Error(3)
}

func (m *MockLoyaltyRepository) SetPoints(ctx context.Context, userID string, points int) error {
	args := m.Called(ctx, userID, points)
	return args.Error(0)
}

// MockFraudRepository mocks FraudRepository
type MockFraudRepository struct {
	mock.Mock
}

func (m *MockFraudRepository) Create(ctx context.Context, fc *FraudCase) error {
	args := m.Called(ctx, fc)
	return args.Error(0)
}

func (m *MockFraudRepository) GetByID(ctx context.Context, id string) (*FraudCase, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*FraudCase), args.Error(1)
}

func (m *MockFraudRepository) Update(ctx context.Context, fc *FraudCase) error {
	args := m.Called(ctx, fc)
	return args.Error(0)
}

func (m *MockFraudRepository) ListByUser(ctx context.Context, userID string) ([]*FraudCase, error) {
	args := m.Called(ctx, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*FraudCase), args.Error(1)
}

func (m *MockFraudRepository) ListAll(ctx context.Context, limit int) ([]*FraudCase, error) {
	args := m.Called(ctx, limit)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*FraudCase), args.Error(1)
}

func (m *MockFraudRepository) ListByStatus(ctx context.Context, status string) ([]*FraudCase, error) {
	args := m.Called(ctx, status)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*FraudCase), args.Error(1)
}

// MockNotificationRepository mocks NotificationRepository
type MockNotificationRepository struct {
	mock.Mock
}

func (m *MockNotificationRepository) Create(ctx context.Context, n *Notification) error {
	args := m.Called(ctx, n)
	return args.Error(0)
}

func (m *MockNotificationRepository) GetByUser(ctx context.Context, userID, channel string) ([]*Notification, error) {
	args := m.Called(ctx, userID, channel)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*Notification), args.Error(1)
}

func (m *MockNotificationRepository) CountPendingByUser(ctx context.Context, userID string) (int64, error) {
	args := m.Called(ctx, userID)
	return args.Get(0).(int64), args.Error(1)
}

// MockChatRepository mocks ChatRepository
type MockChatRepository struct {
	mock.Mock
}

func (m *MockChatRepository) CreateSession(ctx context.Context, session *ChatSession) error {
	args := m.Called(ctx, session)
	return args.Error(0)
}

func (m *MockChatRepository) GetSession(ctx context.Context, sessionID string) (*ChatSession, error) {
	args := m.Called(ctx, sessionID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*ChatSession), args.Error(1)
}

func (m *MockChatRepository) UpdateSession(ctx context.Context, session *ChatSession) error {
	args := m.Called(ctx, session)
	return args.Error(0)
}

func (m *MockChatRepository) AddMessage(ctx context.Context, msg *ChatMessage) error {
	args := m.Called(ctx, msg)
	return args.Error(0)
}

func (m *MockChatRepository) GetMessages(ctx context.Context, sessionID string) ([]*ChatMessage, error) {
	args := m.Called(ctx, sessionID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*ChatMessage), args.Error(1)
}

// MockSurveyRepository mocks SurveyRepository
type MockSurveyRepository struct {
	mock.Mock
}

func (m *MockSurveyRepository) Create(ctx context.Context, sr *SurveyResponse) error {
	args := m.Called(ctx, sr)
	return args.Error(0)
}

// MockOrderFromPostRepository mocks OrderFromPostRepository
type MockOrderFromPostRepository struct {
	mock.Mock
}

func (m *MockOrderFromPostRepository) Create(ctx context.Context, ofp *OrderFromPost) error {
	args := m.Called(ctx, ofp)
	return args.Error(0)
}

func (m *MockOrderFromPostRepository) GetByID(ctx context.Context, id string) (*OrderFromPost, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*OrderFromPost), args.Error(1)
}

func (m *MockOrderFromPostRepository) GetByPostID(ctx context.Context, postID string) ([]*OrderFromPost, error) {
	args := m.Called(ctx, postID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*OrderFromPost), args.Error(1)
}

func (m *MockOrderFromPostRepository) GetByIdempotencyKey(ctx context.Context, key string) (*OrderFromPost, error) {
	args := m.Called(ctx, key)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*OrderFromPost), args.Error(1)
}

func (m *MockOrderFromPostRepository) UpdateStatus(ctx context.Context, id, status string) error {
	args := m.Called(ctx, id, status)
	return args.Error(0)
}

// MockLoyaltyReconciliationRepository mocks LoyaltyReconciliationRepository
type MockLoyaltyReconciliationRepository struct {
	mock.Mock
}

func (m *MockLoyaltyReconciliationRepository) Create(ctx context.Context, lr *LoyaltyReconciliation) error {
	args := m.Called(ctx, lr)
	return args.Error(0)
}

func (m *MockLoyaltyReconciliationRepository) GetByID(ctx context.Context, id string) (*LoyaltyReconciliation, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*LoyaltyReconciliation), args.Error(1)
}

func (m *MockLoyaltyReconciliationRepository) GetByUserID(ctx context.Context, userID string) ([]*LoyaltyReconciliation, error) {
	args := m.Called(ctx, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*LoyaltyReconciliation), args.Error(1)
}

func (m *MockLoyaltyReconciliationRepository) GetByStatus(ctx context.Context, status string, limit int) ([]*LoyaltyReconciliation, error) {
	args := m.Called(ctx, status, limit)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*LoyaltyReconciliation), args.Error(1)
}

func (m *MockLoyaltyReconciliationRepository) UpdateStatus(ctx context.Context, id, status string, resolvedAt *time.Time) error {
	args := m.Called(ctx, id, status, resolvedAt)
	return args.Error(0)
}

// MockReferralTrackingRepository mocks ReferralTrackingRepository
type MockReferralTrackingRepository struct {
	mock.Mock
}

func (m *MockReferralTrackingRepository) Create(ctx context.Context, rt *ReferralTracking) error {
	args := m.Called(ctx, rt)
	return args.Error(0)
}

func (m *MockReferralTrackingRepository) GetByReferredID(ctx context.Context, referredID string) (*ReferralTracking, error) {
	args := m.Called(ctx, referredID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*ReferralTracking), args.Error(1)
}

func (m *MockReferralTrackingRepository) GetByReferrerID(ctx context.Context, referrerID string) ([]*ReferralTracking, error) {
	args := m.Called(ctx, referrerID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*ReferralTracking), args.Error(1)
}

func (m *MockReferralTrackingRepository) UpdateStatus(ctx context.Context, id, status string, completedAt *time.Time, bonus int) error {
	args := m.Called(ctx, id, status, completedAt, bonus)
	return args.Error(0)
}

func (m *MockReferralTrackingRepository) GetLeaderboard(ctx context.Context, limit int) ([]*ReferralLeaderboardEntry, error) {
	args := m.Called(ctx, limit)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*ReferralLeaderboardEntry), args.Error(1)
}

// MockTrendingDishRepository mocks TrendingDishRepository
type MockTrendingDishRepository struct {
	mock.Mock
}

func (m *MockTrendingDishRepository) Create(ctx context.Context, td *TrendingDish) error {
	args := m.Called(ctx, td)
	return args.Error(0)
}

func (m *MockTrendingDishRepository) GetByRestaurantID(ctx context.Context, restaurantID string, limit int) ([]*TrendingDish, error) {
	args := m.Called(ctx, restaurantID, limit)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*TrendingDish), args.Error(1)
}

func (m *MockTrendingDishRepository) GetTopTrending(ctx context.Context, limit int) ([]*TrendingDish, error) {
	args := m.Called(ctx, limit)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*TrendingDish), args.Error(1)
}

func (m *MockTrendingDishRepository) ListAll(ctx context.Context, limit int) ([]*TrendingDish, error) {
	args := m.Called(ctx, limit)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*TrendingDish), args.Error(1)
}

// MockAttachmentRepository mocks AttachmentRepository
type MockAttachmentRepository struct {
	mock.Mock
}

func (m *MockAttachmentRepository) Create(ctx context.Context, a *Attachment) error {
	args := m.Called(ctx, a)
	return args.Error(0)
}

func (m *MockAttachmentRepository) GetByEntity(ctx context.Context, entityType, entityID string) ([]*Attachment, error) {
	args := m.Called(ctx, entityType, entityID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*Attachment), args.Error(1)
}

// MockSupportTicketRepository mocks SupportTicketRepository
type MockSupportTicketRepository struct {
	mock.Mock
}

func (m *MockSupportTicketRepository) Create(ctx context.Context, st *SupportTicket) (int64, error) {
	args := m.Called(ctx, st)
	return args.Get(0).(int64), args.Error(1)
}

func (m *MockSupportTicketRepository) GetByID(ctx context.Context, id int64) (*SupportTicket, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*SupportTicket), args.Error(1)
}

func (m *MockSupportTicketRepository) List(ctx context.Context, limit, offset int) ([]*SupportTicket, error) {
	args := m.Called(ctx, limit, offset)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*SupportTicket), args.Error(1)
}

func (m *MockSupportTicketRepository) Update(ctx context.Context, id int64, subject, priority, status string) error {
	args := m.Called(ctx, id, subject, priority, status)
	return args.Error(0)
}

func (m *MockSupportTicketRepository) Assign(ctx context.Context, id int64, assignedTo string) error {
	args := m.Called(ctx, id, assignedTo)
	return args.Error(0)
}

func (m *MockSupportTicketRepository) UpdateStatus(ctx context.Context, id int64, status string, closedAt *time.Time) error {
	args := m.Called(ctx, id, status, closedAt)
	return args.Error(0)
}

// MockSupportRoomRepository mocks SupportRoomRepository
type MockSupportRoomRepository struct {
	mock.Mock
}

func (m *MockSupportRoomRepository) Create(ctx context.Context, sr *SupportRoom) error {
	args := m.Called(ctx, sr)
	return args.Error(0)
}

func (m *MockSupportRoomRepository) GetByID(ctx context.Context, id string) (*SupportRoom, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*SupportRoom), args.Error(1)
}

func (m *MockSupportRoomRepository) ListByUser(ctx context.Context, userID string, limit, offset int) ([]*SupportRoom, error) {
	args := m.Called(ctx, userID, limit, offset)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*SupportRoom), args.Error(1)
}

func (m *MockSupportRoomRepository) AddMessage(ctx context.Context, msg *SupportMessage) error {
	args := m.Called(ctx, msg)
	return args.Error(0)
}

func (m *MockSupportRoomRepository) GetMessages(ctx context.Context, roomID string, limit, offset int) ([]*SupportMessage, error) {
	args := m.Called(ctx, roomID, limit, offset)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*SupportMessage), args.Error(1)
}

// MockCampaignRepository mocks CampaignRepository
type MockCampaignRepository struct {
	mock.Mock
}

func (m *MockCampaignRepository) CreateCampaign(ctx context.Context, c *Campaign) error {
	args := m.Called(ctx, c)
	return args.Error(0)
}

func (m *MockCampaignRepository) GetCampaign(ctx context.Context, id string) (*Campaign, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*Campaign), args.Error(1)
}

func (m *MockCampaignRepository) UpdateCampaign(ctx context.Context, c *Campaign) error {
	args := m.Called(ctx, c)
	return args.Error(0)
}

func (m *MockCampaignRepository) DeleteCampaign(ctx context.Context, id string) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockCampaignRepository) GetActiveCampaigns(ctx context.Context) ([]*Campaign, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*Campaign), args.Error(1)
}

func (m *MockCampaignRepository) ListCampaigns(ctx context.Context, limit, offset int) ([]*Campaign, error) {
	args := m.Called(ctx, limit, offset)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*Campaign), args.Error(1)
}

func (m *MockCampaignRepository) GetBestDiscount(ctx context.Context) (float64, error) {
	args := m.Called(ctx)
	return args.Get(0).(float64), args.Error(1)
}