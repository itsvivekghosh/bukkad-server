package controller

import (
	"github.com/bhukkad/commerce/internal/modules/user/service"
	"github.com/bhukkad/commerce/pkg/exception"
	"github.com/gofiber/fiber/v2"
)

// UserController handles user HTTP requests.
type UserController struct {
	svc service.UserService
}

// NewUserController creates a new UserController.
func NewUserController(svc service.UserService) *UserController {
	return &UserController{svc: svc}
}

// toAppException converts an error to *exception.AppException.
func (h *UserController) toAppException(err error) *exception.AppException {
	if err == nil {
		return nil
	}
	if appErr, ok := err.(*exception.AppException); ok {
		return appErr
	}
	return exception.NormalizeError(err)
}

// RegisterRoutes registers user routes.
func (h *UserController) RegisterRoutes(router fiber.Router) {
	users := router.Group("/users")
	users.Post("/", h.CreateUser)
	users.Get("/", h.ListUsers)
	users.Get("/:id", h.GetUser)
	users.Patch("/:id", h.UpdateUser)
	users.Delete("/:id", h.DeleteUser)

	// Profile routes
	profile := router.Group("/users/:id/profile")
	profile.Post("/", h.CreateProfile)
	profile.Get("/", h.GetProfile)
	profile.Patch("/", h.UpdateProfile)
	profile.Delete("/", h.DeleteProfile)

	// Address routes
	addresses := router.Group("/users/:id/addresses")
	addresses.Post("/", h.CreateAddress)
	addresses.Get("/", h.GetAddresses)
	addresses.Get("/:addressId", h.GetAddress)
	addresses.Patch("/:addressId", h.UpdateAddress)
	addresses.Delete("/:addressId", h.DeleteAddress)
	addresses.Post("/:addressId/default", h.SetDefaultAddress)

	// Auth routes
	auth := router.Group("/auth")
	auth.Post("/login", h.Login)
	auth.Post("/refresh", h.RefreshToken)
	auth.Post("/password/change", h.ChangePassword)
	auth.Post("/password/reset/request", h.RequestPasswordReset)
	auth.Post("/password/reset", h.ResetPassword)
	auth.Post("/email/verify", h.VerifyEmail)
}