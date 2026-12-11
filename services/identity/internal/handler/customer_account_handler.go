package handler

import (
	"strings"

	"github.com/bhukkad/identity/internal/service"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type CustomerAccountHandler struct {
	userService             *service.UserService
	complianceService       *service.ComplianceService
	refreshTokenService     *service.RefreshTokenService
	notificationPrefsService *service.NotificationPreferencesService
}

func NewCustomerAccountHandler(
	userService *service.UserService,
	complianceService *service.ComplianceService,
	refreshTokenService *service.RefreshTokenService,
	notificationPrefsService *service.NotificationPreferencesService,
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
	account.Get("/notification-preferences", h.GetNotificationPreferences)
	account.Put("/notification-preferences", h.UpdateNotificationPreferences)
	account.Get("/membership/status", h.GetMembershipStatus)
	account.Get("/compliance/export", h.ExportCompliance)
	account.Get("/data-export", h.GetDataExport)
}

func (h *CustomerAccountHandler) GetNotificationPreferences(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(string)
	prefs, err := h.notificationPrefsService.GetPreferences(c.Context(), userID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(prefs)
}

func (h *CustomerAccountHandler) UpdateNotificationPreferences(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(string)
	var req service.UpdateNotificationPreferencesRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	err := h.notificationPrefsService.UpdatePreferences(c.Context(), userID, &req)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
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
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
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
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(data)
}
