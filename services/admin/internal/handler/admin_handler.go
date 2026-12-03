package handler

import (
	"net/http"
	"strconv"
	"time"

	"github.com/bhukkad/admin/internal/model"
	"github.com/bhukkad/admin/internal/service"
	"github.com/bhukkad/platform/auth"
	"github.com/bhukkad/platform/auth/jwt"
	"github.com/bhukkad/platform/observability/tracing"
	"go.opentelemetry.io/otel/trace"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type AdminHandler struct {
	service           *service.AdminService
	authSvc            *auth.AuthService
	metrics            interface{}
	tracer             trace.Tracer
	dlqHandler         *DLQHandler
	gdprHandler        *GDPRHandler
	experimentHandler  *ExperimentHandler
}

func NewAdminHandler(svc *service.AdminService, authSvc *auth.AuthService, metrics interface{}, tracer trace.Tracer) *AdminHandler {
	handler := &AdminHandler{
		service: svc,
		authSvc: authSvc,
		metrics: metrics,
		tracer:  tracer,
	}
	handler.dlqHandler = NewDLQHandler(svc, authSvc, metrics, tracer)
	handler.gdprHandler = NewGDPRHandler(svc, authSvc, metrics, tracer)
	handler.experimentHandler = NewExperimentHandler(svc, authSvc, metrics, tracer)
	return handler
}

func (h *AdminHandler) RegisterRoutes(router fiber.Router) {
	// Public routes
	auth := router.Group("/auth")
	auth.Post("/login", h.Login)

	// Protected routes
	protected := router.Group("")
	// protected.Use(h.authSvc.AuthMiddleware())

	// Admin user management
	adminUsers := protected.Group("/admin/users")
	// adminUsers.Use(h.authSvc.RequireAnyRoleMiddleware("super_admin", "admin"))
	adminUsers.Post("", h.CreateAdminUser)
	adminUsers.Get("", h.ListAdminUsers)
	adminUsers.Get("/:id", h.GetAdminUser)

	// Audit logs
	audit := protected.Group("/audit")
	// audit.Use(h.authSvc.RequireAnyRoleMiddleware("super_admin", "admin"))
	audit.Get("", h.GetAuditLogs)

	// System configs
	configs := protected.Group("/configs")
	// configs.Use(h.authSvc.RequireAnyRoleMiddleware("super_admin", "admin"))
	configs.Post("", h.CreateConfig)
	configs.Get("", h.GetConfigs)
	configs.Get("/:key", h.GetConfig)
	configs.Put("/:key", h.UpdateConfig)

	// Feature flags
	flags := protected.Group("/feature-flags")
	// flags.Use(h.authSvc.RequireAnyRoleMiddleware("super_admin", "admin"))
	flags.Post("", h.CreateFeatureFlag)
	flags.Get("", h.GetFeatureFlags)
	flags.Get("/:key", h.GetFeatureFlag)
	flags.Get("/:key/evaluate", h.EvaluateFeatureFlag)
	flags.Put("/:key", h.UpdateFeatureFlag)

	// Restaurant moderation
	mod := protected.Group("/moderation")
	// mod.Use(h.authSvc.RequireAnyRoleMiddleware("super_admin", "admin", "moderator"))
	mod.Post("/restaurants", h.CreateRestaurantModeration)
	mod.Get("/restaurants/:restaurant_id", h.GetRestaurantModeration)
	mod.Put("/restaurants/:restaurant_id", h.UpdateRestaurantModeration)
	mod.Post("/restaurants/:restaurant_id/review", h.ReviewRestaurantModeration)
	mod.Post("/users", h.CreateUserModeration)
	mod.Post("/users/:user_id/moderate", h.ApplyUserModeration)
	mod.Get("/users/:user_id", h.GetUserModeration)

	// Analytics
	analytics := protected.Group("/analytics")
	// analytics.Use(h.authSvc.RequireAnyRoleMiddleware("super_admin", "admin"))
	analytics.Post("/revenue", h.CreateRevenueReport)
	analytics.Get("/revenue", h.GetRevenueReports)
	analytics.Get("/revenue/summary", h.GetRevenueSummary)
	analytics.Post("/restaurant-performance", h.CreateRestaurantPerformance)
	analytics.Get("/restaurant-performance", h.GetRestaurantPerformances)
	analytics.Get("/health", h.GetSystemHealth)
	analytics.Get("/health/summary", h.GetSystemHealthSummary)

	// DLQ management
	dlq := protected.Group("/dlq")
	// dlq.Use(h.authSvc.RequireAnyRoleMiddleware("super_admin", "admin"))
	dlq.Get("", h.dlqHandler.ListDLQEntries)
	dlq.Get("/:id", h.dlqHandler.GetDLQEntry)
	dlq.Post("/:id/retry", h.dlqHandler.RetryDLQEntry)
	dlq.Post("/:id/resolve", h.dlqHandler.ResolveDLQEntry)
	dlq.Post("/:id/discard", h.dlqHandler.DiscardDLQEntry)

	// GDPR management
	gdpr := protected.Group("/gdpr")
	// gdpr.Use(h.authSvc.RequireAnyRoleMiddleware("super_admin", "admin"))
	gdpr.Post("/requests", h.gdprHandler.CreateGDPRRequest)
	gdpr.Get("/requests", h.gdprHandler.ListGDPRRequests)
	gdpr.Get("/requests/:id", h.gdprHandler.GetGDPRRequest)
	gdpr.Patch("/requests/:id", h.gdprHandler.UpdateGDPRRequest)
	gdpr.Post("/requests/:id/process", h.gdprHandler.ProcessGDPRRequest)
	gdpr.Post("/requests/:id/reject", h.gdprHandler.RejectGDPRRequest)
	gdpr.Post("/retention-policies", h.gdprHandler.CreateRetentionPolicy)
	gdpr.Get("/retention-policies", h.gdprHandler.ListRetentionPolicies)
	gdpr.Get("/retention-policies/:id", h.gdprHandler.GetRetentionPolicy)
	gdpr.Patch("/retention-policies/:id", h.gdprHandler.UpdateRetentionPolicy)
	gdpr.Post("/export-jobs", h.gdprHandler.CreateDataExportJob)
	gdpr.Get("/export-jobs", h.gdprHandler.ListDataExportJobs)
	gdpr.Get("/export-jobs/:id", h.gdprHandler.GetDataExportJob)
	gdpr.Patch("/export-jobs/:id", h.gdprHandler.UpdateDataExportJob)
	gdpr.Post("/export-jobs/:id/process", h.gdprHandler.ProcessGDPRRequest)
	gdpr.Post("/export-jobs/:id/reject", h.gdprHandler.RejectGDPRRequest)
	gdpr.Post("/retention-policies", h.gdprHandler.CreateRetentionPolicy)
	gdpr.Get("/retention-policies", h.gdprHandler.ListRetentionPolicies)
	gdpr.Get("/retention-policies/:id", h.gdprHandler.GetRetentionPolicy)
	gdpr.Patch("/retention-policies/:id", h.gdprHandler.UpdateRetentionPolicy)
	gdpr.Post("/export-jobs", h.gdprHandler.CreateDataExportJob)
	gdpr.Get("/export-jobs", h.gdprHandler.ListDataExportJobs)
	gdpr.Get("/export-jobs/:id", h.gdprHandler.GetDataExportJob)
	gdpr.Patch("/export-jobs/:id", h.gdprHandler.UpdateDataExportJob)
	gdpr.Post("/export-jobs/:id/process", h.gdprHandler.ProcessGDPRRequest)
	gdpr.Post("/export-jobs/:id/reject", h.gdprHandler.RejectGDPRRequest)

	// Feature flags (public read)
	publicFlags := router.Group("/feature-flags")
	publicFlags.Get("/:key", h.GetFeatureFlag)

	// Experiment Assignment
	experiments := protected.Group("/experiments")
	// experiments.Use(h.authSvc.RequireAnyRoleMiddleware("super_admin", "admin"))
	experiments.Post("/assign", h.AssignExperiment)
	experiments.Get("/:experiment_key/exposures", h.GetExperimentExposureCounts)

	// Tenant Metering
	metering := protected.Group("/metering")
	// metering.Use(h.authSvc.RequireAnyRoleMiddleware("super_admin", "admin"))
	metering.Post("", h.RecordMeteringEvent)
	metering.Get("", h.ListMeteringRecords)
	metering.Get("/:id", h.GetMeteringRecord)
	metering.Post("/quota/check", h.CheckAndConsumeQuota)

	// Migration Callbacks
	migrations := protected.Group("/migrations")
	// migrations.Use(h.authSvc.RequireAnyRoleMiddleware("super_admin", "admin"))
	migrations.Post("/callbacks", h.CreateMigrationCallback)
	migrations.Get("/callbacks", h.ListMigrationCallbacks)
	migrations.Get("/callbacks/:id", h.GetMigrationCallback)

	// Experiment management
	h.experimentHandler.RegisterRoutes(protected)
}

// Auth operations
func (h *AdminHandler) Login(c *fiber.Ctx) error {
	var req struct {
		Email    string `json:"email" binding:"required,email"`
		Password string `json:"password" binding:"required"`
	}

	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	ctx, span := tracing.StartSpan(c.Context(), "AdminLogin")
	defer span.End()

	user, err := h.service.AuthenticateAdmin(ctx, req.Email, req.Password)
	if err != nil {
		return c.Status(http.StatusUnauthorized).JSON(fiber.Map{"error": err.Error()})
	}

	// Generate tokens via auth service
	// Note: In production, you'd use the auth service's token generation
	return c.Status(http.StatusOK).JSON(fiber.Map{
		"user": fiber.Map{
			"id":           user.ID,
			"email":        user.Email,
			"username":     user.Username,
			"first_name":   user.FirstName,
			"last_name":    user.LastName,
			"role":         user.Role,
			"permissions":  user.Permissions,
		},
	})
}

// Admin user management
func (h *AdminHandler) CreateAdminUser(c *fiber.Ctx) error {
	var req struct {
		Email       string   `json:"email" binding:"required,email"`
		Username    string   `json:"username" binding:"required"`
		Password    string   `json:"password" binding:"required,min=8"`
		FirstName   string   `json:"first_name" binding:"required"`
		LastName    string   `json:"last_name" binding:"required"`
		Role        string   `json:"role" binding:"required"`
		Permissions []string `json:"permissions"`
	}

	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	ctx, span := tracing.StartSpan(c.Context(), "CreateAdminUser")
	defer span.End()

	user, err := h.service.CreateAdminUser(ctx, req.Email, req.Username, req.Password, req.FirstName, req.LastName, req.Role, req.Permissions)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	// h.metrics.RecordOrderCreated("admin_user", "admin")
	return c.Status(http.StatusCreated).JSON(user)
}

func (h *AdminHandler) ListAdminUsers(c *fiber.Ctx) error {
	var filter model.AdminUserFilter
	if v := c.Query("role"); v != "" {
		filter.Role = &v
	}
	if v := c.Query("is_active"); v != "" {
		active := v == "true"
		filter.IsActive = &active
	}
	filter.Query = c.Query("q")
	filter.Page = queryInt(c, "page", 1)
	filter.PageSize = queryInt(c, "page_size", 20)

	ctx, span := tracing.StartSpan(c.Context(), "ListAdminUsers")
	defer span.End()

	users, total, err := h.service.ListAdminUsers(ctx, filter)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"data":  users,
		"total": total,
		"page":  filter.Page,
		"size":  filter.PageSize,
	})
}

func (h *AdminHandler) GetAdminUser(c *fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid user ID"})
	}

	ctx, span := tracing.StartSpan(c.Context(), "GetAdminUser")
	defer span.End()

	user, err := h.service.GetAdminUserByID(ctx, id)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	if user == nil {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{"error": "User not found"})
	}

	return c.Status(http.StatusOK).JSON(user)
}

// Audit logs
func (h *AdminHandler) GetAuditLogs(c *fiber.Ctx) error {
	var filter model.AdminSearchFilter
	if err := c.QueryParser(&filter); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	ctx, span := tracing.StartSpan(c.Context(), "GetAuditLogs")
	defer span.End()

	logs, total, err := h.service.GetAuditLogs(ctx, filter)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"data":  logs,
		"total": total,
		"page":  filter.Page,
		"size":  filter.PageSize,
	})
}

// System configs
func (h *AdminHandler) CreateConfig(c *fiber.Ctx) error {
	var req model.SystemConfig
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	ctx, span := tracing.StartSpan(c.Context(), "CreateConfig")
	defer span.End()

	if err := h.service.CreateConfig(ctx, &req); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	// h.metrics.RecordOrderCreated("config", "admin")
	return c.Status(http.StatusCreated).JSON(req)
}

func (h *AdminHandler) GetConfigs(c *fiber.Ctx) error {
	var filter model.AdminSearchFilter
	if err := c.QueryParser(&filter); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	ctx, span := tracing.StartSpan(c.Context(), "GetConfigs")
	defer span.End()

	configs, total, err := h.service.GetConfigs(ctx, filter)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"data":  configs,
		"total": total,
		"page":  filter.Page,
		"size":  filter.PageSize,
	})
}

func (h *AdminHandler) GetConfig(c *fiber.Ctx) error {
	key := c.Params("key")

	ctx, span := tracing.StartSpan(c.Context(), "GetConfig")
	defer span.End()

	config, err := h.service.GetConfig(ctx, key)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	if config == nil {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{"error": "Config not found"})
	}

	return c.Status(http.StatusOK).JSON(config)
}

func (h *AdminHandler) UpdateConfig(c *fiber.Ctx) error {
	key := c.Params("key")
	var req model.SystemConfig
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	req.Key = key

	ctx, span := tracing.StartSpan(c.Context(), "UpdateConfig")
	defer span.End()

	if err := h.service.UpdateConfig(ctx, &req); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusOK).JSON(req)
}

// Feature flags
func (h *AdminHandler) CreateFeatureFlag(c *fiber.Ctx) error {
	var req model.FeatureFlag
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	ctx, span := tracing.StartSpan(c.Context(), "CreateFeatureFlag")
	defer span.End()

	if err := h.service.CreateFeatureFlag(ctx, &req); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	// h.metrics.RecordOrderCreated("feature_flag", "admin")
	return c.Status(http.StatusCreated).JSON(req)
}

func (h *AdminHandler) GetFeatureFlags(c *fiber.Ctx) error {
	var filter model.AdminSearchFilter
	if err := c.QueryParser(&filter); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	ctx, span := tracing.StartSpan(c.Context(), "GetFeatureFlags")
	defer span.End()

	flags, total, err := h.service.GetFeatureFlags(ctx, filter)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"data":  flags,
		"total": total,
		"page":  filter.Page,
		"size":  filter.PageSize,
	})
}

func (h *AdminHandler) GetFeatureFlag(c *fiber.Ctx) error {
	key := c.Params("key")

	ctx, span := tracing.StartSpan(c.Context(), "GetFeatureFlag")
	defer span.End()

	flag, err := h.service.GetFeatureFlag(ctx, key)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	if flag == nil {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{"error": "Feature flag not found"})
	}

	return c.Status(http.StatusOK).JSON(flag)
}

func (h *AdminHandler) UpdateFeatureFlag(c *fiber.Ctx) error {
	key := c.Params("key")
	var req model.FeatureFlag
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	req.Key = key

	ctx, span := tracing.StartSpan(c.Context(), "UpdateFeatureFlag")
	defer span.End()

	if err := h.service.UpdateFeatureFlag(ctx, &req); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusOK).JSON(req)
}

// Restaurant moderation
func (h *AdminHandler) CreateRestaurantModeration(c *fiber.Ctx) error {
	var req model.RestaurantModeration
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	ctx, span := tracing.StartSpan(c.Context(), "CreateRestaurantModeration")
	defer span.End()

	if err := h.service.CreateRestaurantModeration(ctx, &req); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	// h.metrics.RecordOrderCreated("restaurant_moderation", "admin")
	return c.Status(http.StatusCreated).JSON(req)
}

func (h *AdminHandler) GetRestaurantModeration(c *fiber.Ctx) error {
	idStr := c.Params("restaurant_id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid restaurant ID"})
	}

	ctx, span := tracing.StartSpan(c.Context(), "GetRestaurantModeration")
	defer span.End()

	mod, err := h.service.GetRestaurantModeration(ctx, id)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	if mod == nil {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{"error": "Moderation not found"})
	}

	return c.Status(http.StatusOK).JSON(mod)
}

func (h *AdminHandler) UpdateRestaurantModeration(c *fiber.Ctx) error {
	idStr := c.Params("restaurant_id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid restaurant ID"})
	}

	var req model.RestaurantModeration
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	req.RestaurantID = id

	ctx, span := tracing.StartSpan(c.Context(), "UpdateRestaurantModeration")
	defer span.End()

	if err := h.service.UpdateRestaurantModeration(ctx, &req); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusOK).JSON(req)
}

// User moderation
func (h *AdminHandler) CreateUserModeration(c *fiber.Ctx) error {
	var req model.UserModeration
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	ctx, span := tracing.StartSpan(c.Context(), "CreateUserModeration")
	defer span.End()

	if err := h.service.CreateUserModeration(ctx, &req); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	// h.metrics.RecordOrderCreated("user_moderation", "admin")
	return c.Status(http.StatusCreated).JSON(req)
}

func (h *AdminHandler) GetUserModeration(c *fiber.Ctx) error {
	idStr := c.Params("user_id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid user ID"})
	}

	ctx, span := tracing.StartSpan(c.Context(), "GetUserModeration")
	defer span.End()

	mods, err := h.service.GetUserModeration(ctx, id)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusOK).JSON(mods)
}

// Analytics
func (h *AdminHandler) CreateRevenueReport(c *fiber.Ctx) error {
	var req model.RevenueReport
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	ctx, span := tracing.StartSpan(c.Context(), "CreateRevenueReport")
	defer span.End()

	if err := h.service.CreateRevenueReport(ctx, &req); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	// h.metrics.RecordOrderCreated("revenue_report", "admin")
	return c.Status(http.StatusCreated).JSON(req)
}

func (h *AdminHandler) GetRevenueReports(c *fiber.Ctx) error {
	var filter model.AdminSearchFilter
	if err := c.QueryParser(&filter); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	ctx, span := tracing.StartSpan(c.Context(), "GetRevenueReports")
	defer span.End()

	reports, total, err := h.service.GetRevenueReports(ctx, filter)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"data":  reports,
		"total": total,
		"page":  filter.Page,
		"size":  filter.PageSize,
	})
}

func (h *AdminHandler) CreateRestaurantPerformance(c *fiber.Ctx) error {
	var req model.RestaurantPerformance
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	ctx, span := tracing.StartSpan(c.Context(), "CreateRestaurantPerformance")
	defer span.End()

	if err := h.service.CreateRestaurantPerformance(ctx, &req); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	// h.metrics.RecordOrderCreated("restaurant_performance", "admin")
	return c.Status(http.StatusCreated).JSON(req)
}

func (h *AdminHandler) GetSystemHealth(c *fiber.Ctx) error {
	ctx, span := tracing.StartSpan(c.Context(), "GetSystemHealth")
	defer span.End()

	health, err := h.service.GetSystemHealth(ctx)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusOK).JSON(health)
}

func (h *AdminHandler) GetSystemHealthSummary(c *fiber.Ctx) error {
	ctx, span := tracing.StartSpan(c.Context(), "GetSystemHealthSummary")
	defer span.End()

	summary, err := h.service.GetSystemHealthSummary(ctx)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusOK).JSON(summary)
}

func (h *AdminHandler) GetRestaurantPerformances(c *fiber.Ctx) error {
	var filter model.RestaurantPerformanceFilter
	if v := c.Query("restaurant_id"); v != "" {
		id, err := uuid.Parse(v)
		if err != nil {
			return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid restaurant_id"})
		}
		filter.RestaurantID = &id
	}
	if v := c.Query("period"); v != "" {
		filter.Period = &v
	}
	filter.Page = queryInt(c, "page", 1)
	filter.PageSize = queryInt(c, "page_size", 20)

	ctx, span := tracing.StartSpan(c.Context(), "GetRestaurantPerformances")
	defer span.End()

	performances, total, err := h.service.GetRestaurantPerformances(ctx, filter)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"data":  performances,
		"total": total,
		"page":  filter.Page,
		"size":  filter.PageSize,
	})
}

func (h *AdminHandler) GetRevenueSummary(c *fiber.Ctx) error {
	now := time.Now().UTC()
	from, err := time.Parse(time.RFC3339, c.Query("from", now.AddDate(0, 0, -30).Format(time.RFC3339)))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid from timestamp"})
	}
	to, err := time.Parse(time.RFC3339, c.Query("to", now.Format(time.RFC3339)))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid to timestamp"})
	}

	ctx, span := tracing.StartSpan(c.Context(), "GetRevenueSummary")
	defer span.End()

	summary, err := h.service.GetRevenueSummary(ctx, from, to)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusOK).JSON(summary)
}

func (h *AdminHandler) EvaluateFeatureFlag(c *fiber.Ctx) error {
	key := c.Params("key")

	var userID *uuid.UUID
	if idStr := c.Query("user_id"); idStr != "" {
		parsed, err := uuid.Parse(idStr)
		if err != nil {
			return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid user_id"})
		}
		userID = &parsed
	}

	ctx, span := tracing.StartSpan(c.Context(), "EvaluateFeatureFlag")
	defer span.End()

	enabled, err := h.service.EvaluateFeatureFlag(ctx, key, userID, c.Query("role"), c.Query("email"))
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{"key": key, "enabled": enabled})
}

func (h *AdminHandler) ReviewRestaurantModeration(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("restaurant_id"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid restaurant ID"})
	}

	var req struct {
		Status string `json:"status" binding:"required"`
		Reason string `json:"reason"`
		Notes  string `json:"notes"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	ctx, span := tracing.StartSpan(c.Context(), "ReviewRestaurantModeration")
	defer span.End()

	mod, err := h.service.ReviewRestaurantModeration(ctx, adminIDFromContext(c), id, req.Status, req.Reason, req.Notes)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusOK).JSON(mod)
}

func (h *AdminHandler) AssignExperiment(c *fiber.Ctx) error {
	ctx, span := tracing.StartSpan(c.Context(), "AssignExperiment")
	defer span.End()

	var req model.ExperimentAssignmentRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	resp, err := h.service.AssignExperiment(ctx, &req)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusOK).JSON(resp)
}

func (h *AdminHandler) GetExperimentExposureCounts(c *fiber.Ctx) error {
	ctx, span := tracing.StartSpan(c.Context(), "GetExperimentExposureCounts")
	defer span.End()

	experimentKey := c.Params("experiment_key")

	counts, err := h.service.GetExperimentExposureCounts(ctx, experimentKey)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusOK).JSON(counts)
}

// Tenant Metering handlers
func (h *AdminHandler) RecordMeteringEvent(c *fiber.Ctx) error {
	ctx, span := tracing.StartSpan(c.Context(), "RecordMeteringEvent")
	defer span.End()

	var req model.TenantMeteringRecordRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	err := h.service.RecordMeteringEvent(ctx, &req)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusCreated).JSON(fiber.Map{"message": "Metering event recorded successfully"})
}

func (h *AdminHandler) GetMeteringRecord(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid id"})
	}
	ctx, span := tracing.StartSpan(c.Context(), "GetMeteringRecord")
	defer span.End()
	rec, err := h.service.GetMeteringRecord(ctx, id)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(rec)
}

func (h *AdminHandler) ListMeteringRecords(c *fiber.Ctx) error {
	ctx, span := tracing.StartSpan(c.Context(), "ListMeteringRecords")
	defer span.End()

	var filter model.TenantMeteringFilter
	if err := c.QueryParser(&filter); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	records, total, err := h.service.ListMeteringRecords(ctx, filter)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"data":  records,
		"total": total,
		"page":  filter.Page,
		"size":  filter.PageSize,
	})
}

func (h *AdminHandler) CheckAndConsumeQuota(c *fiber.Ctx) error {
	ctx, span := tracing.StartSpan(c.Context(), "CheckAndConsumeQuota")
	defer span.End()

	var req model.TenantQuotaCheckRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	resp, err := h.service.CheckAndConsumeQuota(ctx, &req)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusOK).JSON(resp)
}

// Migration Callback handlers
func (h *AdminHandler) CreateMigrationCallback(c *fiber.Ctx) error {
	ctx, span := tracing.StartSpan(c.Context(), "CreateMigrationCallback")
	defer span.End()

	var req model.MigrationCallbackPayload
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	err := h.service.CreateMigrationCallback(ctx, &req)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusCreated).JSON(req)
}

func (h *AdminHandler) ListMigrationCallbacks(c *fiber.Ctx) error {
	ctx, span := tracing.StartSpan(c.Context(), "ListMigrationCallbacks")
	defer span.End()

	var filter model.MigrationCallbackFilter
	if err := c.QueryParser(&filter); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	callbacks, total, err := h.service.ListMigrationCallbacks(ctx, filter)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"data":  callbacks,
		"total": total,
		"page":  filter.Page,
		"size":  filter.PageSize,
	})
}

func (h *AdminHandler) GetMigrationCallback(c *fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid migration callback ID"})
	}

	ctx, span := tracing.StartSpan(c.Context(), "GetMigrationCallback")
	defer span.End()

	callback, err := h.service.GetMigrationCallback(ctx, id)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	if callback == nil {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{"error": "Migration callback not found"})
	}

	return c.Status(http.StatusOK).JSON(callback)
}

// ApplyUserModeration applies moderation action to a user
func (h *AdminHandler) ApplyUserModeration(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("user_id"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid user ID"})
	}

	var req struct {
		Action    string     `json:"action" binding:"required"`
		Reason    string     `json:"reason" binding:"required"`
		ExpiresAt *time.Time `json:"expires_at"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	ctx, span := tracing.StartSpan(c.Context(), "ApplyUserModeration")
	defer span.End()

	mod, err := h.service.ApplyUserModeration(ctx, adminIDFromContext(c), id, req.Action, req.Reason, req.ExpiresAt)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusCreated).JSON(mod)
}

func adminIDFromContext(c *fiber.Ctx) uuid.UUID {
	v := c.Locals("claims")
	if v == nil {
		return uuid.Nil
	}
	claims, ok := v.(*jwt.Claims)
	if !ok {
		return uuid.Nil
	}
	id, err := uuid.Parse(claims.UserID)
	if err != nil {
		return uuid.Nil
	}
	return id
}

func queryInt(c *fiber.Ctx, key string, fallback int) int {
	raw := c.Query(key)
	if raw == "" {
		return fallback
	}
	value, err := strconv.Atoi(raw)
	if err != nil {
		return fallback
	}
	return value
}