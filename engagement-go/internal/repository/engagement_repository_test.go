package repository

import (
	"context"
	"testing"
	"time"

	"github.com/bhukkad/engagement-go/internal/model"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestConstructors(t *testing.T) {
	t.Parallel()

	db := newFailingPool(t)

	assert.NotNil(t, NewReviewRepository(db))
	assert.NotNil(t, NewSocialRepository(db))
	assert.NotNil(t, NewNotificationRepository(db))
	assert.NotNil(t, NewGamificationRepository(db))
	assert.NotNil(t, NewReferralRepository(db))
}

func TestExecMethodsReturnError(t *testing.T) {
	t.Parallel()

	db := newFailingPool(t)
	ctx := context.Background()
	id := uuid.New()
	userID := uuid.New()
	otherID := uuid.New()

	now := time.Now()
	rating := decimal.NewFromFloat(4.5)

	review := &model.Review{
		ID:         id,
		UserID:     userID,
		EntityType: "restaurant",
		EntityID:   otherID,
		Rating:     rating,
		Status:     "pending",
		CreatedAt:  now,
		UpdatedAt:  now,
	}
	post := &model.SocialPost{ID: id, UserID: userID, CreatedAt: now, UpdatedAt: now}
	notification := &model.Notification{ID: id, UserID: userID, Type: "order", CreatedAt: now}
	template := &model.NotificationTemplate{ID: id, Name: "welcome", CreatedAt: now, UpdatedAt: now}
	pref := &model.NotificationPreference{ID: id, UserID: userID, Type: "order", CreatedAt: now, UpdatedAt: now}
	badge := &model.Badge{ID: id, Name: "b", CreatedAt: now, UpdatedAt: now}
	userBadge := &model.UserBadge{ID: id, UserID: userID, BadgeID: id, CreatedAt: now}
	leaderboard := &model.Leaderboard{ID: id, UserID: userID, Period: "weekly", Category: "orders", CreatedAt: now}
	referral := &model.Referral{ID: id, ReferrerID: userID, Code: "CODE", CreatedAt: now, UpdatedAt: now}
	reward := &model.ReferralReward{ID: id, ReferralID: id, UserID: userID, CreatedAt: now}
	reply := &model.ReviewReply{ID: id, ReviewID: id, UserID: userID, CreatedAt: now, UpdatedAt: now}
	comment := &model.SocialComment{ID: id, PostID: id, UserID: userID, CreatedAt: now, UpdatedAt: now}
	like := &model.SocialLike{ID: id, UserID: userID, EntityType: "post", EntityID: id, CreatedAt: now}

	tests := []struct {
		name string
		call func() error
	}{
		{"ReviewRepository.CreateReview", func() error {
			return NewReviewRepository(db).CreateReview(ctx, review)
		}},
		{"ReviewRepository.CreateReviewReply", func() error {
			return NewReviewRepository(db).CreateReviewReply(ctx, reply)
		}},
		{"ReviewRepository.UpdateReviewStatus", func() error {
			return NewReviewRepository(db).UpdateReviewStatus(ctx, id, "approved")
		}},
		{"ReviewRepository.IncrementHelpfulCount", func() error {
			return NewReviewRepository(db).IncrementHelpfulCount(ctx, id)
		}},
		{"SocialRepository.CreatePost", func() error {
			return NewSocialRepository(db).CreatePost(ctx, post)
		}},
		{"SocialRepository.CreateComment", func() error {
			return NewSocialRepository(db).CreateComment(ctx, comment)
		}},
		{"SocialRepository.AddLike", func() error {
			return NewSocialRepository(db).AddLike(ctx, like)
		}},
		{"SocialRepository.RemoveLike", func() error {
			return NewSocialRepository(db).RemoveLike(ctx, userID, "post", id)
		}},
		{"SocialRepository.UpdatePostCounters", func() error {
			return NewSocialRepository(db).UpdatePostCounters(ctx, id, 1, 1)
		}},
		{"NotificationRepository.CreateNotification", func() error {
			return NewNotificationRepository(db).CreateNotification(ctx, notification)
		}},
		{"NotificationRepository.MarkAsRead", func() error {
			return NewNotificationRepository(db).MarkAsRead(ctx, id, userID)
		}},
		{"NotificationRepository.CreateTemplate", func() error {
			return NewNotificationRepository(db).CreateTemplate(ctx, template)
		}},
		{"NotificationRepository.UpsertPreference", func() error {
			return NewNotificationRepository(db).UpsertPreference(ctx, pref)
		}},
		{"NotificationRepository.MarkSent", func() error {
			return NewNotificationRepository(db).MarkSent(ctx, id)
		}},
		{"GamificationRepository.CreateBadge", func() error {
			return NewGamificationRepository(db).CreateBadge(ctx, badge)
		}},
		{"GamificationRepository.UpsertUserBadge", func() error {
			return NewGamificationRepository(db).UpsertUserBadge(ctx, userBadge)
		}},
		{"GamificationRepository.UpsertLeaderboard", func() error {
			return NewGamificationRepository(db).UpsertLeaderboard(ctx, leaderboard)
		}},
		{"ReferralRepository.CreateReferral", func() error {
			return NewReferralRepository(db).CreateReferral(ctx, referral)
		}},
		{"ReferralRepository.CreateReferralReward", func() error {
			return NewReferralRepository(db).CreateReferralReward(ctx, reward)
		}},
		{"ReferralRepository.UpdateReferralReferred", func() error {
			return NewReferralRepository(db).UpdateReferralReferred(ctx, id, userID)
		}},
		{"ReferralRepository.CompleteReferral", func() error {
			return NewReferralRepository(db).CompleteReferral(ctx, id)
		}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Error(t, tt.call())
		})
	}
}

func TestQueryMethodsReturnError(t *testing.T) {
	t.Parallel()

	db := newFailingPool(t)
	ctx := context.Background()
	id := uuid.New()
	userID := uuid.New()
	filter := model.SearchFilter{Page: 1, PageSize: 10}
	start := time.Now()
	end := start.Add(time.Hour)

	rating := 4
	from := start
	to := end
	filterWithOptions := model.SearchFilter{
		Page:        1,
		PageSize:    10,
		Rating:      &rating,
		EntityTypes: []string{"restaurant"},
		UserID:      &userID,
		DateFrom:    &from,
		DateTo:      &to,
		SortBy:      "rating",
	}

	tests := []struct {
		name string
		call func() error
	}{
		{"ReviewRepository.GetReviewByID", func() error {
			_, err := NewReviewRepository(db).GetReviewByID(ctx, id)
			return err
		}},
		{"ReviewRepository.GetReviewsByEntity", func() error {
			_, _, err := NewReviewRepository(db).GetReviewsByEntity(ctx, "restaurant", id, filterWithOptions)
			return err
		}},
		{"ReviewRepository.GetReviewReplies", func() error {
			_, err := NewReviewRepository(db).GetReviewReplies(ctx, id)
			return err
		}},
		{"ReviewRepository.ListReviewsForModeration", func() error {
			_, _, err := NewReviewRepository(db).ListReviewsForModeration(ctx, "pending", filterWithOptions)
			return err
		}},
		{"SocialRepository.GetPostByID", func() error {
			_, err := NewSocialRepository(db).GetPostByID(ctx, id)
			return err
		}},
		{"SocialRepository.GetFeed", func() error {
			_, _, err := NewSocialRepository(db).GetFeed(ctx, userID, filter)
			return err
		}},
		{"SocialRepository.GetComments", func() error {
			_, _, err := NewSocialRepository(db).GetComments(ctx, id, filter)
			return err
		}},
		{"SocialRepository.HasLike", func() error {
			_, err := NewSocialRepository(db).HasLike(ctx, userID, "post", id)
			return err
		}},
		{"NotificationRepository.GetNotifications", func() error {
			_, _, err := NewNotificationRepository(db).GetNotifications(ctx, userID, filter)
			return err
		}},
		{"NotificationRepository.GetTemplateByName", func() error {
			_, err := NewNotificationRepository(db).GetTemplateByName(ctx, "welcome")
			return err
		}},
		{"NotificationRepository.ListTemplates", func() error {
			_, err := NewNotificationRepository(db).ListTemplates(ctx)
			return err
		}},
		{"NotificationRepository.GetPreference", func() error {
			_, err := NewNotificationRepository(db).GetPreference(ctx, userID, "order")
			return err
		}},
		{"NotificationRepository.ListPreferences", func() error {
			_, err := NewNotificationRepository(db).ListPreferences(ctx, userID)
			return err
		}},
		{"NotificationRepository.CountUnread", func() error {
			_, err := NewNotificationRepository(db).CountUnread(ctx, userID)
			return err
		}},
		{"GamificationRepository.GetBadges", func() error {
			_, err := NewGamificationRepository(db).GetBadges(ctx)
			return err
		}},
		{"GamificationRepository.GetUserBadges", func() error {
			_, err := NewGamificationRepository(db).GetUserBadges(ctx, userID)
			return err
		}},
		{"GamificationRepository.GetLeaderboard", func() error {
			_, _, err := NewGamificationRepository(db).GetLeaderboard(ctx, "weekly", "orders", filter)
			return err
		}},
		{"GamificationRepository.GetBadgeByID", func() error {
			_, err := NewGamificationRepository(db).GetBadgeByID(ctx, id)
			return err
		}},
		{"GamificationRepository.GetUserBadge", func() error {
			_, err := NewGamificationRepository(db).GetUserBadge(ctx, userID, id)
			return err
		}},
		{"GamificationRepository.AggregateLeaderboard", func() error {
			_, err := NewGamificationRepository(db).AggregateLeaderboard(ctx, "reviews", start, end)
			return err
		}},
		{"GamificationRepository.GetLeaderboardFiltered", func() error {
			_, _, err := NewGamificationRepository(db).GetLeaderboardFiltered(ctx, "weekly", "orders", 10)
			return err
		}},
		{"ReferralRepository.GetReferralByCode", func() error {
			_, err := NewReferralRepository(db).GetReferralByCode(ctx, "CODE")
			return err
		}},
		{"ReferralRepository.GetReferralByID", func() error {
			_, err := NewReferralRepository(db).GetReferralByID(ctx, id)
			return err
		}},
		{"ReferralRepository.GetReferralByReferredID", func() error {
			_, err := NewReferralRepository(db).GetReferralByReferredID(ctx, userID)
			return err
		}},
		{"ReferralRepository.ListReferralsByReferrer", func() error {
			_, err := NewReferralRepository(db).ListReferralsByReferrer(ctx, userID)
			return err
		}},
		{"ReferralRepository.ListRewardsByUser", func() error {
			_, err := NewReferralRepository(db).ListRewardsByUser(ctx, userID)
			return err
		}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Error(t, tt.call())
		})
	}
}

func TestRepositoryScanErrorPaths(t *testing.T) {
	t.Parallel()

	db := newFakePoolRows(t)
	ctx := context.Background()
	id := uuid.New()
	userID := uuid.New()
	filter := model.SearchFilter{Page: 1, PageSize: 10}

	review, err := NewReviewRepository(db).GetReviewByID(ctx, id)
	assert.Error(t, err)
	assert.Nil(t, review)
	_, _, err = NewReviewRepository(db).GetReviewsByEntity(ctx, "restaurant", id, filter)
	assert.Error(t, err)
	_, err = NewReviewRepository(db).GetReviewReplies(ctx, id)
	assert.Error(t, err)
	_, _, err = NewReviewRepository(db).ListReviewsForModeration(ctx, "pending", filter)
	assert.Error(t, err)

	post, err := NewSocialRepository(db).GetPostByID(ctx, id)
	assert.Error(t, err)
	assert.Nil(t, post)
	_, _, err = NewSocialRepository(db).GetFeed(ctx, userID, filter)
	assert.Error(t, err)

	_, err = NewNotificationRepository(db).ListTemplates(ctx)
	assert.Error(t, err)
	_, err = NewNotificationRepository(db).ListPreferences(ctx, userID)
	assert.Error(t, err)

	_, err = NewGamificationRepository(db).GetBadges(ctx)
	assert.Error(t, err)
	_, err = NewGamificationRepository(db).GetUserBadges(ctx, userID)
	assert.Error(t, err)
	_, _, err = NewGamificationRepository(db).GetLeaderboard(ctx, "weekly", "orders", filter)
	assert.Error(t, err)
	_, err = NewGamificationRepository(db).AggregateLeaderboard(ctx, "reviews", time.Now(), time.Now())
	assert.Error(t, err)
	_, _, err = NewGamificationRepository(db).GetLeaderboardFiltered(ctx, "weekly", "orders", 5)
	assert.Error(t, err)

	_, err = NewReferralRepository(db).ListReferralsByReferrer(ctx, userID)
	assert.Error(t, err)
	_, err = NewReferralRepository(db).ListRewardsByUser(ctx, userID)
	assert.Error(t, err)
}

func TestRepositorySuccessPaths(t *testing.T) {
	t.Parallel()

	db := newFakePool(t)
	ctx := context.Background()
	id := uuid.New()
	userID := uuid.New()
	otherID := uuid.New()
	now := time.Now()
	filter := model.SearchFilter{Page: 1, PageSize: 10}

	t.Run("ReviewRepository", func(t *testing.T) {
		repo := NewReviewRepository(db)
		review := &model.Review{
			ID:         id,
			UserID:     userID,
			EntityType: "restaurant",
			EntityID:   otherID,
			Rating:     decimal.NewFromFloat(4.5),
			Status:     "pending",
			CreatedAt:  now,
			UpdatedAt:  now,
		}
		require.NoError(t, repo.CreateReview(ctx, review))

		// The fake server returns no rows, so lookups surface ErrNoRows.
		got, err := repo.GetReviewByID(ctx, id)
		assert.Error(t, err)
		assert.Nil(t, got)

		reviews, total, err := repo.GetReviewsByEntity(ctx, "restaurant", otherID, filter)
		require.NoError(t, err)
		assert.Empty(t, reviews)
		assert.Equal(t, int64(0), total)

		require.NoError(t, repo.CreateReviewReply(ctx, &model.ReviewReply{
			ID: id, ReviewID: otherID, UserID: userID, Content: "reply", CreatedAt: now, UpdatedAt: now,
		}))
		replies, err := repo.GetReviewReplies(ctx, otherID)
		require.NoError(t, err)
		assert.Empty(t, replies)

		require.NoError(t, repo.UpdateReviewStatus(ctx, id, "approved"))
		require.NoError(t, repo.IncrementHelpfulCount(ctx, id))

		moderation, total, err := repo.ListReviewsForModeration(ctx, "pending", filter)
		require.NoError(t, err)
		assert.Empty(t, moderation)
		assert.Equal(t, int64(0), total)
	})

	t.Run("SocialRepository", func(t *testing.T) {
		repo := NewSocialRepository(db)
		require.NoError(t, repo.CreatePost(ctx, &model.SocialPost{
			ID: id, UserID: userID, Content: "hello", CreatedAt: now, UpdatedAt: now,
		}))

		post, err := repo.GetPostByID(ctx, id)
		assert.Error(t, err)
		assert.Nil(t, post)

		posts, total, err := repo.GetFeed(ctx, userID, filter)
		require.NoError(t, err)
		assert.Empty(t, posts)
		assert.Equal(t, int64(0), total)

		require.NoError(t, repo.CreateComment(ctx, &model.SocialComment{
			ID: id, PostID: otherID, UserID: userID, Content: "nice", CreatedAt: now, UpdatedAt: now,
		}))
		// GetComments passes more arguments than the single placeholder in its
		// query, so pgx rejects the call client-side.
		comments, total, err := repo.GetComments(ctx, otherID, filter)
		assert.Error(t, err)
		assert.Nil(t, comments)
		assert.Equal(t, int64(0), total)

		require.NoError(t, repo.AddLike(ctx, &model.SocialLike{
			ID: id, UserID: userID, EntityType: "post", EntityID: otherID, CreatedAt: now,
		}))
		require.NoError(t, repo.RemoveLike(ctx, userID, "post", otherID))
		require.NoError(t, repo.UpdatePostCounters(ctx, otherID, 1, 1))

		exists, err := repo.HasLike(ctx, userID, "post", otherID)
		require.NoError(t, err)
		assert.False(t, exists)
	})

	t.Run("SocialRepositoryHasLikeTrue", func(t *testing.T) {
		existsDB := newFakePoolWith(t, 0, true)
		exists, err := NewSocialRepository(existsDB).HasLike(ctx, userID, "post", otherID)
		require.NoError(t, err)
		assert.True(t, exists)
	})

	t.Run("NotificationRepository", func(t *testing.T) {
		repo := NewNotificationRepository(db)
		require.NoError(t, repo.CreateNotification(ctx, &model.Notification{
			ID: id, UserID: userID, Type: "order", CreatedAt: now,
		}))

		// GetNotifications passes more arguments than the single placeholder in
		// its query, so pgx rejects the call client-side.
		notifications, total, err := repo.GetNotifications(ctx, userID, filter)
		assert.Error(t, err)
		assert.Nil(t, notifications)
		assert.Equal(t, int64(0), total)

		// MarkAsRead binds only one of its two placeholders.
		assert.Error(t, repo.MarkAsRead(ctx, id, userID))

		require.NoError(t, repo.CreateTemplate(ctx, &model.NotificationTemplate{
			ID: id, Name: "welcome", CreatedAt: now, UpdatedAt: now,
		}))
		tmpl, err := repo.GetTemplateByName(ctx, "welcome")
		assert.Error(t, err)
		assert.Nil(t, tmpl)

		templates, err := repo.ListTemplates(ctx)
		require.NoError(t, err)
		assert.Empty(t, templates)

		pref, err := repo.GetPreference(ctx, userID, "order")
		assert.Error(t, err)
		assert.Nil(t, pref)

		require.NoError(t, repo.UpsertPreference(ctx, &model.NotificationPreference{
			ID: id, UserID: userID, Type: "order", CreatedAt: now, UpdatedAt: now,
		}))
		prefs, err := repo.ListPreferences(ctx, userID)
		require.NoError(t, err)
		assert.Empty(t, prefs)

		require.NoError(t, repo.MarkSent(ctx, id))

		countDB := newFakePoolWith(t, 7, false)
		count, err := NewNotificationRepository(countDB).CountUnread(ctx, userID)
		require.NoError(t, err)
		assert.Equal(t, int64(7), count)
	})

	t.Run("GamificationRepository", func(t *testing.T) {
		repo := NewGamificationRepository(db)
		badges, err := repo.GetBadges(ctx)
		require.NoError(t, err)
		assert.Empty(t, badges)

		userBadges, err := repo.GetUserBadges(ctx, userID)
		require.NoError(t, err)
		assert.Empty(t, userBadges)

		leaderboard, total, err := repo.GetLeaderboard(ctx, "weekly", "orders", filter)
		require.NoError(t, err)
		assert.Empty(t, leaderboard)
		assert.Equal(t, int64(0), total)

		require.NoError(t, repo.CreateBadge(ctx, &model.Badge{
			ID: id, Name: "b", CreatedAt: now, UpdatedAt: now,
		}))
		badge, err := repo.GetBadgeByID(ctx, id)
		assert.Error(t, err)
		assert.Nil(t, badge)

		userBadge, err := repo.GetUserBadge(ctx, userID, id)
		assert.Error(t, err)
		assert.Nil(t, userBadge)

		require.NoError(t, repo.UpsertUserBadge(ctx, &model.UserBadge{
			ID: id, UserID: userID, BadgeID: otherID, CreatedAt: now,
		}))

		entries, err := repo.AggregateLeaderboard(ctx, "reviews", now, now.Add(time.Hour))
		require.NoError(t, err)
		assert.Empty(t, entries)

		require.NoError(t, repo.UpsertLeaderboard(ctx, &model.Leaderboard{
			ID: id, UserID: userID, Period: "weekly", Category: "orders", CreatedAt: now,
		}))

		filtered, total, err := repo.GetLeaderboardFiltered(ctx, "weekly", "orders", 5)
		require.NoError(t, err)
		assert.Empty(t, filtered)
		assert.Equal(t, int64(0), total)
	})

	t.Run("ReferralRepository", func(t *testing.T) {
		repo := NewReferralRepository(db)
		require.NoError(t, repo.CreateReferral(ctx, &model.Referral{
			ID: id, ReferrerID: userID, Code: "CODE", CreatedAt: now, UpdatedAt: now,
		}))

		referral, err := repo.GetReferralByCode(ctx, "CODE")
		assert.Error(t, err)
		assert.Nil(t, referral)

		require.NoError(t, repo.CreateReferralReward(ctx, &model.ReferralReward{
			ID: id, ReferralID: otherID, UserID: userID, CreatedAt: now,
		}))

		byID, err := repo.GetReferralByID(ctx, id)
		assert.Error(t, err)
		assert.Nil(t, byID)

		byReferred, err := repo.GetReferralByReferredID(ctx, userID)
		assert.Error(t, err)
		assert.Nil(t, byReferred)

		require.NoError(t, repo.UpdateReferralReferred(ctx, id, userID))
		require.NoError(t, repo.CompleteReferral(ctx, id))

		referrals, err := repo.ListReferralsByReferrer(ctx, userID)
		require.NoError(t, err)
		assert.Empty(t, referrals)

		rewards, err := repo.ListRewardsByUser(ctx, userID)
		require.NoError(t, err)
		assert.Empty(t, rewards)
	})
}