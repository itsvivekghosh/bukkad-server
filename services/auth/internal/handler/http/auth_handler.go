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
	auth := router.Group("/auth")

	// Public endpoints
	auth.Post("/register", h.Register)
	auth.Post("/login", h.Login)
	auth.Post("/refresh", h.RefreshToken)
	auth.Post("/logout", h.Logout)

	// Email verification
	auth.Post("/verify-email", h.VerifyEmail)
	auth.Post("/resend-verification", h.ResendVerification)

	// Password reset
	auth.Post("/forgot-password", h.RequestPasswordReset)
	auth.Post("/reset-password", h.ResetPassword)

	// MFA
	auth.Post("/mfa/enable", h.EnableMFA)
	auth.Post("/mfa/verify", h.VerifyMFA)
	auth.Post("/mfa/disable", h.DisableMFA)

	// Sessions
	auth.Get("/sessions", h.ListSessions)
	auth.Delete("/sessions/:session_id", h.RevokeSession)
	auth.Delete("/sessions", h.RevokeAllSessions)

	// Password reset
	auth.Post("/forgot-password", h.RequestPasswordReset)
	auth.Post("/reset-password", h.ResetPassword)

	// Email verification
	auth.Get("/verify-email", h.VerifyEmail)
	auth.Post("/resend-verification", h.ResendVerification)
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
	userID := c.Locals("user_id").(uuid.UUID)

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
	userID := c.Locals("user_id").(uuid.UUID)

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
	userID := c.Locals("user_id").(uuid.UUID)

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
	userID := c.Locals("user_id").(uuid.UUID)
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
	userID := c.Locals("user_id").(uuid.UUID)
	err := h.authSvc.RevokeAllSessions(c.Context(), userID.String())
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.SendStatus(204)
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

