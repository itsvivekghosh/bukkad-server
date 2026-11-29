package repository

import (
	"context"
	"database/sql"
	"time"

	"com.bhukkad/engagement/internal/entity"
)

// SQLGrowthCampaignRepository is a PostgreSQL-backed GrowthCampaignRepository.
type SQLGrowthCampaignRepository struct{ db *sql.DB }

func NewSQLGrowthCampaignRepository(db *sql.DB) *SQLGrowthCampaignRepository {
	return &SQLGrowthCampaignRepository{db: db}
}

func (r *SQLGrowthCampaignRepository) Create(ctx context.Context, c *entity.PromotionCampaign) error {
	if c.CreatedAt.IsZero() {
		c.CreatedAt = time.Now().UTC()
	}
	return r.db.QueryRowContext(ctx, `INSERT INTO promotion_campaigns (id, name, description, status, start_date, end_date, created_at) VALUES ($1,$2,$3,$4,$5,$6,$7) RETURNING id, created_at`,
		c.ID, c.Name, nullStr(c.Description), c.Status, nullStr(c.StartDate), nullStr(c.EndDate), c.CreatedAt).Scan(&c.ID, &c.CreatedAt)
}

func (r *SQLGrowthCampaignRepository) List(ctx context.Context, offset, limit int) ([]*entity.PromotionCampaign, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id, name, description, status, start_date, end_date, created_at FROM promotion_campaigns ORDER BY created_at DESC LIMIT $1 OFFSET $2`, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*entity.PromotionCampaign
	for rows.Next() {
		var c entity.PromotionCampaign
		var desc, sd, ed sql.NullString
		if err := rows.Scan(&c.ID, &c.Name, &desc, &c.Status, &sd, &ed, &c.CreatedAt); err != nil {
			return nil, err
		}
		c.Description, c.StartDate, c.EndDate = desc.String, sd.String, ed.String
		out = append(out, &c)
	}
	return out, rows.Err()
}

// SQLReferralRepository is a PostgreSQL-backed ReferralRepository.
type SQLReferralRepository struct{ db *sql.DB }

func NewSQLReferralRepository(db *sql.DB) *SQLReferralRepository { return &SQLReferralRepository{db: db} }

func (r *SQLReferralRepository) Create(ctx context.Context, ref *entity.Referral) error {
	if ref.CreatedAt.IsZero() {
		ref.CreatedAt = time.Now().UTC()
	}
	return r.db.QueryRowContext(ctx, `INSERT INTO referrals (id, referrer_id, referred_id, reward, created_at) VALUES ($1,$2,$3,$4,$5) RETURNING id, created_at`,
		ref.ID, ref.ReferrerID, ref.ReferredID, ref.Reward, ref.CreatedAt).Scan(&ref.ID, &ref.CreatedAt)
}

func (r *SQLReferralRepository) FindByReferrer(ctx context.Context, referrerID string, offset, limit int) ([]*entity.Referral, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id, referrer_id, referred_id, reward, created_at FROM referrals WHERE referrer_id=$1 ORDER BY created_at DESC LIMIT $2 OFFSET $3`, referrerID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*entity.Referral
	for rows.Next() {
		var ref entity.Referral
		if err := rows.Scan(&ref.ID, &ref.ReferrerID, &ref.ReferredID, &ref.Reward, &ref.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, &ref)
	}
	return out, rows.Err()
}

// SQLSurveyRepository is a PostgreSQL-backed SurveyRepository.
type SQLSurveyRepository struct{ db *sql.DB }

func NewSQLSurveyRepository(db *sql.DB) *SQLSurveyRepository { return &SQLSurveyRepository{db: db} }

func (r *SQLSurveyRepository) Create(ctx context.Context, s *entity.Survey) error {
	if s.CreatedAt.IsZero() {
		s.CreatedAt = time.Now().UTC()
	}
	return r.db.QueryRowContext(ctx, `INSERT INTO surveys (id, title, description, status, created_at) VALUES ($1,$2,$3,$4,$5) RETURNING id, created_at`,
		s.ID, s.Title, nullStr(s.Description), s.Status, s.CreatedAt).Scan(&s.ID, &s.CreatedAt)
}

func (r *SQLSurveyRepository) FindByID(ctx context.Context, id int64) (*entity.Survey, error) {
	var s entity.Survey
	var desc sql.NullString
	err := r.db.QueryRowContext(ctx, `SELECT id, title, description, status, created_at FROM surveys WHERE id=$1`, id).
		Scan(&s.ID, &s.Title, &desc, &s.Status, &s.CreatedAt)
	if err != nil {
		return nil, notFound(err)
	}
	s.Description = desc.String
	return &s, nil
}

func (r *SQLSurveyRepository) List(ctx context.Context, offset, limit int) ([]*entity.Survey, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id, title, description, status, created_at FROM surveys ORDER BY created_at DESC LIMIT $1 OFFSET $2`, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*entity.Survey
	for rows.Next() {
		var s entity.Survey
		var desc sql.NullString
		if err := rows.Scan(&s.ID, &s.Title, &desc, &s.Status, &s.CreatedAt); err != nil {
			return nil, err
		}
		s.Description = desc.String
		out = append(out, &s)
	}
	return out, rows.Err()
}

// SQLFraudScoreRepository is a PostgreSQL-backed FraudScoreRepository.
type SQLFraudScoreRepository struct{ db *sql.DB }

func NewSQLFraudScoreRepository(db *sql.DB) *SQLFraudScoreRepository {
	return &SQLFraudScoreRepository{db: db}
}

func (r *SQLFraudScoreRepository) Create(ctx context.Context, f *entity.FraudScore) error {
	if f.CreatedAt.IsZero() {
		f.CreatedAt = time.Now().UTC()
	}
	return r.db.QueryRowContext(ctx, `INSERT INTO fraud_scores (id, entity_id, entity_type, score, level, created_at) VALUES ($1,$2,$3,$4,$5,$6) RETURNING id, created_at`,
		f.ID, f.EntityID, f.EntityType, f.Score, f.Level, f.CreatedAt).Scan(&f.ID, &f.CreatedAt)
}

func (r *SQLFraudScoreRepository) FindByEntity(ctx context.Context, entityID, entityType string) (*entity.FraudScore, error) {
	var f entity.FraudScore
	err := r.db.QueryRowContext(ctx, `SELECT id, entity_id, entity_type, score, level, created_at FROM fraud_scores WHERE entity_id=$1 AND entity_type=$2`, entityID, entityType).
		Scan(&f.ID, &f.EntityID, &f.EntityType, &f.Score, &f.Level, &f.CreatedAt)
	if err != nil {
		return nil, notFound(err)
	}
	return &f, nil
}