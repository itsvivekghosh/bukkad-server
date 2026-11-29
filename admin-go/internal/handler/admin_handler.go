package handler

import (
	"net/http"
	"strconv"
	"time"

	"github.com/bhukkad/admin-go/internal/model"
	"github.com/bhukkad/admin-go/internal/service"
	"github.com/bhukkad/platform-go/v2/auth"
	"github.com/bhukkad/platform-go/v2/observability/metrics"
	"github.com/bhukkad/platform-go/v2/observability/tracing"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type AdminHandler struct {
	service           *service.AdminService
	authSvc            *auth.AuthService
	metrics            *metrics.Metrics
	tracer             *tracing.Tracer
	dlqHandler         *DLQHandler
	gdprHandler        *GDPRHandler
	experimentHandler  *ExperimentHandler
}

func NewAdminHandler(svc *service.AdminService, authSvc *auth.AuthService, metrics *metrics.Metrics, tracer *tracing.Tracer) *AdminHandler {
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

func (h *AdminHandler) RegisterRoutes(router *gin.RouterGroup) {
	// Public routes
	auth := router.Group("/auth")
	auth.POST("/login", h.Login)

	// Protected routes
	protected := router.Group("")
	protected.Use(h.authSvc.AuthMiddleware())

	// Admin user management
	adminUsers := protected.Group("/admin/users")
	adminUsers.Use(h.authSvc.RequireAnyRoleMiddleware("super_admin", "admin"))
	adminUsers.POST("", h.CreateAdminUser)
	adminUsers.GET("", h.ListAdminUsers)
	adminUsers.GET("/:id", h.GetAdminUser)

	// Audit logs
	audit := protected.Group("/audit")
	audit.Use(h.authSvc.RequireAnyRoleMiddleware("super_admin", "admin"))
	audit.GET("", h.GetAuditLogs)

	// System configs
	configs := protected.Group("/configs")
	configs.Use(h.authSvc.RequireAnyRoleMiddleware("super_admin", "admin"))
	configs.POST("", h.CreateConfig)
	configs.GET("", h.GetConfigs)
	configs.GET("/:key", h.GetConfig)
	configs.PUT("/:key", h.UpdateConfig)

	// Feature flags
	flags := protected.Group("/feature-flags")
	flags.Use(h.authSvc.RequireAnyRoleMiddleware("super_admin", "admin"))
	flags.POST("", h.CreateFeatureFlag)
	flags.GET("", h.GetFeatureFlags)
	flags.GET("/:key", h.GetFeatureFlag)
	flags.GET("/:key/evaluate", h.EvaluateFeatureFlag)
	flags.PUT("/:key", h.UpdateFeatureFlag)

	// Restaurant moderation
	mod := protected.Group("/moderation")
	mod.Use(h.authSvc.RequireAnyRoleMiddleware("super_admin", "admin", "moderator"))
	mod.POST("/restaurants", h.CreateRestaurantModeration)
	mod.GET("/restaurants/:restaurant_id", h.GetRestaurantModeration)
	mod.PUT("/restaurants/:restaurant_id", h.UpdateRestaurantModeration)
	mod.POST("/restaurants/:restaurant_id/review", h.ReviewRestaurantModeration)
	mod.POST("/users", h.CreateUserModeration)
	mod.POST("/users/:user_id/moderate", h.ApplyUserModeration)
	mod.GET("/users/:user_id", h.GetUserModeration)

	// Analytics
	analytics := protected.Group("/analytics")
	analytics.Use(h.authSvc.RequireAnyRoleMiddleware("super_admin", "admin"))
	analytics.POST("/revenue", h.CreateRevenueReport)
	analytics.GET("/revenue", h.GetRevenueReports)
	analytics.GET("/revenue/summary", h.GetRevenueSummary)
	analytics.POST("/restaurant-performance", h.CreateRestaurantPerformance)
	analytics.GET("/restaurant-performance", h.GetRestaurantPerformances)
	analytics.GET("/health", h.GetSystemHealth)
	analytics.GET("/health/summary", h.GetSystemHealthSummary)

	// DLQ management
	dlq := protected.Group("/dlq")
	dlq.Use(h.authSvc.RequireAnyRoleMiddleware("super_admin", "admin"))
	dlq.GET("", h.dlqHandler.ListDLQEntries)
	dlq.GET("/:id", h.dlqHandler.GetDLQEntry)
	dlq.POST("/:id/retry", h.dlqHandler.RetryDLQEntry)
	dlq.POST("/:id/resolve", h.dlqHandler.ResolveDLQEntry)
	dlq.POST("/:id/discard", h.dlqHandler.DiscardDLQEntry)

	// GDPR management
	gdpr := protected.Group("/gdpr")
	gdpr.Use(h.authSvc.RequireAnyRoleMiddleware("super_admin", "admin"))
	gdpr.POST("/requests", h.gdprHandler.CreateGDPRRequest)
	gdpr.GET("/requests", h.gdprHandler.ListGDPRRequests)
	gdpr.GET("/requests/:id", h.gdprHandler.GetGDPRRequest)
	gdpr.PATCH("/requests/:id", h.gdprHandler.UpdateGDPRRequest)
	gdpr.POST("/requests/:id/process", h.gdprHandler.ProcessGDPRRequest)
	gdpr.POST("/requests/:id/reject", h.gdprHandler.RejectGDPRRequest)
	gdpr.POST("/retention-policies", h.gdprHandler.CreateRetentionPolicy)
	gdpr.GET("/retention-policies", h.gdprHandler.ListRetentionPolicies)
	gdpr.GET("/retention-policies/:id", h.gdprHandler.GetRetentionPolicy)
	gdpr.PATCH("/retention-policies/:id", h.gdprHandler.UpdateRetentionPolicy)
	gdpr.POST("/export-jobs", h.gdprHandler.CreateDataExportJob)
	gdpr.GET("/export-jobs", h.gdprHandler.ListDataExportJobs)
	gdpr.GET("/export-jobs/:id", h.gdprHandler.GetDataExportJob)
	gdpr.PATCH("/export-jobs/:id", h.gdprHandler.UpdateDataExportJob)

	// Feature flags (public read)
	publicFlags := router.Group("/feature-flags")
	publicFlags.GET("/:key", h.GetFeatureFlag)

	// Experiment Assignment
	experiments := protected.Group("/experiments")
	experiments.Use(h.authSvc.RequireAnyRoleMiddleware("super_admin", "admin"))
	experiments.POST("/assign", h.AssignExperiment)
	experiments.GET("/:experiment_key/exposures", h.GetExperimentExposureCounts)

	// Tenant Metering
	metering := protected.Group("/metering")
	metering.Use(h.authSvc.RequireAnyRoleMiddleware("super_admin", "admin"))
	metering.POST("", h.RecordMeteringEvent)
	metering.GET("", h.ListMeteringRecords)
	metering.GET("/:id", h.GetMeteringRecord)
	metering.POST("/quota/check", h.CheckAndConsumeQuota)

	// Migration Callbacks
	migrations := protected.Group("/migrations")
	migrations.Use(h.authSvc.RequireAnyRoleMiddleware("super_admin", "admin"))
	migrations.POST("/callbacks", h.CreateMigrationCallback)
	migrations.GET("/callbacks", h.ListMigrationCallbacks)
	migrations.GET("/callbacks/:id", h.GetMigrationCallback)

	// Experiment management
	h.experimentHandler.RegisterRoutes(protected)
}

// Auth operations
func (h *AdminHandler) Login(c *gin.Context) {
	var req struct {
		Email    string `json:"email" binding:"required,email"`
		Password string `json:"password" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "AdminLogin")
	defer span.End()

	user, err := h.service.AuthenticateAdmin(ctx, req.Email, req.Password)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	// Generate tokens via auth service
	// Note: In production, you'd use the auth service's token generation
	c.JSON(http.StatusOK, gin.H{
		"user": gin.H{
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
func (h *AdminHandler) CreateAdminUser(c *gin.Context) {
	var req struct {
		Email       string   `json:"email" binding:"required,email"`
		Username    string   `json:"username" binding:"required"`
		Password    string   `json:"password" binding:"required,min=8"`
		FirstName   string   `json:"first_name" binding:"required"`
		LastName    string   `json:"last_name" binding:"required"`
		Role        string   `json:"role" binding:"required"`
		Permissions []string `json:"permissions"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "CreateAdminUser")
	defer span.End()

	user, err := h.service.CreateAdminUser(ctx, req.Email, req.Username, req.Password, req.FirstName, req.LastName, req.Role, req.Permissions)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	h.metrics.RecordOrderCreated("admin_user", "admin")
	c.JSON(http.StatusCreated, user)
}

func (h *AdminHandler) ListAdminUsers(c *gin.Context) {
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

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "ListAdminUsers")
	defer span.End()

	users, total, err := h.service.ListAdminUsers(ctx, filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":  users,
		"total": total,
		"page":  filter.Page,
		"size":  filter.PageSize,
	})
}

func (h *AdminHandler) GetAdminUser(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "GetAdminUser")
	defer span.End()

	user, err := h.service.GetAdminUserByID(ctx, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if user == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}

	c.JSON(http.StatusOK, user)
}

// Audit logs
func (h *AdminHandler) GetAuditLogs(c *gin.Context) {
	var filter model.AdminSearchFilter
	if err := c.ShouldBindQuery(&filter); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "GetAuditLogs")
	defer span.End()

	logs, total, err := h.service.GetAuditLogs(ctx, filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":  logs,
		"total": total,
		"page":  filter.Page,
		"size":  filter.PageSize,
	})
}

// System configs
func (h *AdminHandler) CreateConfig(c *gin.Context) {
	var req model.SystemConfig
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "CreateConfig")
	defer span.End()

	if err := h.service.CreateConfig(ctx, &req); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	h.metrics.RecordOrderCreated("config", "admin")
	c.JSON(http.StatusCreated, req)
}

func (h *AdminHandler) GetConfigs(c *gin.Context) {
	var filter model.AdminSearchFilter
	if err := c.ShouldBindQuery(&filter); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "GetConfigs")
	defer span.End()

	configs, total, err := h.service.GetConfigs(ctx, filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":  configs,
		"total": total,
		"page":  filter.Page,
		"size":  filter.PageSize,
	})
}

func (h *AdminHandler) GetConfig(c *gin.Context) {
	key := c.Param("key")

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "GetConfig")
	defer span.End()

	config, err := h.service.GetConfig(ctx, key)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if config == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Config not found"})
		return
	}

	c.JSON(http.StatusOK, config)
}

func (h *AdminHandler) UpdateConfig(c *gin.Context) {
	key := c.Param("key")
	var req model.SystemConfig
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	req.Key = key

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "UpdateConfig")
	defer span.End()

	if err := h.service.UpdateConfig(ctx, &req); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, req)
}

// Feature flags
func (h *AdminHandler) CreateFeatureFlag(c *gin.Context) {
	var req model.FeatureFlag
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "CreateFeatureFlag")
	defer span.End()

	if err := h.service.CreateFeatureFlag(ctx, &req); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	h.metrics.RecordOrderCreated("feature_flag", "admin")
	c.JSON(http.StatusCreated, req)
}

func (h *AdminHandler) GetFeatureFlags(c *gin.Context) {
	var filter model.AdminSearchFilter
	if err := c.ShouldBindQuery(&filter); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "GetFeatureFlags")
	defer span.End()

	flags, total, err := h.service.GetFeatureFlags(ctx, filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":  flags,
		"total": total,
		"page":  filter.Page,
		"size":  filter.PageSize,
	})
}

func (h *AdminHandler) GetFeatureFlag(c *gin.Context) {
	key := c.Param("key")

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "GetFeatureFlag")
	defer span.End()

	flag, err := h.service.GetFeatureFlag(ctx, key)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if flag == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Feature flag not found"})
		return
	}

	c.JSON(http.StatusOK, flag)
}

func (h *AdminHandler) UpdateFeatureFlag(c *gin.Context) {
	key := c.Param("key")
	var req model.FeatureFlag
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	req.Key = key

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "UpdateFeatureFlag")
	defer span.End()

	if err := h.service.UpdateFeatureFlag(ctx, &req); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, req)
}

// Restaurant moderation
func (h *AdminHandler) CreateRestaurantModeration(c *gin.Context) {
	var req model.RestaurantModeration
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "CreateRestaurantModeration")
	defer span.End()

	if err := h.service.CreateRestaurantModeration(ctx, &req); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	h.metrics.RecordOrderCreated("restaurant_moderation", "admin")
	c.JSON(http.StatusCreated, req)
}

func (h *AdminHandler) GetRestaurantModeration(c *gin.Context) {
	idStr := c.Param("restaurant_id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid restaurant ID"})
		return
	}

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "GetRestaurantModeration")
	defer span.End()

	mod, err := h.service.GetRestaurantModeration(ctx, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if mod == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Moderation not found"})
		return
	}

	c.JSON(http.StatusOK, mod)
}

func (h *AdminHandler) UpdateRestaurantModeration(c *gin.Context) {
	idStr := c.Param("restaurant_id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid restaurant ID"})
		return
	}

	var req model.RestaurantModeration
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	req.RestaurantID = id

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "UpdateRestaurantModeration")
	defer span.End()

	if err := h.service.UpdateRestaurantModeration(ctx, &req); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, req)
}

// User moderation
func (h *AdminHandler) CreateUserModeration(c *gin.Context) {
	var req model.UserModeration
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "CreateUserModeration")
	defer span.End()

	if err := h.service.CreateUserModeration(ctx, &req); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	h.metrics.RecordOrderCreated("user_moderation", "admin")
	c.JSON(http.StatusCreated, req)
}

func (h *AdminHandler) GetUserModeration(c *gin.Context) {
	idStr := c.Param("user_id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "GetUserModeration")
	defer span.End()

	mods, err := h.service.GetUserModeration(ctx, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, mods)
}

// Analytics
func (h *AdminHandler) CreateRevenueReport(c *gin.Context) {
	var req model.RevenueReport
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "CreateRevenueReport")
	defer span.End()

	if err := h.service.CreateRevenueReport(ctx, &req); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	h.metrics.RecordOrderCreated("revenue_report", "admin")
	c.JSON(http.StatusCreated, req)
}

func (h *AdminHandler) GetRevenueReports(c *gin.Context) {
	var filter model.AdminSearchFilter
	if err := c.ShouldBindQuery(&filter); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "GetRevenueReports")
	defer span.End()

	reports, total, err := h.service.GetRevenueReports(ctx, filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":  reports,
		"total": total,
		"page":  filter.Page,
		"size":  filter.PageSize,
	})
}

func (h *AdminHandler) CreateRestaurantPerformance(c *gin.Context) {
	var req model.RestaurantPerformance
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "CreateRestaurantPerformance")
	defer span.End()

	if err := h.service.CreateRestaurantPerformance(ctx, &req); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	h.metrics.RecordOrderCreated("restaurant_performance", "admin")
	c.JSON(http.StatusCreated, req)
}

func (h *AdminHandler) GetSystemHealth(c *gin.Context) {
	ctx, span := h.tracer.StartSpan(c.Request.Context(), "GetSystemHealth")
	defer span.End()

	health, err := h.service.GetSystemHealth(ctx)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, health)
}

func (h *AdminHandler) GetSystemHealthSummary(c *gin.Context) {
	ctx, span := h.tracer.StartSpan(c.Request.Context(), "GetSystemHealthSummary")
	defer span.End()

	summary, err := h.service.GetSystemHealthSummary(ctx)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, summary)
}

func (h *AdminHandler) GetRestaurantPerformances(c *gin.Context) {
	var filter model.RestaurantPerformanceFilter
	if v := c.Query("restaurant_id"); v != "" {
		id, err := uuid.Parse(v)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid restaurant_id"})
			return
		}
		filter.RestaurantID = &id
	}
	if v := c.Query("period"); v != "" {
		filter.Period = &v
	}
	filter.Page = queryInt(c, "page", 1)
	filter.PageSize = queryInt(c, "page_size", 20)

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "GetRestaurantPerformances")
	defer span.End()

	performances, total, err := h.service.GetRestaurantPerformances(ctx, filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":  performances,
		"total": total,
		"page":  filter.Page,
		"size":  filter.PageSize,
	})
}

func (h *AdminHandler) GetRevenueSummary(c *gin.Context) {
	now := time.Now().UTC()
	from, err := time.Parse(time.RFC3339, c.DefaultQuery("from", now.AddDate(0, 0, -30).Format(time.RFC3339)))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid from timestamp"})
		return
	}
	to, err := time.Parse(time.RFC3339, c.DefaultQuery("to", now.Format(time.RFC3339)))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid to timestamp"})
		return
	}

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "GetRevenueSummary")
	defer span.End()

	summary, err := h.service.GetRevenueSummary(ctx, from, to)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, summary)
}

func (h *AdminHandler) EvaluateFeatureFlag(c *gin.Context) {
	key := c.Param("key")

	var userID *uuid.UUID
	if idStr := c.Query("user_id"); idStr != "" {
		parsed, err := uuid.Parse(idStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user_id"})
			return
		}
		userID = &parsed
	}

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "EvaluateFeatureFlag")
	defer span.End()

	enabled, err := h.service.EvaluateFeatureFlag(ctx, key, userID, c.Query("role"), c.Query("email"))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"key": key, "enabled": enabled})
}

func (h *AdminHandler) ReviewRestaurantModeration(c *gin.Context) {
	id, err := uuid.Parse(c.Param("restaurant_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid restaurant ID"})
		return
	}

	var req struct {
		Status string `json:"status" binding:"required"`
		Reason string `json:"reason"`
		Notes  string `json:"notes"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "ReviewRestaurantModeration")
	defer span.End()

	mod, err := h.service.ReviewRestaurantModeration(ctx, adminIDFromContext(c), id, req.Status, req.Reason, req.Notes)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, mod)
}

func (h *AdminHandler) AssignExperiment(c *gin.Context) {
	ctx, span := h.tracer.StartSpan(c.Request.Context(), "AssignExperiment")
	defer span.End()

	var req model.ExperimentAssignmentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	resp, err := h.service.AssignExperiment(ctx, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, resp)
}

func (h *AdminHandler) GetExperimentExposureCounts(c *gin.Context) {
	ctx, span := h.tracer.StartSpan(c.Request.Context(), "GetExperimentExposureCounts")
	defer span.End()

	experimentKey := c.Param("experiment_key")

	counts, err := h.service.GetExperimentExposureCounts(ctx, experimentKey)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, counts)
}

// Tenant Metering handlers
func (h *AdminHandler) RecordMeteringEvent(c *gin.Context) {
	ctx, span := h.tracer.StartSpan(c.Request.Context(), "RecordMeteringEvent")
	defer span.End()

	var req model.TenantMeteringRecordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err := h.service.RecordMeteringEvent(ctx, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "Metering event recorded successfully"})
}

func (h *AdminHandler) GetMeteringRecord(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	ctx, span := h.tracer.StartSpan(c.Request.Context(), "GetMeteringRecord")
	defer span.End()
	rec, err := h.service.GetMeteringRecord(ctx, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, rec)
}

func (h *AdminHandler) ListMeteringRecords(c *gin.Context) {
	ctx, span := h.tracer.StartSpan(c.Request.Context(), "ListMeteringRecords")
	defer span.End()

	var filter model.TenantMeteringFilter
	if err := c.ShouldBindQuery(&filter); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	records, total, err := h.service.ListMeteringRecords(ctx, filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":  records,
		"total": total,
		"page":  filter.Page,
		"size":  filter.PageSize,
	})
}

func (h *AdminHandler) CheckAndConsumeQuota(c *gin.Context) {
	ctx, span := h.tracer.StartSpan(c.Request.Context(), "CheckAndConsumeQuota")
	defer span.End()

	var req model.TenantQuotaCheckRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	resp, err := h.service.CheckAndConsumeQuota(ctx, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, resp)
}

// Migration Callback handlers
func (h *AdminHandler) CreateMigrationCallback(c *gin.Context) {
	ctx, span := h.tracer.StartSpan(c.Request.Context(), "CreateMigrationCallback")
	defer span.End()

	var req model.MigrationCallbackPayload
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err := h.service.CreateMigrationCallback(ctx, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, req)
}

func (h *AdminHandler) ListMigrationCallbacks(c *gin.Context) {
	ctx, span := h.tracer.StartSpan(c.Request.Context(), "ListMigrationCallbacks")
	defer span.End()

	var filter model.MigrationCallbackFilter
	if err := c.ShouldBindQuery(&filter); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	callbacks, total, err := h.service.ListMigrationCallbacks(ctx, filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":  callbacks,
		"total": total,
		"page":  filter.Page,
		"size":  filter.PageSize,
	})
}

func (h *AdminHandler) GetMigrationCallback(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid migration callback ID"})
		return
	}

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "GetMigrationCallback")
	defer span.End()

	callback, err := h.service.GetMigrationCallback(ctx, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if callback == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Migration callback not found"})
		return
	}

	c.JSON(http.StatusOK, callback)
}

// ApplyUserModeration applies moderation action to a user
func (h *AdminHandler) ApplyUserModeration(c *gin.Context) {
	id, err := uuid.Parse(c.Param("user_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	var req struct {
		Action    string     `json:"action" binding:"required"`
		Reason    string     `json:"reason" binding:"required"`
		ExpiresAt *time.Time `json:"expires_at"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "ApplyUserModeration")
	defer span.End()

	mod, err := h.service.ApplyUserModeration(ctx, adminIDFromContext(c), id, req.Action, req.Reason, req.ExpiresAt)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, mod)
}

func adminIDFromContext(c *gin.Context) uuid.UUID {
	v, exists := c.Get("claims")
	if !exists {
		return uuid.Nil
	}
	claims, ok := v.(*auth.Claims)
	if !ok {
		return uuid.Nil
	}
	id, err := uuid.Parse(claims.UserID)
	if err != nil {
		return uuid.Nil
	}
	return id
}

func queryInt(c *gin.Context, key string, fallback int) int {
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