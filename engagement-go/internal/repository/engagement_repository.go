package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/bhukkad/engagement-go/internal/model"
	"github.com/bhukkad/platform-go/v2/database"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type ReviewRepository struct {
	db *database.Pool
}

func NewReviewRepository(db *database.Pool) *ReviewRepository {
	return &ReviewRepository{db: db}
}

func (r *ReviewRepository) CreateReview(ctx context.Context, review *model.Review) error {
	query := `
		INSERT INTO reviews (id, user_id, entity_type, entity_id, rating, title, content, photos, is_verified, is_anonymous, helpful_count, status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)
	`
	_, err := r.db.Exec(ctx, query,
		review.ID, review.UserID, review.EntityType, review.EntityID,
		review.Rating, review.Title, review.Content, review.Photos,
		review.IsVerified, review.IsAnonymous, review.HelpfulCount, review.Status,
		review.CreatedAt, review.UpdatedAt,
	)
	return err
}

func (r *ReviewRepository) GetReviewByID(ctx context.Context, id uuid.UUID) (*model.Review, error) {
	query := `SELECT id, user_id, entity_type, entity_id, rating, title, content, photos, is_verified, is_anonymous, helpful_count, status, created_at, updated_at FROM reviews WHERE id = $1`

	var review model.Review
	err := r.db.QueryRow(ctx, query, id).Scan(
		&review.ID, &review.UserID, &review.EntityType, &review.EntityID,
		&review.Rating, &review.Title, &review.Content, &review.Photos,
		&review.IsVerified, &review.IsAnonymous, &review.HelpfulCount, &review.Status,
		&review.CreatedAt, &review.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &review, nil
}

func (r *ReviewRepository) GetReviewsByEntity(ctx context.Context, entityType string, entityID uuid.UUID, filter model.SearchFilter) ([]*model.Review, int64, error) {
	query := `SELECT id, user_id, entity_type, entity_id, rating, title, content, photos, is_verified, is_anonymous, helpful_count, status, created_at, updated_at FROM reviews WHERE entity_type = $1 AND entity_id = $2 AND status = 'approved'`

	args := []interface{}{entityType, entityID}
	argCount := 2

	if filter.Rating != nil {
		argCount++
		query += fmt.Sprintf(" AND rating >= $%d", argCount)
		args = append(args, *filter.Rating)
	}

	query += " ORDER BY created_at DESC"

	argCount++
	query += fmt.Sprintf(" LIMIT $%d", argCount)
	args = append(args, filter.PageSize)

	argCount++
	query += fmt.Sprintf(" OFFSET $%d", argCount)
	args = append(args, (filter.Page-1)*filter.PageSize)

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var reviews []*model.Review
	for rows.Next() {
		var review model.Review
		err := rows.Scan(
			&review.ID, &review.UserID, &review.EntityType, &review.EntityID,
			&review.Rating, &review.Title, &review.Content, &review.Photos,
			&review.IsVerified, &review.IsAnonymous, &review.HelpfulCount, &review.Status,
			&review.CreatedAt, &review.UpdatedAt,
		)
		if err != nil {
			return nil, 0, err
		}
		reviews = append(reviews, &review)
	}

	var total int64
	r.db.QueryRow(ctx, `SELECT COUNT(*) FROM reviews WHERE entity_type = $1 AND entity_id = $2 AND status = 'approved'`, entityType, entityID).Scan(&total)

	return reviews, total, rows.Err()
}

type SocialRepository struct {
	db *database.Pool
}

func NewSocialRepository(db *database.Pool) *SocialRepository {
	return &SocialRepository{db: db}
}

func (r *SocialRepository) CreatePost(ctx context.Context, post *model.SocialPost) error {
	query := `INSERT INTO social_posts (id, user_id, content, photos, tags, location, visibility, likes_count, comments_count, shares_count, created_at, updated_at) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)`
	_, err := r.db.Exec(ctx, query, post.ID, post.UserID, post.Content, post.Photos, post.Tags, post.Location, post.Visibility, post.LikesCount, post.CommentsCount, post.SharesCount, post.CreatedAt, post.UpdatedAt)
	return err
}

func (r *SocialRepository) GetPostByID(ctx context.Context, id uuid.UUID) (*model.SocialPost, error) {
	query := `SELECT id, user_id, content, photos, tags, location, visibility, likes_count, comments_count, shares_count, created_at, updated_at FROM social_posts WHERE id = $1`

	var post model.SocialPost
	err := r.db.QueryRow(ctx, query, id).Scan(&post.ID, &post.UserID, &post.Content, &post.Photos, &post.Tags, &post.Location, &post.Visibility, &post.LikesCount, &post.CommentsCount, &post.SharesCount, &post.CreatedAt, &post.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &post, nil
}

func (r *SocialRepository) GetFeed(ctx context.Context, userID uuid.UUID, filter model.SearchFilter) ([]*model.SocialPost, int64, error) {
	query := `SELECT id, user_id, content, photos, tags, location, visibility, likes_count, comments_count, shares_count, created_at, updated_at FROM social_posts WHERE visibility = 'public' ORDER BY created_at DESC`

	argCount := 0
	args := []interface{}{}

	argCount++
	query += fmt.Sprintf(" LIMIT $%d", argCount)
	args = append(args, filter.PageSize)

	argCount++
	query += fmt.Sprintf(" OFFSET $%d", argCount)
	args = append(args, (filter.Page-1)*filter.PageSize)

	rows, err := r.db.Query(ctx, query, filter.PageSize, (filter.Page-1)*filter.PageSize)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var posts []*model.SocialPost
	for rows.Next() {
		var post model.SocialPost
		err := rows.Scan(&post.ID, &post.UserID, &post.Content, &post.Photos, &post.Tags, &post.Location, &post.Visibility, &post.LikesCount, &post.CommentsCount, &post.SharesCount, &post.CreatedAt, &post.UpdatedAt)
		if err != nil {
			return nil, 0, err
		}
		posts = append(posts, &post)
	}

	var total int64
	r.db.QueryRow(ctx, `SELECT COUNT(*) FROM social_posts WHERE visibility = 'public'`).Scan(&total)

	return posts, total, rows.Err()
}

type NotificationRepository struct {
	db *database.Pool
}

func NewNotificationRepository(db *database.Pool) *NotificationRepository {
	return &NotificationRepository{db: db}
}

func (r *NotificationRepository) CreateNotification(ctx context.Context, notification *model.Notification) error {
	query := `INSERT INTO notifications (id, user_id, type, title, message, data, is_read, read_at, priority, channels, created_at, sent_at) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)`
	_, err := r.db.Exec(ctx, query, notification.ID, notification.UserID, notification.Type, notification.Title, notification.Message, notification.Data, notification.IsRead, notification.ReadAt, notification.Priority, notification.Channels, notification.CreatedAt, notification.SentAt)
	return err
}

func (r *NotificationRepository) GetNotifications(ctx context.Context, userID uuid.UUID, filter model.SearchFilter) ([]*model.Notification, int64, error) {
	query := `SELECT id, user_id, type, title, message, data, is_read, read_at, priority, channels, created_at, sent_at FROM notifications WHERE user_id = $1 ORDER BY created_at DESC`

	rows, err := r.db.Query(ctx, query, userID, filter.PageSize, (filter.Page-1)*filter.PageSize)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var notifications []*model.Notification
	for rows.Next() {
		var n model.Notification
		err := rows.Scan(&n.ID, &n.UserID, &n.Type, &n.Title, &n.Message, &n.Data, &n.IsRead, &n.ReadAt, &n.Priority, &n.Channels, &n.CreatedAt, &n.SentAt)
		if err != nil {
			return nil, 0, err
		}
		notifications = append(notifications, &n)
	}

	var total int64
	r.db.QueryRow(ctx, `SELECT COUNT(*) FROM notifications WHERE user_id = $1`, userID).Scan(&total)

	return notifications, total, rows.Err()
}

func (r *NotificationRepository) MarkAsRead(ctx context.Context, notificationID uuid.UUID, userID uuid.UUID) error {
	query := `UPDATE notifications SET is_read = true, read_at = NOW() WHERE id = $1 AND user_id = $2`
	_, err := r.db.Exec(ctx, query, notificationID)
	return err
}

type GamificationRepository struct {
	db *database.Pool
}

func NewGamificationRepository(db *database.Pool) *GamificationRepository {
	return &GamificationRepository{db: db}
}

func (r *GamificationRepository) GetBadges(ctx context.Context) ([]*model.Badge, error) {
	query := `SELECT id, name, description, icon_url, category, criteria, points, is_active, created_at, updated_at FROM badges WHERE is_active = true`

	rows, err := r.db.Query(context.Background(), query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var badges []*model.Badge
	for rows.Next() {
		var badge model.Badge
		err := rows.Scan(&badge.ID, &badge.Name, &badge.Description, &badge.IconURL, &badge.Category, &badge.Criteria, &badge.Points, &badge.IsActive, &badge.CreatedAt, &badge.UpdatedAt)
		if err != nil {
			return nil, err
		}
		badges = append(badges, &badge)
	}
	return badges, rows.Err()
}

func (r *GamificationRepository) GetUserBadges(ctx context.Context, userID uuid.UUID) ([]*model.UserBadge, error) {
	query := `SELECT id, user_id, badge_id, progress, earned_at, created_at FROM user_badges WHERE user_id = $1`

	rows, err := r.db.Query(context.Background(), query, uuid.UUID{})
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var badges []*model.UserBadge
	for rows.Next() {
		var badge model.UserBadge
		err := rows.Scan(&badge.ID, &badge.UserID, &badge.BadgeID, &badge.Progress, &badge.EarnedAt, &badge.CreatedAt)
		if err != nil {
			return nil, err
		}
		badges = append(badges, &badge)
	}
	return badges, rows.Err()
}

func (r *GamificationRepository) GetLeaderboard(ctx context.Context, period, category string, filter model.SearchFilter) ([]*model.Leaderboard, int64, error) {
	query := `SELECT id, user_id, period, category, score, rank, period_start, period_end, created_at FROM leaderboards WHERE period = $1 AND category = $2 ORDER BY rank ASC`

	rows, err := r.db.Query(context.Background(), query, "weekly", "orders")
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var leaderboard []*model.Leaderboard
	for rows.Next() {
		var entry model.Leaderboard
		err := rows.Scan(&entry.ID, &entry.UserID, &entry.Period, &entry.Category, &entry.Score, &entry.Rank, &entry.PeriodStart, &entry.PeriodEnd, &entry.CreatedAt)
		if err != nil {
			return nil, 0, err
		}
		leaderboard = append(leaderboard, &entry)
	}

	var total int64
	return leaderboard, total, rows.Err()
}

type ReferralRepository struct {
	db *database.Pool
}

func NewReferralRepository(db *database.Pool) *ReferralRepository {
	return &ReferralRepository{db: db}
}

func (r *ReferralRepository) CreateReferral(ctx context.Context, referral *model.Referral) error {
	query := `INSERT INTO referrals (id, referrer_id, referred_id, code, status, reward_type, reward_value, completed_at, expires_at, created_at, updated_at) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)`
	_, err := r.db.Exec(ctx, query, referral.ID, referral.ReferrerID, referral.ReferredID, referral.Code, referral.Status, referral.RewardType, referral.RewardValue, referral.CompletedAt, referral.ExpiresAt, referral.CreatedAt, referral.UpdatedAt)
	return err
}

func (r *ReferralRepository) GetReferralByCode(ctx context.Context, code string) (*model.Referral, error) {
	query := `SELECT id, referrer_id, referred_id, code, status, reward_type, reward_value, completed_at, expires_at, created_at, updated_at FROM referrals WHERE code = $1`

	var referral model.Referral
	err := r.db.QueryRow(context.Background(), query, code).Scan(&referral.ID, &referral.ReferrerID, &referral.ReferredID, &referral.Code, &referral.Status, &referral.RewardType, &referral.RewardValue, &referral.CompletedAt, &referral.ExpiresAt, &referral.CreatedAt, &referral.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &referral, nil
}

// ReviewReply operations

func (r *ReviewRepository) CreateReviewReply(ctx context.Context, reply *model.ReviewReply) error {
	query := `INSERT INTO review_replies (id, review_id, user_id, content, created_at, updated_at) VALUES ($1, $2, $3, $4, $5, $6)`
	_, err := r.db.Exec(ctx, query, reply.ID, reply.ReviewID, reply.UserID, reply.Content, reply.CreatedAt, reply.UpdatedAt)
	return err
}

func (r *ReviewRepository) GetReviewReplies(ctx context.Context, reviewID uuid.UUID) ([]*model.ReviewReply, error) {
	query := `SELECT id, review_id, user_id, content, created_at, updated_at FROM review_replies WHERE review_id = $1 ORDER BY created_at ASC`
	rows, err := r.db.Query(ctx, query, reviewID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var replies []*model.ReviewReply
	for rows.Next() {
		var reply model.ReviewReply
		if err := rows.Scan(&reply.ID, &reply.ReviewID, &reply.UserID, &reply.Content, &reply.CreatedAt, &reply.UpdatedAt); err != nil {
			return nil, err
		}
		replies = append(replies, &reply)
	}
	return replies, rows.Err()
}

func (r *ReviewRepository) UpdateReviewStatus(ctx context.Context, id uuid.UUID, status string) error {
	query := `UPDATE reviews SET status = $1, updated_at = $2 WHERE id = $3`
	_, err := r.db.Exec(ctx, query, status, time.Now(), id)
	return err
}

func (r *ReviewRepository) IncrementHelpfulCount(ctx context.Context, id uuid.UUID) error {
	query := `UPDATE reviews SET helpful_count = helpful_count + 1, updated_at = $2 WHERE id = $1`
	_, err := r.db.Exec(ctx, query, id, time.Now())
	return err
}

func (r *ReviewRepository) ListReviewsForModeration(ctx context.Context, status string, filter model.SearchFilter) ([]*model.Review, int64, error) {
	base := `FROM reviews WHERE status = $1`
	args := []interface{}{status}
	argCount := 1

	if len(filter.EntityTypes) > 0 {
		argCount++
		base += fmt.Sprintf(" AND entity_type = ANY($%d)", argCount)
		args = append(args, filter.EntityTypes)
	}
	if filter.UserID != nil {
		argCount++
		base += fmt.Sprintf(" AND user_id = $%d", argCount)
		args = append(args, *filter.UserID)
	}
	if filter.DateFrom != nil {
		argCount++
		base += fmt.Sprintf(" AND created_at >= $%d", argCount)
		args = append(args, *filter.DateFrom)
	}
	if filter.DateTo != nil {
		argCount++
		base += fmt.Sprintf(" AND created_at <= $%d", argCount)
		args = append(args, *filter.DateTo)
	}

	selectCols := `SELECT id, user_id, entity_type, entity_id, rating, title, content, photos, is_verified, is_anonymous, helpful_count, status, created_at, updated_at `
	order := " ORDER BY created_at DESC"
	if filter.SortBy == "rating" {
		order = " ORDER BY rating DESC"
	} else if filter.SortBy == "helpful" {
		order = " ORDER BY helpful_count DESC"
	}

	pageSize := filter.PageSize
	if pageSize <= 0 {
		pageSize = 20
	}
	page := filter.Page
	if page <= 0 {
		page = 1
	}

	argCount++
	limitClause := fmt.Sprintf(" LIMIT $%d", argCount)
	args = append(args, pageSize)
	argCount++
	offsetClause := fmt.Sprintf(" OFFSET $%d", argCount)
	args = append(args, (page-1)*pageSize)

	query := selectCols + base + order + limitClause + offsetClause
	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var reviews []*model.Review
	for rows.Next() {
		var review model.Review
		if err := rows.Scan(
			&review.ID, &review.UserID, &review.EntityType, &review.EntityID,
			&review.Rating, &review.Title, &review.Content, &review.Photos,
			&review.IsVerified, &review.IsAnonymous, &review.HelpfulCount, &review.Status,
			&review.CreatedAt, &review.UpdatedAt,
		); err != nil {
			return nil, 0, err
		}
		reviews = append(reviews, &review)
	}

	var total int64
	countArgs := args[:argCount-2]
	countQuery := "SELECT COUNT(*) " + base
	if err := r.db.QueryRow(ctx, countQuery, countArgs...).Scan(&total); err != nil {
		return nil, 0, err
	}

	return reviews, total, rows.Err()
}

// Social comment and like operations

func (r *SocialRepository) CreateComment(ctx context.Context, comment *model.SocialComment) error {
	query := `INSERT INTO social_comments (id, post_id, user_id, content, parent_id, likes_count, created_at, updated_at) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`
	_, err := r.db.Exec(ctx, query, comment.ID, comment.PostID, comment.UserID, comment.Content, comment.ParentID, comment.LikesCount, comment.CreatedAt, comment.UpdatedAt)
	return err
}

func (r *SocialRepository) GetComments(ctx context.Context, postID uuid.UUID, filter model.SearchFilter) ([]*model.SocialComment, int64, error) {
	query := `SELECT id, post_id, user_id, content, parent_id, likes_count, created_at, updated_at FROM social_comments WHERE post_id = $1 ORDER BY created_at ASC`

	pageSize := filter.PageSize
	if pageSize <= 0 {
		pageSize = 20
	}
	page := filter.Page
	if page <= 0 {
		page = 1
	}

	rows, err := r.db.Query(ctx, query, postID, pageSize, (page-1)*pageSize)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var comments []*model.SocialComment
	for rows.Next() {
		var comment model.SocialComment
		if err := rows.Scan(&comment.ID, &comment.PostID, &comment.UserID, &comment.Content, &comment.ParentID, &comment.LikesCount, &comment.CreatedAt, &comment.UpdatedAt); err != nil {
			return nil, 0, err
		}
		comments = append(comments, &comment)
	}

	var total int64
	if err := r.db.QueryRow(ctx, `SELECT COUNT(*) FROM social_comments WHERE post_id = $1`, postID).Scan(&total); err != nil {
		return nil, 0, err
	}

	return comments, total, rows.Err()
}

func (r *SocialRepository) AddLike(ctx context.Context, like *model.SocialLike) error {
	query := `INSERT INTO social_likes (id, user_id, entity_type, entity_id, created_at) VALUES ($1, $2, $3, $4, $5) ON CONFLICT (user_id, entity_type, entity_id) DO NOTHING`
	_, err := r.db.Exec(ctx, query, like.ID, like.UserID, like.EntityType, like.EntityID, like.CreatedAt)
	return err
}

func (r *SocialRepository) RemoveLike(ctx context.Context, userID uuid.UUID, entityType string, entityID uuid.UUID) error {
	query := `DELETE FROM social_likes WHERE user_id = $1 AND entity_type = $2 AND entity_id = $3`
	_, err := r.db.Exec(ctx, query, userID, entityType, entityID)
	return err
}

func (r *SocialRepository) HasLike(ctx context.Context, userID uuid.UUID, entityType string, entityID uuid.UUID) (bool, error) {
	query := `SELECT EXISTS(SELECT 1 FROM social_likes WHERE user_id = $1 AND entity_type = $2 AND entity_id = $3)`
	var exists bool
	if err := r.db.QueryRow(ctx, query, userID, entityType, entityID).Scan(&exists); err != nil {
		return false, err
	}
	return exists, nil
}

func (r *SocialRepository) UpdatePostCounters(ctx context.Context, postID uuid.UUID, likesDelta, commentsDelta int) error {
	query := `UPDATE social_posts SET likes_count = GREATEST(likes_count + $1, 0), comments_count = GREATEST(comments_count + $2, 0), updated_at = $3 WHERE id = $4`
	_, err := r.db.Exec(ctx, query, likesDelta, commentsDelta, time.Now(), postID)
	return err
}

// ============================================================================
// Chat/AI Repository Operations
// ============================================================================

// ChatSession operations
func (r *SocialRepository) CreateChatSession(ctx context.Context, session *model.ChatSession) error {
	query := `
		INSERT INTO chat_sessions (id, user_id, status, title, context, language, metadata, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
	`
	_, err := r.db.Exec(ctx, query,
		session.ID, session.UserID, session.Status, session.Title,
		session.Context, session.Language, session.Metadata,
		session.CreatedAt, session.UpdatedAt,
	)
	return err
}

func (r *SocialRepository) GetChatSession(ctx context.Context, id uuid.UUID) (*model.ChatSession, error) {
	query := `SELECT id, user_id, status, title, context, language, metadata, created_at, updated_at, closed_at, closed_by FROM chat_sessions WHERE id = $1`
	var session model.ChatSession
	err := r.db.QueryRow(ctx, query, id).Scan(
		&session.ID, &session.UserID, &session.Status, &session.Title,
		&session.Context, &session.Language, &session.Metadata,
		&session.CreatedAt, &session.UpdatedAt, &session.ClosedAt, &session.ClosedBy,
	)
	if err != nil {
		return nil, err
	}
	return &session, nil
}

func (r *SocialRepository) GetUserChatSessions(ctx context.Context, userID uuid.UUID) ([]*model.ChatSession, error) {
	query := `SELECT id, user_id, status, title, context, language, metadata, created_at, updated_at, closed_at, closed_by FROM chat_sessions WHERE user_id = $1 ORDER BY created_at DESC`
	rows, err := r.db.Query(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var sessions []*model.ChatSession
	for rows.Next() {
		var session model.ChatSession
		err := rows.Scan(&session.ID, &session.UserID, &session.Status, &session.Title,
			&session.Context, &session.Language, &session.Metadata,
			&session.CreatedAt, &session.UpdatedAt, &session.ClosedAt, &session.ClosedBy)
		if err != nil {
			return nil, err
		}
		sessions = append(sessions, &session)
	}
	return sessions, rows.Err()
}

func (r *SocialRepository) CloseChatSession(ctx context.Context, id uuid.UUID, closedAt *time.Time, closedBy uuid.UUID) error {
	query := `UPDATE chat_sessions SET status = 'closed', closed_at = $1, closed_by = $2, updated_at = $3 WHERE id = $4`
	_, err := r.db.Exec(ctx, query, closedAt, closedBy, time.Now(), id)
	return err
}

// ChatMessage operations
func (r *SocialRepository) CreateChatMessage(ctx context.Context, message *model.ChatMessage) error {
	query := `
		INSERT INTO chat_messages (id, session_id, user_id, content, role, metadata, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`
	_, err := r.db.Exec(ctx, query,
		message.ID, message.SessionID, message.UserID, message.Content,
		message.Role, message.Metadata, message.CreatedAt, message.UpdatedAt,
	)
	return err
}

func (r *SocialRepository) GetChatMessages(ctx context.Context, sessionID uuid.UUID, limit, offset int) ([]*model.ChatMessage, error) {
	query := `SELECT id, session_id, user_id, content, role, metadata, created_at, updated_at FROM chat_messages WHERE session_id = $1 ORDER BY created_at ASC LIMIT $2 OFFSET $3`
	rows, err := r.db.Query(ctx, query, sessionID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var messages []*model.ChatMessage
	for rows.Next() {
		var msg model.ChatMessage
		err := rows.Scan(&msg.ID, &msg.SessionID, &msg.UserID, &msg.Content,
			&msg.Role, &msg.Metadata, &msg.CreatedAt, &msg.UpdatedAt)
		if err != nil {
			return nil, err
		}
		messages = append(messages, &msg)
	}
	return messages, rows.Err()
}

// ChatBot operations
func (r *SocialRepository) CreateChatBot(ctx context.Context, bot *model.ChatBot) error {
	query := `
		INSERT INTO chat_bots (id, name, description, system_prompt, model, temperature, max_tokens, is_active, language, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
	`
	_, err := r.db.Exec(ctx, query,
		bot.ID, bot.Name, bot.Description, bot.SystemPrompt, bot.Model,
		bot.Temperature, bot.MaxTokens, bot.IsActive, bot.Language,
		bot.CreatedAt, bot.UpdatedAt,
	)
	return err
}

func (r *SocialRepository) GetChatBot(ctx context.Context, id uuid.UUID) (*model.ChatBot, error) {
	query := `SELECT id, name, description, system_prompt, model, temperature, max_tokens, is_active, language, created_at, updated_at FROM chat_bots WHERE id = $1`
	var bot model.ChatBot
	err := r.db.QueryRow(ctx, query, id).Scan(
		&bot.ID, &bot.Name, &bot.Description, &bot.SystemPrompt, &bot.Model,
		&bot.Temperature, &bot.MaxTokens, &bot.IsActive, &bot.Language,
		&bot.CreatedAt, &bot.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &bot, nil
}

func (r *SocialRepository) ListChatBots(ctx context.Context, activeOnly bool) ([]*model.ChatBot, error) {
	query := `SELECT id, name, description, system_prompt, model, temperature, max_tokens, is_active, language, created_at, updated_at FROM chat_bots`
	if activeOnly {
		query += ` WHERE is_active = true`
	}
	query += ` ORDER BY name ASC`
	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var bots []*model.ChatBot
	for rows.Next() {
		var bot model.ChatBot
		err := rows.Scan(&bot.ID, &bot.Name, &bot.Description, &bot.SystemPrompt, &bot.Model,
			&bot.Temperature, &bot.MaxTokens, &bot.IsActive, &bot.Language,
			&bot.CreatedAt, &bot.UpdatedAt)
		if err != nil {
			return nil, err
		}
		bots = append(bots, &bot)
	}
	return bots, rows.Err()
}

func (r *SocialRepository) UpdateChatBot(ctx context.Context, bot *model.ChatBot) error {
	query := `UPDATE chat_bots SET name = $1, description = $2, system_prompt = $3, model = $4, temperature = $5, max_tokens = $6, is_active = $7, language = $8, updated_at = $9 WHERE id = $10`
	_, err := r.db.Exec(ctx, query,
		bot.Name, bot.Description, bot.SystemPrompt, bot.Model,
		bot.Temperature, bot.MaxTokens, bot.IsActive, bot.Language,
		time.Now(), bot.ID,
	)
	return err
}

func (r *SocialRepository) DeleteChatBot(ctx context.Context, id uuid.UUID) error {
	query := `DELETE FROM chat_bots WHERE id = $1`
	_, err := r.db.Exec(ctx, query, id)
	return err
}

func (r *SocialRepository) CreateChatBotIntent(ctx context.Context, intent *model.ChatBotIntent) error {
	query := `
		INSERT INTO chat_bot_intents (id, bot_id, name, patterns, responses, action, parameters, priority, is_active, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
	`
	_, err := r.db.Exec(ctx, query,
		intent.ID, intent.BotID, intent.Name, intent.Patterns, intent.Responses,
		intent.Action, intent.Parameters, intent.Priority, intent.IsActive,
		intent.CreatedAt, intent.UpdatedAt,
	)
	return err
}

func (r *SocialRepository) GetChatBotIntents(ctx context.Context, botID uuid.UUID) ([]*model.ChatBotIntent, error) {
	query := `SELECT id, bot_id, name, patterns, responses, action, parameters, priority, is_active, created_at, updated_at FROM chat_bot_intents WHERE bot_id = $1 ORDER BY priority DESC`
	rows, err := r.db.Query(ctx, query, botID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var intents []*model.ChatBotIntent
	for rows.Next() {
		var intent model.ChatBotIntent
		err := rows.Scan(&intent.ID, &intent.BotID, &intent.Name, &intent.Patterns,
			&intent.Responses, &intent.Action, &intent.Parameters,
			&intent.Priority, &intent.IsActive, &intent.CreatedAt, &intent.UpdatedAt)
		if err != nil {
			return nil, err
		}
		intents = append(intents, &intent)
	}
	return intents, rows.Err()
}

func (r *SocialRepository) UpdateChatBotIntent(ctx context.Context, intent *model.ChatBotIntent) error {
	query := `UPDATE chat_bot_intents SET name = $1, patterns = $2, responses = $3, action = $4, parameters = $5, priority = $6, is_active = $7, updated_at = $8 WHERE id = $9`
	_, err := r.db.Exec(ctx, query,
		intent.Name, intent.Patterns, intent.Responses, intent.Action,
		intent.Parameters, intent.Priority, intent.IsActive,
		time.Now(), intent.ID,
	)
	return err
}

func (r *SocialRepository) DeleteChatBotIntent(ctx context.Context, id uuid.UUID) error {
	query := `DELETE FROM chat_bot_intents WHERE id = $1`
	_, err := r.db.Exec(ctx, query, id)
	return err
}

// Notification template and preference operations

func (r *NotificationRepository) CreateTemplate(ctx context.Context, tmpl *model.NotificationTemplate) error {
	query := `INSERT INTO notification_templates (id, name, type, subject, body, variables, channels, is_active, created_at, updated_at) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`
	_, err := r.db.Exec(ctx, query, tmpl.ID, tmpl.Name, tmpl.Type, tmpl.Subject, tmpl.Body, tmpl.Variables, tmpl.Channels, tmpl.IsActive, tmpl.CreatedAt, tmpl.UpdatedAt)
	return err
}

func (r *NotificationRepository) GetTemplateByName(ctx context.Context, name string) (*model.NotificationTemplate, error) {
	query := `SELECT id, name, type, subject, body, variables, channels, is_active, created_at, updated_at FROM notification_templates WHERE name = $1 AND is_active = true`
	var tmpl model.NotificationTemplate
	err := r.db.QueryRow(ctx, query, name).Scan(&tmpl.ID, &tmpl.Name, &tmpl.Type, &tmpl.Subject, &tmpl.Body, &tmpl.Variables, &tmpl.Channels, &tmpl.IsActive, &tmpl.CreatedAt, &tmpl.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &tmpl, nil
}

func (r *NotificationRepository) ListTemplates(ctx context.Context) ([]*model.NotificationTemplate, error) {
	query := `SELECT id, name, type, subject, body, variables, channels, is_active, created_at, updated_at FROM notification_templates ORDER BY name ASC`
	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var templates []*model.NotificationTemplate
	for rows.Next() {
		var tmpl model.NotificationTemplate
		if err := rows.Scan(&tmpl.ID, &tmpl.Name, &tmpl.Type, &tmpl.Subject, &tmpl.Body, &tmpl.Variables, &tmpl.Channels, &tmpl.IsActive, &tmpl.CreatedAt, &tmpl.UpdatedAt); err != nil {
			return nil, err
		}
		templates = append(templates, &tmpl)
	}
	return templates, rows.Err()
}

func (r *NotificationRepository) GetPreference(ctx context.Context, userID uuid.UUID, notifType string) (*model.NotificationPreference, error) {
	query := `SELECT id, user_id, type, email_enabled, push_enabled, sms_enabled, in_app_enabled, frequency, quiet_hours_start, quiet_hours_end, created_at, updated_at FROM notification_preferences WHERE user_id = $1 AND type = $2`
	var pref model.NotificationPreference
	err := r.db.QueryRow(ctx, query, userID, notifType).Scan(
		&pref.ID, &pref.UserID, &pref.Type, &pref.EmailEnabled, &pref.PushEnabled,
		&pref.SMSEnabled, &pref.InAppEnabled, &pref.Frequency, &pref.QuietHoursStart,
		&pref.QuietHoursEnd, &pref.CreatedAt, &pref.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &pref, nil
}

func (r *NotificationRepository) UpsertPreference(ctx context.Context, pref *model.NotificationPreference) error {
	query := `INSERT INTO notification_preferences (id, user_id, type, email_enabled, push_enabled, sms_enabled, in_app_enabled, frequency, quiet_hours_start, quiet_hours_end, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
		ON CONFLICT (user_id, type) DO UPDATE SET
			email_enabled = EXCLUDED.email_enabled,
			push_enabled = EXCLUDED.push_enabled,
			sms_enabled = EXCLUDED.sms_enabled,
			in_app_enabled = EXCLUDED.in_app_enabled,
			frequency = EXCLUDED.frequency,
			quiet_hours_start = EXCLUDED.quiet_hours_start,
			quiet_hours_end = EXCLUDED.quiet_hours_end,
			updated_at = EXCLUDED.updated_at`
	_, err := r.db.Exec(ctx, query, pref.ID, pref.UserID, pref.Type, pref.EmailEnabled, pref.PushEnabled, pref.SMSEnabled, pref.InAppEnabled, pref.Frequency, pref.QuietHoursStart, pref.QuietHoursEnd, pref.CreatedAt, pref.UpdatedAt)
	return err
}

func (r *NotificationRepository) ListPreferences(ctx context.Context, userID uuid.UUID) ([]*model.NotificationPreference, error) {
	query := `SELECT id, user_id, type, email_enabled, push_enabled, sms_enabled, in_app_enabled, frequency, quiet_hours_start, quiet_hours_end, created_at, updated_at FROM notification_preferences WHERE user_id = $1 ORDER BY type ASC`
	rows, err := r.db.Query(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var prefs []*model.NotificationPreference
	for rows.Next() {
		var pref model.NotificationPreference
		if err := rows.Scan(&pref.ID, &pref.UserID, &pref.Type, &pref.EmailEnabled, &pref.PushEnabled, &pref.SMSEnabled, &pref.InAppEnabled, &pref.Frequency, &pref.QuietHoursStart, &pref.QuietHoursEnd, &pref.CreatedAt, &pref.UpdatedAt); err != nil {
			return nil, err
		}
		prefs = append(prefs, &pref)
	}
	return prefs, rows.Err()
}

func (r *NotificationRepository) MarkSent(ctx context.Context, notificationID uuid.UUID) error {
	query := `UPDATE notifications SET sent_at = $2 WHERE id = $1`
	_, err := r.db.Exec(ctx, query, notificationID, time.Now())
	return err
}

func (r *NotificationRepository) CountUnread(ctx context.Context, userID uuid.UUID) (int64, error) {
	var total int64
	err := r.db.QueryRow(ctx, `SELECT COUNT(*) FROM notifications WHERE user_id = $1 AND is_read = false`, userID).Scan(&total)
	return total, err
}

// Gamification badge and leaderboard operations

func (r *GamificationRepository) CreateBadge(ctx context.Context, badge *model.Badge) error {
	query := `INSERT INTO badges (id, name, description, icon_url, category, criteria, points, is_active, created_at, updated_at) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`
	_, err := r.db.Exec(ctx, query, badge.ID, badge.Name, badge.Description, badge.IconURL, badge.Category, badge.Criteria, badge.Points, badge.IsActive, badge.CreatedAt, badge.UpdatedAt)
	return err
}

func (r *GamificationRepository) GetBadgeByID(ctx context.Context, id uuid.UUID) (*model.Badge, error) {
	query := `SELECT id, name, description, icon_url, category, criteria, points, is_active, created_at, updated_at FROM badges WHERE id = $1`
	var badge model.Badge
	err := r.db.QueryRow(ctx, query, id).Scan(&badge.ID, &badge.Name, &badge.Description, &badge.IconURL, &badge.Category, &badge.Criteria, &badge.Points, &badge.IsActive, &badge.CreatedAt, &badge.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &badge, nil
}

func (r *GamificationRepository) GetUserBadge(ctx context.Context, userID, badgeID uuid.UUID) (*model.UserBadge, error) {
	query := `SELECT id, user_id, badge_id, progress, earned_at, created_at FROM user_badges WHERE user_id = $1 AND badge_id = $2`
	var ub model.UserBadge
	err := r.db.QueryRow(ctx, query, userID, badgeID).Scan(&ub.ID, &ub.UserID, &ub.BadgeID, &ub.Progress, &ub.EarnedAt, &ub.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &ub, nil
}

func (r *GamificationRepository) UpsertUserBadge(ctx context.Context, ub *model.UserBadge) error {
	query := `INSERT INTO user_badges (id, user_id, badge_id, progress, earned_at, created_at) VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (user_id, badge_id) DO UPDATE SET
			progress = EXCLUDED.progress,
			earned_at = COALESCE(user_badges.earned_at, EXCLUDED.earned_at)`
	_, err := r.db.Exec(ctx, query, ub.ID, ub.UserID, ub.BadgeID, ub.Progress, ub.EarnedAt, ub.CreatedAt)
	return err
}

func (r *GamificationRepository) AggregateLeaderboard(ctx context.Context, category string, periodStart, periodEnd time.Time) ([]*model.LeaderboardEntry, error) {
	var query string
	switch category {
	case "reviews":
		query = `SELECT user_id, COUNT(*)::int AS score FROM reviews WHERE status = 'approved' AND created_at >= $1 AND created_at < $2 GROUP BY user_id`
	case "referrals":
		query = `SELECT referrer_id AS user_id, COUNT(*)::int AS score FROM referrals WHERE status = 'completed' AND created_at >= $1 AND created_at < $2 GROUP BY referrer_id`
	case "social":
		query = `SELECT user_id, COUNT(*)::int AS score FROM social_posts WHERE created_at >= $1 AND created_at < $2 GROUP BY user_id`
	default:
		query = `SELECT user_id, COALESCE(SUM(score), 0)::int AS score FROM leaderboards WHERE category = $3 AND period_start >= $1 AND period_start < $2 GROUP BY user_id`
	}

	var rows pgx.Rows
	var err error
	if category == "orders" {
		rows, err = r.db.Query(ctx, query, periodStart, periodEnd, category)
	} else {
		rows, err = r.db.Query(ctx, query, periodStart, periodEnd)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var entries []*model.LeaderboardEntry
	for rows.Next() {
		var entry model.LeaderboardEntry
		if err := rows.Scan(&entry.UserID, &entry.Score); err != nil {
			return nil, err
		}
		entries = append(entries, &entry)
	}
	return entries, rows.Err()
}

func (r *GamificationRepository) UpsertLeaderboard(ctx context.Context, entry *model.Leaderboard) error {
	query := `INSERT INTO leaderboards (id, user_id, period, category, score, rank, period_start, period_end, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		ON CONFLICT (user_id, period, category) DO UPDATE SET
			score = EXCLUDED.score,
			rank = EXCLUDED.rank,
			period_start = EXCLUDED.period_start,
			period_end = EXCLUDED.period_end`
	_, err := r.db.Exec(ctx, query, entry.ID, entry.UserID, entry.Period, entry.Category, entry.Score, entry.Rank, entry.PeriodStart, entry.PeriodEnd, entry.CreatedAt)
	return err
}

func (r *GamificationRepository) GetLeaderboardFiltered(ctx context.Context, period, category string, limit int) ([]*model.Leaderboard, int64, error) {
	base := `FROM leaderboards WHERE period = $1 AND category = $2`
	args := []interface{}{period, category}

	query := `SELECT id, user_id, period, category, score, rank, period_start, period_end, created_at ` + base + ` ORDER BY rank ASC`

	if limit > 0 {
		query += fmt.Sprintf(" LIMIT $%d", len(args)+1)
		args = append(args, limit)
	}

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var entries []*model.Leaderboard
	for rows.Next() {
		var entry model.Leaderboard
		if err := rows.Scan(&entry.ID, &entry.UserID, &entry.Period, &entry.Category, &entry.Score, &entry.Rank, &entry.PeriodStart, &entry.PeriodEnd, &entry.CreatedAt); err != nil {
			return nil, 0, err
		}
		entries = append(entries, &entry)
	}

	var total int64
	if err := r.db.QueryRow(ctx, `SELECT COUNT(*) `+base, period, category).Scan(&total); err != nil {
		return nil, 0, err
	}

	return entries, total, rows.Err()
}

// Referral reward and tracking operations

func (r *ReferralRepository) CreateReferralReward(ctx context.Context, reward *model.ReferralReward) error {
	query := `INSERT INTO referral_rewards (id, referral_id, user_id, reward_type, reward_value, status, claimed_at, expires_at, created_at) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		ON CONFLICT (referral_id, user_id, reward_type) DO NOTHING`
	tag, err := r.db.Exec(ctx, query, reward.ID, reward.ReferralID, reward.UserID, reward.RewardType, reward.RewardValue, reward.Status, reward.ClaimedAt, reward.ExpiresAt, reward.CreatedAt)
	if err != nil {
		return err
	}
	// RowsAffected is exposed through the command tag.
	_ = tag
	return nil
}

func (r *ReferralRepository) GetReferralByID(ctx context.Context, id uuid.UUID) (*model.Referral, error) {
	query := `SELECT id, referrer_id, referred_id, code, status, reward_type, reward_value, completed_at, expires_at, created_at, updated_at FROM referrals WHERE id = $1`
	var referral model.Referral
	err := r.db.QueryRow(ctx, query, id).Scan(&referral.ID, &referral.ReferrerID, &referral.ReferredID, &referral.Code, &referral.Status, &referral.RewardType, &referral.RewardValue, &referral.CompletedAt, &referral.ExpiresAt, &referral.CreatedAt, &referral.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &referral, nil
}

func (r *ReferralRepository) GetReferralByReferredID(ctx context.Context, referredID uuid.UUID) (*model.Referral, error) {
	query := `SELECT id, referrer_id, referred_id, code, status, reward_type, reward_value, completed_at, expires_at, created_at, updated_at FROM referrals WHERE referred_id = $1`
	var referral model.Referral
	err := r.db.QueryRow(ctx, query, referredID).Scan(&referral.ID, &referral.ReferrerID, &referral.ReferredID, &referral.Code, &referral.Status, &referral.RewardType, &referral.RewardValue, &referral.CompletedAt, &referral.ExpiresAt, &referral.CreatedAt, &referral.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &referral, nil
}

func (r *ReferralRepository) UpdateReferralReferred(ctx context.Context, id uuid.UUID, referredID uuid.UUID) error {
	query := `UPDATE referrals SET referred_id = $2, updated_at = $3 WHERE id = $1 AND referred_id IS NULL`
	_, err := r.db.Exec(ctx, query, id, referredID, time.Now())
	return err
}

func (r *ReferralRepository) CompleteReferral(ctx context.Context, id uuid.UUID) error {
	now := time.Now()
	query := `UPDATE referrals SET status = 'completed', completed_at = $2, updated_at = $2 WHERE id = $1 AND status <> 'completed'`
	_, err := r.db.Exec(ctx, query, id, now)
	return err
}

func (r *ReferralRepository) ListReferralsByReferrer(ctx context.Context, referrerID uuid.UUID) ([]*model.Referral, error) {
	query := `SELECT id, referrer_id, referred_id, code, status, reward_type, reward_value, completed_at, expires_at, created_at, updated_at FROM referrals WHERE referrer_id = $1 ORDER BY created_at DESC`
	rows, err := r.db.Query(ctx, query, referrerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var referrals []*model.Referral
	for rows.Next() {
		var referral model.Referral
		if err := rows.Scan(&referral.ID, &referral.ReferrerID, &referral.ReferredID, &referral.Code, &referral.Status, &referral.RewardType, &referral.RewardValue, &referral.CompletedAt, &referral.ExpiresAt, &referral.CreatedAt, &referral.UpdatedAt); err != nil {
			return nil, err
		}
		referrals = append(referrals, &referral)
	}
	return referrals, rows.Err()
}

func (r *ReferralRepository) ListRewardsByUser(ctx context.Context, userID uuid.UUID) ([]*model.ReferralReward, error) {
	query := `SELECT id, referral_id, user_id, reward_type, reward_value, status, claimed_at, expires_at, created_at FROM referral_rewards WHERE user_id = $1 ORDER BY created_at DESC`
	rows, err := r.db.Query(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var rewards []*model.ReferralReward
	for rows.Next() {
		var reward model.ReferralReward
		if err := rows.Scan(&reward.ID, &reward.ReferralID, &reward.UserID, &reward.RewardType, &reward.RewardValue, &reward.Status, &reward.ClaimedAt, &reward.ExpiresAt, &reward.CreatedAt); err != nil {
			return nil, err
		}
		rewards = append(rewards, &reward)
	}
	return rewards, rows.Err()
}

// ============================================================================
// Fraud Detection Repository Operations
// ============================================================================

type FraudRepository struct {
	db *database.Pool
}

func NewFraudRepository(db *database.Pool) *FraudRepository {
	return &FraudRepository{db: db}
}

func (r *FraudRepository) CreateFraudAlert(ctx context.Context, alert *model.FraudAlert) error {
	query := `
		INSERT INTO fraud_alerts (id, entity_type, entity_id, rule_id, severity, status, description, evidence, assigned_to, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
	`
	_, err := r.db.Exec(ctx, query,
		alert.ID, alert.EntityType, alert.EntityID, alert.RuleID,
		alert.Severity, alert.Status, alert.Description, alert.Evidence,
		alert.AssignedTo, alert.CreatedAt, alert.UpdatedAt,
	)
	return err
}

func (r *FraudRepository) GetFraudAlert(ctx context.Context, id uuid.UUID) (*model.FraudAlert, error) {
	query := `SELECT id, entity_type, entity_id, rule_id, severity, status, description, evidence, assigned_to, resolved_at, resolved_by, created_at, updated_at FROM fraud_alerts WHERE id = $1`
	var alert model.FraudAlert
	err := r.db.QueryRow(ctx, query, id).Scan(
		&alert.ID, &alert.EntityType, &alert.EntityID, &alert.RuleID,
		&alert.Severity, &alert.Status, &alert.Description, &alert.Evidence,
		&alert.AssignedTo, &alert.ResolvedAt, &alert.ResolvedBy,
		&alert.CreatedAt, &alert.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &alert, nil
}

func (r *FraudRepository) ListFraudAlerts(ctx context.Context, entityType string, status string, filter model.SearchFilter) ([]*model.FraudAlert, int64, error) {
	query := `SELECT id, entity_type, entity_id, rule_id, severity, status, description, evidence, assigned_to, resolved_at, resolved_by, created_at, updated_at FROM fraud_alerts WHERE 1=1`
	args := []interface{}{}
	argCount := 0

	if entityType != "" {
		argCount++
		query += fmt.Sprintf(" AND entity_type = $%d", argCount)
		args = append(args, entityType)
	}
	if status != "" {
		argCount++
		query += fmt.Sprintf(" AND status = $%d", argCount)
		args = append(args, status)
	}

	query += " ORDER BY created_at DESC"

	argCount++
	query += fmt.Sprintf(" LIMIT $%d", argCount)
	args = append(args, filter.PageSize)

	argCount++
	query += fmt.Sprintf(" OFFSET $%d", argCount)
	args = append(args, (filter.Page-1)*filter.PageSize)

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var alerts []*model.FraudAlert
	for rows.Next() {
		var alert model.FraudAlert
		err := rows.Scan(&alert.ID, &alert.EntityType, &alert.EntityID, &alert.RuleID,
			&alert.Severity, &alert.Status, &alert.Description, &alert.Evidence,
			&alert.AssignedTo, &alert.ResolvedAt, &alert.ResolvedBy,
			&alert.CreatedAt, &alert.UpdatedAt)
		if err != nil {
			return nil, 0, err
		}
		alerts = append(alerts, &alert)
	}

	var total int64
	countQuery := `SELECT COUNT(*) FROM fraud_alerts WHERE 1=1`
	countArgs := args[:len(args)-2]
	err = r.db.QueryRow(ctx, countQuery, countArgs...).Scan(&total)
	if err != nil {
		return alerts, 0, err
	}

	return alerts, total, rows.Err()
}

func (r *FraudRepository) UpdateFraudAlert(ctx context.Context, alert *model.FraudAlert) error {
	query := `UPDATE fraud_alerts SET severity = $1, status = $2, description = $3, evidence = $4, assigned_to = $5, resolved_at = $5, resolved_by = $6, updated_at = $6 WHERE id = $7`
	_, err := r.db.Exec(ctx, query,
		alert.Severity, alert.Status, alert.Description, alert.Evidence,
		alert.AssignedTo, alert.ResolvedAt, alert.ResolvedBy,
		time.Now(), alert.ID,
	)
	return err
}

func (r *FraudRepository) CreateFraudRule(ctx context.Context, rule *model.FraudRule) error {
	query := `
		INSERT INTO fraud_rules (id, name, description, entity_type, conditions, severity, action, threshold, is_active, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
	`
	_, err := r.db.Exec(ctx, query,
		rule.ID, rule.Name, rule.Description, rule.EntityType, rule.Conditions,
		rule.Severity, rule.Action, rule.Threshold, rule.IsActive,
		rule.CreatedAt, rule.UpdatedAt,
	)
	return err
}

func (r *FraudRepository) GetFraudRule(ctx context.Context, id uuid.UUID) (*model.FraudRule, error) {
	query := `SELECT id, name, description, entity_type, conditions, severity, action, threshold, is_active, created_at, updated_at FROM fraud_rules WHERE id = $1`
	var rule model.FraudRule
	err := r.db.QueryRow(ctx, query, id).Scan(
		&rule.ID, &rule.Name, &rule.Description, &rule.EntityType, &rule.Conditions,
		&rule.Severity, &rule.Action, &rule.Threshold, &rule.IsActive,
		&rule.CreatedAt, &rule.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &rule, nil
}

func (r *FraudRepository) ListFraudRules(ctx context.Context, entityType string, activeOnly bool) ([]*model.FraudRule, error) {
	query := `SELECT id, name, description, entity_type, conditions, severity, action, threshold, is_active, created_at, updated_at FROM fraud_rules WHERE 1=1`
	args := []interface{}{}
	argCount := 0

	if entityType != "" {
		query += fmt.Sprintf(" AND entity_type = $%d", argCount+1)
		args = append(args, entityType)
	}
	if activeOnly {
		query += " AND is_active = true"
	}
	query += " ORDER BY name ASC"

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var rules []*model.FraudRule
	for rows.Next() {
		var rule model.FraudRule
		err := rows.Scan(&rule.ID, &rule.Name, &rule.Description, &rule.EntityType,
			&rule.Conditions, &rule.Severity, &rule.Action, &rule.Threshold,
			&rule.IsActive, &rule.CreatedAt, &rule.UpdatedAt)
		if err != nil {
			return nil, err
		}
		rules = append(rules, &rule)
	}
	return rules, rows.Err()
}

func (r *FraudRepository) UpdateFraudRule(ctx context.Context, rule *model.FraudRule) error {
	query := `UPDATE fraud_rules SET name = $1, description = $2, entity_type = $3, conditions = $4, severity = $5, action = $6, threshold = $7, is_active = $8, updated_at = $9 WHERE id = $10`
	_, err := r.db.Exec(ctx, query,
		rule.Name, rule.Description, rule.EntityType, rule.Conditions,
		rule.Severity, rule.Action, rule.Threshold, rule.IsActive,
		time.Now(), rule.ID,
	)
	return err
}

func (r *FraudRepository) DeleteFraudRule(ctx context.Context, id uuid.UUID) error {
	query := `DELETE FROM fraud_rules WHERE id = $1`
	_, err := r.db.Exec(ctx, query, id)
	return err
}

// ============================================================================
// LiveStream Repository
// ============================================================================

type LiveStreamRepository struct {
	db *database.Pool
}

func NewLiveStreamRepository(db *database.Pool) *LiveStreamRepository {
	return &LiveStreamRepository{db: db}
}

func (r *LiveStreamRepository) CreateStream(ctx context.Context, s *model.LiveStream) error {
	query := `INSERT INTO live_streams (id, host_user_id, title, description, thumbnail_url, stream_key, playback_url, status, category, viewer_count, peak_viewers, total_views, created_at, updated_at) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14)`
	_, err := r.db.Exec(ctx, query, s.ID, s.HostUserID, s.Title, s.Description, s.ThumbnailURL, s.StreamKey, s.PlaybackURL, s.Status, s.Category, s.ViewerCount, s.PeakViewers, s.TotalViews, s.CreatedAt, s.UpdatedAt)
	return err
}

func (r *LiveStreamRepository) GetStream(ctx context.Context, id uuid.UUID) (*model.LiveStream, error) {
	query := `SELECT id, host_user_id, title, description, thumbnail_url, stream_key, playback_url, status, category, viewer_count, peak_viewers, total_views, started_at, ended_at, created_at, updated_at FROM live_streams WHERE id = $1`
	var s model.LiveStream
	err := r.db.QueryRow(ctx, query, id).Scan(&s.ID, &s.HostUserID, &s.Title, &s.Description, &s.ThumbnailURL, &s.StreamKey, &s.PlaybackURL, &s.Status, &s.Category, &s.ViewerCount, &s.PeakViewers, &s.TotalViews, &s.StartedAt, &s.EndedAt, &s.CreatedAt, &s.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &s, nil
}

func (r *LiveStreamRepository) ListStreams(ctx context.Context, status string, limit, offset int) ([]*model.LiveStream, error) {
	query := `SELECT id, host_user_id, title, description, thumbnail_url, stream_key, playback_url, status, category, viewer_count, peak_viewers, total_views, started_at, ended_at, created_at, updated_at FROM live_streams WHERE ($1 = '' OR status = $1) ORDER BY created_at DESC LIMIT $2 OFFSET $3`
	rows, err := r.db.Query(ctx, query, status, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*model.LiveStream
	for rows.Next() {
		var s model.LiveStream
		if err := rows.Scan(&s.ID, &s.HostUserID, &s.Title, &s.Description, &s.ThumbnailURL, &s.StreamKey, &s.PlaybackURL, &s.Status, &s.Category, &s.ViewerCount, &s.PeakViewers, &s.TotalViews, &s.StartedAt, &s.EndedAt, &s.CreatedAt, &s.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, &s)
	}
	return out, rows.Err()
}

func (r *LiveStreamRepository) UpdateStream(ctx context.Context, s *model.LiveStream) error {
	query := `UPDATE live_streams SET title=$2, description=$3, status=$4, viewer_count=$5, peak_viewers=$6, total_views=$7, started_at=$8, ended_at=$9, updated_at=$10 WHERE id=$1`
	_, err := r.db.Exec(ctx, query, s.ID, s.Title, s.Description, s.Status, s.ViewerCount, s.PeakViewers, s.TotalViews, s.StartedAt, s.EndedAt, time.Now())
	return err
}

func (r *LiveStreamRepository) CreateViewer(ctx context.Context, v *model.StreamViewer) error {
	query := `INSERT INTO stream_viewers (id, stream_id, user_id, joined_at, is_active) VALUES ($1,$2,$3,$4,$5)`
	_, err := r.db.Exec(ctx, query, v.ID, v.StreamID, v.UserID, v.JoinedAt, v.IsActive)
	return err
}

func (r *LiveStreamRepository) LeaveStream(ctx context.Context, streamID, userID uuid.UUID) error {
	query := `UPDATE stream_viewers SET left_at=$3, is_active=false, duration_seconds=EXTRACT(EPOCH FROM ($3 - joined_at))::int WHERE stream_id=$1 AND user_id=$2 AND is_active=true`
	_, err := r.db.Exec(ctx, query, streamID, userID, time.Now())
	return err
}

func (r *LiveStreamRepository) CreateGift(ctx context.Context, gift *model.StreamGift) error {
	query := `INSERT INTO stream_gifts (id, stream_id, sender_id, recipient_id, gift_type, quantity, value, message, created_at) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)`
	_, err := r.db.Exec(ctx, query, gift.ID, gift.StreamID, gift.SenderID, gift.RecipientID, gift.GiftType, gift.Quantity, gift.Value, gift.Message, gift.CreatedAt)
	return err
}

func (r *LiveStreamRepository) ListGifts(ctx context.Context, streamID uuid.UUID, limit, offset int) ([]*model.StreamGift, error) {
	query := `SELECT id, stream_id, sender_id, recipient_id, gift_type, quantity, value, message, created_at FROM stream_gifts WHERE stream_id=$1 ORDER BY created_at DESC LIMIT $2 OFFSET $3`
	rows, err := r.db.Query(ctx, query, streamID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*model.StreamGift
	for rows.Next() {
		var g model.StreamGift
		if err := rows.Scan(&g.ID, &g.StreamID, &g.SenderID, &g.RecipientID, &g.GiftType, &g.Quantity, &g.Value, &g.Message, &g.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, &g)
	}
	return out, rows.Err()
}

// ============================================================================
// Survey Repository
// ============================================================================

type SurveyRepository struct {
	db *database.Pool
}

func NewSurveyRepository(db *database.Pool) *SurveyRepository {
	return &SurveyRepository{db: db}
}

func (r *SurveyRepository) CreateSurvey(ctx context.Context, s *model.Survey) error {
	query := `INSERT INTO surveys (id, title, description, status, is_anonymous, created_by, created_at, updated_at) VALUES ($1,$2,$3,$4,$5,$6,$7,$8)`
	_, err := r.db.Exec(ctx, query, s.ID, s.Title, s.Description, s.Status, s.IsAnonymous, s.CreatedBy, s.CreatedAt, s.UpdatedAt)
	return err
}

func (r *SurveyRepository) GetSurvey(ctx context.Context, id uuid.UUID) (*model.Survey, error) {
	query := `SELECT id, title, description, status, is_anonymous, created_by, created_at, updated_at FROM surveys WHERE id=$1`
	var s model.Survey
	err := r.db.QueryRow(ctx, query, id).Scan(&s.ID, &s.Title, &s.Description, &s.Status, &s.IsAnonymous, &s.CreatedBy, &s.CreatedAt, &s.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &s, nil
}

func (r *SurveyRepository) ListSurveys(ctx context.Context, status string, limit, offset int) ([]*model.Survey, error) {
	query := `SELECT id, title, description, status, is_anonymous, created_by, created_at, updated_at FROM surveys WHERE ($1 = '' OR status = $1) ORDER BY created_at DESC LIMIT $2 OFFSET $3`
	rows, err := r.db.Query(ctx, query, status, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*model.Survey
	for rows.Next() {
		var s model.Survey
		if err := rows.Scan(&s.ID, &s.Title, &s.Description, &s.Status, &s.IsAnonymous, &s.CreatedBy, &s.CreatedAt, &s.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, &s)
	}
	return out, rows.Err()
}

func (r *SurveyRepository) CreateQuestion(ctx context.Context, q *model.SurveyQuestion) error {
	query := `INSERT INTO survey_questions (id, survey_id, question_text, question_type, options, is_required, sort_order) VALUES ($1,$2,$3,$4,$5,$6,$7)`
	_, err := r.db.Exec(ctx, query, q.ID, q.SurveyID, q.QuestionText, q.QuestionType, q.Options, q.IsRequired, q.Order)
	return err
}

func (r *SurveyRepository) GetQuestions(ctx context.Context, surveyID uuid.UUID) ([]*model.SurveyQuestion, error) {
	query := `SELECT id, survey_id, question_text, question_type, options, is_required, sort_order FROM survey_questions WHERE survey_id=$1 ORDER BY sort_order`
	rows, err := r.db.Query(ctx, query, surveyID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*model.SurveyQuestion
	for rows.Next() {
		var q model.SurveyQuestion
		if err := rows.Scan(&q.ID, &q.SurveyID, &q.QuestionText, &q.QuestionType, &q.Options, &q.IsRequired, &q.Order); err != nil {
			return nil, err
		}
		out = append(out, &q)
	}
	return out, rows.Err()
}

func (r *SurveyRepository) CreateResponse(ctx context.Context, resp *model.SurveyResponse) error {
	query := `INSERT INTO survey_responses (id, survey_id, user_id, answers, completed_at, created_at) VALUES ($1,$2,$3,$4,$5,$6)`
	_, err := r.db.Exec(ctx, query, resp.ID, resp.SurveyID, resp.UserID, resp.Answers, resp.CompletedAt, resp.CreatedAt)
	return err
}

func (r *SurveyRepository) CountResponses(ctx context.Context, surveyID uuid.UUID) (int64, error) {
	var count int64
	err := r.db.QueryRow(ctx, `SELECT COUNT(*) FROM survey_responses WHERE survey_id=$1`, surveyID).Scan(&count)
	return count, err
}

// ============================================================================
// Growth/Loyalty Repository
// ============================================================================

type GrowthRepository struct{ db *database.Pool }

func NewGrowthRepository(db *database.Pool) *GrowthRepository { return &GrowthRepository{db: db} }

func (r *GrowthRepository) GetLoyaltyPoints(ctx context.Context, userID uuid.UUID) (*model.LoyaltyPoints, error) {
	q := `SELECT id, user_id, points, tier, updated_at FROM loyalty_points WHERE user_id=$1`
	var lp model.LoyaltyPoints
	err := r.db.QueryRow(ctx, q, userID).Scan(&lp.ID, &lp.UserID, &lp.Points, &lp.Tier, &lp.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &lp, nil
}

func (r *GrowthRepository) UpsertLoyaltyPoints(ctx context.Context, lp *model.LoyaltyPoints) error {
	q := `INSERT INTO loyalty_points (id, user_id, points, tier, updated_at) VALUES ($1,$2,$3,$4,$5)
		ON CONFLICT (user_id) DO UPDATE SET points=$3, tier=$4, updated_at=$5`
	_, err := r.db.Exec(ctx, q, lp.ID, lp.UserID, lp.Points, lp.Tier, lp.UpdatedAt)
	return err
}

func (r *GrowthRepository) CreateLoyaltyTransaction(ctx context.Context, t *model.LoyaltyTransaction) error {
	q := `INSERT INTO loyalty_transactions (id, user_id, type, points, reference, created_at) VALUES ($1,$2,$3,$4,$5,$6)`
	_, err := r.db.Exec(ctx, q, t.ID, t.UserID, t.Type, t.Points, t.Reference, t.CreatedAt)
	return err
}

func (r *GrowthRepository) ListCampaigns(ctx context.Context, activeOnly bool) ([]*model.Campaign, error) {
	q := `SELECT id, name, description, type, value, min_order_value, max_discount, start_date, end_date, is_active, created_at, updated_at FROM campaigns`
	if activeOnly {
		q += ` WHERE is_active = true`
	}
	q += ` ORDER BY created_at DESC`
	rows, err := r.db.Query(ctx, q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*model.Campaign
	for rows.Next() {
		var c model.Campaign
		if err := rows.Scan(&c.ID, &c.Name, &c.Description, &c.Type, &c.Value, &c.MinOrderValue, &c.MaxDiscount, &c.StartDate, &c.EndDate, &c.IsActive, &c.CreatedAt, &c.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, &c)
	}
	return out, rows.Err()
}

func (r *GrowthRepository) GetCampaign(ctx context.Context, id uuid.UUID) (*model.Campaign, error) {
	q := `SELECT id, name, description, type, value, min_order_value, max_discount, start_date, end_date, is_active, created_at, updated_at FROM campaigns WHERE id=$1`
	var c model.Campaign
	err := r.db.QueryRow(ctx, q, id).Scan(&c.ID, &c.Name, &c.Description, &c.Type, &c.Value, &c.MinOrderValue, &c.MaxDiscount, &c.StartDate, &c.EndDate, &c.IsActive, &c.CreatedAt, &c.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &c, nil
}

// ============================================================================
// Support Repository
// ============================================================================

type SupportRepository struct{ db *database.Pool }

func NewSupportRepository(db *database.Pool) *SupportRepository { return &SupportRepository{db: db} }

func (r *SupportRepository) CreateTicket(ctx context.Context, t *model.SupportTicket) error {
	q := `INSERT INTO support_tickets (id, user_id, subject, description, status, priority, created_at, updated_at) VALUES ($1,$2,$3,$4,$5,$6,$7,$8)`
	_, err := r.db.Exec(ctx, q, t.ID, t.UserID, t.Subject, t.Description, t.Status, t.Priority, t.CreatedAt, t.UpdatedAt)
	return err
}

func (r *SupportRepository) GetTicket(ctx context.Context, id uuid.UUID) (*model.SupportTicket, error) {
	q := `SELECT id, user_id, subject, description, status, priority, assigned_to, created_at, updated_at, resolved_at FROM support_tickets WHERE id=$1`
	var t model.SupportTicket
	err := r.db.QueryRow(ctx, q, id).Scan(&t.ID, &t.UserID, &t.Subject, &t.Description, &t.Status, &t.Priority, &t.AssignedTo, &t.CreatedAt, &t.UpdatedAt, &t.ResolvedAt)
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func (r *SupportRepository) ListTickets(ctx context.Context, userID uuid.UUID, status string, limit, offset int) ([]*model.SupportTicket, error) {
	q := `SELECT id, user_id, subject, description, status, priority, assigned_to, created_at, updated_at, resolved_at FROM support_tickets WHERE ($1::uuid IS NULL OR user_id=$1) AND ($2='' OR status=$2) ORDER BY created_at DESC LIMIT $3 OFFSET $4`
	rows, err := r.db.Query(ctx, q, userID, status, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*model.SupportTicket
	for rows.Next() {
		var t model.SupportTicket
		if err := rows.Scan(&t.ID, &t.UserID, &t.Subject, &t.Description, &t.Status, &t.Priority, &t.AssignedTo, &t.CreatedAt, &t.UpdatedAt, &t.ResolvedAt); err != nil {
			return nil, err
		}
		out = append(out, &t)
	}
	return out, rows.Err()
}

func (r *SupportRepository) AddMessage(ctx context.Context, m *model.SupportMessage) error {
	q := `INSERT INTO support_messages (id, ticket_id, sender_id, message, is_admin, created_at) VALUES ($1,$2,$3,$4,$5,$6)`
	_, err := r.db.Exec(ctx, q, m.ID, m.TicketID, m.SenderID, m.Message, m.IsAdmin, m.CreatedAt)
	return err
}

func (r *SupportRepository) ListMessages(ctx context.Context, ticketID uuid.UUID) ([]*model.SupportMessage, error) {
	q := `SELECT id, ticket_id, sender_id, message, is_admin, created_at FROM support_messages WHERE ticket_id=$1 ORDER BY created_at`
	rows, err := r.db.Query(ctx, q, ticketID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*model.SupportMessage
	for rows.Next() {
		var m model.SupportMessage
		if err := rows.Scan(&m.ID, &m.TicketID, &m.SenderID, &m.Message, &m.IsAdmin, &m.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, &m)
	}
	return out, rows.Err()
}
