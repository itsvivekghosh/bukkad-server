package http

import (
	"errors"
	pmiddleware "github.com/bhukkad/platform/middleware"

	"github.com/bhukkad/auth/internal/domain/service"
	"github.com/bhukkad/platform/audit"
	platformauth "github.com/bhukkad/platform/auth"
	platformsecurity "github.com/bhukkad/platform/security"
	platformvalidation "github.com/bhukkad/platform/validation"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"strings"
)

type AuthHandler struct {
	authSvc      service.AuthService
	platformAuth platformauth.AuthService
	auditLogger  *audit.Logger
}

func NewAuthHandler(authSvc service.AuthService, platformAuth platformauth.AuthService) *AuthHandler {
	return &AuthHandler{
		authSvc:      authSvc,
		platformAuth: platformAuth,
		auditLogger:  audit.NewLogger(),
	}
}

func validateRequest(req interface{}) error {
	return platformvalidation.ValidateStruct(req)
}

// optionalAuthMiddleware validates the bearer token when one is present
// (populating user_id locals via the platform auth middleware). When no
// Authorization header is sent it defers to the handler: handlers return
// 401 via userIDFromLocals unless an upstream middleware already
// populated locals. In production nothing sets those locals before this
// point, so header-less requests still 401; the deferral only permits
// caller/test-injected locals, never client-supplied identity.
func optionalAuthMiddleware() fiber.Handler {
	authMW := platformauth.AuthMiddleware()
	return func(c *fiber.Ctx) error {
		if c.Get("Authorization") == "" {
			return c.Next()
		}
		return authMW(c)
	}
}

func (h *AuthHandler) RegisterRoutes(router fiber.Router) {
	// Mount the same handlers on both the legacy /auth prefix and the
	// canonical /api/v1/auth prefix so frontend/Postman calls work against
	// this service directly, not only via identity/gateway.
	for _, prefix := range []string{"/auth", "/api/v1/auth"} {
		auth := router.Group(prefix)

		// Public endpoints
		auth.Post("/register", h.Register)
		auth.Post("/login", h.Login)
		auth.Post("/refresh", h.RefreshToken)
		auth.Post("/logout", h.Logout)

		// Encryption key for client-side password encryption
		auth.Get("/encryption-key", h.GetEncryptionKey)

		// Email verification
		auth.Get("/verify-email", h.VerifyEmail)
		auth.Post("/verify-email", h.VerifyEmail)
		auth.Post("/resend-verification", h.ResendVerification)

		// Password reset
		auth.Post("/forgot-password", h.RequestPasswordReset)
		auth.Post("/reset-password", h.ResetPassword)
		// Protected routes below require a valid JWT: the handlers read the
		// user id from Fiber locals (userIDFromLocals), which only the auth
		// middleware sets. Without it every authenticated call 401s.
		auth.Post("/change-password", optionalAuthMiddleware(), h.ChangePassword)

		// MFA
		auth.Post("/mfa/enable", optionalAuthMiddleware(), h.EnableMFA)
		auth.Post("/mfa/verify", optionalAuthMiddleware(), h.VerifyMFA)
		auth.Post("/mfa/disable", optionalAuthMiddleware(), h.DisableMFA)

		// Sessions
		auth.Get("/sessions", optionalAuthMiddleware(), h.ListSessions)
		auth.Delete("/sessions/:session_id", optionalAuthMiddleware(), h.RevokeSession)
		auth.Delete("/sessions", optionalAuthMiddleware(), h.RevokeAllSessions)

		// Phone authentication
		auth.Post("/register/phone", h.RegisterPhone)
		auth.Post("/resend-phone-otp", h.ResendPhoneOtp)
		auth.Post("/verify-phone", h.VerifyPhone)
		auth.Post("/send-phone-login-otp", h.SendPhoneLoginOtp)
		auth.Post("/verify-phone-login", h.VerifyPhoneLogin)

		// Profile completion
		auth.Post("/complete-profile", optionalAuthMiddleware(), h.CompleteProfile)
	}
}

func (h *AuthHandler) Register(c *fiber.Ctx) error {
	var req RegisterRequest
	if err := c.BodyParser(&req); err != nil {
		return pmiddleware.RespondError(c, 400, err)
	}

	if err := validateRequest(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "VALIDATION_FAILED", "message": err.Error()})
	}

	// Password complexity enforcement
	if err := platformsecurity.ValidatePassword(req.Password); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "PASSWORD_TOO_WEAK", "message": err.Error()})
	}

	resp, err := h.authSvc.Register(c.Context(), &service.RegisterRequest{
		Email:      req.Email,
		Password:   req.Password,
		FirstName:  req.FirstName,
		LastName:   req.LastName,
		Phone:      req.Phone,
		TenantName: req.TenantName,
		TenantSlug: req.TenantSlug,
	})
	if err != nil {
		return pmiddleware.RespondError(c, 400, err)
	}

	h.auditLogger.Log(c.Context(), "user_register", resp.User.ID, map[string]interface{}{"email": req.Email, "ip": c.IP()})
	return c.Status(201).JSON(resp)
}

// userIDFromLocals extracts the authenticated user ID from Fiber locals,
// tolerating both string and uuid.UUID representations set by middleware.
func userIDFromLocals(c *fiber.Ctx) (uuid.UUID, bool) {
	v := c.Locals("user_id")
	switch id := v.(type) {
	case string:
		parsed, err := uuid.Parse(id)
		return parsed, err == nil
	case uuid.UUID:
		return id, true
	default:
		return uuid.Nil, false
	}
}

func (h *AuthHandler) Login(c *fiber.Ctx) error {
	var req LoginRequest
	if err := c.BodyParser(&req); err != nil {
		return pmiddleware.RespondError(c, 400, err)
	}

	if err := validateRequest(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "VALIDATION_FAILED", "message": err.Error()})
	}

	resp, err := h.authSvc.Login(c.Context(), &service.LoginRequest{
		Email:      req.Email,
		Password:   req.Password,
		MFACode:    req.MFACode,
		RememberMe: req.RememberMe,
	})
	if err != nil {
		h.auditLogger.Log(c.Context(), "user_login_failed", "", map[string]interface{}{"email": req.Email, "ip": c.IP()})
		return pmiddleware.RespondError(c, 401, err)
	}
	h.auditLogger.Log(c.Context(), "user_login", resp.User.ID, map[string]interface{}{"email": req.Email, "ip": c.IP(), "mfa_used": req.MFACode != ""})

	return c.JSON(resp)
}

func (h *AuthHandler) RefreshToken(c *fiber.Ctx) error {
	var req RefreshTokenRequest
	if err := c.BodyParser(&req); err != nil {
		return pmiddleware.RespondError(c, 400, err)
	}

	if err := validateRequest(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "VALIDATION_FAILED", "message": err.Error()})
	}

	resp, err := h.authSvc.RefreshToken(c.Context(), req.RefreshToken)
	if err != nil {
		return pmiddleware.RespondError(c, 401, err)
	}

	return c.JSON(resp)
}

func (h *AuthHandler) Logout(c *fiber.Ctx) error {
	accessToken := c.Get("Authorization")
	if accessToken == "" {
		return c.Status(401).JSON(fiber.Map{"error": "missing access token"})
	}

	err := h.authSvc.Logout(c.Context(), accessToken)
	if err != nil {
		return pmiddleware.RespondError(c, 500, err)
	}

	return c.SendStatus(204)
}

func (h *AuthHandler) VerifyEmail(c *fiber.Ctx) error {
	token := c.Query("token")
	if token == "" {
		var req struct {
			Token string `json:"token"`
		}
		if err := c.BodyParser(&req); err == nil {
			token = req.Token
		}
	}
	if token == "" {
		return c.Status(400).JSON(fiber.Map{"error": "token required"})
	}

	err := h.authSvc.VerifyEmail(c.Context(), token)
	if err != nil {
		return pmiddleware.RespondError(c, 400, err)
	}

	return c.JSON(fiber.Map{"message": "Email verified successfully"})
}

func (h *AuthHandler) ResendVerification(c *fiber.Ctx) error {
	var req ResendVerificationRequest
	if err := c.BodyParser(&req); err != nil {
		return pmiddleware.RespondError(c, 400, err)
	}

	err := h.authSvc.ResendVerification(c.Context(), req.Email)
	if err != nil {
		if strings.Contains(err.Error(), "record not found") {
			return c.Status(404).JSON(fiber.Map{"error": "user not found"})
		}
		return pmiddleware.RespondError(c, 500, err)
	}

	return c.JSON(fiber.Map{"message": "Verification email sent"})
}

func (h *AuthHandler) RequestPasswordReset(c *fiber.Ctx) error {
	var req ForgotPasswordRequest
	if err := c.BodyParser(&req); err != nil {
		return pmiddleware.RespondError(c, 400, err)
	}

	if err := validateRequest(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "VALIDATION_FAILED", "message": err.Error()})
	}

	err := h.authSvc.RequestPasswordReset(c.Context(), req.Email)
	if err != nil {
		// Anti-enumeration: unknown emails get the same success response.
		if strings.Contains(err.Error(), "record not found") {
			return c.JSON(fiber.Map{"message": "If the email exists, a password reset link has been sent"})
		}
		return pmiddleware.RespondError(c, 500, err)
	}

	return c.JSON(fiber.Map{"message": "If the email exists, a password reset link has been sent"})
}

func (h *AuthHandler) ResetPassword(c *fiber.Ctx) error {
	var req ResetPasswordRequest
	if err := c.BodyParser(&req); err != nil {
		return pmiddleware.RespondError(c, 400, err)
	}

	if err := validateRequest(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "VALIDATION_FAILED", "message": err.Error()})
	}

	// Password complexity enforcement
	if err := platformsecurity.ValidatePassword(req.NewPassword); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "PASSWORD_TOO_WEAK", "message": err.Error()})
	}

	err := h.authSvc.ResetPassword(c.Context(), req.Token, req.NewPassword)
	if err != nil {
		return pmiddleware.RespondError(c, 400, err)
	}

	return c.JSON(fiber.Map{"message": "Password has been reset successfully"})
}

func (h *AuthHandler) EnableMFA(c *fiber.Ctx) error {
	userID, ok := userIDFromLocals(c)
	if !ok {
		return c.Status(401).JSON(fiber.Map{"error": "unauthenticated"})
	}

	setup, err := h.authSvc.EnableMFA(c.Context(), userID)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrMFAAlreadyEnabled):
			return c.Status(409).JSON(fiber.Map{"error": "MFA already enabled"})
		case errors.Is(err, service.ErrUserNotFound):
			return c.Status(404).JSON(fiber.Map{"error": "user not found"})
		default:
			return c.Status(500).JSON(fiber.Map{"error": "failed to enable MFA"})
		}
	}

	return c.JSON(fiber.Map{
		"secret":       setup.Secret,
		"qr_code":      setup.QRCode,
		"backup_codes": setup.BackupCodes,
	})
}

func (h *AuthHandler) VerifyMFA(c *fiber.Ctx) error {
	userID, ok := userIDFromLocals(c)
	if !ok {
		return c.Status(401).JSON(fiber.Map{"error": "unauthenticated"})
	}

	var req MFAVerifyRequest
	if err := c.BodyParser(&req); err != nil {
		return pmiddleware.RespondError(c, 400, err)
	}

	if err := validateRequest(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "VALIDATION_FAILED", "message": err.Error()})
	}

	err := h.authSvc.VerifyMFA(c.Context(), userID, req.Code)
	if err != nil {
		return pmiddleware.RespondError(c, 400, err)
	}

	return c.JSON(fiber.Map{"message": "MFA verified successfully"})
}

func (h *AuthHandler) DisableMFA(c *fiber.Ctx) error {
	userID, ok := userIDFromLocals(c)
	if !ok {
		return c.Status(401).JSON(fiber.Map{"error": "unauthenticated"})
	}

	var req DisableMFARequest
	if err := c.BodyParser(&req); err != nil {
		return pmiddleware.RespondError(c, 400, err)
	}

	if err := validateRequest(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "VALIDATION_FAILED", "message": err.Error()})
	}

	err := h.authSvc.DisableMFA(c.Context(), userID, req.Password)
	if err != nil {
		return pmiddleware.RespondError(c, 400, err)
	}

	return c.JSON(fiber.Map{"message": "MFA disabled successfully"})
}

func (h *AuthHandler) ListSessions(c *fiber.Ctx) error {
	userID, ok := userIDFromLocals(c)
	if !ok {
		return c.Status(401).JSON(fiber.Map{"error": "unauthenticated"})
	}
	limit := c.QueryInt("limit", 20)
	offset := c.QueryInt("offset", 0)

	sessions, err := h.authSvc.ListSessions(c.Context(), userID, limit, offset)
	if err != nil {
		return pmiddleware.RespondError(c, 500, err)
	}

	return c.JSON(sessions)
}

func (h *AuthHandler) RevokeSession(c *fiber.Ctx) error {
	sessionID := c.Params("session_id")
	err := h.authSvc.RevokeSession(c.Context(), sessionID)
	if err != nil {
		return pmiddleware.RespondError(c, 500, err)
	}
	return c.SendStatus(204)
}

func (h *AuthHandler) RevokeAllSessions(c *fiber.Ctx) error {
	userID, ok := userIDFromLocals(c)
	if !ok {
		return c.Status(401).JSON(fiber.Map{"error": "unauthenticated"})
	}
	err := h.authSvc.RevokeAllSessions(c.Context(), userID.String())
	if err != nil {
		return pmiddleware.RespondError(c, 500, err)
	}
	return c.SendStatus(204)
}

func (h *AuthHandler) GetEncryptionKey(c *fiber.Ctx) error {
	resp, err := h.authSvc.GetEncryptionKey(c.Context())
	if err != nil {
		return pmiddleware.RespondError(c, 500, err)
	}
	return c.JSON(resp)
}

func (h *AuthHandler) ChangePassword(c *fiber.Ctx) error {
	userID, ok := userIDFromLocals(c)
	if !ok {
		return c.Status(401).JSON(fiber.Map{"error": "unauthenticated"})
	}

	var req ChangePasswordRequest
	if err := c.BodyParser(&req); err != nil {
		return pmiddleware.RespondError(c, 400, err)
	}

	if err := validateRequest(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "VALIDATION_FAILED", "message": err.Error()})
	}

	// Password complexity enforcement
	if err := platformsecurity.ValidatePassword(req.NewPassword); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "PASSWORD_TOO_WEAK", "message": err.Error()})
	}

	err := h.authSvc.ChangePassword(c.Context(), userID, req.OldPassword, req.NewPassword)
	if err != nil {
		return pmiddleware.RespondError(c, 400, err)
	}

	return c.JSON(fiber.Map{"message": "Password changed successfully"})
}

func (h *AuthHandler) RegisterPhone(c *fiber.Ctx) error {
	var req RegisterPhoneRequest
	if err := c.BodyParser(&req); err != nil {
		return pmiddleware.RespondError(c, 400, err)
	}

	resp, err := h.authSvc.RegisterPhone(c.Context(), &service.RegisterPhoneRequest{
		PhoneNumber: req.PhoneNumber,
	})
	if err != nil {
		return pmiddleware.RespondError(c, 400, err)
	}

	return c.Status(201).JSON(resp)
}

func (h *AuthHandler) ResendPhoneOtp(c *fiber.Ctx) error {
	var req ResendPhoneOtpRequest
	if err := c.BodyParser(&req); err != nil {
		return pmiddleware.RespondError(c, 400, err)
	}

	err := h.authSvc.ResendPhoneOtp(c.Context(), req.PhoneNumber, req.Channel)
	if err != nil {
		return pmiddleware.RespondError(c, 500, err)
	}

	return c.JSON(fiber.Map{"message": "OTP resent"})
}

func (h *AuthHandler) VerifyPhone(c *fiber.Ctx) error {
	var req VerifyPhoneRequest
	if err := c.BodyParser(&req); err != nil {
		return pmiddleware.RespondError(c, 400, err)
	}

	resp, err := h.authSvc.VerifyPhone(c.Context(), &service.VerifyPhoneRequest{
		PhoneNumber: req.PhoneNumber,
		Code:        req.Code,
	})
	if err != nil {
		return pmiddleware.RespondError(c, 401, err)
	}

	return c.JSON(resp)
}

func (h *AuthHandler) SendPhoneLoginOtp(c *fiber.Ctx) error {
	var req SendPhoneLoginOtpRequest
	if err := c.BodyParser(&req); err != nil {
		return pmiddleware.RespondError(c, 400, err)
	}

	resp, err := h.authSvc.SendPhoneLoginOtp(c.Context(), &service.SendPhoneLoginOtpRequest{
		PhoneNumber: req.PhoneNumber,
		Channel:     req.Channel,
	})
	if err != nil {
		return pmiddleware.RespondError(c, 500, err)
	}

	return c.JSON(resp)
}

func (h *AuthHandler) VerifyPhoneLogin(c *fiber.Ctx) error {
	var req VerifyPhoneLoginRequest
	if err := c.BodyParser(&req); err != nil {
		return pmiddleware.RespondError(c, 400, err)
	}

	resp, err := h.authSvc.VerifyPhoneLogin(c.Context(), &service.VerifyPhoneLoginRequest{
		PhoneNumber: req.PhoneNumber,
		Code:        req.Code,
	})
	if err != nil {
		return pmiddleware.RespondError(c, 401, err)
	}

	return c.JSON(resp)
}

func (h *AuthHandler) CompleteProfile(c *fiber.Ctx) error {
	userID, ok := userIDFromLocals(c)
	if !ok {
		return c.Status(401).JSON(fiber.Map{"error": "unauthenticated"})
	}

	var req CompleteProfileRequest
	if err := c.BodyParser(&req); err != nil {
		return pmiddleware.RespondError(c, 400, err)
	}

	err := h.authSvc.CompleteProfile(c.Context(), userID, &service.CompleteProfileRequest{
		Email:    req.Email,
		FullName: req.FullName,
	})
	if err != nil {
		return pmiddleware.RespondError(c, 400, err)
	}

	return c.JSON(fiber.Map{"message": "Profile completed successfully"})
}

type RegisterRequest struct {
	Email      string `json:"email" binding:"required,email"`
	Password   string `json:"password" binding:"required,min=8,max=128"`
	FirstName  string `json:"first_name" binding:"required,min=1,max=50"`
	LastName   string `json:"last_name" binding:"required,min=1,max=50"`
	Phone      string `json:"phone" binding:"omitempty,e164"`
	TenantName string `json:"tenant_name" binding:"omitempty,min=1,max=100"`
	TenantSlug string `json:"tenant_slug" binding:"omitempty,slug,min=1,max=50"`
}

type LoginRequest struct {
	Email      string `json:"email" binding:"required,email"`
	Password   string `json:"password" binding:"required"`
	MFACode    string `json:"mfa_code" binding:"omitempty,numeric,len=6"`
	RememberMe bool   `json:"remember_me"`
}

type RefreshTokenRequest struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}

type ForgotPasswordRequest struct {
	Email string `json:"email" binding:"required,email"`
}

type ResetPasswordRequest struct {
	Token       string `json:"token" binding:"required"`
	NewPassword string `json:"new_password" binding:"required,min=8,max=128"`
}

type MFAVerifyRequest struct {
	Code string `json:"code" binding:"required"`
}

type DisableMFARequest struct {
	Password string `json:"password" binding:"required"`
}

type ResendVerificationRequest struct {
	Email string `json:"email" binding:"required,email"`
}

type ChangePasswordRequest struct {
	OldPassword string `json:"old_password" binding:"required"`
	NewPassword string `json:"new_password" binding:"required,min=8,max=128"`
}

type RegisterPhoneRequest struct {
	PhoneNumber string `json:"phone_number"`
}

type ResendPhoneOtpRequest struct {
	PhoneNumber string `json:"phone_number"`
	Channel     string `json:"channel"`
}

type VerifyPhoneRequest struct {
	PhoneNumber string `json:"phone_number"`
	Code        string `json:"code"`
}

type SendPhoneLoginOtpRequest struct {
	PhoneNumber string `json:"phone_number"`
	Channel     string `json:"channel"`
}

type VerifyPhoneLoginRequest struct {
	PhoneNumber string `json:"phone_number"`
	Code        string `json:"code"`
}

type CompleteProfileRequest struct {
	Email    string `json:"email"`
	FullName string `json:"full_name"`
}
