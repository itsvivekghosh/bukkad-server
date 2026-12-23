package session

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/bhukkad/platform/auth"
	"github.com/bhukkad/platform/database/gormx/plugin"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

var (
	ErrSessionNotFound = errors.New("session not found")
	ErrSessionExpired  = errors.New("session expired")
	ErrInvalidToken    = errors.New("invalid session token")
)

type Session struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	UserID    uuid.UUID `gorm:"type:uuid;not null;index"`
	TenantID  uuid.UUID `gorm:"type:uuid;not null;index"`
	Token     string    `gorm:"type:varchar(512);uniqueIndex;not null"`
	RefreshToken string `gorm:"type:varchar(512);uniqueIndex;not null"`
	UserAgent string    `gorm:"type:varchar(512)"`
	IPAddress string    `gorm:"type:varchar(45)"`
	ExpiresAt time.Time `gorm:"not null;index"`
	RevokedAt *time.Time
	CreatedAt time.Time `gorm:"autoCreateTime"`
	UpdatedAt time.Time `gorm:"autoUpdateTime"`
}

func (Session) TableName() string {
	return "sessions"
}

type SessionManager interface {
	CreateSession(ctx context.Context, userID, tenantID uuid.UUID, userAgent, ipAddress string) (*Session, error)
	ValidateSession(ctx context.Context, token string, ipAddress string, userAgent string) (*Session, error)
	RefreshSession(ctx context.Context, refreshToken string) (*Session, error)
	RevokeSession(ctx context.Context, token string) error
	RevokeAllUserSessions(ctx context.Context, userID uuid.UUID) error
	RevokeAllTenantSessions(ctx context.Context, tenantID uuid.UUID) error
	ListSessions(ctx context.Context, userID uuid.UUID) ([]*Session, error)
	GetSession(ctx context.Context, token string) (*Session, error)
}

type sessionManager struct {
	db         *gorm.DB
	denylist   *auth.TokenDenylist
	tokenTTL   time.Duration
	refreshTTL time.Duration
}

func NewSessionManager(db *gorm.DB, redisClient *redis.Client, tokenTTL, refreshTTL time.Duration) SessionManager {
	sm := &sessionManager{
		db:         db,
		denylist:   auth.NewTokenDenylist(redisClient),
		tokenTTL:   tokenTTL,
		refreshTTL: refreshTTL,
	}
	go sm.cleanup()
	return sm
}

func (sm *sessionManager) CreateSession(ctx context.Context, userID, tenantID uuid.UUID, userAgent, ipAddress string) (*Session, error) {
	token, err := generateToken()
	if err != nil {
		return nil, err
	}

	refreshToken, err := generateToken()
	if err != nil {
		return nil, err
	}

	session := &Session{
		UserID:       userID,
		TenantID:     tenantID,
		Token:        token,
		RefreshToken: refreshToken,
		UserAgent:    userAgent,
		IPAddress:    ipAddress,
		ExpiresAt:    time.Now().Add(sm.tokenTTL),
	}

	ctx = plugin.WithTenantID(ctx, tenantID)
	if err := sm.db.WithContext(ctx).Create(session).Error; err != nil {
		return nil, err
	}

	return session, nil
}

func (sm *sessionManager) ValidateSession(ctx context.Context, token string, ipAddress string, userAgent string) (*Session, error) {
	denied, err := sm.denylist.IsDenied(ctx, token)
	if err != nil {
		return nil, ErrInvalidToken
	}
	if denied {
		return nil, ErrInvalidToken
	}

	ctx = plugin.WithTenantID(ctx, uuid.Nil)
	var session Session
	err = sm.db.WithContext(ctx).Where("token = ?", token).First(&session).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrSessionNotFound
		}
		return nil, err
	}

	if session.RevokedAt != nil {
		return nil, ErrInvalidToken
	}

	if time.Now().After(session.ExpiresAt) {
		return nil, ErrSessionExpired
	}

	// Session hijacking protection: verify IP address and User-Agent match
	if session.IPAddress != "" && session.IPAddress != ipAddress {
		return nil, ErrInvalidToken
	}
	if session.UserAgent != "" && session.UserAgent != userAgent {
		return nil, ErrInvalidToken
	}

	return &session, nil
}

func (sm *sessionManager) RefreshSession(ctx context.Context, refreshToken string) (*Session, error) {
	var session Session
	err := sm.db.WithContext(ctx).Where("refresh_token = ?", refreshToken).First(&session).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrInvalidToken
		}
		return nil, err
	}

	if session.RevokedAt != nil {
		return nil, ErrInvalidToken
	}

	if time.Now().After(session.ExpiresAt.Add(sm.refreshTTL)) {
		return nil, ErrSessionExpired
	}

	// Generate new tokens
	token, err := generateToken()
	if err != nil {
		return nil, err
	}

	newRefreshToken, err := generateToken()
	if err != nil {
		return nil, err
	}

	session.Token = token
	session.RefreshToken = newRefreshToken
	session.ExpiresAt = time.Now().Add(sm.tokenTTL)

	err = sm.db.WithContext(ctx).Save(&session).Error
	if err != nil {
		return nil, err
	}

	return &session, nil
}

func (sm *sessionManager) RevokeSession(ctx context.Context, token string) error {
	if err := sm.denylist.Add(ctx, token, time.Now().Add(24*time.Hour)); err != nil {
		return err
	}

	return sm.db.WithContext(ctx).Model(&Session{}).
		Where("token = ?", token).
		Update("revoked_at", time.Now()).Error
}

func (sm *sessionManager) RevokeAllUserSessions(ctx context.Context, userID uuid.UUID) error {
	var sessions []Session
	err := sm.db.WithContext(ctx).Where("user_id = ? AND revoked_at IS NULL", userID).Find(&sessions).Error
	if err != nil {
		return err
	}

	expiry := time.Now().Add(24 * time.Hour)
	for _, session := range sessions {
		if err := sm.denylist.Add(ctx, session.Token, expiry); err != nil {
			return err
		}
	}

	return sm.db.WithContext(ctx).Model(&Session{}).
		Where("user_id = ? AND revoked_at IS NULL", userID).
		Update("revoked_at", time.Now()).Error
}

func (sm *sessionManager) RevokeAllTenantSessions(ctx context.Context, tenantID uuid.UUID) error {
	var sessions []Session
	err := sm.db.WithContext(ctx).Where("tenant_id = ? AND revoked_at IS NULL", tenantID).Find(&sessions).Error
	if err != nil {
		return err
	}

	expiry := time.Now().Add(24 * time.Hour)
	for _, session := range sessions {
		if err := sm.denylist.Add(ctx, session.Token, expiry); err != nil {
			return err
		}
	}

	return sm.db.WithContext(ctx).Model(&Session{}).
		Where("tenant_id = ? AND revoked_at IS NULL", tenantID).
		Update("revoked_at", time.Now()).Error
}

func (sm *sessionManager) ListSessions(ctx context.Context, userID uuid.UUID) ([]*Session, error) {
	var sessions []*Session
	err := sm.db.WithContext(ctx).Where("user_id = ? AND revoked_at IS NULL AND expires_at > ?", userID, time.Now()).
		Order("created_at DESC").Find(&sessions).Error
	return sessions, err
}

func (sm *sessionManager) GetSession(ctx context.Context, token string) (*Session, error) {
	var session Session
	err := sm.db.WithContext(ctx).Where("token = ?", token).First(&session).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrSessionNotFound
		}
		return nil, err
	}
	return &session, nil
}

func (sm *sessionManager) cleanup() {
	ticker := time.NewTicker(1 * time.Hour)
	defer ticker.Stop()

	for range ticker.C {
		// Clean up expired sessions from database
		sm.db.Where("expires_at < ?", time.Now().Add(-sm.refreshTTL)).Delete(&Session{})
	}
}

func generateToken() (string, error) {
	bytes := make([]byte, 32)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return base64.URLEncoding.EncodeToString(bytes), nil
}