package handler

import (
	"github.com/bhukkad/platform/auth"
	pmiddleware "github.com/bhukkad/platform/middleware"
	"strings"

	"github.com/bhukkad/identity/internal/model"
	"github.com/bhukkad/identity/internal/service"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type CustomerAccountHandler struct {
	userService              service.UserServiceInterface
	complianceService        service.ComplianceServiceInterface
	refreshTokenService      service.RefreshTokenServiceInterface
	notificationPrefsService service.NotificationPreferencesServiceInterface
}

func NewCustomerAccountHandler(
	userService service.UserServiceInterface,
	complianceService service.ComplianceServiceInterface,
	refreshTokenService service.RefreshTokenServiceInterface,
	notificationPrefsService service.NotificationPreferencesServiceInterface,
) *CustomerAccountHandler {
	return &CustomerAccountHandler{
		userService:              userService,
		complianceService:        complianceService,
		refreshTokenService:      refreshTokenService,
		notificationPrefsService: notificationPrefsService,
	}
}

func (h *CustomerAccountHandler) RegisterRoutes(router fiber.Router) {
	account := router.Group("/customers/me/account")
	account.Use(auth.AuthMiddleware())
	account.Get("/notification-preferences", h.GetNotificationPreferences)
	account.Put("/notification-preferences", h.UpdateNotificationPreferences)
	account.Get("/membership/status", h.GetMembershipStatus)
	account.Get("/compliance/export", h.ExportCompliance)
	account.Get("/data-export", h.GetDataExport)

	// Java-compatibility aliases under /customers/*
	cust := router.Group("/customers")
	cust.Use(auth.AuthMiddleware())
	cust.Get("/membership/status", h.GetMembershipStatus)
	cust.Get("/notification-preferences", h.GetNotificationPreferences)
	cust.Put("/notification-preferences", h.UpdateNotificationPreferences)
	cust.Post("/compliance/export", h.ExportCompliance)
	cust.Post("/device-tokens", h.RegisterDeviceToken)
	cust.Get("/device-tokens", h.ListDeviceTokens)
	cust.Delete("/device-tokens", h.DeleteDeviceToken)
}

func (h *CustomerAccountHandler) GetNotificationPreferences(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(string)
	prefs, err := h.notificationPrefsService.GetPreferences(c.Context(), userID)
	if err != nil {
		return pmiddleware.RespondError(c, fiber.StatusInternalServerError, err)
	}
	return c.JSON(prefs)
}

func (h *CustomerAccountHandler) UpdateNotificationPreferences(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(string)
	var req service.UpdateNotificationPreferencesRequest
	if err := c.BodyParser(&req); err != nil {
		return pmiddleware.RespondError(c, fiber.StatusBadRequest, err)
	}
	err := h.notificationPrefsService.UpdatePreferences(c.Context(), userID, &req)
	if err != nil {
		return pmiddleware.RespondError(c, fiber.StatusInternalServerError, err)
	}
	return c.JSON(fiber.Map{"message": "notification preferences updated"})
}

func (h *CustomerAccountHandler) GetMembershipStatus(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(string)
	user, err := h.userService.GetUserByID(c.Context(), userID)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "user not found"})
	}
	return c.JSON(fiber.Map{
		"status":       map[bool]string{true: "active", false: "pending"}[user.IsVerified],
		"member_since": user.CreatedAt.Format("2006-01-02T15:04:05Z"),
	})
}

func (h *CustomerAccountHandler) ExportCompliance(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(string)
	data, err := h.complianceService.ExportCompliance(c.Context(), userID)
	if err != nil {
		return pmiddleware.RespondError(c, fiber.StatusInternalServerError, err)
	}

	// Convert [][]string to CSV bytes
	var csvBuilder strings.Builder
	for _, row := range data {
		csvBuilder.WriteString(strings.Join(row, ","))
		csvBuilder.WriteString("\n")
	}

	c.Set("Content-Type", "text/csv")
	c.Set("Content-Disposition", "attachment; filename=compliance_export.csv")
	return c.Send([]byte(csvBuilder.String()))
}

func (h *CustomerAccountHandler) GetDataExport(c *fiber.Ctx) error {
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

// RegisterDeviceToken handles POST /customers/device-tokens.
func (h *CustomerAccountHandler) RegisterDeviceToken(c *fiber.Ctx) error {
	userIDStr := c.Locals("user_id").(string)
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid user ID"})
	}
	var req struct {
		Token    string `json:"token"`
		Platform string `json:"platform"`
	}
	if err := c.BodyParser(&req); err != nil || req.Token == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "token is required"})
	}
	dt, err := h.userService.CreateDeviceToken(c.Context(), userID, req.Token, req.Platform)
	if err != nil {
		return pmiddleware.RespondError(c, fiber.StatusInternalServerError, err)
	}
	return c.Status(fiber.StatusCreated).JSON(dt)
}

// ListDeviceTokens handles GET /customers/device-tokens.
func (h *CustomerAccountHandler) ListDeviceTokens(c *fiber.Ctx) error {
	userIDStr := c.Locals("user_id").(string)
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid user ID"})
	}
	tokens, err := h.userService.GetDeviceTokens(c.Context(), userID)
	if err != nil {
		return pmiddleware.RespondError(c, fiber.StatusInternalServerError, err)
	}
	if tokens == nil {
		tokens = []*model.DeviceToken{}
	}
	return c.JSON(tokens)
}

// DeleteDeviceToken handles DELETE /customers/device-tokens.
func (h *CustomerAccountHandler) DeleteDeviceToken(c *fiber.Ctx) error {
	userIDStr := c.Locals("user_id").(string)
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid user ID"})
	}
	token := c.Query("token")
	if token == "" {
		var req struct {
			Token string `json:"token"`
		}
		_ = c.BodyParser(&req)
		token = req.Token
	}
	if token == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "token is required"})
	}
	if err := h.userService.DeleteDeviceToken(c.Context(), userID, token); err != nil {
		return pmiddleware.RespondError(c, fiber.StatusInternalServerError, err)
	}
	return c.JSON(fiber.Map{"message": "device token removed"})
}
