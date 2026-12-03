package plugin

import (
	"context"
	"errors"
	"os"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var (
	ErrTenantIDImmutable = errors.New("tenant_id is immutable")
	ErrNoTenantContext   = errors.New("tenant context required")
)

type tenantContextKey string

const TenantContextKey tenantContextKey = "app.current_tenant"

type TenantPlugin struct {
	// Tables that don't require tenant isolation (platform tables)
	ExemptTables map[string]bool
}

func NewTenantPlugin(exemptTables ...string) *TenantPlugin {
	exempt := make(map[string]bool)
	for _, t := range exemptTables {
		exempt[t] = true
	}
	return &TenantPlugin{ExemptTables: exempt}
}

func (p *TenantPlugin) Name() string {
	return "tenant"
}

func (p *TenantPlugin) Initialize(db *gorm.DB) error {
	db.Callback().Query().Before("gorm:query").Register("tenant:before_query", p.addTenantFilter)
	db.Callback().Row().Before("gorm:row").Register("tenant:before_row", p.addTenantFilter)
	db.Callback().Raw().Before("gorm:raw").Register("tenant:before_raw", p.addTenantFilter)
	db.Callback().Create().Before("gorm:create").Register("tenant:before_create", p.setTenantOnCreate)
	db.Callback().Update().Before("gorm:update").Register("tenant:before_update", p.preventTenantChange)
	db.Callback().Delete().Before("gorm:delete").Register("tenant:before_delete", p.addTenantFilter)
	return nil
}

func (p *TenantPlugin) addTenantFilter(db *gorm.DB) {
	// Skip for exempt tables (platform tables like tenants, roles, permissions)
	if p.ExemptTables[db.Statement.Table] {
		return
	}

	tenantID := GetTenantID(db.Statement.Context)
	if tenantID == uuid.Nil {
		// In development, allow; in production, enforce
		if isProduction() {
			db.Statement.AddError(ErrNoTenantContext)
		}
		return
	}

	// Add tenant filter using simple WHERE clause
	db.Statement.AddClause(clause.Where{Exprs: []clause.Expression{
		clause.Eq{Column: clause.Column{Name: "tenant_id"}, Value: tenantID},
	}})
}

func (p *TenantPlugin) setTenantOnCreate(db *gorm.DB) {
	tenantID := GetTenantID(db.Statement.Context)
	if tenantID == uuid.Nil {
		return // Will fail at DB level if NOT NULL
	}

	if field := db.Statement.Schema.LookUpField("TenantID"); field != nil {
		// Only set if zero value
		if val, _ := field.ValueOf(db.Statement.Context, db.Statement.ReflectValue); isZero(val) {
			_ = field.Set(db.Statement.Context, db.Statement.ReflectValue, tenantID)
		}
	}
}

func (p *TenantPlugin) preventTenantChange(db *gorm.DB) {
	p.addTenantFilter(db)

	if db.Statement.Changed("TenantID") {
		db.Statement.AddError(ErrTenantIDImmutable)
	}
}

// Context helpers
func GetTenantID(ctx context.Context) uuid.UUID {
	if ctx == nil {
		return uuid.Nil
	}
	if val := ctx.Value(TenantContextKey); val != nil {
		if tid, ok := val.(uuid.UUID); ok {
			return tid
		}
	}
	return uuid.Nil
}

func WithTenantID(ctx context.Context, tenantID uuid.UUID) context.Context {
	return context.WithValue(ctx, TenantContextKey, tenantID)
}

func WithPlatformAdmin(ctx context.Context) context.Context {
	return context.WithValue(ctx, "app.is_platform_admin", true)
}

func isProduction() bool {
	return os.Getenv("ENV") == "production"
}

func isZero(v interface{}) bool {
	if v == nil {
		return true
	}
	switch val := v.(type) {
	case uuid.UUID:
		return val == uuid.Nil
	case string:
		return val == ""
	case int64:
		return val == 0
	}
	return false
}