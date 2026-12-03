package entity

import (
	"time"

	"gorm.io/gorm"
)

// User represents a user entity.
type User struct {
	ID           uint64         `gorm:"primaryKey" json:"id"`
	Email        string         `gorm:"uniqueIndex;size:255;not null" json:"email"`
	Phone        string         `gorm:"uniqueIndex;size:20" json:"phone,omitempty"`
	PasswordHash string         `gorm:"size:255;not null" json:"-"`
	FirstName    string         `gorm:"size:100" json:"first_name"`
	LastName     string         `gorm:"size:100" json:"last_name"`
	AvatarURL    string         `gorm:"size:500" json:"avatar_url,omitempty"`
	DateOfBirth  *time.Time     `json:"date_of_birth,omitempty"`
	Gender       string         `gorm:"size:20" json:"gender,omitempty"`
	IsActive     bool           `gorm:"default:true" json:"is_active"`
	IsVerified   bool           `gorm:"default:false" json:"is_verified"`
	LastLoginAt  *time.Time     `json:"last_login_at,omitempty"`
	CreatedAt    time.Time      `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt    time.Time      `gorm:"autoUpdateTime" json:"updated_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"-"`
}

// TableName returns the table name for User.
func (User) TableName() string {
	return "users"
}

// UserProfile represents a user profile entity.
type UserProfile struct {
	UserID      uint64     `gorm:"primaryKey" json:"user_id"`
	Bio         string     `gorm:"size:1000" json:"bio,omitempty"`
	Address     string     `gorm:"size:500" json:"address,omitempty"`
	City        string     `gorm:"size:100" json:"city,omitempty"`
	State       string     `gorm:"size:100" json:"state,omitempty"`
	Country     string     `gorm:"size:100" json:"country,omitempty"`
	PostalCode  string     `gorm:"size:20" json:"postal_code,omitempty"`
	Latitude    float64    `json:"latitude,omitempty"`
	Longitude   float64    `json:"longitude,omitempty"`
	Preferences string     `gorm:"type:jsonb" json:"preferences,omitempty"`
	CreatedAt   time.Time  `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt   time.Time  `gorm:"autoUpdateTime" json:"updated_at"`
}

// TableName returns the table name for UserProfile.
func (UserProfile) TableName() string {
	return "user_profiles"
}

// UserAddress represents a user address entity.
type UserAddress struct {
	ID           uint64    `gorm:"primaryKey" json:"id"`
	UserID       uint64    `gorm:"index;not null" json:"user_id"`
	Type         string    `gorm:"size:20;not null" json:"type"` // home, work, other
	Label        string    `gorm:"size:50" json:"label,omitempty"`
	AddressLine1 string    `gorm:"size:255;not null" json:"address_line1"`
	AddressLine2 string    `gorm:"size:255" json:"address_line2,omitempty"`
	City         string    `gorm:"size:100;not null" json:"city"`
	State        string    `gorm:"size:100;not null" json:"state"`
	Country      string    `gorm:"size:100;not null" json:"country"`
	PostalCode   string    `gorm:"size:20;not null" json:"postal_code"`
	Latitude     float64   `json:"latitude,omitempty"`
	Longitude    float64   `json:"longitude,omitempty"`
	IsDefault    bool      `gorm:"default:false" json:"is_default"`
	CreatedAt    time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt    time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

// TableName returns the table name for UserAddress.
func (UserAddress) TableName() string {
	return "user_addresses"
}