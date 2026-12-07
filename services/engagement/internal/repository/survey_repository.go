package repository

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

type SurveyRepository struct {
	db *pgxpool.Pool
}

func NewSurveyRepository(db *pgxpool.Pool) *SurveyRepository {
	return &SurveyRepository{db: db}
}

func (r *SurveyRepository) Create(ctx context.Context, s *SurveyResponse) error {
	_, err := r.db.Exec(ctx, `
		INSERT INTO survey_responses (id, survey_id, user_id, answers, created_at)
		VALUES ($1,$2,$3,$4,$5)`,
		s.ID, s.SurveyID, s.UserID, s.Answers, s.CreatedAt)
	return err
}

func (r *SurveyRepository) GetBySurveyID(ctx context.Context, surveyID string) ([]*SurveyResponse, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, survey_id, user_id, answers, created_at
		FROM survey_responses WHERE survey_id = $1 ORDER BY created_at DESC`, surveyID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var responses []*SurveyResponse
	for rows.Next() {
		var s SurveyResponse
		if err := rows.Scan(&s.ID, &s.SurveyID, &s.UserID, &s.Answers, &s.CreatedAt); err != nil {
			return nil, err
		}
		responses = append(responses, &s)
	}
	return responses, nil
}

func (r *SurveyRepository) GetByUserID(ctx context.Context, userID string) ([]*SurveyResponse, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, survey_id, user_id, answers, created_at
		FROM survey_responses WHERE user_id = $1 ORDER BY created_at DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var responses []*SurveyResponse
	for rows.Next() {
		var s SurveyResponse
		if err := rows.Scan(&s.ID, &s.SurveyID, &s.UserID, &s.Answers, &s.CreatedAt); err != nil {
			return nil, err
		}
		responses = append(responses, &s)
	}
	return responses, nil
}
