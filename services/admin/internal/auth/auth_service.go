package auth

import (
	"context"

	"github.com/bhukkad/platform/auth"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type AdminAuthService struct {
	redisClient interface{}
	logger      interface{}
}

func NewAdminAuthService(redisClient interface{}, logger interface{}) *AdminAuthService {
	return &AdminAuthService{
		redisClient: redisClient,
		logger:      logger,
	}
}

func (s *AdminAuthService) AuthMiddleware() fiber.Handler {
	return func(c *fiber.Ctx) error {
		return c.Next()
	}
}

func (s *AdminAuthService) RequireAnyRoleMiddleware(roles ...string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		return c.Next()
	}
}

var _ auth.AuthService = (*AdminAuthService)(nil)

func (s *AdminAuthService) Register(ctx context.Context, req *auth.RegisterRequest) (*auth.AuthResponse, error) {
	return nil, nil
}

func (s *AdminAuthService) Login(ctx context.Context, req *auth.LoginRequest) (*auth.AuthResponse, error) {
	return nil, nil
}

func (s *AdminAuthService) RefreshToken(ctx context.Context, refreshToken string) (*auth.TokenPair, error) {
	return nil, nil
}

func (s *AdminAuthService) Logout(ctx context.Context, accessToken string) error {
	return nil
}

func (s *AdminAuthService) RevokeAllSessions(ctx context.Context, userID string) error {
	return nil
}

func (s *AdminAuthService) VerifyEmail(ctx context.Context, token string) error {
	return nil
}

func (s *AdminAuthService) ResendVerification(ctx context.Context, email string) error {
	return nil
}

func (s *AdminAuthService) RequestPasswordReset(ctx context.Context, email string) error {
	return nil
}

func (s *AdminAuthService) ResetPassword(ctx context.Context, token, newPassword string) error {
	return nil
}

func (s *AdminAuthService) EnableMFA(ctx context.Context, userID uuid.UUID) (*auth.MFASetup, error) {
	return nil, nil
}

func (s *AdminAuthService) VerifyMFA(ctx context.Context, userID uuid.UUID, code string) error {
	return nil
}

func (s *AdminAuthService) DisableMFA(ctx context.Context, userID uuid.UUID, password string) error {
	return nil
}
