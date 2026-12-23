package entity

import (
	"time"

	"gorm.io/gorm"
)

// BigIntBaseModel embeds common fields for all entities using bigint ID
type BigIntBaseModel struct {
	ID        int64          `gorm:"primaryKey;autoIncrement" json:"id"`
	CreatedAt time.Time      `gorm:"autoCreateTime;not null;index" json:"created_at"`
	UpdatedAt time.Time      `gorm:"autoUpdateTime;not null" json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
	Version   int            `gorm:"default:0" json:"version"` // Optimistic locking
}
