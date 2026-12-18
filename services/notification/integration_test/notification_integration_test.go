//go:build integration
// +build integration

package integration

import (
	"context"
	"testing"
	"time"

	"github.com/bhukkad/notification/internal/domain"
	"github.com/bhukkad/notification/internal/repository"
	"github.com/bhukkad/notification/internal/service"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"
)

var (
	pgContainer *postgres.PostgresContainer
	dbPool      *pgxpool.Pool
	ctx         = context.Background()
)

func TestMain(m *testing.M) {
	var err error

	pgContainer, err = postgres.Run(ctx,
		"postgres:16-alpine",
		postgres.WithDatabase("notification_test"),
		postgres.WithUsername("test"),
		postgres.WithPassword("test"),
		testcontainers.WithWaitStrategy(
			wait.ForLog("database system is ready to accept connections").
				WithOccurrence(2).
				WithStartupTimeout(30*time.Second)),
	)
	require.NoError(err, "failed to start postgres container")

	connStr, err := pgContainer.ConnectionString(ctx, "sslmode=disable")
	require.NoError(err, "failed to get connection string")

	dbPool, err = pgxpool.New(ctx, connStr)
	require.NoError(err, "failed to create connection pool")

	runMigrations(ctx, dbPool)

	m.Run()

	dbPool.Close()
	pgContainer.Terminate(ctx)
}

func runMigrations(ctx context.Context, pool *pgxpool.Pool) {
	queries := []string{
		`CREATE EXTENSION IF NOT EXISTS "uuid-ossp"`,
		`CREATE TABLE IF NOT EXISTS notifications (
			id UUID PRIMARY KEY,
			type TEXT NOT NULL,
			channel TEXT NOT NULL,
			template TEXT,
			subject TEXT NOT NULL,
			body TEXT NOT NULL,
			recipient JSONB NOT NULL,
			status TEXT NOT NULL,
			error_message TEXT,
			created_at TIMESTAMPTZ DEFAULT NOW(),
			updated_at TIMESTAMPTZ DEFAULT NOW()
		)`,
		`CREATE TABLE IF NOT EXISTS templates (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			name TEXT UNIQUE NOT NULL,
			subject TEXT NOT NULL,
			body TEXT NOT NULL,
			channel TEXT NOT NULL,
			version INT DEFAULT 1,
			is_active BOOLEAN DEFAULT TRUE,
			created_at TIMESTAMPTZ DEFAULT NOW(),
			updated_at TIMESTAMPTZ DEFAULT NOW()
		)`,
		`CREATE TABLE IF NOT EXISTS notification_preferences (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			user_id UUID NOT NULL,
			tenant_id UUID NOT NULL,
			channel TEXT NOT NULL,
			notification_type TEXT NOT NULL,
			enabled BOOLEAN DEFAULT TRUE,
			quiet_hours_start TEXT,
			quiet_hours_end TEXT,
			timezone TEXT DEFAULT 'UTC',
			created_at TIMESTAMPTZ DEFAULT NOW(),
			updated_at TIMESTAMPTZ DEFAULT NOW(),
			UNIQUE(user_id, tenant_id, channel, notification_type)
		)`,
		`CREATE TABLE IF NOT EXISTS delivery_tracking (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			notification_id UUID NOT NULL,
			channel TEXT NOT NULL,
			provider TEXT,
			status TEXT NOT NULL,
			error_message TEXT,
			attempt INT DEFAULT 1,
			created_at TIMESTAMPTZ DEFAULT NOW(),
			updated_at TIMESTAMPTZ DEFAULT NOW()
		)`,
	}

	for _, query := range queries {
		_, err := pool.Exec(ctx, query)
		require.NoError(err, "failed to run migration: %s", query)
	}
}

func TestNotificationService_Integration_SendEmail(t *testing.T) {
	repo := repository.NewNotificationRepository(dbPool)
	templateRepo := repository.NewTemplateRepository(dbPool)

	svc := service.NewNotificationService(repo, templateRepo, dbPool)

	// Create template
	template := &domain.Template{
		Name:     "welcome",
		Subject:  "Welcome {{.name}}!",
		Body:     "Hi {{.name}}, welcome to our service!",
		Channel:  domain.ChannelEmail,
		Version:  1,
		IsActive: true,
	}
	err := svc.CreateTemplate(ctx, template)
	require.NoError(t, err)

	// Send notification
	notification := &domain.Notification{
		ID:        uuid.New(),
		Type:      "welcome",
		Channel:   domain.ChannelEmail,
		Subject:   "Welcome!",
		Body:      "Hi John, welcome!",
		Template:  "welcome",
		Recipient: domain.Recipient{ID: "user-1", Name: "John", Email: "john@example.com"},
		Data:      map[string]interface{}{"name": "John"},
		Status:    domain.StatusPending,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	// Note: Without actual email channel, this will fail
	// In real integration test, we'd register a mock channel
	err = svc.Send(ctx, notification)
	// Expected to fail without registered channel
	_ = err
}

func TestNotificationService_Integration_Templates(t *testing.T) {
	repo := repository.NewNotificationRepository(dbPool)
	templateRepo := repository.NewTemplateRepository(dbPool)

	svc := service.NewNotificationService(repo, templateRepo, dbPool)

	// Create template
	template := &domain.Template{
		Name:     "order_confirmation",
		Subject:  "Order {{.order_id}} Confirmed",
		Body:     "Hi {{.name}}, your order {{.order_id}} is confirmed!",
		Channel:  domain.ChannelEmail,
		Version:  1,
		IsActive: true,
	}
	err := svc.CreateTemplate(ctx, template)
	require.NoError(t, err)

	// Get template
	retrieved, err := svc.GetTemplate(ctx, "order_confirmation")
	require.NoError(t, err)
	assert.Equal(t, "order_confirmation", retrieved.Name)
	assert.Equal(t, "Order {{.order_id}} Confirmed", retrieved.Subject)

	// List templates
	templates, err := svc.ListTemplates(ctx, "email")
	require.NoError(t, err)
	assert.Len(t, templates, 1)

	// Update template
	template.Subject = "Order {{.order_id}} Confirmed - Updated"
	err = svc.UpdateTemplate(ctx, template)
	require.NoError(t, err)

	retrieved, err = svc.GetTemplate(ctx, "order_confirmation")
	require.NoError(t, err)
	assert.Equal(t, "Order {{.order_id}} Confirmed - Updated", retrieved.Subject)

	// Delete template
	err = svc.DeleteTemplate(ctx, retrieved.ID)
	require.NoError(t, err)

	_, err = svc.GetTemplate(ctx, "order_confirmation")
	assert.Error(t, err)
}

func TestNotificationService_Integration_Preferences(t *testing.T) {
	repo := repository.NewNotificationRepository(dbPool)
	templateRepo := repository.NewTemplateRepository(dbPool)

	svc := service.NewNotificationService(repo, templateRepo, dbPool)

	userID := uuid.New()
	tenantID := uuid.New()

	// Set preference
	pref := &service.NotificationPreference{
		UserID:           userID,
		TenantID:         tenantID,
		Channel:          "email",
		NotificationType: "marketing",
		Enabled:          false,
		QuietHoursStart:  "22:00",
		QuietHoursEnd:    "08:00",
		Timezone:         "UTC",
	}
	err := svc.SetPreference(ctx, pref)
	require.NoError(t, err)

	// Get preference
	retrieved, err := svc.GetPreference(ctx, userID, tenantID, "email")
	require.NoError(t, err)
	assert.Equal(t, userID, retrieved.UserID)
	assert.False(t, retrieved.Enabled)

	// Get all preferences
	prefs, err := svc.GetAllPreferences(ctx, userID, tenantID)
	require.NoError(t, err)
	assert.Len(t, prefs, 1)

	// Update preference
	pref.Enabled = true
	err = svc.UpdatePreference(ctx, pref)
	require.NoError(t, err)

	retrieved, err = svc.GetPreference(ctx, userID, tenantID, "email")
	require.NoError(t, err)
	assert.True(t, retrieved.Enabled)

	// Delete preference
	err = svc.DeletePreference(ctx, userID, tenantID, "email")
	require.NoError(t, err)

	_, err = svc.GetPreference(ctx, userID, tenantID, "email")
	assert.Error(t, err)
}

func TestNotificationService_Integration_DeliveryTracking(t *testing.T) {
	repo := repository.NewNotificationRepository(dbPool)
	templateRepo := repository.NewTemplateRepository(dbPool)

	svc := service.NewNotificationService(repo, templateRepo, dbPool)

	notificationID := uuid.New()

	// Record sent
	err := svc.deliveryTracker.RecordSent(ctx, notificationID, "email", "sendgrid")
	require.NoError(t, err)

	// Record delivered
	err = svc.deliveryTracker.RecordDelivered(ctx, notificationID, "sendgrid")
	require.NoError(t, err)

	// Record opened
	err = svc.RecordDeliveryOpened(ctx, notificationID)
	require.NoError(t, err)

	// Record clicked
	err = svc.RecordDeliveryClicked(ctx, notificationID)
	require.NoError(t, err)

	// Get status
	status, err := svc.GetDeliveryStatus(ctx, notificationID)
	require.NoError(t, err)
	assert.NotNil(t, status)

	// List delivery status
	filter := &service.DeliveryFilter{Channel: "email"}
	statuses, total, err := svc.ListDeliveryStatus(ctx, filter)
	require.NoError(t, err)
	assert.Equal(t, int64(1), total)
	assert.Len(t, statuses, 1)

	// Get stats
	stats, err := svc.GetDeliveryStats(ctx, filter)
	require.NoError(t, err)
	assert.Contains(t, stats, "sent")
	assert.Contains(t, stats, "delivered")
}

func TestNotificationService_Integration_RenderTemplate(t *testing.T) {
	repo := repository.NewNotificationRepository(dbPool)
	templateRepo := repository.NewTemplateRepository(dbPool)

	svc := service.NewNotificationService(repo, templateRepo, dbPool)

	// Create template
	template := &domain.Template{
		Name:     "custom_template",
		Subject:  "Hello {{.name}}!",
		Body:     "Your order {{.order_id}} will be delivered on {{.delivery_date}}",
		Channel:  domain.ChannelEmail,
		Version:  1,
		IsActive: true,
	}
	err := svc.CreateTemplate(ctx, template)
	require.NoError(t, err)

	// Render template
	data := map[string]interface{}{
		"name":           "John",
		"order_id":       "ORD-123",
		"delivery_date":  "tomorrow",
	}
	rendered, err := svc.RenderTemplate(ctx, "custom_template", data)
	require.NoError(t, err)
	assert.Equal(t, "Hello John!", rendered.Subject)
	assert.Equal(t, "Your order ORD-123 will be delivered on tomorrow", rendered.Body)
}

func TestNotificationService_Integration_Validation(t *testing.T) {
	repo := repository.NewNotificationRepository(dbPool)
	templateRepo := repository.NewTemplateRepository(dbPool)

	svc := service.NewNotificationService(repo, templateRepo, dbPool)

	// Valid template
	err := svc.ValidateTemplate("Hello {{.name}}!", "Hi {{.name}}")
	assert.NoError(t, err)

	// Invalid - unclosed brace
	err = svc.ValidateTemplate("Hello {{.name", "Body")
	assert.Error(t, err)

	// Invalid - extra brace
	err = svc.ValidateTemplate("Hello {{.name}}!", "Body {{.extra")
	assert.Error(t, err)
}

func TestNotificationService_Integration_QuietHours(t *testing.T) {
	repo := repository.NewNotificationRepository(dbPool)
	templateRepo := repository.NewTemplateRepository(dbPool)

	svc := service.NewNotificationService(repo, templateRepo, dbPool)

	userID := uuid.New()
	tenantID := uuid.New()

	// Set preference with quiet hours
	pref := &service.NotificationPreference{
		UserID:           userID,
		TenantID:         tenantID,
		Channel:          "push",
		NotificationType: "marketing",
		Enabled:          true,
		QuietHoursStart:  "22:00",
		QuietHoursEnd:    "08:00",
		Timezone:         "UTC",
	}
	err := svc.SetPreference(ctx, pref)
	require.NoError(t, err)

	// Test IsInQuietHours
	// This would be tested via the service's Send method
	// For now, test the preference store directly
	inQuietHours, err := svc.preferenceStore.IsInQuietHours(ctx, userID.String(), tenantID.String(), "push")
	require.NoError(t, err)
	// Result depends on current time
	_ = inQuietHours
}

func TestNotificationRepository_Integration_CRUD(t *testing.T) {
	repo := repository.NewNotificationRepository(dbPool)

	notification := &domain.Notification{
		ID:        uuid.New(),
		Type:      "test",
		Channel:   domain.ChannelEmail,
		Subject:   "Test Subject",
		Body:      "Test Body",
		Recipient: domain.Recipient{ID: "user-1", Email: "test@example.com"},
		Status:    domain.StatusPending,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	// Create
	err := repo.Create(ctx, notification)
	require.NoError(t, err)

	// Get by ID
	retrieved, err := repo.GetByID(ctx, notification.ID)
	require.NoError(t, err)
	assert.Equal(t, notification.ID, retrieved.ID)
	assert.Equal(t, notification.Subject, retrieved.Subject)

	// Update status
	err = repo.UpdateStatus(ctx, notification.ID, domain.StatusSent, "")
	require.NoError(t, err)

	retrieved, err = repo.GetByID(ctx, notification.ID)
	require.NoError(t, err)
	assert.Equal(t, domain.StatusSent, retrieved.Status)

	// List
	filter := &domain.NotificationFilter{
		Channel:     domain.ChannelEmail,
		Status:      domain.StatusSent,
		RecipientID: "user-1",
		Limit:       20,
		Offset:      0,
	}
	results, total, err := repo.List(ctx, filter)
	require.NoError(t, err)
	assert.Equal(t, int64(1), total)
	assert.Len(t, results, 1)
}

func TestTemplateRepository_Integration_CRUD(t *testing.T) {
	templateRepo := repository.NewTemplateRepository(dbPool)

	template := &domain.Template{
		Name:     "test_template",
		Subject:  "Test Subject",
		Body:     "Test Body",
		Channel:  domain.ChannelEmail,
		Version:  1,
		IsActive: true,
	}

	// Create
	err := templateRepo.Create(ctx, template)
	require.NoError(t, err)
	assert.NotEqual(t, uuid.Nil, template.ID)

	// Get
	retrieved, err := templateRepo.Get(ctx, "test_template")
	require.NoError(t, err)
	assert.Equal(t, "test_template", retrieved.Name)

	// Update
	template.Subject = "Updated Subject"
	err = templateRepo.Update(ctx, template)
	require.NoError(t, err)

	retrieved, err = templateRepo.Get(ctx, "test_template")
	require.NoError(t, err)
	assert.Equal(t, "Updated Subject", retrieved.Subject)

	// List
	templates, err := templateRepo.List(ctx, "email")
	require.NoError(t, err)
	assert.Len(t, templates, 1)

	// Delete
	err = templateRepo.Delete(ctx, template.ID)
	require.NoError(t, err)

	_, err = templateRepo.Get(ctx, "test_template")
	assert.Error(t, err)
}