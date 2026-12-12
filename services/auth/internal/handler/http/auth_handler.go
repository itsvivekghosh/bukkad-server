package http

import (
	"github.com/bhukkad/auth/internal/domain/service"
	"github.com/bhukkad/platform/auth"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type AuthHandler struct {
	authSvc   service.AuthService
	platformAuth auth.AuthService
}

func NewAuthHandler(authSvc service.AuthService, platformAuth auth.AuthService) *AuthHandler {
	return &AuthHandler{
		authSvc:   authSvc,
		platformAuth: platformAuth,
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
	auth.Post("/change-password", h.ChangePassword)

	// MFA
	auth.Post("/mfa/enable", h.EnableMFA)
	auth.Post("/mfa/verify", h.VerifyMFA)
	auth.Post("/mfa/disable", h.DisableMFA)

	// Sessions
	auth.Get("/sessions", h.ListSessions)
	auth.Delete("/sessions/:session_id", h.RevokeSession)
	auth.Delete("/sessions", h.RevokeAllSessions)

	// Phone authentication
	auth.Post("/register/phone", h.RegisterPhone)
	auth.Post("/resend-phone-otp", h.ResendPhoneOtp)
	auth.Post("/verify-phone", h.VerifyPhone)
	auth.Post("/send-phone-login-otp", h.SendPhoneLoginOtp)
	auth.Post("/verify-phone-login", h.VerifyPhoneLogin)

	// Profile completion
	auth.Post("/complete-profile", h.CompleteProfile)
	}
}

func (h *AuthHandler) Register(c *fiber.Ctx) error {
	var req RegisterRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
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
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}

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
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}

	resp, err := h.authSvc.Login(c.Context(), &service.LoginRequest{
		Email:    req.Email,
		Password: req.Password,
		MFACode:  req.MFACode,
		RememberMe: req.RememberMe,
	})
	if err != nil {
		return c.Status(401).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(resp)
}

func (h *AuthHandler) RefreshToken(c *fiber.Ctx) error {
	var req RefreshTokenRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}

	resp, err := h.authSvc.RefreshToken(c.Context(), req.RefreshToken)
	if err != nil {
		return c.Status(401).JSON(fiber.Map{"error": err.Error()})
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
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.SendStatus(204)
}

func (h *AuthHandler) VerifyEmail(c *fiber.Ctx) error {
	token := c.Query("token")
	if token == "" {
		return c.Status(400).JSON(fiber.Map{"error": "token required"})
	}

	err := h.authSvc.VerifyEmail(c.Context(), token)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{"message": "Email verified successfully"})
}

func (h *AuthHandler) ResendVerification(c *fiber.Ctx) error {
	var req ResendVerificationRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}

	err := h.authSvc.ResendVerification(c.Context(), req.Email)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{"message": "Verification email sent"})
}

func (h *AuthHandler) RequestPasswordReset(c *fiber.Ctx) error {
	var req ForgotPasswordRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}

	err := h.authSvc.RequestPasswordReset(c.Context(), req.Email)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{"message": "If the email exists, a password reset link has been sent"})
}

func (h *AuthHandler) ResetPassword(c *fiber.Ctx) error {
	var req ResetPasswordRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}

	err := h.authSvc.ResetPassword(c.Context(), req.Token, req.NewPassword)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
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
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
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
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}

	err := h.authSvc.VerifyMFA(c.Context(), userID, req.Code)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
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
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}

	err := h.authSvc.DisableMFA(c.Context(), userID, req.Password)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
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
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(sessions)
}

func (h *AuthHandler) RevokeSession(c *fiber.Ctx) error {
	sessionID := c.Params("session_id")
	err := h.authSvc.RevokeSession(c.Context(), sessionID)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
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
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.SendStatus(204)
}

func (h *AuthHandler) GetEncryptionKey(c *fiber.Ctx) error {
	resp, err := h.authSvc.GetEncryptionKey(c.Context())
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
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
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}

	err := h.authSvc.ChangePassword(c.Context(), userID, req.OldPassword, req.NewPassword)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{"message": "Password changed successfully"})
}

func (h *AuthHandler) RegisterPhone(c *fiber.Ctx) error {
	var req RegisterPhoneRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}

	resp, err := h.authSvc.RegisterPhone(c.Context(), &service.RegisterPhoneRequest{
		PhoneNumber: req.PhoneNumber,
	})
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(201).JSON(resp)
}

func (h *AuthHandler) ResendPhoneOtp(c *fiber.Ctx) error {
	var req ResendPhoneOtpRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}

	err := h.authSvc.ResendPhoneOtp(c.Context(), req.PhoneNumber, req.Channel)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{"message": "OTP resent"})
}

func (h *AuthHandler) VerifyPhone(c *fiber.Ctx) error {
	var req VerifyPhoneRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}

	resp, err := h.authSvc.VerifyPhone(c.Context(), &service.VerifyPhoneRequest{
		PhoneNumber: req.PhoneNumber,
		Code:        req.Code,
	})
	if err != nil {
		return c.Status(401).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(resp)
}

func (h *AuthHandler) SendPhoneLoginOtp(c *fiber.Ctx) error {
	var req SendPhoneLoginOtpRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}

	resp, err := h.authSvc.SendPhoneLoginOtp(c.Context(), &service.SendPhoneLoginOtpRequest{
		PhoneNumber: req.PhoneNumber,
		Channel:     req.Channel,
	})
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(resp)
}

func (h *AuthHandler) VerifyPhoneLogin(c *fiber.Ctx) error {
	var req VerifyPhoneLoginRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}

	resp, err := h.authSvc.VerifyPhoneLogin(c.Context(), &service.VerifyPhoneLoginRequest{
		PhoneNumber: req.PhoneNumber,
		Code:        req.Code,
	})
	if err != nil {
		return c.Status(401).JSON(fiber.Map{"error": err.Error()})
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
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}

	err := h.authSvc.CompleteProfile(c.Context(), userID, &service.CompleteProfileRequest{
		Email:    req.Email,
		FullName: req.FullName,
	})
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{"message": "Profile completed successfully"})
}

type RegisterRequest struct {
	Email      string `json:"email"`
	Password   string `json:"password"`
	FirstName  string `json:"first_name"`
	LastName   string `json:"last_name"`
	Phone      string `json:"phone"`
	TenantName string `json:"tenant_name"`
	TenantSlug string `json:"tenant_slug"`
}

type LoginRequest struct {
	Email      string `json:"email"`
	Password   string `json:"password"`
	MFACode    string `json:"mfa_code"`
	RememberMe bool   `json:"remember_me"`
}

type RefreshTokenRequest struct {
	RefreshToken string `json:"refresh_token"`
}

type ForgotPasswordRequest struct {
	Email string `json:"email"`
}

type ResetPasswordRequest struct {
	Token       string `json:"token"`
	NewPassword string `json:"new_password"`
}

type MFAVerifyRequest struct {
	Code string `json:"code"`
}

type DisableMFARequest struct {
	Password string `json:"password"`
}

type ResendVerificationRequest struct {
	Email string `json:"email"`
}

type ChangePasswordRequest struct {
	OldPassword string `json:"old_password"`
	NewPassword string `json:"new_password"`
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

