package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/bhukkad/auth/internal/domain/entity"
)

type UserRepository interface {
	Create(ctx context.Context, user *entity.User) error
	GetByID(ctx context.Context, id uuid.UUID) (*entity.User, error)
	GetByEmail(ctx context.Context, email string) (*entity.User, error)
	GetByPhone(ctx context.Context, phone string) (*entity.User, error)
	GetByVerificationToken(ctx context.Context, token string) (*entity.User, error)
	GetByPasswordResetToken(ctx context.Context, token string) (*entity.User, error)
	Update(ctx context.Context, user *entity.User) error
	Delete(ctx context.Context, id uuid.UUID) error
	FindByTenant(ctx context.Context, tenantID uuid.UUID, limit, offset int) ([]*entity.User, error)
	ExistsByEmail(ctx context.Context, email string, excludeID *uuid.UUID) (bool, error)
	ExistsByPhone(ctx context.Context, phone string) (bool, error)
	UpdateLastLogin(ctx context.Context, userID uuid.UUID) error
	FindWithRoles(ctx context.Context, id uuid.UUID) (*entity.User, error)
	AssignRole(ctx context.Context, userID uuid.UUID, role string) error
	RemoveRole(ctx context.Context, userID uuid.UUID, role string) error
}

type SessionRepository interface {
	Create(ctx context.Context, session *entity.Session) error
	GetByID(ctx context.Context, id uuid.UUID) (*entity.Session, error)
	GetByAccessToken(ctx context.Context, token string) (*entity.Session, error)
	GetByRefreshToken(ctx context.Context, token string) (*entity.Session, error)
	Update(ctx context.Context, session *entity.Session) error
	Delete(ctx context.Context, id uuid.UUID) error
	Revoke(ctx context.Context, token string) error
	RevokeAllUserSessions(ctx context.Context, userID uuid.UUID) error
	RevokeAllTenantSessions(ctx context.Context, tenantID uuid.UUID) error
	ListUserSessions(ctx context.Context, userID uuid.UUID) ([]*entity.Session, error)
	ListByUserID(ctx context.Context, userID uuid.UUID, limit, offset int) ([]*entity.Session, error)
	RevokeSession(ctx context.Context, sessionID string) error
}

type MFARepository interface {
	Create(ctx context.Context, device *entity.MFADevice) error
	GetByID(ctx context.Context, id uuid.UUID) (*entity.MFADevice, error)
	GetByUserID(ctx context.Context, userID uuid.UUID) ([]*entity.MFADevice, error)
	Update(ctx context.Context, device *entity.MFADevice) error
	Delete(ctx context.Context, id uuid.UUID) error
	DeleteByUserID(ctx context.Context, userID uuid.UUID) error
}