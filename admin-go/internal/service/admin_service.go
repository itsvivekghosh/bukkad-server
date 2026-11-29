package service

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/bhukkad/admin-go/internal/model"
	"github.com/bhukkad/admin-go/internal/repository"
	"github.com/bhukkad/platform-go/v2/kafka"
	"github.com/bhukkad/platform-go/v2/observability/logging"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type AdminService struct {
	adminRepo            *repository.AdminRepository
	auditRepo            *repository.AuditRepository
	configRepo           *repository.ConfigRepository
	featureFlagRepo      *repository.FeatureFlagRepository
	moderationRepo       *repository.ModerationRepository
	analyticsRepo        *repository.AnalyticsRepository
	dlqRepo              *repository.DLQRepository
	gdprRepo             *repository.GDPRRepository
	experimentRepo       *repository.ExperimentRepository
	tenantMeteringRepo   *repository.TenantMeteringRepository
	migrationCallbackRepo *repository.MigrationCallbackRepository
	kafkaProducer        *kafka.Producer
	logger               *logging.Logger
	configCache          map[string]*model.SystemConfig
	configCacheMu        sync.RWMutex
}

func NewAdminService(
	adminRepo *repository.AdminRepository,
	auditRepo *repository.AuditRepository,
	configRepo *repository.ConfigRepository,
	featureFlagRepo *repository.FeatureFlagRepository,
	moderationRepo *repository.ModerationRepository,
	analyticsRepo *repository.AnalyticsRepository,
	dlqRepo *repository.DLQRepository,
	gdprRepo *repository.GDPRRepository,
	experimentRepo *repository.ExperimentRepository,
	tenantMeteringRepo *repository.TenantMeteringRepository,
	migrationCallbackRepo *repository.MigrationCallbackRepository,
	kafkaProducer *kafka.Producer,
	logger *logging.Logger,
) *AdminService {
	return &AdminService{
		adminRepo:             adminRepo,
		auditRepo:             auditRepo,
		configRepo:            configRepo,
		featureFlagRepo:       featureFlagRepo,
		moderationRepo:        moderationRepo,
		analyticsRepo:         analyticsRepo,
		dlqRepo:               dlqRepo,
		gdprRepo:              gdprRepo,
		experimentRepo:        experimentRepo,
		tenantMeteringRepo:    tenantMeteringRepo,
		migrationCallbackRepo: migrationCallbackRepo,
		kafkaProducer:         kafkaProducer,
		logger:                logger,
		configCache:           make(map[string]*model.SystemConfig),
	}
}

// Admin User operations
func (s *AdminService) CreateAdminUser(ctx context.Context, email, username, password, firstName, lastName, role string, permissions []string) (*model.AdminUser, error) {
	// Check if user exists
	if existing, _ := s.adminRepo.GetAdminUserByEmail(ctx, email); existing != nil {
		return nil, fmt.Errorf("admin user with email %s already exists", email)
	}

	// Hash password
	hash, err := bcrypt.GenerateFromPassword([]byte(password), 12)
	if err != nil {
		return nil, fmt.Errorf("hash password: %w", err)
	}

	user := &model.AdminUser{
		ID:           uuid.New(),
		Email:        email,
		Username:     username,
		PasswordHash: string(hash),
		FirstName:    firstName,
		LastName:     lastName,
		Role:         role,
		Permissions:  permissions,
		IsActive:     true,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	if err := s.adminRepo.CreateAdminUser(ctx, user); err != nil {
		return nil, err
	}

	s.publishAuditLog(ctx, user.ID, "create", "admin_user", user.ID.String(), nil, map[string]interface{}{
		"email":       email,
		"username":    username,
		"role":        role,
		"permissions": permissions,
	})

	return user, nil
}

func (s *AdminService) GetAdminUserByID(ctx context.Context, id uuid.UUID) (*model.AdminUser, error) {
	return s.adminRepo.GetAdminUserByID(ctx, id)
}

func (s *AdminService) GetAdminUserByEmail(ctx context.Context, email string) (*model.AdminUser, error) {
	return s.adminRepo.GetAdminUserByEmail(ctx, email)
}

func (s *AdminService) AuthenticateAdmin(ctx context.Context, email, password string) (*model.AdminUser, error) {
	user, err := s.adminRepo.GetAdminUserByEmail(ctx, email)
	if err != nil || user == nil {
		return nil, fmt.Errorf("invalid credentials")
	}

	if !user.IsActive {
		return nil, fmt.Errorf("account is deactivated")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		return nil, fmt.Errorf("invalid credentials")
	}

	now := time.Now()
	user.LastLoginAt = &now
	user.UpdatedAt = now

	return user, nil
}

// Audit Log operations
func (s *AdminService) GetAuditLogs(ctx context.Context, filter model.AdminSearchFilter) ([]*model.AuditLog, int64, error) {
	return s.auditRepo.GetAuditLogs(ctx, filter)
}

func (s *AdminService) publishAuditLog(ctx context.Context, userID uuid.UUID, action, entityType, entityID string, oldValues, newValues map[string]interface{}) {
	log := &model.AuditLog{
		ID:          uuid.New(),
		AdminUserID: userID,
		Action:      action,
		EntityType:  entityType,
		EntityID:    entityID,
		OldValues:   MarshalAuditPayload(oldValues),
		NewValues:   MarshalAuditPayload(newValues),
		CreatedAt:   time.Now().UTC(),
	}
	s.auditRepo.CreateAuditLog(ctx, log)
}

// System Config operations
func (s *AdminService) CreateConfig(ctx context.Context, config *model.SystemConfig) error {
	config.ID = uuid.New()
	config.CreatedAt = time.Now()
	config.UpdatedAt = time.Now()
	return s.configRepo.CreateConfig(ctx, config)
}

func (s *AdminService) GetConfig(ctx context.Context, key string) (*model.SystemConfig, error) {
	s.configCacheMu.RLock()
	cached, ok := s.configCache[key]
	s.configCacheMu.RUnlock()
	if ok {
		return cached, nil
	}

	config, err := s.configRepo.GetConfig(ctx, key)
	if err != nil {
		return nil, err
	}
	if config != nil {
		s.configCacheMu.Lock()
		s.configCache[key] = config
		s.configCacheMu.Unlock()
	}
	return config, nil
}

func (s *AdminService) GetConfigs(ctx context.Context, filter model.AdminSearchFilter) ([]*model.SystemConfig, int64, error) {
	return s.configRepo.GetConfigs(ctx, filter)
}

func (s *AdminService) UpdateConfig(ctx context.Context, config *model.SystemConfig) error {
	config.UpdatedAt = time.Now()
	if err := s.configRepo.UpdateConfig(ctx, config); err != nil {
		return err
	}
	s.invalidateConfigCache(config.Key)
	return nil
}

// Feature Flag operations
func (s *AdminService) CreateFeatureFlag(ctx context.Context, flag *model.FeatureFlag) error {
	flag.ID = uuid.New()
	flag.CreatedAt = time.Now()
	flag.UpdatedAt = time.Now()
	return s.featureFlagRepo.CreateFeatureFlag(ctx, flag)
}

func (s *AdminService) GetFeatureFlag(ctx context.Context, key string) (*model.FeatureFlag, error) {
	return s.featureFlagRepo.GetFeatureFlag(ctx, key)
}

func (s *AdminService) GetFeatureFlags(ctx context.Context, filter model.AdminSearchFilter) ([]*model.FeatureFlag, int64, error) {
	return s.featureFlagRepo.GetFeatureFlags(ctx, filter)
}

func (s *AdminService) UpdateFeatureFlag(ctx context.Context, flag *model.FeatureFlag) error {
	flag.UpdatedAt = time.Now()
	return s.featureFlagRepo.UpdateFeatureFlag(ctx, flag)
}

// Moderation operations
func (s *AdminService) CreateRestaurantModeration(ctx context.Context, mod *model.RestaurantModeration) error {
	mod.ID = uuid.New()
	mod.CreatedAt = time.Now()
	mod.UpdatedAt = time.Now()
	return s.moderationRepo.CreateRestaurantModeration(ctx, mod)
}

func (s *AdminService) GetRestaurantModeration(ctx context.Context, restaurantID uuid.UUID) (*model.RestaurantModeration, error) {
	return s.moderationRepo.GetRestaurantModeration(ctx, restaurantID)
}

func (s *AdminService) UpdateRestaurantModeration(ctx context.Context, mod *model.RestaurantModeration) error {
	mod.UpdatedAt = time.Now()
	return s.moderationRepo.UpdateRestaurantModeration(ctx, mod)
}

func (s *AdminService) CreateUserModeration(ctx context.Context, mod *model.UserModeration) error {
	mod.ID = uuid.New()
	mod.CreatedAt = time.Now()
	mod.UpdatedAt = time.Now()
	return s.moderationRepo.CreateUserModeration(ctx, mod)
}

func (s *AdminService) GetUserModeration(ctx context.Context, userID uuid.UUID) ([]*model.UserModeration, error) {
	return s.moderationRepo.GetUserModeration(ctx, userID)
}

// Analytics operations
func (s *AdminService) CreateRevenueReport(ctx context.Context, report *model.RevenueReport) error {
	report.ID = uuid.New()
	report.CreatedAt = time.Now()
	report.UpdatedAt = time.Now()
	return s.analyticsRepo.CreateRevenueReport(ctx, report)
}

func (s *AdminService) GetRevenueReports(ctx context.Context, filter model.AdminSearchFilter) ([]*model.RevenueReport, int64, error) {
	return s.analyticsRepo.GetRevenueReports(ctx, filter)
}

func (s *AdminService) CreateRestaurantPerformance(ctx context.Context, perf *model.RestaurantPerformance) error {
	perf.ID = uuid.New()
	perf.CreatedAt = time.Now()
	perf.UpdatedAt = time.Now()
	return s.analyticsRepo.CreateRestaurantPerformance(ctx, perf)
}

func (s *AdminService) GetSystemHealth(ctx context.Context) ([]*model.SystemHealth, error) {
	return s.analyticsRepo.GetSystemHealth(ctx)
}

// Event publishing
func (s *AdminService) publishEvent(ctx context.Context, eventType, userID string, metadata map[string]interface{}) {
	event := map[string]interface{}{
		"event_type": eventType,
		"user_id":    userID,
		"timestamp":  time.Now().UTC(),
		"metadata":   metadata,
	}
	s.kafkaProducer.WriteJSON(ctx, userID, event)
}

// ============================================================================
// Dead Letter Queue Operations
// ============================================================================

func (s *AdminService) CreateDLQEntry(ctx context.Context, entry *model.DLQEntry) error {
	entry.ID = uuid.New()
	entry.Status = model.DLQStatusPending
	entry.CreatedAt = time.Now()
	entry.UpdatedAt = time.Now()
	if entry.MaxRetries <= 0 {
		entry.MaxRetries = 5
	}
	return s.dlqRepo.CreateDLQEntry(ctx, entry)
}

func (s *AdminService) GetDLQEntry(ctx context.Context, id uuid.UUID) (*model.DLQEntry, error) {
	return s.dlqRepo.GetDLQEntry(ctx, id)
}

func (s *AdminService) ListDLQEntries(ctx context.Context, filter model.DLQFilter) ([]*model.DLQEntry, int64, error) {
	return s.dlqRepo.ListDLQEntries(ctx, filter)
}

func (s *AdminService) UpdateDLQEntry(ctx context.Context, entry *model.DLQEntry) error {
	entry.UpdatedAt = time.Now()
	return s.dlqRepo.UpdateDLQEntry(ctx, entry)
}

func (s *AdminService) RetryDLQEntry(ctx context.Context, id uuid.UUID) error {
	entry, err := s.dlqRepo.GetDLQEntry(ctx, id)
	if err != nil {
		return err
	}
	if entry == nil {
		return fmt.Errorf("DLQ entry not found")
	}

	entry.RetryCount++
	entry.Status = model.DLQStatusRetrying
	entry.LastError = ""
	entry.UpdatedAt = time.Now()
	
	if entry.RetryCount >= entry.MaxRetries {
		entry.Status = model.DLQStatusFailed
	} else {
		entry.Status = model.DLQStatusRetrying
	}

	return s.dlqRepo.UpdateDLQEntry(ctx, entry)
}

func (s *AdminService) ResolveDLQEntry(ctx context.Context, id uuid.UUID, resolvedBy uuid.UUID, resolution string) error {
	entry, err := s.dlqRepo.GetDLQEntry(ctx, id)
	if err != nil {
		return err
	}
	if entry == nil {
		return fmt.Errorf("DLQ entry not found")
	}

	now := time.Now()
	entry.Status = model.DLQStatusResolved
	entry.ResolvedAt = &now
	entry.ResolvedBy = &resolvedBy
	entry.ResolutionNotes = resolution
	entry.UpdatedAt = now

	return s.dlqRepo.UpdateDLQEntry(ctx, entry)
}

func (s *AdminService) DiscardDLQEntry(ctx context.Context, id uuid.UUID, resolvedBy uuid.UUID, notes string) error {
	entry, err := s.dlqRepo.GetDLQEntry(ctx, id)
	if err != nil {
		return err
	}
	if entry == nil {
		return fmt.Errorf("DLQ entry not found")
	}

	now := time.Now()
	entry.Status = model.DLQStatusDiscarded
	entry.ResolvedAt = &now
	entry.ResolvedBy = &resolvedBy
	entry.ResolutionNotes = notes
	entry.UpdatedAt = now

	return s.dlqRepo.UpdateDLQEntry(ctx, entry)
}

func (s *AdminService) IncrementDLQRetryCount(ctx context.Context, id uuid.UUID) error {
	return s.dlqRepo.IncrementRetryCount(ctx, id)
}

func (s *AdminService) SetDLQNextRetryAt(ctx context.Context, id uuid.UUID, nextRetryAt time.Time) error {
	return s.dlqRepo.SetNextRetryAt(ctx, id, nextRetryAt)
}

// ============================================================================
// GDPR Operations
// ============================================================================

func (s *AdminService) CreateGDPRRequest(ctx context.Context, req *model.GDPRRequest) error {
	req.ID = uuid.New()
	req.Status = model.GDPRRequestStatusPending
	req.RequestedAt = time.Now()
	req.CreatedAt = time.Now()
	req.UpdatedAt = time.Now()
	return s.gdprRepo.CreateGDPRRequest(ctx, req)
}

func (s *AdminService) GetGDPRRequest(ctx context.Context, id uuid.UUID) (*model.GDPRRequest, error) {
	return s.gdprRepo.GetGDPRRequest(ctx, id)
}

func (s *AdminService) ListGDPRRequests(ctx context.Context, filter model.GDPRRequestFilter) ([]*model.GDPRRequest, int64, error) {
	return s.gdprRepo.ListGDPRRequests(ctx, filter)
}

func (s *AdminService) UpdateGDPRRequest(ctx context.Context, req *model.GDPRRequest) error {
	req.UpdatedAt = time.Now()
	return s.gdprRepo.UpdateGDPRRequest(ctx, req)
}

func (s *AdminService) ProcessGDPRRequest(ctx context.Context, id uuid.UUID, status model.GDPRRequestStatus, dataProvided string, notes string) error {
	req, err := s.gdprRepo.GetGDPRRequest(ctx, id)
	if err != nil {
		return err
	}
	if req == nil {
		return fmt.Errorf("GDPR request not found")
	}

	req.Status = status
	req.UpdatedAt = time.Now()
	if status == model.GDPRRequestStatusProcessing {
		req.ProcessedAt = &[]time.Time{time.Now()}[0]
	}
	if status == model.GDPRRequestStatusCompleted {
		req.CompletedAt = &[]time.Time{time.Now()}[0]
		req.DataProvided = dataProvided
	}
	if notes != "" {
		req.Notes = notes
	}
	return s.gdprRepo.UpdateGDPRRequest(ctx, req)
}

func (s *AdminService) RejectGDPRRequest(ctx context.Context, id uuid.UUID, reason string) error {
	req, err := s.gdprRepo.GetGDPRRequest(ctx, id)
	if err != nil {
		return err
	}
	if req == nil {
		return fmt.Errorf("GDPR request not found")
	}

	req.Status = model.GDPRRequestStatusRejected
	req.RejectionReason = reason
	req.UpdatedAt = time.Now()
	return s.gdprRepo.UpdateGDPRRequest(ctx, req)
}

// Retention Policy operations
func (s *AdminService) CreateRetentionPolicy(ctx context.Context, policy *model.GDPRRetentionPolicy) error {
	policy.ID = uuid.New()
	policy.CreatedAt = time.Now()
	policy.UpdatedAt = time.Now()
	return s.gdprRepo.CreateRetentionPolicy(ctx, policy)
}

func (s *AdminService) GetRetentionPolicy(ctx context.Context, id uuid.UUID) (*model.GDPRRetentionPolicy, error) {
	return s.gdprRepo.GetRetentionPolicy(ctx, id)
}

func (s *AdminService) ListRetentionPolicies(ctx context.Context, filter model.DataRetentionPolicyFilter) ([]*model.GDPRRetentionPolicy, int64, error) {
	return s.gdprRepo.ListRetentionPolicies(ctx, filter)
}

func (s *AdminService) UpdateRetentionPolicy(ctx context.Context, policy *model.GDPRRetentionPolicy) error {
	policy.UpdatedAt = time.Now()
	return s.gdprRepo.UpdateRetentionPolicy(ctx, policy)
}

// Data Export operations
func (s *AdminService) CreateDataExportJob(ctx context.Context, job *model.DataExportJob) error {
	job.ID = uuid.New()
	job.Status = "pending"
	job.CreatedAt = time.Now()
	job.UpdatedAt = time.Now()
	return s.gdprRepo.CreateDataExportJob(ctx, job)
}

func (s *AdminService) GetDataExportJob(ctx context.Context, id uuid.UUID) (*model.DataExportJob, error) {
	return s.gdprRepo.GetDataExportJob(ctx, id)
}

func (s *AdminService) ListDataExportJobs(ctx context.Context, filter model.DataExportJobFilter) ([]*model.DataExportJob, int64, error) {
	return s.gdprRepo.ListDataExportJobs(ctx, filter)
}

func (s *AdminService) UpdateDataExportJob(ctx context.Context, job *model.DataExportJob) error {
	job.UpdatedAt = time.Now()
	return s.gdprRepo.UpdateDataExportJob(ctx, job)
}

// ============================================================================
// Experiment Operations
// ============================================================================

func (s *AdminService) CreateExperiment(ctx context.Context, req *model.ExperimentCreateRequest) (*model.ExperimentResponse, error) {
	exp := &model.Experiment{
		ID:          uuid.New(),
		Key:         req.Key,
		Name:        req.Name,
		Description: req.Description,
		Status:      "DRAFT",
		Variants:    req.Variants,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}
	if req.StartDate != nil {
		if parsed, err := time.Parse(time.RFC3339, *req.StartDate); err == nil {
			exp.StartDate = &parsed
		}
	}
	if req.EndDate != nil {
		if parsed, err := time.Parse(time.RFC3339, *req.EndDate); err == nil {
			exp.EndDate = &parsed
		}
	}

	if err := s.experimentRepo.CreateExperiment(ctx, exp); err != nil {
		return nil, err
	}

	s.publishEvent(ctx, "experiment.created", "", map[string]interface{}{
		"experiment_id": exp.ID.String(),
		"key":           exp.Key,
	})

	return exp.ToResponse(), nil
}

func (s *AdminService) GetExperimentByKey(ctx context.Context, key string) (*model.ExperimentResponse, error) {
	exp, err := s.experimentRepo.GetExperimentByKey(ctx, key)
	if err != nil {
		return nil, err
	}
	return exp.ToResponse(), nil
}

func (s *AdminService) GetExperimentByID(ctx context.Context, id uuid.UUID) (*model.ExperimentResponse, error) {
	exp, err := s.experimentRepo.GetExperimentByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return exp.ToResponse(), nil
}

func (s *AdminService) ListExperiments(ctx context.Context, filter model.ExperimentFilter) ([]*model.ExperimentResponse, int64, error) {
	exps, total, err := s.experimentRepo.ListExperiments(ctx, filter)
	if err != nil {
		return nil, 0, err
	}
	resp := make([]*model.ExperimentResponse, len(exps))
	for i, exp := range exps {
		resp[i] = exp.ToResponse()
	}
	return resp, total, nil
}

func (s *AdminService) UpdateExperiment(ctx context.Context, req *model.ExperimentUpdateRequest) (*model.ExperimentResponse, error) {
	exp, err := s.experimentRepo.GetExperimentByID(ctx, req.ID)
	if err != nil {
		return nil, err
	}
	if exp == nil {
		return nil, fmt.Errorf("experiment not found")
	}

	if req.Name != nil {
		exp.Name = *req.Name
	}
	if req.Description != nil {
		exp.Description = *req.Description
	}
	if req.Status != nil {
		exp.Status = *req.Status
	}
	if req.Variants != nil {
		exp.Variants = req.Variants
	}
	if req.StartDate != nil {
		if parsed, err := time.Parse(time.RFC3339, *req.StartDate); err == nil {
			exp.StartDate = &parsed
		}
	}
	if req.EndDate != nil {
		if parsed, err := time.Parse(time.RFC3339, *req.EndDate); err == nil {
			exp.EndDate = &parsed
		}
	}

	exp.UpdatedAt = time.Now()
	if err := s.experimentRepo.UpdateExperiment(ctx, exp); err != nil {
		return nil, err
	}

	s.publishEvent(ctx, "experiment.updated", "", map[string]interface{}{
		"experiment_id": exp.ID.String(),
	})

	return exp.ToResponse(), nil
}

func (s *AdminService) DeleteExperiment(ctx context.Context, id uuid.UUID) error {
	exp, err := s.experimentRepo.GetExperimentByID(ctx, id)
	if err != nil {
		return err
	}
	if exp == nil {
		return fmt.Errorf("experiment not found")
	}

	err = s.experimentRepo.DeleteExperiment(ctx, id)
	if err != nil {
		return err
	}

	s.publishEvent(ctx, "experiment.deleted", "", map[string]interface{}{
		"experiment_id": id.String(),
	})

	return nil
}

func (s *AdminService) ListExperimentExposures(ctx context.Context, experimentKey string, limit, offset int) ([]*model.ExperimentExposure, error) {
	return s.experimentRepo.ListExperimentExposures(ctx, experimentKey, limit, offset)
}

func (s *AdminService) AssignExperiment(ctx context.Context, req *model.ExperimentAssignmentRequest) (*model.ExperimentAssignmentResponse, error) {
	// In a real implementation, this would use the experiment assignment logic
	// For now, return a mock response
	return &model.ExperimentAssignmentResponse{
		ExperimentKey: req.ExperimentKey,
		UserID:        req.UserID.String(),
		Variant:       "control",
		Assigned:      true,
	}, nil
}

func (s *AdminService) GetExperimentExposureCounts(ctx context.Context, experimentKey string) (*model.ExperimentExposureCountsResponse, error) {
	counts, err := s.experimentRepo.GetExposureCounts(ctx, experimentKey)
	if err != nil {
		return nil, err
	}
	return &model.ExperimentExposureCountsResponse{
		ExperimentKey: experimentKey,
		Counts:        counts,
	}, nil
}

// ============================================================================
// Tenant Metering Operations
// ============================================================================

func (s *AdminService) RecordMeteringEvent(ctx context.Context, req *model.TenantMeteringRecordRequest) error {
	record := &model.TenantMeteringRecord{
		ID:        uuid.New(),
		TenantID:  req.TenantID,
		Metric:    req.Metric,
		Count:     req.Count,
		Timestamp: time.Now(),
		CreatedAt: time.Now(),
	}
	return s.tenantMeteringRepo.CreateMeteringRecord(ctx, record)
}

func (s *AdminService) GetMeteringRecord(ctx context.Context, id uuid.UUID) (*model.TenantMeteringRecord, error) {
	return s.tenantMeteringRepo.GetMeteringRecord(ctx, id)
}

func (s *AdminService) ListMeteringRecords(ctx context.Context, filter model.TenantMeteringFilter) ([]*model.TenantMeteringRecord, int64, error) {
	return s.tenantMeteringRepo.ListMeteringRecords(ctx, filter)
}

func (s *AdminService) CheckAndConsumeQuota(ctx context.Context, req *model.TenantQuotaCheckRequest) (*model.TenantQuotaCheckResponse, error) {
	return s.tenantMeteringRepo.CheckAndConsumeQuota(ctx, req)
}

// ============================================================================
// Migration Callback Operations
// ============================================================================

func (s *AdminService) CreateMigrationCallback(ctx context.Context, callback *model.MigrationCallbackPayload) error {
	callback.ID = uuid.New()
	callback.Timestamp = time.Now()
	callback.CreatedAt = time.Now()
	return s.migrationCallbackRepo.CreateMigrationCallback(ctx, callback)
}

func (s *AdminService) GetMigrationCallback(ctx context.Context, id uuid.UUID) (*model.MigrationCallbackPayload, error) {
	return s.migrationCallbackRepo.GetMigrationCallback(ctx, id)
}

func (s *AdminService) ListMigrationCallbacks(ctx context.Context, filter model.MigrationCallbackFilter) ([]*model.MigrationCallbackPayload, int64, error) {
	return s.migrationCallbackRepo.ListMigrationCallbacks(ctx, filter)
}