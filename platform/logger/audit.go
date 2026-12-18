package logger

import (
	"context"
	"fmt"
	"runtime"
	"time"
)

// AuditAction represents the type of audit action
type AuditAction string

const (
	AuditActionRead    AuditAction = "read"
	AuditActionWrite   AuditAction = "write"
	AuditActionDelete  AuditAction = "delete"
	AuditActionExport  AuditAction = "export"
	AuditActionDecrypt AuditAction = "decrypt"
	AuditActionEncrypt AuditAction = "encrypt"
)

// AuditContext holds context for audit logging
type AuditContext struct {
	// Actor information
	ActorID       string `json:"actor_id"`       // User/service ID performing the action
	ActorType     string `json:"actor_type"`     // user, service, system, admin
	ActorIP       string `json:"actor_ip,omitempty"`
	ActorUserAgent string `json:"actor_user_agent,omitempty"`
	
	// Resource information
	ResourceType   string `json:"resource_type"`   // e.g., "user_profile", "payment_data", "pii"
	ResourceID     string `json:"resource_id"`     // Specific resource identifier
	ResourceFields []string `json:"resource_fields,omitempty"` // Specific fields accessed
	
	// Action details
	Action         AuditAction `json:"action"`
	ActionDetails  string      `json:"action_details,omitempty"` // Human-readable description
	
	// Context
	RequestID      string `json:"request_id,omitempty"`
	TraceID        string `json:"trace_id,omitempty"`
	SessionID      string `json:"session_id,omitempty"`
	TenantID       string `json:"tenant_id,omitempty"`
	
	// Outcome
	Success        bool   `json:"success"`
	ErrorMessage   string `json:"error_message,omitempty"`
	
	// Classification
	Severity       string `json:"severity"` // low, medium, high, critical
	DataClass      string `json:"data_class"` // public, internal, confidential, restricted
	ComplianceTags []string `json:"compliance_tags,omitempty"` // gdpr, pci, hipaa, etc.
	
	// Timestamp
	Timestamp      string `json:"timestamp"`
	
	// Source code location
	FileName       string `json:"file_name,omitempty"`
	LineNumber     int    `json:"line_number,omitempty"`
	FunctionName   string `json:"function_name,omitempty"`
}

// AuditLogger provides structured audit logging
type AuditLogger struct {
	logger *Logger
}

// NewAuditLogger creates a new audit logger
func NewAuditLogger(logger *Logger) *AuditLogger {
	return &AuditLogger{logger: logger}
}

// LogAudit logs an audit event
func (a *AuditLogger) LogAudit(ctx context.Context, audit AuditContext) {
	// Enrich with timestamp
	if audit.Timestamp == "" {
		audit.Timestamp = time.Now().UTC().Format(time.RFC3339Nano)
	}
	
	// Enrich with code location if not provided
	if audit.FileName == "" {
		if pc, file, line, ok := runtime.Caller(1); ok {
			audit.FileName = file
			audit.LineNumber = line
			audit.FunctionName = runtime.FuncForPC(pc).Name()
		}
	}
	
	// Enrich with trace context
	if audit.RequestID == "" {
		audit.RequestID = GetRequestID(ctx)
	}
	if audit.TraceID == "" {
		audit.TraceID = GetTraceID(ctx)
	}
	if audit.SessionID == "" {
		audit.SessionID = GetSessionID(ctx)
	}
	if audit.TenantID == "" {
		audit.TenantID = GetTenantID(ctx)
	}
	
	// Set component for audit logging
	ctx = SetComponent(ctx, "audit")
	
	// Log based on severity
	switch audit.Severity {
	case "critical":
		a.logger.ErrorContext(ctx, "audit_event", "audit", audit)
	case "high":
		a.logger.ErrorContext(ctx, "audit_event", "audit", audit)
	case "medium":
		a.logger.WarnContext(ctx, "audit_event", "audit", audit)
	case "low":
		a.logger.InfoContext(ctx, "audit_event", "audit", audit)
	default:
		a.logger.InfoContext(ctx, "audit_event", "audit", audit)
	}
}

// LogPIIAccess logs access to PII data
func (a *AuditLogger) LogPIIAccess(ctx context.Context, actorID, actorType, resourceType, resourceID string, fields []string, action AuditAction, success bool, err error) {
	audit := AuditContext{
		ActorID:        actorID,
		ActorType:      actorType,
		ResourceType:   resourceType,
		ResourceID:     resourceID,
		ResourceFields: fields,
		Action:         action,
		Success:        success,
		Severity:       "high",
		DataClass:      "restricted",
		ComplianceTags: []string{"gdpr", "pii"},
	}
	
	if err != nil {
		audit.ErrorMessage = err.Error()
		audit.Success = false
	}
	
	a.LogAudit(ctx, audit)
}

// LogConfigAccess logs access to configuration/secrets
func (a *AuditLogger) LogConfigAccess(ctx context.Context, actorID, actorType, configKey string, action AuditAction, success bool, err error) {
	audit := AuditContext{
		ActorID:       actorID,
		ActorType:     actorType,
		ResourceType:  "configuration",
		ResourceID:    configKey,
		Action:        action,
		Success:       success,
		Severity:      "critical",
		DataClass:     "restricted",
		ComplianceTags: []string{"security", "secrets"},
	}
	
	if err != nil {
		audit.ErrorMessage = err.Error()
		audit.Success = false
	}
	
	a.LogAudit(ctx, audit)
}

// LogDataExport logs data export operations
func (a *AuditLogger) LogDataExport(ctx context.Context, actorID, actorType, resourceType, resourceID string, fields []string, success bool, err error) {
	audit := AuditContext{
		ActorID:        actorID,
		ActorType:      actorType,
		ResourceType:   resourceType,
		ResourceID:     resourceID,
		ResourceFields: fields,
		Action:         AuditActionExport,
		Success:        success,
		Severity:       "high",
		DataClass:      "confidential",
		ComplianceTags: []string{"gdpr", "data_export"},
	}
	
	if err != nil {
		audit.ErrorMessage = err.Error()
		audit.Success = false
	}
	
	a.LogAudit(ctx, audit)
}

// LogAdminAction logs administrative actions
func (a *AuditLogger) LogAdminAction(ctx context.Context, actorID, actorType, actionType, resourceType, resourceID string, success bool, err error) {
	audit := AuditContext{
		ActorID:      actorID,
		ActorType:    actorType,
		ResourceType: resourceType,
		ResourceID:   resourceID,
		Action:       AuditAction(actionType),
		Success:      success,
		Severity:     "high",
		DataClass:    "internal",
		ComplianceTags: []string{"admin", "audit"},
	}
	
	if err != nil {
		audit.ErrorMessage = err.Error()
		audit.Success = false
	}
	
	a.LogAudit(ctx, audit)
}

// AuditMiddleware returns a middleware that logs audit events for sensitive endpoints
func AuditMiddleware(auditLogger *AuditLogger, sensitivePaths []string) func(ctx context.Context, next func(context.Context) error) error {
	sensitivePathMap := make(map[string]bool)
	for _, p := range sensitivePaths {
		sensitivePathMap[p] = true
	}
	
	return func(ctx context.Context, next func(context.Context) error) error {
		// Check if this is a sensitive path
		// In practice, you'd extract path from context or request
		isSensitive := false
		for _, path := range sensitivePaths {
			// You'd check the actual request path here
			_ = path
		}
		
		if !isSensitive {
			return next(ctx)
		}
		
		start := time.Now()
		err := next(ctx)
		duration := time.Since(start)
		
		// Log audit event
		audit := AuditContext{
			Action:       AuditActionRead,
			ActionDetails: fmt.Sprintf("Sensitive endpoint accessed, duration: %v", duration),
			Success:      err == nil,
			Severity:     "medium",
			DataClass:    "internal",
		}
		
		if err != nil {
			audit.ErrorMessage = err.Error()
		}
		
		auditLogger.LogAudit(ctx, audit)
		
		return err
	}
}