package handler

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"

	"com.bhukkad/identity/internal/dto/request"
	"com.bhukkad/identity/internal/entity"
	"com.bhukkad/identity/internal/repository"
	"com.bhukkad/identity/internal/service"
)

// Error codes
const (
	CodeInvalidRequest     = "INVALID_REQUEST"
	CodeRegistrationFailed = "REGISTRATION_FAILED"
	CodeInvalidCredentials = "INVALID_CREDENTIALS"
	CodeUnauthorized       = "UNAUTHORIZED"
	CodeAccountDeactivated = "ACCOUNT_DEACTIVATED"
	CodePasswordMismatch   = "PASSWORD_MISMATCH"
	CodePasswordSame       = "PASSWORD_SAME"
	CodeResetTokenInvalid  = "RESET_TOKEN_INVALID"
	CodeTOTPRequired       = "TOTP_REQUIRED"
	CodeTOTPInvalid        = "TOTP_INVALID"
	CodeTokenInvalid       = "TOKEN_INVALID"
	CodeInternalError      = "INTERNAL_ERROR"
)

func writeError(c *fiber.Ctx, status int, code, message string) error {
	return c.Status(status).JSON(fiber.Map{
		"code":    code,
		"message": message,
	})
}

func writeSuccess(c *fiber.Ctx, data interface{}) error {
	return c.JSON(fiber.Map{
		"success": true,
		"data":    data,
	})
}

func writeMessage(c *fiber.Ctx, message string) error {
	return c.JSON(fiber.Map{
		"success": true,
		"message": message,
	})
}

func getClientIP(c *fiber.Ctx) string {
	if ip := c.Get("X-Forwarded-For"); ip != "" {
		ips := strings.Split(ip, ",")
		return strings.TrimSpace(ips[0])
	}
	if ip := c.Get("X-Real-IP"); ip != "" {
		return ip
	}
	return c.IP()
}

type AuthHandler struct {
	identityService *service.IdentityService
}

func NewAuthHandler(identityService *service.IdentityService) *AuthHandler {
	return &AuthHandler{identityService: identityService}
}

func (h *AuthHandler) Register(c *fiber.Ctx) error {
	var req service.RegisterRequest
	if err := c.BodyParser(&req); err != nil {
		return writeError(c, http.StatusBadRequest, CodeInvalidRequest, "invalid request body")
	}

	if req.Email == "" || req.Password == "" || req.FullName == "" {
		return writeError(c, http.StatusBadRequest, CodeInvalidRequest, "email, password, and full_name are required")
	}

	resp, err := h.identityService.Register(c.Context(), req)
	if err != nil {
		if err.Error() == "email already registered" {
			return writeError(c, http.StatusConflict, CodeRegistrationFailed, err.Error())
		}
		return writeError(c, http.StatusBadRequest, CodeRegistrationFailed, err.Error())
	}

	return c.Status(http.StatusCreated).JSON(fiber.Map{
		"success": true,
		"data":    resp,
	})
}

func (h *AuthHandler) Login(c *fiber.Ctx) error {
	var req service.LoginRequest
	if err := c.BodyParser(&req); err != nil {
		return writeError(c, http.StatusBadRequest, CodeInvalidRequest, "invalid request body")
	}

	if req.Email == "" || req.Password == "" {
		return writeError(c, http.StatusBadRequest, CodeInvalidRequest, "email and password are required")
	}

	result, err := h.identityService.Login(c.Context(), req)
	if err != nil {
		if err.Error() == "invalid email or password" {
			return writeError(c, http.StatusUnauthorized, CodeInvalidCredentials, "invalid email or password")
		}
		if err.Error() == "TOTP code required" {
			return writeError(c, http.StatusUnauthorized, CodeTOTPRequired, "TOTP code required")
		}
		if err.Error() == "invalid TOTP code" {
			return writeError(c, http.StatusUnauthorized, CodeTOTPInvalid, "invalid TOTP code")
		}
		if err.Error() == "account is deactivated" {
			return writeError(c, http.StatusForbidden, CodeAccountDeactivated, "account is deactivated")
		}
		return writeError(c, http.StatusUnauthorized, CodeInvalidCredentials, "invalid credentials")
	}

	return writeSuccess(c, fiber.Map{
		"access_token":  result.AccessToken,
		"refresh_token": result.RefreshToken,
		"user_id":       result.UserID,
		"full_name":     result.FullName,
		"role":          result.Role,
	})
}

func (h *AuthHandler) Refresh(c *fiber.Ctx) error {
	var req service.RefreshRequest
	if err := c.BodyParser(&req); err != nil {
		return writeError(c, http.StatusBadRequest, CodeInvalidRequest, "invalid request body")
	}

	if req.RefreshToken == "" && req.AccessToken == "" {
		return writeError(c, http.StatusBadRequest, CodeInvalidRequest, "refresh_token or access_token is required")
	}

	var result *service.LoginResult
	var err error

	if req.RefreshToken != "" {
		result, err = h.identityService.RefreshWithRotation(c.Context(), req.RefreshToken, req.DeviceID, "")
	} else {
		result, err = h.identityService.RefreshLegacy(c.Context(), req.AccessToken)
	}

	if err != nil {
		if err.Error() == "invalid or expired token" {
			return writeError(c, http.StatusUnauthorized, CodeTokenInvalid, "invalid or expired token")
		}
		if err.Error() == "account is deactivated" {
			return writeError(c, http.StatusForbidden, CodeAccountDeactivated, "account is deactivated")
		}
		return writeError(c, http.StatusUnauthorized, CodeTokenInvalid, "invalid or expired token")
	}

	return writeSuccess(c, fiber.Map{
		"access_token":  result.AccessToken,
		"refresh_token": result.RefreshToken,
		"user_id":       result.UserID,
		"full_name":     result.FullName,
		"role":          result.Role,
	})
}

func (h *AuthHandler) Logout(c *fiber.Ctx) error {
	var req struct {
		RefreshToken string `json:"refresh_token"`
	}
	if err := c.BodyParser(&req); err != nil {
	}

	userID := getUserIDFromContext(c)

	if err := h.identityService.Logout(c.Context(), req.RefreshToken, userID); err != nil {
		return writeError(c, http.StatusInternalServerError, CodeInternalError, "logout failed")
	}

	return writeMessage(c, "Logged out successfully")
}

func (h *AuthHandler) VerifyEmail(c *fiber.Ctx) error {
	var req struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := c.BodyParser(&req); err != nil {
		return writeError(c, http.StatusBadRequest, CodeInvalidRequest, "invalid request body")
	}

	if req.Email == "" || req.Password == "" {
		return writeError(c, http.StatusBadRequest, CodeInvalidRequest, "email and password are required")
	}

	if err := h.identityService.VerifyEmail(c.Context(), req.Email, req.Password); err != nil {
		if err.Error() == "invalid credentials" {
			return writeError(c, http.StatusUnauthorized, CodeInvalidCredentials, "invalid credentials")
		}
		return writeError(c, http.StatusInternalServerError, CodeInternalError, "verification failed")
	}

	return writeMessage(c, "Email verified")
}

func (h *AuthHandler) ChangePassword(c *fiber.Ctx) error {
	var req struct {
		CurrentPassword string `json:"current_password"`
		NewPassword     string `json:"new_password"`
	}
	if err := c.BodyParser(&req); err != nil {
		return writeError(c, http.StatusBadRequest, CodeInvalidRequest, "invalid request body")
	}

	userID := getUserIDFromContext(c)
	if userID == 0 {
		return writeError(c, http.StatusUnauthorized, CodeUnauthorized, "authentication required")
	}

	if err := h.identityService.ChangePassword(c.Context(), userID, req.CurrentPassword, req.NewPassword); err != nil {
		switch err.Error() {
		case "current password is incorrect":
			return writeError(c, http.StatusUnauthorized, CodePasswordMismatch, "current password is incorrect")
		case "new password must differ from current password":
			return writeError(c, http.StatusBadRequest, CodePasswordSame, "new password must differ from current password")
		default:
			return writeError(c, http.StatusInternalServerError, CodeInternalError, "password change failed")
		}
	}

	return writeMessage(c, "Password changed")
}

func (h *AuthHandler) ForgotPassword(c *fiber.Ctx) error {
	var req struct {
		Email string `json:"email"`
	}
	if err := c.BodyParser(&req); err != nil {
		return writeError(c, http.StatusBadRequest, CodeInvalidRequest, "invalid request body")
	}

	if req.Email == "" {
		return writeError(c, http.StatusBadRequest, CodeInvalidRequest, "email is required")
	}

	if err := h.identityService.ForgotPassword(c.Context(), req.Email); err != nil {
		return writeError(c, http.StatusInternalServerError, CodeInternalError, "failed to process request")
	}

	return writeMessage(c, "If an account exists for that email, a reset link has been sent")
}

func (h *AuthHandler) ResetPassword(c *fiber.Ctx) error {
	var req struct {
		Token       string `json:"token"`
		NewPassword string `json:"new_password"`
	}
	if err := c.BodyParser(&req); err != nil {
		return writeError(c, http.StatusBadRequest, CodeInvalidRequest, "invalid request body")
	}

	if req.Token == "" || req.NewPassword == "" {
		return writeError(c, http.StatusBadRequest, CodeInvalidRequest, "token and new_password are required")
	}

	if err := h.identityService.ResetPassword(c.Context(), req.Token, req.NewPassword); err != nil {
		if err.Error() == "invalid or expired reset token" {
			return writeError(c, http.StatusBadRequest, CodeResetTokenInvalid, "invalid or expired reset token")
		}
		return writeError(c, http.StatusInternalServerError, CodeInternalError, "password reset failed")
	}

	return writeMessage(c, "Password reset successful")
}

func (h *AuthHandler) EnrollTOTP(c *fiber.Ctx) error {
	userID := getUserIDFromContext(c)
	if userID == 0 {
		return writeError(c, http.StatusUnauthorized, CodeUnauthorized, "authentication required")
	}

	email := getUserEmailFromContext(c)

	resp, err := h.identityService.EnrollTOTP(c.Context(), userID, email)
	if err != nil {
		return writeError(c, http.StatusInternalServerError, CodeInternalError, "TOTP enrollment failed")
	}

	return writeSuccess(c, fiber.Map{
		"otpauth_uri": resp.OtpauthURI,
	})
}

func (h *AuthHandler) ConfirmTOTP(c *fiber.Ctx) error {
	userID := getUserIDFromContext(c)
	if userID == 0 {
		return writeError(c, http.StatusUnauthorized, CodeUnauthorized, "authentication required")
	}

	var req service.TotpConfirmRequest
	if err := c.BodyParser(&req); err != nil {
		return writeError(c, http.StatusBadRequest, CodeInvalidRequest, "invalid request body")
	}

	if req.Code == "" {
		return writeError(c, http.StatusBadRequest, CodeInvalidRequest, "code is required")
	}

	if err := h.identityService.ConfirmTOTP(c.Context(), userID, req.Code); err != nil {
		if err.Error() == "no TOTP enrollment in progress" {
			return writeError(c, http.StatusBadRequest, CodeInvalidRequest, "no TOTP enrollment in progress")
		}
		if err.Error() == "invalid TOTP code" {
			return writeError(c, http.StatusBadRequest, "TOTP_INVALID", "invalid TOTP code")
		}
		return writeError(c, http.StatusInternalServerError, CodeInternalError, "TOTP confirmation failed")
	}

	return writeMessage(c, "TOTP enabled")
}

func (h *AuthHandler) TOTPStatus(c *fiber.Ctx) error {
	userID := getUserIDFromContext(c)
	if userID == 0 {
		return writeError(c, http.StatusUnauthorized, CodeUnauthorized, "authentication required")
	}

	required, err := h.identityService.IsTOTPRequired(c.Context(), userID)
	if err != nil {
		return writeError(c, http.StatusInternalServerError, CodeInternalError, "failed to check TOTP status")
	}

	return writeSuccess(c, fiber.Map{
		"totp_required": required,
	})
}

func (h *AuthHandler) Health(c *fiber.Ctx) error {
	return c.Status(http.StatusOK).JSON(fiber.Map{
		"status":    "UP",
		"service":   "identity",
		"timestamp": time.Now().Unix(),
	})
}

type CustomerHandler struct {
	identityService *service.IdentityService
	profileService  *service.AccountProfileService
}

func NewCustomerHandler(identityService *service.IdentityService) *CustomerHandler {
	return &CustomerHandler{identityService: identityService}
}

// SetProfileService sets the account profile service (optional).
func (h *CustomerHandler) SetProfileService(s *service.AccountProfileService) { h.profileService = s }

func (h *CustomerHandler) GetProfile(c *fiber.Ctx) error {
	userID := getUserIDFromContext(c)
	if userID == 0 {
		return writeError(c, http.StatusUnauthorized, CodeUnauthorized, "authentication required")
	}
	user, err := h.profileService.GetUser(c.Context(), userID)
	if err != nil {
		return writeError(c, http.StatusNotFound, "NOT_FOUND", "user not found")
	}
	return writeSuccess(c, user)
}

// PUT /api/v1/customers/profile
func (h *CustomerHandler) UpdateProfile(c *fiber.Ctx) error {
	userID := getUserIDFromContext(c)
	if userID == 0 {
		return writeError(c, http.StatusUnauthorized, CodeUnauthorized, "authentication required")
	}

	var req request.UpdateProfileRequest
	if err := c.BodyParser(&req); err != nil {
		return writeError(c, http.StatusBadRequest, CodeInvalidRequest, "invalid request body")
	}

	customer, err := h.profileService.UpdateProfile(c.Context(), userID, req)
	if err != nil {
		return writeError(c, http.StatusInternalServerError, CodeInternalError, err.Error())
	}

	return writeSuccess(c, customer)
}

// GET /api/v1/customers/me/favorites
func (h *CustomerHandler) GetFavorites(c *fiber.Ctx) error {
	userID := getUserIDFromContext(c)
	if userID == 0 {
		return writeError(c, http.StatusUnauthorized, CodeUnauthorized, "authentication required")
	}
	favs, err := h.profileService.GetFavorites(c.Context(), userID)
	if err != nil {
		return writeError(c, http.StatusInternalServerError, "LIST_FAILED", err.Error())
	}
	return writeSuccess(c, favs)
}

// POST /api/v1/customers/me/favorites
func (h *CustomerHandler) AddFavorite(c *fiber.Ctx) error {
	userID := getUserIDFromContext(c)
	restaurantID, _ := strconv.ParseInt(c.Query("restaurant_id", "0"), 10, 64)
	fav, err := h.profileService.AddFavorite(c.Context(), userID, restaurantID)
	if err != nil {
		return writeError(c, http.StatusBadRequest, "FAVORITE_FAILED", err.Error())
	}
	return writeSuccess(c, fav)
}

// DELETE /api/v1/customers/me/favorites/:restaurantID
func (h *CustomerHandler) RemoveFavorite(c *fiber.Ctx) error {
	userID := getUserIDFromContext(c)
	restaurantID, _ := strconv.ParseInt(c.Params("restaurantID"), 10, 64)
	if err := h.profileService.RemoveFavorite(c.Context(), userID, restaurantID); err != nil {
		return writeError(c, http.StatusBadRequest, "FAVORITE_FAILED", err.Error())
	}
	return writeSuccess(c, fiber.Map{"success": true})
}

// ReferralHandler handles referral-related endpoints.
type ReferralHandler struct {
	referralService *service.ReferralService
}

func NewReferralHandler(referralService *service.ReferralService) *ReferralHandler {
	return &ReferralHandler{referralService: referralService}
}

// POST /api/v1/referral/validate
func (h *ReferralHandler) ValidateReferralCode(c *fiber.Ctx) error {
	var req struct {
		Code string `json:"code"`
	}
	if err := c.BodyParser(&req); err != nil {
		return writeError(c, http.StatusBadRequest, CodeInvalidRequest, "invalid request body")
	}

	userID := getUserIDFromContext(c)

	code, err := h.referralService.ValidateReferralCode(c.Context(), req.Code, userID)
	if err != nil {
		return writeError(c, http.StatusBadRequest, "INVALID_REFERRAL_CODE", err.Error())
	}

	if code == nil {
		return writeSuccess(c, fiber.Map{"valid": false})
	}

	return writeSuccess(c, fiber.Map{
		"valid":        true,
		"name":         code.Name,
		"channel":      code.Channel,
		"reward_amount": code.RewardAmount,
	})
}

// POST /api/v1/referral/stats
func (h *ReferralHandler) GetReferralStats(c *fiber.Ctx) error {
	userID := getUserIDFromContext(c)
	if userID == 0 {
		return writeError(c, http.StatusUnauthorized, CodeUnauthorized, "authentication required")
	}

	stats, err := h.referralService.GetReferralStats(c.Context(), userID)
	if err != nil {
		return writeError(c, http.StatusInternalServerError, CodeInternalError, "failed to get referral stats")
	}

	return writeSuccess(c, stats)
}

// DeviceTokenHandler handles device token endpoints.
type DeviceTokenHandler struct {
	deviceTokenService *service.DeviceTokenService
}

func NewDeviceTokenHandler(deviceTokenService *service.DeviceTokenService) *DeviceTokenHandler {
	return &DeviceTokenHandler{deviceTokenService: deviceTokenService}
}

// POST /api/v1/device-tokens
func (h *DeviceTokenHandler) RegisterDeviceToken(c *fiber.Ctx) error {
	var req struct {
		Token    string `json:"token"`
		Platform string `json:"platform"`
	}
	if err := c.BodyParser(&req); err != nil {
		return writeError(c, http.StatusBadRequest, CodeInvalidRequest, "invalid request body")
	}

	userID := getUserIDFromContext(c)
	if userID == 0 {
		return writeError(c, http.StatusUnauthorized, CodeUnauthorized, "authentication required")
	}

	dt, err := h.deviceTokenService.RegisterDeviceToken(c.Context(), service.RegisterDeviceTokenRequest{
		UserID:   userID,
		Token:     req.Token,
		Platform:  req.Platform,
	})
	if err != nil {
		return writeError(c, http.StatusInternalServerError, CodeInternalError, err.Error())
	}

	return writeSuccess(c, dt)
}

// GET /api/v1/device-tokens
func (h *DeviceTokenHandler) GetDeviceTokens(c *fiber.Ctx) error {
	userID := getUserIDFromContext(c)
	if userID == 0 {
		return writeError(c, http.StatusUnauthorized, CodeUnauthorized, "authentication required")
	}

	tokens, err := h.deviceTokenService.GetDeviceTokens(c.Context(), userID)
	if err != nil {
		return writeError(c, http.StatusInternalServerError, CodeInternalError, "failed to get device tokens")
	}

	return writeSuccess(c, tokens)
}

// DELETE /api/v1/device-tokens/:id
func (h *DeviceTokenHandler) DeleteDeviceToken(c *fiber.Ctx) error {
	userID := getUserIDFromContext(c)
	if userID == 0 {
		return writeError(c, http.StatusUnauthorized, CodeUnauthorized, "authentication required")
	}

	tokenIDStr := c.Params("id")
	var tokenID int64
	fmt.Sscanf(tokenIDStr, "%d", &tokenID)

	if err := h.deviceTokenService.DeleteDeviceToken(c.Context(), tokenID); err != nil {
		return writeError(c, http.StatusInternalServerError, CodeInternalError, "failed to delete device token")
	}

	return writeMessage(c, "Device token deleted")
}

// POST /api/v1/device-tokens/deactivate-all
func (h *DeviceTokenHandler) DeactivateAllTokens(c *fiber.Ctx) error {
	userID := getUserIDFromContext(c)
	if userID == 0 {
		return writeError(c, http.StatusUnauthorized, CodeUnauthorized, "authentication required")
	}

	if err := h.deviceTokenService.DeactivateUserTokens(c.Context(), userID); err != nil {
		return writeError(c, http.StatusInternalServerError, CodeInternalError, "failed to deactivate tokens")
	}

	return writeMessage(c, "All device tokens deactivated")
}

// POST /api/v1/notifications/push
func (h *DeviceTokenHandler) SendPushNotification(c *fiber.Ctx) error {
	var req struct {
		UserID int64 `json:"user_id"`
		Title  string `json:"title"`
		Body   string `json:"body"`
		Data   map[string]string `json:"data,omitempty"`
	}
	if err := c.BodyParser(&req); err != nil {
		return writeError(c, http.StatusBadRequest, CodeInvalidRequest, "invalid request body")
	}

	err := h.deviceTokenService.SendPushNotification(c.Context(), req.UserID, service.NotificationPayload{
		Title: req.Title,
		Body:  req.Body,
		Data:  req.Data,
	})
	if err != nil {
		return writeError(c, http.StatusInternalServerError, CodeInternalError, err.Error())
	}

	return writeMessage(c, "Push notification sent")
}

// ApiKeyHandler handles API key endpoints.
type ApiKeyHandler struct {
	apiKeyService *service.ApiKeyService
}

func NewApiKeyHandler(apiKeyService *service.ApiKeyService) *ApiKeyHandler {
	return &ApiKeyHandler{apiKeyService: apiKeyService}
}

// POST /api/v1/api-keys
func (h *ApiKeyHandler) CreateApiKey(c *fiber.Ctx) error {
	var req struct {
		Name      string     `json:"name"`
		Scopes    []string   `json:"scopes,omitempty"`
		ExpiresAt *time.Time `json:"expires_at,omitempty"`
	}
	if err := c.BodyParser(&req); err != nil {
		return writeError(c, http.StatusBadRequest, CodeInvalidRequest, "invalid request body")
	}

	userID := getUserIDFromContext(c)
	if userID == 0 {
		return writeError(c, http.StatusUnauthorized, CodeUnauthorized, "authentication required")
	}

	resp, err := h.apiKeyService.CreateApiKey(c.Context(), service.CreateApiKeyRequest{
		UserID:    userID,
		Name:      req.Name,
		Scopes:    req.Scopes,
		ExpiresAt: req.ExpiresAt,
	})
	if err != nil {
		if err.Error() == "API key with this name already exists" {
			return writeError(c, http.StatusConflict, "DUPLICATE_API_KEY", err.Error())
		}
		return writeError(c, http.StatusInternalServerError, CodeInternalError, err.Error())
	}

	return c.Status(http.StatusCreated).JSON(fiber.Map{
		"success": true,
		"data":    resp,
	})
}

// GET /api/v1/api-keys
func (h *ApiKeyHandler) GetApiKeys(c *fiber.Ctx) error {
	userID := getUserIDFromContext(c)
	if userID == 0 {
		return writeError(c, http.StatusUnauthorized, CodeUnauthorized, "authentication required")
	}

	keys, err := h.apiKeyService.GetUserApiKeys(c.Context(), userID)
	if err != nil {
		return writeError(c, http.StatusInternalServerError, CodeInternalError, "failed to get API keys")
	}

	return writeSuccess(c, keys)
}

// DELETE /api/v1/api-keys/:id
func (h *ApiKeyHandler) RevokeApiKey(c *fiber.Ctx) error {
	userID := getUserIDFromContext(c)
	if userID == 0 {
		return writeError(c, http.StatusUnauthorized, CodeUnauthorized, "authentication required")
	}

	keyIDStr := c.Params("id")
	var keyID int64
	fmt.Sscanf(keyIDStr, "%d", &keyID)

	if err := h.apiKeyService.RevokeApiKey(c.Context(), userID, keyID); err != nil {
		return writeError(c, http.StatusInternalServerError, CodeInternalError, err.Error())
	}

	return writeMessage(c, "API key revoked")
}

// PUT /api/v1/api-keys/:id
func (h *ApiKeyHandler) UpdateApiKey(c *fiber.Ctx) error {
	userID := getUserIDFromContext(c)
	if userID == 0 {
		return writeError(c, http.StatusUnauthorized, CodeUnauthorized, "authentication required")
	}

	keyIDStr := c.Params("id")
	var keyID int64
	fmt.Sscanf(keyIDStr, "%d", &keyID)

	var req struct {
		Name      *string     `json:"name,omitempty"`
		Scopes    []string    `json:"scopes,omitempty"`
		IsActive  *bool       `json:"is_active,omitempty"`
		ExpiresAt *time.Time  `json:"expires_at,omitempty"`
	}
	if err := c.BodyParser(&req); err != nil {
		return writeError(c, http.StatusBadRequest, CodeInvalidRequest, "invalid request body")
	}

	key, err := h.apiKeyService.UpdateApiKey(c.Context(), userID, keyID, service.UpdateApiKeyRequest{
		Name:      req.Name,
		Scopes:    req.Scopes,
		IsActive:  req.IsActive,
		ExpiresAt: req.ExpiresAt,
	})
	if err != nil {
		return writeError(c, http.StatusInternalServerError, CodeInternalError, err.Error())
	}

	return writeSuccess(c, key)
}

// FraudAuditHandler handles fraud and audit endpoints.
type FraudAuditHandler struct {
	auditRepo  repository.AuditEventRepository
	fraudRepo  repository.FraudEventRepository
	fraudSvc   *service.FraudService
}

func NewFraudAuditHandler(auditRepo repository.AuditEventRepository, fraudRepo repository.FraudEventRepository, fraudSvc *service.FraudService) *FraudAuditHandler {
	return &FraudAuditHandler{auditRepo: auditRepo, fraudRepo: fraudRepo, fraudSvc: fraudSvc}
}

// POST /api/v1/admin/audit/events
func (h *FraudAuditHandler) RecordAuditEvent(c *fiber.Ctx) error {
	var req struct {
		ActorID    string                 `json:"actor_id"`
		Action     string                 `json:"action"`
		Resource   string                 `json:"resource"`
		ResourceID string                 `json:"resource_id,omitempty"`
		Details    string                 `json:"details,omitempty"`
		IPAddress  string                 `json:"ip_address,omitempty"`
		UserAgent  string                 `json:"user_agent,omitempty"`
	}
	if err := c.BodyParser(&req); err != nil {
		return writeError(c, http.StatusBadRequest, CodeInvalidRequest, "invalid request body")
	}

	event := &entity.AuditEvent{
		ActorID:    req.ActorID,
		Action:     req.Action,
		Resource:   req.Resource,
		ResourceID: req.ResourceID,
		Details:    req.Details,
		IPAddress:  req.IPAddress,
		UserAgent:  req.UserAgent,
		CreatedAt:  time.Now().UTC(),
	}

	if err := h.auditRepo.Create(c.Context(), event); err != nil {
		return writeError(c, http.StatusInternalServerError, CodeInternalError, err.Error())
	}

	return c.Status(http.StatusCreated).JSON(fiber.Map{
		"success": true,
		"data":    event,
	})
}

// GET /api/v1/admin/audit/events
func (h *FraudAuditHandler) GetAuditEvents(c *fiber.Ctx) error {
	filter := service.AuditFilter{
		ActorID:    c.Query("actor_id"),
		Action:     c.Query("action"),
		Resource:   c.Query("resource"),
		ResourceID: c.Query("resource_id"),
		Limit:      50,
		Offset:     0,
	}

	if limit := c.QueryInt("limit"); limit > 0 {
		filter.Limit = limit
	}
	if offset := c.QueryInt("offset"); offset > 0 {
		filter.Offset = offset
	}
	if startTime := c.Query("start_time"); startTime != "" {
		if t, err := time.Parse(time.RFC3339, startTime); err == nil {
			filter.StartTime = &t
		}
	}
	if endTime := c.Query("end_time"); endTime != "" {
		if t, err := time.Parse(time.RFC3339, endTime); err == nil {
			filter.EndTime = &t
		}
	}

	events, err := h.auditRepo.FindWithFilter(c.Context(), filter)
	if err != nil {
		return writeError(c, http.StatusInternalServerError, CodeInternalError, err.Error())
	}

	return writeSuccess(c, events)
}

// GET /api/v1/admin/fraud/events
func (h *FraudAuditHandler) GetFraudEvents(c *fiber.Ctx) error {
	filter := service.FraudFilter{
		CustomerID: int64(c.QueryInt("customer_id")),
		ActorID:    c.Query("actor_id"),
		Action:     c.Query("action"),
		RiskLevel:  c.Query("risk_level"),
		Limit:      50,
		Offset:     0,
	}

	if limit := c.QueryInt("limit"); limit > 0 {
		filter.Limit = limit
	}
	if offset := c.QueryInt("offset"); offset > 0 {
		filter.Offset = offset
	}
	if startTime := c.Query("start_time"); startTime != "" {
		if t, err := time.Parse(time.RFC3339, startTime); err == nil {
			filter.StartTime = &t
		}
	}
	if endTime := c.Query("end_time"); endTime != "" {
		if t, err := time.Parse(time.RFC3339, endTime); err == nil {
			filter.EndTime = &t
		}
	}

	events, err := h.fraudRepo.FindWithFilter(c.Context(), filter)
	if err != nil {
		return writeError(c, http.StatusInternalServerError, CodeInternalError, err.Error())
	}

	return writeSuccess(c, events)
}

// POST /api/v1/admin/fraud/evaluate
func (h *FraudAuditHandler) EvaluateRisk(c *fiber.Ctx) error {
	var req struct {
		CustomerID int64                  `json:"customer_id,omitempty"`
		ActorID    string                 `json:"actor_id"`
		Action     string                 `json:"action"`
		IPAddress  string                 `json:"ip_address,omitempty"`
		UserAgent  string                 `json:"user_agent,omitempty"`
		DeviceID   string                 `json:"device_id,omitempty"`
		Metadata   map[string]interface{} `json:"metadata,omitempty"`
	}
	if err := c.BodyParser(&req); err != nil {
		return writeError(c, http.StatusBadRequest, CodeInvalidRequest, "invalid request body")
	}

	result, err := h.fraudSvc.EvaluateRisk(c.Context(), service.RiskEvaluationRequest{
		CustomerID: req.CustomerID,
		ActorID:    req.ActorID,
		Action:     req.Action,
		IPAddress:  req.IPAddress,
		UserAgent:  req.UserAgent,
		DeviceID:   req.DeviceID,
		Metadata:   req.Metadata,
	})
	if err != nil {
		return writeError(c, http.StatusInternalServerError, CodeInternalError, err.Error())
	}

	return writeSuccess(c, result)
}

// TenantMembershipHandler handles tenant and membership endpoints.
type TenantMembershipHandler struct {
	tenantService      *service.TenantService
	planService        *service.MembershipPlanService
	membershipService  *service.CustomerMembershipService
}

func NewTenantMembershipHandler(
	tenantService *service.TenantService,
	planService *service.MembershipPlanService,
	membershipService *service.CustomerMembershipService,
) *TenantMembershipHandler {
	return &TenantMembershipHandler{
		tenantService:     tenantService,
		planService:       planService,
		membershipService: membershipService,
	}
}

// POST /api/v1/admin/tenants
func (h *TenantMembershipHandler) CreateTenant(c *fiber.Ctx) error {
	var req struct {
		Name       string `json:"name"`
		Domain     string `json:"domain"`
		BrandName  string `json:"brand_name"`
		LogoURL    string `json:"logo_url,omitempty"`
		ThemeColor string `json:"theme_color,omitempty"`
		Currency   string `json:"currency,omitempty"`
	}
	if err := c.BodyParser(&req); err != nil {
		return writeError(c, http.StatusBadRequest, CodeInvalidRequest, "invalid request body")
	}

	tenant, err := h.tenantService.CreateTenant(c.Context(), service.CreateTenantRequest{
		Name:       req.Name,
		Domain:     req.Domain,
		BrandName:  req.BrandName,
		LogoURL:    req.LogoURL,
		ThemeColor: req.ThemeColor,
		Currency:   req.Currency,
	})
	if err != nil {
		if err.Error() == "tenant domain already exists" {
			return writeError(c, http.StatusConflict, "DOMAIN_EXISTS", err.Error())
		}
		return writeError(c, http.StatusInternalServerError, CodeInternalError, err.Error())
	}

	return c.Status(http.StatusCreated).JSON(fiber.Map{
		"success": true,
		"data":    tenant,
	})
}

// GET /api/v1/admin/tenants
func (h *TenantMembershipHandler) ListTenants(c *fiber.Ctx) error {
	offset := c.QueryInt("offset")
	limit := c.QueryInt("limit")
	if limit <= 0 {
		limit = 20
	}

	tenants, err := h.tenantService.ListTenants(c.Context(), offset, limit)
	if err != nil {
		return writeError(c, http.StatusInternalServerError, CodeInternalError, err.Error())
	}

	return writeSuccess(c, tenants)
}

// GET /api/v1/admin/tenants/:id
func (h *TenantMembershipHandler) GetTenant(c *fiber.Ctx) error {
	idStr := c.Params("id")
	var id int64
	fmt.Sscanf(idStr, "%d", &id)

	tenant, err := h.tenantService.GetTenant(c.Context(), id)
	if err != nil {
		return writeError(c, http.StatusNotFound, "TENANT_NOT_FOUND", "tenant not found")
	}

	return writeSuccess(c, tenant)
}

// PUT /api/v1/admin/tenants/:id
func (h *TenantMembershipHandler) UpdateTenant(c *fiber.Ctx) error {
	idStr := c.Params("id")
	var id int64
	fmt.Sscanf(idStr, "%d", &id)

	var req struct {
		Name       *string `json:"name,omitempty"`
		BrandName  *string `json:"brand_name,omitempty"`
		LogoURL    *string `json:"logo_url,omitempty"`
		ThemeColor *string `json:"theme_color,omitempty"`
		Currency   *string `json:"currency,omitempty"`
		IsActive   *bool   `json:"is_active,omitempty"`
	}
	if err := c.BodyParser(&req); err != nil {
		return writeError(c, http.StatusBadRequest, CodeInvalidRequest, "invalid request body")
	}

	tenant, err := h.tenantService.UpdateTenant(c.Context(), id, service.UpdateTenantRequest{
		Name:       req.Name,
		BrandName:  req.BrandName,
		LogoURL:    req.LogoURL,
		ThemeColor: req.ThemeColor,
		Currency:   req.Currency,
		IsActive:   req.IsActive,
	})
	if err != nil {
		return writeError(c, http.StatusInternalServerError, CodeInternalError, err.Error())
	}

	return writeSuccess(c, tenant)
}

// DELETE /api/v1/admin/tenants/:id
func (h *TenantMembershipHandler) DeactivateTenant(c *fiber.Ctx) error {
	idStr := c.Params("id")
	var id int64
	fmt.Sscanf(idStr, "%d", &id)

	if err := h.tenantService.DeactivateTenant(c.Context(), id); err != nil {
		return writeError(c, http.StatusInternalServerError, CodeInternalError, err.Error())
	}

	return writeMessage(c, "Tenant deactivated")
}

// POST /api/v1/admin/membership/plans
func (h *TenantMembershipHandler) CreatePlan(c *fiber.Ctx) error {
	var req struct {
		Name                  string  `json:"name"`
		Description           string  `json:"description,omitempty"`
		PricePerMonth         float64 `json:"price_per_month"`
		FreeDelivery          bool    `json:"free_delivery"`
		DiscountPercent       float64 `json:"discount_percent"`
		TierLevel             int     `json:"tier_level"`
		MaxDiscountPercent    float64 `json:"max_discount_percent"`
		ReferralBonusPercent  float64 `json:"referral_bonus_percent"`
		ReferralMaxPerMonth   int     `json:"referral_max_per_month"`
	}
	if err := c.BodyParser(&req); err != nil {
		return writeError(c, http.StatusBadRequest, CodeInvalidRequest, "invalid request body")
	}

	plan, err := h.planService.CreatePlan(c.Context(), service.CreateMembershipPlanRequest{
		Name:                  req.Name,
		Description:           req.Description,
		PricePerMonth:         req.PricePerMonth,
		FreeDelivery:          req.FreeDelivery,
		DiscountPercent:       req.DiscountPercent,
		TierLevel:             req.TierLevel,
		MaxDiscountPercent:    req.MaxDiscountPercent,
		ReferralBonusPercent:  req.ReferralBonusPercent,
		ReferralMaxPerMonth:   req.ReferralMaxPerMonth,
	})
	if err != nil {
		return writeError(c, http.StatusInternalServerError, CodeInternalError, err.Error())
	}

	return c.Status(http.StatusCreated).JSON(fiber.Map{
		"success": true,
		"data":    plan,
	})
}

// GET /api/v1/membership/plans
func (h *TenantMembershipHandler) ListActivePlans(c *fiber.Ctx) error {
	plans, err := h.planService.ListActivePlans(c.Context())
	if err != nil {
		return writeError(c, http.StatusInternalServerError, CodeInternalError, err.Error())
	}

	return writeSuccess(c, plans)
}

// POST /api/v1/membership/subscribe
func (h *TenantMembershipHandler) SubscribeCustomer(c *fiber.Ctx) error {
	userID := getUserIDFromContext(c)
	if userID == 0 {
		return writeError(c, http.StatusUnauthorized, CodeUnauthorized, "authentication required")
	}

	var req struct {
		PlanID         int64 `json:"plan_id"`
		DurationMonths int    `json:"duration_months,omitempty"`
	}
	if err := c.BodyParser(&req); err != nil {
		return writeError(c, http.StatusBadRequest, CodeInvalidRequest, "invalid request body")
	}

	membership, err := h.membershipService.SubscribeCustomer(c.Context(), service.SubscribeCustomerRequest{
		CustomerID:      userID,
		PlanID:          req.PlanID,
		DurationMonths:  req.DurationMonths,
	})
	if err != nil {
		return writeError(c, http.StatusInternalServerError, CodeInternalError, err.Error())
	}

	return c.Status(http.StatusCreated).JSON(fiber.Map{
		"success": true,
		"data":    membership,
	})
}

// GET /api/v1/membership/me
func (h *TenantMembershipHandler) GetMyMembership(c *fiber.Ctx) error {
	userID := getUserIDFromContext(c)
	if userID == 0 {
		return writeError(c, http.StatusUnauthorized, CodeUnauthorized, "authentication required")
	}

	membership, err := h.membershipService.GetMembership(c.Context(), userID)
	if err != nil {
		return writeError(c, http.StatusNotFound, "MEMBERSHIP_NOT_FOUND", "no active membership")
	}

	benefits, err := h.membershipService.GetMembershipBenefits(c.Context(), userID)
	if err != nil {
		return writeError(c, http.StatusInternalServerError, CodeInternalError, err.Error())
	}

	return writeSuccess(c, fiber.Map{
		"membership": membership,
		"benefits":   benefits,
	})
}

// POST /api/v1/membership/renew
func (h *TenantMembershipHandler) RenewMembership(c *fiber.Ctx) error {
	userID := getUserIDFromContext(c)
	if userID == 0 {
		return writeError(c, http.StatusUnauthorized, CodeUnauthorized, "authentication required")
	}

	var req struct {
		DurationMonths int `json:"duration_months,omitempty"`
	}
	if err := c.BodyParser(&req); err != nil {
		return writeError(c, http.StatusBadRequest, CodeInvalidRequest, "invalid request body")
	}

	membership, err := h.membershipService.RenewMembership(c.Context(), userID, req.DurationMonths)
	if err != nil {
		return writeError(c, http.StatusInternalServerError, CodeInternalError, err.Error())
	}

	return writeSuccess(c, membership)
}

// POST /api/v1/membership/cancel
func (h *TenantMembershipHandler) CancelMembership(c *fiber.Ctx) error {
	userID := getUserIDFromContext(c)
	if userID == 0 {
		return writeError(c, http.StatusUnauthorized, CodeUnauthorized, "authentication required")
	}

	if err := h.membershipService.CancelMembership(c.Context(), userID); err != nil {
		return writeError(c, http.StatusInternalServerError, CodeInternalError, err.Error())
	}

	return writeMessage(c, "Membership cancelled")
}

// GET /api/v1/membership/benefits
func (h *TenantMembershipHandler) GetMembershipBenefits(c *fiber.Ctx) error {
	userID := getUserIDFromContext(c)
	if userID == 0 {
		return writeError(c, http.StatusUnauthorized, CodeUnauthorized, "authentication required")
	}

	benefits, err := h.membershipService.GetMembershipBenefits(c.Context(), userID)
	if err != nil {
		return writeError(c, http.StatusInternalServerError, CodeInternalError, err.Error())
	}

	return writeSuccess(c, benefits)
}

// GetMembershipStatus handles GET /api/v1/customers/membership/status.
func (h *TenantMembershipHandler) GetMembershipStatus(c *fiber.Ctx) error {
	userID := getUserIDFromContext(c)
	if userID == 0 {
		return writeError(c, http.StatusUnauthorized, CodeUnauthorized, "authentication required")
	}
	membership, err := h.membershipService.GetMembership(c.Context(), userID)
	if err != nil {
		return writeSuccess(c, map[string]interface{}{"status": "INACTIVE"})
	}
	return writeSuccess(c, membership)
}

// GetMembershipPlans handles GET /api/v1/customers/membership/plans and /api/v1/membership/plans.
func (h *TenantMembershipHandler) GetMembershipPlans(c *fiber.Ctx) error {
	plans, err := h.planService.ListActivePlans(c.Context())
	if err != nil {
		return writeError(c, http.StatusInternalServerError, CodeInternalError, err.Error())
	}
	return writeSuccess(c, plans)
}

type HealthHandler struct{}

func NewHealthHandler() *HealthHandler {
	return &HealthHandler{}
}

func (h *HealthHandler) Health(c *fiber.Ctx) error {
	return c.Status(http.StatusOK).JSON(fiber.Map{
		"status":    "UP",
		"service":   "identity",
		"timestamp": time.Now().Unix(),
	})
}

func getUserIDFromContext(c *fiber.Ctx) int64 {
	if val := c.Locals("user_id"); val != nil {
		if id, ok := val.(int64); ok {
			return id
		}
	}
	if idStr := c.Get("X-User-ID"); idStr != "" {
		var id int64
		fmt.Sscanf(idStr, "%d", &id)
		return id
	}
	return 0
}

func getUserEmailFromContext(c *fiber.Ctx) string {
	if val := c.Locals("user_email"); val != nil {
		if email, ok := val.(string); ok {
			return email
		}
	}
	return ""
}

// AdminUserHandler handles admin user management endpoints.
type AdminUserHandler struct {
	accountService *service.AccountProfileService
}

func NewAdminUserHandler(accountService *service.AccountProfileService) *AdminUserHandler {
	return &AdminUserHandler{accountService: accountService}
}

// POST /api/v1/admin/users/owner
func (h *AdminUserHandler) RegisterOwner(c *fiber.Ctx) error {
	var req struct {
		Email           string `json:"email"`
		FullName        string `json:"full_name"`
		PhoneNumber     string `json:"phone_number"`
		BusinessLicense string `json:"business_license"`
	}
	if err := c.BodyParser(&req); err != nil {
		return writeError(c, http.StatusBadRequest, CodeInvalidRequest, "invalid request body")
	}

	user, err := h.accountService.RegisterOwner(c.Context(), req.Email, req.FullName, req.PhoneNumber, req.BusinessLicense)
	if err != nil {
		if err.Error() == "owner email already registered" {
			return writeError(c, http.StatusConflict, "OWNER_EMAIL_EXISTS", err.Error())
		}
		return writeError(c, http.StatusInternalServerError, CodeInternalError, err.Error())
	}

	return c.Status(http.StatusCreated).JSON(fiber.Map{
		"success": true,
		"data":    user,
	})
}

// POST /api/v1/admin/users/agent
func (h *AdminUserHandler) RegisterAgent(c *fiber.Ctx) error {
	var req struct {
		Email       string `json:"email"`
		FullName    string `json:"full_name"`
		PhoneNumber string `json:"phone_number"`
	}
	if err := c.BodyParser(&req); err != nil {
		return writeError(c, http.StatusBadRequest, CodeInvalidRequest, "invalid request body")
	}

	user, err := h.accountService.RegisterAgent(c.Context(), req.Email, req.FullName, req.PhoneNumber)
	if err != nil {
		return writeError(c, http.StatusInternalServerError, CodeInternalError, err.Error())
	}

	return c.Status(http.StatusCreated).JSON(fiber.Map{
		"success": true,
		"data":    user,
	})
}

// GET /api/v1/admin/users/:id
func (h *AdminUserHandler) GetUser(c *fiber.Ctx) error {
	idStr := c.Params("id")
	var id int64
	fmt.Sscanf(idStr, "%d", &id)

	user, err := h.accountService.GetUser(c.Context(), id)
	if err != nil {
		return writeError(c, http.StatusNotFound, "USER_NOT_FOUND", "user not found")
	}

	return writeSuccess(c, user)
}

// ListUsers handles GET /api/v1/internal/admin/users.
func (h *AdminUserHandler) ListUsers(c *fiber.Ctx) error {
	offset := c.QueryInt("offset", 0)
	limit := c.QueryInt("limit", 20)
	users, err := h.accountService.ListUsers(c.Context(), offset, limit)
	if err != nil {
		return writeError(c, http.StatusInternalServerError, CodeInternalError, err.Error())
	}
	return writeSuccess(c, users)
}

// UpdateUser handles PUT /api/v1/internal/admin/users/:id/*.
func (h *AdminUserHandler) UpdateUser(c *fiber.Ctx) error {
	idStr := c.Params("id")
	var id int64
	fmt.Sscanf(idStr, "%d", &id)

	var req struct {
		IsActive *bool  `json:"is_active"`
		Role     string `json:"role"`
	}
	if err := c.BodyParser(&req); err != nil {
		return writeError(c, http.StatusBadRequest, CodeInvalidRequest, "invalid request body")
	}

	user, err := h.accountService.UpdateUserStatus(c.Context(), id, req.IsActive, req.Role)
	if err != nil {
		return writeError(c, http.StatusInternalServerError, CodeInternalError, err.Error())
	}
	return writeSuccess(c, user)
}

// AffiliateHandler handles affiliate code management endpoints.
type AffiliateHandler struct {
	affiliateCodeRepo     repository.AffiliateCodeRepository
	affiliateReferralRepo repository.AffiliateReferralRepository
	customerRepo          repository.CustomerRepository
}

func NewAffiliateHandler(
	affiliateCodeRepo repository.AffiliateCodeRepository,
	affiliateReferralRepo repository.AffiliateReferralRepository,
	customerRepo repository.CustomerRepository,
) *AffiliateHandler {
	return &AffiliateHandler{
		affiliateCodeRepo:     affiliateCodeRepo,
		affiliateReferralRepo: affiliateReferralRepo,
		customerRepo:          customerRepo,
	}
}

// GET /api/v1/admin/affiliate/codes
func (h *AffiliateHandler) ListAffiliateCodes(c *fiber.Ctx) error {
	// Implementation would query the repo
	return writeSuccess(c, fiber.Map{"codes": []interface{}{}})
}

// POST /api/v1/admin/affiliate/codes
func (h *AffiliateHandler) CreateAffiliateCode(c *fiber.Ctx) error {
	var req struct {
		Name         string  `json:"name"`
		Channel      string  `json:"channel"`
		RewardAmount float64 `json:"reward_amount"`
		MaxUses      int     `json:"max_uses"`
		ExpiresAt    *time.Time `json:"expires_at,omitempty"`
	}
	if err := c.BodyParser(&req); err != nil {
		return writeError(c, http.StatusBadRequest, CodeInvalidRequest, "invalid request body")
	}

	ac := &entity.AffiliateCode{
		Code:           service.GenerateAffiliateCode(),
		Name:           req.Name,
		Channel:        req.Channel,
		RewardAmount:   req.RewardAmount,
		MaxUses:        req.MaxUses,
		ExpiresAt:      req.ExpiresAt,
		IsActive:       true,
		CreatedAt:      time.Now().UTC(),
		UpdatedAt:      time.Now().UTC(),
	}

	if err := h.affiliateCodeRepo.Create(c.Context(), ac); err != nil {
		return writeError(c, http.StatusInternalServerError, CodeInternalError, err.Error())
	}

	return c.Status(http.StatusCreated).JSON(fiber.Map{
		"success": true,
		"data":    ac,
	})
}

// POST /api/v1/admin/affiliate/codes/:id/deactivate
func (h *AffiliateHandler) DeactivateAffiliateCode(c *fiber.Ctx) error {
	idStr := c.Params("id")
	var id int64
	fmt.Sscanf(idStr, "%d", &id)

	ac, err := h.affiliateCodeRepo.FindByID(c.Context(), id)
	if err != nil {
		return writeError(c, http.StatusNotFound, "AFFILIATE_CODE_NOT_FOUND", "affiliate code not found")
	}

	ac.IsActive = false
	ac.UpdatedAt = time.Now().UTC()
	if err := h.affiliateCodeRepo.Update(c.Context(), ac); err != nil {
		return writeError(c, http.StatusInternalServerError, CodeInternalError, err.Error())
	}

	return writeMessage(c, "Affiliate code deactivated")
}

// POST /api/v1/admin/affiliate/record-signup
func (h *AffiliateHandler) RecordSignup(c *fiber.Ctx) error {
	var req struct {
		Code         string `json:"code"`
		CustomerID   int64  `json:"customer_id"`
	}
	if err := c.BodyParser(&req); err != nil {
		return writeError(c, http.StatusBadRequest, CodeInvalidRequest, "invalid request body")
	}

	ac, err := h.affiliateCodeRepo.FindByCode(c.Context(), req.Code)
	if err != nil {
		return writeError(c, http.StatusBadRequest, "INVALID_AFFILIATE_CODE", "invalid affiliate code")
	}

	if !ac.IsActive {
		return writeError(c, http.StatusBadRequest, "AFFILIATE_CODE_INACTIVE", "affiliate code is not active")
	}

	referral := &entity.AffiliateReferral{
		AffiliateCode:   ac.Code,
		ReferredByID:    0, // Would be set from the affiliate code owner
		ReferredUserID:  req.CustomerID,
		RewardAmount:    ac.RewardAmount,
		CreatedAt:       time.Now().UTC(),
	}

	if err := h.affiliateReferralRepo.Create(c.Context(), referral); err != nil {
		return writeError(c, http.StatusInternalServerError, CodeInternalError, err.Error())
	}

	return writeMessage(c, "Referral recorded")
}

// ListCodes handles GET /api/v1/affiliate/codes.
func (h *AffiliateHandler) ListCodes(c *fiber.Ctx) error {
	offset := c.QueryInt("offset", 0)
	limit := c.QueryInt("limit", 50)
	codes, err := h.affiliateCodeRepo.List(c.Context(), offset, limit)
	if err != nil {
		return writeError(c, http.StatusInternalServerError, CodeInternalError, err.Error())
	}
	return writeSuccess(c, codes)
}

// CreateCode handles POST /api/v1/affiliate/codes.
func (h *AffiliateHandler) CreateCode(c *fiber.Ctx) error {
	return h.CreateAffiliateCode(c)
}

// UpdateCode handles PUT /api/v1/affiliate/codes/:id.
func (h *AffiliateHandler) UpdateCode(c *fiber.Ctx) error {
	idStr := c.Params("id")
	var id int64
	fmt.Sscanf(idStr, "%d", &id)
	ac, err := h.affiliateCodeRepo.FindByID(c.Context(), id)
	if err != nil {
		return writeError(c, http.StatusNotFound, "NOT_FOUND", "affiliate code not found")
	}
	var req struct {
		Code     string `json:"code"`
		Channel  string `json:"channel"`
		IsActive bool   `json:"is_active"`
	}
	if err := c.BodyParser(&req); err != nil {
		return writeError(c, http.StatusBadRequest, CodeInvalidRequest, "invalid request body")
	}
	if req.Code != "" {
		ac.Code = req.Code
	}
	if req.Channel != "" {
		ac.Channel = req.Channel
	}
	ac.IsActive = req.IsActive
	if err := h.affiliateCodeRepo.Update(c.Context(), ac); err != nil {
		return writeError(c, http.StatusInternalServerError, CodeInternalError, err.Error())
	}
	return writeSuccess(c, ac)
}

// DeleteCode handles DELETE /api/v1/affiliate/codes/:id.
func (h *AffiliateHandler) DeleteCode(c *fiber.Ctx) error {
	idStr := c.Params("id")
	var id int64
	fmt.Sscanf(idStr, "%d", &id)
	if err := h.affiliateCodeRepo.Delete(c.Context(), id); err != nil {
		return writeError(c, http.StatusInternalServerError, CodeInternalError, err.Error())
	}
	return writeMessage(c, "code deleted")
}

// GetCodeStats handles GET /api/v1/affiliate/codes/:id/stats.
func (h *AffiliateHandler) GetCodeStats(c *fiber.Ctx) error {
	idStr := c.Params("id")
	var id int64
	fmt.Sscanf(idStr, "%d", &id)
	ac, err := h.affiliateCodeRepo.FindByID(c.Context(), id)
	if err != nil {
		return writeError(c, http.StatusNotFound, "NOT_FOUND", "affiliate code not found")
	}
	referrals, err := h.affiliateReferralRepo.FindByAffiliateCode(c.Context(), ac.Code)
	if err != nil {
		return writeError(c, http.StatusInternalServerError, CodeInternalError, err.Error())
	}
	return writeSuccess(c, fiber.Map{"referral_count": len(referrals)})
}

// TrackReferral handles POST /api/v1/affiliate/track.
func (h *AffiliateHandler) TrackReferral(c *fiber.Ctx) error {
	return h.RecordSignup(c)
}

// ComplianceHandler handles compliance and audit endpoints.
type ComplianceHandler struct {
	auditRepo       repository.AuditEventRepository
	consentService  *service.ConsentService
	deviceTokenRepo repository.DeviceTokenRepository
	addressRepo     repository.AddressRepository
	favoriteRepo    repository.FavoriteRestaurantRepository
}

func NewComplianceHandler(auditRepo repository.AuditEventRepository) *ComplianceHandler {
	return &ComplianceHandler{auditRepo: auditRepo}
}

// SetCascadeRepos injects repositories used for GDPR cascade delete.
func (h *ComplianceHandler) SetCascadeRepos(deviceTokenRepo repository.DeviceTokenRepository, addressRepo repository.AddressRepository, favoriteRepo repository.FavoriteRestaurantRepository) {
	h.deviceTokenRepo = deviceTokenRepo
	h.addressRepo = addressRepo
	h.favoriteRepo = favoriteRepo
}

// SetConsentService sets the consent service (optional).
func (h *ComplianceHandler) SetConsentService(s *service.ConsentService) { h.consentService = s }

// POST /api/v1/admin/compliance/consent
func (h *ComplianceHandler) SetConsent(c *fiber.Ctx) error {
	userID, _ := strconv.ParseInt(c.Query("user_id", "0"), 10, 64)
	var req struct {
		Purpose string `json:"purpose"`
		Granted bool   `json:"granted"`
	}
	if err := c.BodyParser(&req); err != nil {
		return writeError(c, 400, "INVALID_BODY", err.Error())
	}
	rec, err := h.consentService.Record(c.Context(), userID, req.Purpose, req.Granted)
	if err != nil {
		return writeError(c, 400, "CONSENT_FAILED", err.Error())
	}
	return c.JSON(fiber.Map{"success": true, "data": rec})
}

// GET /api/v1/admin/compliance/consent
func (h *ComplianceHandler) HasConsent(c *fiber.Ctx) error {
	userID, _ := strconv.ParseInt(c.Query("user_id", "0"), 10, 64)
	ok, err := h.consentService.HasConsent(c.Context(), userID, c.Query("purpose", ""))
	if err != nil {
		return writeError(c, 400, "CONSENT_FAILED", err.Error())
	}
	return c.JSON(fiber.Map{"success": true, "data": fiber.Map{"granted": ok}})
}

// POST /api/v1/admin/compliance/consent/withdraw
func (h *ComplianceHandler) WithdrawConsent(c *fiber.Ctx) error {
	userID, _ := strconv.ParseInt(c.Query("user_id", "0"), 10, 64)
	if err := h.consentService.Withdraw(c.Context(), userID, c.Query("purpose", "")); err != nil {
		return writeError(c, 400, "CONSENT_FAILED", err.Error())
	}
	return c.JSON(fiber.Map{"success": true})
}

// GET /api/v1/admin/compliance/audit
func (h *ComplianceHandler) GetAuditEvents(c *fiber.Ctx) error {
	events, err := h.auditRepo.FindWithFilter(c.Context(), nil)
	if err != nil {
		return writeError(c, http.StatusInternalServerError, CodeInternalError, err.Error())
	}

	return writeSuccess(c, events)
}

// POST /api/v1/compliance/export - GDPR data export
func (h *ComplianceHandler) ExportUserData(c *fiber.Ctx) error {
	userID, _ := strconv.ParseInt(c.Query("user_id", "0"), 10, 64)
	if userID == 0 {
		return writeError(c, http.StatusBadRequest, "INVALID_REQUEST", "user_id query parameter required")
	}

	if h.consentService == nil {
		return writeError(c, http.StatusServiceUnavailable, "UNAVAILABLE", "consent service not configured")
	}

	data, err := h.consentService.ExportUserData(c.Context(), userID)
	if err != nil {
		return writeError(c, http.StatusInternalServerError, "EXPORT_FAILED", err.Error())
	}

	return writeSuccess(c, data)
}

// GET /api/v1/admin/compliance/consents - list all consents for a user
func (h *ComplianceHandler) ListConsents(c *fiber.Ctx) error {
	userID, _ := strconv.ParseInt(c.Query("user_id", "0"), 10, 64)
	if userID == 0 {
		return writeError(c, http.StatusBadRequest, "INVALID_REQUEST", "user_id query parameter required")
	}

	if h.consentService == nil {
		return writeError(c, http.StatusServiceUnavailable, "UNAVAILABLE", "consent service not configured")
	}

	consents, err := h.consentService.ListConsents(c.Context(), userID)
	if err != nil {
		return writeError(c, http.StatusInternalServerError, "LIST_FAILED", err.Error())
	}

	return writeSuccess(c, fiber.Map{"consents": consents})
}

// DELETE /api/v1/compliance/users/:userID - GDPR right to be forgotten (delete user data)
func (h *ComplianceHandler) DeleteUserData(c *fiber.Ctx) error {
	userIDStr := c.Params("userID")
	userID, err := strconv.ParseInt(userIDStr, 10, 64)
	if err != nil || userID == 0 {
		return writeError(c, http.StatusBadRequest, "INVALID_REQUEST", "valid userID path parameter required")
	}

	if h.consentService == nil {
		return writeError(c, http.StatusServiceUnavailable, "UNAVAILABLE", "consent service not configured")
	}

	ctx := c.Context()
	deleted := map[string]int{}

	// Delete consents
	if consents, err := h.consentService.ListConsents(ctx, userID); err == nil {
		deleted["consents"] = len(consents)
	}
	if h.consentService != nil {
		_ = h.consentService.DeleteByUserID(ctx, userID)
	}

	// Delete device tokens
	if h.deviceTokenRepo != nil {
		if tokens, err := h.deviceTokenRepo.FindByUserID(ctx, userID); err == nil {
			for _, t := range tokens {
				_ = h.deviceTokenRepo.Delete(ctx, t.ID)
			}
			deleted["device_tokens"] = len(tokens)
		}
	}

	// Delete addresses
	if h.addressRepo != nil {
		if addrs, err := h.addressRepo.FindByCustomerID(ctx, userID); err == nil {
			for _, a := range addrs {
				_ = h.addressRepo.Delete(ctx, a.ID)
			}
			deleted["addresses"] = len(addrs)
		}
	}

	// Delete favorites
	if h.favoriteRepo != nil {
		if favs, err := h.favoriteRepo.FindByCustomerID(ctx, userID); err == nil {
			for _, f := range favs {
				_ = h.favoriteRepo.Delete(ctx, userID, f.RestaurantID)
			}
			deleted["favorites"] = len(favs)
		}
	}

	return writeSuccess(c, fiber.Map{
		"success": true,
		"message": "user data deletion completed",
		"user_id": userID,
		"deleted": deleted,
	})
}

// CustomerAccountHandler handles customer account management.
type CustomerAccountHandler struct {
	customerRepo   repository.CustomerRepository
	addressRepo    repository.AddressRepository
	addressService *service.AddressService
}

func NewCustomerAccountHandler(
	customerRepo repository.CustomerRepository,
	addressRepo repository.AddressRepository,
	addressService *service.AddressService,
) *CustomerAccountHandler {
	return &CustomerAccountHandler{
		customerRepo:   customerRepo,
		addressRepo:    addressRepo,
		addressService: addressService,
	}
}

// GET /api/v1/customers/:id/addresses
func (h *CustomerAccountHandler) GetAddresses(c *fiber.Ctx) error {
	idStr := c.Params("id")
	var id int64
	fmt.Sscanf(idStr, "%d", &id)

	addresses, err := h.addressRepo.FindByCustomerID(c.Context(), id)
	if err != nil {
		return writeError(c, http.StatusInternalServerError, CodeInternalError, err.Error())
	}

	return writeSuccess(c, addresses)
}

// POST /api/v1/customers/:id/addresses
func (h *CustomerAccountHandler) AddAddress(c *fiber.Ctx) error {
	idStr := c.Params("id")
	var id int64
	fmt.Sscanf(idStr, "%d", &id)

	var req request.AddressRequest
	if err := c.BodyParser(&req); err != nil {
		return writeError(c, http.StatusBadRequest, CodeInvalidRequest, "invalid request body")
	}

	address, err := h.addressService.AddAddress(c.Context(), id, req)
	if err != nil {
		return writeError(c, http.StatusInternalServerError, CodeInternalError, err.Error())
	}

	return c.Status(http.StatusCreated).JSON(fiber.Map{
		"success": true,
		"data":    address,
	})
}

// CustomerSelfHandler handles customer self-service endpoints.
type CustomerSelfHandler struct {
	accountService  *service.AccountProfileService
	deviceTokenRepo repository.DeviceTokenRepository
	addressService  *service.AddressService
	referralService *service.ReferralService
}

func NewCustomerSelfHandler(
	accountService *service.AccountProfileService,
	deviceTokenRepo repository.DeviceTokenRepository,
	addressService *service.AddressService,
	referralService *service.ReferralService,
) *CustomerSelfHandler {
	return &CustomerSelfHandler{
		accountService:   accountService,
		deviceTokenRepo:  deviceTokenRepo,
		addressService:   addressService,
		referralService:  referralService,
	}
}

// GET /api/v1/customers/me/devices
func (h *CustomerSelfHandler) GetMyDevices(c *fiber.Ctx) error {
	userID := getUserIDFromContext(c)
	if userID == 0 {
		return writeError(c, http.StatusUnauthorized, CodeUnauthorized, "authentication required")
	}

	devices, err := h.deviceTokenRepo.FindByUserID(c.Context(), userID)
	if err != nil {
		return writeError(c, http.StatusInternalServerError, CodeInternalError, err.Error())
	}

	return writeSuccess(c, devices)
}

// DELETE /api/v1/customers/me/devices/:id
func (h *CustomerSelfHandler) DeleteMyDevice(c *fiber.Ctx) error {
	userID := getUserIDFromContext(c)
	if userID == 0 {
		return writeError(c, http.StatusUnauthorized, CodeUnauthorized, "authentication required")
	}

	idStr := c.Params("id")
	var id int64
	fmt.Sscanf(idStr, "%d", &id)

	if err := h.deviceTokenRepo.Delete(c.Context(), id); err != nil {
		return writeError(c, http.StatusInternalServerError, CodeInternalError, err.Error())
	}

	return writeMessage(c, "Device deleted")
}

// GET /api/v1/customers/me/addresses
func (h *CustomerSelfHandler) GetMyAddresses(c *fiber.Ctx) error {
	userID := getUserIDFromContext(c)
	if userID == 0 {
		return writeError(c, http.StatusUnauthorized, CodeUnauthorized, "authentication required")
	}

	addresses, err := h.addressService.ListAddresses(c.Context(), userID)
	if err != nil {
		return writeError(c, http.StatusInternalServerError, CodeInternalError, err.Error())
	}

	return writeSuccess(c, addresses)
}

// POST /api/v1/customers/me/addresses
func (h *CustomerSelfHandler) AddMyAddress(c *fiber.Ctx) error {
	userID := getUserIDFromContext(c)
	if userID == 0 {
		return writeError(c, http.StatusUnauthorized, CodeUnauthorized, "authentication required")
	}

	var req request.AddressRequest
	if err := c.BodyParser(&req); err != nil {
		return writeError(c, http.StatusBadRequest, CodeInvalidRequest, "invalid request body")
	}

	address, err := h.addressService.AddAddress(c.Context(), userID, req)
	if err != nil {
		return writeError(c, http.StatusInternalServerError, CodeInternalError, err.Error())
	}

	return c.Status(http.StatusCreated).JSON(fiber.Map{
		"success": true,
		"data":    address,
	})
}

// PUT /api/v1/customers/me/addresses/:id
func (h *CustomerSelfHandler) UpdateMyAddress(c *fiber.Ctx) error {
	userID := getUserIDFromContext(c)
	if userID == 0 {
		return writeError(c, http.StatusUnauthorized, CodeUnauthorized, "authentication required")
	}

	var id int64
	fmt.Sscanf(c.Params("id"), "%d", &id)

	var req request.AddressRequest
	if err := c.BodyParser(&req); err != nil {
		return writeError(c, http.StatusBadRequest, CodeInvalidRequest, "invalid request body")
	}

	address, err := h.addressService.UpdateAddress(c.Context(), userID, id, req)
	if err != nil {
		if errors.Is(err, service.ErrAddressNotFound) {
			return writeError(c, http.StatusNotFound, CodeInvalidRequest, "address not found")
		}
		return writeError(c, http.StatusInternalServerError, CodeInternalError, err.Error())
	}

	return writeSuccess(c, address)
}

// PUT /api/v1/customers/me/addresses/:id/set-default
func (h *CustomerSelfHandler) SetDefaultMyAddress(c *fiber.Ctx) error {
	userID := getUserIDFromContext(c)
	if userID == 0 {
		return writeError(c, http.StatusUnauthorized, CodeUnauthorized, "authentication required")
	}

	var id int64
	fmt.Sscanf(c.Params("id"), "%d", &id)

	address, err := h.addressService.SetDefaultAddress(c.Context(), userID, id)
	if err != nil {
		if errors.Is(err, service.ErrAddressNotFound) {
			return writeError(c, http.StatusNotFound, CodeInvalidRequest, "address not found")
		}
		return writeError(c, http.StatusInternalServerError, CodeInternalError, err.Error())
	}

	return writeSuccess(c, address)
}

// DELETE /api/v1/customers/me/addresses/:id
func (h *CustomerSelfHandler) DeleteMyAddress(c *fiber.Ctx) error {
	userID := getUserIDFromContext(c)
	if userID == 0 {
		return writeError(c, http.StatusUnauthorized, CodeUnauthorized, "authentication required")
	}

	var id int64
	fmt.Sscanf(c.Params("id"), "%d", &id)

	if err := h.addressService.DeleteAddress(c.Context(), userID, id); err != nil {
		if errors.Is(err, service.ErrAddressNotFound) {
			return writeError(c, http.StatusNotFound, CodeInvalidRequest, "address not found")
		}
		return writeError(c, http.StatusInternalServerError, CodeInternalError, err.Error())
	}

	return writeMessage(c, "Address deleted")
}

// GET /api/v1/customers/me/referral
func (h *CustomerSelfHandler) GetMyReferral(c *fiber.Ctx) error {
	userID := getUserIDFromContext(c)
	if userID == 0 {
		return writeError(c, http.StatusUnauthorized, CodeUnauthorized, "authentication required")
	}

	stats, err := h.referralService.GetReferralStats(c.Context(), userID)
	if err != nil {
		return writeError(c, http.StatusInternalServerError, CodeInternalError, err.Error())
	}

	return writeSuccess(c, stats)
}

// JwksHandler handles JWKS endpoint for JWT key discovery.
type JwksHandler struct {
	jwtService *service.JwtService
}

func NewJwksHandler(jwtService *service.JwtService) *JwksHandler {
	return &JwksHandler{jwtService: jwtService}
}

// GET /.well-known/jwks.json
func (h *JwksHandler) GetJWKS(c *fiber.Ctx) error {
	return c.JSON(jwksResponse(h.jwtService))
}

// KeyRotationHandler handles key rotation endpoints.
type KeyRotationHandler struct {
	jwtService *service.JwtService
}

func NewKeyRotationHandler(jwtService *service.JwtService) *KeyRotationHandler {
	return &KeyRotationHandler{jwtService: jwtService}
}

// POST /api/v1/admin/keys/rotate
func (h *KeyRotationHandler) RotateKeys(c *fiber.Ctx) error {
	if h.jwtService == nil {
		return writeError(c, http.StatusServiceUnavailable, "UNAVAILABLE", "key rotation service not configured")
	}

	pubPEM, err := h.jwtService.RotateKeys()
	if err != nil {
		return writeError(c, http.StatusInternalServerError, "ROTATION_FAILED", err.Error())
	}

	return writeSuccess(c, fiber.Map{
		"success":    true,
		"message":    "keys rotated successfully",
		"public_key": pubPEM,
	})
}

// GET /api/v1/admin/keys/status
func (h *KeyRotationHandler) GetStatus(c *fiber.Ctx) error {
	if h.jwtService == nil {
		return writeError(c, http.StatusServiceUnavailable, "UNAVAILABLE", "key rotation service not configured")
	}
	// Return current key configuration status
	alg := "RS256"
	return writeSuccess(c, fiber.Map{
		"algorithm":       alg,
		"key_id":          "current",
		"access_ttl_sec":  h.jwtService.GetAccessTTL().Seconds(),
		"refresh_ttl_sec": h.jwtService.GetRefreshTTL().Seconds(),
		"status":          "active",
	})
}

// POST /api/v1/admin/keys/refresh
func (h *KeyRotationHandler) RefreshKeys(c *fiber.Ctx) error {
	if h.jwtService == nil {
		return writeError(c, http.StatusServiceUnavailable, "UNAVAILABLE", "key rotation service not configured")
	}

	pubPEM, err := h.jwtService.GetPublicKeyPEM()
	if err != nil {
		return writeError(c, http.StatusInternalServerError, "REFRESH_FAILED", err.Error())
	}

	return writeSuccess(c, fiber.Map{
		"success":    true,
		"message":    "keys refreshed from current service",
		"public_key": pubPEM,
	})
}

// PlatformHandler handles platform info endpoints.
type PlatformHandler struct{}

func NewPlatformHandler() *PlatformHandler {
	return &PlatformHandler{}
}

// GET /api/v1/platform/info
func (h *PlatformHandler) GetPlatformInfo(c *fiber.Ctx) error {
	return writeSuccess(c, fiber.Map{
		"name":    "bhukkad-identity",
		"version": "1.0.0",
		"status":  "UP",
	})
}

// GET /api/v1/platform/cities
func (h *PlatformHandler) GetCities(c *fiber.Ctx) error {
	// Return list of supported cities
	cities := []string{"Mumbai", "Delhi", "Bangalore", "Hyderabad", "Chennai", "Kolkata", "Pune", "Ahmedabad"}
	return writeSuccess(c, fiber.Map{"cities": cities})
}

// GET /api/v1/platform/tenants
func (h *PlatformHandler) GetTenants(c *fiber.Ctx) error {
	// Return list of platform tenants (public info only)
	tenants := []fiber.Map{
		{"id": "bhukkad", "name": "Bhukkad Platform", "domain": "bhukkad.com"},
	}
	return writeSuccess(c, fiber.Map{"tenants": tenants})
}

// TenantHandler handles tenant management endpoints (additional to TenantMembershipHandler).
type TenantHandler struct {
	tenantService *service.TenantService
}

func NewTenantHandler(tenantService *service.TenantService) *TenantHandler {
	return &TenantHandler{tenantService: tenantService}
}

// GET /api/v1/admin/tenants/:id
func (h *TenantHandler) GetTenant(c *fiber.Ctx) error {
	idStr := c.Params("id")
	var id int64
	fmt.Sscanf(idStr, "%d", &id)

	tenant, err := h.tenantService.GetTenant(c.Context(), id)
	if err != nil {
		return writeError(c, http.StatusNotFound, "TENANT_NOT_FOUND", "tenant not found")
	}

	return writeSuccess(c, tenant)
}

// GET /api/v1/admin/tenants/:id/domains
func (h *TenantHandler) GetTenantDomains(c *fiber.Ctx) error {
	idStr := c.Params("id")
	var id int64
	fmt.Sscanf(idStr, "%d", &id)

	tenant, err := h.tenantService.GetTenant(c.Context(), id)
	if err != nil {
		return writeError(c, http.StatusNotFound, "TENANT_NOT_FOUND", "tenant not found")
	}

	return writeSuccess(c, fiber.Map{
		"domains": []string{tenant.Domain},
	})
}

// GET /api/v1/admin/tenants/by-domain/:domain
func (h *TenantHandler) GetTenantByDomain(c *fiber.Ctx) error {
	domain := c.Params("domain")
	tenant, err := h.tenantService.GetTenantByDomain(c.Context(), domain)
	if err != nil {
		return writeError(c, http.StatusNotFound, "TENANT_NOT_FOUND", err.Error())
	}
	return writeSuccess(c, tenant)
}

// POST /api/v1/admin/tenants/:id/verify-domain
func (h *TenantHandler) VerifyDomain(c *fiber.Ctx) error {
	idStr := c.Params("id")
	var id int64
	fmt.Sscanf(idStr, "%d", &id)

	domain := c.Query("domain")
	if domain == "" {
		return writeError(c, http.StatusBadRequest, "INVALID_REQUEST", "domain query parameter required")
	}

	err := h.tenantService.VerifyDomain(c.Context(), id, domain)
	if err != nil {
		return writeError(c, http.StatusBadRequest, "VERIFY_FAILED", err.Error())
	}
	return writeSuccess(c, fiber.Map{"verified": true, "domain": domain})
}

// GET /api/v1/admin/tenants/:id/features
func (h *TenantHandler) GetTenantFeatures(c *fiber.Ctx) error {
	idStr := c.Params("id")
	var id int64
	fmt.Sscanf(idStr, "%d", &id)

	features, err := h.tenantService.GetFeatures(c.Context(), id)
	if err != nil {
		return writeError(c, http.StatusInternalServerError, "FEATURES_FAILED", err.Error())
	}
	return writeSuccess(c, features)
}

// GetTenants handles GET /api/v1/tenants.
func (h *TenantHandler) GetTenants(c *fiber.Ctx) error {
	tenants, err := h.tenantService.ListTenants(c.Context(), 0, 50)
	if err != nil {
		return writeError(c, http.StatusInternalServerError, "LIST_FAILED", err.Error())
	}
	return writeSuccess(c, tenants)
}

// CreateTenant handles POST /api/v1/tenants.
func (h *TenantHandler) CreateTenant(c *fiber.Ctx) error {
	var req struct {
		Name   string `json:"name"`
		Domain string `json:"domain"`
	}
	if err := c.BodyParser(&req); err != nil {
		return writeError(c, http.StatusBadRequest, "INVALID_REQUEST", "invalid request body")
	}
	tenant, err := h.tenantService.CreateTenant(c.Context(), service.CreateTenantRequest{Name: req.Name, Domain: req.Domain})
	if err != nil {
		return writeError(c, http.StatusBadRequest, "CREATE_FAILED", err.Error())
	}
	return writeSuccess(c, tenant)
}
