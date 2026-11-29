package service

import (
	"context"
	"errors"
	"reflect"
	"strconv"
	"testing"
	"time"
	"unsafe"

	"github.com/bhukkad/engagement-go/internal/model"
	"github.com/bhukkad/engagement-go/internal/repository"
	"github.com/bhukkad/platform-go/v2/database"
	"github.com/bhukkad/platform-go/v2/kafka"
	"github.com/bhukkad/platform-go/v2/observability/logging"
	"github.com/google/uuid"
	kafkaio "github.com/segmentio/kafka-go"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// newTestKafkaProducer builds a Producer whose unexported writer is non-nil but
// has no broker address, so WriteJSON fails fast instead of panicking or dialing.
func newTestKafkaProducer(t *testing.T) *kafka.Producer {
	t.Helper()

	p := &kafka.Producer{}
	rv := reflect.ValueOf(p).Elem()

	metricsField := rv.FieldByName("metrics")
	reflect.NewAt(metricsField.Type(), unsafe.Pointer(metricsField.UnsafeAddr())).
		Elem().Set(reflect.ValueOf(&kafka.ProducerMetrics{}))

	writerField := rv.FieldByName("writer")
	writer := &kafkaio.Writer{Topic: "test"}
	reflect.NewAt(writerField.Type(), unsafe.Pointer(writerField.UnsafeAddr())).
		Elem().Set(reflect.ValueOf(writer))

	return p
}

func newTestService(t *testing.T, db *database.Pool) *EngagementService {
	t.Helper()
	return NewEngagementService(
		repository.NewReviewRepository(db),
		repository.NewSocialRepository(db),
		repository.NewNotificationRepository(db),
		repository.NewGamificationRepository(db),
		repository.NewReferralRepository(db),
		repository.NewFraudRepository(db),
		repository.NewLiveStreamRepository(db),
		repository.NewSurveyRepository(db),
		repository.NewGrowthRepository(db),
		repository.NewSupportRepository(db),
		newTestKafkaProducer(t),
		nil,
	)
}

func newTestServiceWithSenders(t *testing.T, db *database.Pool, senders map[string]NotificationSender) *EngagementService {
	t.Helper()
	return NewEngagementServiceWithSenders(
		repository.NewReviewRepository(db),
		repository.NewSocialRepository(db),
		repository.NewNotificationRepository(db),
		repository.NewGamificationRepository(db),
		repository.NewReferralRepository(db),
		repository.NewFraudRepository(db),
		repository.NewLiveStreamRepository(db),
		repository.NewSurveyRepository(db),
		repository.NewGrowthRepository(db),
		repository.NewSupportRepository(db),
		newTestKafkaProducer(t),
		nil,
		senders,
	)
}

type failingSender struct {
	err error
}

func (f failingSender) Send(ctx context.Context, msg NotificationMessage) error {
	return f.err
}

func TestConstructors(t *testing.T) {
	t.Parallel()

	db := newFakePool(t)
	svc := NewEngagementService(
		repository.NewReviewRepository(db),
		repository.NewSocialRepository(db),
		repository.NewNotificationRepository(db),
		repository.NewGamificationRepository(db),
		repository.NewReferralRepository(db),
		repository.NewFraudRepository(db),
		repository.NewLiveStreamRepository(db),
		repository.NewSurveyRepository(db),
		repository.NewGrowthRepository(db),
		repository.NewSupportRepository(db),
		newTestKafkaProducer(t),
		nil,
	)
	assert.NotNil(t, svc)

	custom := NewEngagementServiceWithSenders(
		repository.NewReviewRepository(db),
		repository.NewSocialRepository(db),
		repository.NewNotificationRepository(db),
		repository.NewGamificationRepository(db),
		repository.NewReferralRepository(db),
		repository.NewFraudRepository(db),
		repository.NewLiveStreamRepository(db),
		repository.NewSurveyRepository(db),
		repository.NewGrowthRepository(db),
		repository.NewSupportRepository(db),
		newTestKafkaProducer(t),
		nil,
		map[string]NotificationSender{"push": NewLogNotificationSender("push", nil)},
	)
	assert.NotNil(t, custom)
}

func TestReviewLifecycle(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	uid := uuid.New()
	eid := uuid.New()

	t.Run("create review success", func(t *testing.T) {
		svc := newTestService(t, newFakePool(t))
		review := &model.Review{
			UserID:     uid,
			EntityType: "restaurant",
			EntityID:   eid,
			Rating:     decimal.NewFromFloat(4.5),
			Content:    "great",
		}
		require.NoError(t, svc.CreateReview(ctx, review))
		assert.NotEqual(t, uuid.Nil, review.ID)
		assert.Equal(t, "pending", review.Status)
		assert.Equal(t, 0, review.HelpfulCount)
		assert.False(t, review.CreatedAt.IsZero())
		assert.False(t, review.UpdatedAt.IsZero())
	})

	t.Run("create review repository error", func(t *testing.T) {
		svc := newTestService(t, newFailingPool(t))
		assert.Error(t, svc.CreateReview(ctx, &model.Review{UserID: uid}))
	})

	t.Run("get review not found", func(t *testing.T) {
		svc := newTestService(t, newFakePool(t))
		review, err := svc.GetReview(ctx, uuid.New())
		assert.Error(t, err)
		assert.Nil(t, review)
	})

	t.Run("get reviews by entity", func(t *testing.T) {
		svc := newTestService(t, newFakePool(t))
		reviews, total, err := svc.GetReviewsByEntity(ctx, "restaurant", eid, model.SearchFilter{Page: 1, PageSize: 10})
		require.NoError(t, err)
		assert.Empty(t, reviews)
		assert.Equal(t, int64(0), total)
	})

	t.Run("moderate review", func(t *testing.T) {
		svc := newTestService(t, newFakePool(t))
		for _, status := range []string{"pending", "approved", "rejected"} {
			require.NoError(t, svc.ModerateReview(ctx, uuid.New(), status))
		}
	})

	t.Run("moderate review invalid status", func(t *testing.T) {
		svc := newTestService(t, newFakePool(t))
		err := svc.ModerateReview(ctx, uuid.New(), "bogus")
		require.Error(t, err)
		assert.Contains(t, err.Error(), "invalid moderation status")
	})

	t.Run("moderate review repository error", func(t *testing.T) {
		svc := newTestService(t, newFailingPool(t))
		assert.Error(t, svc.ModerateReview(ctx, uuid.New(), "approved"))
	})

	t.Run("mark helpful", func(t *testing.T) {
		svc := newTestService(t, newFakePool(t))
		require.NoError(t, svc.MarkReviewHelpful(ctx, uuid.New()))
	})

	t.Run("mark helpful repository error", func(t *testing.T) {
		svc := newTestService(t, newFailingPool(t))
		assert.Error(t, svc.MarkReviewHelpful(ctx, uuid.New()))
	})

	t.Run("post reply", func(t *testing.T) {
		svc := newTestService(t, newFakePool(t))
		reply, err := svc.PostReviewReply(ctx, uuid.New(), uid, " thanks ")
		require.NoError(t, err)
		require.NotNil(t, reply)
		assert.Equal(t, "thanks", reply.Content)
		assert.NotEqual(t, uuid.Nil, reply.ID)
	})

	t.Run("post reply empty content", func(t *testing.T) {
		svc := newTestService(t, newFakePool(t))
		reply, err := svc.PostReviewReply(ctx, uuid.New(), uid, "   ")
		assert.Error(t, err)
		assert.Nil(t, reply)
	})

	t.Run("post reply repository error", func(t *testing.T) {
		svc := newTestService(t, newFailingPool(t))
		_, err := svc.PostReviewReply(ctx, uuid.New(), uid, "reply")
		assert.Error(t, err)
	})

	t.Run("get review replies", func(t *testing.T) {
		svc := newTestService(t, newFakePool(t))
		replies, err := svc.GetReviewReplies(ctx, uuid.New())
		require.NoError(t, err)
		assert.Empty(t, replies)
	})

	t.Run("list reviews for moderation", func(t *testing.T) {
		svc := newTestService(t, newFakePool(t))
		reviews, total, err := svc.ListReviewsForModeration(ctx, "pending", model.SearchFilter{Page: 1, PageSize: 10})
		require.NoError(t, err)
		assert.Empty(t, reviews)
		assert.Equal(t, int64(0), total)
	})
}

func TestSocialLifecycle(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	uid := uuid.New()
	pid := uuid.New()

	t.Run("create post success", func(t *testing.T) {
		svc := newTestService(t, newFakePool(t))
		post := &model.SocialPost{UserID: uid, Content: "hello", Tags: []string{"food"}}
		require.NoError(t, svc.CreatePost(ctx, post))
		assert.NotEqual(t, uuid.Nil, post.ID)
		assert.Equal(t, 0, post.LikesCount)
		assert.Equal(t, 0, post.CommentsCount)
		assert.Equal(t, 0, post.SharesCount)
	})

	t.Run("create post repository error", func(t *testing.T) {
		svc := newTestService(t, newFailingPool(t))
		assert.Error(t, svc.CreatePost(ctx, &model.SocialPost{UserID: uid}))
	})

	t.Run("get post not found", func(t *testing.T) {
		svc := newTestService(t, newFakePool(t))
		post, err := svc.GetPost(ctx, uuid.New())
		assert.Error(t, err)
		assert.Nil(t, post)
	})

	t.Run("get feed", func(t *testing.T) {
		svc := newTestService(t, newFakePool(t))
		posts, total, err := svc.GetFeed(ctx, uid, model.SearchFilter{Page: 1, PageSize: 10})
		require.NoError(t, err)
		assert.Empty(t, posts)
		assert.Equal(t, int64(0), total)
	})

	t.Run("create comment", func(t *testing.T) {
		svc := newTestService(t, newFakePool(t))
		comment, err := svc.CreateComment(ctx, pid, uid, " nice ", nil)
		require.NoError(t, err)
		require.NotNil(t, comment)
		assert.Equal(t, "nice", comment.Content)
		assert.Nil(t, comment.ParentID)
	})

	t.Run("create comment with parent", func(t *testing.T) {
		svc := newTestService(t, newFakePool(t))
		parent := uuid.New()
		comment, err := svc.CreateComment(ctx, pid, uid, "reply", &parent)
		require.NoError(t, err)
		require.NotNil(t, comment.ParentID)
		assert.Equal(t, parent, *comment.ParentID)
	})

	t.Run("create comment empty", func(t *testing.T) {
		svc := newTestService(t, newFakePool(t))
		comment, err := svc.CreateComment(ctx, pid, uid, "  ", nil)
		assert.Error(t, err)
		assert.Nil(t, comment)
	})

	t.Run("create comment repository error", func(t *testing.T) {
		svc := newTestService(t, newFailingPool(t))
		_, err := svc.CreateComment(ctx, pid, uid, "nice", nil)
		assert.Error(t, err)
	})

	t.Run("get comments", func(t *testing.T) {
		svc := newTestService(t, newFakePool(t))
		comments, _, err := svc.GetComments(ctx, pid, model.SearchFilter{Page: 1, PageSize: 10})
		assert.Error(t, err)
		assert.Nil(t, comments)
	})

	t.Run("toggle like add", func(t *testing.T) {
		svc := newTestService(t, newFakePoolWith(t, 0, false))
		liked, err := svc.ToggleLike(ctx, uid, "post", pid)
		require.NoError(t, err)
		assert.True(t, liked)
	})

	t.Run("toggle like remove", func(t *testing.T) {
		svc := newTestService(t, newFakePoolWith(t, 0, true))
		liked, err := svc.ToggleLike(ctx, uid, "post", pid)
		require.NoError(t, err)
		assert.False(t, liked)
	})

	t.Run("toggle like comment entity", func(t *testing.T) {
		svc := newTestService(t, newFakePoolWith(t, 0, false))
		liked, err := svc.ToggleLike(ctx, uid, "comment", pid)
		require.NoError(t, err)
		assert.True(t, liked)
	})

	t.Run("toggle like repository error", func(t *testing.T) {
		svc := newTestService(t, newFailingPool(t))
		_, err := svc.ToggleLike(ctx, uid, "post", pid)
		assert.Error(t, err)
	})
}

func TestNotificationLifecycle(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	uid := uuid.New()

	t.Run("create notification", func(t *testing.T) {
		svc := newTestService(t, newFakePool(t))
		n := &model.Notification{UserID: uid, Type: "order", Title: "t", Message: "m"}
		require.NoError(t, svc.CreateNotification(ctx, n))
		assert.NotEqual(t, uuid.Nil, n.ID)
		assert.False(t, n.IsRead)
	})

	t.Run("create notification repository error", func(t *testing.T) {
		svc := newTestService(t, newFailingPool(t))
		assert.Error(t, svc.CreateNotification(ctx, &model.Notification{UserID: uid}))
	})

	t.Run("get notifications", func(t *testing.T) {
		svc := newTestService(t, newFakePool(t))
		notifications, _, err := svc.GetNotifications(ctx, uid, model.SearchFilter{Page: 1, PageSize: 10})
		assert.Error(t, err)
		assert.Nil(t, notifications)
	})

	t.Run("mark notification read", func(t *testing.T) {
		svc := newTestService(t, newFakePool(t))
		assert.Error(t, svc.MarkNotificationRead(ctx, uuid.New(), uid))
	})

	t.Run("send notification defaults to in_app", func(t *testing.T) {
		svc := newTestService(t, newFakePool(t))
		n, err := svc.SendNotification(ctx, &model.SendNotificationRequest{
			UserID:  uid,
			Type:    "order",
			Title:   "Order ready",
			Message: "Your order is ready",
		})
		require.NoError(t, err)
		require.NotNil(t, n)
		assert.Equal(t, []string{"in_app"}, n.Channels)
		assert.Equal(t, "normal", n.Priority)
		assert.False(t, n.IsRead)
	})

	t.Run("send notification all channels", func(t *testing.T) {
		svc := newTestService(t, newFakePool(t))
		n, err := svc.SendNotification(ctx, &model.SendNotificationRequest{
			UserID:   uid,
			Type:     "promotion",
			Title:    "Offer",
			Message:  "50% off",
			Priority: "URGENT",
			Channels: []string{"push", "email", "sms", "in_app"},
			Email:    "user@example.com",
			Phone:    "+15551234567",
			Data:     map[string]string{"code": "HALFOFF"},
		})
		require.NoError(t, err)
		require.NotNil(t, n)
		assert.ElementsMatch(t, []string{"push", "email", "sms", "in_app"}, n.Channels)
		assert.Equal(t, "urgent", n.Priority)
		assert.NotEmpty(t, n.Data)
	})

	t.Run("send notification requires user id", func(t *testing.T) {
		svc := newTestService(t, newFakePool(t))
		n, err := svc.SendNotification(ctx, &model.SendNotificationRequest{Type: "order"})
		assert.Error(t, err)
		assert.Nil(t, n)
	})

	t.Run("send notification template not found", func(t *testing.T) {
		svc := newTestService(t, newFakePool(t))
		n, err := svc.SendNotification(ctx, &model.SendNotificationRequest{
			UserID:   uid,
			Type:     "order",
			Template: "welcome",
		})
		assert.Error(t, err)
		assert.Nil(t, n)
	})

	t.Run("send notification channel failure", func(t *testing.T) {
		db := newFakePool(t)
		svc := newTestServiceWithSenders(t, db, map[string]NotificationSender{
			"push": failingSender{err: errors.New("push down")},
		})
		n, err := svc.SendNotification(ctx, &model.SendNotificationRequest{
			UserID:   uid,
			Type:     "order",
			Channels: []string{"push"},
		})
		assert.Error(t, err)
		require.NotNil(t, n)
		assert.Equal(t, []string{"push"}, n.Channels)
	})

	t.Run("list templates", func(t *testing.T) {
		svc := newTestService(t, newFakePool(t))
		templates, err := svc.ListTemplates(ctx)
		require.NoError(t, err)
		assert.Empty(t, templates)
	})

	t.Run("list preferences", func(t *testing.T) {
		svc := newTestService(t, newFakePool(t))
		prefs, err := svc.ListPreferences(ctx, uid)
		require.NoError(t, err)
		assert.Empty(t, prefs)
	})

	t.Run("update preference", func(t *testing.T) {
		svc := newTestService(t, newFakePool(t))
		pref, err := svc.UpdatePreference(ctx, uid, &model.NotificationPreferenceUpdate{
			Type:         "order",
			EmailEnabled: true,
		})
		require.NoError(t, err)
		require.NotNil(t, pref)
		assert.Equal(t, "immediate", pref.Frequency)
		assert.True(t, pref.EmailEnabled)
	})

	t.Run("update preference repository error", func(t *testing.T) {
		svc := newTestService(t, newFailingPool(t))
		_, err := svc.UpdatePreference(ctx, uid, &model.NotificationPreferenceUpdate{Type: "order"})
		assert.Error(t, err)
	})

	t.Run("count unread", func(t *testing.T) {
		svc := newTestService(t, newFakePoolWith(t, 3, false))
		count, err := svc.CountUnreadNotifications(ctx, uid)
		require.NoError(t, err)
		assert.Equal(t, int64(3), count)
	})

	t.Run("count unread repository error", func(t *testing.T) {
		svc := newTestService(t, newFailingPool(t))
		_, err := svc.CountUnreadNotifications(ctx, uid)
		assert.Error(t, err)
	})
}

func TestGamification(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	uid := uuid.New()
	bid := uuid.New()

	t.Run("get badges", func(t *testing.T) {
		svc := newTestService(t, newFakePool(t))
		badges, err := svc.GetBadges(ctx)
		require.NoError(t, err)
		assert.Empty(t, badges)
	})

	t.Run("get user badges", func(t *testing.T) {
		svc := newTestService(t, newFakePool(t))
		badges, err := svc.GetUserBadges(ctx, uid)
		require.NoError(t, err)
		assert.Empty(t, badges)
	})

	t.Run("get leaderboard", func(t *testing.T) {
		svc := newTestService(t, newFakePool(t))
		entries, total, err := svc.GetLeaderboard(ctx, "weekly", "orders", model.SearchFilter{Page: 1, PageSize: 10})
		require.NoError(t, err)
		assert.Empty(t, entries)
		assert.Equal(t, int64(0), total)
	})

	t.Run("award badge not found", func(t *testing.T) {
		svc := newTestService(t, newFakePool(t))
		ub, err := svc.AwardBadge(ctx, uid, bid)
		assert.Error(t, err)
		assert.Nil(t, ub)
	})

	t.Run("award badge repository error", func(t *testing.T) {
		svc := newTestService(t, newFailingPool(t))
		_, err := svc.AwardBadge(ctx, uid, bid)
		assert.Error(t, err)
	})

	t.Run("update badge progress negative", func(t *testing.T) {
		svc := newTestService(t, newFakePool(t))
		_, err := svc.UpdateBadgeProgress(ctx, uid, bid, -1)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "non-negative")
	})

	t.Run("update badge progress badge not found", func(t *testing.T) {
		svc := newTestService(t, newFakePool(t))
		_, err := svc.UpdateBadgeProgress(ctx, uid, bid, 5)
		assert.Error(t, err)
	})

	t.Run("compute leaderboard defaults", func(t *testing.T) {
		svc := newTestService(t, newFakePool(t))
		entries, err := svc.ComputeLeaderboard(ctx, "", "", 0)
		require.NoError(t, err)
		assert.Empty(t, entries)
	})

	t.Run("compute leaderboard explicit", func(t *testing.T) {
		svc := newTestService(t, newFakePool(t))
		entries, err := svc.ComputeLeaderboard(ctx, "daily", "reviews", 10)
		require.NoError(t, err)
		assert.Empty(t, entries)
	})

	t.Run("compute leaderboard repository error", func(t *testing.T) {
		svc := newTestService(t, newFailingPool(t))
		_, err := svc.ComputeLeaderboard(ctx, "weekly", "orders", 0)
		assert.Error(t, err)
	})
}

func TestReferrals(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	uid := uuid.New()
	other := uuid.New()

	t.Run("create referral", func(t *testing.T) {
		svc := newTestService(t, newFakePool(t))
		ref := &model.Referral{ReferrerID: uid, Code: "ABC", RewardType: "credit", RewardValue: "10"}
		require.NoError(t, svc.CreateReferral(ctx, ref))
		assert.NotEqual(t, uuid.Nil, ref.ID)
		assert.Equal(t, "pending", ref.Status)
	})

	t.Run("create referral repository error", func(t *testing.T) {
		svc := newTestService(t, newFailingPool(t))
		assert.Error(t, svc.CreateReferral(ctx, &model.Referral{ReferrerID: uid}))
	})

	t.Run("get referral by code not found", func(t *testing.T) {
		svc := newTestService(t, newFakePool(t))
		ref, err := svc.GetReferralByCode(ctx, "ABC")
		assert.Error(t, err)
		assert.Nil(t, ref)
	})

	t.Run("apply referral empty code", func(t *testing.T) {
		svc := newTestService(t, newFakePool(t))
		ref, err := svc.ApplyReferral(ctx, other, "   ")
		assert.Error(t, err)
		assert.Nil(t, ref)
	})

	t.Run("apply referral invalid code", func(t *testing.T) {
		svc := newTestService(t, newFakePool(t))
		ref, err := svc.ApplyReferral(ctx, other, "abc")
		require.Error(t, err)
		assert.Contains(t, err.Error(), "invalid referral code")
		assert.Nil(t, ref)
	})

	t.Run("complete referral not found", func(t *testing.T) {
		svc := newTestService(t, newFakePool(t))
		reward, err := svc.CompleteReferral(ctx, other, "order-1")
		require.Error(t, err)
		assert.Contains(t, err.Error(), "referral not found")
		assert.Nil(t, reward)
	})

	t.Run("list referrals", func(t *testing.T) {
		svc := newTestService(t, newFakePool(t))
		refs, err := svc.ListReferrals(ctx, uid)
		require.NoError(t, err)
		assert.Empty(t, refs)
	})

	t.Run("list referral rewards", func(t *testing.T) {
		svc := newTestService(t, newFakePool(t))
		rewards, err := svc.ListReferralRewards(ctx, uid)
		require.NoError(t, err)
		assert.Empty(t, rewards)
	})
}

func TestNotificationHelpers(t *testing.T) {
	t.Parallel()

	t.Run("default senders", func(t *testing.T) {
		senders := DefaultNotificationSenders(nil)
		require.Len(t, senders, 4)
		for _, channel := range []string{"push", "email", "sms", "in_app"} {
			assert.NotNil(t, senders[channel])
		}
	})

	t.Run("log sender", func(t *testing.T) {
		require.NoError(t, NewLogNotificationSender("push", nil).Send(context.Background(), NotificationMessage{
			Channel: "push", Recipient: "u", Subject: "s", Body: "b",
		}))
	})

	t.Run("log sender with logger", func(t *testing.T) {
		logger := logging.New(logging.Config{Level: "error", Output: "stderr", Format: "json"})
		require.NoError(t, NewLogNotificationSender("email", logger).Send(context.Background(), NotificationMessage{
			Channel: "email", Recipient: "u@example.com", Subject: "s", Body: "b",
		}))
	})

	t.Run("sender for", func(t *testing.T) {
		svc := &EngagementService{}
		assert.Nil(t, svc.senderFor("push"))

		svc.senders = map[string]NotificationSender{"push": NewLogNotificationSender("push", nil)}
		assert.NotNil(t, svc.senderFor("push"))
		assert.Nil(t, svc.senderFor("email"))
	})
}

func TestDefaultPriority(t *testing.T) {
	t.Parallel()

	tests := []struct {
		in   string
		want string
	}{
		{"low", "low"},
		{"NORMAL", "normal"},
		{"High", "high"},
		{"urgent", "urgent"},
		{"", "normal"},
		{"bogus", "normal"},
	}
	for _, tt := range tests {
		assert.Equal(t, tt.want, defaultPriority(tt.in))
	}
}

func TestChannelEnabled(t *testing.T) {
	t.Parallel()

	pref := &model.NotificationPreference{
		EmailEnabled: true,
		PushEnabled:  false,
		SMSEnabled:   true,
		InAppEnabled: true,
	}
	assert.True(t, channelEnabled(pref, "email"))
	assert.False(t, channelEnabled(pref, "push"))
	assert.True(t, channelEnabled(pref, "sms"))
	assert.True(t, channelEnabled(pref, "in_app"))
	assert.False(t, channelEnabled(pref, "carrier-pigeon"))
}

func TestRecipientFor(t *testing.T) {
	t.Parallel()

	req := &model.SendNotificationRequest{
		UserID: uuid.MustParse("00000000-0000-0000-0000-000000000001"),
		Email:  "user@example.com",
		Phone:  "+15551234567",
	}
	assert.Equal(t, "user@example.com", recipientFor("email", req))
	assert.Equal(t, "+15551234567", recipientFor("sms", req))
	assert.Equal(t, req.UserID.String(), recipientFor("push", req))
	assert.Equal(t, req.UserID.String(), recipientFor("in_app", req))
}

func TestBadgeThreshold(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		criteria string
		fallback int
		want     int
	}{
		{name: "empty uses fallback", criteria: "", fallback: 7, want: 7},
		{name: "json threshold", criteria: `{"threshold": 10}`, fallback: 1, want: 10},
		{name: "json target", criteria: `{"target": 5}`, fallback: 1, want: 5},
		{name: "json count string", criteria: `{"count": "7"}`, fallback: 1, want: 7},
		{name: "json points float", criteria: `{"points": 3.9}`, fallback: 1, want: 3},
		{name: "json precedence", criteria: `{"required": 1, "threshold": 2}`, fallback: 1, want: 2},
		{name: "plain number", criteria: "42", fallback: 1, want: 42},
		{name: "invalid json", criteria: "not-json", fallback: 9, want: 9},
		{name: "unknown key", criteria: `{"unknown": 1}`, fallback: 4, want: 4},
		{name: "numeric prefix", criteria: "12abc", fallback: 4, want: 4},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, badgeThreshold(tt.criteria, tt.fallback))
		})
	}
}

func TestNormalizeReferralCode(t *testing.T) {
	t.Parallel()

	assert.Equal(t, "ABC", NormalizeReferralCode("  abc "))
	assert.Equal(t, "", NormalizeReferralCode("   "))
	assert.Equal(t, "A1", NormalizeReferralCode("a1"))
}

func TestResolveChannelsNoPreference(t *testing.T) {
	t.Parallel()

	svc := newTestService(t, newFakePool(t))
	enabled, err := svc.resolveChannels(context.Background(), uuid.New(), "order", []string{"push", "email"})
	require.NoError(t, err)
	assert.Equal(t, []string{"push", "email"}, enabled)
}

func TestResolveChannelsPreferenceError(t *testing.T) {
	t.Parallel()

	svc := newTestService(t, newFailingPool(t))
	_, err := svc.resolveChannels(context.Background(), uuid.New(), "order", []string{"push"})
	assert.Error(t, err)
}

func TestCalculateReferralPayoutZeroPercent(t *testing.T) {
	t.Parallel()

	base := decimal.NewFromInt(100)
	got := CalculateReferralPayout(base, decimal.Zero)
	assert.True(t, got.IsZero())
}

func TestLeaderboardPeriodBoundsUnknown(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.November, 22, 15, 30, 0, 0, time.UTC)
	start, end := LeaderboardPeriodBounds("bogus", now)
	assert.True(t, start.IsZero())
	assert.Equal(t, now.AddDate(100, 0, 0), end)
}

// --- seeded success paths ---------------------------------------------------

const pgTimestampLayout = "2006-01-02 15:04:05+00"

var testTimestamp = time.Date(2026, time.January, 2, 3, 4, 5, 0, time.UTC).Format(pgTimestampLayout)

func seedBadge(f *fakePG, id uuid.UUID, points int, criteria string, active bool) {
	activeValue := "f"
	if active {
		activeValue = "t"
	}
	f.seed("FROM BADGES WHERE ID =", fakeRow{
		oids:   []uint32{oidUUID, oidText, oidText, oidText, oidText, oidText, oidInt4, oidBool, oidTimestamptz, oidTimestamptz},
		values: []string{id.String(), "First Review", "Write a review", "badge.png", "reviews", criteria, strconv.Itoa(points), activeValue, testTimestamp, testTimestamp},
	})
}

func seedUserBadge(f *fakePG, id, userID, badgeID uuid.UUID, progress int, earned *time.Time) {
	earnedValue := nullValue
	if earned != nil {
		earnedValue = earned.UTC().Format(pgTimestampLayout)
	}
	f.seed("FROM USER_BADGES WHERE USER_ID =", fakeRow{
		oids:   []uint32{oidUUID, oidUUID, oidUUID, oidInt4, oidTimestamptz, oidTimestamptz},
		values: []string{id.String(), userID.String(), badgeID.String(), strconv.Itoa(progress), earnedValue, testTimestamp},
	})
}

func seedReferral(f *fakePG, key string, referral fakeRow) {
	f.seed(key, referral)
}

func referralRow(id, referrer uuid.UUID, referred *uuid.UUID, code, status, rewardValue string) fakeRow {
	referredValue := nullValue
	if referred != nil {
		referredValue = referred.String()
	}
	return fakeRow{
		oids: []uint32{
			oidUUID, oidUUID, oidUUID, oidText, oidText, oidText, oidText,
			oidTimestamptz, oidTimestamptz, oidTimestamptz, oidTimestamptz,
		},
		values: []string{
			id.String(), referrer.String(), referredValue, code, status, "credit", rewardValue,
			nullValue, nullValue, testTimestamp, testTimestamp,
		},
	}
}

func TestAwardBadgeSuccess(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	uid := uuid.New()
	bid := uuid.New()

	t.Run("newly earned", func(t *testing.T) {
		db := newFakePoolSeeded(t, func(f *fakePG) {
			seedBadge(f, bid, 5, `{"threshold": 5}`, true)
			seedUserBadge(f, uuid.New(), uid, bid, 0, nil)
		})
		svc := newTestService(t, db)
		ub, err := svc.AwardBadge(ctx, uid, bid)
		require.NoError(t, err)
		require.NotNil(t, ub)
		assert.NotNil(t, ub.EarnedAt)
		assert.Equal(t, 5, ub.Progress)
	})

	t.Run("already earned is idempotent", func(t *testing.T) {
		earned := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
		db := newFakePoolSeeded(t, func(f *fakePG) {
			seedBadge(f, bid, 5, `{"threshold": 5}`, true)
			seedUserBadge(f, uuid.New(), uid, bid, 5, &earned)
		})
		svc := newTestService(t, db)
		ub, err := svc.AwardBadge(ctx, uid, bid)
		require.NoError(t, err)
		require.NotNil(t, ub)
		assert.Equal(t, 5, ub.Progress)
	})

	t.Run("inactive badge", func(t *testing.T) {
		db := newFakePoolSeeded(t, func(f *fakePG) {
			seedBadge(f, bid, 5, `{"threshold": 5}`, false)
		})
		svc := newTestService(t, db)
		ub, err := svc.AwardBadge(ctx, uid, bid)
		assert.Error(t, err)
		assert.Nil(t, ub)
	})
}

func TestUpdateBadgeProgressSuccess(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	uid := uuid.New()
	bid := uuid.New()

	t.Run("reaches threshold", func(t *testing.T) {
		db := newFakePoolSeeded(t, func(f *fakePG) {
			seedBadge(f, bid, 5, `{"threshold": 5}`, true)
			seedUserBadge(f, uuid.New(), uid, bid, 0, nil)
		})
		svc := newTestService(t, db)
		ub, err := svc.UpdateBadgeProgress(ctx, uid, bid, 10)
		require.NoError(t, err)
		require.NotNil(t, ub)
		assert.Equal(t, 10, ub.Progress)
		assert.NotNil(t, ub.EarnedAt)
	})

	t.Run("below threshold", func(t *testing.T) {
		db := newFakePoolSeeded(t, func(f *fakePG) {
			seedBadge(f, bid, 5, `{"threshold": 5}`, true)
			seedUserBadge(f, uuid.New(), uid, bid, 0, nil)
		})
		svc := newTestService(t, db)
		ub, err := svc.UpdateBadgeProgress(ctx, uid, bid, 3)
		require.NoError(t, err)
		require.NotNil(t, ub)
		assert.Equal(t, 3, ub.Progress)
		assert.Nil(t, ub.EarnedAt)
	})

	t.Run("already earned", func(t *testing.T) {
		earned := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
		db := newFakePoolSeeded(t, func(f *fakePG) {
			seedBadge(f, bid, 5, `{"threshold": 5}`, true)
			seedUserBadge(f, uuid.New(), uid, bid, 5, &earned)
		})
		svc := newTestService(t, db)
		ub, err := svc.UpdateBadgeProgress(ctx, uid, bid, 20)
		require.NoError(t, err)
		require.NotNil(t, ub)
		assert.Equal(t, 5, ub.Progress)
	})
}

func TestComputeLeaderboardPersistsEntries(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	u1 := uuid.New()
	u2 := uuid.New()

	db := newFakePoolSeeded(t, func(f *fakePG) {
		f.seed("GROUP BY USER_ID", fakeRow{
			oids:   []uint32{oidUUID, oidInt4},
			values: []string{u1.String(), "10"},
		}, fakeRow{
			oids:   []uint32{oidUUID, oidInt4},
			values: []string{u2.String(), "30"},
		})
	})
	svc := newTestService(t, db)
	entries, err := svc.ComputeLeaderboard(ctx, "weekly", "reviews", 1)
	require.NoError(t, err)
	require.Len(t, entries, 1)
	assert.Equal(t, u2, entries[0].UserID)
	assert.Equal(t, 30, entries[0].Score)
	assert.Equal(t, 1, entries[0].Rank)
}

func TestApplyReferralSuccess(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	referrer := uuid.New()
	referred := uuid.New()
	code := "ABC123"

	t.Run("applies code", func(t *testing.T) {
		db := newFakePoolSeeded(t, func(f *fakePG) {
			seedReferral(f, "FROM REFERRALS WHERE CODE =", referralRow(uuid.New(), referrer, nil, code, "pending", "10"))
		})
		svc := newTestService(t, db)
		ref, err := svc.ApplyReferral(ctx, referred, " abc123 ")
		require.NoError(t, err)
		require.NotNil(t, ref)
		require.NotNil(t, ref.ReferredID)
		assert.Equal(t, referred, *ref.ReferredID)
	})

	t.Run("own code", func(t *testing.T) {
		db := newFakePoolSeeded(t, func(f *fakePG) {
			seedReferral(f, "FROM REFERRALS WHERE CODE =", referralRow(uuid.New(), referred, nil, code, "pending", "10"))
		})
		svc := newTestService(t, db)
		ref, err := svc.ApplyReferral(ctx, referred, code)
		assert.Error(t, err)
		assert.Nil(t, ref)
	})

	t.Run("already used", func(t *testing.T) {
		other := uuid.New()
		db := newFakePoolSeeded(t, func(f *fakePG) {
			seedReferral(f, "FROM REFERRALS WHERE CODE =", referralRow(uuid.New(), referrer, &other, code, "pending", "10"))
		})
		svc := newTestService(t, db)
		ref, err := svc.ApplyReferral(ctx, referred, code)
		assert.Error(t, err)
		assert.Nil(t, ref)
	})

	t.Run("not pending", func(t *testing.T) {
		db := newFakePoolSeeded(t, func(f *fakePG) {
			seedReferral(f, "FROM REFERRALS WHERE CODE =", referralRow(uuid.New(), referrer, nil, code, "completed", "10"))
		})
		svc := newTestService(t, db)
		ref, err := svc.ApplyReferral(ctx, referred, code)
		assert.Error(t, err)
		assert.Nil(t, ref)
	})
}

func TestCompleteReferralSuccess(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	referrer := uuid.New()
	referred := uuid.New()
	id := uuid.New()

	t.Run("completes referral", func(t *testing.T) {
		db := newFakePoolSeeded(t, func(f *fakePG) {
			seedReferral(f, "FROM REFERRALS WHERE REFERRED_ID =", referralRow(id, referrer, &referred, "ABC", "pending", "100.00"))
		})
		svc := newTestService(t, db)
		reward, err := svc.CompleteReferral(ctx, referred, "order-1")
		require.NoError(t, err)
		require.NotNil(t, reward)
		assert.Equal(t, "completion", reward.RewardType)
		assert.Equal(t, "100.00", reward.RewardValue)
		assert.Equal(t, "pending", reward.Status)
	})

	t.Run("already completed", func(t *testing.T) {
		db := newFakePoolSeeded(t, func(f *fakePG) {
			seedReferral(f, "FROM REFERRALS WHERE REFERRED_ID =", referralRow(id, referrer, &referred, "ABC", "completed", "100.00"))
		})
		svc := newTestService(t, db)
		reward, err := svc.CompleteReferral(ctx, referred, "order-1")
		assert.Error(t, err)
		assert.Nil(t, reward)
	})

	t.Run("invalid reward value", func(t *testing.T) {
		db := newFakePoolSeeded(t, func(f *fakePG) {
			seedReferral(f, "FROM REFERRALS WHERE REFERRED_ID =", referralRow(id, referrer, &referred, "ABC", "pending", "not-a-number"))
		})
		svc := newTestService(t, db)
		reward, err := svc.CompleteReferral(ctx, referred, "order-1")
		require.NoError(t, err)
		require.NotNil(t, reward)
		assert.Equal(t, "0.00", reward.RewardValue)
	})
}

func TestSendNotificationWithTemplate(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	uid := uuid.New()

	db := newFakePoolSeeded(t, func(f *fakePG) {
		f.seed("FROM NOTIFICATION_TEMPLATES WHERE NAME =", fakeRow{
			oids: []uint32{
				oidUUID, oidText, oidText, oidText, oidText, oidTextArray, oidTextArray, oidBool, oidTimestamptz, oidTimestamptz,
			},
			values: []string{
				uuid.New().String(), "welcome", "order",
				"Hello {{name}}", "Order {{order_id}} is {{status}}",
				"{name,order_id,status}", "{push,email}", "t", testTimestamp, testTimestamp,
			},
		})
	})
	svc := newTestService(t, db)
	n, err := svc.SendNotification(ctx, &model.SendNotificationRequest{
		UserID:    uid,
		Type:      "order",
		Template:  "welcome",
		Variables: map[string]string{"name": "Vivek", "order_id": "42", "status": "confirmed"},
		Email:     "user@example.com",
	})
	require.NoError(t, err)
	require.NotNil(t, n)
	assert.Equal(t, "Hello Vivek", n.Title)
	assert.Equal(t, "Order 42 is confirmed", n.Message)
	assert.ElementsMatch(t, []string{"push", "email"}, n.Channels)
}

func TestResolveChannelsWithPreferences(t *testing.T) {
	t.Parallel()

	uid := uuid.New()

	t.Run("never disables all", func(t *testing.T) {
		db := newFakePoolSeeded(t, func(f *fakePG) {
			seedPreference(f, uid, "order", false, false, false, false, "never")
		})
		svc := newTestService(t, db)
		enabled, err := svc.resolveChannels(context.Background(), uid, "order", []string{"push", "email"})
		require.NoError(t, err)
		assert.Empty(t, enabled)
	})

	t.Run("filters by channel flags", func(t *testing.T) {
		db := newFakePoolSeeded(t, func(f *fakePG) {
			seedPreference(f, uid, "order", true, false, true, false, "immediate")
		})
		svc := newTestService(t, db)
		enabled, err := svc.resolveChannels(context.Background(), uid, "order", []string{"push", "email", "sms", "in_app"})
		require.NoError(t, err)
		assert.Equal(t, []string{"email", "sms"}, enabled)
	})
}

func seedPreference(f *fakePG, userID uuid.UUID, notifType string, email, push, sms, inApp bool, frequency string) {
	boolValue := func(v bool) string {
		if v {
			return "t"
		}
		return "f"
	}
	f.seed("FROM NOTIFICATION_PREFERENCES WHERE USER_ID =", fakeRow{
		oids: []uint32{
			oidUUID, oidUUID, oidText, oidBool, oidBool, oidBool, oidBool, oidText, oidText, oidText, oidTimestamptz, oidTimestamptz,
		},
		values: []string{
			uuid.New().String(), userID.String(), notifType,
			boolValue(email), boolValue(push), boolValue(sms), boolValue(inApp),
			frequency, "", "", testTimestamp, testTimestamp,
		},
	})
}