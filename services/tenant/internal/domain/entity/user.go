package entity

import (
	"time"

	"github.com/google/uuid"
	"github.com/bhukkad/platform/database/gormx"
	"gorm.io/gorm"
)

type User struct {
	gormx.BaseModel
	Email           string         `gorm:"type:varchar(255);uniqueIndex:idx_user_email_tenant;not null" json:"email"`
	PasswordHash    string         `gorm:"column:password_hash;type:varchar(255);not null" json:"-"`
	FirstName       string         `gorm:"type:varchar(100);not null" json:"first_name"`
	LastName        string         `gorm:"type:varchar(100);not null" json:"last_name"`
	Phone           *string        `gorm:"type:varchar(20);uniqueIndex:idx_user_phone_tenant" json:"phone,omitempty"`
	AvatarURL       *string        `gorm:"type:varchar(500)" json:"avatar_url,omitempty"`
	IsActive        bool           `gorm:"default:true;not null" json:"is_active"`
	IsVerified      bool           `gorm:"default:false;not null" json:"is_verified"`
	EmailVerified   bool           `gorm:"default:false;not null" json:"email_verified"`
	PhoneVerified   bool           `gorm:"default:false;not null" json:"phone_verified"`
	MFAEnabled      bool           `gorm:"default:false;not null" json:"mfa_enabled"`
	MFASecret       *string        `gorm:"type:varchar(255)" json:"-"`
	LastLoginAt     *time.Time     `gorm:"column:last_login_at" json:"last_login_at,omitempty"`
	TenantID        uuid.UUID      `gorm:"type:uuid;not null;index:idx_user_tenant" json:"tenant_id"`
	Roles           []string       `gorm:"type:text[];default:'{}'" json:"roles"`
	Scopes          []string       `gorm:"type:text[];default:'{}'" json:"scopes"`
	Sessions        []*Session     `gorm:"foreignKey:UserID" json:"-"`
	MFADevices      []*MFADevice   `gorm:"foreignKey:UserID" json:"-"`
}

// TableName specifies the table name
func (User) TableName() string {
	return "users"
}

// BeforeCreate hook
func (u *User) BeforeCreate(tx *gorm.DB) error {
	if u.ID == uuid.Nil {
		u.ID = uuid.New()
	}
	return nil
}