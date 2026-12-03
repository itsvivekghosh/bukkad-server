package entity

import (
	"time"

	"github.com/google/uuid"
	"github.com/bhukkad/platform/database/gormx"
	"gorm.io/gorm"
)

type FeatureFlagValueType string

const (
	FeatureFlagTypeBoolean FeatureFlagValueType = "boolean"
	FeatureFlagTypeString  FeatureFlagValueType = "string"
	FeatureFlagTypeJSON    FeatureFlagValueType = "json"
)

type FeatureFlag struct {
	gormx.BaseModel
	TenantID       uuid.UUID          `gorm:"type:uuid;not null;index:idx_feature_flag_tenant" json:"tenant_id"`
	Key            string             `gorm:"type:varchar(100);not null;uniqueIndex:idx_feature_flag_tenant_key" json:"key"`
	Name           string             `gorm:"type:varchar(100);not null" json:"name"`
	Description    string             `gorm:"type:text" json:"description"`
	DefaultValue   string             `gorm:"type:text;not null" json:"default_value"`
	ValueType      FeatureFlagValueType `gorm:"type:varchar(20);default:'boolean';not null" json:"value_type"`
	Overridden     bool               `gorm:"default:false;not null" json:"overridden"`
	Value          string             `gorm:"type:text" json:"value,omitempty"`
	TargetingRules map[string]string  `gorm:"type:jsonb;default:'{}'" json:"targeting_rules"`
	Tenant         *Tenant            `gorm:"foreignKey:TenantID" json:"-"`
}

// TableName specifies the table name
func (FeatureFlag) TableName() string {
	return "feature_flags"
}

// BeforeCreate hook
func (f *FeatureFlag) BeforeCreate(tx *gorm.DB) error {
	if f.ID == uuid.Nil {
		f.ID = uuid.New()
	}
	return nil
}

type UsageMetric struct {
	gormx.BaseModel
	TenantID uuid.UUID `gorm:"type:uuid;not null;index:idx_usage_metric_tenant" json:"tenant_id"`
	Metric   string    `gorm:"type:varchar(100);not null;index:idx_usage_metric_metric" json:"metric"`
	Window   time.Duration `gorm:"not null" json:"window"`
	Count    int64     `gorm:"not null;default:0" json:"count"`
	Tenant   *Tenant   `gorm:"foreignKey:TenantID" json:"-"`
}

// TableName specifies the table name
func (UsageMetric) TableName() string {
	return "usage_metrics"
}

// BeforeCreate hook
func (u *UsageMetric) BeforeCreate(tx *gorm.DB) error {
	if u.ID == uuid.Nil {
		u.ID = uuid.New()
	}
	return nil
}