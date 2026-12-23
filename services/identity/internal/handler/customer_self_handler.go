package handler

import (
	"errors"
	"strconv"

	"github.com/bhukkad/identity/internal/model"
	"github.com/bhukkad/identity/internal/service"
	"github.com/bhukkad/platform/audit"
	"github.com/bhukkad/platform/auth"
	pmiddleware "github.com/bhukkad/platform/middleware"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type CustomerSelfHandler struct {
	auditLogger         *audit.Logger
	userService         service.UserServiceInterface
	identityService     service.IdentityServiceInterface
	referralService     service.ReferralServiceInterface
	complianceService   service.ComplianceServiceInterface
	refreshTokenService service.RefreshTokenServiceInterface
}

func NewCustomerSelfHandler(
	userService service.UserServiceInterface,
	identityService service.IdentityServiceInterface,
	referralService service.ReferralServiceInterface,
	complianceService service.ComplianceServiceInterface,
	refreshTokenService service.RefreshTokenServiceInterface,
) *CustomerSelfHandler {
	return &CustomerSelfHandler{
		auditLogger:         audit.NewLogger(),
		userService:         userService,
		identityService:     identityService,
		referralService:     referralService,
		complianceService:   complianceService,
		refreshTokenService: refreshTokenService,
	}
}

func (h *CustomerSelfHandler) RegisterRoutes(router fiber.Router) {
	me := router.Group("/customers/me")
	me.Use(auth.AuthMiddleware())
	me.Get("/profile", h.GetProfile)
	me.Put("/profile", h.UpdateProfile)
	me.Get("/referral", h.GetReferralInfo)
	me.Get("/favorites", h.GetFavorites)
	me.Post("/favorites", h.AddFavorite)
	me.Post("/favorites/:restaurantId", h.AddFavorite)
	me.Delete("/favorites/:restaurantId", h.DeleteFavorite)

	// Addresses
	me.Get("/addresses", h.ListAddresses)
	me.Post("/addresses", h.CreateAddress)
	me.Put("/addresses/:addressId", h.UpdateAddress)
	me.Put("/addresses/:addressId/set-default", h.SetDefaultAddress)
	me.Delete("/addresses/:addressId", h.DeleteAddress)

	// GDPR
	me.Get("/data-export", h.GetDataExport)
	me.Delete("/data", h.DeleteAccount) // GDPR right to erasure

	// Java-compatibility aliases under /customers/*
	customers := router.Group("/customers")
	customers.Use(auth.AuthMiddleware())
	customers.Get("/profile", h.GetProfile)
	customers.Put("/profile", h.UpdateProfile)
	customers.Get("/addresses", h.ListAddresses)
	customers.Post("/addresses", h.CreateAddress)
	customers.Put("/addresses/:addressId", h.UpdateAddress)
	customers.Delete("/addresses/:addressId", h.DeleteAddress)
	customers.Get("/favorites", h.GetFavorites)
	customers.Post("/favorites", h.AddFavorite)
	customers.Post("/favorites/:restaurantId", h.AddFavorite)
	customers.Delete("/favorites/:restaurantId", h.DeleteFavorite)
	customers.Get("/data-export", h.GetDataExport)
	customers.Get("/referral", h.GetReferralInfo)
	withPathUser := func(next fiber.Handler) fiber.Handler {
		return func(c *fiber.Ctx) error {
			// IDOR guard: the alias routes previously trusted the path
			// id blindly, letting any authenticated user read another
			// user's referral info. Only self-or-admin may proceed.
			target, err := uuid.Parse(c.Params("id"))
			if err != nil {
				return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid user ID"})
			}
			if forbidUnlessSelfOrAdmin(c, target) {
				return nil
			}
			c.Locals("user_id", c.Params("id"))
			return next(c)
		}
	}
	customers.Get("/:id/referral", withPathUser(h.GetReferralInfo))
	customers.Get("/:id/referral/code", withPathUser(h.GetReferralInfo))
	customers.Get("/:id/referral/stats", withPathUser(h.GetReferralInfo))
	router.Post("/referral/apply", auth.AuthMiddleware(), h.ApplyReferral)
	router.Post("/referrals/generate", auth.AuthMiddleware(), h.GenerateReferralCode)
}

func (h *CustomerSelfHandler) GetProfile(c *fiber.Ctx) error {
	userIDVal := c.Locals("user_id")
	if userIDVal == nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "UNAUTHORIZED", "message": "missing authentication"})
	}
	userID := userIDVal.(string)
	user, err := h.userService.GetUserByID(c.Context(), userID)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "user not found"})
	}
	return c.JSON(user)
}

func (h *CustomerSelfHandler) UpdateProfile(c *fiber.Ctx) error {
	userIDVal := c.Locals("user_id")
	if userIDVal == nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "UNAUTHORIZED", "message": "missing authentication"})
	}
	userIDStr := userIDVal.(string)
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid user ID"})
	}

	var req struct {
		FirstName string `json:"first_name"`
		LastName  string `json:"last_name"`
		Phone     string `json:"phone"`
	}
	if err := c.BodyParser(&req); err != nil {
		return pmiddleware.RespondError(c, fiber.StatusBadRequest, err)
	}

	// Update via user service
	if err := h.userService.UpdateUserProfile(c.Context(), userID, req.FirstName, req.LastName, req.Phone); err != nil {
		return pmiddleware.RespondError(c, fiber.StatusBadRequest, err)
	}

	return c.JSON(fiber.Map{"message": "profile updated successfully"})
}

func (h *CustomerSelfHandler) GetReferralInfo(c *fiber.Ctx) error {
	userIDStr := c.Locals("user_id").(string)
	userID := uuid.MustParse(userIDStr)
	stats, err := h.referralService.GetReferralStats(c.Context(), userID)
	if err != nil {
		return pmiddleware.RespondError(c, fiber.StatusInternalServerError, err)
	}
	return c.JSON(stats)
}

func (h *CustomerSelfHandler) GetFavorites(c *fiber.Ctx) error {
	userIDStr := c.Locals("user_id").(string)
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid user ID"})
	}

	favorites, err := h.userService.GetFavorites(c.Context(), userID)
	if err != nil {
		return pmiddleware.RespondError(c, fiber.StatusInternalServerError, err)
	}

	return c.JSON(favorites)
}

func (h *CustomerSelfHandler) AddFavorite(c *fiber.Ctx) error {
	userIDStr := c.Locals("user_id").(string)
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid user ID"})
	}

	var req struct {
		RestaurantID string `json:"restaurant_id" validate:"required"`
	}
	_ = c.BodyParser(&req)

	// Route is POST /customers/favorites/:restaurantId — prefer the path
	// param, fall back to the JSON body for backwards compatibility.
	restaurantIDStr := c.Params("restaurantId")
	if restaurantIDStr == "" {
		restaurantIDStr = req.RestaurantID
	}

	restaurantID, err := uuid.Parse(restaurantIDStr)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid restaurant ID"})
	}

	if err := h.userService.AddFavorite(c.Context(), userID, restaurantID); err != nil {
		return pmiddleware.RespondError(c, fiber.StatusInternalServerError, err)
	}

	return c.JSON(fiber.Map{"message": "favorite added"})
}

func (h *CustomerSelfHandler) DeleteFavorite(c *fiber.Ctx) error {
	userIDStr := c.Locals("user_id").(string)
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid user ID"})
	}

	restaurantIDStr := c.Params("restaurantId")
	restaurantID, err := uuid.Parse(restaurantIDStr)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid restaurant ID"})
	}

	if err := h.userService.RemoveFavorite(c.Context(), userID, restaurantID); err != nil {
		return pmiddleware.RespondError(c, fiber.StatusInternalServerError, err)
	}

	return c.JSON(fiber.Map{"message": "favorite removed"})
}

func (h *CustomerSelfHandler) ListAddresses(c *fiber.Ctx) error {
	userIDStr := c.Locals("user_id").(string)
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid user ID"})
	}

	addresses, err := h.userService.GetAddresses(c.Context(), userID)
	if err != nil {
		return pmiddleware.RespondError(c, fiber.StatusInternalServerError, err)
	}
	if addresses == nil {
		addresses = []*model.Address{}
	}

	return c.JSON(addresses)
}

func (h *CustomerSelfHandler) CreateAddress(c *fiber.Ctx) error {
	userIDStr := c.Locals("user_id").(string)
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid user ID"})
	}

	var req model.CreateAddressRequest
	if err := c.BodyParser(&req); err != nil {
		return pmiddleware.RespondError(c, fiber.StatusBadRequest, err)
	}

	addr, err := h.userService.CreateAddress(c.Context(), userID, &req)
	if err != nil {
		// Validation failures are client errors, not server faults.
		return pmiddleware.RespondError(c, fiber.StatusBadRequest, err)
	}

	return c.Status(fiber.StatusCreated).JSON(addr)
}

func (h *CustomerSelfHandler) UpdateAddress(c *fiber.Ctx) error {
	userIDStr := c.Locals("user_id").(string)
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid user ID"})
	}

	addressIDStr := c.Params("addressId")
	addressID, err := uuid.Parse(addressIDStr)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid address ID"})
	}

	var req model.UpdateAddressRequest
	if err := c.BodyParser(&req); err != nil {
		return pmiddleware.RespondError(c, fiber.StatusBadRequest, err)
	}

	addr, err := h.userService.UpdateAddress(c.Context(), userID, addressID, &req)
	if err != nil {
		if errors.Is(err, model.ErrAddressNotFound) {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "address not found"})
		}
		return pmiddleware.RespondError(c, fiber.StatusInternalServerError, err)
	}

	return c.JSON(addr)
}

func (h *CustomerSelfHandler) SetDefaultAddress(c *fiber.Ctx) error {
	userIDStr := c.Locals("user_id").(string)
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid user ID"})
	}

	addressIDStr := c.Params("addressId")
	addressID, err := uuid.Parse(addressIDStr)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid address ID"})
	}

	if err := h.userService.SetDefaultAddress(c.Context(), userID, addressID); err != nil {
		if errors.Is(err, model.ErrAddressNotFound) {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "address not found"})
		}
		return pmiddleware.RespondError(c, fiber.StatusInternalServerError, err)
	}

	return c.JSON(fiber.Map{"message": "default address set"})
}

func (h *CustomerSelfHandler) DeleteAddress(c *fiber.Ctx) error {
	userIDStr := c.Locals("user_id").(string)
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid user ID"})
	}

	addressIDStr := c.Params("addressId")
	addressID, err := uuid.Parse(addressIDStr)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid address ID"})
	}

	if err := h.userService.DeleteAddress(c.Context(), userID, addressID); err != nil {
		if errors.Is(err, model.ErrAddressNotFound) {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "address not found"})
		}
		return pmiddleware.RespondError(c, fiber.StatusInternalServerError, err)
	}

	return c.JSON(fiber.Map{"message": "address deleted"})
}

func (h *CustomerSelfHandler) GetDataExport(c *fiber.Ctx) error {
	userIDStr := c.Locals("user_id").(string)
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid user ID"})
	}

	data, err := h.userService.GetUserDataForExport(c.Context(), userID)
	if err != nil {
		return pmiddleware.RespondError(c, fiber.StatusInternalServerError, err)
	}

	return c.JSON(data)
}

func (h *CustomerSelfHandler) DeleteAccount(c *fiber.Ctx) error {
	userIDStr := c.Locals("user_id").(string)
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid user ID"})
	}

	if err := h.userService.EraseUserData(c.Context(), userID); err != nil {
		return pmiddleware.RespondError(c, fiber.StatusInternalServerError, err)
	}

	h.auditLogger.Log(c.Context(), "account_deleted", userIDStr, map[string]interface{}{"ip": c.IP()})
	return c.JSON(fiber.Map{"message": "account deleted"})
}

// ==================== AUTH ENDPOINTS ====================

type RegisterRequest struct {
	Email        string `json:"email" validate:"required,email"`
	Password     string `json:"password" validate:"required,min=8"`
	FirstName    string `json:"first_name" validate:"required"`
	LastName     string `json:"last_name" validate:"required"`
	Phone        string `json:"phone,omitempty"`
	ReferralCode string `json:"referral_code,omitempty"`
}

type LoginRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
}

type RefreshRequest struct {
	RefreshToken string `json:"refresh_token" validate:"required"`
}

type ForgotPasswordRequest struct {
	Email string `json:"email" validate:"required,email"`
}

type ResetPasswordRequest struct {
	Token       string `json:"token" validate:"required"`
	NewPassword string `json:"new_password" validate:"required,min=8"`
}

type VerifyEmailRequest struct {
	Token string `json:"token" validate:"required"`
}

type VerifyMFARequest struct {
	Code string `json:"code" validate:"required,min=6,max=6"`
}

type ChangePasswordRequest struct {
	CurrentPassword string `json:"current_password" validate:"required"`
	NewPassword     string `json:"new_password" validate:"required,min=8"`
}

type EnrollTOTPRequest struct {
	UserID string `json:"user_id" validate:"required"`
}

type ConfirmTOTPRequest struct {
	Code string `json:"code" validate:"required,min=6,max=6"`
}

// Register handles user registration
func (h *CustomerSelfHandler) Register(c *fiber.Ctx) error {
	var req RegisterRequest
	if err := c.BodyParser(&req); err != nil {
		return pmiddleware.RespondError(c, fiber.StatusBadRequest, err)
	}
	if req.Email == "" || req.Password == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "email and password are required"})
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
		return pmiddleware.RespondError(c, fiber.StatusBadRequest, err)
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"user":          resp.User,
		"access_token":  resp.AccessToken,
		"refresh_token": resp.RefreshToken,
	})
}

// Login handles user login
func (h *CustomerSelfHandler) Login(c *fiber.Ctx) error {
	var req LoginRequest
	if err := c.BodyParser(&req); err != nil {
		return pmiddleware.RespondError(c, fiber.StatusBadRequest, err)
	}

	resp, err := h.identityService.Login(service.WithBindingHash(c.Context(), bindingHashFor(c)), req.Email, req.Password)
	if err != nil {
		return pmiddleware.RespondError(c, fiber.StatusUnauthorized, err)
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"user":          resp.User,
		"access_token":  resp.AccessToken,
		"refresh_token": resp.RefreshToken,
	})
}

// Refresh handles token refresh
func (h *CustomerSelfHandler) Refresh(c *fiber.Ctx) error {
	var req RefreshRequest
	if err := c.BodyParser(&req); err != nil {
		return pmiddleware.RespondError(c, fiber.StatusBadRequest, err)
	}

	// Validate refresh token and get user ID
	refreshTokenModel, err := h.refreshTokenService.ValidateRefreshToken(c.Context(), req.RefreshToken)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "invalid refresh token"})
	}

	userID := refreshTokenModel.UserID

	// Get user
	user, err := h.userService.GetUserByID(c.Context(), strconv.FormatInt(userID, 10))
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "user not found"})
	}

	// Generate new tokens
	accessToken, err := h.identityService.GenerateAccessTokenWithBinding(c.Context(), user.ID.String(), user.Email, user.Roles, bindingHashFor(c))
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to generate access token"})
	}

	newRefreshToken, err := h.identityService.GenerateRefreshToken()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to generate refresh token"})
	}

	// Store new refresh token and revoke old one
	err = h.refreshTokenService.RotateRefreshToken(c.Context(), user.BigIntID, newRefreshToken)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to rotate token"})
	}

	return c.JSON(fiber.Map{
		"access_token":  accessToken,
		"refresh_token": newRefreshToken,
	})
}

// Logout handles user logout (revoke refresh token)
func (h *CustomerSelfHandler) Logout(c *fiber.Ctx) error {
	_ = auth.RevokeTokenFromContext(c)
	userID := c.Locals("user_id").(string)
	uid, err := uuid.Parse(userID)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid user ID"})
	}

	// Convert UUID to BIGINT
	uidBigInt, err := h.userService.GetUserBigIntID(c.Context(), uid)
	if err == nil {
		if err := h.refreshTokenService.RevokeAllForUser(c.Context(), uidBigInt); err != nil {
			return pmiddleware.RespondError(c, fiber.StatusInternalServerError, err)
		}
	}

	return c.JSON(fiber.Map{"message": "logged out successfully"})
}

// ForgotPassword initiates password reset
func (h *CustomerSelfHandler) ForgotPassword(c *fiber.Ctx) error {
	var req ForgotPasswordRequest
	if err := c.BodyParser(&req); err != nil {
		return pmiddleware.RespondError(c, fiber.StatusBadRequest, err)
	}

	if err := h.identityService.ForgotPassword(c.Context(), req.Email); err != nil {
		return pmiddleware.RespondError(c, fiber.StatusInternalServerError, err)
	}

	return c.JSON(fiber.Map{"message": "if the email exists, a reset link has been sent"})
}

// ResetPassword resets password using a token
func (h *CustomerSelfHandler) ResetPassword(c *fiber.Ctx) error {
	var req ResetPasswordRequest
	if err := c.BodyParser(&req); err != nil {
		return pmiddleware.RespondError(c, fiber.StatusBadRequest, err)
	}

	if err := h.identityService.ResetPassword(c.Context(), req.Token, req.NewPassword); err != nil {
		return pmiddleware.RespondError(c, fiber.StatusBadRequest, err)
	}

	return c.JSON(fiber.Map{"message": "password has been reset"})
}

// VerifyEmail verifies email address
func (h *CustomerSelfHandler) VerifyEmail(c *fiber.Ctx) error {
	var req VerifyEmailRequest
	if err := c.BodyParser(&req); err != nil {
		return pmiddleware.RespondError(c, fiber.StatusBadRequest, err)
	}

	if err := h.identityService.VerifyEmail(c.Context(), req.Token); err != nil {
		return pmiddleware.RespondError(c, fiber.StatusBadRequest, err)
	}

	return c.JSON(fiber.Map{"message": "email verified successfully"})
}

// VerifyMFA verifies MFA code
func (h *CustomerSelfHandler) VerifyMFA(c *fiber.Ctx) error {
	var req VerifyMFARequest
	if err := c.BodyParser(&req); err != nil {
		return pmiddleware.RespondError(c, fiber.StatusBadRequest, err)
	}

	userID := c.Locals("user_id").(string)
	_, err := uuid.Parse(userID)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid user ID"})
	}

	// Verify TOTP code using the service
	if err := h.identityService.VerifyTOTP(c.Context(), userID, req.Code); err != nil {
		return pmiddleware.RespondError(c, fiber.StatusUnauthorized, err)
	}

	return c.JSON(fiber.Map{"message": "MFA verified successfully"})
}

// ChangePassword changes user password
func (h *CustomerSelfHandler) ChangePassword(c *fiber.Ctx) error {
	var req ChangePasswordRequest
	if err := c.BodyParser(&req); err != nil {
		return pmiddleware.RespondError(c, fiber.StatusBadRequest, err)
	}

	userID := c.Locals("user_id").(string)

	if err := h.identityService.ChangePassword(c.Context(), userID, req.CurrentPassword, req.NewPassword); err != nil {
		return pmiddleware.RespondError(c, fiber.StatusBadRequest, err)
	}

	h.auditLogger.Log(c.Context(), "password_changed", userID, map[string]interface{}{"ip": c.IP()})
	return c.JSON(fiber.Map{"message": "password changed successfully"})
}

// EnrollTOTP enrolls user in TOTP/MFA
func (h *CustomerSelfHandler) EnrollTOTP(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(string)
	_, err := uuid.Parse(userID)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid user ID"})
	}

	// Get user email for TOTP enrollment
	user, err := h.userService.GetUserByID(c.Context(), userID)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "user not found"})
	}

	resp, err := h.identityService.EnrollTOTP(c.Context(), userID, user.Email)
	if err != nil {
		return pmiddleware.RespondError(c, fiber.StatusInternalServerError, err)
	}

	return c.JSON(resp)
}

// ConfirmTOTP confirms TOTP enrollment
func (h *CustomerSelfHandler) ConfirmTOTP(c *fiber.Ctx) error {
	var req ConfirmTOTPRequest
	if err := c.BodyParser(&req); err != nil {
		return pmiddleware.RespondError(c, fiber.StatusBadRequest, err)
	}

	userID := c.Locals("user_id").(string)
	_, err := uuid.Parse(userID)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid user ID"})
	}

	if err := h.identityService.ConfirmTOTP(c.Context(), userID, req.Code); err != nil {
		return pmiddleware.RespondError(c, fiber.StatusBadRequest, err)
	}

	return c.JSON(fiber.Map{"message": "TOTP confirmed"})
}

// ApplyReferral handles POST /referral/apply {code}.
func (h *CustomerSelfHandler) ApplyReferral(c *fiber.Ctx) error {
	userIDStr := c.Locals("user_id").(string)
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid user ID"})
	}
	var req struct {
		Code string `json:"code"`
	}
	if err := c.BodyParser(&req); err != nil || req.Code == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "code is required"})
	}
	if err := h.referralService.InitializeNewCustomer(c.Context(), userID, req.Code); err != nil {
		return pmiddleware.RespondError(c, fiber.StatusBadRequest, err)
	}
	return c.JSON(fiber.Map{"message": "referral applied", "code": req.Code})
}

// GenerateReferralCode handles POST /referrals/generate.
func (h *CustomerSelfHandler) GenerateReferralCode(c *fiber.Ctx) error {
	userIDStr := c.Locals("user_id").(string)
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid user ID"})
	}
	stats, err := h.referralService.GetReferralStats(c.Context(), userID)
	if err != nil {
		return pmiddleware.RespondError(c, fiber.StatusInternalServerError, err)
	}
	return c.JSON(fiber.Map{"code": stats.Code, "stats": stats})
}
