package entity

import (
	"time"

	"github.com/google/uuid"
	"github.com/bhukkad/platform/database/gormx"
	"gorm.io/gorm"
)

type TenantStatus string

const (
	TenantStatusPending   TenantStatus = "pending"
	TenantStatusActive    TenantStatus = "active"
	TenantStatusSuspended TenantStatus = "suspended"
	TenantStatusDeleted   TenantStatus = "deleted"
)

type Tenant struct {
	gormx.BaseModel
	Name            string         `gorm:"type:varchar(255);not null;index:idx_tenant_name" json:"name"`
	Slug            string         `gorm:"type:varchar(100);uniqueIndex:idx_tenant_slug;not null" json:"slug"`
	Domain          *string        `gorm:"type:varchar(255);uniqueIndex:idx_tenant_domain" json:"domain,omitempty"`
	LogoURL         *string        `gorm:"type:varchar(500)" json:"logo_url,omitempty"`
	Status          TenantStatus   `gorm:"type:varchar(20);default:'pending';not null;index:idx_tenant_status" json:"status"`
	Settings        map[string]string `gorm:"type:jsonb;default:'{}'" json:"settings"`
	FeatureFlags    map[string]string `gorm:"type:jsonb;default:'{}'" json:"feature_flags"`
	BillingEmail    *string        `gorm:"type:varchar(255)" json:"billing_email,omitempty"`
	TrialEndsAt     *time.Time     `gorm:"column:trial_ends_at" json:"trial_ends_at,omitempty"`
	SubscriptionID  *string        `gorm:"type:varchar(100)" json:"subscription_id,omitempty"`
	OwnerID         uuid.UUID      `gorm:"type:uuid;not null;index:idx_tenant_owner" json:"owner_id"`
	Users           []*User        `gorm:"foreignKey:TenantID" json:"-"`
}

// TableName specifies the table name
func (Tenant) TableName() string {
	return "tenants"
}

// BeforeCreate hook
func (t *Tenant) BeforeCreate(tx *gorm.DB) error {
	if t.ID == uuid.Nil {
		t.ID = uuid.New()
	}
	return nil
}

func (t *Tenant) ToDTO() *TenantDTO {
	return &TenantDTO{
		ID:           t.ID.String(),
		Name:         t.Name,
		Slug:         t.Slug,
		Domain:       t.Domain,
		LogoURL:      t.LogoURL,
		Status:       string(t.Status),
		Settings:     t.Settings,
		FeatureFlags: t.FeatureFlags,
	}
}