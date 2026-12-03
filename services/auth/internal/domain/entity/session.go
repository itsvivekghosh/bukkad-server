package entity

import (
	"time"

	"github.com/google/uuid"
	"github.com/bhukkad/platform/database/gormx"
	"gorm.io/gorm"
)

type Session struct {
	gormx.BaseModel
	UserID         uuid.UUID  `gorm:"type:uuid;not null;index" json:"user_id"`
	TenantID       uuid.UUID  `gorm:"type:uuid;not null;index" json:"tenant_id"`
	AccessToken    string     `gorm:"column:access_token;type:varchar(512);uniqueIndex;not null" json:"-"`
	RefreshToken   string     `gorm:"column:refresh_token;type:varchar(512);uniqueIndex;not null" json:"-"`
	ExpiresAt      time.Time  `gorm:"not null;index" json:"expires_at"`
	UserAgent      string     `gorm:"type:text" json:"user_agent"`
	IPAddress      string     `gorm:"type:varchar(45)" json:"ip_address"`
	RevokedAt      *time.Time `gorm:"column:revoked_at" json:"revoked_at,omitempty"`
	User           *User      `gorm:"foreignKey:UserID" json:"-"`
}

// TableName specifies the table name
func (Session) TableName() string {
	return "sessions"
}

// BeforeCreate hook
func (s *Session) BeforeCreate(tx *gorm.DB) error {
	if s.ID == uuid.Nil {
		s.ID = uuid.New()
	}
	return nil
}