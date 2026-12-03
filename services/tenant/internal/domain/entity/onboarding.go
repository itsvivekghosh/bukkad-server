package entity

import (
	"time"

	"github.com/google/uuid"
	"github.com/bhukkad/platform/database/gormx"
	"gorm.io/gorm"
)

type OnboardingStepNumber int

const (
	StepCompanyInfo   OnboardingStepNumber = 1
	StepDomain        OnboardingStepNumber = 2
	StepPlan          OnboardingStepNumber = 3
	StepFeatures      OnboardingStepNumber = 4
	StepComplete      OnboardingStepNumber = 5
)

type OnboardingSession struct {
	gormx.BaseModel
	SessionID   string             `gorm:"type:varchar(36);uniqueIndex:idx_onboarding_session_id" json:"session_id"`
	TenantID    uuid.UUID          `gorm:"type:uuid;not null;index:idx_onboarding_tenant" json:"tenant_id"`
	CurrentStep OnboardingStepNumber `gorm:"default:1;not null" json:"current_step"`
	TotalSteps  OnboardingStepNumber `gorm:"default:5;not null" json:"total_steps"`
	Steps       []*OnboardingStep  `gorm:"foreignKey:SessionID;references:SessionID" json:"steps"`
	StartedAt   time.Time          `gorm:"not null;default:now()" json:"started_at"`
	CompletedAt *time.Time         `json:"completed_at,omitempty"`
}

// TableName specifies the table name
func (OnboardingSession) TableName() string {
	return "onboarding_sessions"
}

// BeforeCreate hook
func (o *OnboardingSession) BeforeCreate(tx *gorm.DB) error {
	if o.ID == uuid.Nil {
		o.ID = uuid.New()
	}
	if o.SessionID == "" {
		o.SessionID = uuid.New().String()
	}
	return nil
}

type OnboardingStep struct {
	gormx.BaseModel
	SessionID     string             `gorm:"type:varchar(36);not null;index:idx_onboarding_step_session" json:"session_id"`
	StepNumber    OnboardingStepNumber `gorm:"not null;uniqueIndex:idx_onboarding_step_session_step" json:"step_number"`
	Name          string             `gorm:"type:varchar(50);not null" json:"name"`
	Description   string             `gorm:"type:text" json:"description"`
	Required      bool               `gorm:"default:true;not null" json:"required"`
	Completed     bool               `gorm:"default:false;not null" json:"completed"`
	Data          map[string]string  `gorm:"type:jsonb;default:'{}'" json:"data"`
	Session       *OnboardingSession `gorm:"foreignKey:SessionID;references:SessionID" json:"-"`
}

// TableName specifies the table name
func (OnboardingStep) TableName() string {
	return "onboarding_steps"
}

// BeforeCreate hook
func (s *OnboardingStep) BeforeCreate(tx *gorm.DB) error {
	if s.ID == uuid.Nil {
		s.ID = uuid.New()
	}
	return nil
}