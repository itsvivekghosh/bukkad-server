//go:build integration
// +build integration

package integration

import (
	"context"
	"testing"
	"time"

	"github.com/bhukkad/engagement/internal/repository"
	"github.com/bhukkad/engagement/internal/service"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"
)

var (
	pgContainer *postgres.PostgresContainer
	dbPool      *pgxpool.Pool
	ctx         = context.Background()
)

func TestMain(m *testing.M) {
	var err error

	// Start PostgreSQL container
	pgContainer, err = postgres.Run(ctx,
		"postgres:16-alpine",
		postgres.WithDatabase("engagement_test"),
		postgres.WithUsername("test"),
		postgres.WithPassword("test"),
		testcontainers.WithWaitStrategy(
			wait.ForLog("database system is ready to accept connections").
				WithOccurrence(2).
				WithStartupTimeout(30*time.Second)),
	)
	require.NoError(err, "failed to start postgres container")

	// Get connection string
	connStr, err := pgContainer.ConnectionString(ctx, "sslmode=disable")
	require.NoError(err, "failed to get connection string")

	// Create connection pool
	dbPool, err = pgxpool.New(ctx, connStr)
	require.NoError(err, "failed to create connection pool")

	// Run migrations (simplified - in real scenario use migrate tool)
	runMigrations(ctx, dbPool)

	// Run tests
	m.Run()

	// Cleanup
	dbPool.Close()
	pgContainer.Terminate(ctx)
}

func runMigrations(ctx context.Context, pool *pgxpool.Pool) {
	// Create tables for testing
	queries := []string{
		`CREATE EXTENSION IF NOT EXISTS "uuid-ossp"`,
		`CREATE TABLE IF NOT EXISTS social_posts (
			id TEXT PRIMARY KEY,
			user_id TEXT NOT NULL,
			content TEXT NOT NULL,
			restaurant_id TEXT,
			media_urls TEXT[],
			likes_count INT DEFAULT 0,
			comments_count INT DEFAULT 0,
			created_at TIMESTAMPTZ DEFAULT NOW(),
			updated_at TIMESTAMPTZ DEFAULT NOW()
		)`,
		`CREATE TABLE IF NOT EXISTS social_comments (
			id TEXT PRIMARY KEY,
			post_id TEXT NOT NULL,
			user_id TEXT NOT NULL,
			content TEXT NOT NULL,
			created_at TIMESTAMPTZ DEFAULT NOW()
		)`,
		`CREATE TABLE IF NOT EXISTS social_likes (
			post_id TEXT NOT NULL,
			user_id TEXT NOT NULL,
			created_at TIMESTAMPTZ DEFAULT NOW(),
			PRIMARY KEY (post_id, user_id)
		)`,
		`CREATE TABLE IF NOT EXISTS loyalty_points (
			user_id TEXT PRIMARY KEY,
			points INT DEFAULT 0,
			updated_at TIMESTAMPTZ DEFAULT NOW()
		)`,
		`CREATE TABLE IF NOT EXISTS loyalty_transactions (
			id TEXT PRIMARY KEY,
			user_id TEXT NOT NULL,
			type TEXT NOT NULL,
			points INT NOT NULL,
			reference_id TEXT,
			created_at TIMESTAMPTZ DEFAULT NOW()
		)`,
		`CREATE TABLE IF NOT EXISTS referral_codes (
			user_id TEXT PRIMARY KEY,
			code TEXT UNIQUE NOT NULL,
			referrals_count INT DEFAULT 0,
			bonus_earned INT DEFAULT 0,
			created_at TIMESTAMPTZ DEFAULT NOW(),
			updated_at TIMESTAMPTZ DEFAULT NOW()
		)`,
		`CREATE TABLE IF NOT EXISTS fraud_cases (
			id TEXT PRIMARY KEY,
			user_id TEXT NOT NULL,
			order_id TEXT,
			type TEXT NOT NULL,
			score FLOAT NOT NULL,
			severity TEXT NOT NULL,
			status TEXT NOT NULL,
			evidence JSONB,
			created_at TIMESTAMPTZ DEFAULT NOW(),
			updated_at TIMESTAMPTZ DEFAULT NOW()
		)`,
		`CREATE TABLE IF NOT EXISTS chat_sessions (
			id TEXT PRIMARY KEY,
			user_id TEXT NOT NULL,
			restaurant_id TEXT NOT NULL,
			agent_id TEXT,
			status TEXT NOT NULL,
			created_at TIMESTAMPTZ DEFAULT NOW(),
			updated_at TIMESTAMPTZ DEFAULT NOW()
		)`,
		`CREATE TABLE IF NOT EXISTS chat_messages (
			id TEXT PRIMARY KEY,
			session_id TEXT NOT NULL,
			sender_id TEXT NOT NULL,
			sender_type TEXT NOT NULL,
			content TEXT NOT NULL,
			metadata JSONB,
			created_at TIMESTAMPTZ DEFAULT NOW()
		)`,
		`CREATE TABLE IF NOT EXISTS survey_responses (
			id TEXT PRIMARY KEY,
			survey_id TEXT NOT NULL,
			user_id TEXT NOT NULL,
			answers JSONB NOT NULL,
			created_at TIMESTAMPTZ DEFAULT NOW()
		)`,
		`CREATE TABLE IF NOT EXISTS order_from_posts (
			id TEXT PRIMARY KEY,
			post_id TEXT NOT NULL,
			user_id TEXT NOT NULL,
			order_id TEXT NOT NULL,
			idempotency_key TEXT UNIQUE NOT NULL,
			status TEXT NOT NULL,
			created_at TIMESTAMPTZ DEFAULT NOW(),
			updated_at TIMESTAMPTZ DEFAULT NOW()
		)`,
		`CREATE TABLE IF NOT EXISTS loyalty_reconciliations (
			id TEXT PRIMARY KEY,
			user_id TEXT NOT NULL,
			expected_points INT NOT NULL,
			actual_points INT NOT NULL,
			difference INT NOT NULL,
			status TEXT NOT NULL,
			created_at TIMESTAMPTZ DEFAULT NOW(),
			resolved_at TIMESTAMPTZ
		)`,
		`CREATE TABLE IF NOT EXISTS referral_trackings (
			id TEXT PRIMARY KEY,
			referrer_user_id TEXT NOT NULL,
			referred_user_id TEXT NOT NULL,
			referral_code TEXT NOT NULL,
			status TEXT NOT NULL,
			bonus_awarded INT DEFAULT 0,
			created_at TIMESTAMPTZ DEFAULT NOW(),
			completed_at TIMESTAMPTZ
		)`,
		`CREATE TABLE IF NOT EXISTS campaigns (
			id TEXT PRIMARY KEY,
			name TEXT NOT NULL,
			description TEXT,
			discount_percent FLOAT NOT NULL,
			start_date TIMESTAMPTZ NOT NULL,
			end_date TIMESTAMPTZ NOT NULL,
			is_active BOOLEAN DEFAULT TRUE,
			created_at TIMESTAMPTZ DEFAULT NOW(),
			updated_at TIMESTAMPTZ DEFAULT NOW()
		)`,
		`CREATE TABLE IF NOT EXISTS support_tickets (
			id BIGSERIAL PRIMARY KEY,
			user_id BIGINT,
			subject TEXT NOT NULL,
			status TEXT NOT NULL,
			priority TEXT NOT NULL,
			assigned_to TEXT,
			created_at TIMESTAMPTZ DEFAULT NOW(),
			updated_at TIMESTAMPTZ DEFAULT NOW(),
			closed_at TIMESTAMPTZ
		)`,
		`CREATE TABLE IF NOT EXISTS support_rooms (
			id TEXT PRIMARY KEY,
			user_id TEXT NOT NULL,
			status TEXT NOT NULL,
			created_at TIMESTAMPTZ DEFAULT NOW(),
			updated_at TIMESTAMPTZ DEFAULT NOW()
		)`,
		`CREATE TABLE IF NOT EXISTS support_messages (
			id TEXT PRIMARY KEY,
			room_id TEXT NOT NULL,
			sender_id TEXT NOT NULL,
			content TEXT NOT NULL,
			created_at TIMESTAMPTZ DEFAULT NOW()
		)`,
		`CREATE TABLE IF NOT EXISTS trending_dishes (
			id TEXT PRIMARY KEY,
			restaurant_id TEXT NOT NULL,
			menu_item_id TEXT NOT NULL,
			dish_name TEXT NOT NULL,
			score FLOAT NOT NULL,
			order_count INT DEFAULT 0,
			view_count INT DEFAULT 0,
			period_start TIMESTAMPTZ NOT NULL,
			period_end TIMESTAMPTZ NOT NULL,
			created_at TIMESTAMPTZ DEFAULT NOW(),
			updated_at TIMESTAMPTZ DEFAULT NOW()
		)`,
		`CREATE TABLE IF NOT EXISTS attachments (
			id TEXT PRIMARY KEY,
			entity_type TEXT NOT NULL,
			entity_id TEXT NOT NULL,
			url TEXT NOT NULL,
			file_name TEXT NOT NULL,
			file_size BIGINT DEFAULT 0,
			mime_type TEXT,
			uploaded_by TEXT,
			created_at TIMESTAMPTZ DEFAULT NOW()
		)`,
	}

	for _, query := range queries {
		_, err := pool.Exec(ctx, query)
		require.NoError(err, "failed to run migration: %s", query)
	}
}

func TestEngagementService_Integration_CreatePost(t *testing.T) {
	svc := service.NewEngagementService(dbPool, nil, nil, nil, nil)

	userID := "user-123"
	content := "Integration test post"
	restaurantID := "rest-456"
	mediaURLs := []string{"https://example.com/image.jpg"}

	post, err := svc.CreatePost(ctx, userID, content, restaurantID, mediaURLs)
	require.NoError(t, err)
	assert.NotEmpty(t, post.ID)
	assert.Equal(t, userID, post.UserID)
	assert.Equal(t, content, post.Content)
	assert.Equal(t, restaurantID, post.RestaurantID)
	assert.Equal(t, mediaURLs, post.MediaURLs)

	// Verify we can retrieve it
	retrieved, err := svc.GetPost(ctx, post.ID)
	require.NoError(t, err)
	assert.Equal(t, post.ID, retrieved.ID)
}

func TestEngagementService_Integration_LikePost(t *testing.T) {
	svc := service.NewEngagementService(dbPool, nil, nil, nil, nil)

	userID := "user-123"
	content := "Post to like"
	restaurantID := "rest-456"

	post, err := svc.CreatePost(ctx, userID, content, restaurantID, nil)
	require.NoError(t, err)

	// Like the post
	err = svc.LikePost(ctx, post.ID, "user-456")
	require.NoError(t, err)

	// Verify like count
	retrieved, err := svc.GetPost(ctx, post.ID)
	require.NoError(t, err)
	assert.Equal(t, 1, retrieved.LikesCount)

	// Unlike the post
	err = svc.UnlikePost(ctx, post.ID, "user-456")
	require.NoError(t, err)

	retrieved, err = svc.GetPost(ctx, post.ID)
	require.NoError(t, err)
	assert.Equal(t, 0, retrieved.LikesCount)
}

func TestEngagementService_Integration_AddComment(t *testing.T) {
	svc := service.NewEngagementService(dbPool, nil, nil, nil, nil)

	userID := "user-123"
	content := "Post with comments"
	restaurantID := "rest-456"

	post, err := svc.CreatePost(ctx, userID, content, restaurantID, nil)
	require.NoError(t, err)

	// Add comment
	comment, err := svc.AddComment(ctx, post.ID, "user-456", "Great post!")
	require.NoError(t, err)
	assert.NotEmpty(t, comment.ID)
	assert.Equal(t, post.ID, comment.PostID)

	// Get comments
	comments, err := svc.GetComments(ctx, post.ID)
	require.NoError(t, err)
	assert.Len(t, comments, 1)
	assert.Equal(t, "Great post!", comments[0].Content)
}

func TestEngagementService_Integration_LoyaltyPoints(t *testing.T) {
	svc := service.NewEngagementService(dbPool, nil, nil, nil, nil)

	userID := "loyalty-user-123"

	// Get initial points
	points, err := svc.GetLoyaltyPoints(ctx, userID)
	require.NoError(t, err)
	assert.Equal(t, 0, points)

	// Credit points
	newTotal, err := svc.CreditLoyaltyPoints(ctx, userID, 100)
	require.NoError(t, err)
	assert.Equal(t, 100, newTotal)

	// Credit more
	newTotal, err = svc.CreditLoyaltyPoints(ctx, userID, 50)
	require.NoError(t, err)
	assert.Equal(t, 150, newTotal)

	// Redeem points
	newTotal, err = svc.RedeemLoyaltyPoints(ctx, userID, 30)
	require.NoError(t, err)
	assert.Equal(t, 120, newTotal)

	// Try to redeem more than available
	_, err = svc.RedeemLoyaltyPoints(ctx, userID, 200)
	assert.Error(t, err)
}

func TestEngagementService_Integration_ReferralCode(t *testing.T) {
	svc := service.NewEngagementService(dbPool, nil, nil, nil, nil)

	userID := "referral-user-123"

	// Generate referral code
	code, err := svc.GenerateReferralCode(ctx, userID)
	require.NoError(t, err)
	assert.Contains(t, code, "REF")

	// Get referral code
	rc, err := svc.GetReferralCode(ctx, userID)
	require.NoError(t, err)
	assert.Equal(t, code, rc.Code)
	assert.Equal(t, userID, rc.UserID)

	// Try to generate again (should return existing)
	code2, err := svc.GenerateReferralCode(ctx, userID)
	require.NoError(t, err)
	assert.Equal(t, code, code2)
}

func TestEngagementService_Integration_ApplyReferral(t *testing.T) {
	svc := service.NewEngagementService(dbPool, nil, nil, nil, nil)

	referrerID := "referrer-123"
	referredID := "referred-456"

	// Create referral code for referrer
	code, err := svc.GenerateReferralCode(ctx, referrerID)
	require.NoError(t, err)

	// Apply referral
	err = svc.ApplyReferral(ctx, referredID, code)
	require.NoError(t, err)

	// Check referrer got bonus
	points, err := svc.GetLoyaltyPoints(ctx, referrerID)
	require.NoError(t, err)
	assert.Equal(t, 100, points)

	// Check referred user got welcome bonus
	points, err = svc.GetLoyaltyPoints(ctx, referredID)
	require.NoError(t, err)
	assert.Equal(t, 100, points)
}

func TestEngagementService_Integration_ChatSession(t *testing.T) {
	svc := service.NewEngagementService(dbPool, nil, nil, nil, nil)

	userID := "chat-user-123"
	restaurantID := "chat-rest-456"

	// Create session
	session, err := svc.CreateChatSession(ctx, userID, restaurantID, "agent-789")
	require.NoError(t, err)
	assert.NotEmpty(t, session.ID)
	assert.Equal(t, userID, session.UserID)
	assert.Equal(t, restaurantID, session.RestaurantID)
	assert.Equal(t, "open", session.Status)

	// Get session
	retrieved, err := svc.GetChatSession(ctx, session.ID)
	require.NoError(t, err)
	assert.Equal(t, session.ID, retrieved.ID)

	// Send message
	message, err := svc.SendChatMessage(ctx, session.ID, userID, "user", "Hello!", nil)
	require.NoError(t, err)
	assert.NotEmpty(t, message.ID)
	assert.Equal(t, "Hello!", message.Content)

	// Get messages
	messages, err := svc.GetChatMessages(ctx, session.ID)
	require.NoError(t, err)
	assert.Len(t, messages, 1)
	assert.Equal(t, "Hello!", messages[0].Content)

	// Close session
	err = svc.CloseChatSession(ctx, session.ID)
	require.NoError(t, err)

	retrieved, err = svc.GetChatSession(ctx, session.ID)
	require.NoError(t, err)
	assert.Equal(t, "closed", retrieved.Status)
}

func TestEngagementService_Integration_OrderFromPost(t *testing.T) {
	svc := service.NewEngagementService(dbPool, nil, nil, nil, nil)

	userID := "order-user-123"
	restaurantID := "order-rest-456"

	// Create post
	post, err := svc.CreatePost(ctx, userID, "Food post", restaurantID, nil)
	require.NoError(t, err)

	// Order from post
	orderID, err := svc.OrderFromPost(ctx, post.ID, userID)
	require.NoError(t, err)
	assert.Contains(t, orderID, "ORD-")

	// Try again with same idempotency key (should return same order)
	orderID2, err := svc.OrderFromPost(ctx, post.ID, userID)
	require.NoError(t, err)
	assert.Equal(t, orderID, orderID2)
}

func TestEngagementService_Integration_FraudCases(t *testing.T) {
	svc := service.NewEngagementService(dbPool, nil, nil, nil, nil)

	// Get fraud stats
	stats, err := svc.GetFraudStats(ctx)
	require.NoError(t, err)
	assert.Contains(t, stats, "stats")

	// Get fraud health
	health, err := svc.GetFraudHealth(ctx)
	require.NoError(t, err)
	assert.Equal(t, "healthy", health["status"])
}

func TestEngagementService_Integration_Survey(t *testing.T) {
	svc := service.NewEngagementService(dbPool, nil, nil, nil, nil)

	userID := "survey-user-123"
	surveyID := "survey-456"
	answers := map[string]interface{}{
		"rating":    5,
		"feedback":  "Excellent!",
		"recommend": true,
	}

	response, err := svc.SubmitSurvey(ctx, userID, surveyID, answers)
	require.NoError(t, err)
	assert.NotEmpty(t, response.ID)
	assert.Equal(t, userID, response.UserID)
	assert.Equal(t, surveyID, response.SurveyID)
}

func TestEngagementService_Integration_Campaigns(t *testing.T) {
	svc := service.NewEngagementService(dbPool, nil, nil, nil, nil)

	// Create campaign
	campaign := &repository.Campaign{
		ID:              "campaign-1",
		Name:            "Summer Sale",
		Description:     "20% off all items",
		DiscountPercent: 20.0,
		StartDate:       time.Now().Add(-time.Hour),
		EndDate:         time.Now().Add(24 * time.Hour),
		IsActive:        true,
	}

	err := svc.CreateCampaign(ctx, campaign)
	require.NoError(t, err)

	// Get active campaigns
	campaigns, err := svc.GetActiveCampaigns(ctx)
	require.NoError(t, err)
	assert.Len(t, campaigns, 1)
	assert.Equal(t, "Summer Sale", campaigns[0].Name)

	// Get best discount
	discount, err := svc.GetBestDiscount(ctx)
	require.NoError(t, err)
	assert.Equal(t, 20.0, discount)
}

func TestEngagementService_Integration_SupportRoom(t *testing.T) {
	svc := service.NewEngagementService(dbPool, nil, nil, nil, nil)

	userID := "support-user-123"

	// Create support room
	room, err := svc.CreateSupportRoom(ctx, userID)
	require.NoError(t, err)
	assert.NotEmpty(t, room.ID)
	assert.Equal(t, userID, room.UserID)
	assert.Equal(t, "open", room.Status)

	// Send message
	err = svc.SendSupportMessage(ctx, room.ID, userID, "I need help!")
	require.NoError(t, err)

	// Get messages
	messages, err := svc.GetSupportMessages(ctx, room.ID)
	require.NoError(t, err)
	assert.Len(t, messages, 1)
	assert.Equal(t, "I need help!", messages[0].Content)

	// List rooms
	rooms, err := svc.ListSupportRooms(ctx, userID)
	require.NoError(t, err)
	assert.Len(t, rooms, 1)
}

func TestEngagementService_Integration_OrderLiveRelay(t *testing.T) {
	bridge := service.NewOrderLiveSseBridge()
	defer bridge.Stop()

	orderID := "order-live-123"
	clientID := "client-1"

	// Subscribe
	ch := bridge.Subscribe(orderID, clientID)
	assert.NotNil(t, ch)

	// Broadcast
	err := bridge.BroadcastToOrder(orderID, "status_update", map[string]interface{}{"status": "preparing"})
	require.NoError(t, err)

	// Receive message
	select {
	case data := <-ch:
		assert.Contains(t, string(data), "status_update")
		assert.Contains(t, string(data), orderID)
	case <-time.After(500 * time.Millisecond):
		t.Fatal("Did not receive broadcast message")
	}

	// Unsubscribe
	bridge.Unsubscribe(orderID, clientID)
	assert.Equal(t, 0, bridge.GetConnectionCount(orderID))
}

func TestEngagementService_Integration_OrderLiveReplayStore(t *testing.T) {
	store := service.NewOrderLiveReplayStore(100)

	now := time.Now().UnixMilli()
	store.Store(service.OrderEvent{
		OrderID:   "order-1",
		EventType: "created",
		Data:      map[string]interface{}{"amount": 100},
		Timestamp: now - 1000,
		EventID:   "evt-1",
	})
	store.Store(service.OrderEvent{
		OrderID:   "order-1",
		EventType: "updated",
		Data:      map[string]interface{}{"status": "preparing"},
		Timestamp: now,
		EventID:   "evt-2",
	})

	events := store.GetEvents("order-1", 0, 10)
	assert.Len(t, events, 2)
	assert.Equal(t, "evt-1", events[0].EventID)
	assert.Equal(t, "evt-2", events[1].EventID)

	// Get since
	events = store.GetEvents("order-1", now-500, 10)
	assert.Len(t, events, 1)
	assert.Equal(t, "evt-2", events[0].EventID)
}