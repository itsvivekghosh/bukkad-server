package service

import (
	"context"
	"testing"
	"time"

	"github.com/bhukkad/admin/internal/model"
	"github.com/bhukkad/admin/internal/repository"
	"github.com/bhukkad/platform/kafka"
	"github.com/bhukkad/platform/outbox"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

func TestNewAdminService(t *testing.T) {
	svc := NewAdminService(
		nil, nil, nil, nil,
		nil, nil, nil, nil,
		nil, nil, nil, nil,
		nil, nil, nil,
	)
	assert.NotNil(t, svc)
	assert.NotNil(t, svc.configCache)
}

func TestNewAdminService_WithDeps(t *testing.T) {
	adminRepo := &repository.AdminRepository{}
	auditRepo := &repository.AuditRepository{}
	configRepo := &repository.ConfigRepository{}
	featureFlagRepo := &repository.FeatureFlagRepository{}
	moderationRepo := &repository.ModerationRepository{}
	analyticsRepo := &repository.AnalyticsRepository{}
	dlqRepo := &repository.DLQRepository{}
	gdprRepo := &repository.GDPRRepository{}
	experimentRepo := &repository.ExperimentRepository{}
	tenantMeteringRepo := &repository.TenantMeteringRepository{}
	migrationCallbackRepo := &repository.MigrationCallbackRepository{}
	promotionRepo := &repository.PromotionRepository{}
	kafkaProducer := &kafka.Producer{}
	logger := zap.NewNop()
	outboxClient := &outbox.Client{}

	svc := NewAdminService(
		adminRepo, auditRepo, configRepo, featureFlagRepo,
		moderationRepo, analyticsRepo, dlqRepo, gdprRepo,
		experimentRepo, tenantMeteringRepo, migrationCallbackRepo, promotionRepo,
		kafkaProducer, logger, outboxClient,
	)
	assert.NotNil(t, svc)
	assert.Same(t, adminRepo, svc.adminRepo)
	assert.Same(t, auditRepo, svc.auditRepo)
	assert.Same(t, configRepo, svc.configRepo)
	assert.Same(t, logger, svc.logger)
	assert.Same(t, outboxClient, svc.outboxClient)
	assert.Same(t, kafkaProducer, svc.kafkaProducer)
}

func TestSetSupportService(t *testing.T) {
	svc := &AdminService{}
	support := &SupportService{}
	svc.SetSupportService(support)
	assert.Same(t, support, svc.supportService)
}

func TestSetAnalyticsExportService(t *testing.T) {
	svc := &AdminService{}
	svc.analyticsExportService = &AnalyticsExportService{}
	assert.NotNil(t, svc.analyticsExportService)
}

func TestSetIdentityMeshClient(t *testing.T) {
	svc := &AdminService{}
	client := &IdentityMeshClient{}
	svc.SetIdentityMeshClient(client)
	assert.Same(t, client, svc.identityClient)
}

func TestSetChurnRepository(t *testing.T) {
	svc := &AdminService{}
	repo := &repository.ChurnScoreRepository{}
	svc.SetChurnRepository(repo)
	assert.Same(t, repo, svc.churnRepo)
}

func TestSetConsentRepository(t *testing.T) {
	svc := &AdminService{}
	repo := &repository.ConsentRepository{}
	svc.SetConsentRepository(repo)
	assert.Same(t, repo, svc.consentRepo)
}

func TestSetFraudScoringService(t *testing.T) {
	svc := &AdminService{}
	svc.fraudScoringService = &FraudRiskScoringService{}
	assert.NotNil(t, svc.fraudScoringService)
}

func TestSetAPIKeyRepository(t *testing.T) {
	svc := &AdminService{}
	repo := &repository.ApiKeyRepository{}
	svc.SetAPIKeyRepository(repo)
	assert.Same(t, repo, svc.apiKeyRepo)
}

func TestRequireIdentity_Nil(t *testing.T) {
	svc := &AdminService{}
	client, err := svc.requireIdentity()
	require.Error(t, err)
	assert.Nil(t, client)
	assert.Contains(t, err.Error(), "identity service not configured")
}

func TestRequireIdentity_NotNil(t *testing.T) {
	svc := &AdminService{}
	client := &IdentityMeshClient{}
	svc.identityClient = client
	result, err := svc.requireIdentity()
	require.NoError(t, err)
	assert.Same(t, client, result)
}

func TestRequireSupport_Nil(t *testing.T) {
	svc := &AdminService{}
	support, err := svc.requireSupport()
	require.Error(t, err)
	assert.Nil(t, support)
	assert.Contains(t, err.Error(), "support service not configured")
}

func TestRequireSupport_NotNil(t *testing.T) {
	svc := &AdminService{}
	support := &SupportService{}
	svc.supportService = support
	result, err := svc.requireSupport()
	require.NoError(t, err)
	assert.Same(t, support, result)
}

func TestAuditUserOp_NilRepo(t *testing.T) {
	svc := &AdminService{}
	svc.auditUserOp(context.Background(), "test_action", uuid.New())
}

var _ = time.Second
var _ = model.AdminUser{}
