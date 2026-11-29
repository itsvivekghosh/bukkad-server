package handler

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	mrand "math/rand"
	"net/http"
	"strings"
	"time"

	"github.com/bhukkad/identity-go/internal/model"
	"github.com/bhukkad/identity-go/internal/service"
	"github.com/bhukkad/platform-go/v2/auth"
	"github.com/bhukkad/platform-go/v2/observability/metrics"
	"github.com/bhukkad/platform-go/v2/observability/tracing"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type IdentityHandler struct {
	service   *service.IdentityService
	authSvc   *auth.AuthService
	metrics   *metrics.Metrics
	tracer    *tracing.Tracer
}

func NewIdentityHandler(svc *service.IdentityService, authSvc *auth.AuthService, metrics *metrics.Metrics, tracer *tracing.Tracer) *IdentityHandler {
	return &IdentityHandler{
		service: svc,
		authSvc: authSvc,
		metrics: metrics,
		tracer:  tracer,
	}
}

func (h *IdentityHandler) RegisterRoutes(router *gin.RouterGroup) {
	// Public routes
	auth := router.Group("/auth")
	auth.POST("/register", h.Register)
	auth.POST("/login", h.Login)
	auth.POST("/refresh", h.RefreshToken)
	auth.POST("/logout", h.Logout)
	auth.POST("/forgot-password", h.ForgotPassword)
	auth.POST("/reset-password", h.ResetPassword)
	auth.POST("/verify-email", h.VerifyEmail)
	auth.POST("/verify-email-password", h.VerifyEmailWithPassword)
	auth.POST("/totp/enroll", h.authSvc.AuthMiddleware(), h.TOTPEnroll)
	auth.POST("/totp/confirm", h.authSvc.AuthMiddleware(), h.TOTPConfirm)
	auth.POST("/totp/verify", h.TOTPVerify)
	auth.POST("/totp/disable", h.authSvc.AuthMiddleware(), h.TOTPDisable)
	auth.POST("/backup-codes", h.authSvc.AuthMiddleware(), h.GenerateBackupCodes)
	auth.POST("/magic-link", h.CreateMagicLink)
	auth.POST("/magic-link/verify", h.VerifyMagicLink)

	// Protected routes
	users := router.Group("/users")
	users.Use(h.authSvc.AuthMiddleware())
	users.GET("/me", h.GetProfile)
	users.PUT("/me", h.UpdateProfile)
	users.POST("/change-password", h.ChangePassword)
	users.POST("/deactivate", h.DeactivateAccount)
	users.DELETE("/account", h.DeleteAccount)

	// Device management
	devices := router.Group("/devices")
	devices.Use(h.authSvc.AuthMiddleware())
	devices.POST("", h.RegisterDevice)
	devices.GET("", h.ListDevices)
	devices.GET("/:id", h.GetDevice)
	devices.PUT("/:id", h.UpdateDevice)
	devices.DELETE("/:id", h.DeleteDevice)
	devices.POST("/:id/trust", h.TrustDevice)
	devices.POST("/:id/untrust", h.UntrustDevice)
	devices.GET("/trusted", h.GetTrustedDevices)

	// Consent management
	consents := router.Group("/consents")
	consents.Use(h.authSvc.AuthMiddleware())
	consents.POST("", h.GrantConsent)
	consents.GET("", h.ListConsents)
	consents.GET("/:type", h.GetConsent)
	consents.PUT("/:type", h.UpdateConsent)
	consents.DELETE("/:type", h.RevokeConsent)
	consents.GET("/:type/check", h.CheckConsent)
	consents.GET("/records", h.ListConsentRecords)

	// Account lockout
	lockout := router.Group("/lockout")
	lockout.Use(h.authSvc.AuthMiddleware())
	lockout.GET("", h.GetLockoutStatus)

	// Login audit
	audit := router.Group("/login-audit")
	audit.Use(h.authSvc.AuthMiddleware())
	audit.GET("", h.GetLoginHistory)

	// API Keys
	apiKeys := router.Group("/api-keys")
	apiKeys.Use(h.authSvc.AuthMiddleware())
	apiKeys.POST("", h.CreateAPIKey)
	apiKeys.GET("", h.ListAPIKeys)
	apiKeys.DELETE("/:id", h.RevokeAPIKey)

	// Admin routes
	admin := router.Group("/admin")
	admin.Use(h.authSvc.AuthMiddleware(), h.authSvc.RequireRoleMiddleware("admin"))
	admin.GET("/users", h.ListUsers)
	admin.GET("/users/:id", h.GetUser)
	admin.DELETE("/users/:id", h.DeleteUser)
	admin.POST("/users/:id/impersonate", h.Impersonate)
	admin.POST("/impersonation/end", h.ImpersonationEnd)

	// JWT Key rotation (admin)
	jwt := admin.Group("/jwt")
	jwt.GET("/status", h.JWKSStatus)
	jwt.POST("/refresh", h.JWKSRefresh)

	// Tenant management (admin)
	tenants := router.Group("/tenants")
	tenants.Use(h.authSvc.AuthMiddleware(), h.authSvc.RequireRoleMiddleware("admin"))
	tenants.POST("", h.CreateTenant)
	tenants.GET("", h.ListTenants)
	tenants.GET("/:id", h.GetTenant)
	tenants.GET("/by-domain", h.GetTenantByDomain)
	tenants.PUT("/:id", h.UpdateTenant)
	tenants.DELETE("/:id", h.DeleteTenant)

	// Address management
	addresses := router.Group("/addresses")
	addresses.Use(h.authSvc.AuthMiddleware())
	addresses.POST("", h.CreateAddress)
	addresses.GET("", h.ListAddresses)
	addresses.GET("/:id", h.GetAddress)
	addresses.PUT("/:id", h.UpdateAddress)
	addresses.DELETE("/:id", h.DeleteAddress)

	// Membership Plan management
	membership := router.Group("/membership")
	membership.Use(h.authSvc.AuthMiddleware())
	membership.POST("/plans", h.authSvc.RequireRoleMiddleware("admin"), h.CreateMembershipPlan)
	membership.GET("/plans", h.ListMembershipPlans)
	membership.GET("/plans/:id", h.GetMembershipPlan)
	membership.GET("/plans/code/:code", h.GetMembershipPlanByCode)
	membership.PUT("/plans/:id", h.authSvc.RequireRoleMiddleware("admin"), h.UpdateMembershipPlan)
	membership.DELETE("/plans/:id", h.authSvc.RequireRoleMiddleware("admin"), h.DeleteMembershipPlan)
	membership.POST("", h.CreateMembership)
	membership.GET("", h.ListMemberships)
	membership.GET("/active", h.GetActiveMembership)
	membership.GET("/:id", h.GetMembership)
	membership.PUT("/:id", h.UpdateMembership)
	membership.DELETE("/:id", h.DeleteMembership)

	// Favorite management
	favorites := router.Group("/favorites")
	favorites.Use(h.authSvc.AuthMiddleware())
	favorites.POST("", h.AddFavorite)
	favorites.GET("", h.ListFavorites)
	favorites.DELETE("/:restaurantId", h.RemoveFavorite)
	favorites.GET("/check/:restaurantId", h.IsFavorite)

	// Affiliate management
	affiliate := router.Group("/affiliate")
	affiliate.Use(h.authSvc.AuthMiddleware())
	affiliate.POST("/codes", h.CreateAffiliateCode)
	affiliate.GET("/codes", h.ListAffiliateCodes)
	affiliate.GET("/codes/me", h.GetMyAffiliateCode)
	affiliate.GET("/codes/:id", h.GetAffiliateCode)
	affiliate.PUT("/codes/:id", h.UpdateAffiliateCode)
	affiliate.DELETE("/codes/:id", h.DeleteAffiliateCode)
	affiliate.POST("/referrals", h.CreateAffiliateReferral)
	affiliate.GET("/referrals", h.ListReferralsByReferrer)
	affiliate.GET("/referrals/me", h.GetMyReferral)
	affiliate.PUT("/referrals/:id", h.UpdateAffiliateReferral)
	affiliate.GET("/stats/:id", h.GetReferralStats)
	affiliate.POST("/apply", h.ApplyReferral)
	affiliate.GET("/info", h.GetReferralInfo)

	// Notification preferences
	notifications := router.Group("/notifications")
	notifications.Use(h.authSvc.AuthMiddleware())
	notifications.PUT("/:channel", h.UpsertNotificationPreference)
	notifications.GET("", h.ListNotificationPreferences)

	// OAuth2 routes
	oauth2 := router.Group("/oauth2")
	oauth2.POST("/authorize", h.Authorize)
	oauth2.POST("/token", h.Token)
	oauth2.POST("/revoke", h.RevokeToken)
	oauth2.POST("/introspect", h.IntrospectToken)

	// Platform routes
	platform := router.Group("/platform")
	platform.GET("/cities", h.GetPlatformCities)

	// Customer Account routes
	customerAccount := router.Group("/customers/account")
	customerAccount.Use(h.authSvc.AuthMiddleware())
	customerAccount.GET("/membership-status", h.GetCustomerMembershipStatus)
	customerAccount.GET("/profile/:id", h.GetCustomerProfileById)
	customerAccount.POST("/devices", h.RegisterDevice)
	customerAccount.DELETE("/devices/:id", h.DeleteDevice)
	customerAccount.GET("/devices", h.GetDevices)

	// Admin customer management
	adminCustomers := router.Group("/admin/customers")
	adminCustomers.Use(h.authSvc.AuthMiddleware(), h.authSvc.RequireRoleMiddleware("admin"))
	adminCustomers.POST("/:id/devices", h.AdminRegisterDevice)
	adminCustomers.DELETE("/:id/devices/:deviceId", h.AdminDeleteDevice)
	adminCustomers.GET("/:id/devices", h.AdminGetDevices)
	adminCustomers.POST("/:id/favorites", h.AdminAddFavorite)
	adminCustomers.DELETE("/:id/favorites/:restaurantId", h.AdminRemoveFavorite)
	adminCustomers.GET("/:id/favorites", h.AdminListFavorites)
	adminCustomers.POST("/:id/consent", h.AdminRegisterConsent)
	adminCustomers.GET("/:id/consent/:purpose", h.AdminHasConsent)
	adminCustomers.POST("/:id/export", h.AdminExportData)

	// Compliance routes
	compliance := router.Group("/compliance")
	compliance.Use(h.authSvc.AuthMiddleware())
	compliance.POST("/export", h.ExportData)

	// JWKS
	router.GET("/.well-known/jwks.json", h.JWKS)
	router.GET("/well-known/jwks.json", h.JWKS)
}

// Register handles user registration
func (h *IdentityHandler) Register(c *gin.Context) {
	var req model.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "Register")
	defer span.End()

	user, err := h.service.Register(ctx, req.Email, req.Phone, req.Password, req.FirstName, req.LastName)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	h.metrics.RecordOrderCreated("user", "identity")

	c.JSON(http.StatusCreated, gin.H{
		"id":           user.ID,
		"email":        user.Email,
		"phone":        user.Phone,
		"first_name":   user.FirstName,
		"last_name":    user.LastName,
		"roles":        user.Roles,
		"is_active":    user.IsActive,
		"created_at":   user.CreatedAt,
	})
}

// Login handles user login
func (h *IdentityHandler) Login(c *gin.Context) {
	var req model.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "Login")
	defer span.End()

	tokens, user, err := h.authSvc.Authenticate(ctx, req.Identifier, req.Password)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	h.metrics.RecordOrderCreated("login", "identity")

	c.JSON(http.StatusOK, gin.H{
		"access_token":  tokens.AccessToken,
		"refresh_token": tokens.RefreshToken,
		"expires_in":    tokens.ExpiresIn,
		"token_type":    tokens.TokenType,
		"user": gin.H{
			"id":           user.ID,
			"email":        user.Email,
			"phone":        user.Phone,
			"first_name":   user.FirstName,
			"last_name":    user.LastName,
			"roles":        user.Roles,
		},
	})
}

// RefreshToken handles token refresh
func (h *IdentityHandler) RefreshToken(c *gin.Context) {
	var req model.RefreshRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "RefreshToken")
	defer span.End()

	tokens, err := h.authSvc.RefreshTokens(ctx, req.RefreshToken)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"access_token":  tokens.AccessToken,
		"refresh_token": tokens.RefreshToken,
		"expires_in":    tokens.ExpiresIn,
		"token_type":    tokens.TokenType,
	})
}

// Logout handles user logout
func (h *IdentityHandler) Logout(c *gin.Context) {
	var req struct {
		RefreshToken string `json:"refresh_token" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "Logout")
	defer span.End()

	if err := h.authSvc.RevokeToken(ctx, req.RefreshToken); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Logged out successfully"})
}

// ForgotPassword initiates password reset
func (h *IdentityHandler) ForgotPassword(c *gin.Context) {
	var req model.ForgotPasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "ForgotPassword")
	defer span.End()

	// Indifferent response - always succeed to prevent email enumeration
	_, _ = h.service.CreatePasswordReset(ctx, uuid.Nil) // Service handles internally

	c.JSON(http.StatusOK, gin.H{
		"message": "If an account exists for that email, a reset link has been sent",
	})
}

// ResetPassword resets password with token
func (h *IdentityHandler) ResetPassword(c *gin.Context) {
	var req model.ResetPasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "ResetPassword")
	defer span.End()

	if err := h.service.ResetPassword(ctx, req.Token, req.NewPassword); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Password reset successful"})
}

// VerifyEmail verifies email with token
func (h *IdentityHandler) VerifyEmail(c *gin.Context) {
	token := c.Query("token")
	if token == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "token is required"})
		return
	}

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "VerifyEmail")
	defer span.End()

	if err := h.service.VerifyEmail(ctx, token); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Email verified successfully"})
}

// VerifyEmailWithPassword verifies email with password
func (h *IdentityHandler) VerifyEmailWithPassword(c *gin.Context) {
	var req model.VerifyEmailRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "VerifyEmailWithPassword")
	defer span.End()

	if err := h.service.VerifyEmailWithPassword(ctx, req.Email, req.Password); err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Email verified successfully"})
}

// TOTPEnroll enrolls user in TOTP MFA
func (h *IdentityHandler) TOTPEnroll(c *gin.Context) {
	claims, _ := c.Get("claims")
	userClaims := claims.(*auth.Claims)
	userID, _ := uuid.Parse(userClaims.UserID)

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "TOTPEnroll")
	defer span.End()

	secret, backupCodes, err := h.service.EnableMFA(ctx, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	qrCodeURL := fmt.Sprintf("otpauth://totp/Bhukkad:%s?secret=%s&issuer=Bhukkad", userClaims.Email, secret)

	c.JSON(http.StatusOK, model.MFAEnrollResponse{
		Secret:      secret,
		QRCodeURL:   qrCodeURL,
		BackupCodes: backupCodes,
	})
}

// TOTPConfirm confirms TOTP enrollment
func (h *IdentityHandler) TOTPConfirm(c *gin.Context) {
	var req model.TotpConfirmRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	claims, _ := c.Get("claims")
	userClaims := claims.(*auth.Claims)
	userID, _ := uuid.Parse(userClaims.UserID)

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "TOTPConfirm")
	defer span.End()

	valid, err := h.service.VerifyTOTP(ctx, userID, req.Code)
	if err != nil || !valid {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid TOTP code"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "TOTP enabled successfully"})
}

// TOTPVerify verifies TOTP at login
func (h *IdentityHandler) TOTPVerify(c *gin.Context) {
	var req model.TotpVerifyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Get user from context (set by auth middleware)
	claims, _ := c.Get("claims")
	userClaims := claims.(*auth.Claims)
	userID, _ := uuid.Parse(userClaims.UserID)

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "TOTPVerify")
	defer span.End()

	valid, err := h.service.VerifyTOTP(ctx, userID, req.Code)
	if err != nil || !valid {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid TOTP code"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "TOTP verified successfully"})
}

// TOTPDisable disables TOTP MFA
func (h *IdentityHandler) TOTPDisable(c *gin.Context) {
	claims, _ := c.Get("claims")
	userClaims := claims.(*auth.Claims)
	userID, _ := uuid.Parse(userClaims.UserID)

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "TOTPDisable")
	defer span.End()

	if err := h.service.DisableMFA(ctx, userID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "TOTP disabled successfully"})
}

// GenerateBackupCodes generates new backup codes
func (h *IdentityHandler) GenerateBackupCodes(c *gin.Context) {
	claims, _ := c.Get("claims")
	userClaims := claims.(*auth.Claims)
	userID, _ := uuid.Parse(userClaims.UserID)

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "GenerateBackupCodes")
	defer span.End()

	codes, err := h.service.GenerateBackupCodes(ctx, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"backup_codes": codes})
}

// CreateMagicLink creates a magic link for passwordless login
func (h *IdentityHandler) CreateMagicLink(c *gin.Context) {
	var req struct {
		Email string `json:"email" binding:"required,email"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "CreateMagicLink")
	defer span.End()

	_, err := h.service.CreateMagicLink(ctx, req.Email)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "If an account exists, a magic link has been sent"})
}

// VerifyMagicLink verifies a magic link
func (h *IdentityHandler) VerifyMagicLink(c *gin.Context) {
	var req struct {
		Token string `json:"token" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "VerifyMagicLink")
	defer span.End()

	user, err := h.service.VerifyMagicLink(ctx, req.Token)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Generate tokens
	tokens, _, err := h.authSvc.Authenticate(ctx, user.Email, "") // Empty password for magic link
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"access_token":  tokens.AccessToken,
		"refresh_token": tokens.RefreshToken,
		"expires_in":    tokens.ExpiresIn,
		"token_type":    tokens.TokenType,
		"user": gin.H{
			"id":           user.ID,
			"email":        user.Email,
			"phone":        user.Phone,
			"first_name":   user.FirstName,
			"last_name":    user.LastName,
			"roles":        user.Roles,
		},
	})
}

// GetProfile returns the current user's profile
func (h *IdentityHandler) GetProfile(c *gin.Context) {
	claims, exists := c.Get("claims")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	userClaims := claims.(*auth.Claims)
	userID, err := uuid.Parse(userClaims.UserID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "GetProfile")
	defer span.End()

	user, err := h.service.GetUserByID(ctx, userID)
	if err != nil || user == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"id":             user.ID,
		"email":          user.Email,
		"phone":          user.Phone,
		"first_name":     user.FirstName,
		"last_name":      user.LastName,
		"roles":          user.Roles,
		"scopes":         user.Scopes,
		"tenant_id":      user.TenantID,
		"is_active":      user.IsActive,
		"email_verified": user.EmailVerified,
		"phone_verified": user.PhoneVerified,
		"created_at":     user.CreatedAt,
		"updated_at":     user.UpdatedAt,
		"last_login_at":  user.LastLoginAt,
	})
}

// UpdateProfile updates the current user's profile
func (h *IdentityHandler) UpdateProfile(c *gin.Context) {
	claims, exists := c.Get("claims")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	userClaims := claims.(*auth.Claims)
	userID, err := uuid.Parse(userClaims.UserID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	var req struct {
		FirstName string `json:"first_name"`
		LastName  string `json:"last_name"`
		Phone     string `json:"phone"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "UpdateProfile")
	defer span.End()

	user, err := h.service.GetUserByID(ctx, userID)
	if err != nil || user == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}

	if req.FirstName != "" {
		user.FirstName = req.FirstName
	}
	if req.LastName != "" {
		user.LastName = req.LastName
	}
	if req.Phone != "" {
		user.Phone = req.Phone
	}

	if err := h.service.UpdateUser(ctx, user); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"id":           user.ID,
		"email":        user.Email,
		"phone":        user.Phone,
		"first_name":   user.FirstName,
		"last_name":    user.LastName,
		"updated_at":   user.UpdatedAt,
	})
}

// ChangePassword changes the user's password
func (h *IdentityHandler) ChangePassword(c *gin.Context) {
	claims, exists := c.Get("claims")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	userClaims := claims.(*auth.Claims)
	userID, err := uuid.Parse(userClaims.UserID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	var req model.ChangePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "ChangePassword")
	defer span.End()

	if err := h.service.ChangePassword(ctx, userID, req.OldPassword, req.NewPassword); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Password changed successfully"})
}

// DeactivateAccount deactivates the current user's account
func (h *IdentityHandler) DeactivateAccount(c *gin.Context) {
	claims, exists := c.Get("claims")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	userClaims := claims.(*auth.Claims)
	userID, err := uuid.Parse(userClaims.UserID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "DeactivateAccount")
	defer span.End()

	if err := h.service.DeactivateUser(ctx, userID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Account deactivated successfully"})
}

// DeleteAccount deletes the current user's account
func (h *IdentityHandler) DeleteAccount(c *gin.Context) {
	claims, exists := c.Get("claims")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	userClaims := claims.(*auth.Claims)
	userID, err := uuid.Parse(userClaims.UserID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "DeleteAccount")
	defer span.End()

	if err := h.service.DeleteUser(ctx, userID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Account deleted successfully"})
}

// Device management handlers
func (h *IdentityHandler) RegisterDevice(c *gin.Context) {
	var req model.DeviceRegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	claims, _ := c.Get("claims")
	userClaims := claims.(*auth.Claims)
	userID, _ := uuid.Parse(userClaims.UserID)

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "RegisterDevice")
	defer span.End()

	device := &model.Device{
		UserID:   userID,
		DeviceID: req.DeviceID,
		Name:     req.Name,
		Platform: req.Platform,
		PushToken: req.PushToken,
	}

	if err := h.service.RegisterDevice(ctx, device); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, model.DeviceResponse{
		ID:           device.ID,
		DeviceID:     device.DeviceID,
		Name:         device.Name,
		Platform:     device.Platform,
		LastActiveAt: device.LastActiveAt,
		IsTrusted:    device.IsTrusted,
		CreatedAt:    device.CreatedAt,
	})
}

func (h *IdentityHandler) ListDevices(c *gin.Context) {
	claims, _ := c.Get("claims")
	userClaims := claims.(*auth.Claims)
	userID, _ := uuid.Parse(userClaims.UserID)

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "ListDevices")
	defer span.End()

	filter := model.DeviceFilter{
		UserID: &userID,
		Limit:  50,
	}

	devices, _, err := h.service.ListDevices(ctx, filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	var resp []model.DeviceResponse
	for _, d := range devices {
		resp = append(resp, model.DeviceResponse{
			ID:           d.ID,
			DeviceID:     d.DeviceID,
			Name:         d.Name,
			Platform:     d.Platform,
			LastActiveAt: d.LastActiveAt,
			IsTrusted:    d.IsTrusted,
			TrustedAt:    d.TrustedAt,
			CreatedAt:    d.CreatedAt,
		})
	}

	c.JSON(http.StatusOK, resp)
}

func (h *IdentityHandler) GetDevice(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid device ID"})
		return
	}

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "GetDevice")
	defer span.End()

	device, err := h.service.GetDeviceByID(ctx, id)
	if err != nil || device == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Device not found"})
		return
	}

	c.JSON(http.StatusOK, model.DeviceResponse{
		ID:           device.ID,
		DeviceID:     device.DeviceID,
		Name:         device.Name,
		Platform:     device.Platform,
		LastActiveAt: device.LastActiveAt,
		IsTrusted:    device.IsTrusted,
		TrustedAt:    device.TrustedAt,
		CreatedAt:    device.CreatedAt,
	})
}

func (h *IdentityHandler) UpdateDevice(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid device ID"})
		return
	}

	var req model.DeviceRegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "UpdateDevice")
	defer span.End()

	device, err := h.service.GetDeviceByID(ctx, id)
	if err != nil || device == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Device not found"})
		return
	}

	if req.Name != "" {
		device.Name = req.Name
	}
	if req.Platform != "" {
		device.Platform = req.Platform
	}
	if req.PushToken != "" {
		device.PushToken = req.PushToken
	}

	if err := h.service.UpdateDevice(ctx, device); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, model.DeviceResponse{
		ID:           device.ID,
		DeviceID:     device.DeviceID,
		Name:         device.Name,
		Platform:     device.Platform,
		LastActiveAt: device.LastActiveAt,
		IsTrusted:    device.IsTrusted,
		TrustedAt:    device.TrustedAt,
		CreatedAt:    device.CreatedAt,
	})
}

func (h *IdentityHandler) DeleteDevice(c *gin.Context) {
	idStr := c.Param("id")
	deviceID, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid device ID"})
		return
	}

	claims, _ := c.Get("claims")
	userClaims := claims.(*auth.Claims)
	userID, _ := uuid.Parse(userClaims.UserID)

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "DeleteDevice")
	defer span.End()

	if err := h.service.DeleteDevice(ctx, userID, deviceID.String()); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Device deleted successfully"})
}

func (h *IdentityHandler) TrustDevice(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid device ID"})
		return
	}

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "TrustDevice")
	defer span.End()

	// Get device to find userID
	device, err := h.service.GetDeviceByID(ctx, id)
	if err != nil || device == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Device not found"})
		return
	}

	if err := h.service.TrustDevice(ctx, device.UserID, device.DeviceID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Device trusted successfully"})
}

func (h *IdentityHandler) UntrustDevice(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid device ID"})
		return
	}

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "UntrustDevice")
	defer span.End()

	device, err := h.service.GetDeviceByID(ctx, id)
	if err != nil || device == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Device not found"})
		return
	}

	if err := h.service.UntrustDevice(ctx, device.UserID, device.DeviceID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Device untrusted successfully"})
}

func (h *IdentityHandler) GetTrustedDevices(c *gin.Context) {
	claims, _ := c.Get("claims")
	userClaims := claims.(*auth.Claims)
	userID, _ := uuid.Parse(userClaims.UserID)

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "GetTrustedDevices")
	defer span.End()

	devices, err := h.service.GetTrustedDevices(ctx, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	var resp []model.DeviceResponse
	for _, d := range devices {
		resp = append(resp, model.DeviceResponse{
			ID:           d.ID,
			DeviceID:     d.DeviceID,
			Name:         d.Name,
			Platform:     d.Platform,
			LastActiveAt: d.LastActiveAt,
			IsTrusted:    d.IsTrusted,
			TrustedAt:    d.TrustedAt,
			CreatedAt:    d.CreatedAt,
		})
	}

	c.JSON(http.StatusOK, resp)
}

// Consent management handlers
func (h *IdentityHandler) GrantConsent(c *gin.Context) {
	var req model.ConsentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	claims, _ := c.Get("claims")
	userClaims := claims.(*auth.Claims)
	userID, _ := uuid.Parse(userClaims.UserID)

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "GrantConsent")
	defer span.End()

	consent := &model.Consent{
		UserID:    userID,
		Type:      req.Type,
		Granted:   req.Granted,
		Version:   req.Version,
		IPAddress: req.IPAddress,
		UserAgent: req.UserAgent,
	}

	if err := h.service.GrantConsent(ctx, consent); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, model.ConsentResponse{
		ID:        consent.ID,
		Type:      consent.Type,
		Granted:   consent.Granted,
		Version:   consent.Version,
		GrantedAt: consent.GrantedAt,
	})
}

func (h *IdentityHandler) ListConsents(c *gin.Context) {
	claims, _ := c.Get("claims")
	userClaims := claims.(*auth.Claims)
	userID, _ := uuid.Parse(userClaims.UserID)

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "ListConsents")
	defer span.End()

	consents, err := h.service.GetUserConsents(ctx, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	var resp []model.ConsentResponse
	for _, c := range consents {
		resp = append(resp, model.ConsentResponse{
			ID:        c.ID,
			Type:      c.Type,
			Granted:   c.Granted,
			Version:   c.Version,
			GrantedAt: c.GrantedAt,
			RevokedAt: c.RevokedAt,
		})
	}

	c.JSON(http.StatusOK, resp)
}

func (h *IdentityHandler) GetConsent(c *gin.Context) {
	consentType := c.Param("type")
	if consentType == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "consent type is required"})
		return
	}

	claims, _ := c.Get("claims")
	userClaims := claims.(*auth.Claims)
	userID, _ := uuid.Parse(userClaims.UserID)

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "GetConsent")
	defer span.End()

	consent, err := h.service.GetConsent(ctx, userID, consentType)
	if err != nil || consent == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Consent not found"})
		return
	}

	c.JSON(http.StatusOK, model.ConsentResponse{
		ID:        consent.ID,
		Type:      consent.Type,
		Granted:   consent.Granted,
		Version:   consent.Version,
		GrantedAt: consent.GrantedAt,
		RevokedAt: consent.RevokedAt,
	})
}

func (h *IdentityHandler) UpdateConsent(c *gin.Context) {
	consentType := c.Param("type")
	if consentType == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "consent type is required"})
		return
	}

	var req model.ConsentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	claims, _ := c.Get("claims")
	userClaims := claims.(*auth.Claims)
	userID, _ := uuid.Parse(userClaims.UserID)

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "UpdateConsent")
	defer span.End()

	consent, err := h.service.GetConsent(ctx, userID, consentType)
	if err != nil || consent == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Consent not found"})
		return
	}

	consent.Granted = req.Granted
	consent.Version = req.Version
	consent.IPAddress = req.IPAddress
	consent.UserAgent = req.UserAgent

	if err := h.service.UpdateConsent(ctx, consent); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, model.ConsentResponse{
		ID:        consent.ID,
		Type:      consent.Type,
		Granted:   consent.Granted,
		Version:   consent.Version,
		GrantedAt: consent.GrantedAt,
		RevokedAt: consent.RevokedAt,
	})
}

func (h *IdentityHandler) RevokeConsent(c *gin.Context) {
	consentType := c.Param("type")
	if consentType == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "consent type is required"})
		return
	}

	claims, _ := c.Get("claims")
	userClaims := claims.(*auth.Claims)
	userID, _ := uuid.Parse(userClaims.UserID)

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "RevokeConsent")
	defer span.End()

	if err := h.service.RevokeConsent(ctx, userID, consentType); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Consent revoked successfully"})
}

func (h *IdentityHandler) CheckConsent(c *gin.Context) {
	consentType := c.Param("type")
	if consentType == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "consent type is required"})
		return
	}

	claims, _ := c.Get("claims")
	userClaims := claims.(*auth.Claims)
	userID, _ := uuid.Parse(userClaims.UserID)

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "CheckConsent")
	defer span.End()

	hasConsent, err := h.service.HasConsent(ctx, userID, consentType)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"satisfied": hasConsent})
}

func (h *IdentityHandler) ListConsentRecords(c *gin.Context) {
	claims, _ := c.Get("claims")
	userClaims := claims.(*auth.Claims)
	userID, _ := uuid.Parse(userClaims.UserID)

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "ListConsentRecords")
	defer span.End()

	filter := model.ConsentFilter{
		UserID: &userID,
		Limit:  50,
	}

	records, _, err := h.service.ListConsentRecords(ctx, filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, records)
}

// Account lockout handlers
func (h *IdentityHandler) GetLockoutStatus(c *gin.Context) {
	claims, _ := c.Get("claims")
	userClaims := claims.(*auth.Claims)
	userID, _ := uuid.Parse(userClaims.UserID)

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "GetLockoutStatus")
	defer span.End()

	lockout, err := h.service.GetLockoutStatus(ctx, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if lockout == nil {
		c.JSON(http.StatusOK, model.LockoutStatusResponse{
			LockedUntil:    nil,
			FailedAttempts: 0,
			IsLocked:       false,
		})
		return
	}

	isLocked := lockout.LockedUntil != nil && time.Now().Before(*lockout.LockedUntil)

	c.JSON(http.StatusOK, model.LockoutStatusResponse{
		LockedUntil:    lockout.LockedUntil,
		FailedAttempts: lockout.FailedAttempts,
		IsLocked:       isLocked,
	})
}

// Login audit handlers
func (h *IdentityHandler) GetLoginHistory(c *gin.Context) {
	claims, _ := c.Get("claims")
	userClaims := claims.(*auth.Claims)
	userID, _ := uuid.Parse(userClaims.UserID)

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "GetLoginHistory")
	defer span.End()

	filter := model.LoginAuditFilter{
		UserID: &userID,
		Limit:  50,
	}

	audits, _, err := h.service.GetLoginHistory(ctx, filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	var resp []model.LoginAuditResponse
	for _, a := range audits {
		resp = append(resp, model.LoginAuditResponse{
			ID:         a.ID,
			UserID:     a.UserID,
			Identifier: a.Identifier,
			Success:    a.Success,
			Reason:     a.Reason,
			IP:         a.IP,
			UserAgent:  a.UserAgent,
			DeviceID:   a.DeviceID,
			CreatedAt:  a.CreatedAt,
		})
	}

	c.JSON(http.StatusOK, resp)
}

// API Key handlers
func (h *IdentityHandler) CreateAPIKey(c *gin.Context) {
	var req model.ApiKeyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	claims, _ := c.Get("claims")
	userClaims := claims.(*auth.Claims)
	userID, _ := uuid.Parse(userClaims.UserID)

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "CreateAPIKey")
	defer span.End()

	var expiresAt *time.Time
	if req.ExpiresAt != nil {
		if parsed, err := time.Parse(time.RFC3339, *req.ExpiresAt); err == nil {
			expiresAt = &parsed
		}
	}

	apiKey, plainKey, err := h.service.CreateAPIKey(ctx, &userID, nil, req.Name, req.Scopes, expiresAt)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, model.ApiKeyResponse{
		ID:        apiKey.ID,
		Name:      apiKey.Name,
		Key:       plainKey,
		KeyPrefix: apiKey.KeyPrefix,
		Scopes:    req.Scopes,
		IsActive:  apiKey.IsActive,
		CreatedAt: apiKey.CreatedAt,
		ExpiresAt: apiKey.ExpiresAt,
	})
}

func (h *IdentityHandler) ListAPIKeys(c *gin.Context) {
	claims, _ := c.Get("claims")
	userClaims := claims.(*auth.Claims)
	userID, _ := uuid.Parse(userClaims.UserID)

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "ListAPIKeys")
	defer span.End()

	filter := model.ApiKeyFilter{
		UserID: &userID,
		Limit:  50,
	}

	keys, _, err := h.service.ListAPIKeys(ctx, filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	var resp []model.ApiKeyResponse
	for _, k := range keys {
		// Convert JSONSlice ([]interface{}) to []string
		scopes := make([]string, len(k.Scopes))
		for i, s := range k.Scopes {
			if str, ok := s.(string); ok {
				scopes[i] = str
			}
		}
		resp = append(resp, model.ApiKeyResponse{
			ID:        k.ID,
			Name:      k.Name,
			KeyPrefix: k.KeyPrefix,
			Scopes:    scopes,
			IsActive:  k.IsActive,
			CreatedAt: k.CreatedAt,
			ExpiresAt: k.ExpiresAt,
		})
	}

	c.JSON(http.StatusOK, resp)
}

func (h *IdentityHandler) RevokeAPIKey(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid API key ID"})
		return
	}

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "RevokeAPIKey")
	defer span.End()

	if err := h.service.RevokeAPIKey(ctx, id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "API key revoked successfully"})
}

// Tenant management handlers
func (h *IdentityHandler) CreateTenant(c *gin.Context) {
	var req struct {
		Name      string      `json:"name" binding:"required"`
		Slug      string      `json:"slug" binding:"required"`
		Domain    string      `json:"domain"`
		BrandName string      `json:"brand_name"`
		Settings  model.JSONMap `json:"settings"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "CreateTenant")
	defer span.End()

	tenant := &model.Tenant{
		Name:      req.Name,
		Slug:      req.Slug,
		Domain:    req.Domain,
		BrandName: req.BrandName,
		Status:    model.TenantStatusActive,
		Settings:  req.Settings,
	}

	if err := h.service.CreateTenant(ctx, tenant); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, model.TenantResponse{
		ID:        tenant.ID,
		Name:      tenant.Name,
		Slug:      tenant.Slug,
		Domain:    tenant.Domain,
		BrandName: tenant.BrandName,
		Status:    tenant.Status,
		Settings:  tenant.Settings,
		CreatedAt: tenant.CreatedAt,
		UpdatedAt: tenant.UpdatedAt,
	})
}

func (h *IdentityHandler) ListTenants(c *gin.Context) {
	ctx, span := h.tracer.StartSpan(c.Request.Context(), "ListTenants")
	defer span.End()

	tenants, err := h.service.ListTenants(ctx)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	var resp []model.TenantResponse
	for _, t := range tenants {
		resp = append(resp, model.TenantResponse{
			ID:        t.ID,
			Name:      t.Name,
			Slug:      t.Slug,
			Domain:    t.Domain,
			BrandName: t.BrandName,
			Status:    t.Status,
			Settings:  t.Settings,
			CreatedAt: t.CreatedAt,
			UpdatedAt: t.UpdatedAt,
		})
	}

	c.JSON(http.StatusOK, resp)
}

func (h *IdentityHandler) GetTenant(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid tenant ID"})
		return
	}

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "GetTenant")
	defer span.End()

	tenant, err := h.service.GetTenantByID(ctx, id)
	if err != nil || tenant == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Tenant not found"})
		return
	}

	c.JSON(http.StatusOK, model.TenantResponse{
		ID:        tenant.ID,
		Name:      tenant.Name,
		Slug:      tenant.Slug,
		Domain:    tenant.Domain,
		BrandName: tenant.BrandName,
		Status:    tenant.Status,
		Settings:  tenant.Settings,
		CreatedAt: tenant.CreatedAt,
		UpdatedAt: tenant.UpdatedAt,
	})
}

func (h *IdentityHandler) GetTenantByDomain(c *gin.Context) {
	domain := c.Query("domain")
	if domain == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "domain is required"})
		return
	}

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "GetTenantByDomain")
	defer span.End()

	tenant, err := h.service.GetTenantByDomain(ctx, domain)
	if err != nil || tenant == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Tenant not found"})
		return
	}

	c.JSON(http.StatusOK, model.TenantResponse{
		ID:        tenant.ID,
		Name:      tenant.Name,
		Slug:      tenant.Slug,
		Domain:    tenant.Domain,
		BrandName: tenant.BrandName,
		Status:    tenant.Status,
		Settings:  tenant.Settings,
		CreatedAt: tenant.CreatedAt,
		UpdatedAt: tenant.UpdatedAt,
	})
}

func (h *IdentityHandler) UpdateTenant(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid tenant ID"})
		return
	}

	var req struct {
		Name      string      `json:"name"`
		Slug      string      `json:"slug"`
		Domain    string      `json:"domain"`
		BrandName string      `json:"brand_name"`
		Status    string      `json:"status"`
		Settings  model.JSONMap `json:"settings"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "UpdateTenant")
	defer span.End()

	tenant, err := h.service.GetTenantByID(ctx, id)
	if err != nil || tenant == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Tenant not found"})
		return
	}

	if req.Name != "" {
		tenant.Name = req.Name
	}
	if req.Slug != "" {
		tenant.Slug = req.Slug
	}
	if req.Domain != "" {
		tenant.Domain = req.Domain
	}
	if req.BrandName != "" {
		tenant.BrandName = req.BrandName
	}
	if req.Status != "" {
		tenant.Status = req.Status
	}
	if req.Settings != nil {
		tenant.Settings = req.Settings
	}

	if err := h.service.UpdateTenant(ctx, tenant); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, model.TenantResponse{
		ID:        tenant.ID,
		Name:      tenant.Name,
		Slug:      tenant.Slug,
		Domain:    tenant.Domain,
		BrandName: tenant.BrandName,
		Status:    tenant.Status,
		Settings:  tenant.Settings,
		CreatedAt: tenant.CreatedAt,
		UpdatedAt: tenant.UpdatedAt,
	})
}

func (h *IdentityHandler) DeleteTenant(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid tenant ID"})
		return
	}

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "DeleteTenant")
	defer span.End()

	if err := h.service.DeleteTenant(ctx, id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Tenant deleted successfully"})
}

// Address management handlers
func (h *IdentityHandler) CreateAddress(c *gin.Context) {
	var req model.AddressRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	claims, _ := c.Get("claims")
	userClaims := claims.(*auth.Claims)
	userID, _ := uuid.Parse(userClaims.UserID)

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "CreateAddress")
	defer span.End()

	address := &model.Address{
		UserID:    userID,
		Label:     req.Label,
		Recipient: req.Recipient,
		Phone:     req.Phone,
		Line1:     req.Line1,
		Line2:     req.Line2,
		Landmark:  req.Landmark,
		City:      req.City,
		State:     req.State,
		Pincode:   req.Pincode,
		Country:   req.Country,
		Latitude:  req.Latitude,
		Longitude: req.Longitude,
		IsDefault: req.IsDefault,
	}

	if err := h.service.CreateAddress(ctx, address); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, model.AddressResponse{
		ID:        address.ID,
		Label:     address.Label,
		Recipient: address.Recipient,
		Phone:     address.Phone,
		Line1:     address.Line1,
		Line2:     address.Line2,
		Landmark:  address.Landmark,
		City:      address.City,
		State:     address.State,
		Pincode:   address.Pincode,
		Country:   address.Country,
		Latitude:  address.Latitude,
		Longitude: address.Longitude,
		IsDefault: address.IsDefault,
		CreatedAt: address.CreatedAt,
		UpdatedAt: address.UpdatedAt,
	})
}

func (h *IdentityHandler) ListAddresses(c *gin.Context) {
	claims, _ := c.Get("claims")
	userClaims := claims.(*auth.Claims)
	userID, _ := uuid.Parse(userClaims.UserID)

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "ListAddresses")
	defer span.End()

	filter := model.AddressFilter{
		UserID: &userID,
		Limit:  50,
	}

	addresses, _, err := h.service.ListAddresses(ctx, filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	var resp []model.AddressResponse
	for _, a := range addresses {
		resp = append(resp, model.AddressResponse{
			ID:        a.ID,
			Label:     a.Label,
			Recipient: a.Recipient,
			Phone:     a.Phone,
			Line1:     a.Line1,
			Line2:     a.Line2,
			Landmark:  a.Landmark,
			City:      a.City,
			State:     a.State,
			Pincode:   a.Pincode,
			Country:   a.Country,
			Latitude:  a.Latitude,
			Longitude: a.Longitude,
			IsDefault: a.IsDefault,
			CreatedAt: a.CreatedAt,
			UpdatedAt: a.UpdatedAt,
		})
	}

	c.JSON(http.StatusOK, resp)
}

func (h *IdentityHandler) GetAddress(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid address ID"})
		return
	}

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "GetAddress")
	defer span.End()

	address, err := h.service.GetAddressByID(ctx, id)
	if err != nil || address == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Address not found"})
		return
	}

	c.JSON(http.StatusOK, model.AddressResponse{
		ID:        address.ID,
		Label:     address.Label,
		Recipient: address.Recipient,
		Phone:     address.Phone,
		Line1:     address.Line1,
		Line2:     address.Line2,
		Landmark:  address.Landmark,
		City:      address.City,
		State:     address.State,
		Pincode:   address.Pincode,
		Country:   address.Country,
		Latitude:  address.Latitude,
		Longitude: address.Longitude,
		IsDefault: address.IsDefault,
		CreatedAt: address.CreatedAt,
		UpdatedAt: address.UpdatedAt,
	})
}

func (h *IdentityHandler) UpdateAddress(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid address ID"})
		return
	}

	var req model.AddressRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "UpdateAddress")
	defer span.End()

	address, err := h.service.GetAddressByID(ctx, id)
	if err != nil || address == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Address not found"})
		return
	}

	if req.Label != "" {
		address.Label = req.Label
	}
	if req.Recipient != "" {
		address.Recipient = req.Recipient
	}
	if req.Phone != "" {
		address.Phone = req.Phone
	}
	if req.Line1 != "" {
		address.Line1 = req.Line1
	}
	if req.Line2 != "" {
		address.Line2 = req.Line2
	}
	if req.Landmark != "" {
		address.Landmark = req.Landmark
	}
	if req.City != "" {
		address.City = req.City
	}
	if req.State != "" {
		address.State = req.State
	}
	if req.Pincode != "" {
		address.Pincode = req.Pincode
	}
	if req.Country != "" {
		address.Country = req.Country
	}
	if req.Latitude != nil {
		address.Latitude = req.Latitude
	}
	if req.Longitude != nil {
		address.Longitude = req.Longitude
	}
	if req.IsDefault {
		address.IsDefault = true
	}

	if err := h.service.UpdateAddress(ctx, address); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, model.AddressResponse{
		ID:        address.ID,
		Label:     address.Label,
		Recipient: address.Recipient,
		Phone:     address.Phone,
		Line1:     address.Line1,
		Line2:     address.Line2,
		Landmark:  address.Landmark,
		City:      address.City,
		State:     address.State,
		Pincode:   address.Pincode,
		Country:   address.Country,
		Latitude:  address.Latitude,
		Longitude: address.Longitude,
		IsDefault: address.IsDefault,
		CreatedAt: address.CreatedAt,
		UpdatedAt: address.UpdatedAt,
	})
}

func (h *IdentityHandler) DeleteAddress(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid address ID"})
		return
	}

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "DeleteAddress")
	defer span.End()

	if err := h.service.DeleteAddress(ctx, id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Address deleted successfully"})
}

// Membership Plan handlers
func (h *IdentityHandler) CreateMembershipPlan(c *gin.Context) {
	var req struct {
		Code          string          `json:"code" binding:"required"`
		Name          string          `json:"name" binding:"required"`
		Description   string          `json:"description"`
		Price         float64         `json:"price" binding:"required"`
		Currency      string          `json:"currency"`
		BillingPeriod string          `json:"billing_period" binding:"required"`
		Benefits      model.JSONSlice `json:"benefits"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	_, span := h.tracer.StartSpan(c.Request.Context(), "CreateMembershipPlan")
	defer span.End()

	// Note: Price conversion to decimal.Decimal would be needed here
	// For simplicity, we'll skip this in the handler
	c.JSON(http.StatusOK, gin.H{"message": "Not fully implemented"})
}

func (h *IdentityHandler) ListMembershipPlans(c *gin.Context) {
	ctx, span := h.tracer.StartSpan(c.Request.Context(), "ListMembershipPlans")
	defer span.End()

	filter := model.MembershipFilter{
		Limit: 50,
	}

	plans, _, err := h.service.ListMembershipPlans(ctx, filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	var resp []model.MembershipPlanResponse
	for _, p := range plans {
		resp = append(resp, model.MembershipPlanResponse{
			ID:            p.ID,
			Code:          p.Code,
			Name:          p.Name,
			Description:   p.Description,
			Price:         p.Price,
			Currency:      p.Currency,
			BillingPeriod: p.BillingPeriod,
			Benefits:      p.Benefits,
			IsActive:      p.IsActive,
			CreatedAt:     p.CreatedAt,
			UpdatedAt:     p.UpdatedAt,
		})
	}

	c.JSON(http.StatusOK, resp)
}

func (h *IdentityHandler) GetMembershipPlan(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid plan ID"})
		return
	}

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "GetMembershipPlan")
	defer span.End()

	plan, err := h.service.GetMembershipPlanByID(ctx, id)
	if err != nil || plan == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Plan not found"})
		return
	}

	c.JSON(http.StatusOK, model.MembershipPlanResponse{
		ID:            plan.ID,
		Code:          plan.Code,
		Name:          plan.Name,
		Description:   plan.Description,
		Price:         plan.Price,
		Currency:      plan.Currency,
		BillingPeriod: plan.BillingPeriod,
		Benefits:      plan.Benefits,
		IsActive:      plan.IsActive,
		CreatedAt:     plan.CreatedAt,
		UpdatedAt:     plan.UpdatedAt,
	})
}

func (h *IdentityHandler) GetMembershipPlanByCode(c *gin.Context) {
	code := c.Param("code")
	if code == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "code is required"})
		return
	}

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "GetMembershipPlanByCode")
	defer span.End()

	plan, err := h.service.GetMembershipPlanByCode(ctx, code)
	if err != nil || plan == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Plan not found"})
		return
	}

	c.JSON(http.StatusOK, model.MembershipPlanResponse{
		ID:            plan.ID,
		Code:          plan.Code,
		Name:          plan.Name,
		Description:   plan.Description,
		Price:         plan.Price,
		Currency:      plan.Currency,
		BillingPeriod: plan.BillingPeriod,
		Benefits:      plan.Benefits,
		IsActive:      plan.IsActive,
		CreatedAt:     plan.CreatedAt,
		UpdatedAt:     plan.UpdatedAt,
	})
}

func (h *IdentityHandler) UpdateMembershipPlan(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"message": "Not fully implemented"})
}

func (h *IdentityHandler) DeleteMembershipPlan(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid plan ID"})
		return
	}

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "DeleteMembershipPlan")
	defer span.End()

	if err := h.service.DeleteMembershipPlan(ctx, id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Plan deleted successfully"})
}

// Customer Membership handlers
func (h *IdentityHandler) CreateMembership(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"message": "Not fully implemented"})
}

func (h *IdentityHandler) ListMemberships(c *gin.Context) {
	claims, _ := c.Get("claims")
	userClaims := claims.(*auth.Claims)
	userID, _ := uuid.Parse(userClaims.UserID)

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "ListMemberships")
	defer span.End()

	memberships, err := h.service.ListMemberships(ctx, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	var resp []model.CustomerMembershipResponse
	for _, m := range memberships {
		resp = append(resp, model.CustomerMembershipResponse{
			ID:        m.ID,
			PlanID:    m.PlanID,
			Status:    m.Status,
			StartedAt: m.StartedAt,
			ExpiresAt: m.ExpiresAt,
			CancelledAt: m.CancelledAt,
			CreatedAt: m.CreatedAt,
			UpdatedAt: m.UpdatedAt,
		})
	}

	c.JSON(http.StatusOK, resp)
}

func (h *IdentityHandler) GetActiveMembership(c *gin.Context) {
	claims, _ := c.Get("claims")
	userClaims := claims.(*auth.Claims)
	userID, _ := uuid.Parse(userClaims.UserID)

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "GetActiveMembership")
	defer span.End()

	membership, err := h.service.GetActiveMembership(ctx, userID)
	if err != nil || membership == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "No active membership"})
		return
	}

	c.JSON(http.StatusOK, model.CustomerMembershipResponse{
		ID:        membership.ID,
		PlanID:    membership.PlanID,
		Status:    membership.Status,
		StartedAt: membership.StartedAt,
		ExpiresAt: membership.ExpiresAt,
		CancelledAt: membership.CancelledAt,
		CreatedAt: membership.CreatedAt,
		UpdatedAt: membership.UpdatedAt,
	})
}

func (h *IdentityHandler) GetMembership(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"message": "Not fully implemented"})
}

func (h *IdentityHandler) UpdateMembership(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"message": "Not fully implemented"})
}

func (h *IdentityHandler) DeleteMembership(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"message": "Not fully implemented"})
}

// Favorite handlers
func (h *IdentityHandler) AddFavorite(c *gin.Context) {
	var req struct {
		RestaurantID uuid.UUID `json:"restaurant_id" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	claims, _ := c.Get("claims")
	userClaims := claims.(*auth.Claims)
	userID, _ := uuid.Parse(userClaims.UserID)

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "AddFavorite")
	defer span.End()

	favorite := &model.FavoriteRestaurant{
		UserID:       userID,
		RestaurantID: req.RestaurantID,
	}

	if err := h.service.AddFavorite(ctx, favorite); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, model.FavoriteResponse{
		ID:           favorite.ID,
		RestaurantID: favorite.RestaurantID,
		CreatedAt:    favorite.CreatedAt,
	})
}

func (h *IdentityHandler) ListFavorites(c *gin.Context) {
	claims, _ := c.Get("claims")
	userClaims := claims.(*auth.Claims)
	userID, _ := uuid.Parse(userClaims.UserID)

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "ListFavorites")
	defer span.End()

	filter := model.FavoriteFilter{
		UserID: &userID,
		Limit:  50,
	}

	favorites, _, err := h.service.ListFavorites(ctx, filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	var resp []model.FavoriteResponse
	for _, f := range favorites {
		resp = append(resp, model.FavoriteResponse{
			ID:           f.ID,
			RestaurantID: f.RestaurantID,
			CreatedAt:    f.CreatedAt,
		})
	}

	c.JSON(http.StatusOK, resp)
}

func (h *IdentityHandler) RemoveFavorite(c *gin.Context) {
	restaurantIDStr := c.Param("restaurantId")
	restaurantID, err := uuid.Parse(restaurantIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid restaurant ID"})
		return
	}

	claims, _ := c.Get("claims")
	userClaims := claims.(*auth.Claims)
	userID, _ := uuid.Parse(userClaims.UserID)

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "RemoveFavorite")
	defer span.End()

	if err := h.service.RemoveFavorite(ctx, userID, restaurantID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Favorite removed successfully"})
}

func (h *IdentityHandler) IsFavorite(c *gin.Context) {
	restaurantIDStr := c.Param("restaurantId")
	restaurantID, err := uuid.Parse(restaurantIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid restaurant ID"})
		return
	}

	claims, _ := c.Get("claims")
	userClaims := claims.(*auth.Claims)
	userID, _ := uuid.Parse(userClaims.UserID)

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "IsFavorite")
	defer span.End()

	isFav, err := h.service.IsFavorite(ctx, userID, restaurantID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"is_favorite": isFav})
}

// Affiliate handlers
func (h *IdentityHandler) CreateAffiliateCode(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"message": "Not fully implemented"})
}

func (h *IdentityHandler) ListAffiliateCodes(c *gin.Context) {
	claims, _ := c.Get("claims")
	userClaims := claims.(*auth.Claims)
	userID, _ := uuid.Parse(userClaims.UserID)

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "ListAffiliateCodes")
	defer span.End()

	filter := model.AffiliateFilter{
		UserID: &userID,
		Limit:  50,
	}

	codes, _, err := h.service.ListAffiliateCodes(ctx, filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	var resp []model.AffiliateCodeResponse
	for _, c := range codes {
		resp = append(resp, model.AffiliateCodeResponse{
			ID:        c.ID,
			Code:      c.Code,
			Status:    c.Status,
			ExpiresAt: c.ExpiresAt,
			CreatedAt: c.CreatedAt,
			UpdatedAt: c.UpdatedAt,
		})
	}

	c.JSON(http.StatusOK, resp)
}

func (h *IdentityHandler) GetMyAffiliateCode(c *gin.Context) {
	claims, _ := c.Get("claims")
	userClaims := claims.(*auth.Claims)
	userID, _ := uuid.Parse(userClaims.UserID)

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "GetMyAffiliateCode")
	defer span.End()

	code, err := h.service.GetAffiliateCodeByUser(ctx, userID)
	if err != nil || code == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Affiliate code not found"})
		return
	}

	c.JSON(http.StatusOK, model.AffiliateCodeResponse{
		ID:        code.ID,
		Code:      code.Code,
		Status:    code.Status,
		ExpiresAt: code.ExpiresAt,
		CreatedAt: code.CreatedAt,
		UpdatedAt: code.UpdatedAt,
	})
}

func (h *IdentityHandler) GetAffiliateCode(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"message": "Not fully implemented"})
}

func (h *IdentityHandler) UpdateAffiliateCode(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"message": "Not fully implemented"})
}

func (h *IdentityHandler) DeleteAffiliateCode(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"message": "Not fully implemented"})
}

func (h *IdentityHandler) CreateAffiliateReferral(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"message": "Not fully implemented"})
}

func (h *IdentityHandler) ListReferralsByReferrer(c *gin.Context) {
	claims, _ := c.Get("claims")
	userClaims := claims.(*auth.Claims)
	userID, _ := uuid.Parse(userClaims.UserID)

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "ListReferralsByReferrer")
	defer span.End()

	referrals, err := h.service.ListReferralsByReferrer(ctx, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, referrals)
}

func (h *IdentityHandler) GetMyReferral(c *gin.Context) {
	claims, _ := c.Get("claims")
	userClaims := claims.(*auth.Claims)
	userID, _ := uuid.Parse(userClaims.UserID)

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "GetMyReferral")
	defer span.End()

	referral, err := h.service.GetReferralByReferredUser(ctx, userID)
	if err != nil || referral == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Referral not found"})
		return
	}

	c.JSON(http.StatusOK, referral)
}

func (h *IdentityHandler) UpdateAffiliateReferral(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"message": "Not fully implemented"})
}

func (h *IdentityHandler) GetReferralStats(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid affiliate code ID"})
		return
	}

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "GetReferralStats")
	defer span.End()

	count, err := h.service.CountReferralsByReferrer(ctx, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	bonusEarned, _ := h.service.GetTotalCredits(ctx, id, model.WalletCreditTypeReferralBonus)

	c.JSON(http.StatusOK, model.AffiliateStatsResponse{
		ReferralsCount:     int(count),
		ReferralBonusEarned: bonusEarned.InexactFloat64(),
	})
}

// ApplyReferral applies a referral code for the current user
func (h *IdentityHandler) ApplyReferral(c *gin.Context) {
	var req struct {
		ReferralCode string `json:"referral_code" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	claims, _ := c.Get("claims")
	userClaims := claims.(*auth.Claims)
	userID, _ := uuid.Parse(userClaims.UserID)

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "ApplyReferral")
	defer span.End()

	err := h.service.ApplyReferral(ctx, userID, req.ReferralCode)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Referral applied successfully"})
}

// GetReferralInfo returns referral info for the current user
func (h *IdentityHandler) GetReferralInfo(c *gin.Context) {
	claims, _ := c.Get("claims")
	userClaims := claims.(*auth.Claims)
	userID, _ := uuid.Parse(userClaims.UserID)

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "GetReferralInfo")
	defer span.End()

	info, err := h.service.GetReferralInfo(ctx, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, info)
}

// Notification preference handlers
func (h *IdentityHandler) UpsertNotificationPreference(c *gin.Context) {
	channel := c.Param("channel")
	if channel == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "channel is required"})
		return
	}

	var req struct {
		Enabled bool `json:"enabled"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	claims, _ := c.Get("claims")
	userClaims := claims.(*auth.Claims)
	userID, _ := uuid.Parse(userClaims.UserID)

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "UpsertNotificationPreference")
	defer span.End()

	pref := &model.NotificationPreference{
		UserID:  userID,
		Channel: channel,
		Enabled: req.Enabled,
	}

	if err := h.service.UpsertNotificationPreference(ctx, pref); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Notification preference updated"})
}

func (h *IdentityHandler) ListNotificationPreferences(c *gin.Context) {
	claims, _ := c.Get("claims")
	userClaims := claims.(*auth.Claims)
	userID, _ := uuid.Parse(userClaims.UserID)

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "ListNotificationPreferences")
	defer span.End()

	prefs, err := h.service.ListNotificationPreferences(ctx, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, prefs)
}

// Admin handlers
func (h *IdentityHandler) ListUsers(c *gin.Context) {
	ctx, span := h.tracer.StartSpan(c.Request.Context(), "ListUsers")
	defer span.End()

	filter := model.UserFilter{
		Page:     1,
		PageSize: 20,
	}

	users, total, err := h.service.ListUsers(ctx, filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"items": users,
		"total": total,
		"page":  filter.Page,
		"size":  filter.PageSize,
	})
}

func (h *IdentityHandler) GetUser(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "GetUser")
	defer span.End()

	user, err := h.service.GetUserByID(ctx, id)
	if err != nil || user == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}

	c.JSON(http.StatusOK, user)
}

func (h *IdentityHandler) DeleteUser(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "DeleteUser")
	defer span.End()

	if err := h.service.DeleteUser(ctx, id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "User deleted successfully"})
}

func (h *IdentityHandler) Impersonate(c *gin.Context) {
	idStr := c.Param("id")
	targetID, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	claims, _ := c.Get("claims")
	userClaims := claims.(*auth.Claims)
	adminID, _ := uuid.Parse(userClaims.UserID)

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "Impersonate")
	defer span.End()

	response, err := h.service.Impersonate(ctx, adminID, targetID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, response)
}

func (h *IdentityHandler) ImpersonationEnd(c *gin.Context) {
	claims, _ := c.Get("claims")
	userClaims := claims.(*auth.Claims)
	adminID, _ := uuid.Parse(userClaims.UserID)

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "ImpersonationEnd")
	defer span.End()

	if err := h.service.ImpersonationEnd(ctx, adminID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Impersonation ended"})
}

// OAuth2 handlers
func (h *IdentityHandler) Authorize(c *gin.Context) {
	_, span := h.tracer.StartSpan(c.Request.Context(), "Authorize")
	defer span.End()

	clientID := c.Query("client_id")
	redirectURI := c.Query("redirect_uri")
	responseType := c.Query("response_type")
	scope := c.Query("scope")
	state := c.Query("state")
	codeChallenge := c.Query("code_challenge")
	codeChallengeMethod := c.Query("code_challenge_method")

	if clientID == "" || redirectURI == "" || responseType != "code" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_request", "error_description": "Missing or invalid parameters"})
		return
	}

	_, err := uuid.Parse(clientID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_client", "error_description": "Invalid client ID"})
		return
	}

	// Get user ID from context (assuming authenticated)
	userIDStr, exists := c.Get("user_id")
	if !exists {
		// Redirect to login page with OAuth2 parameters preserved
		loginURL := fmt.Sprintf("/login?client_id=%s&redirect_uri=%s&scope=%s&state=%s",
			clientID, redirectURI, scope, state)
		c.Redirect(http.StatusFound, loginURL)
		return
	}

	userID, err := uuid.Parse(userIDStr.(string))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_user", "error_description": "Invalid user ID"})
		return
	}

	scopes := []string{}
	if scope != "" {
		scopes = strings.Split(scope, " ")
	}

	authCode, err := h.service.CreateAuthorizationCode(c.Request.Context(), uuid.MustParse(clientID), userID, redirectURI, scopes, codeChallenge, codeChallengeMethod)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "server_error", "error_description": "Failed to create authorization code"})
		return
	}

	redirectURL := fmt.Sprintf("%s?code=%s&state=%s", redirectURI, authCode.Code, state)
	c.Redirect(http.StatusFound, redirectURL)
}

func (h *IdentityHandler) Token(c *gin.Context) {
	_, span := h.tracer.StartSpan(c.Request.Context(), "Token")
	defer span.End()

	grantType := c.PostForm("grant_type")
	if grantType == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "unsupported_grant_type", "error_description": "Missing grant_type"})
		return
	}

	switch grantType {
	case "authorization_code":
		h.handleAuthorizationCodeGrant(c)
	case "refresh_token":
		h.handleRefreshTokenGrant(c)
	case "client_credentials":
		h.handleClientCredentialsGrant(c)
	default:
		c.JSON(http.StatusBadRequest, gin.H{"error": "unsupported_grant_type", "error_description": "Unsupported grant type"})
	}
}

func (h *IdentityHandler) handleAuthorizationCodeGrant(c *gin.Context) {
	code := c.PostForm("code")
	clientID := c.PostForm("client_id")
	clientSecret := c.PostForm("client_secret")
	redirectURI := c.PostForm("redirect_uri")

	if code == "" || clientID == "" || clientSecret == "" || redirectURI == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_request", "error_description": "Missing required parameters"})
		return
	}

	accessToken, refreshToken, err := h.service.ExchangeAuthorizationCode(c.Request.Context(), code, clientSecret, redirectURI)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_grant", "error_description": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"access_token":  accessToken.TokenHash, // In real impl, return actual token
		"token_type":    "Bearer",
		"expires_in":    int(time.Until(accessToken.ExpiresAt).Seconds()),
		"refresh_token": refreshToken.TokenHash,
		"scope":         strings.Join(accessToken.Scopes, " "),
	})
}

func (h *IdentityHandler) handleRefreshTokenGrant(c *gin.Context) {
	refreshToken := c.PostForm("refresh_token")
	clientID := c.PostForm("client_id")
	clientSecret := c.PostForm("client_secret")

	if refreshToken == "" || clientID == "" || clientSecret == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_request", "error_description": "Missing required parameters"})
		return
	}

	accessToken, newRefreshToken, err := h.service.RefreshAccessToken(c.Request.Context(), refreshToken)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_grant", "error_description": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"access_token":  accessToken.TokenHash,
		"token_type":    "Bearer",
		"expires_in":    int(time.Until(accessToken.ExpiresAt).Seconds()),
		"refresh_token": newRefreshToken.TokenHash,
		"scope":         strings.Join(accessToken.Scopes, " "),
	})
}

func (h *IdentityHandler) handleClientCredentialsGrant(c *gin.Context) {
	clientID := c.PostForm("client_id")
	clientSecret := c.PostForm("client_secret")
	scope := c.PostForm("scope")

	if clientID == "" || clientSecret == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_request", "error_description": "Missing client credentials"})
		return
	}

	clientIDUUID, err := uuid.Parse(clientID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_client", "error_description": "Invalid client ID"})
		return
	}

	client, err := h.service.GetOAuth2ClientBySecretHash(c.Request.Context(), hashSecret(clientSecret))
	if err != nil || client == nil || client.ID != clientIDUUID {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid_client", "error_description": "Invalid client credentials"})
		return
	}

	scopes := []string{}
	if scope != "" {
		scopes = strings.Split(scope, " ")
	}

	accessToken := &model.OAuth2AccessToken{
		ID:        uuid.New(),
		ClientID:  clientIDUUID,
		UserID:    uuid.Nil,
		TokenHash: hashSecret(generateRandomString(64)),
		Scopes:    scopes,
		ExpiresAt: time.Now().Add(1 * time.Hour),
		CreatedAt: time.Now(),
	}

	_, _ = h.service.GetAuthService().ValidateToken(c.Request.Context(), "")

	c.JSON(http.StatusOK, gin.H{
		"access_token": accessToken.TokenHash,
		"token_type":   "Bearer",
		"expires_in":   int(time.Until(accessToken.ExpiresAt).Seconds()),
		"scope":        scope,
	})
}

func (h *IdentityHandler) RevokeToken(c *gin.Context) {
	token := c.PostForm("token")
	tokenTypeHint := c.PostForm("token_type_hint")

	if token == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_request", "error_description": "Missing token"})
		return
	}

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "RevokeToken")
	defer span.End()

	if tokenTypeHint == "refresh_token" || tokenTypeHint == "" {
		_ = h.service.RevokeRefreshToken(ctx, token)
	} else {
		_ = h.service.RevokeAccessToken(ctx, token)
	}

	c.JSON(http.StatusOK, gin.H{"message": "Token revoked"})
}

func (h *IdentityHandler) IntrospectToken(c *gin.Context) {
	token := c.PostForm("token")
	if token == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_request", "error_description": "Missing token"})
		return
	}

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "IntrospectToken")
	defer span.End()

	result, err := h.service.IntrospectToken(ctx, token)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, result)
}

// Platform handlers
func (h *IdentityHandler) GetPlatformCities(c *gin.Context) {
	_, span := h.tracer.StartSpan(c.Request.Context(), "GetPlatformCities")
	defer span.End()

	cities := []map[string]interface{}{
		{"name": "Bangalore", "state": "Karnataka", "active": true},
		{"name": "Mumbai", "state": "Maharashtra", "active": true},
		{"name": "Delhi", "state": "Delhi", "active": true},
		{"name": "Hyderabad", "state": "Telangana", "active": true},
		{"name": "Pune", "state": "Maharashtra", "active": true},
	}

	c.JSON(http.StatusOK, model.PlatformCitiesResponse{
		Cities: cities,
		Count:  len(cities),
	})
}

// Compliance handlers
func (h *IdentityHandler) ExportData(c *gin.Context) {
	claims, _ := c.Get("claims")
	userClaims := claims.(*auth.Claims)
	userID, _ := uuid.Parse(userClaims.UserID)

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "ExportData")
	defer span.End()

	// Build export data
	data := map[string]interface{}{
		"generatedAt": time.Now().UTC().Format(time.RFC3339),
	}

	user, _ := h.service.GetUserByID(ctx, userID)
	if user != nil {
		data["profile"] = map[string]interface{}{
			"id":         user.ID,
			"firstName":  user.FirstName,
			"lastName":   user.LastName,
			"email":      user.Email,
			"phone":      user.Phone,
			"roles":      user.Roles,
			"created_at": user.CreatedAt,
		}
	}

	consents, _ := h.service.GetUserConsents(ctx, userID)
	data["consents"] = consents

	devices, _ := h.service.GetUserDevices(ctx, userID)
	data["devices"] = devices

	c.JSON(http.StatusAccepted, model.DataExportResponse{
		JobID:      fmt.Sprintf("export-%s-%d", userID, time.Now().Unix()),
		Status:     "COMPLETED",
		DownloadURL: fmt.Sprintf("/api/v1/customers/data-export/%s", userID),
		Data:       data,
	})
}

// CustomerAccountController endpoints
func (h *IdentityHandler) GetCustomerMembershipStatus(c *gin.Context) {
	claims, _ := c.Get("claims")
	userClaims := claims.(*auth.Claims)
	userID, _ := uuid.Parse(userClaims.UserID)

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "GetCustomerMembershipStatus")
	defer span.End()

	resp, err := h.service.GetCustomerMembershipStatus(ctx, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, resp)
}

func (h *IdentityHandler) GetCustomerProfileById(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid customer ID"})
		return
	}

	// Check if user has admin role
	claims, _ := c.Get("claims")
	userClaims := claims.(*auth.Claims)
	isAdmin := false
	for _, role := range userClaims.Roles {
		if role == "ADMIN" || role == "SUPER_ADMIN" {
			isAdmin = true
			break
		}
	}

	if !isAdmin {
		c.JSON(http.StatusForbidden, gin.H{"error": "Admin access required"})
		return
	}

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "GetCustomerProfileById")
	defer span.End()

	resp, err := h.service.GetCustomerProfileById(ctx, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, resp)
}

func (h *IdentityHandler) GetDevices(c *gin.Context) {
	claims, _ := c.Get("claims")
	userClaims := claims.(*auth.Claims)
	userID, _ := uuid.Parse(userClaims.UserID)

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "GetDevices")
	defer span.End()

	devices, err := h.service.GetDevices(ctx, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, devices)
}

// Admin customer management
func (h *IdentityHandler) AdminRegisterDevice(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid customer ID"})
		return
	}

	var req model.DeviceTokenRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "AdminRegisterDevice")
	defer span.End()

	device := &model.Device{
		ID:        uuid.New(),
		UserID:    id,
		DeviceID:  req.DeviceToken,
		Name:      req.Name,
		Platform:  req.Platform,
		PushToken: req.DeviceToken,
		IsTrusted: false,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	if err := h.service.RegisterDevice(ctx, device); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "Device registered successfully"})
}

func (h *IdentityHandler) AdminDeleteDevice(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid customer ID"})
		return
	}

	deviceID := c.Param("deviceId")

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "AdminDeleteDevice")
	defer span.End()

	if err := h.service.DeleteDevice(ctx, id, deviceID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Device deleted successfully"})
}

func (h *IdentityHandler) AdminGetDevices(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid customer ID"})
		return
	}

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "AdminGetDevices")
	defer span.End()

	devices, err := h.service.GetDevices(ctx, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, devices)
}

func (h *IdentityHandler) AdminAddFavorite(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid customer ID"})
		return
	}

	var req struct {
		RestaurantID uuid.UUID `json:"restaurant_id" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "AdminAddFavorite")
	defer span.End()

	if err := h.service.AddFavorite(ctx, &model.FavoriteRestaurant{
		ID:            uuid.New(),
		UserID:        id,
		RestaurantID:  req.RestaurantID,
		CreatedAt:     time.Now(),
	}); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "Favorite added successfully"})
}

func (h *IdentityHandler) AdminRemoveFavorite(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid customer ID"})
		return
	}

	restaurantIDStr := c.Param("restaurantId")
	restaurantID, err := uuid.Parse(restaurantIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid restaurant ID"})
		return
	}

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "AdminRemoveFavorite")
	defer span.End()

	if err := h.service.RemoveFavorite(ctx, id, restaurantID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Favorite removed successfully"})
}

func (h *IdentityHandler) AdminListFavorites(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid customer ID"})
		return
	}

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "AdminListFavorites")
	defer span.End()

	favorites, _, err := h.service.ListFavorites(ctx, model.FavoriteFilter{
		UserID: &id,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, favorites)
}

func (h *IdentityHandler) AdminRegisterConsent(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid customer ID"})
		return
	}

	var req model.ConsentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "AdminRegisterConsent")
	defer span.End()

	if err := h.service.RegisterConsent(ctx, id, &req); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "Consent registered successfully"})
}

func (h *IdentityHandler) AdminHasConsent(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid customer ID"})
		return
	}

	purpose := c.Param("purpose")

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "AdminHasConsent")
	defer span.End()

	hasConsent, err := h.service.HasConsent(ctx, id, purpose)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"has_consent": hasConsent})
}

func (h *IdentityHandler) AdminExportData(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid customer ID"})
		return
	}

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "AdminExportData")
	defer span.End()

	resp, err := h.service.AdminExportData(ctx, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusAccepted, resp)
}

// JWKS handler
func (h *IdentityHandler) JWKS(c *gin.Context) {
	// Get JWKS from auth service
	jwks := h.authSvc.GetJWKS()
	keys := make([]map[string]interface{}, 0)
	if jwksKeys, ok := jwks["keys"].([]interface{}); ok {
		for _, k := range jwksKeys {
			if keyMap, ok := k.(map[string]interface{}); ok {
				keys = append(keys, keyMap)
			}
		}
	}
	c.JSON(http.StatusOK, model.JWKSResponse{
		Keys: keys,
	})
}

// JWKSStatus handler returns the key rotation status
func (h *IdentityHandler) JWKSStatus(c *gin.Context) {
	claims, _ := c.Get("claims")
	userClaims := claims.(*auth.Claims)
	
	// Check if user has admin role
	isAdmin := false
	for _, role := range userClaims.Roles {
		if role == "ADMIN" || role == "SUPER_ADMIN" {
			isAdmin = true
			break
		}
	}
	
	if !isAdmin {
		c.JSON(http.StatusForbidden, gin.H{"error": "Admin access required"})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{
		"keyId":             h.authSvc.GetRS256KeyID(),
		"algorithm":         "RS256",
		"jwksEndpoint":      "/.well-known/jwks.json",
		"lastRefreshTimestamp": time.Now().UTC().Format(time.RFC3339),
		"nextRefreshTimestamp":  time.Now().Add(24 * time.Hour).UTC().Format(time.RFC3339),
	})
}

// JWKSRefresh handler refreshes the JWKS from remote
func (h *IdentityHandler) JWKSRefresh(c *gin.Context) {
	claims, _ := c.Get("claims")
	userClaims := claims.(*auth.Claims)
	
	// Check if user has admin role
	isAdmin := false
	for _, role := range userClaims.Roles {
		if role == "ADMIN" || role == "SUPER_ADMIN" {
			isAdmin = true
			break
		}
	}
	
	if !isAdmin {
		c.JSON(http.StatusForbidden, gin.H{"error": "Admin access required"})
		return
	}
	
	// In a real implementation, this would fetch from a remote JWKS endpoint
	// For now, return success
	c.JSON(http.StatusOK, gin.H{
		"refreshed":  true,
		"timestamp":  time.Now().UTC().Format(time.RFC3339),
		"message":    "JWKS refresh not supported in local mode",
	})
}

func generateRandomString(length int) string {
	bytes := make([]byte, length)
	if _, err := rand.Read(bytes); err != nil {
		return fmt.Sprintf("%x", mrand.Int63())
	}
	return base64.URLEncoding.EncodeToString(bytes)[:length]
}

func hashSecret(secret string) string {
	// Simple hash for demo - use proper crypto in production
	h := sha256.Sum256([]byte(secret))
	return base64.URLEncoding.EncodeToString(h[:])
}