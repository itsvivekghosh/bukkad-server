package repository

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

type ChatRepository struct {
	db *pgxpool.Pool
}

func NewChatRepository(db *pgxpool.Pool) *ChatRepository {
	return &ChatRepository{db: db}
}

func (r *ChatRepository) CreateSession(ctx context.Context, s *ChatSession) error {
	_, err := r.db.Exec(ctx, `
		INSERT INTO chat_sessions (id, user_id, restaurant_id, agent_id, status, created_at, updated_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7)`,
		s.ID, s.UserID, s.RestaurantID, s.AgentID, s.Status, s.CreatedAt, s.UpdatedAt)
	return err
}

func (r *ChatRepository) GetSession(ctx context.Context, id string) (*ChatSession, error) {
	var s ChatSession
	err := r.db.QueryRow(ctx, `
		SELECT id, user_id, restaurant_id, agent_id, status, created_at, updated_at
		FROM chat_sessions WHERE id = $1`, id).Scan(
		&s.ID, &s.UserID, &s.RestaurantID, &s.AgentID, &s.Status, &s.CreatedAt, &s.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &s, nil
}

func (r *ChatRepository) UpdateSession(ctx context.Context, s *ChatSession) error {
	_, err := r.db.Exec(ctx, `
		UPDATE chat_sessions SET restaurant_id = $2, agent_id = $3, status = $4, updated_at = $5
		WHERE id = $1`,
		s.ID, s.RestaurantID, s.AgentID, s.Status, s.UpdatedAt)
	return err
}

func (r *ChatRepository) ListSessionsByUser(ctx context.Context, userID string) ([]*ChatSession, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, user_id, restaurant_id, agent_id, status, created_at, updated_at
		FROM chat_sessions WHERE user_id = $1 ORDER BY created_at DESC LIMIT 100`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var sessions []*ChatSession
	for rows.Next() {
		var s ChatSession
		if err := rows.Scan(&s.ID, &s.UserID, &s.RestaurantID, &s.AgentID, &s.Status, &s.CreatedAt, &s.UpdatedAt); err != nil {
			return nil, err
		}
		sessions = append(sessions, &s)
	}
	return sessions, nil
}

func (r *ChatRepository) ListSessionsByAgent(ctx context.Context, agentID string) ([]*ChatSession, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, user_id, restaurant_id, agent_id, status, created_at, updated_at
		FROM chat_sessions WHERE agent_id = $1 ORDER BY created_at DESC LIMIT 100`, agentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var sessions []*ChatSession
	for rows.Next() {
		var s ChatSession
		if err := rows.Scan(&s.ID, &s.UserID, &s.RestaurantID, &s.AgentID, &s.Status, &s.CreatedAt, &s.UpdatedAt); err != nil {
			return nil, err
		}
		sessions = append(sessions, &s)
	}
	return sessions, nil
}

func (r *ChatRepository) AddMessage(ctx context.Context, m *ChatMessage) error {
	_, err := r.db.Exec(ctx, `
		INSERT INTO chat_messages (id, session_id, sender_id, sender_type, content, metadata, created_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7)`,
		m.ID, m.SessionID, m.SenderID, m.SenderType, m.Content, m.Metadata, m.CreatedAt)
	return err
}

func (r *ChatRepository) GetMessages(ctx context.Context, sessionID string) ([]*ChatMessage, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, session_id, sender_id, sender_type, content, metadata, created_at
		FROM chat_messages WHERE session_id = $1 ORDER BY created_at ASC LIMIT 200`, sessionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var messages []*ChatMessage
	for rows.Next() {
		var m ChatMessage
		if err := rows.Scan(&m.ID, &m.SessionID, &m.SenderID, &m.SenderType, &m.Content, &m.Metadata, &m.CreatedAt); err != nil {
			return nil, err
		}
		messages = append(messages, &m)
	}
	return messages, nil
}
