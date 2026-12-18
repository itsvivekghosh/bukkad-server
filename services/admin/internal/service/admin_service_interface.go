package service

import (
	"context"

	"github.com/bhukkad/admin/internal/entity"
	"github.com/bhukkad/admin/internal/model"
	"github.com/google/uuid"
)

// AdminServiceInterface defines the contract for AdminService
// This enables mocking for unit tests
type AdminServiceInterface interface {
	// Admin User operations
	CreateAdminUser(ctx context.Context, email, username, password, firstName, lastName, role string, permissions []string) (*model.AdminUser, error)
	GetAdminUserByID(ctx context.Context, id uuid.UUID) (*model.AdminUser, error)
	GetAdminUserByEmail(ctx context.Context, email string) (*model.AdminUser, error)
	AuthenticateAdmin(ctx context.Context, email, password string) (*model.AdminUser, error)
	ListAdminUsers(ctx context.Context, filter model.AdminUserFilter) ([]*model.AdminUser, int64, error)
	UpdateAdminUser(ctx context.Context, user *model.AdminUser) error
	DeleteAdminUser(ctx context.Context, id uuid.UUID) error
	ActivateUser(ctx context.Context, userID uuid.UUID) error
	DeactivateUser(ctx context.Context, userID uuid.UUID) error
	EraseUser(ctx context.Context, userID uuid.UUID) error
	VerifyAgent(ctx context.Context, userID uuid.UUID) error
	VerifyOwner(ctx context.Context, userID uuid.UUID) error

	// Audit Log operations
	GetAuditLogs(ctx context.Context, filter model.AdminSearchFilter) ([]*model.AuditLog, int64, error)

	// Analytics & Fraud
	GetOperationsDashboard(ctx context.Context) (*model.OperationsDashboard, error)
	GetFraudSummary(ctx context.Context) (*model.FraudSummary, error)
	ListFraudEvents(ctx context.Context, filter model.AdminFraudEventFilter) ([]*model.FraudEvent, int64, error)
	GetFraudDashboard(ctx context.Context) (*model.FraudDashboard, error)
	GetFraudReviewQueue(ctx context.Context, filter model.AdminFraudReviewQueueFilter) ([]*model.FraudReviewQueueItem, int64, error)
	ReviewFraudEvent(ctx context.Context, adminID uuid.UUID, eventID uuid.UUID, action string, reason string) error
	CreateFraudAlert(ctx context.Context, req *model.FraudAlertRequest) (*model.FraudAlert, error)
	GetRestaurantStats(ctx context.Context) (*model.RestaurantStats, error)
	GetGrowthFraudSummary(ctx context.Context) (*model.GrowthFraudSummary, error)
	GetDashboard(ctx context.Context) (*model.Dashboard, error)
	GetPendingFraud(ctx context.Context) ([]*model.FraudEvent, error)
	GetFraudStats(ctx context.Context) (map[string]interface{}, error)

	// DLQ & Revenue
	GetOutboxDLQ(ctx context.Context, filter model.DLQFilter) ([]*model.DLQEntry, int64, error)
	GetPendingDLQCount(ctx context.Context) (int64, error)
	GetRevenueData(ctx context.Context, filter model.RevenueFilter) (*model.RevenueData, error)
	ListAdminOrders(ctx context.Context, page, pageSize int, status string) ([]*model.AdminOrder, int64, error)

	// Growth
	GetGrowthRestaurants(ctx context.Context, filter model.AdminGrowthFilter) ([]*model.RestaurantGrowth, int64, error)
	GetTopGrowthRestaurants(ctx context.Context, limit int) ([]*model.RestaurantGrowth, error)

	// Config & Feature Flag
	CreateConfig(ctx context.Context, config *model.SystemConfig) error
	GetConfigs(ctx context.Context, filter model.AdminSearchFilter) ([]*model.SystemConfig, int64, error)
	GetConfig(ctx context.Context, key string) (*model.SystemConfig, error)
	UpdateConfig(ctx context.Context, config *model.SystemConfig) error
	CreateFeatureFlag(ctx context.Context, flag *model.FeatureFlag) error
	GetFeatureFlags(ctx context.Context, filter model.AdminSearchFilter) ([]*model.FeatureFlag, int64, error)
	GetFeatureFlag(ctx context.Context, key string) (*model.FeatureFlag, error)
	UpdateFeatureFlag(ctx context.Context, flag *model.FeatureFlag) error

	// API Keys
	CreateAPIKey(ctx context.Context, req *model.APIKeyRequest) (*model.APIKey, error)
	ListAPIKeys(ctx context.Context, filter model.APIKeyFilter) ([]*model.APIKey, int64, error)
	ValidateAPIKey(ctx context.Context, key string) (bool, error)

	// Export
	CreateExport(ctx context.Context, req *model.ExportRequest) (*model.ExportJob, error)
	ExportPayments(ctx context.Context, filter model.PaymentExportFilter) ([]byte, error)
	ExportRestaurants(ctx context.Context, filter model.RestaurantExportFilter) ([]byte, error)
	ExportRiders(ctx context.Context, filter model.RiderExportFilter) ([]byte, error)

	// Moderation
	CreateRestaurantModeration(ctx context.Context, mod *model.RestaurantModeration) error
	GetRestaurantModerations(ctx context.Context, filter model.RestaurantModerationFilter) ([]*model.RestaurantModeration, int64, error)
	CreateUserModeration(ctx context.Context, mod *model.UserModeration) error
	GetUserModerations(ctx context.Context, filter model.UserModerationFilter) ([]*model.UserModeration, int64, error)
	GetRestaurantModeration(ctx context.Context, id uuid.UUID) (*model.RestaurantModeration, error)
	UpdateRestaurantModeration(ctx context.Context, mod *model.RestaurantModeration) error
	GetUserModeration(ctx context.Context, id uuid.UUID) (*model.UserModeration, error)

	// Revenue Reports
	CreateRevenueReport(ctx context.Context, report *model.RevenueReport) error
	GetRevenueReports(ctx context.Context, filter model.AdminSearchFilter) ([]*model.RevenueReport, int64, error)

	// Restaurant Performance
	CreateRestaurantPerformance(ctx context.Context, perf *model.RestaurantPerformance) error
	GetSystemHealth(ctx context.Context) (*model.SystemHealthSummary, error)
	GetSystemHealthSummary(ctx context.Context) (*model.SystemHealthSummary, error)
	GetRestaurantPerformance(ctx context.Context, filter model.RestaurantPerformanceFilter) ([]*model.RestaurantPerformance, int64, error)

	// Experiments
	AssignExperiment(ctx context.Context, req *model.ExperimentAssignmentRequest) (*model.ExperimentAssignmentResponse, error)
	GetExperimentExposureCounts(ctx context.Context, key string) (*model.ExperimentExposureCountsResponse, error)
	CreateExperiment(ctx context.Context, exp *model.Experiment) error
	GetExperiments(ctx context.Context, filter model.ExperimentFilter) ([]*model.Experiment, int64, error)
	UpdateExperiment(ctx context.Context, exp *model.Experiment) error
	DeleteExperiment(ctx context.Context, id uuid.UUID) error
	GetExperimentExposures(ctx context.Context, experimentKey string) (map[string]int, error)

	// Metering
	RecordMeteringEvent(ctx context.Context, req *model.TenantMeteringRecordRequest) error
	GetMeteringRecord(ctx context.Context, id uuid.UUID) (*model.TenantMeteringRecord, error)
	ListMeteringRecords(ctx context.Context, filter model.TenantMeteringFilter) ([]*model.TenantMeteringRecord, int64, error)
	CheckAndConsumeQuota(ctx context.Context, req *model.TenantQuotaCheckRequest) (*model.TenantQuotaCheckResponse, error)

	// Migration Callbacks
	CreateMigrationCallback(ctx context.Context, cb *model.MigrationCallbackPayload) error
	GetMigrationCallbacks(ctx context.Context, filter model.MigrationCallbackFilter) ([]*model.MigrationCallbackPayload, int64, error)
	ListMigrationCallbacks(ctx context.Context, filter model.MigrationCallbackFilter) ([]*model.MigrationCallbackPayload, int64, error)
	GetMigrationCallback(ctx context.Context, id uuid.UUID) (*model.MigrationCallbackPayload, error)

	// GDPR
	CreateGDPRRequest(ctx context.Context, req *model.GDPRRequest) error
	GetGDPRRequests(ctx context.Context, filter model.GDPRRequestFilter) ([]*model.GDPRRequest, int64, error)
	UpdateGDPRRequest(ctx context.Context, id uuid.UUID, req *model.GDPRRequest) error
	ProcessGDPRRequest(ctx context.Context, id uuid.UUID, status string, dataProvided string, notes string) error
	RejectGDPRRequest(ctx context.Context, id uuid.UUID, reason string) error
	CreateRetentionPolicy(ctx context.Context, policy *model.GDPRRetentionPolicy) error
	CreateDataRetentionPolicy(ctx context.Context, policy *model.GDPRRetentionPolicy) error
	GetDataRetentionPolicies(ctx context.Context, filter model.DataRetentionPolicyFilter) ([]*model.GDPRRetentionPolicy, int64, error)
	CreateDataExportJob(ctx context.Context, job *model.DataExportJob) error
	GetDataExportJobs(ctx context.Context, filter model.DataExportJobFilter) ([]*model.DataExportJob, int64, error)
	UpdateDataExportJob(ctx context.Context, id uuid.UUID, job *model.DataExportJob) error
	GetRetentionPolicy(ctx context.Context, id uuid.UUID) (*model.GDPRRetentionPolicy, error)
	ListRetentionPolicies(ctx context.Context, filter model.DataRetentionPolicyFilter) ([]*model.GDPRRetentionPolicy, int64, error)
	UpdateRetentionPolicy(ctx context.Context, id uuid.UUID, policy *model.GDPRRetentionPolicy) error
	GetDataExportJob(ctx context.Context, id uuid.UUID) (*model.DataExportJob, error)

	// Support & Dispute
	CreateSupportTicket(ctx context.Context, req *model.SupportTicketRequest) (*model.SupportTicket, error)
	CreateSupportTicketForCustomer(ctx context.Context, customerID uuid.UUID, req *model.SupportTicketRequest) (*model.SupportTicket, error)
	GetSupportTickets(ctx context.Context, filter model.SupportTicketFilter) ([]*model.SupportTicket, int64, error)
	UpdateSupportTicketStatus(ctx context.Context, adminID, ticketID uuid.UUID, status, notes string) (*model.SupportTicket, error)
	UpdateSupportTicket(ctx context.Context, ticketID uuid.UUID, req *model.SupportTicketStatusUpdateRequest) error
	CreateDispute(ctx context.Context, req *model.DisputeRequest) (*model.Dispute, error)
	GetDisputes(ctx context.Context, filter model.DisputeFilter) ([]*model.Dispute, int64, error)
	GetDispute(ctx context.Context, id uuid.UUID) (*model.Dispute, error)
	ResolveDispute(ctx context.Context, req *model.DisputeResolveRequest) error
	ResolveDisputeWithID(ctx context.Context, disputeID uuid.UUID, req *model.DisputeResolveRequest) error

	// Churn
	GetHighRiskChurn(ctx context.Context) ([]*entity.ChurnScore, error)
	RescoreChurn(ctx context.Context, userID uuid.UUID) error

	// DLQ Management
	GetDLQCount(ctx context.Context) (int64, error)
	ReprocessDLQ(ctx context.Context, req *model.DLQReprocessRequest) error
	BatchReprocessDLQ(ctx context.Context, req *model.DLQBatchReprocessRequest) error
	SkipDLQ(ctx context.Context, req *model.DLQSkipRequest) error
	ListDLQEntries(ctx context.Context, filter model.DLQFilter) ([]*model.DLQEntry, int64, error)
	GetDLQEntry(ctx context.Context, id uuid.UUID) (*model.DLQEntry, error)

	// Fraud Scoring
	GetFraudScoreDetail(ctx context.Context, userID uuid.UUID) (*model.FraudScore, error)
	GetFraudScore(ctx context.Context, userID uuid.UUID) (float64, error)

	// Compliance
	GetComplianceAuditLogs(ctx context.Context, filter model.ComplianceAuditFilter) ([]*model.AuditLog, int64, error)
	ExportAuditLogs(ctx context.Context, filter model.ComplianceAuditFilter) ([]byte, error)

	// Consent
	GetUserConsents(ctx context.Context, userID uuid.UUID) ([]*model.UserConsent, error)
	CreateUserConsent(ctx context.Context, userID uuid.UUID, req *model.UserConsentRequest) (*model.UserConsent, error)
	DeleteUserConsent(ctx context.Context, userID uuid.UUID, purpose string) error
	CheckConsentSatisfied(ctx context.Context, userID uuid.UUID, purpose string) (bool, error)

	// Promotions
	ListPromotions(ctx context.Context, page, pageSize int, status string) ([]*model.Promotion, int64, error)
	CreatePromotion(ctx context.Context, p *model.Promotion) error
	GetPromotion(ctx context.Context, id uuid.UUID) (*model.Promotion, error)
	UpdatePromotion(ctx context.Context, p *model.Promotion) error
	DeletePromotion(ctx context.Context, id uuid.UUID) error
	SetPromotionStatus(ctx context.Context, id uuid.UUID, status string) error
	GetPromotionAnalytics(ctx context.Context, id uuid.UUID) (map[string]interface{}, error)
}

// Ensure AdminService implements AdminServiceInterface
var _ AdminServiceInterface = (*AdminService)(nil)
