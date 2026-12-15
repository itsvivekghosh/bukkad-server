package entity

import (
	"database/sql/driver"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/bhukkad/platform/database/gormx"
	"gorm.io/gorm"
)

type UserStatus string

const (
	UserStatusActive   UserStatus = "active"
	UserStatusInactive UserStatus = "inactive"
	UserStatusSuspended UserStatus = "suspended"
	UserStatusDeleted  UserStatus = "deleted"
)

// StringList is a text[]-backed []string with Scanner/Valuer support for
// pgx stdlib, which returns array columns as "{a,b}" strings.
type StringList []string

func (l *StringList) Scan(value interface{}) error {
	if value == nil {
		*l = StringList{}
		return nil
	}
	var str string
	switch v := value.(type) {
	case string:
		str = v
	case []byte:
		str = string(v)
	case []string:
		*l = append(StringList{}, v...)
		return nil
	default:
		return fmt.Errorf("StringList.Scan: unsupported type %T", value)
	}
	str = strings.TrimSpace(str)
	if str == "" || str == "{}" {
		*l = StringList{}
		return nil
	}
	str = strings.TrimPrefix(str, "{")
	str = strings.TrimSuffix(str, "}")
	if str == "" {
		*l = StringList{}
		return nil
	}
	parts := strings.Split(str, ",")
	out := make(StringList, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(strings.Trim(part, "\""))
		// handle simple quoted elements containing commas minimally: split already
		out = append(out, part)
	}
	*l = out
	return nil
}

func (l StringList) Value() (driver.Value, error) {
	if l == nil {
		return "{}", nil
	}
	quoted := make([]string, len(l))
	for i, v := range l {
		if strings.ContainsAny(v, ",{} \"") {
			quoted[i] = `"` + strings.ReplaceAll(strings.ReplaceAll(v, `\`, `\\`), `"`, `\"`) + `"`
		} else {
			quoted[i] = v
		}
	}
	return "{" + strings.Join(quoted, ",") + "}", nil
}

type User struct {
	gormx.BaseModel
	Email              string     `gorm:"type:varchar(255);uniqueIndex:idx_user_email_tenant;not null" json:"email"`
	PasswordHash       string     `gorm:"column:password_hash;type:varchar(255);not null" json:"-"`
	FirstName          string     `gorm:"type:varchar(100);not null" json:"first_name"`
	LastName           string     `gorm:"type:varchar(100);not null" json:"last_name"`
	Phone              *string    `gorm:"type:varchar(20);uniqueIndex:idx_user_phone_tenant" json:"phone,omitempty"`
	AvatarURL          *string    `gorm:"type:varchar(500)" json:"avatar_url,omitempty"`
	IsActive           bool       `gorm:"default:true;not null" json:"is_active"`
	IsVerified         bool       `gorm:"default:false;not null" json:"is_verified"`
	EmailVerified      bool       `gorm:"default:false;not null" json:"email_verified"`
	PhoneVerified      bool       `gorm:"default:false;not null" json:"phone_verified"`
	MFAEnabled         bool       `gorm:"default:false;not null" json:"mfa_enabled"`
	MFASecret          *string    `gorm:"type:varchar(255)" json:"-"`
	LastLoginAt        *time.Time `gorm:"column:last_login_at" json:"last_login_at,omitempty"`
	VerificationToken  *string    `gorm:"type:varchar(255);index:idx_user_verification_token" json:"-"`
	VerificationSentAt *time.Time `gorm:"column:verification_sent_at" json:"-"`
	VerifiedAt         *time.Time `gorm:"column:verified_at" json:"verified_at,omitempty"`
	PasswordResetToken *string    `gorm:"type:varchar(255);index:idx_user_password_reset_token" json:"-"`
	PasswordResetExpAt *time.Time `gorm:"column:password_reset_expires_at" json:"-"`
	TenantID           *uuid.UUID `gorm:"type:uuid;index:idx_user_tenant" json:"tenant_id,omitempty"`
	Roles              StringList   `gorm:"type:text[];default:'{}'" json:"roles"`
	Scopes             StringList   `gorm:"type:text[];default:'{}'" json:"scopes"`
	Sessions           []*Session `gorm:"foreignKey:UserID" json:"-"`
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

func (u *User) GetRoleNames() []string {
	return u.Roles
}

func (u *User) GetPermissions() []string {
	return u.Scopes
}

func (u *User) ToDTO() *UserDTO {
	return &UserDTO{
		ID:          u.ID.String(),
		Email:       u.Email,
		FirstName:   u.FirstName,
		LastName:    u.LastName,
		Phone:       u.Phone,
		AvatarURL:   u.AvatarURL,
		IsActive:    u.IsActive,
		IsVerified:  u.IsVerified,
		MFAEnabled:  u.MFAEnabled,
		Roles:       u.Roles,
		Permissions: u.Scopes,
	}
}