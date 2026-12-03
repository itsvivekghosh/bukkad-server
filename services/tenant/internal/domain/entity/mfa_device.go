package entity

import (
	"time"

	"github.com/google/uuid"
	"github.com/bhukkad/platform/database/gormx"
	"gorm.io/gorm"
)

type MFADevice struct {
	gormx.BaseModel
	UserID       uuid.UUID `gorm:"type:uuid;not null;index" json:"user_id"`
	TenantID     uuid.UUID `gorm:"type:uuid;not null;index" json:"tenant_id"`
	Name         string    `gorm:"type:varchar(100)" json:"name"`
	Secret       string    `gorm:"type:varchar(255);not null" json:"-"`
	BackupCodes  []string  `gorm:"type:text[]" json:"backup_codes,omitempty"`
	LastUsedAt   *time.Time `gorm:"column:last_used_at" json:"last_used_at,omitempty"`
	User         *User     `gorm:"foreignKey:UserID" json:"-"`
}

// TableName specifies the table name
func (MFADevice) TableName() string {
	return "mfa_devices"
}

// BeforeCreate hook
func (m *MFADevice) BeforeCreate(tx *gorm.DB) error {
	if m.ID == uuid.Nil {
		m.ID = uuid.New()
	}
	return nil
}