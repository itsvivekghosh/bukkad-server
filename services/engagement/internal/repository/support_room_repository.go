package repository

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type SupportRoomRepository struct {
	db *pgxpool.Pool
}

func NewSupportRoomRepository(db *pgxpool.Pool) *SupportRoomRepository {
	return &SupportRoomRepository{db: db}
}

type SupportRoom struct {
	ID        string    `json:"id"`
	UserID    string    `json:"user_id"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type SupportMessage struct {
	ID        string    `json:"id"`
	RoomID    string    `json:"room_id"`
	SenderID  string    `json:"sender_id"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
}

func (r *SupportRoomRepository) Create(ctx context.Context, room *SupportRoom) error {
	_, err := r.db.Exec(ctx, `
		INSERT INTO support_rooms (id, user_id, status, created_at, updated_at)
		VALUES ($1,$2,$3,$4,$5)`,
		room.ID, room.UserID, room.Status, room.CreatedAt, room.UpdatedAt)
	return err
}

func (r *SupportRoomRepository) GetByID(ctx context.Context, id string) (*SupportRoom, error) {
	var room SupportRoom
	err := r.db.QueryRow(ctx, `
		SELECT id, user_id, status, created_at, updated_at
		FROM support_rooms WHERE id = $1`, id).Scan(
		&room.ID, &room.UserID, &room.Status, &room.CreatedAt, &room.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &room, nil
}

func (r *SupportRoomRepository) ListByUser(ctx context.Context, userID string, limit, offset int) ([]*SupportRoom, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, user_id, status, created_at, updated_at
		FROM support_rooms WHERE user_id = $1 ORDER BY created_at DESC LIMIT $2 OFFSET $3`, userID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var rooms []*SupportRoom
	for rows.Next() {
		var room SupportRoom
		if err := rows.Scan(&room.ID, &room.UserID, &room.Status, &room.CreatedAt, &room.UpdatedAt); err != nil {
			return nil, err
		}
		rooms = append(rooms, &room)
	}
	return rooms, rows.Err()
}

func (r *SupportRoomRepository) ListAll(ctx context.Context, limit, offset int) ([]*SupportRoom, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, user_id, status, created_at, updated_at
		FROM support_rooms ORDER BY created_at DESC LIMIT $1 OFFSET $2`, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var rooms []*SupportRoom
	for rows.Next() {
		var room SupportRoom
		if err := rows.Scan(&room.ID, &room.UserID, &room.Status, &room.CreatedAt, &room.UpdatedAt); err != nil {
			return nil, err
		}
		rooms = append(rooms, &room)
	}
	return rooms, rows.Err()
}

func (r *SupportRoomRepository) UpdateStatus(ctx context.Context, id, status string) error {
	_, err := r.db.Exec(ctx, `
		UPDATE support_rooms SET status = $2, updated_at = NOW() WHERE id = $1`, id, status)
	return err
}

func (r *SupportRoomRepository) AddMessage(ctx context.Context, msg *SupportMessage) error {
	_, err := r.db.Exec(ctx, `
		INSERT INTO support_messages (id, room_id, sender_id, content, created_at)
		VALUES ($1,$2,$3,$4,$5)`,
		msg.ID, msg.RoomID, msg.SenderID, msg.Content, msg.CreatedAt)
	return err
}

func (r *SupportRoomRepository) GetMessages(ctx context.Context, roomID string, limit, offset int) ([]*SupportMessage, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, room_id, sender_id, content, created_at
		FROM support_messages WHERE room_id = $1 ORDER BY created_at ASC LIMIT $2 OFFSET $3`, roomID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var messages []*SupportMessage
	for rows.Next() {
		var msg SupportMessage
		if err := rows.Scan(&msg.ID, &msg.RoomID, &msg.SenderID, &msg.Content, &msg.CreatedAt); err != nil {
			return nil, err
		}
		messages = append(messages, &msg)
	}
	return messages, rows.Err()
}