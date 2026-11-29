package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/bhukkad/admin-go/internal/model"
	"github.com/bhukkad/platform-go/v2/database"
	"github.com/google/uuid"
)

type AdminRepository struct {
	db *database.Pool
}

func NewAdminRepository(db *database.Pool) *AdminRepository {
	return &AdminRepository{db: db}
}

func (r *AdminRepository) CreateAdminUser(ctx context.Context, user *model.AdminUser) error {
	query := `INSERT INTO admin_users (id, email, username, password_hash, first_name, last_name, role, permissions, is_active, created_at, updated_at) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)`
	_, err := r.db.Exec(ctx, query, user.ID, user.Email, user.Username, user.PasswordHash, user.FirstName, user.LastName, user.Role, user.Permissions, user.IsActive, user.CreatedAt, user.UpdatedAt)
	return err
}

func (r *AdminRepository) GetAdminUserByID(ctx context.Context, id uuid.UUID) (*model.AdminUser, error) {
	query := `SELECT id, email, username, password_hash, first_name, last_name, role, permissions, is_active, last_login_at, created_at, updated_at FROM admin_users WHERE id = $1`
	
	var user model.AdminUser
	err := r.db.QueryRow(ctx, query, id).Scan(&user.ID, &user.Email, &user.Username, &user.PasswordHash, &user.FirstName, &user.LastName, &user.Role, &user.Permissions, &user.IsActive, &user.LastLoginAt, &user.CreatedAt, &user.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *AdminRepository) GetAdminUserByEmail(ctx context.Context, email string) (*model.AdminUser, error) {
	query := `SELECT id, email, username, password_hash, first_name, last_name, role, permissions, is_active, last_login_at, created_at, updated_at FROM admin_users WHERE email = $1`
	
	var user model.AdminUser
	err := r.db.QueryRow(ctx, query, email).Scan(&user.ID, &user.Email, &user.Username, &user.PasswordHash, &user.FirstName, &user.LastName, &user.Role, &user.Permissions, &user.IsActive, &user.LastLoginAt, &user.CreatedAt, &user.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

type AuditRepository struct {
	db *database.Pool
}

func NewAuditRepository(db *database.Pool) *AuditRepository {
	return &AuditRepository{db: db}
}

func (r *AuditRepository) CreateAuditLog(ctx context.Context, log *model.AuditLog) error {
	query := `INSERT INTO audit_logs (id, admin_user_id, action, entity_type, entity_id, old_values, new_values, ip_address, user_agent, created_at) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`
	_, err := r.db.Exec(ctx, query, log.ID, log.AdminUserID, log.Action, log.EntityType, log.EntityID, log.OldValues, log.NewValues, log.IPAddress, log.UserAgent, log.CreatedAt)
	return err
}

func (r *AuditRepository) GetAuditLogs(ctx context.Context, filter model.AdminSearchFilter) ([]*model.AuditLog, int64, error) {
	query := `SELECT id, admin_user_id, action, entity_type, entity_id, old_values, new_values, ip_address, user_agent, created_at FROM audit_logs WHERE 1=1`
	
	args := []interface{}{}
	argCount := 0

	if filter.Query != "" {
		argCount++
		query += fmt.Sprintf(" AND (action ILIKE $%d OR entity_type ILIKE $%d)", argCount, argCount)
		args = append(args, "%"+filter.Query+"%")
	}

	if filter.UserID != nil {
		argCount++
		query += fmt.Sprintf(" AND admin_user_id = $%d", argCount)
		args = append(args, *filter.UserID)
	}

	if filter.Status != nil {
		argCount++
		query += fmt.Sprintf(" AND action = $%d", argCount)
		args = append(args, *filter.Status)
	}

	query += " ORDER BY created_at DESC"
	
	argCount++
	query += fmt.Sprintf(" LIMIT $%d", argCount)
	args = append(args, filter.PageSize)

	argCount++
	query += fmt.Sprintf(" OFFSET $%d", argCount)
	args = append(args, (filter.Page-1)*filter.PageSize)

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var logs []*model.AuditLog
	for rows.Next() {
		var log model.AuditLog
		err := rows.Scan(&log.ID, &log.AdminUserID, &log.Action, &log.EntityType, &log.EntityID, &log.OldValues, &log.NewValues, &log.IPAddress, &log.UserAgent, &log.CreatedAt)
		if err != nil {
			return nil, 0, err
		}
		logs = append(logs, &log)
	}

	var total int64
	r.db.QueryRow(context.Background(), `SELECT COUNT(*) FROM audit_logs`).Scan(&total)

	return logs, total, rows.Err()
}

type ConfigRepository struct {
	db *database.Pool
}

func NewConfigRepository(db *database.Pool) *ConfigRepository {
	return &ConfigRepository{db: db}
}

func (r *ConfigRepository) CreateConfig(ctx context.Context, config *model.SystemConfig) error {
	query := `INSERT INTO system_configs (id, key, value, type, category, description, is_public, is_editable, created_at, updated_at) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`
	_, err := r.db.Exec(ctx, query, config.ID, config.Key, config.Value, config.Type, config.Category, config.Description, config.IsPublic, config.IsEditable, config.CreatedAt, config.UpdatedAt)
	return err
}

func (r *ConfigRepository) GetConfig(ctx context.Context, key string) (*model.SystemConfig, error) {
	query := `SELECT id, key, value, type, category, description, is_public, is_editable, created_at, updated_at FROM system_configs WHERE key = $1`
	
	var config model.SystemConfig
	err := r.db.QueryRow(ctx, query, key).Scan(&config.ID, &config.Key, &config.Value, &config.Type, &config.Category, &config.Description, &config.IsPublic, &config.IsEditable, &config.CreatedAt, &config.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &config, nil
}

func (r *ConfigRepository) GetConfigs(ctx context.Context, filter model.AdminSearchFilter) ([]*model.SystemConfig, int64, error) {
	query := `SELECT id, key, value, type, category, description, is_public, is_editable, created_at, updated_at FROM system_configs WHERE 1=1`
	
	args := []interface{}{}
	argCount := 0

	if filter.Query != "" {
		query += fmt.Sprintf(" AND (key ILIKE $%d OR value ILIKE $%d)", argCount+1, argCount+1)
		args = append(args, "%"+filter.Query+"%")
		argCount++
	}

	query += " ORDER BY key ASC"
	
	argCount++
	query += fmt.Sprintf(" LIMIT $%d", argCount)
	args = append(args, filter.PageSize)

	argCount++
	query += fmt.Sprintf(" OFFSET $%d", argCount)
	args = append(args, (filter.Page-1)*filter.PageSize)

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var configs []*model.SystemConfig
	for rows.Next() {
		var config model.SystemConfig
		err := rows.Scan(&config.ID, &config.Key, &config.Value, &config.Type, &config.Category, &config.Description, &config.IsPublic, &config.IsEditable, &config.CreatedAt, &config.UpdatedAt)
		if err != nil {
			return nil, 0, err
		}
		configs = append(configs, &config)
	}

	var total int64
	r.db.QueryRow(context.Background(), `SELECT COUNT(*) FROM system_configs`).Scan(&total)

	return configs, total, rows.Err()
}

func (r *ConfigRepository) UpdateConfig(ctx context.Context, config *model.SystemConfig) error {
	query := `UPDATE system_configs SET value = $2, type = $3, category = $4, description = $5, is_public = $6, is_editable = $7, updated_at = $8 WHERE key = $1`
	_, err := r.db.Exec(ctx, query, config.Key, config.Value, config.Type, config.Category, config.Description, config.IsPublic, config.IsEditable, config.UpdatedAt)
	return err
}

type FeatureFlagRepository struct {
	db *database.Pool
}

func NewFeatureFlagRepository(db *database.Pool) *FeatureFlagRepository {
	return &FeatureFlagRepository{db: db}
}

func (r *FeatureFlagRepository) CreateFeatureFlag(ctx context.Context, flag *model.FeatureFlag) error {
	query := `INSERT INTO feature_flags (id, key, name, description, enabled, rules, rollout_pct, created_at, updated_at, created_by) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`
	_, err := r.db.Exec(ctx, query, flag.ID, flag.Key, flag.Name, flag.Description, flag.Enabled, flag.Rules, flag.RolloutPct, flag.CreatedAt, flag.UpdatedAt, flag.CreatedBy)
	return err
}

func (r *FeatureFlagRepository) GetFeatureFlag(ctx context.Context, key string) (*model.FeatureFlag, error) {
	query := `SELECT id, key, name, description, enabled, rules, rollout_pct, created_at, updated_at, created_by FROM feature_flags WHERE key = $1`
	
	var flag model.FeatureFlag
	err := r.db.QueryRow(ctx, query, key).Scan(&flag.ID, &flag.Key, &flag.Name, &flag.Description, &flag.Enabled, &flag.Rules, &flag.RolloutPct, &flag.CreatedAt, &flag.UpdatedAt, &flag.CreatedBy)
	if err != nil {
		return nil, err
	}
	return &flag, nil
}

func (r *FeatureFlagRepository) GetFeatureFlags(ctx context.Context, filter model.AdminSearchFilter) ([]*model.FeatureFlag, int64, error) {
	query := `SELECT id, key, name, description, enabled, rules, rollout_pct, created_at, updated_at, created_by FROM feature_flags WHERE 1=1`
	
	args := []interface{}{}
	argCount := 0

	if filter.Query != "" {
		argCount++
		query += fmt.Sprintf(" AND (key ILIKE $%d OR name ILIKE $%d)", argCount, argCount)
		args = append(args, "%"+filter.Query+"%")
	}

	query += " ORDER BY key ASC"
	
	argCount++
	query += fmt.Sprintf(" LIMIT $%d", argCount)
	args = append(args, filter.PageSize)

	argCount++
	query += fmt.Sprintf(" OFFSET $%d", argCount)
	args = append(args, (filter.Page-1)*filter.PageSize)

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var flags []*model.FeatureFlag
	for rows.Next() {
		var flag model.FeatureFlag
		err := rows.Scan(&flag.ID, &flag.Key, &flag.Name, &flag.Description, &flag.Enabled, &flag.Rules, &flag.RolloutPct, &flag.CreatedAt, &flag.UpdatedAt, &flag.CreatedBy)
		if err != nil {
			return nil, 0, err
		}
		flags = append(flags, &flag)
	}

	var total int64
	r.db.QueryRow(context.Background(), `SELECT COUNT(*) FROM feature_flags`).Scan(&total)

	return flags, total, rows.Err()
}

func (r *FeatureFlagRepository) UpdateFeatureFlag(ctx context.Context, flag *model.FeatureFlag) error {
	query := `UPDATE feature_flags SET name = $2, description = $3, enabled = $4, rules = $5, rollout_pct = $6, updated_at = $7 WHERE key = $1`
	_, err := r.db.Exec(ctx, query, flag.Key, flag.Name, flag.Description, flag.Enabled, flag.Rules, flag.RolloutPct, flag.UpdatedAt)
	return err
}

type ModerationRepository struct {
	db *database.Pool
}

func NewModerationRepository(db *database.Pool) *ModerationRepository {
	return &ModerationRepository{db: db}
}

func (r *ModerationRepository) CreateRestaurantModeration(ctx context.Context, mod *model.RestaurantModeration) error {
	query := `INSERT INTO restaurant_moderations (id, restaurant_id, status, reason, moderator_id, reviewed_at, notes, created_at, updated_at) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`
	_, err := r.db.Exec(ctx, query, mod.ID, mod.RestaurantID, mod.Status, mod.Reason, mod.ModeratorID, mod.ReviewedAt, mod.Notes, mod.CreatedAt, mod.UpdatedAt)
	return err
}

func (r *ModerationRepository) GetRestaurantModeration(ctx context.Context, restaurantID uuid.UUID) (*model.RestaurantModeration, error) {
	query := `SELECT id, restaurant_id, status, reason, moderator_id, reviewed_at, notes, created_at, updated_at FROM restaurant_moderations WHERE restaurant_id = $1`
	
	var mod model.RestaurantModeration
	err := r.db.QueryRow(ctx, query, restaurantID).Scan(&mod.ID, &mod.RestaurantID, &mod.Status, &mod.Reason, &mod.ModeratorID, &mod.ReviewedAt, &mod.Notes, &mod.CreatedAt, &mod.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &mod, nil
}

func (r *ModerationRepository) UpdateRestaurantModeration(ctx context.Context, mod *model.RestaurantModeration) error {
	query := `UPDATE restaurant_moderations SET status = $2, reason = $3, moderator_id = $4, reviewed_at = $5, notes = $6, updated_at = $7 WHERE id = $1`
	_, err := r.db.Exec(ctx, query, mod.ID, mod.Status, mod.Reason, mod.ModeratorID, mod.ReviewedAt, mod.Notes, mod.UpdatedAt)
	return err
}

func (r *ModerationRepository) CreateUserModeration(ctx context.Context, mod *model.UserModeration) error {
	query := `INSERT INTO user_moderations (id, user_id, action, reason, moderator_id, expires_at, created_at, updated_at) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`
	_, err := r.db.Exec(ctx, query, mod.ID, mod.UserID, mod.Action, mod.Reason, mod.ModeratorID, mod.ExpiresAt, mod.CreatedAt, mod.UpdatedAt)
	return err
}

func (r *ModerationRepository) GetUserModeration(ctx context.Context, userID uuid.UUID) ([]*model.UserModeration, error) {
	query := `SELECT id, user_id, action, reason, moderator_id, expires_at, created_at, updated_at FROM user_moderations WHERE user_id = $1 ORDER BY created_at DESC`
	
	rows, err := r.db.Query(context.Background(), query, uuid.UUID{})
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var mods []*model.UserModeration
	for rows.Next() {
		var mod model.UserModeration
		err := rows.Scan(&mod.ID, &mod.UserID, &mod.Action, &mod.Reason, &mod.ModeratorID, &mod.ExpiresAt, &mod.CreatedAt, &mod.UpdatedAt)
		if err != nil {
			return nil, err
		}
		mods = append(mods, &mod)
	}
	return mods, rows.Err()
}

type AnalyticsRepository struct {
	db *database.Pool
}

func NewAnalyticsRepository(db *database.Pool) *AnalyticsRepository {
	return &AnalyticsRepository{db: db}
}

func (r *AnalyticsRepository) CreateRevenueReport(ctx context.Context, report *model.RevenueReport) error {
	query := `INSERT INTO revenue_reports (id, period, period_start, period_end, total_orders, total_revenue, avg_order_value, new_users, active_users, retention_rate, created_at, updated_at) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)`
	_, err := r.db.Exec(ctx, query, report.ID, report.Period, report.PeriodStart, report.PeriodEnd, report.TotalOrders, report.TotalRevenue, report.AvgOrderValue, report.NewUsers, report.ActiveUsers, report.RetentionRate, report.CreatedAt, report.UpdatedAt)
	return err
}

func (r *AnalyticsRepository) GetRevenueReports(ctx context.Context, filter model.AdminSearchFilter) ([]*model.RevenueReport, int64, error) {
	query := `SELECT id, period, period_start, period_end, total_orders, total_revenue, avg_order_value, new_users, active_users, retention_rate, created_at, updated_at FROM revenue_reports WHERE 1=1 ORDER BY period_start DESC`
	
	rows, err := r.db.Query(context.Background(), query)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var reports []*model.RevenueReport
	for rows.Next() {
		var report model.RevenueReport
		err := rows.Scan(&report.ID, &report.Period, &report.PeriodStart, &report.PeriodEnd, &report.TotalOrders, &report.TotalRevenue, &report.AvgOrderValue, &report.NewUsers, &report.ActiveUsers, &report.RetentionRate, &report.CreatedAt, &report.UpdatedAt)
		if err != nil {
			return nil, 0, err
		}
		reports = append(reports, &report)
	}

	var total int64
	return reports, total, rows.Err()
}

func (r *AnalyticsRepository) CreateRestaurantPerformance(ctx context.Context, perf *model.RestaurantPerformance) error {
	query := `INSERT INTO restaurant_performances (id, restaurant_id, period, period_start, period_end, total_orders, total_revenue, avg_order_value, avg_rating, review_count, prep_time_avg, delivery_time_avg, created_at, updated_at) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)`
	_, err := r.db.Exec(ctx, query, perf.ID, perf.RestaurantID, perf.Period, perf.PeriodStart, perf.PeriodEnd, perf.TotalOrders, perf.TotalRevenue, perf.AvgOrderValue, perf.AvgRating, perf.ReviewCount, perf.PrepTimeAvg, perf.DeliveryTimeAvg, perf.CreatedAt, perf.UpdatedAt)
	return err
}

func (r *AnalyticsRepository) GetSystemHealth(ctx context.Context) ([]*model.SystemHealth, error) {
	query := `SELECT id, service, status, cpu_usage, memory_usage, disk_usage, response_time_ms, error_rate, timestamp, created_at FROM system_health ORDER BY timestamp DESC LIMIT 100`
	
	rows, err := r.db.Query(context.Background(), query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var health []*model.SystemHealth
	for rows.Next() {
		var h model.SystemHealth
		err := rows.Scan(&h.ID, &h.Service, &h.Status, &h.CPUUsage, &h.MemoryUsage, &h.DiskUsage, &h.ResponseTimeMs, &h.ErrorRate, &h.Timestamp, &h.CreatedAt)
		if err != nil {
			return nil, err
		}
		health = append(health, &h)
	}
	return health, rows.Err()
}

// ============================================================================
// Dead Letter Queue Repository
// ============================================================================

const dlqEntryColumns = `id, queue_name, message_id, payload, headers, error_message, error_code, retry_count, max_retries, status, last_error, next_retry_at, original_queue, original_message, created_at, updated_at, resolved_at, resolved_by, resolution_notes`

type DLQRepository struct {
	db *database.Pool
}

func NewDLQRepository(db *database.Pool) *DLQRepository {
	return &DLQRepository{db: db}
}

func (r *DLQRepository) CreateDLQEntry(ctx context.Context, entry *model.DLQEntry) error {
	query := `
		INSERT INTO dlq_entries (id, queue_name, message_id, payload, headers, error_message, error_code, retry_count, max_retries, status, last_error, next_retry_at, original_queue, original_message, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16)
	`
	_, err := r.db.Exec(ctx, query,
		entry.ID, entry.QueueName, entry.MessageID, entry.Payload, entry.Headers,
		entry.ErrorMessage, entry.ErrorCode, entry.RetryCount, entry.MaxRetries,
		entry.Status, entry.LastError, entry.NextRetryAt, entry.OriginalQueue,
		entry.OriginalMessage, entry.CreatedAt, entry.UpdatedAt,
	)
	return err
}

func (r *DLQRepository) GetDLQEntry(ctx context.Context, id uuid.UUID) (*model.DLQEntry, error) {
	query := `SELECT ` + dlqEntryColumns + ` FROM dlq_entries WHERE id = $1`
	var entry model.DLQEntry
	err := r.db.QueryRow(ctx, query, id).Scan(
		&entry.ID, &entry.QueueName, &entry.MessageID, &entry.Payload, &entry.Headers,
		&entry.ErrorMessage, &entry.ErrorCode, &entry.RetryCount, &entry.MaxRetries,
		&entry.Status, &entry.LastError, &entry.NextRetryAt, &entry.OriginalQueue,
		&entry.OriginalMessage, &entry.CreatedAt, &entry.UpdatedAt, &entry.ResolvedAt, &entry.ResolvedBy, &entry.ResolutionNotes,
	)
	if err != nil {
		return nil, err
	}
	return &entry, nil
}

func (r *DLQRepository) ListDLQEntries(ctx context.Context, filter model.DLQFilter) ([]*model.DLQEntry, int64, error) {
	page, pageSize := normalizePagination(filter.Page, filter.PageSize)

	where := []string{"1=1"}
	args := []interface{}{}
	argCount := 0

	if filter.QueueName != nil {
		argCount++
		where = append(where, fmt.Sprintf("queue_name = $%d", argCount))
		args = append(args, *filter.QueueName)
	}
	if filter.Status != nil {
		argCount++
		where = append(where, fmt.Sprintf("status = $%d", argCount))
		args = append(args, *filter.Status)
	}

	whereClause := strings.Join(where, " AND ")

	var total int64
	countQuery := fmt.Sprintf(`SELECT COUNT(*) FROM dlq_entries WHERE %s`, whereClause)
	err := r.db.QueryRow(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	query := fmt.Sprintf(
		`SELECT %s FROM dlq_entries WHERE %s ORDER BY created_at DESC LIMIT $%d OFFSET $%d`,
		dlqEntryColumns, whereClause, argCount+1, argCount+2,
	)
	args = append(args, pageSize, (page-1)*pageSize)

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var entries []*model.DLQEntry
	for rows.Next() {
		var entry model.DLQEntry
		err := rows.Scan(
			&entry.ID, &entry.QueueName, &entry.MessageID, &entry.Payload, &entry.Headers,
			&entry.ErrorMessage, &entry.ErrorCode, &entry.RetryCount, &entry.MaxRetries,
			&entry.Status, &entry.LastError, &entry.NextRetryAt, &entry.OriginalQueue,
			&entry.OriginalMessage, &entry.CreatedAt, &entry.UpdatedAt, &entry.ResolvedAt, &entry.ResolvedBy, &entry.ResolutionNotes,
		)
		if err != nil {
			return nil, 0, err
		}
		entries = append(entries, &entry)
	}

	return entries, total, rows.Err()
}

func (r *DLQRepository) UpdateDLQEntry(ctx context.Context, entry *model.DLQEntry) error {
	query := `
		UPDATE dlq_entries SET
			retry_count = $2, max_retries = $3, status = $4, last_error = $5,
			next_retry_at = $6, updated_at = $7,
			resolved_at = $8, resolved_by = $9, resolution_notes = $10
		WHERE id = $1
	`
	_, err := r.db.Exec(ctx, query,
		entry.ID, entry.RetryCount, entry.MaxRetries, entry.Status,
		entry.LastError, entry.NextRetryAt,
		time.Now(), entry.ResolvedAt, entry.ResolvedBy, entry.ResolutionNotes,
	)
	return err
}

func (r *DLQRepository) IncrementRetryCount(ctx context.Context, id uuid.UUID) error {
	query := `UPDATE dlq_entries SET retry_count = retry_count + 1, updated_at = $1 WHERE id = $2`
	_, err := r.db.Exec(ctx, query, time.Now(), id)
	return err
}

func (r *DLQRepository) SetNextRetryAt(ctx context.Context, id uuid.UUID, nextRetryAt time.Time) error {
	query := `UPDATE dlq_entries SET next_retry_at = $1, updated_at = $2 WHERE id = $3`
	_, err := r.db.Exec(ctx, query, nextRetryAt, time.Now(), id)
	return err
}

// ============================================================================
// GDPR Repository
// ============================================================================

const gdprRequestColumns = `id, request_type, customer_id, email, status, requested_at, processed_at, completed_at, data_provided, notes, rejection_reason, created_at, updated_at`

type GDPRRepository struct {
	db *database.Pool
}

func NewGDPRRepository(db *database.Pool) *GDPRRepository {
	return &GDPRRepository{db: db}
}

func (r *GDPRRepository) CreateGDPRRequest(ctx context.Context, req *model.GDPRRequest) error {
	query := `
		INSERT INTO gdpr_requests (id, request_type, customer_id, email, status, requested_at, processed_at, completed_at, data_provided, notes, rejection_reason, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
	`
	_, err := r.db.Exec(ctx, query,
		req.ID, req.RequestType, req.CustomerID, req.Email, req.Status,
		req.RequestedAt, req.ProcessedAt, req.CompletedAt, req.DataProvided,
		req.Notes, req.RejectionReason, req.CreatedAt, req.UpdatedAt,
	)
	return err
}

func (r *GDPRRepository) GetGDPRRequest(ctx context.Context, id uuid.UUID) (*model.GDPRRequest, error) {
	query := `SELECT ` + gdprRequestColumns + ` FROM gdpr_requests WHERE id = $1`
	var req model.GDPRRequest
	err := r.db.QueryRow(ctx, query, id).Scan(
		&req.ID, &req.RequestType, &req.CustomerID, &req.Email, &req.Status,
		&req.RequestedAt, &req.ProcessedAt, &req.CompletedAt, &req.DataProvided,
		&req.Notes, &req.RejectionReason, &req.CreatedAt, &req.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &req, nil
}

func (r *GDPRRepository) ListGDPRRequests(ctx context.Context, filter model.GDPRRequestFilter) ([]*model.GDPRRequest, int64, error) {
	page, pageSize := normalizePagination(filter.Page, filter.PageSize)

	where := []string{"1=1"}
	args := []interface{}{}
	argCount := 0

	if filter.RequestType != nil {
		argCount++
		where = append(where, fmt.Sprintf("request_type = $%d", argCount))
		args = append(args, *filter.RequestType)
	}
	if filter.Status != nil {
		argCount++
		where = append(where, fmt.Sprintf("status = $%d", argCount))
		args = append(args, *filter.Status)
	}
	if filter.CustomerID != nil {
		argCount++
		where = append(where, fmt.Sprintf("customer_id = $%d", argCount))
		args = append(args, *filter.CustomerID)
	}

	whereClause := strings.Join(where, " AND ")

	var total int64
	countQuery := fmt.Sprintf(`SELECT COUNT(*) FROM gdpr_requests WHERE %s`, whereClause)
	err := r.db.QueryRow(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	query := fmt.Sprintf(
		`SELECT %s FROM gdpr_requests WHERE %s ORDER BY requested_at DESC LIMIT $%d OFFSET $%d`,
		gdprRequestColumns, whereClause, argCount+1, argCount+2,
	)
	args = append(args, pageSize, (page-1)*pageSize)

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var requests []*model.GDPRRequest
	for rows.Next() {
		var req model.GDPRRequest
		err := rows.Scan(
			&req.ID, &req.RequestType, &req.CustomerID, &req.Email, &req.Status,
			&req.RequestedAt, &req.ProcessedAt, &req.CompletedAt, &req.DataProvided,
			&req.Notes, &req.RejectionReason, &req.CreatedAt, &req.UpdatedAt,
		)
		if err != nil {
			return nil, 0, err
		}
		requests = append(requests, &req)
	}

	return requests, total, rows.Err()
}

func (r *GDPRRepository) UpdateGDPRRequest(ctx context.Context, req *model.GDPRRequest) error {
	query := `
		UPDATE gdpr_requests SET
			request_type = $2, customer_id = $3, email = $4, status = $5,
			requested_at = $6, processed_at = $7, completed_at = $8,
			data_provided = $9, notes = $10, rejection_reason = $11, updated_at = $12
		WHERE id = $1
	`
	_, err := r.db.Exec(ctx, query,
		req.ID, req.RequestType, req.CustomerID, req.Email, req.Status,
		req.RequestedAt, req.ProcessedAt, req.CompletedAt, req.DataProvided,
		req.Notes, req.RejectionReason, time.Now(),
	)
	return err
}

const gdprRetentionPolicyColumns = `id, entity_type, retention_days, description, is_active, created_by, created_at, updated_at`

func (r *GDPRRepository) CreateRetentionPolicy(ctx context.Context, policy *model.GDPRRetentionPolicy) error {
	query := `
		INSERT INTO gdpr_retention_policies (id, entity_type, retention_days, description, is_active, created_by, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`
	_, err := r.db.Exec(ctx, query,
		policy.ID, policy.EntityType, policy.RetentionDays, policy.Description,
		policy.IsActive, policy.CreatedBy, policy.CreatedAt, policy.UpdatedAt,
	)
	return err
}

func (r *GDPRRepository) GetRetentionPolicy(ctx context.Context, id uuid.UUID) (*model.GDPRRetentionPolicy, error) {
	query := `SELECT ` + gdprRetentionPolicyColumns + ` FROM gdpr_retention_policies WHERE id = $1`
	var policy model.GDPRRetentionPolicy
	err := r.db.QueryRow(ctx, query, id).Scan(
		&policy.ID, &policy.EntityType, &policy.RetentionDays, &policy.Description,
		&policy.IsActive, &policy.CreatedBy, &policy.CreatedAt, &policy.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &policy, nil
}

func (r *GDPRRepository) ListRetentionPolicies(ctx context.Context, filter model.DataRetentionPolicyFilter) ([]*model.GDPRRetentionPolicy, int64, error) {
	page, pageSize := normalizePagination(filter.Page, filter.PageSize)

	where := []string{"1=1"}
	args := []interface{}{}
	argCount := 0

	if filter.EntityType != nil {
		argCount++
		where = append(where, fmt.Sprintf("entity_type = $%d", argCount))
		args = append(args, *filter.EntityType)
	}
	if filter.IsActive != nil {
		argCount++
		where = append(where, fmt.Sprintf("is_active = $%d", argCount))
		args = append(args, *filter.IsActive)
	}

	whereClause := strings.Join(where, " AND ")

	var total int64
	countQuery := fmt.Sprintf(`SELECT COUNT(*) FROM gdpr_retention_policies WHERE %s`, whereClause)
	err := r.db.QueryRow(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	query := fmt.Sprintf(
		`SELECT %s FROM gdpr_retention_policies WHERE %s ORDER BY created_at DESC LIMIT $%d OFFSET $%d`,
		gdprRetentionPolicyColumns, whereClause, argCount+1, argCount+2,
	)
	args = append(args, pageSize, (page-1)*pageSize)

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var policies []*model.GDPRRetentionPolicy
	for rows.Next() {
		var policy model.GDPRRetentionPolicy
		err := rows.Scan(
			&policy.ID, &policy.EntityType, &policy.RetentionDays, &policy.Description,
			&policy.IsActive, &policy.CreatedBy, &policy.CreatedAt, &policy.UpdatedAt,
		)
		if err != nil {
			return nil, 0, err
		}
		policies = append(policies, &policy)
	}

	return policies, total, rows.Err()
}

func (r *GDPRRepository) UpdateRetentionPolicy(ctx context.Context, policy *model.GDPRRetentionPolicy) error {
	query := `
		UPDATE gdpr_retention_policies SET
			entity_type = $2, retention_days = $3, description = $4,
			is_active = $5, updated_at = $6
		WHERE id = $1
	`
	_, err := r.db.Exec(ctx, query,
		policy.ID, policy.EntityType, policy.RetentionDays, policy.Description,
		policy.IsActive, time.Now(),
	)
	return err
}

const dataExportJobColumns = `id, gdpr_request_id, entity_type, format, status, file_path, file_size, record_count, error_message, started_at, completed_at, created_at, updated_at`

func (r *GDPRRepository) CreateDataExportJob(ctx context.Context, job *model.DataExportJob) error {
	query := `
		INSERT INTO data_export_jobs (id, gdpr_request_id, entity_type, format, status, file_path, file_size, record_count, error_message, started_at, completed_at, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
	`
	_, err := r.db.Exec(ctx, query,
		job.ID, job.GDPRRequestID, job.EntityType, job.Format, job.Status,
		job.FilePath, job.FileSize, job.RecordCount, job.ErrorMessage,
		job.StartedAt, job.CompletedAt, job.CreatedAt, job.UpdatedAt,
	)
	return err
}

func (r *GDPRRepository) GetDataExportJob(ctx context.Context, id uuid.UUID) (*model.DataExportJob, error) {
	query := `SELECT ` + dataExportJobColumns + ` FROM data_export_jobs WHERE id = $1`
	var job model.DataExportJob
	err := r.db.QueryRow(ctx, query, id).Scan(
		&job.ID, &job.GDPRRequestID, &job.EntityType, &job.Format, &job.Status,
		&job.FilePath, &job.FileSize, &job.RecordCount, &job.ErrorMessage,
		&job.StartedAt, &job.CompletedAt, &job.CreatedAt, &job.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &job, nil
}

func (r *GDPRRepository) ListDataExportJobs(ctx context.Context, filter model.DataExportJobFilter) ([]*model.DataExportJob, int64, error) {
	page, pageSize := normalizePagination(filter.Page, filter.PageSize)

	where := []string{"1=1"}
	args := []interface{}{}
	argCount := 0

	if filter.EntityType != nil {
		argCount++
		where = append(where, fmt.Sprintf("entity_type = $%d", argCount))
		args = append(args, *filter.EntityType)
	}
	if filter.Status != nil {
		argCount++
		where = append(where, fmt.Sprintf("status = $%d", argCount))
		args = append(args, *filter.Status)
	}

	whereClause := strings.Join(where, " AND ")

	var total int64
	countQuery := fmt.Sprintf(`SELECT COUNT(*) FROM data_export_jobs WHERE %s`, whereClause)
	err := r.db.QueryRow(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	query := fmt.Sprintf(
		`SELECT %s FROM data_export_jobs WHERE %s ORDER BY created_at DESC LIMIT $%d OFFSET $%d`,
		dataExportJobColumns, whereClause, argCount+1, argCount+2,
	)
	args = append(args, pageSize, (page-1)*pageSize)

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var jobs []*model.DataExportJob
	for rows.Next() {
		var job model.DataExportJob
		err := rows.Scan(
			&job.ID, &job.GDPRRequestID, &job.EntityType, &job.Format, &job.Status,
			&job.FilePath, &job.FileSize, &job.RecordCount, &job.ErrorMessage,
			&job.StartedAt, &job.CompletedAt, &job.CreatedAt, &job.UpdatedAt,
		)
		if err != nil {
			return nil, 0, err
		}
		jobs = append(jobs, &job)
	}

	return jobs, total, rows.Err()
}

func (r *GDPRRepository) UpdateDataExportJob(ctx context.Context, job *model.DataExportJob) error {
	query := `
		UPDATE data_export_jobs SET
			entity_type = $2, format = $3, status = $4, file_path = $5,
			file_size = $6, record_count = $7, error_message = $8,
			started_at = $9, completed_at = $10, updated_at = $11
		WHERE id = $1
	`
	_, err := r.db.Exec(ctx, query,
		job.ID, job.EntityType, job.Format, job.Status, job.FilePath,
		job.FileSize, job.RecordCount, job.ErrorMessage,
		job.StartedAt, job.CompletedAt, time.Now(),
	)
	return err
}

// ============================================================================
// Experiment Assignment Repository
// ============================================================================

const experimentExposureColumns = `id, experiment_key, user_id, variant, bucket, created_at`

type ExperimentAssignmentRepository struct {
	db *database.Pool
}

func NewExperimentAssignmentRepository(db *database.Pool) *ExperimentAssignmentRepository {
	return &ExperimentAssignmentRepository{db: db}
}

func (r *ExperimentAssignmentRepository) CreateExperimentExposure(ctx context.Context, exposure *model.ExperimentExposure) error {
	query := `
		INSERT INTO experiment_exposures (id, experiment_key, user_id, variant, bucket, created_at)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (experiment_key, user_id) DO NOTHING
	`
	_, err := r.db.Exec(ctx, query,
		exposure.ID, exposure.ExperimentKey, exposure.UserID,
		exposure.Variant, exposure.Bucket, exposure.CreatedAt,
	)
	return err
}

func (r *ExperimentAssignmentRepository) GetExperimentExposure(ctx context.Context, experimentKey string, userID uuid.UUID) (*model.ExperimentExposure, error) {
	query := `SELECT ` + experimentExposureColumns + ` FROM experiment_exposures WHERE experiment_key = $1 AND user_id = $2`
	var exposure model.ExperimentExposure
	err := r.db.QueryRow(ctx, query, experimentKey, userID).Scan(
		&exposure.ID, &exposure.ExperimentKey, &exposure.UserID,
		&exposure.Variant, &exposure.Bucket, &exposure.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &exposure, nil
}

func (r *ExperimentAssignmentRepository) GetExposureCounts(ctx context.Context, experimentKey string) (map[string]int64, error) {
	query := `SELECT variant, COUNT(*) FROM experiment_exposures WHERE experiment_key = $1 GROUP BY variant`
	rows, err := r.db.Query(ctx, query, experimentKey)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	counts := make(map[string]int64)
	for rows.Next() {
		var variant string
		var count int64
		if err := rows.Scan(&variant, &count); err != nil {
			return nil, err
		}
		counts[variant] = count
	}
	return counts, rows.Err()
}

// ============================================================================
// Experiment Repository
// ============================================================================

const experimentColumns = `id, key, name, description, status, variants, start_date, end_date, created_at, updated_at`

const tenantMeteringColumns = `id, tenant_id, metric, count, timestamp, created_at`

type ExperimentRepository struct {
	db *database.Pool
}

func NewExperimentRepository(db *database.Pool) *ExperimentRepository {
	return &ExperimentRepository{db: db}
}

func (r *ExperimentRepository) CreateExperiment(ctx context.Context, exp *model.Experiment) error {
	query := `
		INSERT INTO experiments (id, key, name, description, status, variants, start_date, end_date, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
	`
	variantsJSON, _ := json.Marshal(exp.Variants)
	_, err := r.db.Exec(ctx, query,
		exp.ID, exp.Key, exp.Name, exp.Description, exp.Status,
		variantsJSON, exp.StartDate, exp.EndDate, exp.CreatedAt, exp.UpdatedAt,
	)
	return err
}

func (r *ExperimentRepository) GetExperimentByKey(ctx context.Context, key string) (*model.Experiment, error) {
	query := `SELECT ` + experimentColumns + ` FROM experiments WHERE key = $1`
	var exp model.Experiment
	var variantsJSON []byte
	err := r.db.QueryRow(ctx, query, key).Scan(
		&exp.ID, &exp.Key, &exp.Name, &exp.Description, &exp.Status,
		&variantsJSON, &exp.StartDate, &exp.EndDate, &exp.CreatedAt, &exp.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	json.Unmarshal(variantsJSON, &exp.Variants)
	return &exp, nil
}

func (r *ExperimentRepository) GetExperimentByID(ctx context.Context, id uuid.UUID) (*model.Experiment, error) {
	query := `SELECT ` + experimentColumns + ` FROM experiments WHERE id = $1`
	var exp model.Experiment
	var variantsJSON []byte
	err := r.db.QueryRow(ctx, query, id).Scan(
		&exp.ID, &exp.Key, &exp.Name, &exp.Description, &exp.Status,
		&variantsJSON, &exp.StartDate, &exp.EndDate, &exp.CreatedAt, &exp.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	json.Unmarshal(variantsJSON, &exp.Variants)
	return &exp, nil
}

func (r *ExperimentRepository) ListExperiments(ctx context.Context, filter model.ExperimentFilter) ([]*model.Experiment, int64, error) {
	page, pageSize := normalizePagination(filter.Page, filter.PageSize)

	where := []string{"1=1"}
	args := []interface{}{}
	argCount := 0

	if filter.Status != nil {
		argCount++
		where = append(where, fmt.Sprintf("status = $%d", argCount))
		args = append(args, *filter.Status)
	}

	whereClause := strings.Join(where, " AND ")

	var total int64
	countQuery := fmt.Sprintf(`SELECT COUNT(*) FROM experiments WHERE %s`, whereClause)
	err := r.db.QueryRow(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	query := fmt.Sprintf(
		`SELECT `+experimentColumns+` FROM experiments WHERE %s ORDER BY created_at DESC LIMIT $%d OFFSET $%d`,
		whereClause, argCount+1, argCount+2,
	)
	args = append(args, pageSize, (page-1)*pageSize)

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var experiments []*model.Experiment
	for rows.Next() {
		var exp model.Experiment
		var variantsJSON []byte
		err := rows.Scan(
			&exp.ID, &exp.Key, &exp.Name, &exp.Description, &exp.Status,
			&variantsJSON, &exp.StartDate, &exp.EndDate, &exp.CreatedAt, &exp.UpdatedAt,
		)
		if err != nil {
			return nil, 0, err
		}
		json.Unmarshal(variantsJSON, &exp.Variants)
		experiments = append(experiments, &exp)
	}

	return experiments, total, rows.Err()
}

func (r *ExperimentRepository) UpdateExperiment(ctx context.Context, exp *model.Experiment) error {
	query := `
		UPDATE experiments SET 
			name = $2, description = $3, status = $4, 
			variants = $5, start_date = $6, end_date = $7, updated_at = $8
		WHERE id = $1
	`
	variantsJSON, _ := json.Marshal(exp.Variants)
	_, err := r.db.Exec(ctx, query,
		exp.ID, exp.Name, exp.Description, exp.Status,
		variantsJSON, exp.StartDate, exp.EndDate, time.Now(),
	)
	return err
}

func (r *ExperimentRepository) DeleteExperiment(ctx context.Context, id uuid.UUID) error {
	query := `DELETE FROM experiments WHERE id = $1`
	_, err := r.db.Exec(ctx, query, id)
	return err
}

func (r *ExperimentRepository) ListExperimentExposures(ctx context.Context, experimentKey string, limit, offset int) ([]*model.ExperimentExposure, error) {
	query := `SELECT ` + experimentExposureColumns + ` FROM experiment_exposures WHERE experiment_key = $1 ORDER BY created_at DESC LIMIT $2 OFFSET $3`
	rows, err := r.db.Query(ctx, query, experimentKey, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var exposures []*model.ExperimentExposure
	for rows.Next() {
		var exposure model.ExperimentExposure
		err := rows.Scan(&exposure.ID, &exposure.ExperimentKey, &exposure.UserID, &exposure.Variant, &exposure.Bucket, &exposure.CreatedAt)
		if err != nil {
			return nil, err
		}
		exposures = append(exposures, &exposure)
	}
	return exposures, rows.Err()
}

func (r *ExperimentRepository) GetExposureCounts(ctx context.Context, experimentKey string) (map[string]int64, error) {
	query := `SELECT variant, COUNT(*) FROM experiment_exposures WHERE experiment_key = $1 GROUP BY variant`
	rows, err := r.db.Query(ctx, query, experimentKey)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	counts := make(map[string]int64)
	for rows.Next() {
		var variant string
		var count int64
		if err := rows.Scan(&variant, &count); err != nil {
			return nil, err
		}
		counts[variant] = count
	}
	return counts, rows.Err()
}

// ============================================================================
// Tenant Metering Repository
// ============================================================================

type TenantMeteringRepository struct {
	db *database.Pool
}

func NewTenantMeteringRepository(db *database.Pool) *TenantMeteringRepository {
	return &TenantMeteringRepository{db: db}
}

func (r *TenantMeteringRepository) CreateMeteringRecord(ctx context.Context, record *model.TenantMeteringRecord) error {
	query := `
		INSERT INTO tenant_metering (id, tenant_id, metric, count, timestamp, created_at)
		VALUES ($1, $2, $3, $4, $5, $6)
	`
	_, err := r.db.Exec(ctx, query,
		record.ID, record.TenantID, record.Metric, record.Count,
		record.Timestamp, record.CreatedAt,
	)
	return err
}

func (r *TenantMeteringRepository) GetMeteringRecord(ctx context.Context, id uuid.UUID) (*model.TenantMeteringRecord, error) {
	query := `SELECT ` + tenantMeteringColumns + ` FROM tenant_metering WHERE id = $1`
	var record model.TenantMeteringRecord
	err := r.db.QueryRow(ctx, query, id).Scan(
		&record.ID, &record.TenantID, &record.Metric, &record.Count,
		&record.Timestamp, &record.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &record, nil
}

func (r *TenantMeteringRepository) ListMeteringRecords(ctx context.Context, filter model.TenantMeteringFilter) ([]*model.TenantMeteringRecord, int64, error) {
	page, pageSize := normalizePagination(filter.Page, filter.PageSize)

	where := []string{"1=1"}
	args := []interface{}{}
	argCount := 0

	if filter.TenantID != nil {
		argCount++
		where = append(where, fmt.Sprintf("tenant_id = $%d", argCount))
		args = append(args, *filter.TenantID)
	}
	if filter.Metric != nil {
		argCount++
		where = append(where, fmt.Sprintf("metric = $%d", argCount))
		args = append(args, *filter.Metric)
	}

	whereClause := strings.Join(where, " AND ")

	var total int64
	countQuery := fmt.Sprintf(`SELECT COUNT(*) FROM tenant_metering WHERE %s`, whereClause)
	err := r.db.QueryRow(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	query := fmt.Sprintf(
		`SELECT `+tenantMeteringColumns+` FROM tenant_metering WHERE %s ORDER BY timestamp DESC LIMIT $%d OFFSET $%d`,
		whereClause, argCount+1, argCount+2,
	)
	args = append(args, pageSize, (page-1)*pageSize)

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var records []*model.TenantMeteringRecord
	for rows.Next() {
		var record model.TenantMeteringRecord
		err := rows.Scan(
			&record.ID, &record.TenantID, &record.Metric, &record.Count,
			&record.Timestamp, &record.CreatedAt,
		)
		if err != nil {
			return nil, 0, err
		}
		records = append(records, &record)
	}

	return records, total, rows.Err()
}

func (r *TenantMeteringRepository) CheckAndConsumeQuota(ctx context.Context, req *model.TenantQuotaCheckRequest) (*model.TenantQuotaCheckResponse, error) {
	// For now, implement without Redis for simplicity
	// In production, use Redis sorted sets with Lua script
	return &model.TenantQuotaCheckResponse{
		Allowed:   true,
		Current:   0,
		Limit:     req.Limit,
		Remaining: req.Limit,
		WindowMs:  req.WindowMs,
		ResetAt:   time.Now().Add(time.Duration(req.WindowMs) * time.Millisecond).UnixMilli(),
	}, nil
}

// ============================================================================
// Migration Callback Repository
// ============================================================================

const migrationCallbackColumns = `id, event, target, migration_count, migration, version, timestamp, created_at`

type MigrationCallbackRepository struct {
	db *database.Pool
}

func NewMigrationCallbackRepository(db *database.Pool) *MigrationCallbackRepository {
	return &MigrationCallbackRepository{db: db}
}

func (r *MigrationCallbackRepository) CreateMigrationCallback(ctx context.Context, callback *model.MigrationCallbackPayload) error {
	query := `
		INSERT INTO migration_callbacks (id, event, target, migration_count, migration, version, timestamp, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`
	_, err := r.db.Exec(ctx, query,
		callback.ID, callback.Event, callback.Target, callback.MigrationCount,
		callback.Migration, callback.Version, callback.Timestamp, callback.CreatedAt,
	)
	return err
}

func (r *MigrationCallbackRepository) GetMigrationCallback(ctx context.Context, id uuid.UUID) (*model.MigrationCallbackPayload, error) {
	query := `SELECT ` + migrationCallbackColumns + ` FROM migration_callbacks WHERE id = $1`
	var callback model.MigrationCallbackPayload
	err := r.db.QueryRow(ctx, query, id).Scan(
		&callback.ID, &callback.Event, &callback.Target, &callback.MigrationCount,
		&callback.Migration, &callback.Version, &callback.Timestamp, &callback.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &callback, nil
}

func (r *MigrationCallbackRepository) ListMigrationCallbacks(ctx context.Context, filter model.MigrationCallbackFilter) ([]*model.MigrationCallbackPayload, int64, error) {
	page, pageSize := normalizePagination(filter.Page, filter.PageSize)

	where := []string{"1=1"}
	args := []interface{}{}
	argCount := 0

	if filter.Event != nil {
		argCount++
		where = append(where, fmt.Sprintf("event = $%d", argCount))
		args = append(args, *filter.Event)
	}

	whereClause := strings.Join(where, " AND ")

	var total int64
	countQuery := fmt.Sprintf(`SELECT COUNT(*) FROM migration_callbacks WHERE %s`, whereClause)
	err := r.db.QueryRow(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	query := fmt.Sprintf(
		`SELECT %s FROM migration_callbacks WHERE %s ORDER BY timestamp DESC LIMIT $%d OFFSET $%d`,
		migrationCallbackColumns, whereClause, argCount+1, argCount+2,
	)
	args = append(args, pageSize, (page-1)*pageSize)

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var callbacks []*model.MigrationCallbackPayload
	for rows.Next() {
		var callback model.MigrationCallbackPayload
		err := rows.Scan(
			&callback.ID, &callback.Event, &callback.Target, &callback.MigrationCount,
			&callback.Migration, &callback.Version, &callback.Timestamp, &callback.CreatedAt,
		)
		if err != nil {
			return nil, 0, err
		}
		callbacks = append(callbacks, &callback)
	}

	return callbacks, total, rows.Err()
}