package repository

import (
	"context"
	"database/sql"
	"time"

	"com.bhukkad/engagement/internal/entity"
)

// SQLChatSessionRepository is a PostgreSQL-backed ChatSessionRepository.
type SQLChatSessionRepository struct{ db *sql.DB }

func NewSQLChatSessionRepository(db *sql.DB) *SQLChatSessionRepository {
	return &SQLChatSessionRepository{db: db}
}

func (r *SQLChatSessionRepository) Create(ctx context.Context, s *entity.ChatSession) error {
	now := time.Now().UTC()
	if s.CreatedAt.IsZero() {
		s.CreatedAt = now
	}
	s.UpdatedAt = now
	return r.db.QueryRowContext(ctx, `INSERT INTO chat_sessions (id, session_id, customer_id, order_id, department, subject, priority, status, created_at, updated_at) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10) RETURNING id`,
		s.ID, s.SessionID, s.CustomerID, nullInt64(s.OrderID), nullStr(s.Department), nullStr(s.Subject), s.Priority, s.Status, s.CreatedAt, s.UpdatedAt).Scan(&s.ID)
}

func (r *SQLChatSessionRepository) FindBySessionID(ctx context.Context, sessionID string) (*entity.ChatSession, error) {
	var s entity.ChatSession
	var orderID sql.NullInt64
	var dept, subj sql.NullString
	err := r.db.QueryRowContext(ctx, `SELECT id, session_id, customer_id, order_id, department, subject, priority, status, created_at, updated_at FROM chat_sessions WHERE session_id=$1`, sessionID).
		Scan(&s.ID, &s.SessionID, &s.CustomerID, &orderID, &dept, &subj, &s.Priority, &s.Status, &s.CreatedAt, &s.UpdatedAt)
	if err != nil {
		return nil, notFound(err)
	}
	if orderID.Valid {
		s.OrderID = &orderID.Int64
	}
	s.Department, s.Subject = dept.String, subj.String
	return &s, nil
}

func (r *SQLChatSessionRepository) ListByCustomer(ctx context.Context, customerID int64, offset, limit int) ([]*entity.ChatSession, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id, session_id, customer_id, order_id, department, subject, priority, status, created_at, updated_at FROM chat_sessions WHERE customer_id=$1 ORDER BY created_at DESC LIMIT $2 OFFSET $3`, customerID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*entity.ChatSession
	for rows.Next() {
		var s entity.ChatSession
		var orderID sql.NullInt64
		var dept, subj sql.NullString
		if err := rows.Scan(&s.ID, &s.SessionID, &s.CustomerID, &orderID, &dept, &subj, &s.Priority, &s.Status, &s.CreatedAt, &s.UpdatedAt); err != nil {
			return nil, err
		}
		if orderID.Valid {
			s.OrderID = &orderID.Int64
		}
		s.Department, s.Subject = dept.String, subj.String
		out = append(out, &s)
	}
	return out, rows.Err()
}

// SQLChatMessageRepository is a PostgreSQL-backed ChatMessageRepository.
type SQLChatMessageRepository struct{ db *sql.DB }

func NewSQLChatMessageRepository(db *sql.DB) *SQLChatMessageRepository {
	return &SQLChatMessageRepository{db: db}
}

func (r *SQLChatMessageRepository) Create(ctx context.Context, m *entity.ChatSessionMessage) error {
	if m.CreatedAt.IsZero() {
		m.CreatedAt = time.Now().UTC()
	}
	return r.db.QueryRowContext(ctx, `INSERT INTO chat_session_messages (id, message_id, session_id, sender_id, sender_role, message_type, content_type, content, reply_to_id, created_at) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10) RETURNING id`,
		m.ID, m.MessageID, m.SessionID, m.SenderID, m.SenderRole, m.MessageType, m.ContentType, m.Content, nullStrPtr(m.ReplyToID), m.CreatedAt).Scan(&m.ID)
}

func (r *SQLChatMessageRepository) ListBySession(ctx context.Context, sessionID string, offset, limit int) ([]*entity.ChatSessionMessage, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id, message_id, session_id, sender_id, sender_role, message_type, content_type, content, reply_to_id, created_at FROM chat_session_messages WHERE session_id=$1 ORDER BY created_at LIMIT $2 OFFSET $3`, sessionID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*entity.ChatSessionMessage
	for rows.Next() {
		var m entity.ChatSessionMessage
		var reply sql.NullString
		if err := rows.Scan(&m.ID, &m.MessageID, &m.SessionID, &m.SenderID, &m.SenderRole, &m.MessageType, &m.ContentType, &m.Content, &reply, &m.CreatedAt); err != nil {
			return nil, err
		}
		if reply.Valid {
			s := reply.String
			m.ReplyToID = &s
		}
		out = append(out, &m)
	}
	return out, rows.Err()
}

// SQLAttachmentRepository is a PostgreSQL-backed AttachmentRepository.
type SQLAttachmentRepository struct{ db *sql.DB }

func NewSQLAttachmentRepository(db *sql.DB) *SQLAttachmentRepository { return &SQLAttachmentRepository{db: db} }

func (r *SQLAttachmentRepository) Create(ctx context.Context, a *entity.Attachment) error {
	if a.CreatedAt.IsZero() {
		a.CreatedAt = time.Now().UTC()
	}
	return r.db.QueryRowContext(ctx, `INSERT INTO attachments (id, message_id, file_name, url, created_at) VALUES ($1,$2,$3,$4,$5) RETURNING id`,
		a.ID, a.MessageID, a.FileName, a.URL, a.CreatedAt).Scan(&a.ID)
}

func (r *SQLAttachmentRepository) FindByMessageID(ctx context.Context, messageID string) ([]*entity.Attachment, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id, message_id, file_name, url, created_at FROM attachments WHERE message_id=$1`, messageID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*entity.Attachment
	for rows.Next() {
		var a entity.Attachment
		if err := rows.Scan(&a.ID, &a.MessageID, &a.FileName, &a.URL, &a.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, &a)
	}
	return out, rows.Err()
}

// SQLFraudCaseRepository is a PostgreSQL-backed FraudCaseRepository.
type SQLFraudCaseRepository struct{ db *sql.DB }

func NewSQLFraudCaseRepository(db *sql.DB) *SQLFraudCaseRepository { return &SQLFraudCaseRepository{db: db} }

func (r *SQLFraudCaseRepository) Create(ctx context.Context, c *entity.FraudCase) error {
	now := time.Now().UTC()
	if c.CreatedAt.IsZero() {
		c.CreatedAt = now
	}
	c.UpdatedAt = now
	return r.db.QueryRowContext(ctx, `INSERT INTO fraud_cases (id, case_id, session_id, fraud_type, risk_score, confidence_level, detection_method, flags_found, details, status, created_at, updated_at) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12) RETURNING id`,
		c.ID, c.CaseID, c.SessionID, c.FraudType, c.RiskScore, c.ConfidenceLevel, c.DetectionMethod, nullStr(c.FlagsFound), nullStr(c.Details), c.Status, c.CreatedAt, c.UpdatedAt).Scan(&c.ID)
}

func (r *SQLFraudCaseRepository) ListByStatus(ctx context.Context, status string, offset, limit int) ([]*entity.FraudCase, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id, case_id, session_id, fraud_type, risk_score, confidence_level, detection_method, flags_found, details, status, created_at, updated_at FROM fraud_cases WHERE status=$1 ORDER BY created_at DESC LIMIT $2 OFFSET $3`, status, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*entity.FraudCase
	for rows.Next() {
		var c entity.FraudCase
		var flags, det sql.NullString
		if err := rows.Scan(&c.ID, &c.CaseID, &c.SessionID, &c.FraudType, &c.RiskScore, &c.ConfidenceLevel, &c.DetectionMethod, &flags, &det, &c.Status, &c.CreatedAt, &c.UpdatedAt); err != nil {
			return nil, err
		}
		c.FlagsFound, c.Details = flags.String, det.String
		out = append(out, &c)
	}
	return out, rows.Err()
}

// SQLSupportChatRoomRepository is a PostgreSQL-backed SupportChatRoomRepository.
type SQLSupportChatRoomRepository struct{ db *sql.DB }

func NewSQLSupportChatRoomRepository(db *sql.DB) *SQLSupportChatRoomRepository {
	return &SQLSupportChatRoomRepository{db: db}
}

func (r *SQLSupportChatRoomRepository) Create(ctx context.Context, room *entity.SupportChatRoom) error {
	if room.CreatedAt.IsZero() {
		room.CreatedAt = time.Now().UTC()
	}
	return r.db.QueryRowContext(ctx, `INSERT INTO support_chat_rooms (id, room_id, name, type, created_at) VALUES ($1,$2,$3,$4,$5) RETURNING id`,
		room.ID, room.RoomID, room.Name, room.Type, room.CreatedAt).Scan(&room.ID)
}

// SQLSupportChatMessageRepository is a PostgreSQL-backed SupportChatMessageRepository.
type SQLSupportChatMessageRepository struct{ db *sql.DB }

func NewSQLSupportChatMessageRepository(db *sql.DB) *SQLSupportChatMessageRepository {
	return &SQLSupportChatMessageRepository{db: db}
}

func (r *SQLSupportChatMessageRepository) Create(ctx context.Context, m *entity.SupportChatMessage) error {
	if m.CreatedAt.IsZero() {
		m.CreatedAt = time.Now().UTC()
	}
	return r.db.QueryRowContext(ctx, `INSERT INTO support_chat_messages (id, room_id, sender_id, content, created_at) VALUES ($1,$2,$3,$4,$5) RETURNING id`,
		m.ID, m.RoomID, m.SenderID, m.Content, m.CreatedAt).Scan(&m.ID)
}

func (r *SQLSupportChatMessageRepository) ListBySession(ctx context.Context, roomID int64, offset, limit int) ([]*entity.SupportChatMessage, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id, room_id, sender_id, content, created_at FROM support_chat_messages WHERE room_id=$1 ORDER BY created_at LIMIT $2 OFFSET $3`, roomID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*entity.SupportChatMessage
	for rows.Next() {
		var m entity.SupportChatMessage
		if err := rows.Scan(&m.ID, &m.RoomID, &m.SenderID, &m.Content, &m.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, &m)
	}
	return out, rows.Err()
}

// SQLFraudAlertRepository is a PostgreSQL-backed FraudAlertRepository.
type SQLFraudAlertRepository struct{ db *sql.DB }

func NewSQLFraudAlertRepository(db *sql.DB) *SQLFraudAlertRepository { return &SQLFraudAlertRepository{db: db} }

func (r *SQLFraudAlertRepository) Create(ctx context.Context, a *entity.FraudAlert) error {
	if a.CreatedAt.IsZero() {
		a.CreatedAt = time.Now().UTC()
	}
	return r.db.QueryRowContext(ctx, `INSERT INTO fraud_alerts (id, room_id, alert_type, severity, description, created_at) VALUES ($1,$2,$3,$4,$5,$6) RETURNING id`,
		a.ID, a.RoomID, a.AlertType, a.Severity, nullStr(a.Description), a.CreatedAt).Scan(&a.ID)
}

// SQLOrderReferenceRepository is a PostgreSQL-backed OrderReferenceRepository.
type SQLOrderReferenceRepository struct{ db *sql.DB }

func NewSQLOrderReferenceRepository(db *sql.DB) *SQLOrderReferenceRepository {
	return &SQLOrderReferenceRepository{db: db}
}

func (r *SQLOrderReferenceRepository) Create(ctx context.Context, ref *entity.OrderReference) error {
	if ref.CreatedAt.IsZero() {
		ref.CreatedAt = time.Now().UTC()
	}
	return r.db.QueryRowContext(ctx, `INSERT INTO order_references (id, room_id, order_id, customer_id, created_at) VALUES ($1,$2,$3,$4,$5) RETURNING id`,
		ref.ID, ref.RoomID, ref.OrderID, ref.CustomerID, ref.CreatedAt).Scan(&ref.ID)
}

// SQLOrderLiveUpdateRepository is a PostgreSQL-backed OrderLiveUpdateRepository.
type SQLOrderLiveUpdateRepository struct{ db *sql.DB }

func NewSQLOrderLiveUpdateRepository(db *sql.DB) *SQLOrderLiveUpdateRepository {
	return &SQLOrderLiveUpdateRepository{db: db}
}

func (r *SQLOrderLiveUpdateRepository) Create(ctx context.Context, u *entity.OrderLiveUpdate) error {
	if u.CreatedAt.IsZero() {
		u.CreatedAt = time.Now().UTC()
	}
	return r.db.QueryRowContext(ctx, `INSERT INTO order_live_updates (id, order_id, event_type, payload, created_at) VALUES ($1,$2,$3,$4,$5) RETURNING id`,
		u.ID, u.OrderID, u.EventType, nullStr(u.Payload), u.CreatedAt).Scan(&u.ID)
}

func (r *SQLOrderLiveUpdateRepository) ListByOrder(ctx context.Context, orderID int64, offset, limit int) ([]*entity.OrderLiveUpdate, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id, order_id, event_type, payload, created_at FROM order_live_updates WHERE order_id=$1 ORDER BY created_at LIMIT $2 OFFSET $3`, orderID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*entity.OrderLiveUpdate
	for rows.Next() {
		var u entity.OrderLiveUpdate
		var payload sql.NullString
		if err := rows.Scan(&u.ID, &u.OrderID, &u.EventType, &payload, &u.CreatedAt); err != nil {
			return nil, err
		}
		u.Payload = payload.String
		out = append(out, &u)
	}
	return out, rows.Err()
}