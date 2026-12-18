package auth

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	pmiddleware "github.com/bhukkad/platform/middleware"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/bhukkad/admin/internal/model"
	"github.com/bhukkad/platform/auth"
	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

// hashIdentifier returns a stable, non-reversible identifier for logging.
func hashIdentifier(value string) string {
	sum := sha256.Sum256([]byte(value))
	return hex.EncodeToString(sum[:8])
}

type AuthServiceInterface interface {
	GetAdminUserByEmail(ctx context.Context, email string) (*model.AdminUser, error)
}

type AuthHandler struct {
	service AuthServiceInterface
	tracer  interface {
		StartSpan(context.Context, string) (interface{}, interface{ End() })
	}
}

func NewAuthHandler(svc AuthServiceInterface, tracer interface {
	StartSpan(context.Context, string) (interface{}, interface{ End() })
}) *AuthHandler {
	return &AuthHandler{
		service: svc,
		tracer:  tracer,
	}
}

func (h *AuthHandler) startSpan(ctx context.Context, name string) (context.Context, interface{ End() }) {
	// Simplified for now - actual implementation would use tracer
	return ctx, nil
}

func (h *AuthHandler) RegisterRoutes(router fiber.Router) {
	auth := router.Group("/auth")
	auth.Post("/login", h.Login)
	auth.Post("/refresh", h.RefreshToken)
}

func (h *AuthHandler) Login(c *fiber.Ctx) error {
	var req struct {
		Email    string `json:"email" binding:"required,email"`
		Password string `json:"password" binding:"required"`
	}
	if err := c.BodyParser(&req); err != nil {
		return pmiddleware.RespondError(c, http.StatusBadRequest, err)
	}

	ctx, _ := h.startSpan(c.Context(), "AdminLogin")

	user, err := h.service.GetAdminUserByEmail(ctx, req.Email)
	if err != nil {
		return c.Status(http.StatusUnauthorized).JSON(fiber.Map{"error": "invalid credentials"})
	}

	if !checkPasswordHash(req.Password, user.PasswordHash) {
		slog.Warn("login failed: invalid credentials", "email_hash", hashIdentifier(req.Email))
		return c.Status(http.StatusUnauthorized).JSON(fiber.Map{"error": "invalid credentials"})
	}

	accessToken, refreshToken, err := generateAdminTokens(user)
	if err != nil {
		slog.Error("failed to generate tokens", "error", err)
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": "failed to generate tokens"})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"access_token":  accessToken,
		"refresh_token": refreshToken,
		"user": fiber.Map{
			"id":          user.ID,
			"email":       user.Email,
			"username":    user.Username,
			"first_name":  user.FirstName,
			"last_name":   user.LastName,
			"role":        user.Role,
			"permissions": user.Permissions,
		},
	})
}

func (h *AuthHandler) RefreshToken(c *fiber.Ctx) error {
	var req struct {
		RefreshToken string `json:"refresh_token" binding:"required"`
	}
	if err := c.BodyParser(&req); err != nil {
		return pmiddleware.RespondError(c, http.StatusBadRequest, err)
	}

	if req.RefreshToken == "" {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "refresh_token is required"})
	}

	if auth.JWKSManagerInstance == nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "JWKS manager not initialized"})
	}

	claims, err := auth.JWKSManagerInstance.ValidateToken(req.RefreshToken)
	if err != nil {
		return c.Status(http.StatusUnauthorized).JSON(fiber.Map{"error": "invalid refresh token"})
	}

	user, err := h.service.GetAdminUserByEmail(context.Background(), claims.Email)
	if err != nil {
		return c.Status(http.StatusUnauthorized).JSON(fiber.Map{"error": "invalid credentials"})
	}

	accessToken, refreshToken, err := generateAdminTokens(user)
	if err != nil {
		slog.Error("failed to generate tokens", "error", err)
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": "failed to generate tokens"})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"access_token":  accessToken,
		"refresh_token": refreshToken,
	})
}

func checkPasswordHash(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}

func generateAdminTokens(user *model.AdminUser) (accessToken, refreshToken string, err error) {
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		secret = os.Getenv("JWT_SIGNING_KEY")
	}
	if secret == "" {
		return "", "", fmt.Errorf("JWT_SECRET environment variable is required")
	}

	accessClaims := jwt.MapClaims{
		"user_id":     user.ID.String(),
		"email":       user.Email,
		"username":    user.Username,
		"role":        user.Role,
		"permissions": user.Permissions,
		"exp":         time.Now().Add(15 * time.Minute).Unix(),
		"iat":         time.Now().Unix(),
		"iss":         "bhukkad-admin",
		"aud":         "bhukkad-api",
	}
	accessToken, err = jwt.NewWithClaims(jwt.SigningMethodHS256, accessClaims).SignedString([]byte(secret))
	if err != nil {
		return "", "", err
	}

	refreshClaims := jwt.MapClaims{
		"user_id": user.ID.String(),
		"exp":     time.Now().Add(7 * 24 * time.Hour).Unix(),
		"iat":     time.Now().Unix(),
		"iss":     "bhukkad-admin",
		"aud":     "bhukkad-api",
	}
	refreshToken, err = jwt.NewWithClaims(jwt.SigningMethodHS256, refreshClaims).SignedString([]byte(secret))
	if err != nil {
		return "", "", err
	}

	return accessToken, refreshToken, nil
}
