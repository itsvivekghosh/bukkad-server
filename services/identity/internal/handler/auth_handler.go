package handler

import (
	piauth "github.com/bhukkad/platform/auth"
	"net/http"

	"github.com/bhukkad/identity/internal/service"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

// AuthHandler exposes the identity authentication endpoints.
// (These lived in UserHandler before its rewrite to admin-only ops;
// restored here as a dedicated handler.)
type AuthHandler struct {
	identityService     *service.IdentityService
	userService         *service.UserService
	refreshTokenService *service.RefreshTokenService
}

func NewAuthHandler(identityService *service.IdentityService, userService *service.UserService, refreshTokenService *service.RefreshTokenService) *AuthHandler {
	return &AuthHandler{
		identityService:     identityService,
		userService:         userService,
		refreshTokenService: refreshTokenService,
	}
}

func (h *AuthHandler) RegisterRoutes(router fiber.Router) {
	auth := router.Group("/auth")
	auth.Post("/register", h.Register)
	auth.Post("/login", h.Login)
	auth.Post("/refresh", h.Refresh)
	auth.Post("/forgot-password", h.ForgotPassword)
	auth.Post("/reset-password", h.ResetPassword)
	auth.Get("/verify-email", h.VerifyEmail)
	auth.Post("/mfa/verify", h.VerifyMFA)
	auth.Post("/logout", piauth.AuthMiddleware(), h.Logout)
	auth.Post("/change-password", piauth.AuthMiddleware(), h.ChangePassword)
	auth.Post("/totp/enroll", piauth.AuthMiddleware(), h.EnrollTOTP)
	auth.Post("/totp/confirm", piauth.AuthMiddleware(), h.ConfirmTOTP)
}

func tokenResponse(c *fiber.Ctx, status int, resp *service.RegisterResponse) error {
	return c.Status(status).JSON(fiber.Map{
		"access_token":  resp.AccessToken,
		"refresh_token": resp.RefreshToken,
		"token_type":    "Bearer",
		"user":          resp.User,
	})
}

func (h *AuthHandler) Register(c *fiber.Ctx) error {
	var req struct {
		Email        string `json:"email"`
		Password     string `json:"password"`
		FirstName    string `json:"first_name"`
		LastName     string `json:"last_name"`
		Phone        string `json:"phone"`
		ReferralCode string `json:"referral_code"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid request body"})
	}
	if req.Email == "" || req.Password == "" {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "email and password are required"})
	}
	resp, err := h.identityService.Register(c.Context(), &service.RegisterRequest{
		Email:        req.Email,
		Password:     req.Password,
		FirstName:    req.FirstName,
		LastName:     req.LastName,
		Phone:        req.Phone,
		ReferralCode: req.ReferralCode,
	})
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	return tokenResponse(c, http.StatusCreated, resp)
}

func (h *AuthHandler) Login(c *fiber.Ctx) error {
	var req struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid request body"})
	}
	if req.Email == "" || req.Password == "" {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "email and password are required"})
	}
	resp, err := h.identityService.Login(c.Context(), req.Email, req.Password)
	if err != nil {
		return c.Status(http.StatusUnauthorized).JSON(fiber.Map{"error": err.Error()})
	}
	return tokenResponse(c, http.StatusOK, resp)
}

func (h *AuthHandler) Refresh(c *fiber.Ctx) error {
	var req struct {
		RefreshToken string `json:"refresh_token"`
	}
	if err := c.BodyParser(&req); err != nil || req.RefreshToken == "" {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "refresh_token is required"})
	}
	stored, err := h.refreshTokenService.ValidateRefreshToken(c.Context(), req.RefreshToken)
	if err != nil {
		return c.Status(http.StatusUnauthorized).JSON(fiber.Map{"error": err.Error()})
	}
	user, err := h.userService.GetUserByID(c.Context(), stored.UserID.String())
	if err != nil || user == nil {
		return c.Status(http.StatusUnauthorized).JSON(fiber.Map{"error": "user not found"})
	}
	accessToken, err := h.identityService.GenerateAccessToken(c.Context(), user.ID.String(), user.Email, user.Roles)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	newRefresh, err := h.refreshTokenService.CreateRefreshToken(c.Context(), user.ID)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	_ = h.refreshTokenService.RevokeRefreshToken(c.Context(), req.RefreshToken)
	return c.JSON(fiber.Map{
		"access_token":  accessToken,
		"refresh_token": newRefresh,
		"token_type":    "Bearer",
		"user":          user,
	})
}

func (h *AuthHandler) ForgotPassword(c *fiber.Ctx) error {
	var req struct {
		Email string `json:"email"`
	}
	if err := c.BodyParser(&req); err != nil || req.Email == "" {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "email is required"})
	}
	// Always generic success (no account enumeration).
	_ = h.identityService.ForgotPassword(c.Context(), req.Email)
	return c.JSON(fiber.Map{"message": "if the account exists, a reset email has been sent"})
}

func (h *AuthHandler) ResetPassword(c *fiber.Ctx) error {
	var req struct {
		Token       string `json:"token"`
		NewPassword string `json:"new_password"`
	}
	if err := c.BodyParser(&req); err != nil || req.Token == "" || req.NewPassword == "" {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "token and new_password are required"})
	}
	if err := h.identityService.ResetPassword(c.Context(), req.Token, req.NewPassword); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"message": "password reset successfully"})
}

func (h *AuthHandler) VerifyEmail(c *fiber.Ctx) error {
	token := c.Query("token")
	if token == "" {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "token is required"})
	}
	if err := h.identityService.VerifyEmail(c.Context(), token); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"message": "email verified"})
}

func (h *AuthHandler) VerifyMFA(c *fiber.Ctx) error {
	var req struct {
		UserID uuid.UUID `json:"user_id"`
		Code   string    `json:"code"`
	}
	if err := c.BodyParser(&req); err != nil || req.UserID == uuid.Nil || req.Code == "" {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "user_id and code are required"})
	}
	if err := h.identityService.VerifyTOTP(c.Context(), req.UserID.String(), req.Code); err != nil {
		return c.Status(http.StatusUnauthorized).JSON(fiber.Map{"error": err.Error()})
	}
	user, err := h.userService.GetUserByID(c.Context(), req.UserID.String())
	if err != nil || user == nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": "user not found"})
	}
	accessToken, err := h.identityService.GenerateAccessToken(c.Context(), user.ID.String(), user.Email, user.Roles)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	refreshToken, err := h.refreshTokenService.CreateRefreshToken(c.Context(), user.ID)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{
		"access_token":  accessToken,
		"refresh_token": refreshToken,
		"token_type":    "Bearer",
		"user":          user,
	})
}

func (h *AuthHandler) Logout(c *fiber.Ctx) error {
	userIDStr, _ := c.Locals("user_id").(string)
	var req struct {
		RefreshToken string `json:"refresh_token"`
	}
	_ = c.BodyParser(&req)
	if req.RefreshToken != "" {
		_ = h.refreshTokenService.RevokeRefreshToken(c.Context(), req.RefreshToken)
	}
	if userIDStr != "" {
		if uid, err := uuid.Parse(userIDStr); err == nil {
			_ = h.refreshTokenService.RevokeAllForUser(c.Context(), uid)
		}
	}
	return c.JSON(fiber.Map{"message": "logged out successfully"})
}

func (h *AuthHandler) ChangePassword(c *fiber.Ctx) error {
	userIDStr, _ := c.Locals("user_id").(string)
	if userIDStr == "" {
		return c.Status(http.StatusUnauthorized).JSON(fiber.Map{"error": "unauthenticated"})
	}
	var req struct {
		CurrentPassword string `json:"current_password"`
		NewPassword     string `json:"new_password"`
	}
	if err := c.BodyParser(&req); err != nil || req.CurrentPassword == "" || req.NewPassword == "" {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "current_password and new_password are required"})
	}
	if err := h.identityService.ChangePassword(c.Context(), userIDStr, req.CurrentPassword, req.NewPassword); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"message": "password changed successfully"})
}

func (h *AuthHandler) EnrollTOTP(c *fiber.Ctx) error {
	userIDStr, _ := c.Locals("user_id").(string)
	email, _ := c.Locals("email").(string)
	if userIDStr == "" {
		return c.Status(http.StatusUnauthorized).JSON(fiber.Map{"error": "unauthenticated"})
	}
	enrollment, err := h.identityService.EnrollTOTP(c.Context(), userIDStr, email)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(enrollment)
}

func (h *AuthHandler) ConfirmTOTP(c *fiber.Ctx) error {
	userIDStr, _ := c.Locals("user_id").(string)
	if userIDStr == "" {
		return c.Status(http.StatusUnauthorized).JSON(fiber.Map{"error": "unauthenticated"})
	}
	var req struct {
		Code string `json:"code"`
	}
	if err := c.BodyParser(&req); err != nil || req.Code == "" {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "code is required"})
	}
	if err := h.identityService.ConfirmTOTP(c.Context(), userIDStr, req.Code); err != nil {
		return c.Status(http.StatusUnauthorized).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"message": "totp enabled successfully"})
}
