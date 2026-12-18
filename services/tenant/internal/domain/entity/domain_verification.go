package entity

import (
	"time"

	"github.com/google/uuid"
	"github.com/bhukkad/platform/database/gormx"
	"gorm.io/gorm"
)

type VerificationMethod string

const (
	VerificationMethodDNSTXT  VerificationMethod = "dns_txt"
	VerificationMethodDNSCNAME VerificationMethod = "dns_cname"
	VerificationMethodHTTP    VerificationMethod = "http"
)

type VerificationStatus string

const (
	VerificationStatusPending  VerificationStatus = "pending"
	VerificationStatusVerified VerificationStatus = "verified"
	VerificationStatusFailed   VerificationStatus = "failed"
	VerificationStatusExpired  VerificationStatus = "expired"
)

type DomainVerification struct {
	gormx.BaseModel
	Domain               string             `gorm:"type:varchar(255);uniqueIndex:idx_domain_verification_domain;not null" json:"domain"`
	TenantID             *uuid.UUID         `gorm:"type:uuid;index:idx_domain_verification_tenant" json:"tenant_id,omitempty"`
	Status               VerificationStatus `gorm:"type:varchar(20);default:'pending';not null;index:idx_domain_verification_status" json:"status"`
	VerificationMethod   VerificationMethod `gorm:"type:varchar(20);not null" json:"verification_method"`
	VerificationToken    string             `gorm:"type:varchar(64);not null;uniqueIndex:idx_domain_verification_token" json:"verification_token"`
	VerifiedAt           *time.Time         `json:"verified_at,omitempty"`
	ExpiresAt            time.Time          `gorm:"not null" json:"expires_at"`
	Tenant               *Tenant            `gorm:"foreignKey:TenantID" json:"-"`
}

// TableName specifies the table name
func (DomainVerification) TableName() string {
	return "domain_verifications"
}

// BeforeCreate hook
func (d *DomainVerification) BeforeCreate(tx *gorm.DB) error {
	if d.ID == uuid.Nil {
		d.ID = uuid.New()
	}
	if d.VerificationToken == "" {
		d.VerificationToken = uuid.New().String()
	}
	if d.ExpiresAt.IsZero() {
		d.ExpiresAt = time.Now().Add(24 * time.Hour)
	}
	if d.Status == "" {
		d.Status = VerificationStatusPending
	}
	return nil
}