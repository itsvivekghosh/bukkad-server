package handler

import (
	"strconv"
	"github.com/bhukkad/platform/audit"
	piauth "github.com/bhukkad/platform/auth"
	pmiddleware "github.com/bhukkad/platform/middleware"
	"net/http"

	"github.com/bhukkad/identity/internal/service"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

// AuthHandler exposes the identity authentication endpoints.
// (These lived in UserHandler before its rewrite to admin-only ops;
// restored here as a dedicated handler.)
type AuthHandler struct {
	identityService     service.IdentityServiceInterface
	userService         service.UserServiceInterface
	refreshTokenService service.RefreshTokenServiceInterface
	auditLogger         *audit.Logger
}

func NewAuthHandler(identityService service.IdentityServiceInterface, userService service.UserServiceInterface, refreshTokenService service.RefreshTokenServiceInterface) *AuthHandler {
	return &AuthHandler{
		identityService:     identityService,
		userService:         userService,
		refreshTokenService: refreshTokenService,
		auditLogger:         audit.NewLogger(),
	}
}

func (h *AuthHandler) RegisterRoutes(router fiber.Router) {
	auth := router.Group("/auth")
	auth.Post("/register", h.Register)
	auth.Post("/login", h.Login)
	auth.Post("/refresh", h.Refresh)
	auth.Post("/refresh-token", h.Refresh)
	auth.Post("/forgot-password", h.ForgotPassword)
	auth.Post("/reset-password", h.ResetPassword)
	auth.Get("/verify-email", h.VerifyEmail)
	auth.Post("/verify-email", h.VerifyEmail)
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
	PhoneNumber  string `json:"phoneNumber"`
	ReferralCode string `json:"referral_code"`
}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid request body"})
	}
	if req.Phone == "" {
		req.Phone = req.PhoneNumber
	}
	if req.Email == "" || req.Password == "" {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "email and password are required"})
	}
	resp, err := h.identityService.Register(service.WithBindingHash(c.Context(), bindingHashFor(c)), &service.RegisterRequest{
		Email:        req.Email,
		Password:     req.Password,
		FirstName:    req.FirstName,
		LastName:     req.LastName,
		Phone:        req.Phone,
		ReferralCode: req.ReferralCode,
	})
	if err != nil {
		return pmiddleware.RespondError(c, http.StatusBadRequest, err)
	}
	h.auditLogger.Log(c.Context(), "user_register", resp.User.ID.String(), map[string]interface{}{"email": req.Email, "ip": c.IP()})
	return tokenResponse(c, http.StatusCreated, resp)
}

// bindingHashFor computes the token-binding hash for this request. It is
// empty unless the client sends X-Device-Fingerprint (mobile/web clients do;
// server-to-server callers typically do not).
func bindingHashFor(c *fiber.Ctx) string {
	fp := c.Get("X-Device-Fingerprint")
	if fp == "" {
		return ""
	}
	// Fingerprint-only binding: IP/UA change across networks and service
	// hops (c.IP() differs per service), which would break full binding.
	// The platform validator also accepts full-binding hashes for legacy tokens.
	return piauth.GenerateBindingHash(piauth.CreateBinding(fp, "", ""))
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
	resp, err := h.identityService.Login(service.WithBindingHash(c.Context(), bindingHashFor(c)), req.Email, req.Password)
	if err != nil {
		// Generic message for every failure mode (unknown user, wrong
		// password, ...) so responses cannot be used to enumerate accounts.
		h.auditLogger.Log(c.Context(), "user_login_failed", "", map[string]interface{}{"email": req.Email, "ip": c.IP()})
		return c.Status(http.StatusUnauthorized).JSON(fiber.Map{"error": "invalid credentials"})
	}
	h.auditLogger.Log(c.Context(), "user_login", resp.User.ID.String(), map[string]interface{}{"email": req.Email, "ip": c.IP()})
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
		return c.Status(http.StatusUnauthorized).JSON(fiber.Map{"error": "invalid refresh token"})
	}
	user, err := h.userService.GetUserByID(c.Context(), strconv.FormatInt(stored.UserID, 10))
	if err != nil || user == nil {
		return c.Status(http.StatusUnauthorized).JSON(fiber.Map{"error": "user not found"})
	}
	accessToken, err := h.identityService.GenerateAccessTokenWithBinding(c.Context(), user.ID.String(), user.Email, user.Roles, bindingHashFor(c))
	if err != nil {
		return pmiddleware.RespondError(c, http.StatusInternalServerError, err)
	}
	newRefresh, err := h.refreshTokenService.CreateRefreshToken(c.Context(), user.BigIntID)
	if err != nil {
		return pmiddleware.RespondError(c, http.StatusInternalServerError, err)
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
		return pmiddleware.RespondError(c, http.StatusBadRequest, err)
	}
	h.auditLogger.Log(c.Context(), "password_reset_completed", "", map[string]interface{}{"ip": c.IP()})
	return c.JSON(fiber.Map{"message": "password reset successfully"})
}

func (h *AuthHandler) VerifyEmail(c *fiber.Ctx) error {
	token := c.Query("token")
	if token == "" {
		// POST clients (and the Postman collection) send the token in the
		// JSON body instead of the query string.
		var body struct {
			Token string `json:"token"`
		}
		_ = c.BodyParser(&body)
		token = body.Token
	}
	if token == "" {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "token is required"})
	}
	if err := h.identityService.VerifyEmail(c.Context(), token); err != nil {
		return pmiddleware.RespondError(c, http.StatusBadRequest, err)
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
		return pmiddleware.RespondError(c, http.StatusUnauthorized, err)
	}
	user, err := h.userService.GetUserByID(c.Context(), req.UserID.String())
	if err != nil || user == nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": "user not found"})
	}
	accessToken, err := h.identityService.GenerateAccessTokenWithBinding(c.Context(), user.ID.String(), user.Email, user.Roles, bindingHashFor(c))
	if err != nil {
		return pmiddleware.RespondError(c, http.StatusInternalServerError, err)
	}
	refreshToken, err := h.refreshTokenService.CreateRefreshToken(c.Context(), user.BigIntID)
	if err != nil {
		return pmiddleware.RespondError(c, http.StatusInternalServerError, err)
	}
	return c.JSON(fiber.Map{
		"access_token":  accessToken,
		"refresh_token": refreshToken,
		"token_type":    "Bearer",
		"user":          user,
	})
}

func (h *AuthHandler) Logout(c *fiber.Ctx) error {
	// Revoke the presented access token immediately (denylist by jti).
	_ = piauth.RevokeTokenFromContext(c)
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
			if uidBigInt, err := h.userService.GetUserBigIntID(c.Context(), uid); err == nil {
				_ = h.refreshTokenService.RevokeAllForUser(c.Context(), uidBigInt)
			}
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
		return pmiddleware.RespondError(c, http.StatusBadRequest, err)
	}
	h.auditLogger.Log(c.Context(), "password_changed", userIDStr, map[string]interface{}{"ip": c.IP()})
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
		return pmiddleware.RespondError(c, http.StatusInternalServerError, err)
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
		return pmiddleware.RespondError(c, http.StatusUnauthorized, err)
	}
	h.auditLogger.Log(c.Context(), "mfa_enabled", userIDStr, map[string]interface{}{"ip": c.IP()})
	return c.JSON(fiber.Map{"message": "totp enabled successfully"})
}
